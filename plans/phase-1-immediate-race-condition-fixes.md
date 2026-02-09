# Phase 1: Immediate Race Condition & Correctness Fixes

**Vulnerabilities Addressed:** VULN-004, VULN-005, VULN-006, VULN-007, VULN-010, VULN-012
**Estimated Effort:** ~1 hour
**Schema Changes:** None
**Risk:** Low — all changes are additive WHERE clause guards or drop-in replacements

---

## Overview

These are surgical fixes that require no schema changes, no new dependencies, and minimal risk. Each fix is independent and can be deployed individually. They address race conditions and correctness issues by adding database-level guards that should have been present from the start.

---

## Implementation Order

### 1. VULN-004: Transaction Status Update Missing WHERE Guard

**File:** `internal/banking/transaction/repository.go`
**Lines:** 242–272

**Current code (broken):**
```go
func (s *Service) updateStatus(ctx context.Context, id int64, fromStatus Status, params UpdateStatusParams) (*Transaction, error) {
    // ...
    query := fmt.Sprintf(`
        UPDATE transaction
        SET status = $1, failure_reason = $2, %s, updated_at = CURRENT_TIMESTAMP
        WHERE id = $3
        RETURNING ...
    `, statusColumn)
    return s.scanTransaction(s.db.QueryRowContext(ctx, query, params.Status, params.FailureReason, id))
}
```

**Fix:**
1. Add `AND status = $4` to the WHERE clause
2. Pass `fromStatus` as the 4th parameter
3. Handle `sql.ErrNoRows` as a stale state transition error

```go
func (s *Service) updateStatus(ctx context.Context, id int64, fromStatus Status, params UpdateStatusParams) (*Transaction, error) {
    var statusColumn string
    switch params.Status {
    case StatusConfirmed:
        statusColumn = "confirmed_at = CURRENT_TIMESTAMP"
    case StatusCompleted:
        statusColumn = "completed_at = CURRENT_TIMESTAMP"
    case StatusFailed:
        statusColumn = "failed_at = CURRENT_TIMESTAMP"
    case StatusExpired:
        statusColumn = "expired_at = CURRENT_TIMESTAMP"
    }

    query := fmt.Sprintf(`
        UPDATE transaction
        SET status = $1, failure_reason = $2, %s, updated_at = CURRENT_TIMESTAMP
        WHERE id = $3 AND status = $4
        RETURNING id, reference, consumer_reference, provider_reference, provider, token_id,
            sender_id, sender_type, recipient_id, recipient_type, transaction_type,
            amount, sender_fee_amount, recipient_fee_amount, total_amount,
            currency, country, exchange_rate, status, initiated_at, confirmed_at,
            completed_at, failed_at, expired_at, is_internal, recipient_account_number,
            recipient_account_name, recipient_bank_code, sponsor_instruction_id,
            channel, is_geopay, geopay_location, journal_entry_id,
            narration, failure_reason, metadata, created_at, updated_at
    `, statusColumn)

    tx, err := s.scanTransaction(s.db.QueryRowContext(ctx, query, params.Status, params.FailureReason, id, fromStatus))
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, ErrStaleStateTransition
        }
        return nil, err
    }
    return tx, nil
}
```

**New error to add in `errors.go`:**
```go
var ErrStaleStateTransition = errors.New("transaction state has changed since it was read")
```

**Handler change in `service.go`:**
The caller `UpdateStatus()` already validates the transition in Go. The new DB guard is the safety net. If `ErrStaleStateTransition` is returned, the caller should re-read and retry or return a conflict error to the client.

---

### 2. VULN-005: Sponsor Instruction Status Update TOCTOU Fix

**File:** `internal/banking/sponsor/repository.go`
**Lines:** 1138–1207

**Fix:** Add `AND status NOT IN ('completed', 'failed')` to the UPDATE query.

In `updateInstructionStatus()`, change the WHERE clause:

```go
// Current (line 1186-1190):
query := fmt.Sprintf(`
    UPDATE sponsor_instruction
    SET %s
    WHERE id = $%d
`, strings.Join(setClauses, ", "), argIndex)

// Fixed:
query := fmt.Sprintf(`
    UPDATE sponsor_instruction
    SET %s
    WHERE id = $%d AND status NOT IN ('completed', 'failed')
`, strings.Join(setClauses, ", "), argIndex)
```

Then check `RowsAffected()`:
```go
result, err := s.db.ExecContext(ctx, query, args...)
if err != nil {
    return err
}
rows, err := result.RowsAffected()
if err != nil {
    return err
}
if rows == 0 {
    return ErrInstructionTerminal
}
return nil
```

**New error in `errors.go`:**
```go
var ErrInstructionTerminal = errors.New("instruction is in a terminal state")
```

**Service layer change (`service.go:308-333`):**
The Go-side status checks at lines 316-321 can remain as fast-path rejections, but the database guard is the authoritative check. Update the error handling:
```go
if err := s.updateInstructionStatus(ctx, id, params); err != nil {
    if errors.Is(err, ErrInstructionTerminal) {
        // Re-read to determine which terminal state
        instruction, _ := s.getInstruction(ctx, id)
        if instruction != nil && instruction.Status == InstructionStatusCompleted {
            return ErrInstructionAlreadyCompleted
        }
        return ErrInstructionAlreadyFailed
    }
    return fmt.Errorf("update instruction status: %w", err)
}
```

---

### 3. VULN-006: Direct Debit Cancel TOCTOU Fix

**File:** `internal/banking/directdebit/repository.go`
**Lines:** 228–249

**Fix:** Add status guard to `updateStatus()`:

```go
func (s *Service) updateStatus(ctx context.Context, id string, status DebitStatus) error {
    query := `
        UPDATE direct_debit
        SET status = $2, updated_at = NOW()
        WHERE id = $1 AND status NOT IN ('cancelled', 'expired')
    `
    result, err := s.db.ExecContext(ctx, query, id, status)
    if err != nil {
        return err
    }
    rows, err := result.RowsAffected()
    if err != nil {
        return err
    }
    if rows == 0 {
        return ErrDirectDebitTerminal
    }
    return nil
}
```

**New error in `errors.go`:**
```go
var ErrDirectDebitTerminal = errors.New("direct debit is in a terminal state")
```

**Service layer change (`service.go:70-92`):**
The Go-side `if dd.Status == DebitStatusCancelled` check can remain as a fast path. Update `Cancel()` to handle the new error:
```go
if err := s.updateStatus(ctx, id, DebitStatusCancelled); err != nil {
    if errors.Is(err, ErrDirectDebitTerminal) {
        return ErrDirectDebitCancelled
    }
    return fmt.Errorf("cancel direct debit: %w", err)
}
```

---

### 4. VULN-007: Funding Method `setDefaultMethod()` Transaction Wrapping

**File:** `internal/banking/funding/repository.go`
**Lines:** 318–351

**Fix:** Wrap both SQL statements in a single transaction:

```go
func (s *Service) setDefaultMethod(ctx context.Context, id int64, ownerID string, ownerType string) error {
    return s.db.WithTx(ctx, nil, func(tx *postgres.Tx) error {
        // Unset current default
        var unsetQuery string
        if ownerType == "customer" {
            unsetQuery = `UPDATE funding_method SET is_default = false, updated_at = NOW() WHERE customer_id = $1 AND is_default = true`
        } else {
            unsetQuery = `UPDATE funding_method SET is_default = false, updated_at = NOW() WHERE business_id = $1 AND is_default = true`
        }

        if _, err := tx.ExecContext(ctx, unsetQuery, ownerID); err != nil {
            return err
        }

        // Set new default
        result, err := tx.ExecContext(ctx,
            `UPDATE funding_method SET is_default = true, updated_at = NOW() WHERE id = $1`,
            id,
        )
        if err != nil {
            return err
        }

        rows, err := result.RowsAffected()
        if err != nil {
            return err
        }
        if rows == 0 {
            return ErrMethodNotFound
        }

        return nil
    })
}
```

**Note:** Verify that `s.db.WithTx()` is available on the postgres.DB type. If not, use `s.db.BeginTx()` with `defer tx.Rollback()` and explicit `tx.Commit()`.

---

### 5. VULN-010: Pocket Reference Generation Fix

**File:** `internal/banking/pocket/service.go`
**Lines:** 401–403

**Fix:** Replace `time.Now().UnixNano()` with `idgen.New()`:

```go
import idgen "github.com/promeys/promeys-go/internal/platform/id"

func (s *Service) generateReference(prefix string) string {
    return fmt.Sprintf("%s-%s", prefix, idgen.New()[:12])
}
```

Remove the `"time"` import if it was only used for this function. The `idgen.New()` function uses ULID which is globally unique and time-ordered.

---

### 6. VULN-012: Direct Debit Duplicate Detection Fix

**File:** `internal/banking/directdebit/repository.go`
**Line:** 54

**Fix:** Replace string matching with proper PostgreSQL error code checking:

```go
import (
    "github.com/jackc/pgx/v5/pgconn"
)

// In create(), replace:
//   if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
//       return nil, ErrDirectDebitAlreadyExists
//   }

// With:
var pgErr *pgconn.PgError
if errors.As(err, &pgErr) && pgErr.Code == "23505" {
    return nil, ErrDirectDebitAlreadyExists
}
```

Add `"errors"` import and remove `"strings"` import if no longer used.

---

## Verification Checklist

After implementing all fixes:

- [ ] `transaction.updateStatus()` returns `ErrStaleStateTransition` when `fromStatus` doesn't match
- [ ] `sponsor.updateInstructionStatus()` returns `ErrInstructionTerminal` for completed/failed instructions
- [ ] `directdebit.updateStatus()` returns `ErrDirectDebitTerminal` for cancelled/expired debits
- [ ] `funding.setDefaultMethod()` is atomic — either both updates succeed or neither does
- [ ] `pocket.generateReference()` uses `idgen.New()` — no nanosecond collision risk
- [ ] `directdebit.create()` uses `pgconn.PgError` code `23505` for duplicate detection
- [ ] All new errors are defined in their respective `errors.go` files
- [ ] `make build` succeeds
- [ ] Existing behavior is preserved for the happy path (no regressions in normal flow)

---

## Critical Notes

- **No new migrations needed** — all fixes modify Go code only
- **No API contract changes** — same HTTP responses, same error codes
- **Each fix is independently deployable** — no dependencies between them
- **The Go-side validation checks in service layers should remain** — they serve as fast-path rejections that avoid unnecessary database round-trips. The database guards are the safety net for concurrent requests.
