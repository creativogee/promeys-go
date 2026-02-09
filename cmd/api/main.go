// Package main provides the HTTP API server entrypoint.
//
// @title Promeys API
// @version 1.0
// @description Fintech API for Promeys - CBN-regulated financial services platform.
// @host localhost:3000
// @BasePath /
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the JWT access token.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/cmd/api/routes"
	"github.com/promeys/promeys-go/internal/platform/config"
	"github.com/promeys/promeys-go/internal/platform/embedding"
	"github.com/promeys/promeys-go/internal/platform/kafka"
	"github.com/promeys/promeys-go/internal/platform/logger"
	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
)

func main() {
	// Load configuration
	cfg := config.MustLoad()

	// Initialize logger
	log := logger.Must(cfg.App.Env)
	defer logger.Sync(log)

	log.Info("starting API server",
		zap.String("env", cfg.App.Env),
		zap.Int("port", cfg.App.Port),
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

	// Create HTTP mux
	mux := http.NewServeMux()

	// Outbox for reliable event publishing (worker process polls and publishes to Kafka)
	outbox := kafka.NewOutbox(db, log)

	// Register routes and get the middleware-wrapped handler
	embed := embedding.FromConfig(cfg.Embedding)

	result := routes.Register(mux, routes.Dependencies{
		DB:        db,
		Redis:     redisClient,
		Logger:    log,
		Outbox:    outbox,
		Embedding: embed,
		Kafka:     cfg.Kafka,
		Config: routes.Config{
			JWTSecretKey:             cfg.JWT.AccessSecret,
			JWTEncryptionKey:         cfg.Crypto.Key,
			AccessTokenExpiry:        cfg.JWT.AccessTokenExpiry,
			RefreshTokenExpiry:       cfg.JWT.RefreshTokenExpiry,
			SecureCookie:             cfg.Security.SecureCookie,
			CookieDomain:             cfg.Security.CookieDomain,
			CORSAllowedOrigins:       cfg.Security.CORSAllowedOrigins,
			CORSAllowCredentials:     cfg.Security.CORSAllowCredentials,
			RateLimitEnabled:         cfg.Security.RateLimitEnabled,
			RateLimitAuthRequests:    cfg.Security.RateLimitAuthRequests,
			RateLimitAuthWindow:      cfg.Security.RateLimitAuthWindow,
			RateLimitDefaultRequests: cfg.Security.RateLimitDefaultRequests,
			RateLimitDefaultWindow:   cfg.Security.RateLimitDefaultWindow,
			LockoutEnabled:           cfg.Security.LockoutEnabled,
			LockoutMaxAttempts:       cfg.Security.LockoutMaxAttempts,
			LockoutDuration:          cfg.Security.LockoutDuration,
			LockoutAttemptWindow:     cfg.Security.LockoutAttemptWindow,
			PrivacyPolicyURI:         cfg.Privacy.PolicyURI,
			PrivacyPolicyVersion:     cfg.Privacy.PolicyVersion,
			PrivacyPolicyEffectiveDate: cfg.Privacy.PolicyEffectiveDate,
			PrivacyPolicyContentSHA256: cfg.Privacy.PolicyContentSHA256,
		},
	})

	// Create HTTP server
	// WriteTimeout must not cut off long-lived streams (SSE). The broker sends periodic
	// pings, but 15s is still too aggressive for idle periods and breaks EventSource.
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.Port),
		Handler:      result.Handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Info("HTTP server listening", zap.String("addr", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("HTTP server error", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", zap.Error(err))
	}

	// Close SSE relay if started
	if result.Relay != nil {
		if err := result.Relay.Close(); err != nil {
			log.Error("sse relay close error", zap.Error(err))
		}
	}

	log.Info("server exited")
}
