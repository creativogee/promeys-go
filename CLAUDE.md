# Claude Instructions for Promeys API (Go)

## Project Overview

Fintech API for Promeys - a financial services platform. Follows idiomatic Go patterns with strict separation between Core Banking Services (CBS) and Operations.

## Multi-Project Workspace

This project lives within a folder that contains multiple related projects. **You may be asked to make changes across these projects.**

### Workspace Structure
| Project | Path | Purpose |
|---------|------|---------|
| **promeys-go** | (this project) | New Go API - primary backend |
| **promeys-api** | `/promeys-api` | Legacy NestJS API - reference for business logic and migrations |
| **promeys-app** | `/Users/geeb/red-keep/personal/promeys/promeys-app` | Frontend application |

### Promeys App Migration
The promeys-app was previously integrating with the old NestJS API. When working on promeys-app:
1. **Update API integration** - Switch all API calls from the NestJS endpoints to the new Go API (`promeys-go`)
2. **Align with new API contracts** - The Go API may have different route patterns (e.g. `/api/v1/customers/*` vs `/api/v1/businesses/*`), request/response shapes, and auth flow
3. **Improve UI/UX** - Where applicable, enhance the user experience beyond a bare migration
4. **Reference both codebases** - Check promeys-go for current API routes and promeys-api for legacy behavior when mapping the migration

## CRITICAL: Reference Existing Implementation

**ALWAYS reference the NestJS implementation in `/promeys-api` before implementing any feature or module.**

Before executing any task:
1. Search the NestJS codebase for the equivalent module/feature
2. Review the data models, business logic, validation rules, and API contracts
3. Understand the relationships between modules
4. Match the behavior and edge cases from the existing implementation
5. Preserve the same data structures and field names where possible

This ensures:
- Consistency with existing business logic
- Correct data models and relationships
- Proper API contracts and behavior
- Edge cases and error handling are preserved

**IMPORTANT: This is NOT a direct copy of the NestJS implementation.**
- The Go implementation should follow idiomatic Go patterns and can have improvements
- Changes are allowed if they are necessary and improve the codebase
- However, changes MUST NOT derail the entire project or break business logic
- When in doubt, preserve the NestJS behavior and architecture
- Database functions, stored procedures, and triggers from NestJS MUST be preserved exactly (they are the source of truth)

## CRITICAL: Database Functions, Stored Procedures, and Triggers

**BEFORE implementing any banking module logic, you MUST:**

1. **Check for stored procedures in NestJS migrations:**
   - Search for `CREATE OR REPLACE FUNCTION` in `/promeys-api/src/infra/db/migrations/001-core-banking-system.sql`
   - Look for functions like `post_journal_entry()`, `update_gl_balance()`, `get_customer_balance()`, etc.
   - **If a stored procedure exists, USE IT instead of manual implementation**

2. **Check for database triggers:**
   - Search for `CREATE TRIGGER` in the NestJS migrations
   - Look for triggers like `trg_update_gl_on_posting` that automatically update ledgers
   - **If a trigger handles updates automatically, DO NOT manually update in Go code**

3. **Check for database functions:**
   - Search for helper functions like `get_customer_balance()`, `get_customer_available_balance()`, etc.
   - **If a database function exists, use it via SQL query instead of manual calculation**

4. **For journal entry creation:**
   - **ALWAYS check if `post_journal_entry()` stored procedure exists**
   - If it exists, call it via `SELECT post_journal_entry(...)` instead of manual INSERT statements
   - The stored procedure handles: journal entry creation, GL updates, wallet ledger updates atomically
   - **NEVER manually call `ledger.PostToGL()` or `ledger.PostToWalletLedger()` if the stored procedure handles it**

5. **For General Ledger updates:**
   - **ALWAYS check if `update_gl_on_posting()` trigger exists**
   - If the trigger exists, GL is updated automatically when journal entry lines are inserted
   - **NEVER manually update GL if a trigger handles it**

6. **For wallet balance queries:**
   - **ALWAYS check if database functions like `get_customer_balance()` exist**
   - Use these functions instead of direct table queries
   - They handle liens, pending balances, and available balance calculations correctly

7. **Migration consistency:**
   - **ALL stored procedures, functions, and triggers from NestJS migrations MUST be in Go migrations**
   - If NestJS has it, Go must have it
   - Check both `001-core-banking-system.sql` and `002-operations-system.sql`

**Failure to follow these rules will result in:**
- Inconsistent ledger balances
- Race conditions in concurrent transactions
- Missing business logic (liens, available balance calculations)
- Duplicate code that should be in the database
- Violations of the single source of truth principle

## Architecture

### Domain Separation (CRITICAL)

```
internal/
├── banking/      # Core Banking Services (CBS) - CBN-regulated financial operations
├── operations/   # Business operations - auth, customers, notifications
└── platform/     # Shared infrastructure - database, cache, messaging
```

**Do not import between banking and operations** except: **banking MAY import `internal/operations/notification` only** (transactional outbox + templates for user notifications). Do not import other `internal/operations/*` packages from banking. For everything else, use interfaces in:
- `internal/banking/banking.go` - interfaces that operations can use
- `internal/operations/operations.go` - interfaces that banking can use

### Banking Modules (CBS)
| Module | Purpose |
|--------|---------|
| `wallet/` | Customer and business wallets |
| `ledger/` | General ledger and wallet ledgers |
| `journal/` | Double-entry bookkeeping journal entries |
| `posting/` | Posting rules engine |
| `account/` | Chart of accounts (GL codes) |
| `transaction/` | Transaction records |
| `pocket/` | Savings sub-accounts |
| `schedule/` | Recurring transactions |
| `statement/` | Account statements |
| `funding/` | Deposits and funding channels |
| `reconciliation/` | Statement reconciliation |
| `report/` | Financial reporting (balance sheet, income statement) |
| `lien/` | Account holds |
| `sponsor/` | Nostro/settlement accounts |
| `audit/` | Audit trail |
| `token/` | Voucher tokens |

### Operations Modules
| Module | Purpose |
|--------|---------|
| `auth/` | Authentication, JWT, sessions |
| `customer/` | Customer profiles |
| `business/` | Business entities |
| `kyc/` | KYC/AML compliance |
| `notification/` | Push/SMS/email notifications |
| `fee/` | Fee configuration and calculation |
| `subscription/` | Business subscriptions |
| `admin/`, `role/`, `permission/` | Admin and RBAC |

### Platform Modules
| Module | Purpose |
|--------|---------|
| `postgres/` | Database connection, transactions |
| `redis/` | Caching, distributed locks |
| `kafka/` | Message producer/consumer, outbox |
| `http/` | Response helpers, middleware |
| `config/` | Configuration loading |
| `logger/` | Structured logging (zap) |

## Code Patterns

### Module Structure
Every module follows this flat structure:
```
module/
├── service.go      # Business logic
├── repository.go   # SQL queries (private methods on service)
├── handler.go      # HTTP handlers
├── models.go       # Domain types and params
└── errors.go       # Domain errors
```

### Naming Conventions
- `CreateParams`, `UpdateParams` for input structs (NOT `CreateCommand`)
- `Filter` for list query params (NOT `Query`)
- Simple names within package: `Entry` not `JournalEntry` in journal package
- Package names lowercase without underscores

### Key Patterns
- `database/sql` with `pgx` driver - NO ORM
- `sql.LevelSerializable` for financial transactions
- `FOR UPDATE` row locks when reading balances
- Outbox pattern for reliable Kafka publishing
- Double-entry bookkeeping for all financial transactions

### Error Handling
```go
// Define in errors.go
var ErrInsufficientBalance = errors.New("insufficient balance")

// Wrap with context
return fmt.Errorf("create wallet: %w", err)

// Check in handlers
if errors.Is(err, ErrInsufficientBalance) { ... }
```

## Double-Entry Bookkeeping Flow

Every financial transaction must:
1. Create a journal entry with balanced debit/credit lines
2. Post to the general ledger
3. Update wallet-specific ledgers
4. Record in the transaction table
5. Write to outbox for Kafka events

## Commands

```bash
make run          # Run API server
make worker       # Run background worker
make seed         # Seed database with root user, role, and permissions
make migrate-up   # Run migrations
make migrate-down # Rollback migrations
make test         # Run tests
make test-int     # Run integration tests
make build        # Build binaries
```

## API Route Organization

Routes are organized into three categories: **Separated**, **Shared**, and **System** routes.

### Route Separation Decision Framework

When adding a new route, use this decision tree:

1. **Does this route behave differently for customers vs businesses?**
   - YES → Separate into `/api/v1/customers/*` and `/api/v1/businesses/*`
   - NO → Continue to question 2

2. **Does this route require authentication?**
   - YES → Shared route under `/api/v1/{resource}/*`
   - NO → System route

3. **Is this route user-type-specific?**
   - YES → Separate route
   - NO → Shared route

### Route Categories

**Separated Routes** (Customer vs Business):
- Pattern: `/api/v1/{customers|businesses}/{resource}/{action}`
- Use when: Different data models, different business logic, different validation rules, or future API separation requirement
- Examples:
  - `GET /api/v1/customers/me` - Customer profile
  - `GET /api/v1/businesses/me` - Business profile
  - `GET /api/v1/customers/wallets/balance` - Customer wallet
  - `POST /api/v1/customers/login` - Customer login

**Shared Routes** (Work for both):
- Pattern: `/api/v1/{resource}/{action}`
- Use when: Same business logic regardless of user type, same data model/query, same validation rules
- Examples:
  - `POST /api/v1/accounts/lookup` - Works for both customer and business accounts
  - `POST /api/v1/auth/refresh` - Token refresh (same for both)
  - `POST /api/v1/auth/logout` - Logout (same for both)

**System Routes** (No authentication):
- Pattern: `/api/v1/{resource}` or root-level
- Examples:
  - `GET /health` - Health check
  - `POST /api/v1/customers/register` - Public registration

### Route File Organization

Routes are registered in `cmd/api/routes/`:
- `customer.go` - Customer-specific routes
- `wallet.go` - Wallet routes (separated by customer/business)
- `shared.go` - Shared routes (work for both)
- `auth.go` - Authentication routes (partially separated)

See `cmd/api/routes/README.md` for detailed guidelines.

## Important Notes

1. **Financial Precision**: Always use `decimal.Decimal` for money
2. **Audit Trail**: Log all financial operations
3. **CBN Compliance**: Proper chart of accounts and financial reports
4. **Separation**: Banking and operations can split into microservices later
5. **Migrations**: `001_*.sql` for banking, `002_*.sql` for operations. **NEVER create new migration files** - edit existing ones only. This is a greenfield project. **NEVER use ALTER TABLE** when you can simply edit the CREATE TABLE/column definition - edit the original CREATE statement instead.
6. **Route Organization**: Apply the route separation decision framework when adding new API routes
7. **Testing**: **DO NOT write tests for now** - tests will be added at a later time. Focus on implementation only.

## Phase Plans

**All implementation phase plans MUST be created in the `plans/` directory.**

- Use the naming convention: `phase-{N}-{short-description}.md`
- Each plan must document: overview, implementation order, modules, file structure, API endpoints, and critical notes
- Review existing phase plans before starting a new phase to ensure continuity
- Mark completed phases and track in-progress work

## Reference

See `/promeys-api/docs/GO_IDIOMATIC_GUIDE.md` for detailed implementation patterns.
