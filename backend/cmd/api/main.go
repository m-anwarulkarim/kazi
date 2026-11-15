package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/database"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/admin"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/modules/payment"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"github.com/kazi/delivery-platform/internal/modules/tracking"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"go.uber.org/zap"
)

func main() {
	// 1. Initialize Zap Structured Logger
	var zapLog *zap.Logger
	var err error
	if os.Getenv("APP_ENV") == "production" {
		zapLog, err = zap.NewProduction()
	} else {
		zapLog, err = zap.NewDevelopment()
	}
	if err != nil {
		log.Fatalf("Cannot initialize zap logger: %v", err)
	}
	defer zapLog.Sync()

	zapLog.Info("Starting Food Delivery & Courier Super-App Backend API...")

	// 2. Load Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		zapLog.Fatal("Failed to load environment configuration", zap.Error(err))
	}
	zapLog.Info("Configuration loaded successfully", zap.String("env", cfg.AppEnv), zap.String("port", cfg.AppPort))

	// 3. Connect Database (PostgreSQL + PostGIS)
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		zapLog.Warn("PostgreSQL not accessible yet (start with docker compose up postgres)", zap.Error(err))
	} else {
		zapLog.Info("Database connection established", zap.String("db", cfg.DBName))

		// Run Migrations
		if err := database.RunMigrations(db); err != nil {
			zapLog.Error("Database migration failed", zap.Error(err))
		} else {
			zapLog.Info("Database schema migrated successfully")

			// Seed Database if development environment
			if cfg.AppEnv == "development" {
				if err := database.SeedDatabase(db); err != nil {
					zapLog.Error("Database seeding error", zap.Error(err))
				}
			}
		}
	}

	// 4. Connect Redis
	rdb, err := database.ConnectRedis(cfg)
	if err != nil {
		zapLog.Warn("Redis not accessible yet (start with docker compose up redis)", zap.Error(err))
	} else {
		zapLog.Info("Redis connection established", zap.String("host", cfg.RedisHost))
		_ = rdb
	}

	// 5. Initialize Repositories, Services and Handlers
	authRepo := auth.NewUserRepository(db)
	authService := auth.NewAuthService(authRepo, rdb, cfg)
	authHandler := auth.NewAuthHandler(authService)

	restRepo := restaurant.NewRestaurantRepository(db)
	restService := restaurant.NewRestaurantService(restRepo, db, rdb)
	restHandler := restaurant.NewRestaurantHandler(restService)

	orderRepo := order.NewOrderRepository(db)
	orderService := order.NewOrderService(orderRepo, authRepo, db)
	orderHandler := order.NewOrderHandler(orderService)

	logisticsRepo := logistics.NewLogisticsRepository(db)
	logisticsService := logistics.NewLogisticsService(logisticsRepo, db, rdb)
	logisticsHandler := logistics.NewLogisticsHandler(logisticsService)

	paymentRepo := payment.NewPaymentRepository(db)
	paymentService := payment.NewPaymentService(paymentRepo, db)
	paymentHandler := payment.NewPaymentHandler(paymentService)

	adminRepo := admin.NewAdminRepository(db)
	adminService := admin.NewAdminService(adminRepo, rdb)
	adminHandler := admin.NewAdminHandler(adminService)

	trackingHub := tracking.NewHub(rdb)
	authMiddleware := middleware.RequireAuth(cfg.JWTAccessSecret, rdb)

	// 6. Initialize Chi Router & Middleware
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.SecurityHeadersMiddleware)
	r.Use(middleware.IPBlockMiddleware(db, rdb))
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(60 * time.Second))
	r.Use(middleware.CorsMiddleware(cfg.ClientURL))
	r.Use(middleware.ZapLogger(zapLog))

	// Base Health Check Route
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, http.StatusOK, "Food Delivery & Hybrid Courier Super-App API is Live!", map[string]interface{}{
			"version": "1.0.0",
			"status":  "healthy",
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	})

	// Serve Static Uploads (Images, Media, Receipts)
	uploadsDir := filepath.Join(".", "uploads")
	_ = os.MkdirAll(uploadsDir, 0755)
	r.Get("/uploads/*", func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(http.Dir(uploadsDir)))
		fs.ServeHTTP(w, r)
	})

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			dbStatus := "disconnected"
			if db != nil {
				sqlDB, err := db.DB()
				if err == nil && sqlDB.Ping() == nil {
					dbStatus = "connected"
				}
			}

			redisStatus := "disconnected"
			if rdb != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
				defer cancel()
				if rdb.Ping(ctx).Err() == nil {
					redisStatus = "connected"
				}
			}

			response.Success(w, http.StatusOK, "System is operational", map[string]interface{}{
				"app":       cfg.AppName,
				"env":       cfg.AppEnv,
				"database":  dbStatus,
				"redis":     redisStatus,
				"timestamp": time.Now().UTC().Unix(),
			})
		})

		// Real-time WebSocket Hub
		trackingHub.RegisterRoutes(api)

		// Module Routes
		api.Route("/auth", func(r chi.Router) {
			authHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/restaurants", func(r chi.Router) {
			restHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/orders", func(r chi.Router) {
			orderHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/logistics", func(r chi.Router) {
			logisticsHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/payments", func(r chi.Router) {
			paymentHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/admin", func(r chi.Router) {
			adminHandler.RegisterRoutes(r, authMiddleware)
		})
	})

	// 7. Server Setup with Graceful Shutdown
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		zapLog.Info(fmt.Sprintf("🚀 Server is running on port %s (http://localhost:%s)", cfg.AppPort, cfg.AppPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zapLog.Fatal("Listen error", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	zapLog.Info("Shutting down server gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		zapLog.Fatal("Server forced to shutdown:", zap.Error(err))
	}

	zapLog.Info("Server exited cleanly.")
}
