# Phase 4: Compliance + KYC + AML

**Goal**: Build the full compliance workspace including KYC review queue, sanctions/PEP screening, AML transaction monitoring, alerts queue, and STR/SAR filing capabilities.

**Dependencies**: Phases 1-3 must be complete.

---

## Overview

This phase focuses on regulatory compliance capabilities. Compliance officers need tools to review KYC submissions, monitor transactions for suspicious activity, manage sanctions/PEP hits, investigate AML alerts, and file regulatory reports.

---

## Workstream A: Backend API Enhancements

### A1. KYC Review API Extensions
Extend existing KYC endpoints for compliance workflow:
- `GET /api/v1/kyc/review-queue` - List pending KYC reviews with SLA
- `POST /api/v1/kyc/:id/review-start` - Mark as under review (assign to agent)
- `POST /api/v1/kyc/:id/request-documents` - Request additional docs
- `GET /api/v1/kyc/:id/audit-trail` - Full KYC audit history
- `GET /api/v1/kyc/documents/:id/view` - Secure document access with watermark

### A2. Sanctions/PEP Screening API
- `GET /api/v1/compliance/sanctions-hits` - List pending sanctions hits
- `GET /api/v1/compliance/sanctions-hits/:id` - Get hit details
- `POST /api/v1/compliance/sanctions-hits/:id/clear` - Clear hit (maker-checker)
- `POST /api/v1/compliance/sanctions-hits/:id/escalate` - Escalate to senior compliance
- `GET /api/v1/compliance/pep-matches` - PEP screening matches
- `GET /api/v1/compliance/watchlist-changes` - Watchlist update log

### A3. AML Monitoring API
- `GET /api/v1/aml/alerts` - List AML alerts with filters
- `GET /api/v1/aml/alerts/:id` - Get alert details with transaction history
- `POST /api/v1/aml/alerts/:id/assign` - Assign to investigator
- `POST /api/v1/aml/alerts/:id/close` - Close alert (true positive/ false positive)
- `POST /api/v1/aml/alerts/:id/escalate` - Escalate to case
- `GET /api/v1/aml/rules` - List AML monitoring rules
- `GET /api/v1/aml/customer-risk/:customerId` - Customer risk assessment

### A4. Case Management API
- `GET /api/v1/compliance/cases` - List compliance cases
- `POST /api/v1/compliance/cases` - Create new case
- `GET /api/v1/compliance/cases/:id` - Get case with linked alerts/hits
- `POST /api/v1/compliance/cases/:id/add-note` - Add case note
- `POST /api/v1/compliance/cases/:id/link-alert` - Link AML alert
- `POST /api/v1/compliance/cases/:id/close` - Close case

### A5. STR/SAR Filing API
- `GET /api/v1/compliance/strs` - List STR/SAR records
- `POST /api/v1/compliance/strs` - Create new STR (maker-checker)
- `GET /api/v1/compliance/strs/:id` - Get STR details
- `POST /api/v1/compliance/strs/:id/submit` - Submit to regulator (maker-checker)
- `GET /api/v1/compliance/strs/templates` - STR narrative templates

---

## Workstream B: KYC Review Queue

### B1. Queue Dashboard
- Overview stats: Pending, Under Review, Overdue, Completed Today
- Priority indicators (high-risk customers first)
- SLA countdown (time since submission)
- Auto-assignment vs manual assignment

### B2. Review List
- Columns: Priority, Customer, Tier Request, Submitted, SLA, Assignee, Status
- Filters: Tier, Status, Assignee, Date Range, Risk Rating
- Bulk actions: Assign, Approve (with override), Request Documents

### B3. Review Detail View
- Customer summary card (from Customer 360)
- Document gallery with viewer
- Verification checklist:
  - [ ] ID verified
  - [ ] Address confirmed
  - [ ] PEP/sanctions cleared
  - [ ] Source of funds documented
- Risk signals panel
- Decision buttons: Approve, Reject, Request Docs, Escalate
- Notes/comment thread

### B4. Document Viewer
- PDF/image viewer with annotation tools
- Watermark overlay (username + timestamp)
- Download (watermarked copy only)
- Verify/Reject per document
- Document version history

---

## Workstream C: Sanctions/PEP Screening

### C1. Sanctions Hits Queue
- Real-time alerts for new hits
- Match scoring (exact, partial, fuzzy)
- Watchlist source (OFAC, UN, HMT, etc.)
- Customer info with match details

### C2. Hit Investigation
- Side-by-side comparison: Customer data vs Watchlist entry
- Similarity scoring breakdown
- Customer transaction history context
- Related parties (business associates, family)

### C3. Disposition Actions
- **Clear**: Document reason, mark as false positive
- **Confirm**: Escalate to case, freeze account (maker-checker)
- **Escalate**: Send to senior compliance/law enforcement
- **Request Info**: Ask customer for clarification

### C4. PEP Management
- PEP tier indicators (PEP, Close Associate, Family Member)
- Country risk rating
- Enhanced due diligence checklist
- Ongoing monitoring status

---

## Workstream D: AML Alerts Queue

### D1. Alerts Dashboard
- Alert volume trends (graph)
- Alert categories breakdown
- Aging alerts (over SLA)
- Assigned vs unassigned

### D2. Alert List
- Columns: Severity, Rule, Customer, Amount, Date, Status, Assignee
- Severity levels: Low, Medium, High, Critical
- Rule name with description tooltip
- Quick filter by rule type

### D3. Alert Investigation
- Alert summary: Rule triggered, threshold exceeded
- Transaction pattern visualization (time series, network graph)
- Customer 360 quick view (sidebar)
- Similar alerts history (has this happened before?)
- Cross-customer patterns (structuring across accounts)

### D4. Alert Disposition
- **False Positive**: Close with reason
- **True Positive**: Create case, escalate
- **Needs More Info**: Request additional data
- **Refer**: Send to another team

---

## Workstream E: Case Management

### E1. Case List
- Case ID, Title, Type, Priority, Status, Created, Assignee
- Linked alerts/hits count
- Case age indicator

### E2. Case Detail
- Case timeline (chronological events)
- Linked entities: Alerts, Sanctions Hits, KYC Reviews, Customers
- Notes thread (internal communications)
- Document attachments
- Case status: Open → Under Investigation → Pending Decision → Closed

### E3. Case Creation
- Create from alert/hit (auto-populate)
- Create manually (free-form)
- Template selection (structuring, fraud, sanctions, etc.)

---

## Workstream F: STR/SAR Filing

### F1. STR Drafting
- Customer information (auto-populated)
- Suspicious activity narrative builder
- Template macros for common patterns
- Supporting documents attachment
- Amount and date range selection

### F2. Review & Approval
- Narrative preview
- Compliance officer sign-off (maker-checker)
- Legal review flag (optional)

### F3. Filing Management
- Filing status: Draft → Pending Approval → Submitted → Acknowledged
- Regulator reference number tracking
- 30/60/90-day follow-up reminders
- Amendment handling

---

## Data Models (Console Types)

```typescript
// KYC Review
interface KYCReview {
  id: string;
  customer_id: string;
  customer_name: string;
  current_tier: number;
  requested_tier: number;
  status: "pending" | "under_review" | "approved" | "rejected" | "documents_requested";
  submitted_at: string;
  assigned_to?: string;
  assigned_at?: string;
  reviewed_at?: string;
  reviewed_by?: string;
  sla_breach_at: string;
  documents: KYCDocument[];
  risk_signals: RiskSignal[];
}

interface RiskSignal {
  type: "pep_match" | "sanctions_hit" | "high_risk_country" | "velocity_breach" | "device_mismatch";
  severity: "low" | "medium" | "high" | "critical";
  description: string;
  created_at: string;
}

// Sanctions/PEP
interface SanctionsHit {
  id: string;
  customer_id: string;
  customer_name: string;
  watchlist_source: string;
  matched_entity: string;
  match_score: number;
  match_type: "exact" | "partial" | "fuzzy";
  status: "pending" | "cleared" | "confirmed" | "escalated";
  triggered_at: string;
  cleared_by?: string;
  cleared_at?: string;
  clear_reason?: string;
}

interface PEPMatch {
  id: string;
  customer_id: string;
  pep_tier: "pep" | "close_associate" | "family_member";
  country: string;
  position: string;
  status: "active" | "former";
  risk_rating: "low" | "medium" | "high";
  matched_at: string;
}

// AML
interface AMLAlert {
  id: string;
  rule_id: string;
  rule_name: string;
  severity: "low" | "medium" | "high" | "critical";
  customer_id: string;
  customer_name: string;
  description: string;
  triggered_at: string;
  status: "open" | "under_investigation" | "closed" | "escalated";
  assignee_id?: string;
  assignee_name?: string;
  closed_at?: string;
  closed_reason?: "true_positive" | "false_positive" | "referred";
  transaction_count: number;
  total_amount: string;
  currency: string;
}

interface AMLRule {
  id: string;
  name: string;
  description: string;
  category: "structuring" | "velocity" | "layering" | "large_cash" | "cross_border" | "pep";
  threshold: string;
  status: "active" | "testing" | "disabled";
  alert_count_24h: number;
  false_positive_rate: number;
}

// Case Management
interface ComplianceCase {
  id: string;
  title: string;
  type: "aml" | "sanctions" | "fraud" | "kyc" | "other";
  priority: "low" | "medium" | "high" | "critical";
  status: "open" | "under_investigation" | "pending_decision" | "closed";
  customer_id: string;
  customer_name: string;
  assignee_id: string;
  assignee_name: string;
  linked_alerts: string[];
  linked_hits: string[];
  notes: CaseNote[];
  created_at: string;
  updated_at: string;
  closed_at?: string;
  closure_reason?: string;
}

interface CaseNote {
  id: string;
  case_id: string;
  author_id: string;
  author_name: string;
  content: string;
  is_internal: boolean;
  created_at: string;
}

// STR/SAR
interface STRRecord {
  id: string;
  customer_id: string;
  customer_name: string;
  narrative: string;
  amount_involved: string;
  currency: string;
  date_range_start: string;
  date_range_end: string;
  status: "draft" | "pending_approval" | "submitted" | "acknowledged";
  filing_reference?: string;
  filed_by?: string;
  filed_at?: string;
  supporting_docs: string[];
  created_at: string;
  updated_at: string;
}
```

---

## UI Components Needed

### New Components
- `KYCQueueTable` - Sortable queue with SLA indicators
- `DocumentViewer` - Secure document viewer with watermark
- `VerificationChecklist` - Interactive checklist component
- `RiskSignalsPanel` - Alert-style risk indicators
- `SanctionsComparison` - Side-by-side match view
- `AlertSeverityBadge` - Color-coded severity indicator
- `TransactionNetworkGraph` - D3/Cytoscape network visualization
- `CaseTimeline` - Vertical timeline component
- `STREditor` - Rich text editor for narrative

### Updated Components
- `DataTable` - Add row highlighting for priority items
- `FilterPanel` - Add date range picker

---

## Compliance Workflows

### KYC Review Workflow
```
Customer submits KYC → Queue entry created → Auto-assigned or picked up
→ Reviewer examines documents → [Approve / Reject / Request More Docs]
→ If approve: Tier updated, customer notified
→ If reject: Reason logged, customer notified
→ If docs requested: Customer uploads, loop back to start
```

### Sanctions Hit Workflow
```
Transaction/Onboarding triggers check → Match detected → Alert created
→ Investigator reviews → [Clear / Confirm / Escalate]
→ If clear: Document reason, mark false positive
→ If confirm: Freeze account, create case, notify MLRO
→ If escalate: Senior compliance reviews
```

### AML Alert Workflow
```
Rule triggered → Alert created → Assigned to investigator
→ Investigation opened → Pattern analysis
→ [False Positive / True Positive / Needs Info]
→ If true positive: Create case, consider STR
→ STR drafted → Compliance approval → Filed with regulator
```

---

## Exit Criteria

1. **KYC Review**
   - [ ] Queue shows all pending KYC with SLA
   - [ ] Can review documents with watermark
   - [ ] Approve/reject actions use maker-checker
   - [ ] Can request additional documents

2. **Sanctions/PEP**
   - [ ] Hits queue shows matches with scores
   - [ ] Can clear/confirm/escalate hits
   - [ ] Investigation view shows comparison
   - [ ] All actions audited

3. **AML Monitoring**
   - [ ] Alerts queue with severity indicators
   - [ ] Alert detail shows transaction patterns
   - [ ] Can close as true/false positive
   - [ ] Can escalate to case

4. **Case Management**
   - [ ] Can create and manage cases
   - [ ] Can link alerts and hits
   - [ ] Notes thread works
   - [ ] Case status transitions properly

5. **STR/SAR**
   - [ ] Can draft STR with narrative
   - [ ] Templates available
   - [ ] Approval workflow works (maker-checker)
   - [ ] Filing tracked with reference numbers

6. **General**
   - [ ] All privileged actions use maker-checker
   - [ ] Full audit trail for all compliance actions
   - [ ] PII access controlled and audited
   - [ ] Responsive design
   - [ ] TypeScript strict mode passes
