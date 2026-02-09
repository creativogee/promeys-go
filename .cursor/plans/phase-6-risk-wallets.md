# Phase 6: Risk + Wallets/Pockets/Liens

**Goal**: Build the Risk workspace including Wallet Management, Lien lifecycle, Risk Limits Matrix, and Fraud Queue.

**Dependencies**: Phases 1-5 must be complete.

---

## Overview

This phase focuses on risk management and wallet operations. Risk officers need tools to monitor wallets, place and release liens, configure risk limits, and investigate fraud alerts.

---

## Workstream A: Backend API Verification

### A1. Wallet API (existing)
Verify these endpoints exist in `internal/banking/wallet`:
- `GET /api/v1/wallets` - List wallets with filters
- `GET /api/v1/wallets/:id` - Wallet details with balance
- `GET /api/v1/wallets/:id/transactions` - Wallet transaction history
- `GET /api/v1/wallets/:id/liens` - Active liens on wallet
- `POST /api/v1/wallets/:id/freeze` - Freeze wallet (maker-checker)
- `POST /api/v1/wallets/:id/unfreeze` - Unfreeze wallet (maker-checker)

### A2. Lien API (existing)
Verify these endpoints exist in `internal/banking/lien`:
- `GET /api/v1/liens` - List liens with filters
- `GET /api/v1/liens/:id` - Lien details
- `POST /api/v1/liens` - Create lien (maker-checker)
- `POST /api/v1/liens/:id/release` - Release lien (maker-checker)
- `GET /api/v1/liens/summary` - Lien summary stats

### A3. Risk API (existing or new)
Verify/create these endpoints:
- `GET /api/v1/risk/limits` - Risk limits configuration
- `POST /api/v1/risk/limits` - Update limits (maker-checker)
- `GET /api/v1/risk/fraud-queue` - Fraud alerts queue
- `POST /api/v1/risk/holds` - Place hold on transaction
- `GET /api/v1/risk/customer/:id/assessment` - Customer risk score

---

## Workstream B: Wallet Management

### B1. Wallet List
- Search by customer, wallet ID, currency
- Filters: Status (active, frozen, closed), Currency, Balance range
- Columns: Wallet ID, Customer, Currency, Available Balance, Current Balance, Status
- Quick view: Active liens count, recent transactions

### B2. Wallet Detail
- Header: Wallet ID, Customer info, Currency, Status
- Balance cards: Available vs Current (show lien impact)
- Transaction history with filters
- Active liens list
- Wallet actions: Freeze/Unfreeze (maker-checker)

### B3. Wallet Analytics
- Balance over time chart
- Transaction volume trends
- Inflow/outflow analysis

---

## Workstream C: Lien Management

### C1. Lien Queue
- List all liens: active, released, expired
- Filters: Status, Customer, Date range, Amount range
- Columns: Lien ID, Customer, Wallet, Amount, Reason, Status, Placed Date
- SLA indicators for review dates

### C2. Place Lien (Maker-Checker)
- Customer/Wallet selector
- Amount input with validation
- Reason code selection:
  - Fraud investigation
  - Compliance requirement
  - Customer request
  - Dispute/chargeback
  - Sanctions match
- Free-text notes
- Review date scheduling
- Submit for approval

### C3. Release Lien (Maker-Checker)
- Review lien details
- Release reason selection
- Submit for approval

### C4. Lien Detail View
- Full lien information
- Placement audit trail
- Related transactions
- Release history

---

## Workstream D: Risk Limits Matrix

### D1. Limits Configuration
- Configure limits by:
  - Customer tier (1, 2, 3)
  - Transaction type
  - Currency
- Limit types:
  - Daily transfer limit
  - Single transfer limit
  - Daily transaction count
  - Velocity threshold (X transactions in Y minutes)
  - Unusual pattern threshold

### D2. Limits Editor
- Matrix view: Tiers × Transaction Types
- Bulk edit capability
- Effective date scheduling
- Emergency override capability
- Publish workflow (maker-checker)

### D3. Limit Breach Log
- Historical view of limit breaches
- Customer, limit type, breach amount, timestamp
- Resolution status

---

## Workstream E: Fraud Queue

### E1. Fraud Alerts
- Real-time fraud alerts feed
- Alert types:
  - Velocity breach
  - Unusual pattern
  - Device/location anomaly
  - Card fraud
  - Account takeover
- Severity levels: Low, Medium, High, Critical

### E2. Alert Investigation
- Customer profile quick view
- Transaction pattern visualization
- Related alerts (same customer, same pattern)
- Risk score timeline

### E3. Alert Actions
- **Dismiss**: Mark as false positive
- **Confirm**: Create case, place hold
- **Escalate**: Send to senior risk officer
- **Hold**: Temporary transaction block

### E4. Risk Dashboard
- Fraud rate metrics
- Alert volume trends
- Top risk customers
- Resolution time averages

---

## Data Models (Console Types)

```typescript
// Wallet
export interface Wallet {
  id: string;
  customer_id: string;
  customer_name: string;
  currency: string;
  available_balance: string;
  current_balance: string;
  lien_amount: string;
  status: "active" | "frozen" | "closed";
  created_at: string;
  updated_at: string;
  pocket_count?: number;
}

export interface WalletTransaction {
  id: string;
  wallet_id: string;
  type: "credit" | "debit";
  amount: string;
  currency: string;
  description: string;
  reference: string;
  status: "pending" | "completed" | "failed";
  created_at: string;
}

// Lien
export type LienStatus = "active" | "released" | "expired";
export type LienReason = "fraud_investigation" | "compliance_requirement" | "customer_request" | "dispute" | "sanctions";

export interface Lien {
  id: string;
  wallet_id: string;
  customer_id: string;
  customer_name: string;
  amount: string;
  currency: string;
  reason: LienReason;
  reason_text: string;
  status: LienStatus;
  placed_by: string;
  placed_at: string;
  review_at?: string;
  released_by?: string;
  released_at?: string;
  release_reason?: string;
  related_transaction_id?: string;
}

export interface LienSummary {
  total_active: number;
  total_amount: string;
  by_currency: Record<string, string>;
  by_reason: Record<LienReason, number>;
}

// Risk Limits
export interface RiskLimit {
  id: string;
  customer_tier: 1 | 2 | 3;
  transaction_type: string;
  currency: string;
  daily_transfer_limit: string;
  single_transfer_limit: string;
  daily_transaction_count: number;
  velocity_threshold_count: number;
  velocity_threshold_minutes: number;
  effective_from: string;
  effective_to?: string;
  status: "draft" | "active" | "deprecated";
  version: number;
}

export interface LimitBreach {
  id: string;
  customer_id: string;
  limit_type: string;
  limit_value: string;
  breach_amount: string;
  currency: string;
  breached_at: string;
  transaction_id?: string;
  status: "open" | "resolved" | "escalated";
  resolution?: string;
}

// Fraud
export type FraudAlertSeverity = "low" | "medium" | "high" | "critical";
export type FraudAlertStatus = "open" | "under_investigation" | "confirmed" | "dismissed";
export type FraudAlertType = "velocity" | "pattern" | "device" | "location" | "card" | "ato";

export interface FraudAlert {
  id: string;
  type: FraudAlertType;
  severity: FraudAlertSeverity;
  status: FraudAlertStatus;
  customer_id: string;
  customer_name: string;
  transaction_id?: string;
  description: string;
  triggered_at: string;
  assigned_to?: string;
  resolved_at?: string;
  resolution?: "true_positive" | "false_positive";
  related_alerts?: string[];
}

// Customer Risk
export interface CustomerRiskAssessment {
  customer_id: string;
  overall_score: number;
  risk_level: "low" | "medium" | "high";
  factors: RiskFactor[];
  recommendations: string[];
  assessed_at: string;
}

export interface RiskFactor {
  name: string;
  score: number;
  weight: number;
  description: string;
}

// Filters
export interface WalletFilter {
  status?: Wallet["status"];
  currency?: string;
  customer_id?: string;
  search?: string;
  page?: number;
  per_page?: number;
}

export interface LienFilter {
  status?: LienStatus;
  reason?: LienReason;
  customer_id?: string;
  wallet_id?: string;
  date_from?: string;
  date_to?: string;
  page?: number;
  per_page?: number;
}

export interface FraudAlertFilter {
  type?: FraudAlertType;
  severity?: FraudAlertSeverity;
  status?: FraudAlertStatus;
  customer_id?: string;
  date_from?: string;
  date_to?: string;
  page?: number;
  per_page?: number;
}

// Actions
export interface CreateLienParams {
  wallet_id: string;
  amount: string;
  reason: LienReason;
  reason_text: string;
  review_at?: string;
}

export interface ReleaseLienParams {
  lien_id: string;
  reason: string;
}

export interface UpdateRiskLimitsParams {
  tier: number;
  transaction_type: string;
  currency: string;
  limits: Partial<RiskLimit>;
}

export interface ResolveFraudAlertParams {
  alert_id: string;
  resolution: "true_positive" | "false_positive";
  notes?: string;
}
```

---

## UI Components Needed

### New Components
- `WalletCard` - Balance display with lien impact
- `LienForm` - Place/Release lien forms
- `RiskLimitMatrix` - Editable limits grid
- `FraudAlertCard` - Alert with severity indicator
- `RiskScoreBadge` - Color-coded risk level
- `VelocityChart` - Transaction velocity visualization

---

## Exit Criteria

1. **Wallet Management**
   - [ ] Can list and search wallets
   - [ ] Wallet detail shows balances and liens
   - [ ] Can freeze/unfreeze wallets (maker-checker)

2. **Lien Management**
   - [ ] Can view all liens with filters
   - [ ] Can place liens (maker-checker)
   - [ ] Can release liens (maker-checker)
   - [ ] Lien audit trail visible

3. **Risk Limits**
   - [ ] Limits matrix configurable
   - [ ] Publishing uses maker-checker
   - [ ] Limit breach log accessible

4. **Fraud Queue**
   - [ ] Fraud alerts display with severity
   - [ ] Can investigate and resolve alerts
   - [ ] Can place holds on transactions

5. **General**
   - [ ] All privileged actions use maker-checker
   - [ ] Full audit trail
   - [ ] Responsive design
   - [ ] TypeScript strict mode passes
