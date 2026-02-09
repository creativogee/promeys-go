package kafka

// Topic constants for Kafka messaging.
const (
	// Core topics for consumers
	TopicWallet            = "wallet"             // Wallet operations (token expiration refunds)
	TopicNotification      = "notification"       // Notification delivery
	TopicScheduleTriggered = "schedule.triggered" // Scheduled task execution
	TopicProduct           = "product"            // Product inventory tracking
	TopicPoints            = "points"             // Points operations
	TopicSponsor           = "sponsor"            // Sponsor bank operations
	TopicDocument          = "document"           // Document processing

	// Banking events
	TopicWalletCreated        = "wallet.created"
	TopicWalletUpdated        = "wallet.updated"
	TopicTransferCompleted    = "transfer.completed"
	TopicTransferFailed       = "transfer.failed"
	TopicDepositCompleted     = "deposit.completed"
	TopicWithdrawalCompleted  = "withdrawal.completed"
	TopicJournalEntryPosted   = "journal.entry.posted"
	TopicJournalEntryReversed = "journal.entry.reversed"
	TopicLienPlaced           = "lien.placed"
	TopicLienReleased         = "lien.released"
	TopicPocketCreated        = "pocket.created"
	TopicPocketClosed         = "pocket.closed"

	// Customer events
	TopicCustomerCreated    = "customer.created"
	TopicCustomerUpdated    = "customer.updated"
	TopicCustomerVerified   = "customer.verified"
	TopicCustomerSuspended  = "customer.suspended"
	TopicCustomerKYCUpdated = "customer.kyc_updated"
	TopicCustomerStatusChanged = "customer.status_changed"
	TopicCustomerDeleted    = "customer.deleted"

	// Token events (lien-based moneyflow)
	TopicToken            = "token"              // Token lifecycle events (expired tokens for async lien release)
	TopicTokenCreated     = "token.created"    // Token created with lien
	TopicTokenRedeemed    = "token.redeemed"   // Token successfully redeemed
	TopicTokenCancelled   = "token.cancelled"  // Token cancelled
	TopicTokenExpired     = "token.expired"    // Token expired
	TopicTokenRevoked     = "token.revoked"    // Token revoked by admin

	// Business events
	TopicBusinessCreated   = "business.created"
	TopicBusinessUpdated   = "business.updated"
	TopicBusinessVerified  = "business.verified"
	TopicBusinessSuspended = "business.suspended"

	// Inquiry / discovery
	TopicInquiryCreated = "inquiry.created"

	// Auth events
	TopicUserLoggedIn    = "user.logged_in"
	TopicUserLoggedOut   = "user.logged_out"
	TopicPasswordChanged = "password.changed"
	TopicPasswordReset   = "password.reset"

	// KYC events
	TopicKYCSubmitted       = "kyc.submitted"
	TopicKYCApproved        = "kyc.approved"
	TopicKYCRejected        = "kyc.rejected"

	// Notification events
	TopicNotificationSend   = "notification.send"
	TopicNotificationSent   = "notification.sent"
	TopicNotificationFailed = "notification.failed"

	// Subscription events
	TopicSubscriptionCreated  = "subscription.created"
	TopicSubscriptionRenewed  = "subscription.renewed"
	TopicSubscriptionCanceled = "subscription.canceled"
	TopicSubscriptionExpired  = "subscription.expired"
	TopicInquiryExpired       = "inquiry.expired"
)

// TopicsForBootstrap returns all topic names that should exist (single source of truth for topic names).
// Bootstrap is implemented only via cmd/kafka-init (Dockerfile.kafka-init, docker-compose kafka-init service).
func TopicsForBootstrap() []string {
	return []string{
		// Consumer/cron topics (not in AllTopics)
		TopicWallet,
		TopicNotification,
		TopicScheduleTriggered,
		TopicProduct,
		TopicPoints,
		TopicSponsor,
		TopicDocument,
		TopicToken, // Token lifecycle events for async processing
		DLQTopic,
		// AllTopics
		TopicWalletCreated,
		TopicWalletUpdated,
		TopicTransferCompleted,
		TopicTransferFailed,
		TopicDepositCompleted,
		TopicWithdrawalCompleted,
		TopicJournalEntryPosted,
		TopicJournalEntryReversed,
		TopicLienPlaced,
		TopicLienReleased,
		TopicPocketCreated,
		TopicPocketClosed,
		TopicCustomerCreated,
		TopicCustomerUpdated,
		TopicCustomerVerified,
		TopicCustomerSuspended,
		TopicBusinessCreated,
		TopicBusinessUpdated,
		TopicBusinessVerified,
		TopicBusinessSuspended,
		TopicInquiryCreated,
		TopicUserLoggedIn,
		TopicUserLoggedOut,
		TopicPasswordChanged,
		TopicPasswordReset,
		TopicKYCSubmitted,
		TopicKYCApproved,
		TopicKYCRejected,
		TopicCustomerKYCUpdated,
		TopicNotificationSend,
		TopicNotificationSent,
		TopicNotificationFailed,
		TopicSubscriptionCreated,
		TopicSubscriptionRenewed,
		TopicSubscriptionCanceled,
		TopicSubscriptionExpired,
		TopicInquiryExpired,
		TopicTokenCreated,
		TopicTokenRedeemed,
		TopicTokenCancelled,
		TopicTokenExpired,
		TopicTokenRevoked,
		// Additional customer lifecycle events (SSE relay)
		TopicCustomerStatusChanged,
		TopicCustomerDeleted,
	}
}

// AllTopics returns all topic names for admin operations.
func AllTopics() []string {
	return []string{
		TopicWalletCreated,
		TopicWalletUpdated,
		TopicTransferCompleted,
		TopicTransferFailed,
		TopicDepositCompleted,
		TopicWithdrawalCompleted,
		TopicJournalEntryPosted,
		TopicJournalEntryReversed,
		TopicLienPlaced,
		TopicLienReleased,
		TopicPocketCreated,
		TopicPocketClosed,
		TopicCustomerCreated,
		TopicCustomerUpdated,
		TopicCustomerVerified,
		TopicCustomerSuspended,
		TopicBusinessCreated,
		TopicBusinessUpdated,
		TopicBusinessVerified,
		TopicBusinessSuspended,
		TopicInquiryCreated,
		TopicUserLoggedIn,
		TopicUserLoggedOut,
		TopicPasswordChanged,
		TopicPasswordReset,
		TopicKYCSubmitted,
		TopicKYCApproved,
		TopicKYCRejected,
		TopicCustomerKYCUpdated,
		TopicNotificationSend,
		TopicNotificationSent,
		TopicNotificationFailed,
		TopicSubscriptionCreated,
		TopicSubscriptionRenewed,
		TopicSubscriptionCanceled,
		TopicSubscriptionExpired,
		TopicInquiryExpired,
		// Additional customer lifecycle events (SSE relay)
		TopicCustomerStatusChanged,
		TopicCustomerDeleted,
	}
}
