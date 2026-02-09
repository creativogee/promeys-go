# Phase 2: Balance Check Hardening & Schedule Execution Safety

**Status:** COMPLETED
**Vulnerabilities Addressed:** VULN-002, VULN-003, VULN-011, VULN-013
**Schema Changes:** None
**Risk:** Moderate — changes financial operation flow but preserves all public API signatures

---

## Context

Phase 1 fixed 6 quick-win race conditions (VULN-004/005/006/007/010/012). Phase 2 addresses the remaining **CRITICAL** vulnerabilities that can cause financial overdrafts and duplicate operations, plus two related **MEDIUM** fixes.

---

## Implementation Order (dependency chain)

```
1. VULN-013  Exchange rate idempotency      (independent)
2. VULN-011  Journal PostTx method           (prerequisite for #3)
3. VULN-002  Pocket balance race condition   (depends on #2)
4. VULN-003  Schedule execution safety       (depends on #3)
```

---

## 1. VULN-013: Exchange Rate Idempotency (MEDIUM) ✅

**Problem:** `Create()` returns `ErrDuplicateRate` on unique violation. Callers get an error instead of the existing rate.

**File:** `internal/banking/exchange/service.go`

**Change:** In `Create()`, catch `ErrDuplicateRate` and return the existing rate via `s.getRate()`:

```go
rate, err := s.create(ctx, params)
if err != nil {
    if errors.Is(err, ErrDuplicateRate) {
        return s.getRate(ctx, params.Country, params.BaseCurrency, params.TargetCurrency, params.RateDate)
    }
    return nil, fmt.Errorf("create exchange rate: %w", err)
}
```

---

## 2. VULN-011: Journal `PostTx` Method (MEDIUM, prerequisite) ✅

**Problem:** `journal.Post()` always runs outside caller transactions. Pocket needs to post journal entries within a serializable tx.

**Files:**
- `internal/banking/journal/repository.go` — added `postTx(ctx, tx, params)`
- `internal/banking/journal/service.go` — added public `PostTx(ctx, tx, params)`

**Design:** `postTx()` is identical to `post()` but uses `tx.QueryRowContext()` instead of `s.db.QueryRowContext()`. Both `Post()` and `PostTx()` coexist — existing callers are unaffected.

---

## 3. VULN-002: Pocket Balance Race Condition (CRITICAL) ✅

**Problem:** `Withdraw()` reads balance, checks sufficiency, then posts journal — all outside a transaction. Two concurrent withdrawals can overdraw.

**Files:**
- `internal/banking/pocket/repository.go` — added `getBalanceForUpdate()`, `getByIDAndCustomerTx()`, `closeTx()`
- `internal/banking/pocket/service.go` — rewrote `Fund()`, `Withdraw()`, `Close()`

### repository.go additions

- **`getByIDAndCustomerTx(ctx, tx, id, customerID)`** — same as `getByIDAndCustomer()` but with `FOR UPDATE` lock and `tx.QueryRowContext()`.
- **`getBalanceForUpdate(ctx, tx, id)`** — same as `getBalance()` but with `FOR UPDATE` on the ledger subquery and `tx.QueryRowContext()`.
- **`closeTx(ctx, tx, id)`** — same as old `close()` but uses `tx.ExecContext()`.

### service.go changes

- **`Fund()`** — wrapped in `WithSerializableTx`: `getByIDAndCustomerTx` (FOR UPDATE) → `PostTx` within same tx.
- **`Withdraw()`** — wrapped in `WithSerializableTx`: `getByIDAndCustomerTx` (FOR UPDATE) → `getBalanceForUpdate` (FOR UPDATE) → `PostTx` within same tx.
- **`Close()`** — inlined withdrawal + close in single `WithSerializableTx`: `getByIDAndCustomerTx` → `getBalanceForUpdate` → `PostTx` (if balance > 0) → `closeTx`.

---

## 4. VULN-003: Schedule Execution Safety (CRITICAL) ✅

**Problem:** `executePocketSchedule()` calls `pocketService.Fund()` then records inbox separately. Worker crash between success and inbox = duplicate funding on redelivery.

**Files:**
- `cmd/worker/consumers.go` — added `db` + `redis` to `ConsumerRegistry`, added Redis lock + atomic inbox recording
- `cmd/worker/main.go` — passes `db` + `redisClient` to `NewConsumerRegistry`

### Three-layer defense

| Layer | Protects Against | Mechanism |
|-------|-----------------|-----------|
| Redis lock | Concurrent execution across workers | `SetNX` with 5-min TTL |
| Inbox check + atomic record | Redelivery after success | `isProcessed()` + `inbox.RecordTx()` |
| Journal `uq_je_reference` | All remaining edge cases | DB uniqueness constraint |

### consumers.go changes

1. Added `db *postgres.DB` and `redis *redis.Client` fields to `ConsumerRegistry`
2. Updated `NewConsumerRegistry` signature to accept `db` and `redis`
3. Rewrote `executePocketSchedule()`:
   - Acquires Redis lock (`SetNX` with key `promeys:schedule:lock:{idempotencyKey}`, 5-min TTL)
   - Executes pocket operation (Fund/Withdraw — these now handle their own serializable tx)
   - Atomically updates execution status + records inbox via `db.WithTx()` + `inbox.RecordTx()`
   - Best-effort `MarkExecuted` for schedule next-run
4. Updated `handleScheduleTriggered()` to skip inbox recording for pocket schedules (handled atomically inside `executePocketSchedule`)

### main.go changes

Passed `db` and `redisClient` to `NewConsumerRegistry()`.

---

## Verification

- [x] `make build` succeeds
- [x] `exchange.Create()` with duplicate params returns existing rate (not error)
- [x] `journal.PostTx()` exists alongside `journal.Post()` with `*postgres.Tx` param
- [x] `pocket.Withdraw()` uses `WithSerializableTx` + `FOR UPDATE` on balance
- [x] `pocket.Fund()` uses `WithSerializableTx` + `FOR UPDATE` on pocket row
- [x] `pocket.Close()` inlines withdrawal + close in single serializable tx
- [x] `ConsumerRegistry` has `db` and `redis` fields
- [x] `executePocketSchedule()` acquires Redis lock before executing
- [x] `executePocketSchedule()` records inbox atomically via `RecordTx()`
- [x] `handleScheduleTriggered()` skips double inbox recording for pocket schedules
- [x] All existing public API signatures unchanged
- [x] No new migrations needed
