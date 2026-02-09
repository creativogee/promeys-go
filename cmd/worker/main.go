// Package main provides the background worker entrypoint.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/businessaccount"
	"github.com/promeys/promeys-go/internal/banking/customeraccount"
	"github.com/promeys/promeys-go/internal/banking/fee"
	"github.com/promeys/promeys-go/internal/banking/journal"
	"github.com/promeys/promeys-go/internal/banking/lien"
	"github.com/promeys/promeys-go/internal/banking/pocket"
	"github.com/promeys/promeys-go/internal/banking/points"
	"github.com/promeys/promeys-go/internal/banking/posting"
	"github.com/promeys/promeys-go/internal/banking/reconciliation"
	"github.com/promeys/promeys-go/internal/banking/schedule"
	"github.com/promeys/promeys-go/internal/banking/sponsor"
	"github.com/promeys/promeys-go/internal/banking/token"
	"github.com/promeys/promeys-go/internal/banking/transaction"
	"github.com/promeys/promeys-go/internal/banking/wallet"
	"github.com/promeys/promeys-go/internal/operations/discovery"
	"github.com/promeys/promeys-go/internal/operations/inquiry"
	"github.com/promeys/promeys-go/internal/operations/notification"
	"github.com/promeys/promeys-go/internal/operations/product"
	"github.com/promeys/promeys-go/internal/operations/subscription"
	"github.com/promeys/promeys-go/internal/platform/config"
	"github.com/promeys/promeys-go/internal/platform/cron"
	"github.com/promeys/promeys-go/internal/platform/email"
	"github.com/promeys/promeys-go/internal/platform/embedding"
	"github.com/promeys/promeys-go/internal/platform/kafka"
	"github.com/promeys/promeys-go/internal/platform/logger"
	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
	"github.com/promeys/promeys-go/internal/platform/sms"
)

func main() {
	// Load configuration
	cfg := config.MustLoad()

	// Initialize logger
	log := logger.Must(cfg.App.Env)
	defer logger.Sync(log)

	log.Info("starting background worker",
		zap.String("env", cfg.App.Env),
	)

	// Initialize database
	db, err := postgres.New(cfg.Database, log)
	if err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Initialize Redis
	redisClient, err := redis.New(cfg.Redis, log)
	if err != nil {
		log.Fatal("failed to connect to redis", zap.Error(err))
	}
	defer redisClient.Close()

	// Initialize Kafka producer
	producer, err := kafka.NewProducer(cfg.Kafka, log)
	if err != nil {
		log.Fatal("failed to create kafka producer", zap.Error(err))
	}
	defer producer.Close()

	// Initialize Kafka consumer
	consumer, err := kafka.NewConsumer(cfg.Kafka, log)
	if err != nil {
		log.Fatal("failed to create kafka consumer", zap.Error(err))
	}
	defer consumer.Close()

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize infrastructure services
	inbox := kafka.NewInbox(db, log)
	outbox := kafka.NewOutbox(db, log)

	// Initialize banking services
	journalService := journal.NewService(db, log)
	postingService := posting.NewService(db, log)
	walletService := wallet.NewService(db, log)
	customerAccountService := customeraccount.NewService(db, log)
	businessAccountService := businessaccount.NewService(db, log)
	pocketService := pocket.NewService(db, log, journalService, postingService, walletService)
	pointsService := points.NewService(db, log)
	scheduleService := schedule.NewService(db, log)
	reconciliationService := reconciliation.NewService(db, log)
	sponsorService := sponsor.NewService(db, log)
	feeService := fee.NewService(db, log, redisClient)
	transactionService := transaction.NewService(db, log)
	lienService := lien.NewService(db, log)
	tokenService := token.NewService(db, log, redisClient, walletService, journalService, postingService, feeService, transactionService, lienService)

	// Initialize operations services
	notificationService := notification.NewService(db, log)
	subscriptionService := subscription.NewService(db, log, redisClient)
	embed := embedding.FromConfig(cfg.Embedding)
	discoveryService := discovery.NewService(db, log, embed)
	inquiryService := inquiry.NewService(db, log, outbox)
	productService := product.NewService(db, log)

	// Initialize email and SMS providers
	emailProvider, err := email.New(email.Config{
		Provider: cfg.Email.Provider,
		APIKey:   cfg.Email.APIKey,
		From:     cfg.Email.From,
	})
	if err != nil {
		log.Fatal("failed to create email provider", zap.Error(err))
	}
	log.Info("email provider initialized", zap.String("provider", emailProvider.Name()))

	smsProvider, err := sms.New(sms.Config{
		Provider: cfg.SMS.Provider,
		APIKey:   cfg.SMS.APIKey,
		SenderID: cfg.SMS.SenderID,
		BaseURL:  cfg.SMS.BaseURL,
	})
	if err != nil {
		log.Fatal("failed to create SMS provider", zap.Error(err))
	}
	log.Info("SMS provider initialized", zap.String("provider", smsProvider.Name()))

	// Start outbox worker
	outboxWorker := kafka.NewOutboxWorker(db, producer, cfg.Outbox, log)
	go outboxWorker.Start(ctx)

	log.Info("outbox worker started",
		zap.Duration("poll_interval", cfg.Outbox.PollInterval),
		zap.Int("batch_size", cfg.Outbox.BatchSize),
	)

	// Register and start consumers
	consumers := NewConsumerRegistry(
		consumer,
		inbox,
		db,
		redisClient,
		notificationService,
		pocketService,
		scheduleService,
		productService,
		pointsService,
		sponsorService,
		journalService,
		postingService,
		walletService,
		lienService,
		customerAccountService,
		businessAccountService,
		embed,
		outbox,
		emailProvider,
		smsProvider,
		log,
	)
	consumers.RegisterAll()
	go func() {
		if err := consumers.Start(ctx); err != nil {
			log.Error("consumer error", zap.Error(err))
		}
	}()

	log.Info("kafka consumers started")

	// Initialize and start cron scheduler
	scheduler := cron.NewScheduler(log)
	cronRegistry := NewCronRegistry(
		db,
		outbox,
		producer,
		subscriptionService,
		discoveryService,
		inquiryService,
		tokenService,
		scheduleService,
		reconciliationService,
		notificationService,
		log,
	)
	if err := cronRegistry.RegisterAll(scheduler); err != nil {
		log.Fatal("failed to register cron jobs", zap.Error(err))
	}
	scheduler.Start()

	log.Info("cron scheduler started")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down worker...")

	// Stop components in reverse order
	scheduler.Stop()
	outboxWorker.Stop()
	cancel() // Signal consumers to stop

	log.Info("worker exited")
}
