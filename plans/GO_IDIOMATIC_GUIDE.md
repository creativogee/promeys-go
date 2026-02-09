# Promeys API - Idiomatic Go Implementation Guide

## Table of Contents
1. [Philosophy: The Go Way](#philosophy-the-go-way)
2. [Project Structure](#project-structure)
3. [Technology Choices](#technology-choices)
4. [Core Patterns](#core-patterns)
5. [Implementation Examples](#implementation-examples)
6. [Database Patterns](#database-patterns)
7. [Async & Background Jobs](#async--background-jobs)
8. [HTTP Layer](#http-layer)
9. [Testing](#testing)
10. [Deployment](#deployment)
11. [Implementation Roadmap](#implementation-roadmap)

---

## Philosophy: The Go Way

### What We're NOT Doing (NestJS Baggage)

❌ **Command/Query Buses** - Unnecessary abstraction
❌ **In-process Event Buses** - Use goroutines or real queues
❌ **Heavy DI Frameworks** - Explicit is better than implicit
❌ **Deep Layer Hierarchies** - Keep it flat
❌ **Interfaces Everywhere** - Only where you need abstraction
❌ **Decorators** - Go doesn't have them, don't simulate them

### What We ARE Doing (Go Idioms)

✅ **Simple Service Layer** - Just structs with methods
✅ **Direct Function Calls** - No buses, just `service.DoThing()`
✅ **Explicit Dependencies** - Pass what you need in constructors
✅ **Goroutines for Async** - Not event buses
✅ **Flat Package Structure** - Organize by feature
✅ **Interfaces at Boundaries** - Repository, external services
✅ **Standard Library First** - Use net/http, database/sql

### Core Principle

> "Write Go code that solves the business problem, not Go code that looks like TypeScript"

---

## Project Structure

> **Critical Design Decision**: Separation between Core Banking (CBS) and Operations enables future microservices split. But keep it FLAT and Go-idiomatic - no NestJS patterns.

```
promeys-api/
├── cmd/
│   ├── api/main.go              # HTTP server - wires everything together
│   ├── worker/main.go           # Background job worker
│   └── migrate/main.go          # Database migrations
│
├── internal/
│   ├── banking/                 # Core Banking Services (CBS)
│   │   │
│   │   ├── wallet/              # Wallet management
│   │   │   ├── service.go       # WalletService (all wallet logic)
│   │   │   ├── repository.go    # SQL queries
│   │   │   ├── handler.go       # HTTP handlers
│   │   │   ├── models.go        # Wallet, CreateParams, TransferParams
│   │   │   └── errors.go        # ErrInsufficientBalance, etc.
│   │   │
│   │   ├── ledger/              # Ledger system
│   │   │   ├── service.go       # LedgerService (GL + wallet ledgers)
│   │   │   ├── repository.go
│   │   │   ├── models.go        # GeneralLedger, WalletLedger
│   │   │   └── errors.go
│   │   │
│   │   ├── journal/             # Double-entry bookkeeping
│   │   │   ├── service.go       # Create, Reverse journal entries
│   │   │   ├── repository.go
│   │   │   ├── models.go        # JournalEntry, JournalLine
│   │   │   └── errors.go
│   │   │
│   │   ├── posting/             # Posting rules
│   │   │   ├── service.go
│   │   │   ├── engine.go        # Template evaluator
│   │   │   └── models.go
│   │   │
│   │   ├── account/             # Chart of accounts
│   │   │   ├── service.go
│   │   │   ├── constants.go     # Account codes (1001, 2001, etc.)
│   │   │   └── models.go
│   │   │
│   │   ├── transaction/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   ├── models.go
│   │   │   └── errors.go
│   │   │
│   │   ├── pocket/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   ├── models.go
│   │   │   └── errors.go
│   │   │
│   │   ├── schedule/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   └── models.go
│   │   │
│   │   ├── statement/
│   │   │   ├── service.go
│   │   │   ├── generator.go     # PDF/CSV generation
│   │   │   ├── handler.go
│   │   │   └── models.go
│   │   │
│   │   ├── funding/
│   │   │   ├── service.go
│   │   │   ├── handler.go
│   │   │   ├── paystack.go      # Provider impl
│   │   │   ├── webhook.go
│   │   │   ├── models.go
│   │   │   └── errors.go
│   │   │
│   │   ├── reconciliation/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   └── models.go
│   │   │
│   │   ├── report/              # Financial reporting
│   │   │   ├── service.go
│   │   │   ├── balance_sheet.go
│   │   │   ├── income.go
│   │   │   └── models.go
│   │   │
│   │   ├── lien/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   └── models.go
│   │   │
│   │   ├── sponsor/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   └── models.go
│   │   │
│   │   ├── audit/
│   │   │   ├── service.go
│   │   │   └── models.go
│   │   │
│   │   ├── token/               # Voucher tokens
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   └── models.go
│   │   │
│   │   └── banking.go           # Interfaces that operations can use
│   │
│   ├── operations/              # Business Operations
│   │   │
│   │   ├── auth/
│   │   │   ├── service.go       # Login, Logout, RefreshToken
│   │   │   ├── handler.go
│   │   │   ├── jwt.go           # Token generation
│   │   │   ├── middleware.go    # Auth middleware
│   │   │   ├── models.go
│   │   │   └── errors.go
│   │   │
│   │   ├── admin/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   └── models.go
│   │   │
│   │   ├── customer/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   └── models.go
│   │   │
│   │   ├── business/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   └── models.go
│   │   │
│   │   ├── subscription/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   └── models.go
│   │   │
│   │   ├── kyc/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   └── models.go
│   │   │
│   │   ├── notification/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── templates.go
│   │   │   └── models.go
│   │   │
│   │   ├── permission/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   └── models.go
│   │   │
│   │   ├── role/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   └── models.go
│   │   │
│   │   ├── plan/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   └── models.go
│   │   │
│   │   ├── product/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   └── models.go
│   │   │
│   │   ├── polygon/
│   │   │   ├── service.go
│   │   │   ├── repository.go
│   │   │   ├── handler.go
│   │   │   └── models.go
│   │   │
│   │   ├── feeconfig/
│   │   │   ├── service.go
│   │   │   ├── calculator.go
│   │   │   └── models.go
│   │   │
│   │   └── operations.go        # Interfaces that banking can use
│   │
│   └── platform/                # Shared infrastructure
│       ├── postgres/
│       │   ├── db.go            # Connection, pool
│       │   └── tx.go            # Transaction helpers
│       │
│       ├── redis/
│       │   └── cache.go
│       │
│       ├── kafka/
│       │   ├── producer.go
│       │   ├── consumer.go
│       │   └── outbox.go        # Outbox pattern
│       │
│       ├── http/
│       │   ├── response.go      # JSON helpers
│       │   └── middleware.go    # Logging, recovery, CORS
│       │
│       ├── config/
│       │   └── config.go
│       │
│       └── logger/
│           └── logger.go
│
├── pkg/
│   ├── money/
│   │   └── money.go             # Decimal handling
│   └── validate/
│       └── validate.go
│
├── migrations/
│   ├── 001_core_banking.up.sql
│   ├── 001_core_banking.down.sql
│   ├── 002_operations.up.sql
│   └── 002_operations.down.sql
│
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

**Key Principles:**
- **Domain separation** - `banking/` vs `operations/` (can split into microservices later)
- **Flat packages** - Each feature is ONE folder with ~5 files (service, repository, handler, models, errors)
- **No NestJS patterns** - No commands.go, queries.go, events.go, dto.go, module.go
- **No deep nesting** - Max 2 levels: `internal/banking/wallet/`
- **Interfaces at boundaries** - `banking.go` and `operations.go` define cross-domain contracts

**Why This Separation Matters:**
```
banking/     → Core financial operations (CBN-regulated)
             → Can be extracted as standalone banking microservice
             → Has strict audit/compliance requirements

operations/  → Business logic (customers, auth, notifications)
             → Can run independently of banking
             → Less stringent compliance requirements
```

---

## Technology Choices

### Core Stack

| Component | Choice | Why |
|-----------|--------|-----|
| **HTTP Router** | stdlib `net/http` (Go 1.22+) or `chi` | Simple, fast, no magic |
| **Database** | `database/sql` + `pgx` driver | Standard, no ORM overhead |
| **Validation** | `go-playground/validator` | Industry standard |
| **Logger** | `slog` (stdlib) or `zap` | Structured logging |
| **Config** | `viper` or plain structs | Simple config loading |
| **Kafka** | `confluent-kafka-go` or `sarama` | Mature clients |
| **Redis** | `go-redis/redis` | Standard choice |
| **Decimal** | `shopspring/decimal` | Financial precision |
| **Jobs** | `asynq` or `temporal` | Reliable job processing |
| **Testing** | `testing` (stdlib) + `testify` | Standard Go testing |

**No GORM, No ORM** - We're writing SQL. It's clearer, faster, and you know exactly what's happening.

---

## Core Patterns

### 1. Service Layer (The Heart)

```go
// internal/banking/wallet/service.go
package wallet

import (
    "context"
    "database/sql"
    "fmt"

    "github.com/shopspring/decimal"
    "go.uber.org/zap"
)

// Service handles transfer business logic
type Service struct {
    db     *sql.DB
    logger *zap.Logger
    kafka  KafkaProducer  // Interface for testing
}

func NewService(db *sql.DB, logger *zap.Logger, kafka KafkaProducer) *Service {
    return &Service{
        db:     db,
        logger: logger,
        kafka:  kafka,
    }
}

// Create creates a new transfer between wallets
func (s *Service) Create(ctx context.Context, params CreateParams) (*Transfer, error) {
    // Validate
    if err := params.Validate(); err != nil {
        return nil, fmt.Errorf("validate params: %w", err)
    }

    // Start transaction
    tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
        Isolation: sql.LevelSerializable,
    })
    if err != nil {
        return nil, fmt.Errorf("begin tx: %w", err)
    }
    defer tx.Rollback()

    // Check sender balance (with row lock)
    senderBalance, err := s.getWalletBalance(ctx, tx, params.SenderWalletID)
    if err != nil {
        return nil, fmt.Errorf("get sender balance: %w", err)
    }

    if senderBalance.LessThan(params.Amount) {
        return nil, ErrInsufficientBalance
    }

    // Debit sender
    if err := s.debitWallet(ctx, tx, params.SenderWalletID, params.Amount); err != nil {
        return nil, fmt.Errorf("debit sender: %w", err)
    }

    // Credit recipient
    if err := s.creditWallet(ctx, tx, params.RecipientWalletID, params.Amount); err != nil {
        return nil, fmt.Errorf("credit recipient: %w", err)
    }

    // Create transfer record
    transfer := &Transfer{
        ID:                uuid.New().String(),
        Reference:         generateReference(),
        SenderWalletID:    params.SenderWalletID,
        RecipientWalletID: params.RecipientWalletID,
        Amount:            params.Amount,
        Currency:          params.Currency,
        Status:            StatusCompleted,
        Narration:         params.Narration,
        CreatedAt:         time.Now(),
    }

    if err := s.insertTransfer(ctx, tx, transfer); err != nil {
        return nil, fmt.Errorf("insert transfer: %w", err)
    }

    // Write to outbox (for Kafka) - in same transaction
    if err := s.writeOutbox(ctx, tx, OutboxEntry{
        Topic:   "transfer.completed",
        Payload: transfer,
    }); err != nil {
        return nil, fmt.Errorf("write outbox: %w", err)
    }

    // Commit
    if err := tx.Commit(); err != nil {
        return nil, fmt.Errorf("commit tx: %w", err)
    }

    // After successful commit, do async work
    go s.afterTransferCreated(context.Background(), transfer)

    return transfer, nil
}

// afterTransferCreated handles post-transfer async operations
func (s *Service) afterTransferCreated(ctx context.Context, transfer *Transfer) {
    // These can fail without affecting the transfer

    // Send notifications (fire and forget)
    // In a real system, notification service would handle this
    s.logger.Info("transfer completed",
        zap.String("transfer_id", transfer.ID),
        zap.String("amount", transfer.Amount.String()),
    )
}

// Get retrieves a transfer by ID
func (s *Service) Get(ctx context.Context, id string) (*Transfer, error) {
    transfer, err := s.getTransferByID(ctx, id)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, ErrTransferNotFound
        }
        return nil, fmt.Errorf("get transfer: %w", err)
    }
    return transfer, nil
}

// List retrieves transfers with filters
func (s *Service) List(ctx context.Context, filters ListFilters) ([]*Transfer, int, error) {
    transfers, err := s.listTransfers(ctx, filters)
    if err != nil {
        return nil, 0, fmt.Errorf("list transfers: %w", err)
    }

    count, err := s.countTransfers(ctx, filters)
    if err != nil {
        return nil, 0, fmt.Errorf("count transfers: %w", err)
    }

    return transfers, count, nil
}
```

### 2. Repository Methods (Private in Service)

```go
// internal/banking/wallet/repository.go
package wallet

import (
    "context"
    "database/sql"
)

// These are private methods on the service
// No need for separate repository interface unless you're mocking

func (s *Service) getWalletBalance(ctx context.Context, tx *sql.Tx, walletID string) (decimal.Decimal, error) {
    query := `
        SELECT balance
        FROM wallets
        WHERE id = $1
        FOR UPDATE  -- Lock the row
    `

    var balance decimal.Decimal
    err := tx.QueryRowContext(ctx, query, walletID).Scan(&balance)
    return balance, err
}

func (s *Service) debitWallet(ctx context.Context, tx *sql.Tx, walletID string, amount decimal.Decimal) error {
    query := `
        UPDATE wallets
        SET balance = balance - $1,
            updated_at = NOW()
        WHERE id = $2
        AND balance >= $1  -- Ensure sufficient balance
    `

    result, err := tx.ExecContext(ctx, query, amount, walletID)
    if err != nil {
        return err
    }

    rows, err := result.RowsAffected()
    if err != nil {
        return err
    }

    if rows == 0 {
        return ErrInsufficientBalance
    }

    return nil
}

func (s *Service) creditWallet(ctx context.Context, tx *sql.Tx, walletID string, amount decimal.Decimal) error {
    query := `
        UPDATE wallets
        SET balance = balance + $1,
            updated_at = NOW()
        WHERE id = $2
    `

    _, err := tx.ExecContext(ctx, query, amount, walletID)
    return err
}

func (s *Service) insertTransfer(ctx context.Context, tx *sql.Tx, t *Transfer) error {
    query := `
        INSERT INTO transfers (
            id, reference, sender_wallet_id, recipient_wallet_id,
            amount, currency, status, narration, created_at
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
    `

    _, err := tx.ExecContext(ctx, query,
        t.ID, t.Reference, t.SenderWalletID, t.RecipientWalletID,
        t.Amount, t.Currency, t.Status, t.Narration, t.CreatedAt,
    )
    return err
}

func (s *Service) getTransferByID(ctx context.Context, id string) (*Transfer, error) {
    query := `
        SELECT id, reference, sender_wallet_id, recipient_wallet_id,
               amount, currency, status, narration, created_at
        FROM transfers
        WHERE id = $1
    `

    var t Transfer
    err := s.db.QueryRowContext(ctx, query, id).Scan(
        &t.ID, &t.Reference, &t.SenderWalletID, &t.RecipientWalletID,
        &t.Amount, &t.Currency, &t.Status, &t.Narration, &t.CreatedAt,
    )

    return &t, err
}

func (s *Service) listTransfers(ctx context.Context, filters ListFilters) ([]*Transfer, error) {
    query := `
        SELECT id, reference, sender_wallet_id, recipient_wallet_id,
               amount, currency, status, narration, created_at
        FROM transfers
        WHERE ($1::text IS NULL OR sender_wallet_id = $1)
          AND ($2::text IS NULL OR recipient_wallet_id = $2)
          AND ($3::text IS NULL OR status = $3)
        ORDER BY created_at DESC
        LIMIT $4 OFFSET $5
    `

    rows, err := s.db.QueryContext(ctx, query,
        filters.SenderWalletID,
        filters.RecipientWalletID,
        filters.Status,
        filters.Limit,
        filters.Offset,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var transfers []*Transfer
    for rows.Next() {
        var t Transfer
        if err := rows.Scan(
            &t.ID, &t.Reference, &t.SenderWalletID, &t.RecipientWalletID,
            &t.Amount, &t.Currency, &t.Status, &t.Narration, &t.CreatedAt,
        ); err != nil {
            return nil, err
        }
        transfers = append(transfers, &t)
    }

    return transfers, rows.Err()
}

func (s *Service) writeOutbox(ctx context.Context, tx *sql.Tx, entry OutboxEntry) error {
    query := `
        INSERT INTO outbox (topic, payload, status, created_at)
        VALUES ($1, $2, 'pending', NOW())
    `

    payload, _ := json.Marshal(entry.Payload)
    _, err := tx.ExecContext(ctx, query, entry.Topic, payload)
    return err
}
```

### 3. Models (Domain Objects)

```go
// internal/banking/wallet/models.go
package wallet

import (
    "errors"
    "time"

    "github.com/shopspring/decimal"
)

type Transfer struct {
    ID                string          `json:"id"`
    Reference         string          `json:"reference"`
    SenderWalletID    string          `json:"sender_wallet_id"`
    RecipientWalletID string          `json:"recipient_wallet_id"`
    Amount            decimal.Decimal `json:"amount"`
    Currency          string          `json:"currency"`
    Status            string          `json:"status"`
    Narration         string          `json:"narration"`
    CreatedAt         time.Time       `json:"created_at"`
}

const (
    StatusPending   = "pending"
    StatusCompleted = "completed"
    StatusFailed    = "failed"
)

type CreateParams struct {
    SenderWalletID    string          `json:"sender_wallet_id" validate:"required,uuid"`
    RecipientWalletID string          `json:"recipient_wallet_id" validate:"required,uuid"`
    Amount            decimal.Decimal `json:"amount" validate:"required,gt=0"`
    Currency          string          `json:"currency" validate:"required,len=3"`
    Narration         string          `json:"narration" validate:"max=200"`
}

func (p CreateParams) Validate() error {
    if p.SenderWalletID == p.RecipientWalletID {
        return errors.New("cannot transfer to same wallet")
    }

    if p.Amount.LessThanOrEqual(decimal.Zero) {
        return errors.New("amount must be positive")
    }

    return nil
}

type ListFilters struct {
    SenderWalletID    *string
    RecipientWalletID *string
    Status            *string
    Limit             int
    Offset            int
}

type OutboxEntry struct {
    Topic   string
    Payload interface{}
}

// Domain errors
var (
    ErrTransferNotFound     = errors.New("transfer not found")
    ErrInsufficientBalance  = errors.New("insufficient balance")
    ErrInvalidAmount        = errors.New("invalid amount")
    ErrSameWallet           = errors.New("cannot transfer to same wallet")
)
```

### 4. HTTP Handlers

```go
// internal/banking/wallet/handler.go
package wallet

import (
    "encoding/json"
    "errors"
    "net/http"

    httputil "promeys-api/internal/platform/http"
)

type Handler struct {
    service *Service
}

func NewHandler(service *Service) *Handler {
    return &Handler{service: service}
}

// RegisterRoutes registers transfer routes
func (h *Handler) RegisterRoutes(mux *http.ServeMux, authMiddleware func(http.HandlerFunc) http.HandlerFunc) {
    mux.HandleFunc("POST /v1/transfers", authMiddleware(h.Create))
    mux.HandleFunc("GET /v1/transfers/{id}", authMiddleware(h.Get))
    mux.HandleFunc("GET /v1/transfers", authMiddleware(h.List))
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
    var req CreateParams
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        httputil.Error(w, err, http.StatusBadRequest)
        return
    }

    // Get authenticated user from context
    userID := r.Context().Value("user_id").(string)

    // Create transfer
    transfer, err := h.service.Create(r.Context(), req)
    if err != nil {
        h.handleError(w, err)
        return
    }

    httputil.JSON(w, http.StatusCreated, map[string]interface{}{
        "success": true,
        "data":    transfer,
        "message": "Transfer created successfully",
    })
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")

    transfer, err := h.service.Get(r.Context(), id)
    if err != nil {
        h.handleError(w, err)
        return
    }

    httputil.JSON(w, http.StatusOK, map[string]interface{}{
        "success": true,
        "data":    transfer,
    })
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
    filters := ListFilters{
        Limit:  20,
        Offset: 0,
    }

    // Parse query params
    if limit := r.URL.Query().Get("limit"); limit != "" {
        fmt.Sscanf(limit, "%d", &filters.Limit)
    }
    if offset := r.URL.Query().Get("offset"); offset != "" {
        fmt.Sscanf(offset, "%d", &filters.Offset)
    }

    transfers, total, err := h.service.List(r.Context(), filters)
    if err != nil {
        h.handleError(w, err)
        return
    }

    httputil.JSON(w, http.StatusOK, map[string]interface{}{
        "success": true,
        "data":    transfers,
        "meta": map[string]interface{}{
            "total":  total,
            "limit":  filters.Limit,
            "offset": filters.Offset,
        },
    })
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
    switch {
    case errors.Is(err, ErrTransferNotFound):
        httputil.Error(w, err, http.StatusNotFound)
    case errors.Is(err, ErrInsufficientBalance):
        httputil.Error(w, err, http.StatusBadRequest)
    case errors.Is(err, ErrInvalidAmount):
        httputil.Error(w, err, http.StatusBadRequest)
    default:
        httputil.Error(w, err, http.StatusInternalServerError)
    }
}
```

### 5. Main.go (Wiring Everything Together)

```go
// cmd/api/main.go
package main

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
    "go.uber.org/zap"

    // Banking (CBS)
    "promeys-api/internal/banking/wallet"

    // Operations
    "promeys-api/internal/operations/auth"
    "promeys-api/internal/operations/customer"

    // Platform
    "promeys-api/internal/platform/kafka"
    "promeys-api/internal/platform/postgres"
    "promeys-api/internal/platform/redis"
)

func main() {
    // Logger
    logger, err := zap.NewProduction()
    if err != nil {
        log.Fatal(err)
    }
    defer logger.Sync()

    // Load config
    cfg := loadConfig()

    // Database
    db, err := sql.Open("pgx", cfg.DatabaseURL)
    if err != nil {
        logger.Fatal("failed to connect to database", zap.Error(err))
    }
    defer db.Close()

    // Set connection pool settings
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)

    // Ping to verify connection
    if err := db.Ping(); err != nil {
        logger.Fatal("failed to ping database", zap.Error(err))
    }

    // Redis
    redisClient := redis.NewClient(cfg.RedisURL)
    defer redisClient.Close()

    // Kafka
    kafkaProducer := kafka.NewProducer(cfg.KafkaBrokers, logger)
    defer kafkaProducer.Close()

    // Services
    authService := auth.NewService(db, cfg.JWTSecret, logger)
    customerService := customer.NewService(db, logger)
    walletService := wallet.NewService(db, logger, kafkaProducer)

    // HTTP Handlers
    authHandler := auth.NewHandler(authService)
    customerHandler := customer.NewHandler(customerService)
    walletHandler := wallet.NewHandler(walletService)

    // Middleware
    authMiddleware := auth.Middleware(authService)

    // Routes
    mux := http.NewServeMux()

    // Health check
    mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    // Auth routes (public)
    authHandler.RegisterRoutes(mux)

    // Protected routes
    customerHandler.RegisterRoutes(mux, authMiddleware)
    walletHandler.RegisterRoutes(mux, authMiddleware)

    // Start outbox worker
    outboxWorker := postgres.NewOutboxWorker(db, kafkaProducer, logger)
    go outboxWorker.Start(context.Background())

    // HTTP Server
    server := &http.Server{
        Addr:         fmt.Sprintf(":%d", cfg.Port),
        Handler:      mux,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Start server
    go func() {
        logger.Info("starting server", zap.Int("port", cfg.Port))
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            logger.Fatal("server failed", zap.Error(err))
        }
    }()

    // Graceful shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    logger.Info("shutting down server...")

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    if err := server.Shutdown(ctx); err != nil {
        logger.Fatal("server forced to shutdown", zap.Error(err))
    }

    logger.Info("server exited")
}

type Config struct {
    Port          int
    DatabaseURL   string
    RedisURL      string
    KafkaBrokers  []string
    JWTSecret     string
}

func loadConfig() Config {
    return Config{
        Port:         getEnvInt("PORT", 8080),
        DatabaseURL:  getEnv("DATABASE_URL", ""),
        RedisURL:     getEnv("REDIS_URL", "localhost:6379"),
        KafkaBrokers: []string{getEnv("KAFKA_BROKERS", "localhost:9092")},
        JWTSecret:    getEnv("JWT_SECRET", ""),
    }
}

func getEnv(key, fallback string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return fallback
}

func getEnvInt(key string, fallback int) int {
    if value := os.Getenv(key); value != "" {
        var i int
        fmt.Sscanf(value, "%d", &i)
        return i
    }
    return fallback
}
```

---

## Implementation Examples

### Authentication Module

```go
// internal/operations/auth/service.go
package auth

import (
    "context"
    "database/sql"
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "go.uber.org/zap"
    "golang.org/x/crypto/bcrypt"
)

type Service struct {
    db        *sql.DB
    jwtSecret string
    logger    *zap.Logger
}

func NewService(db *sql.DB, jwtSecret string, logger *zap.Logger) *Service {
    return &Service{
        db:        db,
        jwtSecret: jwtSecret,
        logger:    logger,
    }
}

func (s *Service) Login(ctx context.Context, email, password string) (*LoginResult, error) {
    // Get user
    var user struct {
        ID           string
        Email        string
        PasswordHash string
        UserType     string
    }

    query := `
        SELECT id, email, password, 'customer' as user_type
        FROM customers
        WHERE email = $1
        UNION
        SELECT id, email, password, 'business' as user_type
        FROM businesses
        WHERE email = $1
    `

    err := s.db.QueryRowContext(ctx, query, email).Scan(
        &user.ID, &user.Email, &user.PasswordHash, &user.UserType,
    )
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, ErrInvalidCredentials
        }
        return nil, err
    }

    // Verify password
    if err := bcrypt.CompareHashAndPassword(
        []byte(user.PasswordHash),
        []byte(password),
    ); err != nil {
        return nil, ErrInvalidCredentials
    }

    // Generate tokens
    accessToken, err := s.generateToken(user.ID, user.UserType, 15*time.Minute)
    if err != nil {
        return nil, err
    }

    refreshToken, err := s.generateToken(user.ID, user.UserType, 7*24*time.Hour)
    if err != nil {
        return nil, err
    }

    // Create session
    sessionID, err := s.createSession(ctx, user.ID, user.UserType, accessToken, refreshToken)
    if err != nil {
        return nil, err
    }

    return &LoginResult{
        UserID:       user.ID,
        UserType:     user.UserType,
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        SessionID:    sessionID,
        ExpiresAt:    time.Now().Add(15 * time.Minute),
    }, nil
}

func (s *Service) VerifyToken(ctx context.Context, tokenString string) (*TokenClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(s.jwtSecret), nil
    })

    if err != nil {
        return nil, ErrInvalidToken
    }

    if claims, ok := token.Claims.(*TokenClaims); ok && token.Valid {
        return claims, nil
    }

    return nil, ErrInvalidToken
}

func (s *Service) generateToken(userID, userType string, duration time.Duration) (string, error) {
    claims := TokenClaims{
        UserID:   userID,
        UserType: userType,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(s.jwtSecret))
}

func (s *Service) createSession(ctx context.Context, userID, userType, accessToken, refreshToken string) (string, error) {
    sessionID := uuid.New().String()

    query := `
        INSERT INTO sessions (id, user_id, user_type, access_token, refresh_token, created_at)
        VALUES ($1, $2, $3, $4, $5, NOW())
    `

    _, err := s.db.ExecContext(ctx, query, sessionID, userID, userType, accessToken, refreshToken)
    return sessionID, err
}

// internal/operations/auth/middleware.go
package auth

import (
    "context"
    "net/http"
    "strings"
)

func Middleware(authService *Service) func(http.HandlerFunc) http.HandlerFunc {
    return func(next http.HandlerFunc) http.HandlerFunc {
        return func(w http.ResponseWriter, r *http.Request) {
            // Extract token
            authHeader := r.Header.Get("Authorization")
            if authHeader == "" {
                http.Error(w, "missing authorization header", http.StatusUnauthorized)
                return
            }

            parts := strings.Split(authHeader, " ")
            if len(parts) != 2 || parts[0] != "Bearer" {
                http.Error(w, "invalid authorization header", http.StatusUnauthorized)
                return
            }

            token := parts[1]

            // Verify token
            claims, err := authService.VerifyToken(r.Context(), token)
            if err != nil {
                http.Error(w, "invalid token", http.StatusUnauthorized)
                return
            }

            // Add to context
            ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
            ctx = context.WithValue(ctx, "user_type", claims.UserType)

            next(w, r.WithContext(ctx))
        }
    }
}

// internal/operations/auth/models.go
package auth

import (
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type TokenClaims struct {
    UserID   string `json:"user_id"`
    UserType string `json:"user_type"`
    jwt.RegisteredClaims
}

type LoginResult struct {
    UserID       string    `json:"user_id"`
    UserType     string    `json:"user_type"`
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
    SessionID    string    `json:"session_id"`
    ExpiresAt    time.Time `json:"expires_at"`
}

var (
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrInvalidToken       = errors.New("invalid token")
)
```

### Wallet Module

```go
// internal/banking/wallet/service.go
package wallet

import (
    "context"
    "database/sql"
    "fmt"

    "github.com/shopspring/decimal"
    "go.uber.org/zap"
)

type Service struct {
    db     *sql.DB
    logger *zap.Logger
    kafka  KafkaProducer
}

func NewService(db *sql.DB, logger *zap.Logger, kafka KafkaProducer) *Service {
    return &Service{
        db:     db,
        logger: logger,
        kafka:  kafka,
    }
}

func (s *Service) Create(ctx context.Context, params CreateParams) (*Wallet, error) {
    wallet := &Wallet{
        ID:            uuid.New().String(),
        UserID:        params.UserID,
        UserType:      params.UserType,
        AccountNumber: generateAccountNumber(),
        Currency:      params.Currency,
        Balance:       decimal.Zero,
        Status:        StatusActive,
        CreatedAt:     time.Now(),
    }

    query := `
        INSERT INTO wallets (id, user_id, user_type, account_number, currency, balance, status, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    `

    _, err := s.db.ExecContext(ctx, query,
        wallet.ID, wallet.UserID, wallet.UserType, wallet.AccountNumber,
        wallet.Currency, wallet.Balance, wallet.Status, wallet.CreatedAt,
    )

    if err != nil {
        return nil, fmt.Errorf("create wallet: %w", err)
    }

    return wallet, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*Wallet, error) {
    query := `
        SELECT id, user_id, user_type, account_number, currency, balance, status, created_at
        FROM wallets
        WHERE id = $1
    `

    var wallet Wallet
    err := s.db.QueryRowContext(ctx, query, id).Scan(
        &wallet.ID, &wallet.UserID, &wallet.UserType, &wallet.AccountNumber,
        &wallet.Currency, &wallet.Balance, &wallet.Status, &wallet.CreatedAt,
    )

    if err == sql.ErrNoRows {
        return nil, ErrWalletNotFound
    }

    return &wallet, err
}

func (s *Service) GetByUserID(ctx context.Context, userID, userType, currency string) (*Wallet, error) {
    query := `
        SELECT id, user_id, user_type, account_number, currency, balance, status, created_at
        FROM wallets
        WHERE user_id = $1 AND user_type = $2 AND currency = $3
    `

    var wallet Wallet
    err := s.db.QueryRowContext(ctx, query, userID, userType, currency).Scan(
        &wallet.ID, &wallet.UserID, &wallet.UserType, &wallet.AccountNumber,
        &wallet.Currency, &wallet.Balance, &wallet.Status, &wallet.CreatedAt,
    )

    if err == sql.ErrNoRows {
        return nil, ErrWalletNotFound
    }

    return &wallet, err
}

func generateAccountNumber() string {
    // Generate 10-digit account number
    return fmt.Sprintf("%010d", time.Now().UnixNano()%10000000000)
}
```

---

## Core Banking Infrastructure (CBS)

These components are **required** for CBN-compliant banking operations. They implement double-entry bookkeeping and provide the accounting foundation.

### Ledger System

The ledger system maintains real-time balances for all accounts. Every financial transaction results in ledger entries.

```go
// internal/banking/ledger/models.go
package ledger

import (
    "time"
    "github.com/shopspring/decimal"
)

// GeneralLedger represents a master account balance
// This is the source of truth for all financial balances
type GeneralLedger struct {
    ID            int64           `json:"id"`
    AccountCode   string          `json:"account_code"`   // Chart of account code
    AccountName   string          `json:"account_name"`
    DebitBalance  decimal.Decimal `json:"debit_balance"`  // Total debits
    CreditBalance decimal.Decimal `json:"credit_balance"` // Total credits
    Country       string          `json:"country"`
    Currency      string          `json:"currency"`
    CreatedAt     time.Time       `json:"created_at"`
    UpdatedAt     time.Time       `json:"updated_at"`
}

// Balance returns the net balance (debits - credits for assets, credits - debits for liabilities)
func (gl *GeneralLedger) Balance(accountType string) decimal.Decimal {
    switch accountType {
    case "asset", "expense":
        return gl.DebitBalance.Sub(gl.CreditBalance)
    case "liability", "equity", "revenue":
        return gl.CreditBalance.Sub(gl.DebitBalance)
    default:
        return gl.DebitBalance.Sub(gl.CreditBalance)
    }
}

// internal/banking/ledger/service.go
package ledger

import (
    "context"
    "database/sql"
    "fmt"
    "time"

    "github.com/shopspring/decimal"
    "go.uber.org/zap"
)

type Service struct {
    db     *sql.DB
    logger *zap.Logger
}

func NewService(db *sql.DB, logger *zap.Logger) *Service {
    return &Service{db: db, logger: logger}
}

// PostEntry posts a debit or credit to the general ledger
// This should only be called within a transaction alongside journal entry creation
func (s *Service) PostEntry(ctx context.Context, tx *sql.Tx, entry PostEntryParams) error {
    // Upsert the ledger balance
    query := `
        INSERT INTO general_ledger (account_code, account_name, debit_balance, credit_balance, country, currency, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
        ON CONFLICT (account_code, country, currency)
        DO UPDATE SET
            debit_balance = general_ledger.debit_balance + EXCLUDED.debit_balance,
            credit_balance = general_ledger.credit_balance + EXCLUDED.credit_balance,
            updated_at = NOW()
    `

    var debit, credit decimal.Decimal
    if entry.EntryType == "debit" {
        debit = entry.Amount
    } else {
        credit = entry.Amount
    }

    _, err := tx.ExecContext(ctx, query,
        entry.AccountCode, entry.AccountName, debit, credit, entry.Country, entry.Currency)
    if err != nil {
        return fmt.Errorf("post to general ledger: %w", err)
    }

    s.logger.Debug("posted to general ledger",
        zap.String("account_code", entry.AccountCode),
        zap.String("entry_type", entry.EntryType),
        zap.String("amount", entry.Amount.String()),
    )

    return nil
}

// GetBalance retrieves the current balance for an account
func (s *Service) GetBalance(ctx context.Context, accountCode, country, currency string) (*GeneralLedger, error) {
    query := `
        SELECT id, account_code, account_name, debit_balance, credit_balance, country, currency, created_at, updated_at
        FROM general_ledger
        WHERE account_code = $1 AND country = $2 AND currency = $3
    `

    var gl GeneralLedger
    err := s.db.QueryRowContext(ctx, query, accountCode, country, currency).Scan(
        &gl.ID, &gl.AccountCode, &gl.AccountName, &gl.DebitBalance, &gl.CreditBalance,
        &gl.Country, &gl.Currency, &gl.CreatedAt, &gl.UpdatedAt,
    )
    if err == sql.ErrNoRows {
        return nil, ErrAccountNotFound
    }
    return &gl, err
}

type PostEntryParams struct {
    AccountCode string
    AccountName string
    EntryType   string // "debit" or "credit"
    Amount      decimal.Decimal
    Country     string
    Currency    string
}
```

### Journal Entry (Double-Entry Bookkeeping)

Every financial transaction creates a journal entry with balanced debit/credit lines. This is the audit trail.

```go
// internal/banking/journal/models.go
package journal

import (
    "fmt"
    "time"

    "github.com/shopspring/decimal"
)

// Entry represents a complete accounting transaction
// The sum of debits MUST equal the sum of credits
type Entry struct {
    ID              int64           `json:"id"`
    Reference       string          `json:"reference"`
    TransactionType string          `json:"transaction_type"` // TRANSFER, FUNDING, FEE
    Narration       string          `json:"narration"`
    Country         string          `json:"country"`
    Currency        string          `json:"currency"`
    TotalAmount     decimal.Decimal `json:"total_amount"`
    Status          string          `json:"status"` // POSTED, REVERSED
    ReversalOf      *int64          `json:"reversal_of,omitempty"`
    PostedAt        time.Time       `json:"posted_at"`
    CreatedAt       time.Time       `json:"created_at"`
    Lines           []Line          `json:"lines"`
}

// Line represents a single debit or credit posting
type Line struct {
    ID         int64           `json:"id"`
    EntryID    int64           `json:"entry_id"`
    Account    string          `json:"account"`    // GL account code
    EntryType  string          `json:"entry_type"` // DEBIT or CREDIT
    Amount     decimal.Decimal `json:"amount"`
    WalletID   *int64          `json:"wallet_id,omitempty"`
    WalletType *string         `json:"wallet_type,omitempty"` // CUSTOMER or BUSINESS
}

// CreateParams for creating a new journal entry
type CreateParams struct {
    Reference       string
    TransactionType string
    Narration       string
    Country         string
    Currency        string
    TotalAmount     decimal.Decimal
    Lines           []Line
}

// Validate ensures debits equal credits
func (e *Entry) Validate() error {
    var debits, credits decimal.Decimal
    for _, line := range e.Lines {
        if line.EntryType == "DEBIT" {
            debits = debits.Add(line.Amount)
        } else {
            credits = credits.Add(line.Amount)
        }
    }
    if !debits.Equal(credits) {
        return fmt.Errorf("unbalanced: debits=%s credits=%s", debits, credits)
    }
    return nil
}

// internal/banking/journal/service.go
package journal

import (
    "context"
    "database/sql"
    "fmt"

    "go.uber.org/zap"

    "promeys-api/internal/banking/ledger"
)

type Service struct {
    db     *sql.DB
    logger *zap.Logger
    ledger *ledger.Service
}

func NewService(db *sql.DB, logger *zap.Logger, ledger *ledger.Service) *Service {
    return &Service{db: db, logger: logger, ledger: ledger}
}

// Create creates a journal entry and posts to ledgers atomically
func (s *Service) Create(ctx context.Context, params CreateParams) (*Entry, error) {
    entry := &Entry{
        Reference:       params.Reference,
        TransactionType: params.TransactionType,
        Narration:       params.Narration,
        Country:         params.Country,
        Currency:        params.Currency,
        TotalAmount:     params.TotalAmount,
        Status:          "POSTED",
        Lines:           params.Lines,
    }

    if err := entry.Validate(); err != nil {
        return nil, err
    }

    tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
    if err != nil {
        return nil, fmt.Errorf("begin tx: %w", err)
    }
    defer tx.Rollback()

    // Insert journal entry
    entry.ID, err = s.insertEntry(ctx, tx, entry)
    if err != nil {
        return nil, fmt.Errorf("insert entry: %w", err)
    }

    // Insert lines and post to ledgers
    for i := range entry.Lines {
        line := &entry.Lines[i]
        line.EntryID = entry.ID

        if err := s.insertLine(ctx, tx, line); err != nil {
            return nil, fmt.Errorf("insert line: %w", err)
        }

        // Post to general ledger
        if err := s.ledger.Post(ctx, tx, line.Account, line.EntryType, line.Amount, entry.Country, entry.Currency); err != nil {
            return nil, fmt.Errorf("post to GL: %w", err)
        }

        // Post to wallet ledger if applicable
        if line.WalletID != nil {
            if err := s.ledger.PostWallet(ctx, tx, *line.WalletID, *line.WalletType, line.EntryType, line.Amount, entry.Reference); err != nil {
                return nil, fmt.Errorf("post to wallet ledger: %w", err)
            }
        }
    }

    if err := tx.Commit(); err != nil {
        return nil, fmt.Errorf("commit: %w", err)
    }

    s.logger.Info("journal entry created",
        zap.Int64("id", entry.ID),
        zap.String("ref", entry.Reference),
    )

    return entry, nil
}

// Reverse creates a reversal entry (swaps debits/credits)
func (s *Service) Reverse(ctx context.Context, entryID int64, reason string) (*Entry, error) {
    original, err := s.GetByID(ctx, entryID)
    if err != nil {
        return nil, err
    }

    if original.Status == "REVERSED" {
        return nil, ErrAlreadyReversed
    }

    // Swap debit/credit for each line
    reversalLines := make([]Line, len(original.Lines))
    for i, line := range original.Lines {
        reversalLines[i] = Line{
            Account:    line.Account,
            EntryType:  swapType(line.EntryType),
            Amount:     line.Amount,
            WalletID:   line.WalletID,
            WalletType: line.WalletType,
        }
    }

    return s.Create(ctx, CreateParams{
        Reference:       fmt.Sprintf("REV-%s", original.Reference),
        TransactionType: "REVERSAL",
        Narration:       fmt.Sprintf("Reversal: %s", reason),
        Country:         original.Country,
        Currency:        original.Currency,
        TotalAmount:     original.TotalAmount,
        Lines:           reversalLines,
    })
}

func swapType(t string) string {
    if t == "DEBIT" {
        return "CREDIT"
    }
    return "DEBIT"
}
```

### Posting Rules

Posting rules define how transactions map to GL accounts automatically.

```go
// internal/banking/posting/models.go
package posting

import "time"

// Rule defines how a transaction type maps to accounts
type Rule struct {
    ID              int64     `json:"id"`
    TransactionType string    `json:"transaction_type"` // TRANSFER, FUNDING, etc.
    DebitAccount    string    `json:"debit_account"`    // GL account for debit
    CreditAccount   string    `json:"credit_account"`   // GL account for credit
    IsActive        bool      `json:"is_active"`
    CreatedAt       time.Time `json:"created_at"`
}

// Context provides values for determining accounts
type Context struct {
    SenderWalletID    int64
    SenderType        string // CUSTOMER or BUSINESS
    RecipientWalletID int64
    RecipientType     string
    TransactionType   string
}

// internal/banking/posting/engine.go
package posting

import (
    "fmt"

    "promeys-api/internal/banking/journal"
)

// Engine builds journal lines from rules
type Engine struct {
    rules map[string]*Rule
}

func NewEngine(rules []*Rule) *Engine {
    m := make(map[string]*Rule)
    for _, r := range rules {
        if r.IsActive {
            m[r.TransactionType] = r
        }
    }
    return &Engine{rules: m}
}

// BuildLines generates journal lines for a transaction
func (e *Engine) BuildLines(ctx Context, amount decimal.Decimal) ([]journal.Line, error) {
    rule, ok := e.rules[ctx.TransactionType]
    if !ok {
        return nil, fmt.Errorf("no rule for: %s", ctx.TransactionType)
    }

    // Evaluate templates
    debitAccount, err := e.evaluateTemplate(rule.DebitTemplate, ctx)
    if err != nil {
        return nil, fmt.Errorf("evaluate debit template: %w", err)
    }

    creditAccount, err := e.evaluateTemplate(rule.CreditTemplate, ctx)
    if err != nil {
        return nil, fmt.Errorf("evaluate credit template: %w", err)
    }

    // Build lines
    lines := []journal.Line{
        {
            AccountCode: debitAccount,
            AccountName: e.getAccountName(debitAccount),
            EntryType:   "DEBIT",
            Amount:      amount,
            EntityType:  &ctx.SenderEntityType,
            EntityID:    &ctx.SenderEntityID,
            WalletID:    &ctx.SenderWalletID,
        },
        {
            AccountCode: creditAccount,
            AccountName: e.getAccountName(creditAccount),
            EntryType:   "CREDIT",
            Amount:      amount,
            EntityType:  &ctx.RecipientEntityType,
            EntityID:    &ctx.RecipientEntityID,
            WalletID:    &ctx.RecipientWalletID,
        },
    }

    return lines, nil
}

func (e *Engine) evaluateTemplate(tmplStr string, ctx Context) (string, error) {
    tmpl, err := template.New("posting").Parse(tmplStr)
    if err != nil {
        return "", err
    }

    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, ctx); err != nil {
        return "", err
    }

    return strings.TrimSpace(buf.String()), nil
}

// Example posting rule templates:
// DebitTemplate:  "{{if eq .SenderEntityType \"CUSTOMER\"}}1001-CUSTOMER-WALLET{{else}}1002-BUSINESS-WALLET{{end}}"
// CreditTemplate: "{{if eq .RecipientEntityType \"CUSTOMER\"}}1001-CUSTOMER-WALLET{{else}}1002-BUSINESS-WALLET{{end}}"
```

### Chart of Accounts (GL Account Codes)

Standardized account codes for CBN-compliant financial tracking.

```go
// internal/banking/account/constants.go
package account

// Account type prefixes (following standard accounting convention)
const (
    // Assets (1xxx)
    AssetPrefix          = "1"
    CustomerWalletCode   = "1001" // Customer wallet balances
    BusinessWalletCode   = "1002" // Business wallet balances
    PocketCode           = "1003" // Savings pockets
    NostroCode           = "1004" // Nostro/settlement accounts
    ReceivablesCode      = "1100" // Accounts receivable

    // Liabilities (2xxx)
    LiabilityPrefix      = "2"
    CustomerLiabilityCode = "2001" // Owed to customers
    BusinessLiabilityCode = "2002" // Owed to businesses

    // Equity (3xxx)
    EquityPrefix         = "3"
    RetainedEarningsCode = "3001"

    // Revenue (4xxx)
    RevenuePrefix        = "4"
    TransferFeeCode      = "4001" // Transfer fee revenue
    SubscriptionFeeCode  = "4002" // Subscription revenue
    FundingFeeCode       = "4003" // Funding fee revenue

    // Expenses (5xxx)
    ExpensePrefix        = "5"
    ProviderFeeCode      = "5001" // Payment provider fees
    OperatingExpenseCode = "5002"
)

// AccountTypes for balance calculations
var AccountTypes = map[string]string{
    "1": "asset",
    "2": "liability",
    "3": "equity",
    "4": "revenue",
    "5": "expense",
}

func GetAccountType(accountCode string) string {
    if len(accountCode) > 0 {
        prefix := string(accountCode[0])
        if t, ok := AccountTypes[prefix]; ok {
            return t
        }
    }
    return "asset" // default
}
```

---

## Database Patterns

### Connection & Transaction Wrapper

```go
// internal/platform/postgres/db.go
package postgres

import (
    "context"
    "database/sql"
    "fmt"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
)

func Connect(dsn string) (*sql.DB, error) {
    db, err := sql.Open("pgx", dsn)
    if err != nil {
        return nil, fmt.Errorf("open database: %w", err)
    }

    // Connection pool settings
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)
    db.SetConnMaxIdleTime(10 * time.Minute)

    // Ping to verify
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := db.PingContext(ctx); err != nil {
        return nil, fmt.Errorf("ping database: %w", err)
    }

    return db, nil
}

// WithTransaction executes fn within a database transaction
func WithTransaction(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
    tx, err := db.BeginTx(ctx, &sql.TxOptions{
        Isolation: sql.LevelSerializable,
    })
    if err != nil {
        return fmt.Errorf("begin transaction: %w", err)
    }

    defer func() {
        if p := recover(); p != nil {
            tx.Rollback()
            panic(p)
        }
    }()

    if err := fn(tx); err != nil {
        if rbErr := tx.Rollback(); rbErr != nil {
            return fmt.Errorf("rollback failed: %v (original error: %w)", rbErr, err)
        }
        return err
    }

    if err := tx.Commit(); err != nil {
        return fmt.Errorf("commit transaction: %w", err)
    }

    return nil
}
```

### Outbox Pattern (Reliable Kafka Publishing)

```go
// internal/platform/postgres/outbox.go
package postgres

import (
    "context"
    "database/sql"
    "encoding/json"
    "time"

    "go.uber.org/zap"
)

type OutboxWorker struct {
    db       *sql.DB
    kafka    KafkaProducer
    logger   *zap.Logger
    interval time.Duration
}

func NewOutboxWorker(db *sql.DB, kafka KafkaProducer, logger *zap.Logger) *OutboxWorker {
    return &OutboxWorker{
        db:       db,
        kafka:    kafka,
        logger:   logger,
        interval: 2 * time.Second,
    }
}

func (w *OutboxWorker) Start(ctx context.Context) {
    ticker := time.NewTicker(w.interval)
    defer ticker.Stop()

    w.logger.Info("outbox worker started")

    for {
        select {
        case <-ctx.Done():
            w.logger.Info("outbox worker stopped")
            return
        case <-ticker.C:
            if err := w.processMessages(ctx); err != nil {
                w.logger.Error("failed to process outbox messages", zap.Error(err))
            }
        }
    }
}

func (w *OutboxWorker) processMessages(ctx context.Context) error {
    // Get pending messages
    query := `
        SELECT id, topic, payload, created_at
        FROM outbox
        WHERE status = 'pending'
        AND retries < 5
        ORDER BY created_at
        LIMIT 100
        FOR UPDATE SKIP LOCKED
    `

    rows, err := w.db.QueryContext(ctx, query)
    if err != nil {
        return err
    }
    defer rows.Close()

    for rows.Next() {
        var msg struct {
            ID        int64
            Topic     string
            Payload   json.RawMessage
            CreatedAt time.Time
        }

        if err := rows.Scan(&msg.ID, &msg.Topic, &msg.Payload, &msg.CreatedAt); err != nil {
            w.logger.Error("failed to scan outbox message", zap.Error(err))
            continue
        }

        // Publish to Kafka
        if err := w.kafka.Publish(ctx, msg.Topic, msg.Payload); err != nil {
            w.logger.Error("failed to publish message",
                zap.Int64("outbox_id", msg.ID),
                zap.String("topic", msg.Topic),
                zap.Error(err),
            )

            // Increment retry count
            w.db.ExecContext(ctx, `
                UPDATE outbox
                SET retries = retries + 1,
                    last_error = $1,
                    updated_at = NOW()
                WHERE id = $2
            `, err.Error(), msg.ID)

            continue
        }

        // Mark as sent
        _, err := w.db.ExecContext(ctx, `
            UPDATE outbox
            SET status = 'sent', updated_at = NOW()
            WHERE id = $1
        `, msg.ID)

        if err != nil {
            w.logger.Error("failed to mark message as sent",
                zap.Int64("outbox_id", msg.ID),
                zap.Error(err),
            )
        }
    }

    return rows.Err()
}
```

---

## Async & Background Jobs

### Using Goroutines (Simple Async)

```go
// When you don't need guaranteed delivery
func (s *Service) afterTransferCreated(transfer *Transfer) {
    go func() {
        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()

        // Send notification (can fail without affecting transfer)
        if err := s.notifyTransferCompleted(ctx, transfer); err != nil {
            s.logger.Error("notification failed",
                zap.String("transfer_id", transfer.ID),
                zap.Error(err),
            )
        }
    }()
}
```

### Using Asynq (Reliable Background Jobs)

```go
// cmd/worker/processor.go
package main

import (
    "context"
    "encoding/json"

    "github.com/hibiken/asynq"
    "go.uber.org/zap"
)

type Processor struct {
    logger *zap.Logger
}

func (p *Processor) ProcessTransferNotification(ctx context.Context, task *asynq.Task) error {
    var payload struct {
        TransferID string `json:"transfer_id"`
        Amount     string `json:"amount"`
    }

    if err := json.Unmarshal(task.Payload(), &payload); err != nil {
        return err
    }

    // Send notification
    p.logger.Info("processing transfer notification",
        zap.String("transfer_id", payload.TransferID),
    )

    // ... actual notification logic

    return nil
}

// Enqueue job
func (s *Service) enqueueNotification(ctx context.Context, transfer *Transfer) error {
    payload, _ := json.Marshal(map[string]string{
        "transfer_id": transfer.ID,
        "amount":      transfer.Amount.String(),
    })

    task := asynq.NewTask("transfer:notification", payload)

    _, err := s.asynqClient.EnqueueContext(ctx, task)
    return err
}
```

---

## HTTP Layer

### Response Helpers

```go
// internal/platform/http/response.go
package http

import (
    "encoding/json"
    "net/http"
)

type Response struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Error   string      `json:"error,omitempty"`
    Message string      `json:"message,omitempty"`
}

func JSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func Error(w http.ResponseWriter, err error, status int) {
    JSON(w, status, Response{
        Success: false,
        Error:   err.Error(),
    })
}
```

### Common Middleware

```go
// internal/platform/http/middleware.go
package http

import (
    "net/http"
    "time"

    "go.uber.org/zap"
)

func Logger(logger *zap.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()

            next.ServeHTTP(w, r)

            logger.Info("request",
                zap.String("method", r.Method),
                zap.String("path", r.URL.Path),
                zap.Duration("duration", time.Since(start)),
                zap.String("ip", r.RemoteAddr),
            )
        })
    }
}

func Recovery(logger *zap.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            defer func() {
                if err := recover(); err != nil {
                    logger.Error("panic recovered",
                        zap.Any("error", err),
                        zap.String("path", r.URL.Path),
                    )

                    http.Error(w, "Internal server error", http.StatusInternalServerError)
                }
            }()

            next.ServeHTTP(w, r)
        })
    }
}

func CORS() func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.Header().Set("Access-Control-Allow-Origin", "*")
            w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
            w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

            if r.Method == "OPTIONS" {
                w.WriteHeader(http.StatusOK)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}
```

---

## Testing

### Unit Tests (Service Layer)

```go
// internal/banking/wallet/service_test.go
package wallet

import (
    "context"
    "testing"

    "github.com/DATA-DOG/go-sqlmock"
    "github.com/shopspring/decimal"
    "github.com/stretchr/testify/assert"
    "go.uber.org/zap"
)

func TestService_Create(t *testing.T) {
    // Setup mock DB
    db, mock, err := sqlmock.New()
    assert.NoError(t, err)
    defer db.Close()

    logger := zap.NewNop()
    service := NewService(db, logger, &mockKafka{})

    // Expectations
    mock.ExpectBegin()

    // Get sender balance
    mock.ExpectQuery("SELECT balance FROM wallets").
        WithArgs("wallet-1").
        WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(1000))

    // Debit sender
    mock.ExpectExec("UPDATE wallets SET balance").
        WithArgs(100, "wallet-1").
        WillReturnResult(sqlmock.NewResult(0, 1))

    // Credit recipient
    mock.ExpectExec("UPDATE wallets SET balance").
        WithArgs(100, "wallet-2").
        WillReturnResult(sqlmock.NewResult(0, 1))

    // Insert transfer
    mock.ExpectExec("INSERT INTO transfers").
        WillReturnResult(sqlmock.NewResult(1, 1))

    // Insert outbox
    mock.ExpectExec("INSERT INTO outbox").
        WillReturnResult(sqlmock.NewResult(1, 1))

    mock.ExpectCommit()

    // Execute
    transfer, err := service.Create(context.Background(), CreateParams{
        SenderWalletID:    "wallet-1",
        RecipientWalletID: "wallet-2",
        Amount:            decimal.NewFromInt(100),
        Currency:          "NGN",
    })

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, transfer)
    assert.NoError(t, mock.ExpectationsWereMet())
}

type mockKafka struct{}

func (m *mockKafka) Publish(ctx context.Context, topic string, payload interface{}) error {
    return nil
}
```

### Integration Tests

```go
// internal/banking/wallet/integration_test.go
//go:build integration

package wallet

import (
    "context"
    "database/sql"
    "testing"

    "github.com/stretchr/testify/assert"
)

func TestTransferIntegration(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer teardownTestDB(t, db)

    service := NewService(db, zap.NewNop(), &mockKafka{})

    // Create test wallets
    wallet1ID := createTestWallet(t, db, "user-1", 1000)
    wallet2ID := createTestWallet(t, db, "user-2", 0)

    // Create transfer
    transfer, err := service.Create(context.Background(), CreateParams{
        SenderWalletID:    wallet1ID,
        RecipientWalletID: wallet2ID,
        Amount:            decimal.NewFromInt(100),
        Currency:          "NGN",
    })

    assert.NoError(t, err)
    assert.NotNil(t, transfer)
    assert.Equal(t, StatusCompleted, transfer.Status)

    // Verify balances
    balance1 := getWalletBalance(t, db, wallet1ID)
    balance2 := getWalletBalance(t, db, wallet2ID)

    assert.Equal(t, "900", balance1.String())
    assert.Equal(t, "100", balance2.String())
}
```

---

## Boundary Interfaces (Future Service Splitting)

These interfaces define contracts between the Banking (CBS) and Operations layers. They enable future extraction into separate microservices without code changes.

### Banking Interfaces

```go
// internal/banking/interfaces.go
package banking

import (
    "context"
    "time"

    "github.com/shopspring/decimal"
)

// WalletService defines operations on customer and business wallets
// Operations modules should depend on this interface, not concrete implementations
type WalletService interface {
    // Customer wallet operations
    GetCustomerWallet(ctx context.Context, customerID, currency string) (*CustomerWallet, error)
    GetCustomerWalletBalance(ctx context.Context, walletID int64) (*WalletBalance, error)
    CreateCustomerWallet(ctx context.Context, params CreateCustomerWalletParams) (*CustomerWallet, error)

    // Business wallet operations
    GetBusinessWallet(ctx context.Context, businessID, currency string) (*BusinessWallet, error)
    GetBusinessWalletBalance(ctx context.Context, walletID int64) (*WalletBalance, error)
    CreateBusinessWallet(ctx context.Context, params CreateBusinessWalletParams) (*BusinessWallet, error)

    // Transfer operations
    CreateTransfer(ctx context.Context, params CreateTransferParams) (*TransferResult, error)

    // Transaction history
    ListTransactions(ctx context.Context, filter TransactionFilter) (*PaginatedTransactions, error)
}

// LedgerService defines ledger read operations
type LedgerService interface {
    GetGeneralLedgerBalance(ctx context.Context, accountCode, country, currency string) (*LedgerBalance, error)
    ReadCustomerWalletLedger(ctx context.Context, walletID int64, limit, offset int) (*LedgerEntries, error)
    ReadBusinessWalletLedger(ctx context.Context, walletID int64, limit, offset int) (*LedgerEntries, error)
}

// JournalService defines journal entry operations
type JournalService interface {
    Create(ctx context.Context, params CreateEntryParams) (*Entry, error)
    GetByID(ctx context.Context, id int64) (*Entry, error)
    GetByReference(ctx context.Context, reference string) (*Entry, error)
    Reverse(ctx context.Context, entryID int64, reason string) (*Entry, error)
}

// FundingService defines funding/deposit operations
type FundingService interface {
    Initiate(ctx context.Context, params InitiateFundingParams) (*FundingResult, error)
    Confirm(ctx context.Context, reference string) error
    GetStatus(ctx context.Context, reference string) (*FundingStatus, error)
    ProcessWebhook(ctx context.Context, provider string, payload []byte) error
}

// PocketService defines savings pocket operations
type PocketService interface {
    Create(ctx context.Context, params CreatePocketParams) (*Pocket, error)
    Get(ctx context.Context, pocketID int64) (*Pocket, error)
    GetBalance(ctx context.Context, pocketID int64) (decimal.Decimal, error)
    Fund(ctx context.Context, params FundPocketParams) (*PocketTransaction, error)
    Withdraw(ctx context.Context, params WithdrawPocketParams) (*PocketTransaction, error)
    Delete(ctx context.Context, pocketID int64) error
    List(ctx context.Context, customerID string) ([]*Pocket, error)
}

// ScheduleService defines scheduled transaction operations
type ScheduleService interface {
    Create(ctx context.Context, params CreateScheduleParams) (*Schedule, error)
    Get(ctx context.Context, scheduleID int64) (*Schedule, error)
    Pause(ctx context.Context, scheduleID int64) error
    Resume(ctx context.Context, scheduleID int64) error
    Delete(ctx context.Context, scheduleID int64) error
    GetDue(ctx context.Context) ([]*Schedule, error)
}

// StatementService defines statement generation operations
type StatementService interface {
    Request(ctx context.Context, params RequestStatementParams) (*StatementRequest, error)
    Get(ctx context.Context, statementID int64) (*Statement, error)
    Generate(ctx context.Context, statementID int64) ([]byte, error) // Returns PDF bytes
}

// FinancialReportService defines financial reporting operations
type FinancialReportService interface {
    GetBalanceSheet(ctx context.Context, asOfDate time.Time, country, currency string) (*BalanceSheet, error)
    GetIncomeStatement(ctx context.Context, startDate, endDate time.Time, country, currency string) (*IncomeStatement, error)
    GetCashFlowStatement(ctx context.Context, startDate, endDate time.Time, country, currency string) (*CashFlowStatement, error)
    GetTrialBalance(ctx context.Context, asOfDate time.Time, country, currency string) (*TrialBalance, error)
}

// LienService defines account hold operations
type LienService interface {
    Place(ctx context.Context, params PlaceLienParams) (*Lien, error)
    Release(ctx context.Context, lienID int64) error
    GetTotal(ctx context.Context, walletID int64) (decimal.Decimal, error)
}

// AuditLogService defines audit trail operations
type AuditLogService interface {
    Log(ctx context.Context, params CreateAuditLogParams) error
    List(ctx context.Context, filter AuditLogFilter) (*PaginatedAuditLogs, error)
}

// TokenService defines voucher token operations
type TokenService interface {
    Generate(ctx context.Context, params GenerateTokenParams) (*Token, error)
    GetByCode(ctx context.Context, code string) (*Token, error)
    Redeem(ctx context.Context, params RedeemTokenParams) (*RedemptionResult, error)
}
```

### Operations Interfaces

```go
// internal/operations/interfaces.go
package operations

import (
    "context"
)

// CustomerService defines customer profile operations
// Banking modules should depend on this interface for customer lookups
type CustomerService interface {
    Get(ctx context.Context, customerID string) (*Customer, error)
    GetByPhone(ctx context.Context, phone string) (*Customer, error)
    Create(ctx context.Context, params CreateCustomerParams) (*Customer, error)
    Update(ctx context.Context, params UpdateCustomerParams) (*Customer, error)
    LookupAccount(ctx context.Context, accountNumber, bankCode string) (*AccountLookupResult, error)
}

// BusinessService defines business entity operations
type BusinessService interface {
    Get(ctx context.Context, businessID string) (*Business, error)
    Create(ctx context.Context, params CreateBusinessParams) (*Business, error)
    Update(ctx context.Context, params UpdateBusinessParams) (*Business, error)
    Discover(ctx context.Context, filter DiscoverFilter) ([]*Business, error)
}

// AuthService defines authentication operations
type AuthService interface {
    Login(ctx context.Context, params LoginParams) (*AuthResult, error)
    Logout(ctx context.Context, sessionID string) error
    RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error)
    ValidateToken(ctx context.Context, token string) (*TokenClaims, error)
}

// KycService defines KYC/AML compliance operations
// Critical: Banking modules call this to enforce transaction limits
type KycService interface {
    CheckLimit(ctx context.Context, entityType, entityID string, amount decimal.Decimal, txType string) (*LimitCheckResult, error)
    EnforceLimit(ctx context.Context, params EnforceLimitParams) error
    GetStatus(ctx context.Context, entityType, entityID string) (*KycStatus, error)
}

// NotificationService defines notification operations
type NotificationService interface {
    Send(ctx context.Context, params SendNotificationParams) error
    GetTemplate(ctx context.Context, templateName string) (*NotificationTemplate, error)
}

// FeeConfigService defines fee calculation operations
// Critical: Banking modules call this to determine transaction fees
type FeeConfigService interface {
    Calculate(ctx context.Context, feeType string, amount decimal.Decimal, country, currency string) (*FeeCalculation, error)
    Get(ctx context.Context, feeType, country, currency string) (*FeeConfig, error)
}

// SubscriptionService defines business subscription operations
type SubscriptionService interface {
    Get(ctx context.Context, subscriptionID string) (*Subscription, error)
    GetByBusiness(ctx context.Context, businessID string) (*Subscription, error)
    CreateInvoice(ctx context.Context, params CreateInvoiceParams) (*Invoice, error)
}
```

### Cross-Module Communication Pattern

**IMPORTANT**: Banking modules should NEVER directly import from Operations (and vice versa). Use interfaces.

```go
// BAD: Direct import creates tight coupling
import "promeys-api/internal/operations/kyc"

type WalletService struct {
    kycService *kyc.Service  // Direct dependency - breaks separation!
}

// GOOD: Interface-based dependency injection
type WalletService struct {
    kycChecker operations.KycService  // Interface dependency - enables split!
}

// Wire everything together in cmd/api/main.go
func main() {
    // Create operations services
    kycService := kyc.NewService(db, logger)
    feeService := fee.NewService(db, logger)
    notificationService := notification.NewService(db, kafka, logger)

    // Create banking services with interface dependencies
    walletService := wallet.NewService(
        db, logger, kafkaProducer,
        kycService,          // Passed as operations.KycService
        feeService,          // Passed as operations.FeeConfigService
        notificationService, // Passed as operations.NotificationService
    )
}
```

### Future Split Strategy

When you're ready to split into microservices:

```
                    ┌──────────────────┐
                    │   API Gateway    │
                    └────────┬─────────┘
                             │
              ┌──────────────┴──────────────┐
              │                             │
     ┌────────▼────────┐          ┌─────────▼────────┐
     │ Banking Service │   gRPC   │ Operations       │
     │  (internal/     │◄────────►│ Service          │
     │   banking/)     │  Kafka   │ (internal/       │
     │                 │          │  operations/)    │
     └─────────────────┘          └──────────────────┘
              │                             │
     ┌────────▼────────┐          ┌─────────▼────────┐
     │ Banking DB      │          │ Operations DB    │
     │ (001_*.sql)     │          │ (002_*.sql)      │
     └─────────────────┘          └──────────────────┘
```

1. **Replace interface implementations** with gRPC/HTTP clients
2. **Use Kafka events** for async communication (already have outbox pattern)
3. **Separate databases** using existing migration split
4. **No code changes** to business logic - just dependency injection

---

## Financial Reporting (CBN Compliance)

Financial reports are required for regulatory compliance. These are generated from the general ledger.

```go
// internal/banking/report/balance_sheet.go
package report

import (
    "context"
    "time"

    "github.com/shopspring/decimal"
)

type BalanceSheetGenerator struct {
    ledgerService banking.LedgerService
}

// BalanceSheet represents assets, liabilities, and equity at a point in time
type BalanceSheet struct {
    AsOfDate      time.Time       `json:"as_of_date"`
    Country       string          `json:"country"`
    Currency      string          `json:"currency"`

    // Assets (1xxx accounts)
    Assets        AssetSection    `json:"assets"`
    TotalAssets   decimal.Decimal `json:"total_assets"`

    // Liabilities (2xxx accounts)
    Liabilities   LiabilitySection `json:"liabilities"`
    TotalLiabilities decimal.Decimal `json:"total_liabilities"`

    // Equity (3xxx accounts)
    Equity        EquitySection    `json:"equity"`
    TotalEquity   decimal.Decimal `json:"total_equity"`

    // Must balance: Assets = Liabilities + Equity
    IsBalanced    bool            `json:"is_balanced"`
}

type AssetSection struct {
    CustomerWallets   decimal.Decimal `json:"customer_wallets"`   // 1001
    BusinessWallets   decimal.Decimal `json:"business_wallets"`   // 1002
    Pockets           decimal.Decimal `json:"pockets"`            // 1003
    NostroAccounts    decimal.Decimal `json:"nostro_accounts"`    // 1004
    Receivables       decimal.Decimal `json:"receivables"`        // 1100
}

func (g *BalanceSheetGenerator) Generate(ctx context.Context, asOfDate time.Time, country, currency string) (*BalanceSheet, error) {
    bs := &BalanceSheet{
        AsOfDate: asOfDate,
        Country:  country,
        Currency: currency,
    }

    // Fetch asset balances
    customerWallets, _ := g.ledgerService.GetGeneralLedgerBalance(ctx, "1001", country, currency)
    businessWallets, _ := g.ledgerService.GetGeneralLedgerBalance(ctx, "1002", country, currency)
    pockets, _ := g.ledgerService.GetGeneralLedgerBalance(ctx, "1003", country, currency)
    nostro, _ := g.ledgerService.GetGeneralLedgerBalance(ctx, "1004", country, currency)

    bs.Assets.CustomerWallets = customerWallets.Balance
    bs.Assets.BusinessWallets = businessWallets.Balance
    bs.Assets.Pockets = pockets.Balance
    bs.Assets.NostroAccounts = nostro.Balance

    bs.TotalAssets = bs.Assets.CustomerWallets.
        Add(bs.Assets.BusinessWallets).
        Add(bs.Assets.Pockets).
        Add(bs.Assets.NostroAccounts)

    // Fetch liability balances (similar pattern for 2xxx accounts)
    // ...

    // Fetch equity balances (similar pattern for 3xxx accounts)
    // ...

    // Verify balance equation: Assets = Liabilities + Equity
    bs.IsBalanced = bs.TotalAssets.Equal(bs.TotalLiabilities.Add(bs.TotalEquity))

    return bs, nil
}

// internal/banking/report/trial_balance.go
package report

// TrialBalance lists all accounts with their debit/credit balances
// Used to verify that total debits = total credits
type TrialBalance struct {
    AsOfDate      time.Time        `json:"as_of_date"`
    Country       string           `json:"country"`
    Currency      string           `json:"currency"`
    Accounts      []TrialBalanceAccount `json:"accounts"`
    TotalDebits   decimal.Decimal  `json:"total_debits"`
    TotalCredits  decimal.Decimal  `json:"total_credits"`
    IsBalanced    bool             `json:"is_balanced"`
}

type TrialBalanceAccount struct {
    AccountCode   string          `json:"account_code"`
    AccountName   string          `json:"account_name"`
    DebitBalance  decimal.Decimal `json:"debit_balance"`
    CreditBalance decimal.Decimal `json:"credit_balance"`
}
```

---

## Implementation Roadmap

> **Note**: This roadmap maintains the CBS/Operations separation. Each phase focuses on completing one domain before moving to the next.

### Phase 1: Platform Foundation
- [ ] Project structure setup (`cmd/`, `internal/banking/`, `internal/operations/`, `internal/platform/`)
- [ ] Database connection & migrations (split into 001_core_banking, 002_operations)
- [ ] Logger setup (zap with structured logging)
- [ ] Config management (viper)
- [ ] HTTP server with chi router
- [ ] Health check endpoint
- [ ] Error handling framework

### Phase 2: Core Banking Infrastructure (CBS Foundation)
- [ ] Chart of accounts setup (GL account codes)
- [ ] General ledger implementation
- [ ] Journal entry system (double-entry bookkeeping)
- [ ] Posting rules engine (template evaluation)
- [ ] Transaction model and repository
- [ ] Outbox pattern for reliable event publishing

### Phase 3: Wallet System (CBS)
- [ ] Customer wallet service
- [ ] Business wallet service
- [ ] Customer/Business wallet ledgers
- [ ] Wallet balance calculations
- [ ] Account number generation
- [ ] Wallet endpoints (create, get, list, balance)

### Phase 4: Transfer System (CBS)
- [ ] Transfer service with SERIALIZABLE transactions
- [ ] Journal entry generation for transfers
- [ ] Multi-ledger posting (sender, recipient, GL)
- [ ] Fee calculation integration (via interface)
- [ ] KYC limit checks (via interface)
- [ ] Transfer endpoints and transaction history

### Phase 5: Operations - Auth & User Management
- [ ] Customer profile service
- [ ] Business profile service
- [ ] Admin user service
- [ ] Password hashing (bcrypt)
- [ ] JWT generation & verification
- [ ] Session management (Redis-backed)
- [ ] Auth middleware & RBAC
- [ ] Login/logout/refresh endpoints

### Phase 6: Operations - Supporting Services
- [ ] KYC service & limit enforcement
- [ ] Fee configuration service & calculator
- [ ] Notification service with templates
- [ ] Permission & role management
- [ ] System logging

### Phase 7: CBS - Extended Features
- [ ] Pocket (sub-account) system
- [ ] Scheduled/recurring transactions
- [ ] Account statement generation (PDF/CSV)
- [ ] Lien/holds management
- [ ] Points/rewards system

### Phase 8: CBS - Funding & Settlement
- [ ] Funding service abstraction
- [ ] Paystack provider integration
- [ ] Virtual account channel
- [ ] Webhook handling & verification
- [ ] Sponsor/nostro account management
- [ ] Reconciliation system

### Phase 9: CBS - Financial Reporting
- [ ] Trial balance report
- [ ] Balance sheet generation
- [ ] Income statement generation
- [ ] Cash flow statement
- [ ] GL detail & reconciliation reports
- [ ] Audit log infrastructure

### Phase 10: Operations - Business Features
- [ ] Subscription & billing system
- [ ] Invoice generation
- [ ] Token/voucher system
- [ ] Product management
- [ ] Polygon (delivery zones)
- [ ] Business discovery & search

### Phase 11: Messaging & Background Jobs
- [ ] Kafka producer integration
- [ ] Outbox worker (reliable publishing)
- [ ] Kafka consumer framework
- [ ] Event handlers per domain
- [ ] Scheduled job processor (asynq)
- [ ] Cron jobs (reconciliation, billing, etc.)

### Phase 12: Testing & Quality
- [ ] Unit tests for all services
- [ ] Integration tests with test DB
- [ ] HTTP handler tests
- [ ] Journal entry balance validation tests
- [ ] Ledger reconciliation tests
- [ ] Load testing

### Phase 13: Deployment
- [ ] Docker containerization (api + worker)
- [ ] CI/CD pipeline
- [ ] Kubernetes manifests
- [ ] Monitoring setup (Prometheus + Grafana)
- [ ] Alerting for balance discrepancies
- [ ] Production deployment

---

## Key Principles to Remember

1. **Maintain Domain Separation** - `banking/` (CBS) vs `operations/` - never directly import between them
2. **Keep it Simple** - No complex abstractions, just service structs with methods
3. **Explicit over Magic** - Clear dependencies passed in constructors
4. **Standard Library First** - Use net/http, database/sql
5. **Write SQL** - No ORM, you control the queries
6. **Double-Entry Bookkeeping** - Every financial transaction creates balanced journal entries
7. **Interfaces at Boundaries** - Enable future service extraction
8. **Test with Real DB** - Integration tests matter, especially for financial operations

---

## What We Avoided

❌ Flat `internal/` structure that mixes banking with operations
❌ Simplified balance tracking without journal entries
❌ Direct imports between banking and operations modules
❌ ORM frameworks (GORM) - need control for financial transactions
❌ Heavy DI frameworks - explicit is better
❌ Simulated decorators or complex patterns

## What We Embraced

✅ **Explicit domain separation** - `banking/` and `operations/` directories
✅ **Double-entry accounting** - Journal entries with balanced debits/credits
✅ **Boundary interfaces** - Enable future microservices split
✅ **Simple service structs** with methods
✅ **Direct function calls** via interfaces
✅ **Raw SQL** with database/sql for full control
✅ **Transactional outbox** for reliable event publishing
✅ **CBN-compliant** financial reporting and audit trails

---

## Architecture Summary

```
┌─────────────────────────────────────────────────────────────┐
│                        cmd/api/                             │
│                    (wires everything)                       │
└──────────────────────────┬──────────────────────────────────┘
                           │
         ┌─────────────────┼─────────────────┐
         │                 │                 │
         ▼                 ▼                 ▼
┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐
│ internal/       │ │ internal/       │ │ internal/       │
│ banking/        │ │ operations/     │ │ platform/       │
│                 │ │                 │ │                 │
│ - wallet        │ │ - auth          │ │ - postgres      │
│ - ledger        │ │ - customer      │ │ - redis         │
│ - journal       │ │ - business      │ │ - kafka         │
│ - posting       │ │ - kyc           │ │ - http          │
│ - funding       │ │ - notification  │ │ - errors        │
│ - statement     │ │ - fee           │ │ - logger        │
│ - ...           │ │ - ...           │ │                 │
│                 │ │                 │ │                 │
│ interfaces.go   │ │ interfaces.go   │ │                 │
│ (boundary)      │ │ (boundary)      │ │                 │
└────────┬────────┘ └────────┬────────┘ └─────────────────┘
         │                   │
         │    ◄── uses ──►   │
         │    interfaces     │
         │    only           │
         ▼                   ▼
┌─────────────────┐ ┌─────────────────┐
│ Banking DB      │ │ Operations DB   │
│ (001_*.sql)     │ │ (002_*.sql)     │
└─────────────────┘ └─────────────────┘
```

This architecture:
- **Preserves** the current NestJS separation strategy
- **Enables** future microservices extraction without code changes
- **Ensures** CBN compliance with proper accounting infrastructure
- **Maintains** audit trails for all financial transactions

This is **idiomatic Go** that solves your fintech business problems while keeping the door open for scale!
