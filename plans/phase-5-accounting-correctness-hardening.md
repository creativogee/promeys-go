# Phase 5: Accounting Correctness Hardening

**Status:** PLANNED
**Scope:** Core banking ledger correctness, sub-ledger conventions, reporting projections, posting-rule integrity, reversal lifecycle.
**Touched areas:** `migrations/000001_core_banking_system.up.sql`, `internal/banking/journal/*`, `internal/banking/posting/*`, `internal/banking/reconciliation/*`, `internal/operations/analytics/*`, posting rule seed JSON.
**Risk:** Medium-High — schema (constraints + view rewrites), function rewrites, sub-ledger sign-convention migration. Greenfield, so changes are made by editing migration in place.

---

## Context

A deep accounting audit established that:

- Double-entry posting is enforced (`post_journal_entry`, `validate_journal_entry_balance`, line check constraints).
- The general ledger is updated atomically via `trg_update_gl_on_posting`.
- Posting rules for transfer / funding / withdrawal / token / Geo Pay are balanced.
- The chart of accounts is well-typed.

But there are **real correctness defects in reporting, reconciliation, sub-ledger conventions, posting symmetry, and reversal lifecycle** that prevent the system from being audit-ready. This phase fixes them all.

This is a greenfield project: we **do not introduce new migration files** and **do not use `ALTER TABLE` where the original `CREATE TABLE` can be edited** (per `CLAUDE.md`). We rewrite the affected sections of `migrations/000001_core_banking_system.up.sql` in place.

---

## Objectives

1. **Trial balance** must balance (debits = credits) in both the SQL view and the verifier function.
2. **Wallet reconciliation** must match GL control accounts to sub-ledger sums for *every* sub-ledger and *every* currency.
3. **Posting rule reversibility** must be symmetric — every fee credited on the forward leg is clawed back on the reversal leg.
4. **Sub-ledger sign convention** must align with standard banking semantics (credit = funds in, debit = funds out) and remove the hard-coded account-prefix flip in `post_journal_entry`.
5. **Posting integrity** must be guarded so a future rule cannot silently target the wrong sub-ledger.
6. **Reversal lifecycle** must be implementable through code (`journal.Reverse(...)`), not only describable in schema.
7. **Period accounting** must use `posting_date`, not `created_at`, so back-dated entries report in the correct period.
8. **Cosmetic + structural cleanup**: missing CHECK on `customer_pocket_ledger`, audit on `journal_entry_line`, zero/zero conditional line filtering.

Out of scope (will be follow-up phases): formal period close, multi-currency revaluation, opening-balance carry-forward.

---

## Implementation Order

The phases are independent enough to merge in order without code freezes between them, but should land in this order so reconciliation passes are meaningful while we fix conventions.

### A. Reporting projections

#### A1. Rewrite `trial_balance` view

**Defect (B1):** Branches use `normal_balance` to route values into debit/credit columns, so every credit-normal account in its normal state is bucketed into the debit column. Trial balance can never balance.

**Fix:** Sign-based routing only. `normal_balance` becomes diagnostic, not classifier.

```sql
CREATE OR REPLACE VIEW trial_balance AS
SELECT
  gl.account_code,
  coa.account_name,
  coa.account_type,
  coa.account_class,
  coa.normal_balance,
  CASE WHEN gl.net_balance >= 0 THEN gl.net_balance     ELSE 0 END AS debit_balance,
  CASE WHEN gl.net_balance <  0 THEN ABS(gl.net_balance) ELSE 0 END AS credit_balance,
  CASE
    WHEN coa.normal_balance = 'debit'  AND gl.net_balance < 0 THEN TRUE
    WHEN coa.normal_balance = 'credit' AND gl.net_balance > 0 THEN TRUE
    ELSE FALSE
  END AS abnormal_balance,
  gl.net_balance,
  gl.transaction_count,
  gl.last_updated_at
FROM general_ledger gl
JOIN chart_of_account coa ON coa.account_code = gl.account_code
WHERE coa.is_active = TRUE
ORDER BY gl.account_code;
```

#### A2. Rewrite `verify_trial_balance()` function

Same sign-based logic. Also returns abnormal-balance count for monitoring.

```sql
CREATE OR REPLACE FUNCTION verify_trial_balance()
RETURNS JSONB AS $$
DECLARE
  v_total_debits  DECIMAL(20,2);
  v_total_credits DECIMAL(20,2);
  v_diff DECIMAL(20,2);
  v_abnormal INT;
  v_account_count INT;
BEGIN
  SELECT
    COALESCE(SUM(CASE WHEN net_balance >= 0 THEN net_balance     ELSE 0 END), 0),
    COALESCE(SUM(CASE WHEN net_balance <  0 THEN ABS(net_balance) ELSE 0 END), 0),
    COUNT(*)
  INTO v_total_debits, v_total_credits, v_account_count
  FROM general_ledger gl
  JOIN chart_of_account coa ON coa.account_code = gl.account_code
  WHERE coa.is_active = TRUE;

  SELECT COUNT(*) INTO v_abnormal
  FROM general_ledger gl
  JOIN chart_of_account coa ON coa.account_code = gl.account_code
  WHERE coa.is_active = TRUE
    AND ((coa.normal_balance = 'debit'  AND gl.net_balance < 0)
      OR (coa.normal_balance = 'credit' AND gl.net_balance > 0));

  v_diff := ABS(v_total_debits - v_total_credits);
  RETURN jsonb_build_object(
    'is_balanced', v_diff < 0.01,
    'total_debits', v_total_debits,
    'total_credits', v_total_credits,
    'difference', v_diff,
    'account_count', v_account_count,
    'abnormal_balance_count', v_abnormal,
    'timestamp', NOW()
  );
END;
$$ LANGUAGE plpgsql;
```

#### A3. Confirm `balance_sheet` and `income_statement` views

Already rewritten earlier in this session. Re-validate:

- `balance_sheet`: signed-magnitude per `normal_balance`, rolls up by `(account_type, account_class)`.
- `income_statement`: positive revenue/expense magnitudes; `net_income = revenue - expense`.

Add a comment header noting these views read **point-in-time GL balances**, not period activity. Period activity belongs in the analytics and reports modules.

### B. Reconciliation

#### B1. Fix `reconcile_customer_wallets()` — sign + grouping + currency

**Defects (B2, B3):**

- Compares signed GL `net_balance` (negative for credit-normal `2.01.001`) to positive `SUM(balance_after)` from the sub-ledger → always 2× off.
- Sub-ledger group key `customer_id` loses one wallet per multi-currency customer.
- No per-currency comparison.

**Fix:**

1. Convert GL value into a positive liability magnitude (`-net_balance` for credit-normal). Validate via `normal_balance` and reject if account is unexpectedly debit-normal.
2. Group sub-ledger by `customer_wallet_id` (the stable per-wallet anchor), then aggregate per `currency`.
3. Compare per-currency, return a JSONB array; overall `matched` is AND of all currency matches.
4. Same shape applies to business and pocket — covered in B2 and B3 below.

```sql
CREATE OR REPLACE FUNCTION reconcile_customer_wallets(p_recon_date DATE DEFAULT CURRENT_DATE)
RETURNS JSONB AS $$
DECLARE
  v_results JSONB := '[]'::jsonb;
  v_overall_matched BOOLEAN := TRUE;
  rec RECORD;
BEGIN
  FOR rec IN
    WITH gl AS (
      SELECT currency, -net_balance AS gl_balance
      FROM general_ledger
      WHERE account_code = '2.01.001'
    ),
    latest_per_wallet AS (
      SELECT DISTINCT ON (customer_wallet_id) customer_wallet_id, currency, balance_after
      FROM customer_wallet_ledger
      ORDER BY customer_wallet_id, id DESC
    ),
    sub AS (
      SELECT currency, COALESCE(SUM(balance_after), 0) AS sub_balance
      FROM latest_per_wallet
      GROUP BY currency
    )
    SELECT
      COALESCE(gl.currency, sub.currency) AS currency,
      COALESCE(gl.gl_balance, 0)        AS gl_balance,
      COALESCE(sub.sub_balance, 0)      AS sub_balance
    FROM gl
    FULL OUTER JOIN sub USING (currency)
  LOOP
    DECLARE
      v_diff DECIMAL(20,2) := ABS(rec.gl_balance - rec.sub_balance);
      v_matched BOOLEAN := v_diff < 0.01;
    BEGIN
      v_overall_matched := v_overall_matched AND v_matched;
      v_results := v_results || jsonb_build_object(
        'currency', rec.currency,
        'gl_balance', rec.gl_balance,
        'subledger_balance', rec.sub_balance,
        'difference', v_diff,
        'matched', v_matched
      );
    END;
  END LOOP;

  RETURN jsonb_build_object(
    'reconciliation_id', 'RECON_CW_' || TO_CHAR(p_recon_date, 'YYYYMMDD'),
    'control_account', '2.01.001',
    'matched', v_overall_matched,
    'currencies', v_results,
    'timestamp', NOW()
  );
END;
$$ LANGUAGE plpgsql;
```

#### B2. Add `reconcile_business_wallets()` (parallel to customer)

Control account `2.01.002`, group by `business_wallet_id`, same shape.

#### B3. Add `reconcile_pocket_wallets()`

Control account `2.01.003`, group by `customer_pocket_id`. Must be created — currently absent.

#### B4. Wire into `run_daily_reconciliations()`

Add the new functions to the daily runner; `overall_status` is `PASS` only if every sub-ledger reconciliation matches AND `verify_trial_balance` is balanced.

### C. Posting symmetry

#### C1. Funding reversal must claw back fee revenue and clear fee leg of cash-in-transit

**Defect (B4):** `funding.bank_account.reversed` only reverses principal. Fee revenue and fee cash-in-transit remain after reversal.

**Fix:** Add two lines to the rule (driven by `sender_fee_amount > 0`):

```jsonc
// DR revenue (claw back)
{ "condition": "{{ sender_fee_amount > 0 }}",
  "account_code": "4.01.001",
  "debit_amount": "{{ sender_fee_amount }}",
  "ledger_targets": ["fee"],
  "is_fee_reversal": true,
  "line_narration": "..." },

// CR cash in transit (clear fee leg)
{ "condition": "{{ sender_fee_amount > 0 }}",
  "account_code": "1.01.002",
  "credit_amount": "{{ sender_fee_amount }}",
  "line_narration": "..." }
```

Verify the posting still balances algebraically when `sender_fee_amount > 0`:

| Leg | DR | CR |
|---|---|---|
| Customer/business wallet | A | — |
| Cash in transit (principal) | — | A |
| Revenue (claw back) | F | — |
| Cash in transit (fee) | — | F |
| **Total** | **A + F** | **A + F** ✓ |

#### C2. Audit every reversal-style rule for the same pattern

For every `*.reversed` / `*.reversal` posting rule, ensure:

- All forward fee credits to revenue have a matching DR on reversal.
- All forward stamp duty credits to revenue have a matching DR on reversal.
- All forward credits to suspense have a matching DR on reversal.

Targets to audit: `funding.bank_account.reversed`, `token.expiration_refund` (if present), withdrawal cancel/refund flows, Geo Pay refund flows. Each one gets reviewed and patched in this phase.

#### C3. `fee_ledger` reversal entry on reversal postings

`post_journal_entry` records a `fee_ledger` row when a forward line credits revenue with `ledger_targets ⊇ ['fee']`. On reversal, the same function path will create a *second* `fee_ledger` row (because the reversal also targets `fee` to balance). We need either:

- Mark the reversal `fee_ledger` row as `collection_status = 'reversed'` and link to the original via `reversed_fee_id`, or
- Skip `fee_ledger` insertion when the line is a reversal (preferred — fee_ledger should reflect *net* collected fees, and a reversal should logically delete the row, but for audit we keep both with status).

Decision (accepted): **keep both rows, mark the new one `reversed`, link via new column `reversed_fee_id BIGINT`** (mirrors `journal_entry.reversed_entry_id`). Also extend the `collection_status` CHECK enum to include `'reversed'` so it stays distinct from the existing `'refunded'` (customer goodwill / dispute refund). Edit `fee_ledger` `CREATE TABLE` in place.

### D. Sub-ledger sign-convention alignment

#### D1. Flip `customer_wallet_ledger` and `business_wallet_ledger` to banking convention

**Defect (B5):** Today both use `balance_after = balance_before + debit - credit` (asset-style, opposite of standard banking). `post_journal_entry` papers over this with a hard-coded swap of debit/credit when `account_code LIKE '2.01.001%'` (and `2.01.002%`).

**Fix:** Adopt the standard banking convention (credit = funds in) for liability sub-ledgers:

- Edit `chk_cwl_balance_calculation` to: `balance_after = balance_before + credit_amount - debit_amount`.
- Same for `chk_bwl_balance_calculation`.
- Remove the `IF v_line_account_code LIKE '2.01.001%' THEN swap` block in `post_journal_entry` for `customer_wallet`.
- Remove the corresponding `2.01.002%` block for `business_wallet`.
- Pocket ledger already uses this convention; add the missing CHECK constraint:
  `CONSTRAINT chk_cpl_balance_calculation CHECK (balance_after = balance_before + credit_amount - debit_amount)`.

After this change, a customer deposit posts `CR 2.01.001 100` in the GL **and** `credit_amount = 100` in the customer wallet sub-ledger — same direction, same word, no surprise for auditors.

#### D2. Update Go consumers of wallet ledger debit/credit

Search and update any Go service that reads `customer_wallet_ledger.debit_amount` / `credit_amount` and assumes the asset-style convention. Likely candidates:

- `internal/banking/statement/*` — statement rendering must label "credit" as "money in" to the customer.
- `internal/banking/wallet/*` — any balance derivation that doesn't go through `get_customer_wallet_balances`.
- `internal/banking/transaction/handler.go` — ensure displayed direction matches new convention.
- `internal/banking/reconciliation/*` — sub-ledger summing already uses `balance_after`, unaffected.

`get_customer_wallet_balances()` SQL function (if it derives from the sub-ledger by direction) — re-read and patch if needed.

#### D3. Frontend / API contract

If `promeys-console` or `promeys-app` displays raw `debit_amount` / `credit_amount` on transaction lists, audit the labels. Likely we already use a transformed `direction` field; if not, this is the time to introduce one in API responses (`direction: "credit" | "debit"`, `amount: decimal`) and never expose raw legs to the client.

### E. Posting integrity guards

#### E1. Constrain `ledger_targets` to matching account prefixes

**Defect (B6):** Today `post_journal_entry` will happily route any account onto any sub-ledger if `ledger_targets` says so.

**Fix:** Add validation at the top of the per-line block in `post_journal_entry`:

```sql
IF v_ledger_targets @> '["customer_wallet"]'::jsonb
   AND v_line_account_code NOT LIKE '2.01.001%' THEN
  RETURN jsonb_build_object('success', false, 'error',
    format('customer_wallet ledger target requires account_code starting with 2.01.001 (got %s)', v_line_account_code));
END IF;

-- same for business_wallet ↔ 2.01.002, customer_pocket ↔ 2.01.003
```

Or, cleaner: introduce a small mapping table `ledger_target_account_prefix(target VARCHAR, prefix VARCHAR)` and check via subquery so future additions don't require code changes.

For this phase, hard-code the three known mappings — they are part of the chart-of-accounts contract, not tunable runtime data.

#### E2. `BuildEntryLines` must filter zero/zero lines

In Go (`internal/banking/posting/service.go`), after evaluating each conditional template:

- If a line ends with both `debit_amount = 0` and `credit_amount = 0`, drop it.
- Today, if a `condition` resolves to a falsy / empty value, the template engine may still emit the line.

This prevents `chk_jel_one_side_only` from rejecting an otherwise-valid posting and avoids surprise rule misfires.

### F. Reversal posting path

#### F1. Extend `post_journal_entry` to accept reversal context

Add two parameters:

```sql
p_is_reversal BOOLEAN DEFAULT FALSE,
p_reversed_entry_id BIGINT DEFAULT NULL,
p_reversal_reason TEXT DEFAULT NULL
```

Insert into `journal_entry` setting `is_reversal`, `reversed_entry_id`, `reversal_reason`. Existing constraint `chk_je_reversal_link` already enforces consistency.

#### F2. Add `journal.Reverse(ctx, params)` Go method

In `internal/banking/journal/service.go`:

- Load the original entry by ID.
- Reject if `status != 'posted'` or already reversed (look up by `reversed_entry_id`).
- Build new lines that swap debits and credits (a true reversal): for each original line, emit a line on the same `account_code` with `debit_amount := original.credit_amount` and `credit_amount := original.debit_amount`.
- Preserve `customer_id`, `business_id`, `country`, `currency`, `ledger_targets` (this matters: the reversal must hit the same sub-ledgers).
- Call `post_journal_entry` with `p_is_reversal = TRUE`, `p_reversed_entry_id = original.id`, and a fresh `reference` (e.g. `original.reference + '-REV'`).
- Persist linkage; emit Kafka event `journal.entry.reversed`.

#### F3. Update `fee_ledger` insert behaviour for reversals

When `post_journal_entry` is invoked with `p_is_reversal = TRUE`, the `fee_ledger` insert path inserts a row with `collection_status = 'reversed'` and `reversed_fee_id` set (looking up the original by `journal_entry_id = p_reversed_entry_id` AND same `revenue_account_code`).

#### F4. Audit trigger on `journal_entry_line`

Currently `journal_entry`, `chart_of_account`, and `general_ledger` have `audit_trigger_func` triggers. Add the same on `journal_entry_line` for forensic completeness, since lines are the actual money-movers.

### G. Period accounting

#### G1. Use `posting_date` (not `created_at`) for P&L

In `internal/operations/analytics/repository.go`, replace `je.created_at >= $1 AND je.created_at <= $2` with `je.posting_date >= $1::date AND je.posting_date <= $2::date` in the period-revenue/period-expense block.

In any banking report that scopes to a period (`internal/banking/report/*`), audit and standardize on `posting_date`.

Update parameter parsing in `analytics.Handler.GetFinanceStats` to accept `period_start`/`period_end` as **dates** (not RFC3339 timestamps) — easier and unambiguous for finance teams.

#### G2. Keep `income_statement` view as point-in-time

Document in the migration comment header that `income_statement` is **since-open** (no period close yet). Period P&L is the Go-side projection. Add a TODO marker for the period-close phase.

### H. Misc cleanup

- **H1.** Add `chk_cpl_balance_calculation CHECK (balance_after = balance_before + credit_amount - debit_amount)` on `customer_pocket_ledger` (currently absent).
- **H2.** Remove the inverted-convention swap blocks in `post_journal_entry` (was D1) and replace any prefix special-case with the validation guard in E1.
- **H3.** Confirm `transfer.service.go` still uses `WithSerializableTx` (already verified). Add code comment explaining why.
- **H4.** Update workspace rule `.cursor/rules/workspace.mdc` with a one-liner: "After editing any banking posting rule, re-run `verify_trial_balance` and `run_daily_reconciliations` against a smoke-test database."

---

## File Inventory

### SQL — `migrations/000001_core_banking_system.up.sql` (edited in place)

- `chk_cwl_balance_calculation` (flip)
- `chk_bwl_balance_calculation` (flip)
- `customer_pocket_ledger` add `chk_cpl_balance_calculation`
- `fee_ledger` add `reversed_fee_id` column + FK; extend `collection_status` CHECK to include `'reversed'`
- `audit_trigger_func` trigger on `journal_entry_line`
- `update_gl_balance` — unchanged
- `post_journal_entry` — sign-convention swap removed, ledger-target guards added, reversal params added, fee_ledger reversal handling added
- `verify_trial_balance` — sign-based logic
- `reconcile_customer_wallets` — sign + grouping + per-currency
- `reconcile_business_wallets` — new, parallel to customer
- `reconcile_pocket_wallets` — new
- `run_daily_reconciliations` — extended runner
- `trial_balance` view — sign-based logic, abnormal flag
- `balance_sheet`, `income_statement` views — confirm earlier edits, add comment headers
- Posting rule seeds — `funding.bank_account.reversed` patched; any other reversal rule audited and patched

### Go — services

- `internal/banking/journal/service.go` — `Reverse(ctx, params)` method
- `internal/banking/journal/repository.go` — query passing reversal params to `post_journal_entry`
- `internal/banking/journal/models.go` — `ReverseParams`, `ReverseResult`
- `internal/banking/posting/service.go` — drop zero/zero lines after template evaluation
- `internal/banking/statement/*` — re-label sub-ledger DR/CR after D1
- `internal/banking/wallet/*` — re-derive any balance helpers that read raw DR/CR (likely none)
- `internal/banking/transaction/handler.go` — ensure `direction` reflects new convention
- `internal/banking/reconciliation/*` — wire to new control-account-aware reconcile functions
- `internal/operations/analytics/repository.go` — switch period filter to `posting_date`
- `internal/operations/analytics/handler.go` — accept dates for `period_start`/`period_end`

### Frontend — `promeys-console`

- `src/types/finance.ts` — if needed, surface `direction` on transaction line items.
- Period filters on finance / reports pages — accept dates.

---

## Verification

1. **Unit-style SQL probes** (run in a clean local DB after migrations):
   - Insert a simple deposit: `CR 2.01.001 100, DR 1.01.001 100`. Then `SELECT * FROM trial_balance` must show `100` in `credit_balance` for `2.01.001` and `100` in `debit_balance` for `1.01.001`. `verify_trial_balance()` returns `is_balanced = TRUE`.
   - `reconcile_customer_wallets()` returns `matched = TRUE` and `gl_balance = subledger_balance = 100` for `NGN`.
   - Customer wallet ledger row has `credit_amount = 100`, `balance_after = 100`. (Banking convention restored.)
2. **Multi-currency probe**: open USD wallet for the same customer, fund `USD 50`. Reconcile returns one entry per currency, each matched.
3. **Reversal probe**: post a transfer, then call `journal.Reverse`. Trial balance still balanced. `fee_ledger` shows the original row plus a reversed row linked via `reversed_fee_id`. GL net change = 0 across both events.
4. **Funding reversal probe**: drive `funding.bank_account.initiated` then `funding.bank_account.reversed`. After reversal, `4.01.001` net = 0, `1.01.002` net = 0, customer wallet balance back to pre-funding value.
5. **Misrouted ledger target probe**: hand-craft a posting rule that targets `customer_wallet` on a `4.01.001` line. Posting must fail with the new guard error.
6. **Period probe**: post a journal with `posting_date = yesterday`, then call `GetFinanceStats(period_start=yesterday, period_end=yesterday)`. Returns the activity. With `period_start=today, period_end=today`, does not.
7. **`go build ./...`** clean.
8. **`pnpm exec tsc --noEmit`** clean in `promeys-console`.

No automated tests will be added in this phase per project rule (`CLAUDE.md` — "DO NOT write tests for now"). The probes above are manual smoke checks during merge.

---

## Sequencing & Rollout

This is greenfield: drop and re-run migrations between phases when convenient. Recommended landing order:

1. **A** (reporting) — pure projection, lowest risk, fastest payoff.
2. **B** (reconciliation) — depends on A's sign convention being clean; high payoff for ops.
3. **E1, E2, H1** (posting integrity guards + missing CHECK) — small, isolated.
4. **C** (reversal symmetry) — must precede F (reversal posting path) so reversals are correct end-to-end.
5. **D** (sub-ledger convention flip) — deepest change; do once C and E are landed so reversals also use the new convention.
6. **F** (reversal posting path) — last big behavior change.
7. **G** (period accounting) — small backend + frontend touch.
8. **H** (cleanup, comments, workspace rule).

Each step ends with `make build && make migrate-down && make migrate-up && make seed` and a manual smoke run of the verification probes from the previous section.

---

## Definition of Done

- `verify_trial_balance()` returns `is_balanced = TRUE` after representative postings.
- All sub-ledger reconciliations match per currency.
- Every reversal rule has symmetric counter-postings; reversal of any rule yields zero net GL change.
- Posting `customer_wallet`/`business_wallet`/`customer_pocket` ledger targets is rejected for non-matching account prefixes.
- `customer_wallet_ledger` and `business_wallet_ledger` follow standard banking convention (credit = in, debit = out).
- `journal.Reverse(...)` exists, posts with `is_reversal = TRUE`, links `reversed_entry_id`, and produces a balanced reversal journal.
- Period analytics queries scope by `posting_date`.
- `journal_entry_line` has audit trigger.
- All Go and TypeScript builds clean. Workspace rule mentions verification commands.
