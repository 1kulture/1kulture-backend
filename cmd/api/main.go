package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	"github.com/1kulture/1kulture-backend/internal/config"
	"github.com/1kulture/1kulture-backend/internal/database"
	"github.com/1kulture/1kulture-backend/internal/payments"
	"github.com/1kulture/1kulture-backend/internal/payments/paystack"
	"github.com/1kulture/1kulture-backend/internal/routes"
	"github.com/1kulture/1kulture-backend/internal/utils/jwt"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
	"github.com/1kulture/1kulture-backend/internal/utils/validator"

	_ "github.com/1kulture/1kulture-backend/docs"
)

// @title 1Kulture API
// @version 1.0
// @description Event Discovery, Ticketing & Host Operations API organized sequentially by Figma Web & Mobile screens so frontend engineers know exact screen call order.
// @termsOfService https://1kulture.com/terms

// @contact.name API Support
// @contact.url https://1kulture.com/support
// @contact.email support@1kulture.com

// @license.name Proprietary
// @license.url https://1kulture.com/license

// @BasePath /api/v1
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Paste your JWT access_token directly (or "Bearer <token>").

// @tag.name 01 · Onboarding & Auth
// @tag.description Screen flow: Splash -> Select Role -> Sign Up -> Verify Email OTP -> Sign In -> Pick Event Interests -> Reset Password.

// @tag.name 02 · Discover & Filter
// @tag.description Screen flow: Guest Home / Discover (browse public published events, search, location filter, date/price/event_type filters, featured & personalized feeds, currencies).

// @tag.name 03 · Event Details & Saved
// @tag.description Screen flow: Event Detail page (load event & visible ticket tiers, share counter, save/follow event, Saved Events screen, follow organizer, special inquiries).

// @tag.name 04 · Ticket Checkout & Payment
// @tag.description Screen flow: Bookings Checkout -> Promo Preview -> Create Order -> Initialize Paystack Payment -> Verify Payment (Processing -> Order Confirmed) -> Cancel Pending Order.

// @tag.name 05 · My Tickets & Support
// @tag.description Screen flow: Tickets (Upcoming/Past, Physical/Online) -> Ticket QR Pass -> Transfer Ticket -> Request Refund -> Report Event -> Customer Support.

// @tag.name 06 · Host Onboarding & Dashboard
// @tag.description Screen flow: Switch Role (event_manager) -> Submit KYC -> Check KYC Status -> Host Dashboard Summary -> Host Events List -> Currency Requests.

// @tag.name 07 · Host Event Setup & Lifecycle
// @tag.description Screen flow: C01 Create Event (in_person/virtual/hybrid) -> Edit Event -> Add Occurrences/Sessions -> Add Co-Organizers & Gate Staff -> Publish / Unpublish / Postpone / Cancel.

// @tag.name 08 · Host Ticket Tiers & Promo Codes
// @tag.description Screen flow: Configure Free or Paid Ticket Tiers (price_minor=0 allowed, capacity, sales window) -> Create & Manage Promo Codes.

// @tag.name 09 · Host Orders & Guest List
// @tag.description Screen flow: View Event Orders -> View & Search Guest List -> Review & Decide Refunds -> Inspect Event Followers & Special Inquiries.

// @tag.name 10 · Host Gate Scanner & Check-In
// @tag.description Screen flow: Gate Scanner QR Check-In -> Manual Ticket Code Check-In -> Check-In Log -> Live Attendance Stats.

// @tag.name 11 · Host Wallet & Payouts
// @tag.description Screen flow: Wallet & Ledger Balance -> Bank Accounts (Add/List/Remove) -> Set/Change 4-digit PIN -> Request Withdrawal -> Confirmation Receipt.

// @tag.name 12 · Notifications & User Profile
// @tag.description Screen flow: Notifications Inbox -> Unread Count -> Mark Read -> User Profile & Change Password.

// @tag.name 13 · Brand Partnerships & Affiliates
// @tag.description Screen flow: Brand Profile -> Discover Sponsorable Events -> Send/Accept Partnership Requests -> Track Metrics -> Affiliate Promo Codes.

// @tag.name 14 · Admin Configuration
// @tag.description Admin back-office: Platform Settings, Currencies, Currency Approvals, Commission Tiers/Overrides, Refund & Ledger Oversight.

var (
	Version   = "1.0.0"
	BuildTime = "unknown"
	CommitSHA = "unknown"
)

type Application struct {
	config          *config.Config
	router          *gin.Engine
	db              *gorm.DB
	redis           *redis.Client
	jwtManager      *jwt.JWTManager
	paymentProvider payments.PaymentProvider
}

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger.Init(cfg.App.Environment)
	logger.Info("Starting 1Kulture API server...")
	logger.Info(fmt.Sprintf("Environment: %s", cfg.App.Environment))
	logger.Info(fmt.Sprintf("Version: %s", Version))
	logger.Info(fmt.Sprintf("Build Time: %s", BuildTime))
	logger.Info(fmt.Sprintf("Commit SHA: %s", CommitSHA))

	// Initialize validator
	validator.Init()

	// Set Gin mode
	if cfg.App.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	app := &Application{config: cfg}

	// Initialize database
	if err := app.initDatabase(); err != nil {
		logger.Fatal("Failed to initialize database:", err)
	}
	defer app.closeDatabase()

	// Initialize Redis (optional — uses in-memory rate limiting when absent or unreachable unless REDIS_REQUIRED=true)
	if err := app.initRedis(); err != nil {
		if os.Getenv("REDIS_REQUIRED") == "true" {
			logger.Fatal("Failed to initialize Redis:", err)
		}
		logger.Warning("Redis not available, continuing with in-memory rate limiting: ", err)
		app.redis = nil
	}
	defer app.closeRedis()

	// Initialize JWT manager
	app.jwtManager = jwt.NewJWTManager(
		cfg.JWT.Secret,
		cfg.JWT.RefreshSecret,
		cfg.JWT.Issuer,
		cfg.JWT.Audience,
		cfg.JWT.AccessTokenExpiry,
		cfg.JWT.RefreshTokenExpiry,
	)

	// ---- Payment provider ----
	var paymentProvider payments.PaymentProvider
	switch cfg.Payments.DefaultProvider {
	case "", "paystack":
		if cfg.Payments.PaystackSecretKey == "" {
			logger.Fatal("PAYSTACK_SECRET_KEY is required")
		}
		paymentProvider = paystack.NewClient(
			cfg.Payments.PaystackSecretKey,
			cfg.Payments.PaystackWebhookSecret,
		)
		logger.Info("Payment provider initialized: paystack")
	default:
		logger.Fatalf("Unsupported payment provider: %s", cfg.Payments.DefaultProvider)
	}
	app.paymentProvider = paymentProvider

	// Initialize router
	app.router = routes.SetupRouter(cfg, app.db, app.redis, app.jwtManager, app.paymentProvider)

	// Setup Swagger (conditionally)
	app.setupSwagger()

	// Start server
	app.startServer()
}

func (app *Application) initDatabase() error {
	start := time.Now()
	if err := database.Init(app.config); err != nil {
		return err
	}
	app.db = database.GetDB()
	logger.Infof("Running schema migrations...")
	if err := database.AutoMigrate(app.db); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	logger.Infof("Database initialized successfully in %s", time.Since(start).Round(time.Millisecond))
	return nil
}

func (app *Application) closeDatabase() {
	if err := database.Close(); err != nil {
		logger.Error("Failed to close database connection:", err)
	}
}

func (app *Application) initRedis() error {
	if app.config.Redis.Host == "" {
		logger.Info("Redis host not configured, skipping Redis (using in-memory rate limiting)")
		app.redis = nil
		return nil
	}
	port := app.config.Redis.Port
	if port == "" {
		port = "6379"
	}
	client := redis.NewClient(&redis.Options{
		Addr:        fmt.Sprintf("%s:%s", app.config.Redis.Host, port),
		Password:    app.config.Redis.Password,
		DB:          app.config.Redis.DB,
		DialTimeout: 2 * time.Second,
		MaxRetries:  1,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		app.redis = nil
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}
	app.redis = client
	logger.Info("Redis connected successfully")
	return nil
}

func (app *Application) closeRedis() {
	if app.redis != nil {
		if err := app.redis.Close(); err != nil {
			logger.Error("Failed to close Redis connection:", err)
		}
	}
}

func (app *Application) setupSwagger() {
	if os.Getenv("ENABLE_SWAGGER") == "true" || app.config.App.Environment != "production" {
		app.router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		logger.Info("Swagger documentation available at /swagger/index.html")
	} else {
		logger.Info("Swagger is disabled in production")
	}
}

func (app *Application) startServer() {
	serverAddr := fmt.Sprintf("%s:%s", app.config.Server.Host, app.config.Server.Port)

	srv := &http.Server{
		Addr:           serverAddr,
		Handler:        app.router,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	go func() {
		logger.Info(fmt.Sprintf("Server is running on http://%s", serverAddr))
		logger.Info(fmt.Sprintf("Health check: http://%s/health", serverAddr))
		if os.Getenv("ENABLE_SWAGGER") == "true" || app.config.App.Environment != "production" {
			logger.Info(fmt.Sprintf("Swagger: http://%s/swagger/index.html", serverAddr))
		}
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown:", err)
	}
	logger.Info("Server exited properly")
}
