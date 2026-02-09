# Phase 5: Finance Workspace

**Goal**: Build the complete finance control plane including General Ledger, Journal Entry Explorer, Posting Rules, Fee Configuration, and Financial Reports.

**Dependencies**: Phases 1-4 must be complete.

---

## Overview

This phase focuses on financial control and reporting. Finance officers need tools to view and manage the chart of accounts, explore journal entries, configure posting rules, manage fees and pricing, and generate financial reports.

---

## Workstream A: Backend API Verification

### A1. Ledger API (existing)
Verify these endpoints exist in `internal/banking/ledger`:
- `GET /api/v1/ledger/accounts` - Chart of accounts
- `GET /api/v1/ledger/accounts/:code` - Account details with balance
- `GET /api/v1/ledger/accounts/:code/entries` - GL entries for account
- `GET /api/v1/ledger/trial-balance` - Trial balance report
- `GET /api/v1/ledger/balance-sheet` - Balance sheet

### A2. Journal API (existing)
Verify these endpoints exist in `internal/banking/journal`:
- `GET /api/v1/journal/entries` - List journal entries
- `GET /api/v1/journal/entries/:id` - Journal entry details with lines
- `GET /api/v1/journal/entries/:id/trace` - Full transaction trace
- `POST /api/v1/journal/entries` - Create manual entry (maker-checker)

### A3. Posting Rules API (existing)
Verify these endpoints exist in `internal/banking/posting`:
- `GET /api/v1/posting/rules` - List posting rules
- `GET /api/v1/posting/rules/:id` - Rule details with versions
- `POST /api/v1/posting/rules` - Create rule (maker-checker)
- `POST /api/v1/posting/rules/:id/publish` - Publish rule (maker-checker)

### A4. Fee Configuration API (existing)
Verify these endpoints exist in `internal/banking/fee`:
- `GET /api/v1/fees/configs` - List fee configurations
- `GET /api/v1/fees/configs/:id` - Fee config details
- `POST /api/v1/fees/configs` - Create fee config (maker-checker)
- `POST /api/v1/fees/configs/:id/publish` - Publish config (maker-checker)
- `GET /api/v1/fees/simulate` - Fee simulator

---

## Workstream B: General Ledger UI

### B1. Chart of Accounts
- Tree/hierarchy view of all GL accounts
- Columns: Code, Name, Type, Category, Balance, Status
- Account types: Asset, Liability, Equity, Revenue, Expense
- Expand/collapse for parent/child relationships
- Search by code or name

### B2. Account Detail View
- Account header: Code, Name, Type, Parent Account
- Current balance (debit/credit)
- Period activity summary
- Recent entries table
- Drill-down to journal entries

### B3. GL Entry Explorer
- Table of all GL entries
- Filters: Date range, Account, Entry type, Amount range
- Columns: Entry ID, Date, Account, Debit, Credit, Description
- Double-entry view (show both sides of transaction)
- Export to CSV/Excel

### B4. Trial Balance
- Period selector (month, quarter, year)
- Opening balance, Period activity, Closing balance
- Debit/Credit totals (must match)
- Draggable columns for custom view
- Export options

---

## Workstream C: Journal Entry Explorer

### C1. Journal Entry List
- Search by reference, description, ID
- Filters: Date range, Status, Type, Amount
- Columns: Entry ID, Date, Reference, Total Debit, Total Credit, Status, Created By
- Status indicators: Posted, Pending, Reversed
- Color coding for imbalances (shouldn't happen)

### C2. Journal Entry Detail
- Header: Entry ID, Date, Reference, Description, Status
- Lines table: Account Code, Account Name, Debit, Credit, Description
- Visual balance indicator (debits = credits)
- Created by, Approved by, Posted at timestamps
- Related entries (if reversal chain)

### C3. Transaction Trace
- Visual flow diagram
- Path: Journal Entry → GL Postings → Wallet Ledger → Outbox → Kafka
- Status at each step
- Error indicators with retry options
- Click to view details at each step

### C4. Manual Journal Entry (Maker-Checker)
- Form for creating manual entries
- Dynamic line addition (minimum 2 lines)
- Real-time balance validation (debits must equal credits)
- Account search dropdown
- Reason code and description
- Submit for approval (creates action request)

---

## Workstream D: Posting Rules

### D1. Rules Catalog
- List of all posting rules
- Columns: Rule Name, Type, Status, Version, Last Published
- Status: Draft, Testing, Active, Deprecated
- Search and filter by type

### D2. Rule Editor
- Rule name and description
- Trigger conditions (event types, amount thresholds)
- Debit/Credit account mappings
- Priority and override settings
- Test mode toggle
- Version history

### D3. Rule Publishing (Maker-Checker)
- Publish button creates action request
- Diff view showing changes from previous version
- Staged rollout option (percentage or specific users)
- Rollback capability

### D4. Rule Testing
- Simulator: input transaction, see resulting postings
- Test cases with expected results
- Batch test runner

---

## Workstream E: Fee Configuration

### E1. Fee Catalog
- List of all fee types
- Columns: Fee Name, Type, Amount/Rate, Currency, Status
- Types: Flat, Percentage, Tiered, Hybrid
- Search and filter

### E2. Fee Editor
- Fee name and code
- Calculation type selector
- Amount/Rate configuration
- Currency selection
- Minimum/maximum caps
- Applicable transaction types
- Customer tier exceptions

### E3. Fee Publishing (Maker-Checker)
- Publish workflow with approval
- Effective date scheduling
- Diff from previous version
- Emergency rate changes (expedited approval)

### E4. Fee Simulator
- Input: Transaction type, Amount, Customer tier
- Output: Calculated fee breakdown
- Compare with previous rates
- Export fee schedule

---

## Workstream F: Financial Reports

### F1. Balance Sheet
- Assets, Liabilities, Equity sections
- Current period vs Previous period
- Drill-down to account details
- Export to PDF/Excel

### F2. Income Statement (P&L)
- Revenue, Expenses, Net Income
- Period comparison (MoM, YoY)
- Trend charts
- Export options

### F3. Cash Flow Statement
- Operating, Investing, Financing activities
- Direct and indirect method views
- Period comparison

### F4. Custom Reports
- Report builder interface
- Select accounts, date ranges, grouping
- Save custom report templates
- Scheduled report generation
- Email delivery

---

## Data Models (Console Types)

```typescript
// Ledger
interface GLAccount {
  code: string;
  name: string;
  type: "asset" | "liability" | "equity" | "revenue" | "expense";
  category: string;
  parent_code?: string;
  level: number;
  balance: string;
  debit_balance: string;
  credit_balance: string;
  status: "active" | "inactive";
  children?: GLAccount[];
}

interface GLEntry {
  id: string;
  account_code: string;
  account_name: string;
  entry_date: string;
  journal_entry_id: string;
  debit_amount: string;
  credit_amount: string;
  description: string;
  running_balance: string;
  created_at: string;
}

interface TrialBalance {
  account_code: string;
  account_name: string;
  account_type: string;
  opening_balance_debit: string;
  opening_balance_credit: string;
  period_debit: string;
  period_credit: string;
  closing_balance_debit: string;
  closing_balance_credit: string;
}

// Journal
interface JournalEntry {
  id: string;
  entry_date: string;
  reference: string;
  description: string;
  total_debit: string;
  total_credit: string;
  status: "posted" | "pending" | "reversed";
  created_by: string;
  approved_by?: string;
  posted_at?: string;
  lines: JournalEntryLine[];
}

interface JournalEntryLine {
  id: string;
  account_code: string;
  account_name: string;
  debit_amount: string;
  credit_amount: string;
  description: string;
}

// Posting Rules
interface PostingRule {
  id: string;
  name: string;
  description: string;
  event_type: string;
  status: "draft" | "testing" | "active" | "deprecated";
  version: number;
  priority: number;
  conditions: PostingCondition[];
  postings: PostingMapping[];
  created_at: string;
  updated_at: string;
  published_at?: string;
}

interface PostingCondition {
  field: string;
  operator: "equals" | "greater_than" | "less_than" | "contains";
  value: string;
}

interface PostingMapping {
  debit_account: string;
  credit_account: string;
  amount_source: "transaction_amount" | "fee_amount" | "calculated";
  description_template: string;
}

// Fee Configuration
interface FeeConfig {
  id: string;
  code: string;
  name: string;
  description: string;
  type: "flat" | "percentage" | "tiered" | "hybrid";
  amount?: string;
  percentage?: string;
  minimum_amount?: string;
  maximum_amount?: string;
  currency: string;
  applicable_transaction_types: string[];
  status: "draft" | "active" | "deprecated";
  version: number;
  created_at: string;
  updated_at: string;
  published_at?: string;
}

interface FeeTier {
  min_amount: string;
  max_amount: string;
  fee_amount: string;
  fee_percentage?: string;
}

// Financial Reports
interface BalanceSheetReport {
  reporting_date: string;
  assets: BalanceSheetSection;
  liabilities: BalanceSheetSection;
  equity: BalanceSheetSection;
  total_assets: string;
  total_liabilities: string;
  total_equity: string;
}

interface BalanceSheetSection {
  categories: Array<{
    name: string;
    accounts: Array<{
      code: string;
      name: string;
      balance: string;
    }>;
    total: string;
  }>;
  total: string;
}

interface IncomeStatementReport {
  reporting_period: {
    start: string;
    end: string;
  };
  revenue: IncomeStatementSection;
  expenses: IncomeStatementSection;
  net_income: string;
}

interface IncomeStatementSection {
  categories: Array<{
    name: string;
    accounts: Array<{
      code: string;
      name: string;
      current_period: string;
      previous_period: string;
    }>;
    total: string;
  }>;
  total: string;
}

// Filters
interface GLAccountFilter {
  type?: GLAccount["type"];
  status?: GLAccount["status"];
  search?: string;
  page?: number;
  per_page?: number;
}

interface GLEntryFilter {
  account_code?: string;
  date_from?: string;
  date_to?: string;
  search?: string;
  page?: number;
  per_page?: number;
}

interface JournalEntryFilter {
  status?: JournalEntry["status"];
  date_from?: string;
  date_to?: string;
  reference?: string;
  search?: string;
  page?: number;
  per_page?: number;
}

// Actions
interface CreateManualJournalParams {
  entry_date: string;
  reference: string;
  description: string;
  lines: Array<{
    account_code: string;
    debit_amount?: string;
    credit_amount?: string;
    description?: string;
  }>;
}

interface CreatePostingRuleParams {
  name: string;
  description: string;
  event_type: string;
  conditions: PostingCondition[];
  postings: PostingMapping[];
  priority?: number;
}

interface CreateFeeConfigParams {
  code: string;
  name: string;
  description: string;
  type: FeeConfig["type"];
  amount?: string;
  percentage?: string;
  currency: string;
  applicable_transaction_types: string[];
}

interface SimulateFeeParams {
  transaction_type: string;
  amount: string;
  currency: string;
  customer_tier?: number;
}
```

---

## UI Components Needed

### New Components
- `AccountTree` - Hierarchical tree view for chart of accounts
- `JournalEntryForm` - Dynamic form for manual journal entries
- `DoubleEntryView` - Side-by-side debit/credit display
- `BalanceIndicator` - Visual indicator for balanced entries
- `RuleEditor` - Visual rule builder
- `FeeCalculator` - Interactive fee simulator
- `ReportViewer` - PDF/Excel report display
- `TrialBalanceTable` - Specialized table for trial balance
- `PeriodSelector` - Month/quarter/year selector

---

## Exit Criteria

1. **General Ledger**
   - [ ] Chart of accounts displays with hierarchy
   - [ ] Account details show balance and entries
   - [ ] Trial balance generates correctly
   - [ ] Can export to Excel

2. **Journal Entries**
   - [ ] List view with search and filters
   - [ ] Detail view shows balanced lines
   - [ ] Transaction trace works
   - [ ] Manual entry form validates balance
   - [ ] Submissions use maker-checker

3. **Posting Rules**
   - [ ] Rules catalog displays
   - [ ] Can edit rule conditions and mappings
   - [ ] Publishing uses maker-checker
   - [ ] Rule simulator works

4. **Fee Configuration**
   - [ ] Fee catalog displays
   - [ ] Can configure different fee types
   - [ ] Publishing uses maker-checker
   - [ ] Fee simulator calculates correctly

5. **Financial Reports**
   - [ ] Balance sheet generates
   - [ ] Income statement generates
   - [ ] Period comparison works
   - [ ] Export to PDF/Excel works

6. **General**
   - [ ] All privileged actions use maker-checker
   - [ ] Full audit trail
   - [ ] Responsive design
   - [ ] TypeScript strict mode passes
