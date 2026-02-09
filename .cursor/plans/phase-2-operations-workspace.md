# Phase 2: Operations Workspace

**Goal**: Build the full Operations Workspace with Reconciliation, Transactions Explorer, Sponsor Operations, and Schedules. This is the day-to-day operational control plane for the platform.

**Dependencies**: Phase 1 (Foundation & Maker-Checker) must be complete.

---

## Workstream A: Reconciliation UI

### A1. Backend API Endpoints (promeys-go)
- `GET /api/v1/reconciliation/sessions` - List reconciliation sessions with filters (date range, sponsor, currency, status)
- `GET /api/v1/reconciliation/sessions/:id` - Get session details with summary stats
- `GET /api/v1/reconciliation/sessions/:id/items` - List reconciliation items (unmatched, matched, exceptions)
- `POST /api/v1/reconciliation/sessions/:id/auto-match` - Run auto-matching algorithm
- `POST /api/v1/reconciliation/items/:id/manual-match` - Manual match two items (maker-checker)
- `POST /api/v1/reconciliation/items/:id/exception` - Mark item as exception with reason
- `POST /api/v1/reconciliation/items/:id/resolve` - Resolve exception
- `GET /api/v1/reconciliation/sessions/:id/export` - Export session to CSV/Excel

### A2. Console Pages (promeys-console)
- `app/(workspaces)/operations/reconciliation/page.tsx` - Reconciliation dashboard/list
- `app/(workspaces)/operations/reconciliation/[sessionId]/page.tsx` - Session detail view
- `app/(workspaces)/operations/reconciliation/[sessionId]/items/page.tsx` - Items grid view
- `app/(workspaces)/operations/reconciliation/[sessionId]/exceptions/page.tsx` - Exceptions view

### A3. Components
- `ReconciliationSessionTable` - TanStack Table with filters, sorting, pagination
- `ReconciliationItemGrid` - Split-pane view: internal entries vs shadow ledger entries
- `MatchSuggestionPanel` - Shows proposed auto-matches with confidence scores
- `ManualMatchDialog` - Form to manually match items with reason code
- `ExceptionForm` - Create exception with category and notes
- `SessionSummaryCard` - Stats: total items, matched, unmatched, exceptions, balance difference
- `ReconciliationProgress` - Real-time progress bar for active sessions

### A4. Features
- **Auto-matching**: Run algorithm, review suggestions, accept/reject in bulk
- **Manual matching**: Drag-drop or select pairs, validate amounts match
- **Exception handling**: Categorize (timing difference, bank fee, unknown), assign, resolve
- **Filtering**: By status, amount range, date, reference number, sponsor
- **Bulk actions**: Select multiple items, bulk match, bulk exception
- **Export**: CSV/Excel download with current filters

---

## Workstream B: Transactions Explorer

### B1. Backend API Endpoints (promeys-go)
- `GET /api/v1/transactions` - List transactions with advanced filters
- `GET /api/v1/transactions/:id` - Get transaction details
- `GET /api/v1/transactions/:id/trace` - Trace transaction through system (journals, ledgers, outbox, kafka)
- `GET /api/v1/transactions/:id/related` - Get related transactions (reversals, refunds, chain)

### B2. Console Pages
- `app/(workspaces)/operations/transactions/page.tsx` - Transaction search and list
- `app/(workspaces)/operations/transactions/[id]/page.tsx` - Transaction detail view
- `app/(workspaces)/operations/transactions/[id]/trace/page.tsx` - Transaction trace visualization

### B3. Components
- `TransactionSearch` - Global search with filters (date, amount, status, type, customer, reference)
- `TransactionTable` - High-performance grid with virtual scrolling for large datasets
- `TransactionDetailCard` - Full transaction info with expandable sections
- `TransactionTraceDiagram` - Visual flow: request → validation → journal → ledger → outbox → kafka → sponsor
- `RelatedTransactionsList` - Show linked transactions (parent/child, reversal pairs)
- `TransactionTimeline` - Chronological view of transaction lifecycle events

### B4. Features
- **Advanced search**: Full-text search on references, amounts, customer info
- **Trace view**: See exactly where a transaction is in the pipeline
- **Status indicators**: Pending, processing, completed, failed, reversed
- **Quick actions**: View customer, view wallet, view journal entry
- **Export results**: CSV with selected columns

---

## Workstream C: Sponsor Operations

### C1. Backend API Endpoints (promeys-go)
- `GET /api/v1/sponsors` - List sponsors with health status
- `GET /api/v1/sponsors/:id/instructions` - List sponsor instructions (pending, processing, completed, failed)
- `POST /api/v1/sponsors/instructions/:id/retry` - Retry failed instruction (maker-checker)
- `POST /api/v1/sponsors/instructions/:id/mark-failed` - Force mark as failed (maker-checker)
- `GET /api/v1/sponsors/:id/balance` - Real-time nostro balance
- `GET /api/v1/sponsors/:id/settlement` - Settlement account view

### C2. Console Pages
- `app/(workspaces)/operations/sponsors/page.tsx` - Sponsor dashboard
- `app/(workspaces)/operations/sponsors/[id]/page.tsx` - Sponsor detail with instructions
- `app/(workspaces)/operations/sponsors/instructions/page.tsx` - All instructions view

### C3. Components
- `SponsorHealthCard` - Status indicator, last sync time, success rate
- `SponsorInstructionTable` - Instructions with status, retry count, error details
- `InstructionRetryDialog` - Confirm retry with reason code (maker-checker)
- `InstructionMarkFailedDialog` - Force fail with reason (maker-checker)
- `NostroBalanceChart` - Balance over time chart
- `SettlementReconciliationWidget` - Quick view of settlement status

### C4. Features
- **Health monitoring**: Color-coded status (healthy, degraded, down)
- **Instruction lifecycle**: Track from created → sent → acknowledged → settled
- **Error categorization**: Group failures by type for pattern analysis
- **Bulk retry**: Select multiple failed instructions, retry with one approval
- **Real-time sync**: Auto-refresh for pending instructions

---

## Workstream D: Schedules (Recurring Transactions)

### D1. Backend API Endpoints (promeys-go)
- `GET /api/v1/schedules` - List scheduled/recurring transactions
- `GET /api/v1/schedules/:id` - Get schedule details with execution history
- `POST /api/v1/schedules/:id/pause` - Pause schedule (maker-checker)
- `POST /api/v1/schedules/:id/resume` - Resume schedule (maker-checker)
- `POST /api/v1/schedules/:id/cancel` - Cancel schedule (maker-checker)
- `GET /api/v1/schedules/:id/executions` - List past executions

### D2. Console Pages
- `app/(workspaces)/operations/schedules/page.tsx` - Schedules list
- `app/(workspaces)/operations/schedules/[id]/page.tsx` - Schedule detail

### D3. Components
- `ScheduleTable` - List with next run time, status, frequency
- `ScheduleDetailCard` - Full schedule configuration
- `ExecutionHistoryTable` - Past runs with success/failure status
- `ScheduleControlPanel` - Pause/Resume/Cancel buttons
- `ScheduleMetrics` - Success rate, average execution time

### D4. Features
- **Status overview**: Active, paused, completed, failed schedules
- **Frequency types**: Daily, weekly, monthly, custom cron
- **Execution history**: See all past runs with logs
- **Next run preview**: Calendar view of upcoming executions
- **Failure alerting**: Highlight schedules with consecutive failures

---

## Workstream E: Real-time SSE Integration

### E1. Backend SSE Endpoint (promeys-go)
- `GET /api/v1/sse/reconciliation/:sessionId` - SSE stream for session updates
- `GET /api/v1/sse/sponsors/:id/instructions` - SSE stream for sponsor instruction updates
- `GET /api/v1/sse/transactions` - SSE stream for new transactions (filtered by permissions)

### E2. Console SSE Hook
- `lib/sse/useEventSource.ts` - Generic SSE hook with auto-reconnect
- `lib/sse/useReconciliationStream.ts` - Reconciliation-specific stream
- `lib/sse/useSponsorStream.ts` - Sponsor instruction updates

### E3. Features
- **Auto-reconnect**: Exponential backoff on connection loss
- **Connection sharing**: Single SSE connection multiplexed across components
- **Permission filtering**: Only receive updates for authorized resources
- **Heartbeat**: Keep-alive ping to detect stale connections
- **Graceful degradation**: Fall back to polling if SSE unavailable

---

## Workstream F: Workspace Layout

### F1. Layout Components
- `app/(workspaces)/layout.tsx` - Main workspace shell
- `components/layout/Sidebar.tsx` - Navigation sidebar with workspace sections
- `components/layout/TopBar.tsx` - User info, notifications, search, theme toggle
- `components/layout/WorkspaceSwitcher.tsx` - Quick switch between workspaces

### F2. Navigation Structure
```
Operations (workspace)
├── Reconciliation
│   ├── Sessions
│   ├── Items
│   └── Exceptions
├── Transactions
│   ├── Explorer
│   └── Trace
├── Sponsors
│   ├── Overview
│   └── Instructions
└── Schedules
```

### F3. Features
- **Collapsible sidebar**: Icon-only mode for more screen space
- **Breadcrumb navigation**: Show current location with back links
- **Recent items**: Quick access to recently viewed sessions/transactions
- **Favorites**: Pin frequently accessed items
- **Keyboard shortcuts**: `Ctrl+K` for command palette, `Ctrl+/` for help

---

## Data Models (Console Types)

```typescript
// Reconciliation
interface ReconciliationSession {
  id: string;
  sponsorId: string;
  sponsorName: string;
  currency: string;
  dateFrom: string;
  dateTo: string;
  status: "pending" | "matching" | "review" | "approved" | "completed";
  totalItems: number;
  matchedItems: number;
  unmatchedItems: number;
  exceptions: number;
  internalBalance: number;
  shadowBalance: number;
  difference: number;
  createdAt: string;
  updatedAt: string;
  createdBy: string;
}

interface ReconciliationItem {
  id: string;
  sessionId: string;
  side: "internal" | "shadow";
  reference: string;
  amount: number;
  currency: string;
  date: string;
  description: string;
  status: "unmatched" | "matched" | "exception" | "resolved";
  matchedWith?: string;
  matchType?: "auto" | "manual";
  exceptionReason?: string;
  metadata: Record<string, unknown>;
}

// Transactions
interface Transaction {
  id: string;
  type: string;
  status: "pending" | "processing" | "completed" | "failed" | "reversed";
  amount: number;
  currency: string;
  customerId: string;
  customerName: string;
  walletId: string;
  reference: string;
  description: string;
  createdAt: string;
  completedAt?: string;
  trace: TransactionTrace[];
}

// Sponsor
interface Sponsor {
  id: string;
  name: string;
  code: string;
  status: "healthy" | "degraded" | "down";
  lastSyncAt: string;
  currencies: string[];
  balance: Record<string, number>;
  pendingInstructions: number;
  failedInstructions: number;
}

interface SponsorInstruction {
  id: string;
  sponsorId: string;
  type: "debit" | "credit";
  amount: number;
  currency: string;
  status: "pending" | "sent" | "acknowledged" | "settled" | "failed";
  reference: string;
  retryCount: number;
  lastError?: string;
  createdAt: string;
  updatedAt: string;
}

// Schedule
interface Schedule {
  id: string;
  name: string;
  type: string;
  status: "active" | "paused" | "completed" | "failed";
  frequency: "daily" | "weekly" | "monthly" | "custom";
  cronExpression?: string;
  nextRunAt: string;
  lastRunAt?: string;
  lastRunStatus?: "success" | "failure";
  totalExecutions: number;
  successfulExecutions: number;
  createdAt: string;
}
```

---

## Exit Criteria

1. **Reconciliation**
   - [ ] Can list, filter, and view reconciliation sessions
   - [ ] Can run auto-matching and review suggestions
   - [ ] Can manually match items with maker-checker approval
   - [ ] Can create and resolve exceptions
   - [ ] Can export sessions to CSV

2. **Transactions**
   - [ ] Can search transactions with advanced filters
   - [ ] Can view transaction details and trace
   - [ ] Can navigate to related customer/wallet/journal
   - [ ] Can export search results

3. **Sponsor Operations**
   - [ ] Can view sponsor health and balance
   - [ ] Can list and filter instructions
   - [ ] Can retry failed instructions (maker-checker)
   - [ ] Can mark instructions as failed (maker-checker)

4. **Schedules**
   - [ ] Can list all schedules with status
   - [ ] Can view schedule details and execution history
   - [ ] Can pause/resume/cancel schedules (maker-checker)

5. **Real-time**
   - [ ] SSE connection stable for >30 minutes
   - [ ] Updates appear within 2 seconds of backend change
   - [ ] Graceful fallback to polling when SSE unavailable

6. **General**
   - [ ] All screens responsive (desktop, tablet)
   - [ ] Dark mode support
   - [ ] All privileged actions use maker-checker
   - [ ] Audit trail captures all actions
   - [ ] Unit test coverage >= 70% for new code
