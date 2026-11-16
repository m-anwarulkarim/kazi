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
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/admin"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/modules/payment"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"github.com/kazi/delivery-platform/internal/modules/tracking"
	"github.com/kazi/delivery-platform/internal/search"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/storage"
	"go.uber.org/zap"
)

func main() {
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

	zapLog.Info("Starting Kazi SuperApp Backend API...")

	cfg, err := config.LoadConfig()
	if err != nil {
		zapLog.Fatal("Failed to load environment configuration", zap.Error(err))
	}
	zapLog.Info("Configuration loaded", zap.String("env", cfg.AppEnv), zap.String("port", cfg.AppPort))

	// Database (PostgreSQL via PgBouncer)
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		zapLog.Warn("PostgreSQL not accessible yet", zap.Error(err))
	} else {
		zapLog.Info("Database connected", zap.String("db", cfg.DBName))

		if err := database.SetupReadReplica(db, cfg); err != nil {
			zapLog.Warn("Read replica setup skipped", zap.Error(err))
		}

		if err := database.RunMigrations(db); err != nil {
			zapLog.Error("Migration failed", zap.Error(err))
		}

		if cfg.AppEnv == "development" {
			if err := database.SeedDatabase(db); err != nil {
				zapLog.Error("Seed error", zap.Error(err))
			}
		}
	}

	// Redis
	rdb, err := database.ConnectRedis(cfg)
	if err != nil {
		zapLog.Warn("Redis not accessible yet", zap.Error(err))
	} else {
		zapLog.Info("Redis connected", zap.String("host", cfg.RedisHost))
	}

	// NATS (real-time pub/sub)
	nc, err := tracking.ConnectNATS(cfg.NatsURL)
	if err != nil {
		zapLog.Warn("NATS not accessible yet", zap.Error(err))
	} else {
		zapLog.Info("NATS connected", zap.String("url", cfg.NatsURL))
		defer nc.Close()
	}

	// Kafka (event producer)
	producer := events.NewProducer(cfg.KafkaBrokers)
	defer producer.Close()
	zapLog.Info("Kafka producer initialized", zap.String("brokers", cfg.KafkaBrokers))

	// Meilisearch (search engine)
	searchClient, err := search.NewSearchClient(cfg)
	if err != nil {
		zapLog.Warn("Meilisearch not accessible yet", zap.Error(err))
	} else {
		zapLog.Info("Meilisearch connected", zap.String("url", cfg.MeilisearchURL))
	}

	// MinIO (object storage)
	s3Client, err := storage.NewS3Client(cfg)
	if err != nil {
		zapLog.Warn("MinIO not accessible yet", zap.Error(err))
	} else {
		zapLog.Info("MinIO connected", zap.String("bucket", cfg.MinioBucket))
	}

	// Module initialization
	authRepo := auth.NewUserRepository(db)
	authService := auth.NewAuthService(authRepo, rdb, cfg)
	authHandler := auth.NewAuthHandler(authService)

	restRepo := restaurant.NewRestaurantRepository(db)
	restService := restaurant.NewRestaurantService(restRepo, db, rdb, searchClient)
	restHandler := restaurant.NewRestaurantHandler(restService)

	orderRepo := order.NewOrderRepository(db)
	orderService := order.NewOrderService(orderRepo, db, producer)
	orderHandler := order.NewOrderHandler(orderService)

	logisticsRepo := logistics.NewLogisticsRepository(db)
	logisticsService := logistics.NewLogisticsService(logisticsRepo, db, rdb, producer)
	logisticsHandler := logistics.NewLogisticsHandler(logisticsService)

	paymentRepo := payment.NewPaymentRepository(db)
	paymentService := payment.NewPaymentService(paymentRepo, db, producer)
	paymentHandler := payment.NewPaymentHandler(paymentService)

	adminRepo := admin.NewAdminRepository(db)
	adminService := admin.NewAdminService(adminRepo, rdb)
	adminHandler := admin.NewAdminHandler(adminService, s3Client)

	trackingHub := tracking.NewHub(rdb, nc)
	authMiddleware := middleware.RequireAuth(cfg.JWTAccessSecret, rdb)

	// Router
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.SecurityHeadersMiddleware)
	r.Use(middleware.IPBlockMiddleware(db, rdb))
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(60 * time.Second))
	r.Use(middleware.CorsMiddleware(cfg.ClientURL))
	r.Use(middleware.ZapLogger(zapLog))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, http.StatusOK, "Kazi SuperApp API is Live!", map[string]interface{}{
			"version": "2.0.0",
			"status":  "healthy",
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	})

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

			natsStatus := "disconnected"
			if nc != nil && nc.IsConnected() {
				natsStatus = "connected"
			}

			response.Success(w, http.StatusOK, "System is operational", map[string]interface{}{
				"app":       cfg.AppName,
				"env":       cfg.AppEnv,
				"database":  dbStatus,
				"redis":     redisStatus,
				"nats":      natsStatus,
				"kafka":     cfg.KafkaBrokers,
				"timestamp": time.Now().UTC().Unix(),
			})
		})

		trackingHub.RegisterRoutes(api)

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

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		zapLog.Info(fmt.Sprintf("Server running on port %s", cfg.AppPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zapLog.Fatal("Listen error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	zapLog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		zapLog.Fatal("Server forced to shutdown:", zap.Error(err))
	}

	zapLog.Info("Server exited cleanly.")
}
