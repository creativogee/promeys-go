---
name: missing-api-endpoints-plan
overview: Implement all truly missing backend functionality endpoints in existing domain modules and route files, with phased balanced delivery across finance, risk, compliance, NDPR, and operations. Follow established promeys-go patterns and legacy-promeys-api behavior where available.
todos:
  - id: inventory-lock
    content: Finalize endpoint-by-endpoint implementation backlog from console-to-go gap map with owners by module
    status: in_progress
  - id: phase1-finance-risk
    content: Implement Phase 1 endpoints (ledger entries, journal trace, lien summary, finance stats) in existing modules/routes
    status: pending
  - id: phase2-customer-wallet-kyc
    content: Implement Phase 2 customer 360 + admin wallet + KYC missing endpoints
    status: pending
  - id: phase3-compliance
    content: Implement Phase 3 compliance missing workflows (cases, STR, AML/sanctions/PEP/rules actions)
    status: pending
  - id: phase4-privacy-engineering
    content: Implement Phase 4 privacy and engineering operations endpoints
    status: pending
  - id: phase5-migration-hardening
    content: Apply migration/schema updates in existing migration files and verify permission/middleware coverage
    status: pending
isProject: false
---

# Missing API Endpoints (Proper Module Pattern)

## Scope and Constraints
- Implement **missing functionality only** (no compatibility alias routes).
- Keep route registration in existing domain route files under [`/Users/geeb/red-keep/personal/promeys/promeys-go/cmd/api/routes`](/Users/geeb/red-keep/personal/promeys/promeys-go/cmd/api/routes).
- Keep module structure flat (`models.go`, `errors.go`, `repository.go`, `service.go`, `handler.go`) in existing packages.
- Before each feature implementation, reference legacy behavior in [`/Users/geeb/red-keep/personal/promeys/promeys-api`](/Users/geeb/red-keep/personal/promeys/promeys-api); when no legacy implementation exists, define minimal stable contracts and seed-ready schema.
- If schema changes are required, edit existing migration files only (primarily [`/Users/geeb/red-keep/personal/promeys/promeys-go/migrations/000002_operations_system.up.sql`](/Users/geeb/red-keep/personal/promeys/promeys-go/migrations/000002_operations_system.up.sql) and down pair).

## Gap Groups to Implement
- **Finance/Banking**: ledger entries feed, journal trace, posting-rule versions, finance stats endpoint.
- **Risk/Wallet**: global wallet list/detail/transactions, lien global summary, risk limits list/detail, customer risk assessment.
- **Compliance**: AML close/escalate, sanctions escalate, PEP matches, AML rules, compliance cases (list/detail/create/note/close), STR list/detail/create.
- **KYC/Customer 360**: KYC customer status, KYC pending, request-documents action, customer subresource endpoints (wallets, activities, transactions).
- **Privacy (NDPR)**: DSR reject, privacy export, DPO contact, consent history endpoint.
- **Engineering Ops**: webhook logs/replay + idempotency explorer endpoints backed by existing inbox/outbox/state tables where possible.

## Legacy Reference Map (Must-check before coding)
- Webhook + idempotency patterns: [`/Users/geeb/red-keep/personal/promeys/promeys-api/src/infra/cbs/funding/webhook/webhook.service.ts`](/Users/geeb/red-keep/personal/promeys/promeys-api/src/infra/cbs/funding/webhook/webhook.service.ts), [`/Users/geeb/red-keep/personal/promeys/promeys-api/src/infra/kafka/mailbox/inbox/inbox.service.ts`](/Users/geeb/red-keep/personal/promeys/promeys-api/src/infra/kafka/mailbox/inbox/inbox.service.ts).
- KYC limits/status behavior: [`/Users/geeb/red-keep/personal/promeys/promeys-api/src/modules/kyc/kyc.service.ts`](/Users/geeb/red-keep/personal/promeys/promeys-api/src/modules/kyc/kyc.service.ts).
- Wallet transaction listing behavior: [`/Users/geeb/red-keep/personal/promeys/promeys-api/src/infra/cbs/wallet/handlers/read-transactions.ts`](/Users/geeb/red-keep/personal/promeys/promeys-api/src/infra/cbs/wallet/handlers/read-transactions.ts).
- For compliance cases/STR/risk limits where legacy is absent: design minimal explicit Go contracts and persistable schema with strict auditability.

## Phased Balanced Delivery

### Phase 1: Foundation + Finance/Risk slice
- Add missing read endpoints with no new table requirements first:
  - Ledger entries feed in [`/Users/geeb/red-keep/personal/promeys/promeys-go/internal/banking/ledger`](/Users/geeb/red-keep/personal/promeys/promeys-go/internal/banking/ledger) and route in [`/Users/geeb/red-keep/personal/promeys/promeys-go/cmd/api/routes/ledger.go`](/Users/geeb/red-keep/personal/promeys/promeys-go/cmd/api/routes/ledger.go).
  - Journal trace in [`/Users/geeb/red-keep/personal/promeys/promeys-go/internal/banking/journal`](/Users/geeb/red-keep/personal/promeys/promeys-go/internal/banking/journal) and route in [`/Users/geeb/red-keep/personal/promeys/promeys-go/cmd/api/routes/journal.go`](/Users/geeb/red-keep/personal/promeys/promeys-go/cmd/api/routes/journal.go).
  - Global lien summary in [`/Users/geeb/red-keep/personal/promeys/promeys-go/internal/banking/lien`](/Users/geeb/red-keep/personal/promeys/promeys-go/internal/banking/lien) and route in [`/Users/geeb/red-keep/personal/promeys/promeys-go/cmd/api/routes/lien.go`](/Users/geeb/red-keep/personal/promeys/promeys-go/cmd/api/routes/lien.go).
  - Finance stats endpoint via analytics/report composition in [`/Users/geeb/red-keep/personal/promeys/promeys-go/internal/operations/analytics`](/Users/geeb/red-keep/personal/promeys/promeys-go/internal/operations/analytics).

### Phase 2: Customer 360 + Wallet/Risk slice
- Implement admin wallet catalog endpoints in [`/Users/geeb/red-keep/personal/promeys/promeys-go/internal/banking/wallet`](/Users/geeb/red-keep/personal/promeys/promeys-go/internal/banking/wallet) (list, get, transactions).
- Implement customer subresource endpoints in [`/Users/geeb/red-keep/personal/promeys/promeys-go/internal/operations/customer`](/Users/geeb/red-keep/personal/promeys/promeys-go/internal/operations/customer):
  - `/customers/{id}/wallets`, `/customers/{id}/activities`, `/customers/{id}/transactions`.
- Extend KYC endpoints in [`/Users/geeb/red-keep/personal/promeys/promeys-go/internal/operations/kyc`](/Users/geeb/red-keep/personal/promeys/promeys-go/internal/operations/kyc):
  - customer status lookup, pending queue summary endpoint, request-documents action.

### Phase 3: Compliance core workflows
- Extend [`/Users/geeb/red-keep/personal/promeys/promeys-go/internal/compliance`](/Users/geeb/red-keep/personal/promeys/promeys-go/internal/compliance) with:
  - AML close/escalate actions.
  - sanctions escalate action.
  - PEP matches list.
  - AML rules list.
  - compliance case lifecycle (list/detail/create/add-note/close).
  - STR lifecycle (list/detail/create).
- Add/adjust route bindings in [`/Users/geeb/red-keep/personal/promeys/promeys-go/cmd/api/routes/compliance.go`](/Users/geeb/red-keep/personal/promeys/promeys-go/cmd/api/routes/compliance.go).

### Phase 4: Privacy + Engineering ops endpoints
- Extend [`/Users/geeb/red-keep/personal/promeys/promeys-go/internal/privacy`](/Users/geeb/red-keep/personal/promeys/promeys-go/internal/privacy):
  - DSR reject, export package endpoint, DPO endpoint, consent history endpoint.
- Implement engineering endpoints for feature flags/webhook logs/replay/idempotency explorer in appropriate operations/platform modules (prefer existing inbox/systemlog patterns before adding new modules).
- Register routes in existing route files or add focused route files only if a new domain module is introduced.

### Phase 5: Schema completion, hardening, and parity cleanup
- Update existing operations migration files with any missing tables/indexes needed for cases/STR/risk limits/flags/webhook logs/idempotency view model.
- Ensure role/permission guards align with existing permission model for each new action.
- Validate API response shapes against `promeys-console` type expectations; only then update console callers for remaining path-name mismatches.

## Implementation Pattern Checklist (per endpoint)
- Add models + validation params in module `models.go`.
- Add domain errors in `errors.go`.
- Add SQL in `repository.go` with pagination/filter defaults.
- Add business logic in `service.go` (auditable state transitions, actor attribution).
- Add HTTP handlers in `handler.go` using existing `httputil` helpers.
- Register route in the corresponding file under `cmd/api/routes` with proper permission middleware.
- Run compile/lint checks for touched packages and resolve diagnostics before phase completion.

## Delivery Notes
- Keep each phase independently shippable and reviewable.
- Preserve CBN-sensitive behavior (audit trail + maker-checker integration where action is privileged).
- Do not introduce cross-domain imports violating banking/operations separation.