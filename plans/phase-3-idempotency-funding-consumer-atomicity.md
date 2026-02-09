# Phase 3: Idempotency Infrastructure, Consumer Atomicity & Funding Persistence

**Status:** COMPLETED
**Vulnerabilities Addressed:** VULN-001, VULN-008, VULN-009
**Schema Changes:** None (transaction table already has all needed columns)
**Risk:** Moderate — adds new middleware, adds Tx methods to services, rewrites funding initiation flow

---

## Context

Phases 1–2 fixed 10 of 13 vulnerabilities. Phase 3 closes out the remaining three: **VULN-008** (HTTP idempotency middleware), **VULN-009** (consumer inbox atomicity), and **VULN-001** (funding module has no persistence). Together these eliminate all known idempotency and race condition vulnerabilities.

---

## Implementation Order

```
1. VULN-008  HTTP idempotency middleware       (independent, foundational)
2. VULN-001  Funding module persistence         (independent, CRITICAL)
3. VULN-009  Consumer inbox atomicity           (independent, targeted)
```

---

## 1. VULN-008: HTTP Idempotency Middleware (HIGH) ✅

**Problem:** No `Idempotency-Key` header support. Frontend retries / double-clicks can cause duplicate financial operations. CORS didn't allow the header. Global middleware chain at `routes.go:315` was discarded (`_ = middleware(mux)`).

### Files modified

| File | Changes |
|------|---------|
| `internal/platform/http/middleware.go` | Added `Idempotency-Key` to CORS headers; added `idempotencyRecorder` type; added `Idempotency()` middleware function |
| `cmd/api/routes/routes.go` | Changed `Register()` to return `http.Handler`; fixed middleware application; added idempotency middleware to chain |
| `cmd/api/main.go` | Uses returned `handler` from `Register()` instead of bare `mux` |

### How the middleware works

1. Only applies to POST/PUT/PATCH methods
2. If no `Idempotency-Key` header, passes through
3. Checks Redis cache for a previously cached response — returns it with `X-Idempotent-Replayed: true`
4. Acquires a processing lock via `SetNX` (30s TTL) — returns 409 Conflict if lock already held
5. Captures response via `idempotencyRecorder` (tees writes to buffer)
6. Caches response in Redis (24h TTL) for non-server-error responses (status < 500)
7. Cleans up lock after processing

---

## 2. VULN-001: Funding Module Persistence (CRITICAL) ✅

**Problem:** `Initiate()` generated a reference that was never persisted. `GetFundingStatus()` returned hardcoded mock data. `GetFundingDetails()` always returned `ErrFundingNotFound`. No webhook matching was possible.

### Files modified

| File | Changes |
|------|---------|
| `internal/banking/transaction/models.go` | Added `ProviderReference` and `Provider` fields to `CreateParams` |
| `internal/banking/transaction/repository.go` | Added `provider_reference, provider` columns to `create()` INSERT |
| `internal/banking/funding/models.go` | Added `ConsumerReference` field to `InitiateParams` |
| `internal/banking/funding/service.go` | Injected `*transaction.Service`; rewrote `Initiate()`, `GetFundingStatus()`, `GetFundingDetails()`; added helpers |
| `cmd/api/routes/routes.go` | Passes `transactionService` to `funding.NewService()` |

### Key changes

- **`NewService()`** now accepts `*transaction.Service` as third parameter
- **`Initiate()`** checks `ConsumerReference` for idempotency (returns existing transaction if found), then persists a transaction record with all metadata (virtual account details, redirect URLs, payment codes)
- **`GetFundingStatus()`** queries the transaction table by reference, verifies ownership, maps `transaction.Status` to `funding.Status`
- **`GetFundingDetails()`** extracts virtual account details from transaction metadata JSON
- **Helper methods added:** `transactionToInitiateResult()`, `getSenderInfo()`, `mapTransactionStatus()`, `getProvider()`, `persistFundingTransaction()`

---

## 3. VULN-009: Consumer Inbox Atomicity (HIGH) ✅

**Problem:** Across consumers, operations executed then inbox was recorded separately. A crash between the two would cause duplicate operations on redelivery.

### Risk triage

| Consumer | Risk | Action |
|----------|------|--------|
| Token refund | LOW | Gracefully handle `ErrDuplicateReference` (journal `uq_je_reference` already prevents duplicates) |
| Points earn | HIGH | Added `EarnTx()` + atomic inbox |
| Points redeem | HIGH | Added `RedeemTx()` + atomic inbox |
| Product sale/refund | MEDIUM | Added `TrackSaleTx()`/`TrackRefundTx()` + atomic inbox |
| Notification | LOW | Accept duplicates (no change) |
| Sponsor status | LOW | Phase 1 status guards make updates idempotent (no change) |
| Schedule execution | FIXED | Phase 2 already fixed (no change) |

### Files modified

| File | Changes |
|------|---------|
| `internal/banking/points/repository.go` | Added `earnPointsTx()`, `redeemPointsTx()` — same SQL but using external `*postgres.Tx` |
| `internal/banking/points/service.go` | Added public `EarnTx()`, `RedeemTx()` accepting `*postgres.Tx` |
| `internal/operations/product/repository.go` | Added `updateQuantityTx()`, `createMovementTx()`, `getProductQuantityTx()` |
| `internal/operations/product/service.go` | Added public `TrackSaleTx()`, `TrackRefundTx()` accepting `*postgres.Tx` |
| `cmd/worker/consumers.go` | Updated `handlePointsEarn`, `handlePointsRedeem`, `handleProduct`, `handleTokenExpired` |

### Pattern: Atomic inbox recording

For points and product consumers, the operation + inbox recording are wrapped in a single `db.WithTx()`:

```go
return r.db.WithTx(ctx, nil, func(tx *postgres.Tx) error {
    _, err := r.pointsService.EarnTx(ctx, tx, params)
    if err != nil {
        return err
    }
    return r.inbox.RecordTx(ctx, tx, kafka.RecordParams{
        Topic:          kafka.TopicPoints,
        IdempotencyKey: key,
        Status:         kafka.InboxStatusProcessed,
    })
})
```

The caller handlers (`handlePoints`, `handleProduct`) skip the outer `recordInbox()` when the inner handler already did atomic recording — same pattern as `handleScheduleTriggered` from Phase 2.

### Token refund: Graceful duplicate handling

Instead of adding Tx methods, the token refund consumer catches `journal.ErrDuplicateReference` and returns nil:

```go
if errors.Is(err, journal.ErrDuplicateReference) {
    r.logger.Info("token refund already posted (duplicate reference)", ...)
    return nil
}
```

---

## Verification Checklist

- [x] `make build` succeeds
- [x] `Idempotency-Key` header is in CORS allowed headers
- [x] Idempotency middleware returns cached response on duplicate `Idempotency-Key`
- [x] Idempotency middleware returns 409 on concurrent requests with same key
- [x] `routes.Register()` returns `http.Handler` and main.go uses it
- [x] `funding.NewService()` accepts `*transaction.Service`
- [x] `funding.Initiate()` creates a transaction record with `status = pending`
- [x] `funding.Initiate()` with same `ConsumerReference` returns existing transaction
- [x] `funding.GetFundingStatus()` queries transaction table by reference
- [x] `funding.GetFundingDetails()` extracts virtual account info from metadata
- [x] `transaction.CreateParams` has `ProviderReference` and `Provider` fields
- [x] `points.EarnTx()` and `RedeemTx()` exist with `*postgres.Tx` parameter
- [x] `product.TrackSaleTx()` and `TrackRefundTx()` exist with `*postgres.Tx` parameter
- [x] Points earn/redeem consumers use atomic inbox via `RecordTx()`
- [x] Product consumer uses atomic inbox via `RecordTx()`
- [x] Token refund consumer gracefully handles `ErrDuplicateReference`
- [x] All existing public API signatures unchanged (except `funding.NewService` and `routes.Register`)
- [x] No new migrations needed

---

## Summary: All 13 Vulnerabilities Resolved

| Phase | Vulnerabilities | Status |
|-------|----------------|--------|
| Phase 1 | VULN-004, 005, 006, 007, 010, 012 | COMPLETED |
| Phase 2 | VULN-002, 003, 011, 013 | COMPLETED |
| Phase 3 | VULN-001, 008, 009 | COMPLETED |
