// Package routes provides HTTP route registration for the API server.
package routes

import (
	"context"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/account"
	"github.com/promeys/promeys-go/internal/banking/audit"
	"github.com/promeys/promeys-go/internal/banking/customeraccount"
	"github.com/promeys/promeys-go/internal/banking/exchange"
	"github.com/promeys/promeys-go/internal/banking/fee"
	"github.com/promeys/promeys-go/internal/banking/funding"
	"github.com/promeys/promeys-go/internal/banking/fundingmethod"
	"github.com/promeys/promeys-go/internal/banking/journal"
	"github.com/promeys/promeys-go/internal/banking/ledger"
	"github.com/promeys/promeys-go/internal/banking/lien"
	"github.com/promeys/promeys-go/internal/banking/mandate"
	"github.com/promeys/promeys-go/internal/banking/pocket"
	"github.com/promeys/promeys-go/internal/banking/points"
	"github.com/promeys/promeys-go/internal/banking/posting"
	"github.com/promeys/promeys-go/internal/banking/reconciliation"
	"github.com/promeys/promeys-go/internal/banking/report"
	"github.com/promeys/promeys-go/internal/banking/schedule"
	"github.com/promeys/promeys-go/internal/banking/sponsor"
	"github.com/promeys/promeys-go/internal/banking/statement"
	"github.com/promeys/promeys-go/internal/banking/token"
	"github.com/promeys/promeys-go/internal/banking/transaction"
	"github.com/promeys/promeys-go/internal/banking/transfer"
	"github.com/promeys/promeys-go/internal/banking/wallet"
	"github.com/promeys/promeys-go/internal/compliance"
	"github.com/promeys/promeys-go/internal/health"
	ops "github.com/promeys/promeys-go/internal/operations"
	"github.com/promeys/promeys-go/internal/privacy"
	"github.com/promeys/promeys-go/internal/operations/actionrequest"
	"github.com/promeys/promeys-go/internal/operations/admin"
	"github.com/promeys/promeys-go/internal/operations/analytics"
	"github.com/promeys/promeys-go/internal/operations/auth"
	"github.com/promeys/promeys-go/internal/operations/business"
	"github.com/promeys/promeys-go/internal/operations/customer"
	"github.com/promeys/promeys-go/internal/operations/discovery"
	"github.com/promeys/promeys-go/internal/operations/inquiry"
	"github.com/promeys/promeys-go/internal/operations/joint"
	"github.com/promeys/promeys-go/internal/operations/kyc"
	"github.com/promeys/promeys-go/internal/operations/notification"
	"github.com/promeys/promeys-go/internal/operations/permission"
	"github.com/promeys/promeys-go/internal/operations/plan"
	"github.com/promeys/promeys-go/internal/operations/polygon"
	"github.com/promeys/promeys-go/internal/operations/product"
	"github.com/promeys/promeys-go/internal/operations/risk"
	"github.com/promeys/promeys-go/internal/operations/role"
	"github.com/promeys/promeys-go/internal/operations/subscription"
	"github.com/promeys/promeys-go/internal/operations/systemlog"
	"github.com/promeys/promeys-go/internal/platform/config"
	"github.com/promeys/promeys-go/internal/platform/embedding"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
	"github.com/promeys/promeys-go/internal/platform/sse"

	_ "github.com/promeys/promeys-go/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Config holds configuration for route registration.
type Config struct {
	JWTSecretKey       string
	JWTEncryptionKey   string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration

	// Cookie settings
	SecureCookie bool   // Use Secure flag (HTTPS only) - set false for local dev
	CookieDomain string // Cookie domain (empty = current domain)

	// CORS settings
	CORSAllowedOrigins   []string
	CORSAllowCredentials bool

	// Rate limiting
	RateLimitEnabled         bool
	RateLimitAuthRequests    int
	RateLimitAuthWindow      time.Duration
	RateLimitDefaultRequests int
	RateLimitDefaultWindow   time.Duration

	// Account lockout
	LockoutEnabled       bool
	LockoutMaxAttempts   int
	LockoutDuration      time.Duration
	LockoutAttemptWindow time.Duration

	// Published privacy policy (object storage + env); not read from DB.
	PrivacyPolicyURI             string
	PrivacyPolicyVersion         string
	PrivacyPolicyEffectiveDate   string
	PrivacyPolicyContentSHA256   string
}

// DefaultConfig returns default configuration.
func DefaultConfig() Config {
	return Config{
		AccessTokenExpiry:        15 * time.Minute,
		RefreshTokenExpiry:       7 * 24 * time.Hour,
		SecureCookie:             true,       // Default to secure (HTTPS)
		CORSAllowedOrigins:       []string{}, // Empty means no CORS (safe default)
		CORSAllowCredentials:     true,
		RateLimitEnabled:         true,
		RateLimitAuthRequests:    5,
		RateLimitAuthWindow:      time.Minute,
		RateLimitDefaultRequests: 100,
		RateLimitDefaultWindow:   time.Minute,
		LockoutEnabled:           true,
		LockoutMaxAttempts:       5,
		LockoutDuration:          30 * time.Minute,
		LockoutAttemptWindow:     15 * time.Minute,
	}
}

// Dependencies holds all dependencies required by route handlers.
type Dependencies struct {
	DB     *postgres.DB
	Redis  *redis.Client
	Logger *zap.Logger
	Config Config
	// Outbox for publishing events (e.g. customer.created). Optional; if nil, no outbox events are written.
	Outbox ops.EventOutbox
	// Embedding provider for hybrid discovery search (optional; nil uses noop).
	Embedding embedding.Provider
	// Kafka config for SSE relay (optional; if empty, relay is not started).
	Kafka config.KafkaConfig
}

// RegisterResult holds the handler and any resources that need lifecycle management.
type RegisterResult struct {
	Handler http.Handler
	// Relay is the SSE Kafka relay; may be nil if Kafka not configured.
	Relay *sse.Relay
}

// Register registers all HTTP routes on the given mux and returns the
// wrapped handler with global middleware applied, plus any resources needing shutdown.
func Register(mux *http.ServeMux, deps Dependencies) RegisterResult {
	// Determine CORS origins
	corsOrigins := deps.Config.CORSAllowedOrigins
	if len(corsOrigins) == 0 {
		// If no origins configured, restrict CORS (safe default for production)
		// In development, you can set CORS_ALLOWED_ORIGINS=http://localhost:3000
		deps.Logger.Warn("no CORS origins configured, CORS disabled")
	}

	// Initialize rate limiter if enabled
	var rateLimiter *httputil.RateLimiter
	if deps.Config.RateLimitEnabled && deps.Redis != nil {
		rateLimiter = httputil.NewRateLimiter(
			deps.Redis.Client,
			httputil.WithDefaultLimit(deps.Config.RateLimitDefaultRequests, deps.Config.RateLimitDefaultWindow),
			httputil.WithEndpointLimit("/api/v1/customers/login", deps.Config.RateLimitAuthRequests, deps.Config.RateLimitAuthWindow),
			httputil.WithEndpointLimit("/api/v1/businesses/login", deps.Config.RateLimitAuthRequests, deps.Config.RateLimitAuthWindow),
			httputil.WithEndpointLimit("/api/v1/admins/login", deps.Config.RateLimitAuthRequests, deps.Config.RateLimitAuthWindow),
			httputil.WithEndpointLimit("/api/v1/auth/refresh", deps.Config.RateLimitAuthRequests*2, deps.Config.RateLimitAuthWindow),
		)
		deps.Logger.Info("rate limiting enabled",
			zap.Int("auth_requests", deps.Config.RateLimitAuthRequests),
			zap.Duration("auth_window", deps.Config.RateLimitAuthWindow),
		)
	}

	// Apply global middleware
	middleware := httputil.Chain(
		httputil.RequestID(),
		httputil.Logger(deps.Logger),
		httputil.Recovery(deps.Logger),
		httputil.SecureHeaders(),
		httputil.CORS(corsOrigins, deps.Config.CORSAllowCredentials),
		httputil.Idempotency(deps.Redis, 24*time.Hour),
		httputil.RateLimitGlobal(rateLimiter),
	)

	// Health check endpoint
	mux.HandleFunc("GET /health", healthHandler(deps))

	// Swagger UI. The httpSwagger handler extracts the mount prefix directly from r.RequestURI via regex
	// and sets it as the webdav Prefix, so http.StripPrefix must NOT be used here — it would pre-strip
	// the path and break webdav's own prefix stripping, causing all static assets to 404.
	mux.Handle("GET /swagger/", httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json")))

	// SSE broker for real-time updates
	sseBroker := sse.NewBroker(deps.Logger)
	sseBroker.Start()
	sseHandler := sse.NewHandler(sseBroker, deps.Logger)

	// SSE relay: consumes Kafka topics and broadcasts to SSE clients.
	// Uses a unique consumer group per instance for fan-out behind load balancers.
	var sseRelay *sse.Relay
	if len(deps.Kafka.Brokers) > 0 {
		relay, err := sse.NewRelay(sseBroker, deps.Kafka, sse.DefaultMappings(), deps.Logger)
		if err != nil {
			deps.Logger.Error("failed to create sse relay", zap.Error(err))
		} else {
			ctx := context.Background()
			if err := relay.Start(ctx); err != nil {
				deps.Logger.Error("failed to start sse relay", zap.Error(err))
			} else {
				sseRelay = relay
				deps.Logger.Info("sse relay started")
			}
		}
	}

	// Initialize services - Operations
	customerService := customer.NewService(deps.DB, deps.Logger, deps.Outbox)
	businessService := business.NewService(deps.DB, deps.Logger, deps.Outbox)
	adminService := admin.NewService(deps.DB, deps.Logger)
	permissionService := permission.NewService(deps.DB, deps.Logger, deps.Redis)
	roleService := role.NewService(deps.DB, deps.Logger, permissionService)
	kycService := kyc.NewService(deps.DB, deps.Logger, customerService, deps.Outbox)
	notificationService := notification.NewService(deps.DB, deps.Logger)

	jwtConfig := auth.JWTConfig{
		SecretKey:          deps.Config.JWTSecretKey,
		EncryptionKey:      deps.Config.JWTEncryptionKey,
		AccessTokenExpiry:  deps.Config.AccessTokenExpiry,
		RefreshTokenExpiry: deps.Config.RefreshTokenExpiry,
	}

	// Initialize auth service with lockout support if enabled
	var authService *auth.Service
	if deps.Config.LockoutEnabled && deps.Redis != nil {
		lockoutConfig := auth.LockoutConfig{
			Enabled:         true,
			MaxAttempts:     deps.Config.LockoutMaxAttempts,
			LockoutDuration: deps.Config.LockoutDuration,
			AttemptWindow:   deps.Config.LockoutAttemptWindow,
		}
		authService = auth.NewServiceWithLockout(deps.DB, deps.Logger, jwtConfig, customerService, businessService, adminService, deps.Redis, lockoutConfig)
		deps.Logger.Info("account lockout enabled",
			zap.Int("max_attempts", deps.Config.LockoutMaxAttempts),
			zap.Duration("lockout_duration", deps.Config.LockoutDuration),
		)
	} else {
		authService = auth.NewService(deps.DB, deps.Logger, jwtConfig, customerService, businessService, adminService)
	}

	// Initialize services - Banking (Core Banking Services)
	customerAccountService := customeraccount.NewService(deps.DB, deps.Logger)
	accountService := account.NewService(deps.DB, deps.Logger)
	walletService := wallet.NewService(deps.DB, deps.Logger)
	journalService := journal.NewService(deps.DB, deps.Logger)
	ledgerService := ledger.NewService(deps.DB, deps.Logger)
	postingService := posting.NewService(deps.DB, deps.Logger)
	transactionService := transaction.NewService(deps.DB, deps.Logger)
	feeService := fee.NewService(deps.DB, deps.Logger, deps.Redis)
	transferService := transfer.NewService(deps.DB, deps.Logger, journalService, postingService, transactionService, feeService)
	pocketService := pocket.NewService(deps.DB, deps.Logger, journalService, postingService, walletService)
	auditService := audit.NewService(deps.DB, deps.Logger)
	exchangeService := exchange.NewService(deps.DB, deps.Logger)
	sponsorService := sponsor.NewService(deps.DB, deps.Logger)
	fundingMethodService := fundingmethod.NewService(deps.DB, deps.Logger)
	mandateService := mandate.NewService(deps.DB, deps.Logger, fundingMethodService)
	provider := funding.NewMockProvider()
	fundingService := funding.NewService(deps.DB, deps.Logger, transactionService, journalService, postingService, fundingMethodService, walletService, mandateService, customerAccountService, provider, notificationService, deps.Outbox)
	lienService := lien.NewService(deps.DB, deps.Logger)
	scheduleService := schedule.NewService(deps.DB, deps.Logger)
	statementService := statement.NewService(deps.DB, deps.Logger)
	reconciliationService := reconciliation.NewService(deps.DB, deps.Logger)
	pointsService := points.NewService(deps.DB, deps.Logger)
	tokenService := token.NewService(deps.DB, deps.Logger, deps.Redis, walletService, journalService, postingService, feeService, transactionService, lienService)
	reportService := report.NewService(deps.DB, deps.Logger)
	subscriptionService := subscription.NewService(deps.DB, deps.Logger, deps.Redis)

	// Initialize services - Phase 8
	systemLogService := systemlog.NewService(deps.DB, deps.Logger)
	_ = systemLogService // Available for injection into other services
	planService := plan.NewService(deps.DB, deps.Logger, deps.Redis)
	jointService := joint.NewService(deps.DB, deps.Logger, deps.Redis)

	// Initialize services - Phase 9
	productService := product.NewService(deps.DB, deps.Logger)
	polygonService := polygon.NewService(deps.DB, deps.Logger)

	// Initialize services - Phase 10
	analyticsService := analytics.NewService(deps.DB, deps.Logger)
	discoveryService := discovery.NewService(deps.DB, deps.Logger, deps.Embedding)
	inquiryService := inquiry.NewService(deps.DB, deps.Logger, deps.Outbox)

	// Initialize health monitoring service
	healthService := health.NewService(deps.DB, deps.Redis, deps.Logger)

	// Initialize compliance service
	complianceService := compliance.NewService(deps.DB, deps.Logger)

	// Initialize risk service
	riskService := risk.NewService(deps.DB, deps.Logger)

	// Initialize privacy/NDPR service
	privacyService := privacy.NewService(deps.DB, deps.Logger, privacy.PublishedPolicy{
		URI:           deps.Config.PrivacyPolicyURI,
		Version:       deps.Config.PrivacyPolicyVersion,
		EffectiveDate: deps.Config.PrivacyPolicyEffectiveDate,
		ContentSHA256: deps.Config.PrivacyPolicyContentSHA256,
	})

	// Initialize action request service (maker-checker)
	actionRequestService := actionrequest.NewService(deps.DB, deps.Logger, auditService)

	// Initialize handlers - Operations
	customerHandler := customer.NewHandler(customerService)
	businessHandler := business.NewHandler(businessService)
	authHandler := auth.NewHandler(authService, auth.HandlerConfig{
		SecureCookie:       deps.Config.SecureCookie,
		CookieDomain:       deps.Config.CookieDomain,
		RefreshTokenExpiry: int(deps.Config.RefreshTokenExpiry.Seconds()),
	})
	adminHandler := admin.NewHandler(adminService)
	roleHandler := role.NewHandler(roleService)
	permissionHandler := permission.NewHandler(permissionService)
	feeHandler := fee.NewHandler(feeService)
	kycHandler := kyc.NewHandler(kycService)
	notificationHandler := notification.NewHandler(notificationService, deps.Logger)

	// Initialize handlers - Banking
	accountHandler := account.NewHandler(accountService)
	walletHandler := wallet.NewHandler(walletService)
	journalHandler := journal.NewHandler(journalService)
	ledgerHandler := ledger.NewHandler(ledgerService)
	postingHandler := posting.NewHandler(postingService)
	transactionHandler := transaction.NewHandler(transactionService)
	transferHandler := transfer.NewHandler(transferService, notificationService, deps.Outbox)
	pocketHandler := pocket.NewHandler(pocketService, notificationService, deps.Outbox)
	auditHandler := audit.NewHandler(auditService)
	exchangeHandler := exchange.NewHandler(exchangeService)
	sponsorHandler := sponsor.NewHandler(sponsorService)
	fundingHandler := funding.NewHandler(fundingService)
	lienHandler := lien.NewHandler(lienService)
	scheduleHandler := schedule.NewHandler(scheduleService)
	statementHandler := statement.NewHandler(statementService, deps.Outbox)
	reconciliationHandler := reconciliation.NewHandler(reconciliationService)
	pointsHandler := points.NewHandler(pointsService)
	tokenHandler := token.NewHandler(tokenService, notificationService, deps.Outbox)
	reportHandler := report.NewHandler(reportService)
	subscriptionHandler := subscription.NewHandler(subscriptionService)
	fundingMethodHandler := fundingmethod.NewHandler(fundingMethodService, provider, fundingService)
	planHandler := plan.NewHandler(planService, deps.Logger)
	jointHandler := joint.NewHandler(jointService)

	// Initialize handlers - Phase 9
	productHandler := product.NewHandler(productService)
	polygonHandler := polygon.NewHandler(polygonService)

	// Initialize handlers - Phase 10
	analyticsHandler := analytics.NewHandler(analyticsService)
	discoveryHandler := discovery.NewHandler(discoveryService)
	inquiryHandler := inquiry.NewHandler(inquiryService)
	mandateHandler := mandate.NewHandler(mandateService)
	actionRequestHandler := actionrequest.NewHandler(actionRequestService)
	// sseHandler already initialized above

	// Initialize health handler
	healthHandler := health.NewHandler(healthService)

	// Initialize compliance handler
	complianceHandler := compliance.NewHandler(complianceService)

	// Initialize risk handler
	riskHandler := risk.NewHandler(riskService)

	// Initialize privacy handler
	privacyHandler := privacy.NewHandler(privacyService)

	// Create auth middleware
	protected := httputil.AuthMiddleware(authService)

	// Register routes - Operations
	RegisterCustomerRoutes(mux, customerHandler, protected, permissionService)
	RegisterBusinessRoutes(mux, businessHandler, protected, permissionService)
	RegisterAuthRoutes(mux, authHandler, protected)
	RegisterAdminRoutes(mux, adminHandler, roleHandler, permissionHandler, feeHandler, tokenHandler, authHandler, protected, permissionService)
	RegisterKYCRoutes(mux, kycHandler, protected, permissionService)
	RegisterNotificationRoutes(mux, notificationHandler, protected)

	// Register routes - Banking
	RegisterAccountRoutes(mux, accountHandler, protected, permissionService)
	RegisterWalletRoutes(mux, walletHandler, protected, permissionService)
	RegisterJournalRoutes(mux, journalHandler, protected, permissionService)
	RegisterLedgerRoutes(mux, ledgerHandler, protected, permissionService)
	RegisterPostingRoutes(mux, postingHandler, protected, permissionService)
	RegisterTransactionRoutes(mux, transactionHandler, protected, permissionService)
	RegisterPocketRoutes(mux, pocketHandler, protected)
	RegisterAuditRoutes(mux, auditHandler, protected, permissionService)
	RegisterExchangeRoutes(mux, exchangeHandler, protected, permissionService)
	RegisterSponsorRoutes(mux, sponsorHandler, protected, permissionService)
	RegisterFundingRoutes(mux, fundingHandler, protected)
	RegisterTransferRoutes(mux, transferHandler, protected)
	RegisterLienRoutes(mux, lienHandler, protected, permissionService)
	RegisterScheduleRoutes(mux, scheduleHandler, protected)
	RegisterStatementRoutes(mux, statementHandler, protected)
	RegisterReconciliationRoutes(mux, reconciliationHandler, protected, permissionService)
	RegisterPointsRoutes(mux, pointsHandler, protected, permissionService)
	RegisterTokenRoutes(mux, tokenHandler, protected)
	RegisterReportRoutes(mux, reportHandler, protected, permissionService)
	RegisterSubscriptionRoutes(mux, subscriptionHandler, protected)
	RegisterFundingMethodRoutes(mux, fundingMethodHandler, protected)
	RegisterPlanRoutes(mux, planHandler, protected, permissionService)
	RegisterJointRoutes(mux, jointHandler, protected)
	RegisterProductRoutes(mux, productHandler, protected)
	RegisterPolygonRoutes(mux, polygonHandler, protected, permissionService)
	RegisterAnalyticsRoutes(mux, analyticsHandler, protected, permissionService)
	RegisterDiscoveryRoutes(mux, discoveryHandler, protected, permissionService)
	RegisterInquiryRoutes(mux, inquiryHandler, protected)
	RegisterMandateRoutes(mux, mandateHandler, protected)
	RegisterActionRequestRoutes(mux, actionRequestHandler, protected, permissionService)
	RegisterSSERoutes(mux, sseHandler, protected, permissionService)
	RegisterHealthRoutes(mux, healthHandler, protected, permissionService)
	RegisterComplianceRoutes(mux, complianceHandler, protected, permissionService)
	RegisterRiskRoutes(mux, riskHandler, protected, permissionService)
	RegisterPrivacyRoutes(mux, privacyHandler, protected, permissionService)

	// Wrap mux with middleware and return the wrapped handler
	// Note: Go 1.22+ ServeMux handles routing, middleware wraps the whole mux
	return RegisterResult{
		Handler: middleware(mux),
		Relay:   sseRelay,
	}
}

// healthHandler returns the health check handler.
//
// @Summary Health check
// @Description Returns health status of the API, database, and Redis.
// @Tags system
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Success 503 {object} map[string]interface{}
// @Router /health [get]
func healthHandler(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check database health
		dbHealth := deps.DB.Health(r.Context())

		// Check redis health
		redisHealth := deps.Redis.Health(r.Context())

		// Determine overall status
		status := "healthy"
		if dbHealth.Status != "healthy" || redisHealth.Status != "healthy" {
			status = "unhealthy"
		}

		response := map[string]interface{}{
			"status": status,
			"services": map[string]interface{}{
				"database": dbHealth,
				"redis":    redisHealth,
			},
		}

		if status == "unhealthy" {
			httputil.JSON(w, http.StatusServiceUnavailable, response)
			return
		}

		httputil.JSON(w, http.StatusOK, response)
	}
}
