// Package operations provides the business operations domain.
// This package contains non-CBS functionality including:
// - Authentication and sessions
// - Customer and business profiles
// - KYC/KYB verification
// - Notifications
// - Fee configuration
// - Subscriptions
// - Admin and RBAC
//
// IMPORTANT: This package must never directly import from internal/banking.
// Cross-domain communication should use interfaces defined here.
package operations

import (
	"context"
	"time"
)

// CustomerService defines operations that banking can use for customer data.
// This interface is implemented by the customer module and can be used by banking.
type CustomerService interface {
	// GetCustomer retrieves a customer by ID.
	GetCustomer(ctx context.Context, id string) (*Customer, error)

	// GetCustomerByPhone retrieves a customer by phone number.
	GetCustomerByPhone(ctx context.Context, phoneNumber string) (*Customer, error)

	// GetCustomerByEmail retrieves a customer by email.
	GetCustomerByEmail(ctx context.Context, email string) (*Customer, error)

	// UpdateKYCLevel updates the KYC level for a customer.
	UpdateKYCLevel(ctx context.Context, id string, level int) error
}

// Customer represents a customer entity from operations.
type Customer struct {
	ID          string
	ExternalID  string
	Email       string
	PhoneNumber string
	FirstName   string
	LastName    string
	Country     string
	KYCLevel    int
	Status      string
}

// BusinessService defines operations that banking can use for business data.
type BusinessService interface {
	// GetBusiness retrieves a business by ID.
	GetBusiness(ctx context.Context, id string) (*Business, error)

	// GetBusinessByPhone retrieves a business by phone number.
	GetBusinessByPhone(ctx context.Context, phoneNumber string) (*Business, error)

	// GetBusinessByEmail retrieves a business by email.
	GetBusinessByEmail(ctx context.Context, email string) (*Business, error)

	// UpdateKYBLevel updates the KYB level for a business.
	UpdateKYBLevel(ctx context.Context, id string, level int) error
}

// Business represents a business entity from operations.
type Business struct {
	ID          string
	ExternalID  string
	Email       string
	Name        string
	PhoneNumber string
	Country     string
	KYBLevel    int
	Status      string
	Category    string
}

// AuthService defines authentication operations.
type AuthService interface {
	// ValidateSession validates a session and returns user info.
	ValidateSession(ctx context.Context, accessToken string) (*SessionInfo, error)

	// RefreshSession refreshes an access token using a refresh token.
	RefreshSession(ctx context.Context, refreshToken string) (*TokenPair, error)

	// RevokeSession revokes a session.
	RevokeSession(ctx context.Context, sessionID string) error
}

// SessionInfo represents session information.
type SessionInfo struct {
	SessionID string
	UserID    string
	UserType  string // "customer", "business", "admin"
	DeviceID  string
}

// TokenPair represents access and refresh tokens.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}

// NotificationService defines notification operations.
type NotificationService interface {
	// SendPush sends a push notification.
	SendPush(ctx context.Context, params SendPushParams) error

	// SendSMS sends an SMS notification.
	SendSMS(ctx context.Context, params SendSMSParams) error

	// SendEmail sends an email notification.
	SendEmail(ctx context.Context, params SendEmailParams) error
}

// SendPushParams contains parameters for sending push notifications.
type SendPushParams struct {
	UserID   string
	UserType string
	Title    string
	Body     string
	Data     map[string]string
}

// SendSMSParams contains parameters for sending SMS.
type SendSMSParams struct {
	PhoneNumber string
	Message     string
}

// SendEmailParams contains parameters for sending email.
type SendEmailParams struct {
	To       string
	Subject  string
	Template string
	Data     map[string]interface{}
}

// FeeService defines fee calculation operations.
type FeeService interface {
	// CalculateFee calculates the fee for a transaction.
	CalculateFee(ctx context.Context, params CalculateFeeParams) (*FeeResult, error)
}

// CalculateFeeParams contains parameters for fee calculation.
type CalculateFeeParams struct {
	TransactionType string
	Amount          float64
	Currency        string
	Country         string
	UserType        string // "customer" or "business"
}

// FeeResult represents the calculated fee.
type FeeResult struct {
	GrossFee   float64
	SponsorFee float64
	NetFee     float64
	FeeType    string
}

// AdminService defines admin operations that can be used across domains.
type AdminService interface {
	// GetAdmin retrieves an admin by ID.
	GetAdmin(ctx context.Context, id string) (*Admin, error)

	// GetAdminByEmail retrieves an admin by email.
	GetAdminByEmail(ctx context.Context, email string) (*Admin, error)
}

// Admin represents an admin entity from operations.
type Admin struct {
	ID        string
	Email     string
	IsActive  bool
	FirstName string
	LastName  string
}

// PermissionService defines permission checking operations.
type PermissionService interface {
	// HasPermission checks if an admin has a specific permission.
	HasPermission(ctx context.Context, adminID, resource, action string) (bool, error)
}

// SubscriptionService defines subscription operations for cross-domain use.
type SubscriptionService interface {
	// GetActiveSubscription returns active subscription for a business.
	GetActiveSubscription(ctx context.Context, businessID string, subType string) (*Subscription, error)
}

// Subscription represents a subscription entity from operations.
type Subscription struct {
	ID             string
	BusinessID     string
	Type           string
	Status         string
	BaseMonthlyFee float64
	ExpiresAt      string
}

// SystemLogService defines system logging operations.
type SystemLogService interface {
	// Log creates a log entry.
	Log(ctx context.Context, params CreateLogParams) error

	// LogInfo logs an info message.
	LogInfo(ctx context.Context, message string, opts ...LogOption) error

	// LogError logs an error message.
	LogError(ctx context.Context, message string, err error, opts ...LogOption) error
}

// CreateLogParams contains parameters for creating a log entry.
type CreateLogParams struct {
	Type     string
	Severity string
	Message  string
	UserID   *string
	UserType *string
}

// LogOption configures a log entry.
type LogOption func(*CreateLogParams)

// PlanService defines plan operations for cross-domain use.
type PlanService interface {
	// GetByCode retrieves a plan by code.
	GetByCode(ctx context.Context, code string) (*Plan, error)

	// ListActive retrieves active plans by type.
	ListActive(ctx context.Context, planType string) ([]Plan, error)
}

// Plan represents a plan entity from operations.
type Plan struct {
	ID           string
	Code         string
	Name         string
	MonthlyPrice float64
	YearlyPrice  float64
	Currency     string
	IsActive     bool
}

// JointService defines joint account linking operations.
type JointService interface {
	// GetByCode retrieves a joint by code.
	GetByCode(ctx context.Context, code string) (*Joint, error)
}

// Joint represents a joint entity from operations.
type Joint struct {
	ID         string
	Code       string
	ParentID   string
	ParentType string
	ChildID    *string
	ChildType  *string
	Status     string
	ExpiresAt  time.Time
}

// AnalyticsService defines analytics operations for cross-domain use.
type AnalyticsService interface {
	// TrackEvent records an analytics event.
	TrackEvent(ctx context.Context, params TrackEventParams) error

	// IncrementCounter increments a counter metric.
	IncrementCounter(ctx context.Context, metricName, country string, delta float64) error
}

// TrackEventParams contains parameters for tracking an event.
type TrackEventParams struct {
	EventType     string
	EventCategory string
	UserID        *string
	Country       string
	Properties    map[string]interface{}
}

// DiscoveryService defines discovery operations for cross-domain use.
type DiscoveryService interface {
	// LogPopularity logs a popularity event for a business.
	LogPopularity(ctx context.Context, businessID string, source string, score float64) error

	// GetTopBusinesses returns top ranked businesses.
	GetTopBusinesses(ctx context.Context, limit int) ([]TopBusinessInfo, error)
}

// DiscoverySearchParams is input for hybrid business search (BM25 + optional semantic + trigram).
type DiscoverySearchParams struct {
	Query    string
	Location string
	Category string
	Page     int
	PerPage  int
}

// DiscoverySearchResult is one row from search_businesses().
type DiscoverySearchResult struct {
	BusinessID     string   `json:"business_id"`
	Name           string   `json:"business_name"`
	Category       string   `json:"category"`
	Description    string   `json:"description"`
	Address        string   `json:"address"`
	Location       string   `json:"location"`
	Tags           []string `json:"tags"`
	BM25Rank       *int64   `json:"bm25_rank,omitempty"`
	SemanticRank   *int64   `json:"semantic_rank,omitempty"`
	TrigramRank    *int64   `json:"trigram_rank,omitempty"`
	RRFScore       float64  `json:"rrf_score"`
}

// DiscoverySearchResponse is paginated search output.
type DiscoverySearchResponse struct {
	Results []DiscoverySearchResult
	Total   int64
	Page    int
	PerPage int
}

// DiscoverySearchService defines hybrid search for business discovery.
type DiscoverySearchService interface {
	Search(ctx context.Context, userID, userType string, params DiscoverySearchParams) (*DiscoverySearchResponse, error)
}

// TopBusinessInfo represents top business ranking info.
type TopBusinessInfo struct {
	BusinessID      string
	BusinessName    string
	PopularityScore float64
	Rank            int
}

// ProductService defines product operations for cross-domain use.
type ProductService interface {
	// GetProduct retrieves a product by ID.
	GetProduct(ctx context.Context, id string) (*Product, error)

	// GetProductStock retrieves the current stock for a product.
	GetProductStock(ctx context.Context, id string) (int64, error)

	// TrackSale records a sale of a product.
	TrackSale(ctx context.Context, productID string, quantity int64, reference string) error

	// TrackRefund records a refund of a product.
	TrackRefund(ctx context.Context, productID string, quantity int64, reference string) error
}

// Product represents a product entity from operations.
type Product struct {
	ID          string
	BusinessID  string
	SKU         string
	Name        string
	Description string
	Price       float64
	Currency    string
	Quantity    int64
	IsActive    bool
}

// PolygonService defines polygon operations for cross-domain use.
type PolygonService interface {
	// GetPolygon retrieves a polygon by ID.
	GetPolygon(ctx context.Context, id string) (*Polygon, error)

	// GetPolygonByBusiness retrieves a polygon for a business.
	GetPolygonByBusiness(ctx context.Context, businessID string) (*Polygon, error)

	// CalculateMonthlyFee calculates the monthly fee for a polygon area.
	CalculateMonthlyFee(ctx context.Context, country string, areaSquareMeters float64) (float64, error)

	// ValidateGeometry validates that a geometry is a valid polygon.
	ValidateGeometry(ctx context.Context, geometry string) error
}

// Polygon represents a polygon entity from operations.
type Polygon struct {
	ID                   string
	BusinessID           string
	Name                 string
	Country              string
	AreaSquareMeters     float64
	IsActive             bool
	IsPhysicallyVerified bool
}
