# Phase 4: Reconciliation Hardening and Production Readiness

**Status:** PLANNED  
**Scope:** Banking reconciliation module (`internal/banking/reconciliation`) + core banking migration alignment  
**Risk:** High - touches schema contract, session invariants, and reconciliation state transitions

---

## Context

The current Go reconciliation module has meaningful scaffolding (session CRUD, import, auto-match, manual match, summary), but it is not yet production-safe.  
The primary blocker is contract drift between repository SQL and migration schema, followed by missing invariants and incomplete external/approval/exception lifecycle behavior.

This phase aligns database and code first, then hardens business invariants and workflow semantics.

---

## Objectives

1. Eliminate schema/runtime mismatch for reconciliation tables and fields.
2. Enforce strict matching/session invariants and state transitions.
3. Add external transaction import to make auto-match operationally useful.
4. Make match/stat updates atomic and retry-safe.
5. Persist approval and exception lifecycle metadata for auditability.
6. Align API semantics and operator observability.

---

## Implementation Order

```text
1. Contract alignment (schema <-> repository/models) [BLOCKER]
2. Session and item invariants
3. External item import
4. Transactional auto-match and stats consistency
5. Approval + completion workflow hardening
6. Exception lifecycle parity
7. Summary/report quality improvements
8. Route/API comment consistency + observability
```

---

## Task 1: Reconciliation Schema and Contract Alignment (BLOCKER)

**Goal:** Ensure reconciliation repository SQL, models, and migration DDL refer to the same tables/columns.

### Files to modify

- `migrations/000001_core_banking_system.up.sql`
- `migrations/000001_core_banking_system.down.sql` (only if required by up.sql changes)
- `internal/banking/reconciliation/models.go`
- `internal/banking/reconciliation/repository.go`

### Required decisions

Pick one canonical shape and apply it consistently:

- **Option A (recommended):** Keep existing `reconciliation_record` and `reconciliation_exception_item` table semantics from legacy, and introduce a clearly defined `reconciliation_item` table in migration to support item-level matching workflow.
- **Option B:** Remove item-level workflow and rework Go reconciliation service around legacy record/exception only (larger behavior change; not recommended for current service design).

### Acceptance criteria

- Reconciliation service queries do not reference non-existent tables/columns.
- `CreateSession`, `GetSession`, `ListSessions`, `ListItems`, `ImportInternalTransactions`, and `GetSummary` execute without scan/SQL contract errors.
- Migration up/down scripts remain internally consistent.

### Verification commands

```bash
rg "CREATE TABLE .*reconciliation" migrations/000001_core_banking_system.up.sql
rg "reconciliation_(record|item|exception_item)" internal/banking/reconciliation/repository.go
make build
```

---

## Task 2: Enforce Session/Item Invariants

**Goal:** Prevent invalid cross-session and post-completion mutations.

### Files to modify

- `internal/banking/reconciliation/service.go`
- `internal/banking/reconciliation/errors.go`
- `internal/banking/reconciliation/handler.go` (error mapping)

### Required invariants

- Manual match must require internal/external items from the same session.
- Any mutable operation on session items must fail if session is completed.
- Unmatch only allowed for matched items in mutable sessions.
- Exception mark only allowed for mutable sessions.

### Suggested domain errors

- `ErrCrossSessionMatch`
- `ErrSessionImmutable`
- `ErrInvalidItemTransition`

### Acceptance criteria

- Invalid match attempts return stable domain errors and HTTP 4xx mapping.
- Completed sessions reject item mutations.

### Verification commands

```bash
rg "ManualMatch|UnmatchItem|MarkException" internal/banking/reconciliation/service.go
rg "ErrCrossSessionMatch|ErrSessionImmutable|ErrInvalidItemTransition" internal/banking/reconciliation
make build
```

---

## Task 3: Add External Import Path

**Goal:** Populate `source=external` items for meaningful auto-match.

### Files to modify

- `internal/banking/reconciliation/service.go`
- `internal/banking/reconciliation/repository.go`
- `internal/banking/reconciliation/models.go` (import params if needed)
- `internal/banking/reconciliation/handler.go` (endpoint + request parsing if needed)
- `cmd/api/routes/reconciliation.go` (route wiring if new endpoint introduced)

### Implementation notes

- Import source should be from existing bank-side ledger data (for example, `shadow_nostro_ledger`) using session period/account context.
- Add idempotent import behavior to avoid duplicate item rows per session.
- Keep import scope explicit: account + date range + source.

### Acceptance criteria

- Session can contain both `internal` and `external` pending items.
- Re-running import does not duplicate previously imported entries.

### Verification commands

```bash
rg "ItemSourceExternal|import" internal/banking/reconciliation
make build
```

---

## Task 4: Make Matching and Stats Atomic

**Goal:** Avoid partial writes when applying matches and recomputing session stats.

### Files to modify

- `internal/banking/reconciliation/service.go`
- `internal/banking/reconciliation/repository.go`
- `internal/platform/postgres` usage in reconciliation service (transaction wrapper integration)

### Implementation notes

- Wrap apply-match + stats update in a transaction boundary.
- For auto-match loop, use either:
  - per-match transaction (fault isolation), or
  - bounded batch transaction (all-or-nothing for batch).
- Ensure failed match writes are surfaced with operational context.

### Acceptance criteria

- No state where match rows update without corresponding stats refresh.
- Failures are deterministic and logged with identifiers.

### Verification commands

```bash
rg "WithTx|BeginTx|updateSessionStats|applyMatch" internal/banking/reconciliation
make build
```

---

## Task 5: Approval and Completion Workflow Hardening

**Goal:** Move `ApproveMatches` from placeholder logging to persisted workflow state.

### Files to modify

- `internal/banking/reconciliation/service.go`
- `internal/banking/reconciliation/repository.go`
- `internal/banking/reconciliation/models.go`
- `internal/banking/reconciliation/handler.go`
- `migrations/000001_core_banking_system.up.sql` (if metadata columns needed and missing)

### Implementation notes

- Persist `approved_by`, `approved_at` at session level.
- Define transition rules:
  - `pending|unmatched|matched -> approved -> completed`
  - completion requires either approved state or explicit policy override.
- Keep approval/completion idempotent and auditable.

### Acceptance criteria

- Approve endpoint writes durable approval metadata.
- Complete endpoint enforces transition policy and immutability.

### Verification commands

```bash
rg "ApproveMatches|CompleteSession|approved_by|approved_at" internal/banking/reconciliation
make build
```

---

## Task 6: Exception Lifecycle Parity

**Goal:** Ensure exceptions are first-class records, not only item status labels.

### Files to modify

- `internal/banking/reconciliation/service.go`
- `internal/banking/reconciliation/repository.go`
- `internal/banking/reconciliation/models.go`
- `migrations/000001_core_banking_system.up.sql` (only if missing required columns/constraints)

### Implementation notes

- On exception mark, create/update `reconciliation_exception_item` with:
  - exception type
  - reference/description
  - amount/currency/country
  - exception date + age days
  - status/resolution fields
- Keep linkage between item and exception deterministic (metadata or FK strategy).

### Acceptance criteria

- Exception actions produce queryable exception records.
- Exception metadata supports aging and resolution reporting.

### Verification commands

```bash
rg "reconciliation_exception_item|ExceptionType|MarkException" internal/banking/reconciliation
make build
```

---

## Task 7: Summary and Reconciliation Quality Metrics

**Goal:** Improve summary correctness and operational usefulness.

### Files to modify

- `internal/banking/reconciliation/repository.go`
- `internal/banking/reconciliation/models.go`
- `internal/banking/reconciliation/service.go` (if orchestration changes needed)

### Implementation notes

- Keep all monetary arithmetic in `decimal.Decimal`.
- Include:
  - matched/unmatched/exception counts
  - unmatched amount
  - computed match rate
  - balance difference where data is available
- Avoid placeholder values where source data exists.

### Acceptance criteria

- Summary endpoint returns internally consistent aggregates.
- No hardcoded placeholder totals in production paths.

### Verification commands

```bash
rg "GetSummary|getSummary|MatchRate|TotalDifference" internal/banking/reconciliation
make build
```

---

## Task 8: Route/API Contract and Observability Cleanup

**Goal:** Align route semantics/comments and add operational diagnostics.

### Files to modify

- `cmd/api/routes/reconciliation.go`
- `internal/banking/reconciliation/handler.go`
- `internal/banking/reconciliation/service.go`

### Implementation notes

- Ensure endpoint comments match actual route methods and paths.
- Add structured logs for:
  - import counts
  - auto-match result counts
  - exception creation
  - approvals and completions
- Keep permission coverage explicit and unchanged unless intentionally expanded.

### Acceptance criteria

- Route docs/comments do not contradict wiring.
- Logs provide enough context for incident diagnosis.

### Verification commands

```bash
rg "POST /api/v1/reconciliations|DELETE /api/v1/reconciliations|logger\\." cmd/api/routes/reconciliation.go internal/banking/reconciliation/handler.go internal/banking/reconciliation/service.go
make build
```

---

## Final Verification Gate

Run after all tasks are complete:

```bash
make build
```

Optional deeper verification if local environment is ready:

```bash
make migrate-down && make migrate-up
make run
```

Manual API smoke checks (admin-authenticated):

- Create session
- Import internal
- Import external
- Run auto-match
- Manual match/unmatch
- Mark exception
- Approve session
- Complete session
- Fetch summary and list items

---

## Out of Scope for Phase 4

- New reconciliation engine redesign beyond current module boundaries
- Background scheduler orchestration for automated reconciliation runs
- Test suite expansion (project currently defers test authoring)

---

## Completion Definition

Phase 4 is complete when reconciliation no longer has schema-contract drift, supports both sources for matching, enforces immutable completed/approved sessions, persists exception/approval lifecycle data, and builds cleanly with stable API behavior.
