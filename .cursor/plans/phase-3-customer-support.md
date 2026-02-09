# Phase 3: Customer Support + Customer 360

**Goal**: Build the complete customer support experience - global search, Customer 360 view, account actions, KYC review, and inquiries/tickets.

**Dependencies**: Phase 1 and Phase 2 must be complete.

---

## Overview

This phase focuses on the customer-facing operational capabilities. Support agents and compliance officers need a comprehensive view of customers, their transactions, KYC status, and the ability to take actions (lock/unlock, password reset, tier upgrades) through maker-checker workflows.

---

## Workstream A: Backend API Enhancements

### A1. Customer Search API
New endpoint for global search across customers and businesses:
- `GET /api/v1/customers/search?q={query}&type={customer|business}&status={active|locked|pending}&kyc_tier={1|2|3}&page=&per_page=`
- Search across: name, email, phone, account number, BVN, business RC number
- Filters: date range, country, currency, KYC tier, risk rating

### A2. Customer 360 Profile API
Enhanced profile endpoint with aggregated data:
- `GET /api/v1/customers/:id/profile` - Full profile with stats
- `GET /api/v1/customers/:id/wallets` - All wallets with balances
- `GET /api/v1/customers/:id/transactions?limit=20` - Recent transactions
- `GET /api/v1/customers/:id/liens` - Active liens
- `GET /api/v1/customers/:id/kyc` - KYC status and documents
- `GET /api/v1/customers/:id/activity` - Activity timeline

### A3. Account Actions API (with maker-checker)
- `POST /api/v1/customers/:id/lock` - Lock account (creates action request)
- `POST /api/v1/customers/:id/unlock` - Unlock account (creates action request)
- `POST /api/v1/customers/:id/password-reset` - Initiate password reset
- `POST /api/v1/customers/:id/contact-update` - Update email/phone (maker-checker)

### A4. KYC Review API
- `GET /api/v1/kyc/pending` - List pending KYC reviews with SLA
- `GET /api/v1/kyc/:customerId` - Get KYC details for customer
- `POST /api/v1/kyc/:customerId/approve` - Approve KYC tier upgrade (maker-checker)
- `POST /api/v1/kyc/:customerId/reject` - Reject with reason (maker-checker)
- `POST /api/v1/kyc/:customerId/document-request` - Request additional documents
- `GET /api/v1/kyc/documents/:id` - View document (with audit log)

### A5. Inquiry/Ticket API
- `GET /api/v1/inquiries` - List tickets with filters
- `POST /api/v1/inquiries` - Create new ticket
- `GET /api/v1/inquiries/:id` - Get ticket details with thread
- `POST /api/v1/inquiries/:id/reply` - Add reply
- `POST /api/v1/inquiries/:id/assign` - Assign to agent
- `POST /api/v1/inquiries/:id/resolve` - Mark resolved
- `POST /api/v1/inquiries/:id/escalate` - Escalate to compliance/risk

---

## Workstream B: Customer 360 UI

### B1. Profile Header Component
- Customer name, ID, type (individual/business)
- KYC tier badge (Tier 1/2/3)
- Account status (active, locked, suspended)
- Risk rating (low, medium, high)
- Quick actions: Lock, Message, View Audit

### B2. Information Tabs
```
Overview | Wallets | Transactions | KYC | Liens | Activity | Inquiries
```

### B3. Overview Tab
- Contact info (email, phone, address) - PII masked by default
- Registration date, last login
- Summary stats: total transaction volume, count, wallet balance
- Recent activity preview

### B4. Wallets Tab
- Table of all wallets
- Columns: currency, available balance, current balance, status
- Links to: wallet detail, transactions filtered by wallet

### B5. Transactions Tab
- Recent transactions (last 30 days)
- Same table component as Operations Transactions Explorer
- Filterable by date range, status, amount

### B6. KYC Tab
- Current tier and limits
- Document list with status (verified, pending, rejected)
- Document viewer (with unmask permission)
- Upgrade/downgrade history

### B7. Liens Tab
- Active liens with amount, reason, placed date
- Lien history (released liens)

### B8. Activity Tab
- Timeline of all customer actions
- Account changes, logins, transactions, KYC updates

### B9. Inquiries Tab
- List of support tickets for this customer
- Create new ticket button

---

## Workstream C: Global Customer Search

### C1. Search Interface
- Command palette style (`Ctrl+K`)
- Real-time search-as-you-type
- Results grouped by: Customers, Businesses, Transactions, Wallets

### C2. Search Results Table
- Avatar + Name + Email
- Customer ID (click to copy)
- KYC tier badge
- Account status
- Last activity
- Quick actions: View 360, Create Ticket

### C3. Advanced Filters Panel
- Date range picker
- KYC tier multi-select
- Account status multi-select
- Country select
- Currency select
- Risk rating

### C4. Saved Searches
- Save filter combinations
- Quick access to common searches ("High Risk Customers", "Pending KYC")

---

## Workstream D: KYC Review Queue

### D1. Queue Dashboard
- Tabs: Pending | Under Review | Approved | Rejected | All
- SLA indicators (time since submission)
- Priority flags (high-risk customers, large expected volume)

### D2. KYC Review Card
- Customer summary (name, email, phone)
- Current tier → Requested tier
- Submitted documents list
- Risk signals (sanctions hits, PEP match, device fingerprint)

### D3. Document Viewer
- PDF/image viewer with annotation
- PII masking toggle (with audit)
- Download (watermarked)
- Verify/Reject buttons per document

### D4. Review Actions
- **Approve Upgrade**: Confirm tier change (maker-checker)
- **Request Documents**: Select from template list, add custom message
- **Reject**: Select reason code, add explanation
- **Escalate**: Send to compliance/risk team

### D5. Bulk Actions
- Select multiple customers
- Bulk approve (requires higher permission)
- Bulk request documents

---

## Workstream E: Inquiries/Tickets System

### E1. Ticket List
- Columns: ID, Customer, Subject, Status, Priority, Assignee, Created, SLA
- Filters: Status, Priority, Assignee, Date Range
- Sortable columns

### E2. Ticket Detail View
- Customer info sidebar
- Message thread (internal + customer-visible)
- Status transitions: Open → In Progress → Pending → Resolved → Closed
- Priority: Low, Medium, High, Critical
- Tags/Labels

### E3. Message Composer
- Rich text or markdown
- Internal note toggle (not visible to customer)
- Template insertion (macros)
- File attachments

### E4. Assignment & Routing
- Auto-assignment rules (round-robin, skill-based)
- Manual assignment dropdown
- Escalation to supervisor/compliance

### E5. Macros (Canned Responses)
- Predefined response templates
- Variables: {{customer_name}}, {{account_number}}, etc.
- Quick apply buttons

---

## Data Models (Console Types)

```typescript
// Customer 360
interface Customer360 {
  id: string;
  type: "individual" | "business";
  status: "active" | "locked" | "suspended" | "pending";
  
  // Profile
  name: string;
  email: string;
  phone: string;
  address: Address;
  bvn?: string;
  dateOfBirth?: string;
  
  // Business specific
  businessName?: string;
  rcNumber?: string;
  taxId?: string;
  
  // Metadata
  kycTier: 1 | 2 | 3;
  riskRating: "low" | "medium" | "high";
  country: string;
  timezone: string;
  
  // Stats
  registeredAt: string;
  lastLoginAt: string;
  totalTransactionVolume: string;
  totalTransactionCount: number;
  walletCount: number;
  
  // Aggregated
  wallets: WalletSummary[];
  recentTransactions: Transaction[];
  activeLiens: Lien[];
  kycStatus: KYCStatus;
}

interface WalletSummary {
  id: string;
  currency: string;
  availableBalance: string;
  currentBalance: string;
  status: "active" | "frozen" | "closed";
}

interface KYCStatus {
  currentTier: 1 | 2 | 3;
  requestedTier?: 1 | 2 | 3;
  status: "approved" | "pending" | "rejected" | "under_review";
  submittedAt: string;
  reviewedAt?: string;
  reviewedBy?: string;
  documents: KYCDocument[];
  limits: KYCLimits;
}

interface KYCDocument {
  id: string;
  type: "bvn" | "nin" | "passport" | "drivers_license" | "utility_bill" | "cac" | "tax_id";
  status: "pending" | "verified" | "rejected";
  submittedAt: string;
  reviewedAt?: string;
  notes?: string;
}

interface KYCLimits {
  dailyTransferLimit: string;
  singleTransferLimit: string;
  walletBalanceLimit: string;
}

// Inquiry/Ticket
interface Inquiry {
  id: string;
  customerId: string;
  customerName: string;
  
  subject: string;
  description: string;
  
  status: "open" | "in_progress" | "pending" | "resolved" | "closed";
  priority: "low" | "medium" | "high" | "critical";
  category: "general" | "kyc" | "transaction" | "dispute" | "technical";
  
  assigneeId?: string;
  assigneeName?: string;
  
  createdAt: string;
  updatedAt: string;
  resolvedAt?: string;
  
  messages: InquiryMessage[];
  tags: string[];
}

interface InquiryMessage {
  id: string;
  inquiryId: string;
  authorId: string;
  authorName: string;
  authorType: "customer" | "agent" | "system";
  content: string;
  isInternal: boolean;
  attachments?: Attachment[];
  createdAt: string;
}
```

---

## UI Components Needed

### New Components
- `CustomerSearch` - Command palette search
- `CustomerProfileHeader` - 360 header with actions
- `KYCBadge` - Tier indicator with color coding
- `DocumentViewer` - PDF/image viewer with masking
- `ActivityTimeline` - Vertical timeline component
- `TicketList` - Ticket table with filters
- `TicketThread` - Message thread view
- `MessageComposer` - Rich text input
- `MacroPicker` - Template selector

### Updated Components
- `DataTable` - Add avatar support, status badges
- `FilterPanel` - Advanced filters with date range

---

## Exit Criteria

1. **Customer 360**
   - [ ] Can search and find any customer/business
   - [ ] 360 view shows all tabs with correct data
   - [ ] PII is masked by default
   - [ ] Account actions (lock/unlock) work with maker-checker

2. **KYC Review**
   - [ ] Queue shows all pending KYC submissions
   - [ ] Can view documents with audit trail
   - [ ] Approve/reject actions use maker-checker
   - [ ] SLA indicators visible

3. **Inquiries**
   - [ ] Can create, assign, and resolve tickets
   - [ ] Message thread supports internal notes
   - [ ] Macros work with variable substitution
   - [ ] Ticket status transitions properly

4. **General**
   - [ ] Global search (`Ctrl+K`) works across all entities
   - [ ] All privileged actions use maker-checker
   - [ ] PII access is audited
   - [ ] Responsive design
   - [ ] TypeScript strict mode passes
