---
name: promeys console
overview: Comprehensive product and architecture plan for `promeys-console`, a CBN-regulated fintech back-office (sibling project to `promeys-go`) covering reconciliation, customers, KYC, transactions, wallets, compliance/AML, risk, sponsor management, fees, subscriptions, notifications, RBAC, reporting, and system health. Targets 8 standard fintech personas with maker-checker, full audit, and CBN/NDPR readiness. Stack is locked: Next.js 15 + TypeScript + self-hosted IdP + TanStack Table/Virtual/Query + Zod + Tailwind + Radix.
todos: []
isProject: false
---

# Promeys Console - Product and Architecture Plan

> Project name: `promeys-console`. Lives as a sibling of `promeys-go` (e.g. `/Users/geeb/red-keep/personal/promeys/promeys-console`). Consumes the `promeys-go` HTTP API.

## 1. Vision

A single, role-aware web back-office that operates the Promeys platform end to end - from customer support actions, through financial control and reconciliation, into compliance, risk, and executive oversight. Every privileged action is auditable, most are maker-checker, and read paths reflect production state in near real time.

This dashboard is the operational control plane for a CBN-regulated fintech. It must be defensible in audit, safe in operations, and fast in incident response.

---

## 2. Personas and Responsibilities

Eight first-class personas. Each persona has a default workspace (landing IA), but RBAC is the source of truth.

- Operations (Ops): day-to-day platform operation - funding/withdrawal monitoring, reconciliation runs, exception triage, payout retries, lien management, schedule oversight.
- Finance: GL integrity, journal review, reconciliation approval, fee revenue analysis, settlement reporting, period close, balance sheet/income statement views.
- Compliance/AML: KYC reviews, sanctions/PEP, transaction monitoring rules, STR/SAR drafting and filing, regulatory reporting, customer risk rating.
- Risk: limits and thresholds, fraud signal review, blocks/holds, velocity rules, mandate risk, sponsor exposure.
- Customer Support: customer 360, account actions (lock/unlock, reset, verify), inquiry/ticket handling, transaction tracing, dispute intake.
- Engineering/SRE: system health, queue depths, outbox lag, kafka topics, error budgets, feature flags, webhook replays, idempotency inspection.
- Executive (read-only): KPIs, cohort growth, GMV, revenue, exception backlog, regulatory posture.
- Auditor (read-only, time-boxed access): immutable audit trail, change history, approval lineage, data exports.

---

## 3. Cross-Cutting Foundations (must exist before modules)

These are not optional and apply to every screen.

- RBAC + ABAC: role-based with attribute scoping (country, sponsor, currency, customer segment). Backed by existing [internal/operations/role](internal/operations/role), [internal/operations/permission](internal/operations/permission), [internal/operations/admin](internal/operations/admin).
- Maker-Checker (dual control): all financial-impact and high-risk admin actions (e.g. lien place/release, fee override, KYC tier override, manual reconciliation match, sponsor key rotation) require a second approver from a different user.
- Immutable Audit Trail: every privileged action recorded with actor, before/after, IP, session, request id, reason. Backed by [internal/banking/audit](internal/banking/audit).
- Reason Codes Required: every override/manual action needs a structured reason code + free-text justification.
- Time-boxed Elevated Access: just-in-time role elevation with auto-expiry (auditor and engineering break-glass).
- Step-up Auth: re-authentication (TOTP/WebAuthn) for sensitive operations.
- Data Privacy (NDPR): PII masking by default, unmask requires reason + audit, export controls.
- Observability: per-action latency, error rate; per-screen freshness indicator; "last refreshed" everywhere.
- Search Everywhere: global command palette for users, transactions, sessions, accounts, references.
- Notifications: in-app notification center for assignments, approvals pending, SLA breaches, alerts.
- Localization-ready: NGN-first, multi-currency aware, time zones, date formats.

---

## 4. Information Architecture (Workspaces)

```mermaid
flowchart LR
    Home[Home / KPIs] --> Ops[Operations]
    Home --> Fin[Finance]
    Home --> Comp[Compliance / AML]
    Home --> Risk[Risk]
    Home --> Support[Customer Support]
    Home --> Eng[Engineering / SRE]
    Home --> Exec[Executive]
    Home --> Audit[Auditor]

    Ops --> Recon[Reconciliation]
    Ops --> Funding[Funding Ops]
    Ops --> Withdrawals[Withdrawals / Mandates]
    Ops --> Schedules[Schedules]
    Ops --> Liens[Liens]
    Ops --> Sponsors[Sponsor Ops]

    Fin --> GL[Ledger / GL]
    Fin --> Journal[Journals]
    Fin --> Posting[Posting Rules]
    Fin --> Fees[Fees / Pricing]
    Fin --> Reports[Financial Reports]
    Fin --> Period[Period Close]

    Comp --> KYC[KYC Reviews]
    Comp --> AML[Transaction Monitoring]
    Comp --> Sanctions[Sanctions / PEP]
    Comp --> Cases[Case Management]
    Comp --> RegRpt[Regulatory Reporting]

    Risk --> Rules[Rules / Limits]
    Risk --> Fraud[Fraud Queue]
    Risk --> Holds[Holds / Blocks]
    Risk --> Exposure[Sponsor Exposure]

    Support --> C360[Customer 360]
    Support --> Inquiry[Inquiries / Tickets]
    Support --> Disputes[Disputes]
    Support --> Notify[Notifications]

    Eng --> Health[System Health]
    Eng --> Queues[Queues / Outbox]
    Eng --> Webhooks[Webhooks Replay]
    Eng --> Flags[Feature Flags]
    Eng --> Idemp[Idempotency / Tokens]
```

---

## 5. Module-by-Module Feature Inventory

Each module below is mapped to existing backend handlers in [internal/](internal/) so the UI is a 1:1 surface for real capabilities.

### 5.1 Reconciliation (Ops + Finance)
Backend: [internal/banking/reconciliation/handler.go](internal/banking/reconciliation/handler.go), routes [cmd/api/routes/reconciliation.go](cmd/api/routes/reconciliation.go).
- Sessions list with filters (sponsor, nostro account, status, period, currency)
- Session detail: opening/closing/statement balances, totals, match rate, difference
- Items table with source/status filters; bulk actions
- Auto-match runner with progress and result diff
- Manual match / unmatch with confidence + reason
- Mark exception with type (in_transit, bank_fee, discrepancy) + description
- Approve and Complete with maker-checker
- Exception aging board (Open/Investigating/Resolved/Accepted)
- Period close checklist
- CSV/PDF export of reconciliation pack

### 5.2 Customers / Businesses / 360 (Support + Compliance)
Backend: [internal/operations/customer](internal/operations/customer), [internal/operations/business](internal/operations/business), [internal/operations/joint](internal/operations/joint).
- Search by name/email/phone/BVN/ID/account/reference
- Customer 360: profile, KYC tier, wallets, pockets, transactions, devices, sessions, notifications, support history, risk rating
- Account actions: lock/unlock, force logout, password reset, contact update (with maker-checker for sensitive)
- Joint accounts management
- Linked entities graph (devices, beneficiaries, mandates)

### 5.3 KYC (Compliance)
Backend: [internal/operations/kyc/handler.go](internal/operations/kyc/handler.go).
- Review queue with SLA timers
- Document viewer with masking + secure download log
- Tier upgrade/downgrade with reason
- Override limits per tier
- Bulk re-KYC campaigns
- KYC analytics (pass rate, time to decision, drop-off)

### 5.4 Wallets / Pockets / Liens / Mandates (Ops + Risk)
Backend: [internal/banking/wallet](internal/banking/wallet), [internal/banking/pocket](internal/banking/pocket), [internal/banking/lien](internal/banking/lien), [internal/banking/mandate](internal/banking/mandate).
- Wallet detail with available vs current balance
- Lien place/release with reason + maker-checker
- Pocket inspection
- Debit mandate lifecycle and risk flags

### 5.5 Transactions (Support + Ops + Finance)
Backend: [internal/banking/transaction](internal/banking/transaction), [internal/banking/transfer](internal/banking/transfer), [internal/banking/funding](internal/banking/funding), [internal/banking/fundingmethod](internal/banking/fundingmethod).
- Unified transaction explorer with deep filters
- Transaction trace: webhook events, journal entries, postings, ledger impact, sponsor instruction, settlement state
- Reverse / refund / re-attempt (maker-checker)
- Idempotency / token inspector

### 5.6 Ledger / Journal / Posting / Account (Finance)
Backend: [internal/banking/ledger](internal/banking/ledger), [internal/banking/journal](internal/banking/journal), [internal/banking/posting](internal/banking/posting), [internal/banking/account](internal/banking/account).
- Chart of accounts viewer
- Journal entry inspector with double-entry visualization
- Posting rule editor (versioned, requires approval)
- GL drill-down by account/period
- Trial balance view

### 5.7 Fees / Pricing / Subscriptions / Plans / Products (Finance + Ops)
Backend: [internal/banking/fee](internal/banking/fee), [internal/operations/subscription](internal/operations/subscription), [internal/operations/plan](internal/operations/plan), [internal/operations/product](internal/operations/product).
- Fee config catalog (versioned)
- Pricing simulator
- Subscription lifecycle, debt collection visibility
- Plan/product management

### 5.8 Sponsor / Nostro Operations (Ops + Finance + Risk)
Backend: [internal/banking/sponsor](internal/banking/sponsor).
- Sponsor catalog and capabilities
- Nostro accounts with last reconciled, balance, status
- Sponsor instruction monitor (pending/sent/completed/failed)
- Manual retry / cancel / mark-failed
- Sponsor exposure dashboard (concentration risk)
- Credentials/key rotation (step-up + maker-checker)

### 5.9 Compliance / AML / Sanctions / Cases
- Transaction monitoring rules (velocity, structuring, geography, counterparty)
- Alerts queue grouped into cases
- Sanctions/PEP screening hits with disposition workflow
- Customer risk rating engine view
- STR/SAR drafting with templates and submission log
- CBN regulatory reporting bundle (configurable templates)
- Case management with SLA, assignees, evidence attachments

### 5.10 Risk
- Limits matrix (tier x channel x currency x country)
- Fraud queue from monitoring + manual flags
- Hold/block lifecycle
- Velocity and counterparty analytics
- Sponsor and product concentration

### 5.11 Support / Inquiries / Disputes / Notifications
Backend: [internal/operations/inquiry](internal/operations/inquiry), [internal/operations/notification](internal/operations/notification).
- Inquiry/ticket queue with assignment, SLA
- Macros and canned responses
- Outbound notification composer (template-driven, approval-gated)
- Notification delivery log (email/SMS/push) and bounce tracking
- Disputes intake routed into case workflow

### 5.12 Reports / Analytics / Statements
Backend: [internal/banking/report](internal/banking/report), [internal/banking/statement](internal/banking/statement), [internal/operations/analytics](internal/operations/analytics).
- Financial reports: balance sheet, income statement, cash flow, fee revenue
- Operational KPIs: TPS, success rate, recon match rate, exception aging, SLA compliance
- Statement generator (per customer/business/period)
- Scheduled exports (CSV/Excel/PDF) with delivery to allow-listed destinations

### 5.13 Identity, RBAC, Admin
Backend: [internal/operations/auth](internal/operations/auth), [internal/operations/admin](internal/operations/admin), [internal/operations/role](internal/operations/role), [internal/operations/permission](internal/operations/permission).
- Admin user management with SSO/IdP integration hooks
- Roles + permissions editor
- Session and device management; force-logout
- API tokens for service accounts (scoped, expiring)
- Just-in-time elevation requests + approvals
- Maker-checker policy registry (which actions require dual control)

### 5.14 Engineering / SRE
- Health board (API, DB, Redis, Kafka, sponsor APIs)
- Queue/outbox depth and lag (existing transactional outbox)
- Webhook explorer + replay (signed)
- Idempotency keys / tokens explorer
- Feature flags
- Migrations status (read-only)
- Background job monitor (scheduler runs, retries)

### 5.15 Schedules / Recurring
Backend: [internal/banking/schedule](internal/banking/schedule).
- Active schedules list, next runs, failures
- Pause/resume/cancel with reason

### 5.16 Audit Console
Backend: [internal/banking/audit](internal/banking/audit).
- Global timeline with actor, action, target, before/after
- Filter by user, target type, action class, time
- Export with watermark; auditor-only access supported

---

## 6. Compliance Features (Nigeria/CBN-aware)

- KYC tiers aligned with CBN tiered KYC; per-tier limit enforcement visibility
- NDPR data privacy: PII masking, consent log, retention policy enforcement, DSR (subject access) workflow
- AML: rule engine, alert disposition, STR/SAR generation and submission tracking
- Sanctions and PEP screening with watchlist version tracking
- Regulatory report scheduler (configurable templates) with submission log
- Records retention dashboard
- Independent auditor view + read-only data export with watermark and access log

---

## 7. Non-Functional Requirements

- AuthN: SSO (OIDC/SAML) for admins, MFA mandatory, WebAuthn step-up for sensitive ops
- AuthZ: deny-by-default, least-privilege, attribute scoping
- SLOs: read p95 < 800ms, action p95 < 1.5s, dashboards refreshable on demand
- Availability target appropriate for a back-office tool; degrade gracefully if upstream lags
- Browser support: latest Chrome/Edge/Firefox/Safari
- Accessibility: WCAG 2.1 AA target
- Observability: per-action telemetry, error budget, user activity heatmaps for capacity planning
- Disaster recovery: read-only mode with cached views during DB incident

---

## 8. Locked Stack and Architecture

### 8.1 Stack

| Layer | Choice | Role |
| --- | --- | --- |
| Framework | Next.js 15+ (App Router) | Server-rendered sensitive pages; Server Actions for privileged writes; keeps API tokens and RBAC logic off the browser |
| Language | TypeScript (strict) | Type-safe contracts for financial data, audit payloads, Zod-inferred DTOs |
| Identity | Self-hosted, region-resident IdP (Keycloak or Zitadel - see 10.1) | OIDC/SAML SSO, MFA, WebAuthn step-up, custom claims for RBAC, NDPR/data-residency posture |
| Auth Adapter | Auth.js (next-auth) with OIDC provider pointing at self-hosted IdP | Session cookies (HTTP-only, SameSite=strict), CSRF, encrypted JWT |
| Data Grid | TanStack Table (headless) | Custom-rendered cells for masking, pending-state highlight, dual-control badges |
| Virtualization | TanStack Virtual | Stable rendering for large audit/transaction grids |
| Server State | TanStack Query | Background refetch for live ops/recon/alerts; stale-while-revalidate; suspense-friendly |
| Form/Validation | react-hook-form + Zod | Single Zod schema reused on client form and Server Action input |
| Styling | Tailwind CSS | Utility styling, design tokens via CSS variables, dark/light themes |
| UI Primitives | Radix Primitives (direct, no shadcn copy-in) | Dialog, Popover, DropdownMenu, Tabs, Toast, Tooltip, Select, ContextMenu - fully custom-styled |
| Icons | lucide-react | Consistent, tree-shakable icon set |
| Charts | Recharts (default) for KPIs; visx where bespoke needed | Dashboards and exec views |
| Date/Time | date-fns + date-fns-tz | TZ-correct, lightweight |
| Realtime | SSE first, WebSocket where bidirectional needed | Live recon progress, queue depths, alerts inbox |
| Tables Export | server-generated CSV/XLSX (xlsx via Server Action) | Watermarked exports, audit-logged |
| Telemetry | OpenTelemetry web + server traces | Per-action latency, user activity heatmaps |
| Observability | Sentry (or self-hosted equivalent) | Error reporting with PII scrubbing |
| Tooling | pnpm, Turborepo (optional), ESLint, Prettier, Vitest, Playwright | Quality and CI |

### 8.2 Architectural Commitments

- Sibling project `promeys-console` consuming the `promeys-go` HTTP API; not packaged into `promeys-app` (which is the customer mobile app).
- Privileged writes go exclusively through Next.js **Server Actions**. The browser never sees backend tokens or direct write endpoints.
- Reads use TanStack Query against a thin BFF layer in Next.js (`app/api/*` route handlers or Server Components) that composes multi-call screens (Customer 360, Transaction Trace) and avoids N+1 in browser.
- Server Components own all RBAC gates that decide whether UI elements (e.g. "Approve") render at all; client RBAC is defense in depth, never the only check.
- IdP issues a session JWT carrying `roles`, `permissions`, `attributes` (country, sponsor, currency scope). Backend revalidates on every privileged call.
- All Server Actions emit a structured audit envelope (`actor`, `action`, `target`, `before`, `after`, `reason_code`, `reason_text`, `request_id`) to `promeys-go` audit endpoints.
- Maker-Checker is a first-class flow: Server Action creates an `ActionRequest` in pending state; only users with the checker permission and a different identity can transition it.
- Step-up auth: WebAuthn re-prompt before the Server Action proceeds for actions in the maker-checker policy registry tagged "step_up_required".
- SSE/WebSocket sessions are authenticated via cookie + short-lived ticket; backpressure-aware on the client.
- Strong CSP (no inline scripts), cookie-based session, CSRF tokens on Server Actions, per-role rate limiting at the BFF.
- Feature-flagged rollout per workspace; flags resolved server-side.
- Offline-tolerant audit logging: admin actions buffered locally (IndexedDB) if upstream blips, replayed deterministically with idempotency keys.

### 8.3 Maker-Checker Workflow (concrete)

```mermaid
sequenceDiagram
    participant Maker as Maker (Console UI)
    participant SA as Next.js Server Action
    participant Z as Zod Validation
    participant Go as promeys-go API
    participant Aud as Audit Store
    participant Checker as Checker (Console UI)

    Maker->>SA: Submit privileged change (e.g. lien place)
    SA->>Z: Validate against Zod schema (CBN-tight)
    Z-->>SA: ok
    SA->>Go: POST /action-requests (pending)
    Go->>Aud: Append audit (actor=Maker, state=pending, reason)
    Go-->>SA: 201 ActionRequestId
    SA-->>Maker: Submitted, awaiting approval

    Note over Checker: TanStack Query refetches Approval Queue
    Checker->>SA: Approve (with optional WebAuthn step-up)
    SA->>Go: POST /action-requests/{id}/approve
    Go->>Go: Verify checker != maker, permission ok
    Go->>Go: Apply effect (e.g. lien.Place)
    Go->>Aud: Append audit (actor=Checker, state=approved, effect_applied)
    Go-->>SA: 200 Applied
    SA-->>Checker: Approved
```

### 8.4 Identity and RBAC (self-hosted IdP - Zitadel)

- IdP: **Zitadel** (self-hosted, region-resident). Go-native, modern API, multi-tenant friendly, OIDC/SAML, MFA + WebAuthn first-class.
- Console authenticates via Auth.js OIDC provider pointing at Zitadel; session cookie HTTP-only, encrypted, SameSite=strict.
- Zitadel projects: `promeys-console-prod`, `promeys-console-staging`, `promeys-console-dev`. One Console application per environment.
- Custom claims injected via Zitadel actions / metadata: `roles[]`, `permissions[]`, `scopes{country,sponsor,currency,segment}`, `mfa_level`, `webauthn_registered`, `elevation`.
- `promeys-go` re-validates JWT (Zitadel JWKS) on every request and resolves the user against `internal/operations/admin`/`role`/`permission` for authoritative authz - IdP claims are a fast path, never the source of truth.
- Just-in-Time elevation: console submits an elevation request; on approval Zitadel grants a short-lived role via management API; promeys-go enforces TTL and audits.
- Lifecycle sync: Zitadel webhooks (user created, user deactivated, role granted) are received at `app/api/webhooks/idp/route.ts`, signed-verified, and projected into `promeys-go` admin tables.

### 8.5 Project Skeleton (informative)

```
promeys-console/
  app/
    (auth)/
    (workspaces)/
      operations/
      finance/
      compliance/
      risk/
      support/
      engineering/
      executive/
      auditor/
    api/
      bff/
      webhooks/idp/
  components/
    primitives/      # Radix + Tailwind wrappers
    grids/           # TanStack Table column kits
    forms/           # react-hook-form + Zod fields
    charts/
    layout/
  lib/
    auth/            # Auth.js config, RBAC helpers
    actions/         # Server Actions (one file per privileged op)
    api/             # Typed clients to promeys-go
    audit/           # Audit envelope builder
    schemas/         # Zod schemas (shared client/server)
    rbac/
    realtime/        # SSE/WebSocket helpers
    flags/
  styles/
  tests/
```

---

## 9. Backend Surface Gaps to Add (driven by dashboard needs)

These are likely needed in `promeys-go` to make the dashboard fully functional. They are out of scope for this plan but listed for visibility:

- Maker-checker approval store (action requests, approvers, decisions)
- Admin session step-up endpoint
- Outbox + queue depth read endpoints
- Webhook replay endpoint (signed, audited)
- Sanctions/PEP screening service interface
- AML rules engine + alerts store
- Case management store
- Regulatory report generation endpoints
- Just-in-time access elevation store
- PII unmask audit endpoint

---

## 10. Open Questions for Later

### 10.1 Decisions still pending
- Hosting region for IdP and console (Lagos AZ vs nearest region with acceptable latency)
- Reporting BI tool integration (Metabase/Looker) vs in-app reports only
- Service-account API for partner banks/auditors (read-only, scoped, expiring tokens)
- Data residency requirements for archival/exports (S3-compatible region vs in-country object store)
- Internationalization scope beyond NGN-first
- Realtime backbone: SSE-only acceptable for v1, or WebSocket from day one

### 10.2 Already locked
- Project name: `promeys-console` (sibling of `promeys-go`)
- Framework: Next.js 15+ (App Router, Server Actions)
- Identity: **Zitadel** (self-hosted, region-resident)
- UI primitives: Tailwind + Radix directly, no shadcn copy-in
- Data engine: TanStack Table + Virtual + Query
- Validation: Zod (shared client/server)

---

## 11. Definition of "Comprehensive"

The dashboard is considered comprehensive when:
- Every backend handler in [internal/](internal/) is reachable from at least one workspace
- Every privileged write is audit-logged with actor + reason
- Every financial-impact write supports maker-checker
- Every persona has a default workspace and a permitted action set
- KYC, AML, sanctions, regulatory reporting, and audit are first-class modules, not bolt-ons
- Engineering can replay webhooks, inspect outbox, and elevate access without leaving the dashboard
- Auditors can complete a quarter close review using only this tool

---

## 12. Maker-Checker Policy Registry

### 12.1 What it is

A canonical catalog of every privileged action in the console. Each entry declares:

- `action_id` (stable string, e.g. `lien.place`)
- `module` (banking/operations/admin/engineering)
- `description` (human-readable)
- `maker_permission` (permission required to submit)
- `checker_permission` (permission required to approve; must be different user)
- `min_approvers` (default 1, can be n-of-m for high-risk actions)
- `step_up_required` (boolean: WebAuthn re-prompt before submission)
- `reason_required` (boolean + structured reason code list)
- `threshold` (optional; e.g. amount above which dual control kicks in)
- `sla_minutes` (max time before checker SLA breach -> escalation)
- `escalation_to` (role to notify on SLA breach)
- `self_approval_forbidden` (always true; encoded for clarity)
- `risk_class` (low/medium/high/critical)

This catalog is the runtime contract for `createPrivilegedAction(...)` in `lib/actions/`. Adding a new privileged action requires adding a registry entry; CI enforces this.

### 12.2 Storage

- Registry file: `lib/rbac/policy.ts` (typed, version-controlled)
- Mirrored into `promeys-go` for backend enforcement (single source of truth via generated artifact)
- Approval requests persisted in backend (`action_request` table - listed in §9 backend gaps)

### 12.3 Initial Catalog (representative, expand during phase delivery)

Banking - Reconciliation
- `recon.session.approve` - approve session matches | maker: `reconciliation:update`, checker: `reconciliation:approve`, step_up: yes, reason: yes, sla: 60m, risk: high
- `recon.session.complete` - lock session | maker: `reconciliation:approve`, checker: `reconciliation:complete`, step_up: yes, sla: 60m, risk: high
- `recon.item.manual_match` - manual match | maker: `reconciliation:update`, checker: `reconciliation:approve`, step_up: no (yes if amount > threshold), threshold: NGN 1,000,000, sla: 30m, risk: medium
- `recon.item.exception_override` - mark exception with override | maker: `reconciliation:update`, checker: `reconciliation:approve`, reason: yes, sla: 30m, risk: medium

Banking - Lien
- `lien.place` - place lien | maker: `lien:create`, checker: `lien:approve`, step_up: yes (above threshold), threshold: NGN 500,000, reason: yes, sla: 15m, risk: high
- `lien.release` - release lien | maker: `lien:update`, checker: `lien:approve`, step_up: yes, reason: yes, sla: 15m, risk: high

Banking - Journal/Posting
- `journal.manual_entry` - manual journal entry | maker: `journal:create`, checker: `journal:approve`, step_up: yes, reason: yes, min_approvers: 2 if amount > NGN 10M, sla: 60m, risk: critical
- `posting.rule.publish` - publish posting rule version | maker: `posting:update`, checker: `posting:approve`, step_up: yes, reason: yes, sla: 240m, risk: critical
- `account.coa.modify` - modify chart of accounts | maker: `account:update`, checker: `account:approve`, step_up: yes, reason: yes, sla: 240m, risk: critical

Banking - Fees and Pricing
- `fee.config.publish` - publish fee config version | maker: `fee:update`, checker: `fee:approve`, step_up: yes, reason: yes, sla: 240m, risk: high
- `fee.override.customer` - per-customer fee override | maker: `fee:override`, checker: `fee:approve`, reason: yes, sla: 60m, risk: medium

Banking - Sponsor and Nostro
- `sponsor.credentials.rotate` - rotate sponsor API keys | maker: `sponsor:secrets`, checker: `sponsor:approve`, step_up: yes, reason: yes, min_approvers: 2, sla: 30m, risk: critical
- `sponsor.instruction.retry` - manual retry | maker: `sponsor:update`, checker: `sponsor:approve`, threshold: NGN 1,000,000, sla: 30m, risk: medium
- `sponsor.instruction.mark_failed` - force-fail | maker: `sponsor:update`, checker: `sponsor:approve`, reason: yes, sla: 30m, risk: high
- `nostro.adjustment` - manual nostro adjustment | maker: `nostro:adjust`, checker: `finance:approve`, step_up: yes, min_approvers: 2, reason: yes, sla: 60m, risk: critical

Banking - Transactions
- `transaction.refund` - refund | maker: `transaction:refund`, checker: `transaction:approve`, threshold: NGN 100,000, reason: yes, sla: 30m, risk: medium
- `transaction.reverse` - reversal | maker: `transaction:reverse`, checker: `transaction:approve`, step_up: yes, reason: yes, sla: 30m, risk: high

Operations - KYC
- `kyc.tier.upgrade` - upgrade KYC tier above 2 | maker: `kyc:review`, checker: `kyc:approve`, reason: yes, sla: 60m, risk: medium
- `kyc.tier.downgrade` - downgrade KYC tier | maker: `kyc:review`, checker: `kyc:approve`, reason: yes, sla: 60m, risk: medium
- `kyc.limit.override` - per-customer limit override | maker: `kyc:override`, checker: `kyc:approve`, reason: yes, sla: 60m, risk: high

Operations - Customer
- `customer.lock` / `customer.unlock` - lock/unlock account | maker: `customer:update`, checker: `customer:approve`, reason: yes, sla: 30m, risk: medium
- `customer.contact.update` - change email/phone | maker: `customer:update`, checker: `customer:approve`, step_up: yes, reason: yes, sla: 30m, risk: high
- `customer.password.reset` - admin-initiated reset | maker: `customer:reset`, checker: `customer:approve`, reason: yes, sla: 30m, risk: medium

Operations - Subscription
- `subscription.debt.write_off` - write off subscription debt | maker: `subscription:writeoff`, checker: `finance:approve`, reason: yes, sla: 240m, risk: high

Operations - Notification
- `notification.template.publish` - publish template | maker: `notification:update`, checker: `notification:approve`, sla: 240m, risk: low
- `notification.bulk.dispatch` - bulk send | maker: `notification:dispatch`, checker: `notification:approve`, threshold: 1000 recipients, reason: yes, sla: 30m, risk: medium

Compliance / AML
- `aml.rule.publish` - publish AML rule | maker: `aml:update`, checker: `aml:approve`, step_up: yes, reason: yes, sla: 240m, risk: high
- `aml.alert.dispose` - dispose alert (close without action) | maker: `aml:review`, checker: `aml:approve`, reason: yes, sla: 1440m, risk: medium
- `compliance.str.submit` - submit STR/SAR | maker: `compliance:draft`, checker: `compliance:submit`, step_up: yes, reason: yes, min_approvers: 2, sla: 240m, risk: critical
- `sanctions.hit.dispose` - clear sanctions hit | maker: `compliance:review`, checker: `compliance:approve`, step_up: yes, reason: yes, sla: 240m, risk: critical

Risk
- `risk.hold.place` / `risk.hold.release` - place/release hold | maker: `risk:update`, checker: `risk:approve`, reason: yes, sla: 30m, risk: high
- `risk.limit.modify` - modify limits matrix | maker: `risk:update`, checker: `risk:approve`, step_up: yes, reason: yes, sla: 240m, risk: high

Identity / RBAC / Admin
- `admin.user.create` - create admin user | maker: `admin:create`, checker: `admin:approve`, reason: yes, sla: 60m, risk: high
- `admin.role.assign` - assign role to admin | maker: `admin:role`, checker: `admin:approve`, step_up: yes, reason: yes, sla: 60m, risk: high
- `admin.elevation.approve` - approve JIT elevation | maker: requester, checker: `admin:elevation:approve`, step_up: yes, reason: yes, sla: 15m, risk: critical
- `admin.api_token.create` - mint service-account token | maker: `admin:tokens`, checker: `admin:approve`, step_up: yes, reason: yes, sla: 60m, risk: high
- `admin.policy.modify` - modify maker-checker policy registry | maker: `admin:policy`, checker: `admin:approve`, step_up: yes, min_approvers: 2, sla: 240m, risk: critical

Engineering / SRE
- `engineering.webhook.replay` - replay webhook | maker: `eng:replay`, checker: `eng:approve`, reason: yes, sla: 30m, risk: medium
- `engineering.outbox.resubmit` - resubmit poison message | maker: `eng:outbox`, checker: `eng:approve`, reason: yes, sla: 30m, risk: medium
- `engineering.flag.toggle.prod` - toggle production feature flag | maker: `eng:flags`, checker: `eng:approve`, step_up: yes, reason: yes, sla: 30m, risk: high
- `engineering.idempotency.reset` - reset idempotency key | maker: `eng:idemp`, checker: `eng:approve`, step_up: yes, reason: yes, sla: 30m, risk: high
- `pii.unmask` - unmask PII for an action | maker: `pii:unmask`, checker: `compliance:approve`, step_up: yes, reason: yes, sla: 30m, risk: critical

### 12.4 Enforcement

- Frontend: `createPrivilegedAction(actionId, ...)` reads the registry, validates input via Zod, gates step-up via WebAuthn, builds audit envelope, calls backend.
- Backend: `promeys-go` re-validates `actionId` against its mirrored registry; rejects if maker == checker, if permissions missing, if step-up not satisfied, if min_approvers not met, if SLA breached without escalation log.
- Reporting: `compliance.policy.coverage` daily report counts privileged actions vs registry entries to detect drift.

---

## 13. Phased Delivery Plan

### 13.1 Delivery Model

- Single comprehensive plan (this document) describes the **vision**.
- Delivery is phased. Each phase ships independently, behind feature flags per workspace.
- **Detailed breakdown is authored only for the current phase.** Next phase's detailed breakdown is authored only after the prior phase passes its exit criteria. This avoids stale plans and forces learning between phases.

### 13.2 Phase Overview (high level)

| # | Phase | Scope | Depends on |
| --- | --- | --- | --- |
| 1 | Foundation | Project scaffold, Zitadel SSO, RBAC plumbing, app shell, primitives, audit + maker-checker + step-up framework, telemetry, CI/CD | none |
| 2 | Operations Workspace | Reconciliation (full), Transactions Explorer (read), Sponsor Ops, Schedules | Phase 1 |
| 3 | Customer Support + Customer 360 | Search, 360, account actions, inquiries/tickets, notifications composer, disputes intake | Phase 1, 2 |
| 4 | Compliance + KYC + AML | KYC review, sanctions/PEP, AML rules + alerts, cases, regulatory reporting bundle | Phase 1, 2, 3 |
| 5 | Finance | Ledger/Journal/Posting/Account, Fees/Pricing/Subscriptions, Financial Reports, Period Close | Phase 1, 2 |
| 6 | Risk + Wallets/Pockets/Liens/Mandates | Limits matrix, Fraud queue, Holds/blocks, wallet/pocket/lien/mandate lifecycle | Phase 1, 2, 5 |
| 7 | Engineering / Auditor / Executive | Health board, queues/outbox, webhook replay, flags, idempotency, audit console, exec KPIs | Phase 1 (others as data sources) |
| 8 | Hardening + Compliance Certification | Pen-test prep, DR drill, NDPR DSR workflows, performance tuning, full policy-coverage report, documentation | All prior |

### 13.3 Phase 1 - Foundation (DETAILED)

Goal: a deployable console where a Zitadel-authenticated admin can navigate workspaces, attempt a privileged action through `createPrivilegedAction(...)`, trigger maker-checker pending state, have a second admin approve it with WebAuthn step-up, and see the audit trail in `promeys-go`. No business modules wired yet beyond skeletons.

Workstream A - Project setup
- A1. Create `promeys-console` Next.js 15 (App Router) project, TypeScript strict, ESLint, Prettier, Vitest, Playwright, pnpm workspace
- A2. Tailwind CSS with design tokens (CSS variables for color/spacing/radius/shadow), dark/light theme switcher
- A3. ESLint rules: no inline styles, no fetch in client components for sensitive data, no PII in logs
- A4. CI pipeline: typecheck, lint, unit tests, e2e smoke, build, preview deploy; required for merge
- A5. README, ARCHITECTURE.md, CONTRIBUTING.md

Workstream B - UI primitives (Radix + Tailwind)
- B1. Button, IconButton, Link
- B2. Dialog, Sheet, Drawer
- B3. Tabs, Accordion, Collapsible
- B4. Tooltip, Popover, HoverCard
- B5. DropdownMenu, ContextMenu, Select, Combobox
- B6. Toast (notifications), AlertDialog (confirmations)
- B7. Command palette (CMDK pattern over Radix Dialog)
- B8. DataGrid base (TanStack Table + Virtual): column kit, row selection, filters, pagination, density, column visibility, export hook
- B9. FormField (react-hook-form + Zod): TextField, NumberField, AmountField (decimal), DateField, SelectField, ComboboxField, CheckboxField, RadioGroup, Textarea, FileField, FieldGroup
- B10. EmptyState, ErrorState, Skeleton, Spinner, ProgressBar
- B11. KeyValue, Stat, Tag, Badge, Avatar
- B12. PageHeader, PageSection, Toolbar
- B13. Storybook (or equivalent) for primitives

Workstream C - Identity (Zitadel)
- C1. Provision Zitadel projects (dev/staging/prod) and Console applications (note infra task)
- C2. Auth.js OIDC provider configured against Zitadel
- C3. Session cookie config (HTTP-only, SameSite=strict, secure)
- C4. Sign-in / sign-out / callback routes
- C5. WebAuthn registration page in `/profile/security`
- C6. WebAuthn step-up challenge primitive (`useStepUp(actionId)`) with Zitadel verification
- C7. Webhook receiver `app/api/webhooks/idp/route.ts` (signed-verified) projecting Zitadel user lifecycle into `promeys-go` admin tables
- C8. Just-in-Time elevation request UI + flow

Workstream D - RBAC
- D1. Claim parser: extract `roles[]`, `permissions[]`, `scopes`, `mfa_level`, `webauthn_registered` from session JWT
- D2. Server helpers: `requirePermission(perm)`, `requireScope(scope)`, `requireStepUp(actionId)`
- D3. Client helpers: `useHasPermission`, `<Gate permission=...>` component (defense in depth)
- D4. Workspace gate: each workspace landing page checks default permissions
- D5. Tests: gate matrix (permission x route)

Workstream E - Privileged Action Framework
- E1. Type-safe `createPrivilegedAction(actionId, schema, handler)` Server Action factory
- E2. Reads from `lib/rbac/policy.ts` (registry; seeded with ~10 representative actions for Phase 1 - rest expanded per phase)
- E3. Zod input validation
- E4. Idempotency key generation + propagation header
- E5. Step-up gate: blocks if `step_up_required` and no recent WebAuthn proof
- E6. Reason code prompt UI + structured reason payload
- E7. Audit envelope builder (`actor`, `action`, `target`, `before`, `after`, `reason_code`, `reason_text`, `request_id`, `ip`, `session_id`)
- E8. Maker-checker integration: if `min_approvers >= 1`, creates ActionRequest in pending state; else applies effect directly
- E9. Error mapping: typed errors -> friendly toast + log + Sentry capture (PII-scrubbed)
- E10. Buffered audit (IndexedDB) + replay on reconnect

Workstream F - Approval Queue
- F1. `app/(workspaces)/inbox/approvals/page.tsx`: list pending ActionRequests assigned to user's permissions
- F2. ActionRequest detail page with diff viewer (before/after JSON)
- F3. Approve / Decline actions (themselves privileged) with WebAuthn step-up
- F4. SLA badge with countdown to breach
- F5. Server-Sent Events for live queue updates
- F6. Email/notification hand-off to `promeys-go` notification module

Workstream G - Data + State
- G1. TanStack Query provider with auth-aware fetch wrapper, retry + backoff, suspense boundaries
- G2. Typed API client to `promeys-go` (generated from OpenAPI if available; else hand-rolled per module)
- G3. SSE client helper with auth ticket exchange + auto-reconnect
- G4. Query key conventions and cache invalidation patterns

Workstream H - Layout / Navigation
- H1. Top bar: org logo, command palette trigger, notifications bell, user menu, environment badge (dev/stg/prod)
- H2. Side nav: per-workspace; permission-gated items; collapsible
- H3. Workspace switcher (k-bar shortcut)
- H4. Breadcrumbs
- H5. Footer status: backend health pill, last refreshed timestamp
- H6. 8 workspace skeletons (Operations / Finance / Compliance / Risk / Support / Engineering / Executive / Auditor) with empty landing pages

Workstream I - Telemetry / Observability
- I1. OpenTelemetry web instrumentation (page load, route change, Server Action latency)
- I2. Sentry integration with PII scrubbing rules
- I3. Structured logging conventions (no PII)
- I4. Health check page + backend health probe

Workstream J - Backend coordination (in `promeys-go`)
- J1. Confirm or implement `action_request` table + endpoints (POST create, POST approve, POST decline, GET list, GET detail) - tracked under §9
- J2. Confirm audit envelope ingest endpoint accepts the console schema
- J3. Add Zitadel JWT validation middleware (JWKS) - tracked under §9
- J4. Add Zitadel webhook signature verification path

Phase 1 Exit Criteria
- Zitadel SSO end-to-end: sign in, see user/permissions, sign out
- WebAuthn registration + step-up working in dev
- Approval Queue functional: maker submits a representative privileged action (e.g. `recon.session.approve` against a stub session), checker (different user) approves with step-up, audit trail visible in `promeys-go`
- All 8 workspace skeletons routed and permission-gated
- CI green; preview deploy live; telemetry visible; runbook for outage
- Coverage report shows >= 70% on `lib/actions/`, `lib/rbac/`, `lib/audit/`

Out of Scope for Phase 1
- Any business module screens (Reconciliation UI, Customer 360, etc.) - those are Phase 2+
- BI integrations, scheduled exports, advanced charts
- Auditor read-only export with watermark (Phase 7-8)

### 13.4 Later phases (stubbed - to be detailed after prior phase ships)

Each entry below is intentionally a one-liner. The detailed breakdown for Phase N is authored only after Phase N-1 passes exit criteria, so it can incorporate real learnings.

- Phase 2 - Operations Workspace: Reconciliation full surface (sessions, items, auto/manual match, exception lifecycle, approve+complete behind maker-checker, exception aging, period close, exports). Transactions Explorer (read + trace). Sponsor Ops monitor + retry/mark-failed. Schedules list + pause/resume/cancel. Real-time SSE for recon progress.
- Phase 3 - Customer Support + Customer 360: Global search, Customer/Business 360, account actions (lock/unlock/contact-update), inquiries/tickets with SLA + macros, notifications composer (template-driven, approval-gated), disputes intake to case workflow.
- Phase 4 - Compliance + KYC + AML: KYC review queue with SLA, document viewer with masked unmask flow, tier upgrade/downgrade with reason, sanctions/PEP screening + disposition, AML rules + alerts queue + case management, STR/SAR drafting + submission, regulatory report bundle.
- Phase 5 - Finance: Chart of accounts viewer, journal entry inspector with double-entry visualization, posting rule editor (versioned), GL drill-down, trial balance, fee config catalog (versioned) + simulator, subscription debt visibility, balance sheet/income statement/cash flow, period close checklist.
- Phase 6 - Risk + Wallets/Pockets/Liens/Mandates: Limits matrix, fraud queue, hold/block lifecycle, sponsor exposure, wallet detail (available vs current), lien place/release with maker-checker, pocket inspection, mandate lifecycle and risk flags.
- Phase 7 - Engineering / Auditor / Executive: Health board, queue/outbox depth, webhook explorer + replay, idempotency/token explorer, feature flags, scheduler/job monitor, global audit console with export, executive KPI dashboard, auditor read-only workspace with time-boxed access + watermarked exports.
- Phase 8 - Hardening + Compliance Certification: Pen-test remediation, DR drill (read-only mode), NDPR DSR workflows, retention policy enforcement, performance tuning to SLOs, full policy-coverage report, threat model docs, runbooks, on-call playbooks.