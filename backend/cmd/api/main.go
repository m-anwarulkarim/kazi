package main

import (
	"context"
	"crypto/subtle"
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
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/database"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/events/handlers"
	"github.com/kazi/delivery-platform/internal/llm"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/admin"
	"github.com/kazi/delivery-platform/internal/modules/ai"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/modules/blog"
	"github.com/kazi/delivery-platform/internal/modules/calling"
	"github.com/kazi/delivery-platform/internal/modules/catalogspell"
	"github.com/kazi/delivery-platform/internal/modules/countrycfg"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/modules/importexport"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/modules/loyalty"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/modules/payment"
	"github.com/kazi/delivery-platform/internal/modules/platform"
	"github.com/kazi/delivery-platform/internal/modules/presence"
	"github.com/kazi/delivery-platform/internal/modules/promotion"
	"github.com/kazi/delivery-platform/internal/modules/referral"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"github.com/kazi/delivery-platform/internal/modules/review"
	"github.com/kazi/delivery-platform/internal/modules/smartnotif"
	"github.com/kazi/delivery-platform/internal/modules/sourcing"
	"github.com/kazi/delivery-platform/internal/modules/support"
	"github.com/kazi/delivery-platform/internal/modules/tracking"
	"github.com/kazi/delivery-platform/internal/modules/upload"
	"github.com/kazi/delivery-platform/internal/modules/wallet"
	"github.com/kazi/delivery-platform/internal/payment/bkash"
	"github.com/kazi/delivery-platform/internal/payment/sslcommerz"
	"github.com/kazi/delivery-platform/internal/push"
	"github.com/kazi/delivery-platform/internal/search"
	"github.com/kazi/delivery-platform/internal/settingscrypt"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/sms"
	"github.com/kazi/delivery-platform/internal/storage"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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
	if len(cfg.JWTAccessSecret) < 32 || len(cfg.JWTRefreshSecret) < 32 {
		zapLog.Fatal("JWT_ACCESS_SECRET and JWT_REFRESH_SECRET must each be at least 32 characters")
	}
	if cfg.JWTAccessSecret == cfg.JWTRefreshSecret {
		zapLog.Fatal("JWT_ACCESS_SECRET and JWT_REFRESH_SECRET must not be identical")
	}
	zapLog.Info("Configuration loaded", zap.String("env", cfg.AppEnv), zap.String("port", cfg.AppPort))
	settingscrypt.Configure(cfg.SettingsEncKey, cfg.JWTAccessSecret)

	// Database (PostgreSQL via PgBouncer)
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		zapLog.Warn("PostgreSQL not accessible yet", zap.Error(err))
	} else {
		zapLog.Info("Database connected", zap.String("db", cfg.DBName))

		if err := database.SetupReadReplica(db, cfg); err != nil {
			zapLog.Warn("Read replica setup skipped", zap.Error(err))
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

	// SMS provider — wrapped in DynamicProvider so admin-saved settings
	// (/admin/system-settings/sms) can swap it live, without a restart.
	var bootSmsProvider sms.Provider
	if cfg.SMSProvider == "http" && cfg.SMSAPIURL != "" {
		bootSmsProvider = sms.NewHTTPProvider(cfg.SMSAPIURL, cfg.SMSAPIKey, cfg.SMSSenderID)
		zapLog.Info("SMS provider: HTTP gateway", zap.String("url", cfg.SMSAPIURL))
	} else {
		bootSmsProvider = sms.NewLogProvider()
		zapLog.Info("SMS provider: log (development)")
	}
	smsProvider := sms.NewDynamicProvider(bootSmsProvider)

	// Push notification sender (FCM HTTP v1 API via service-account auth)
	pushSender := push.NewSenderFromConfig(context.Background(), cfg.FirebaseProjectID, cfg.FirebaseServiceAccountJSON, zapLog)
	// Module initialization
	authRepo := auth.NewUserRepository(db)
	authService := auth.NewAuthService(authRepo, rdb, cfg, smsProvider)
	authHandler := auth.NewAuthHandler(authService, cfg.AppEnv)
	authHandler.SetRedis(rdb)
	authSecCtrl := auth.NewAuthSecurityController(db, rdb, authService)

	trackingHub := tracking.NewHub(rdb, nc, cfg.JWTAccessSecret)

	uploadHandler := upload.NewUploadHandler(s3Client)
	uploadHandler.SetRedis(rdb)

	restRepo := restaurant.NewRestaurantRepository(db)
	restService := restaurant.NewRestaurantService(restRepo, db, rdb, searchClient)
	restHandler := restaurant.NewRestaurantHandler(restService, cfg)
	restHandler.SetSignupDeps(authService, rdb)

	orderRepo := order.NewOrderRepository(db)
	orderService := order.NewOrderService(orderRepo, db, producer)
	orderService.SetNotifier(handlers.NewNotifier(db, rdb, pushSender, zapLog))
	orderHandler := order.NewOrderHandler(orderService, trackingHub, db, authService)
	orderHandler.SetPusher(pushSender)
	orderHandler.SetRedis(rdb)
	groupOrderService := order.NewGroupOrderService(db, handlers.NewNotifier(db, rdb, pushSender, zapLog))
	// an admin cancel must go through the order lifecycle so the linked order is cancelled properly
	groupOrderService.UseOrderLifecycle(orderService)
	groupOrderHandler := order.NewGroupOrderHandler(groupOrderService)

	logisticsRepo := logistics.NewLogisticsRepository(db)
	logisticsService := logistics.NewLogisticsService(logisticsRepo, db, rdb, producer)
	logisticsService.SetPusher(pushSender)
	logisticsService.SetStorageBaseURL(cfg.StorageURL)
	logisticsService.SetTrackingHub(trackingHub)
	if nc != nil {
		logisticsService.SetNATS(nc)
	}
	logisticsHandler := logistics.NewLogisticsHandler(logisticsService)
	logisticsHandler.SetAuthService(authService)

	paymentRepo := payment.NewPaymentRepository(db)
	paymentService := payment.NewPaymentServiceWithSSL(paymentRepo, db, producer, cfg.SSLStoreID, cfg.SSLStorePass, cfg.SSLSandbox)

	sslClient := sslcommerz.NewClient(sslcommerz.Config{
		BaseURL:    cfg.SSLBaseURL,
		StoreID:    cfg.SSLStoreID,
		StorePass:  cfg.SSLStorePass,
		IsSandbox:  cfg.SSLSandbox,
		SuccessURL: cfg.SSLSuccessURL,
		FailURL:    cfg.SSLFailURL,
		CancelURL:  cfg.SSLCancelURL,
		IPNURL:     cfg.SSLIPNURL,
	}, zapLog)
	paymentService.SetSSLClient(sslClient)
	zapLog.Info("Payment: SSLCommerz Gateway enabled", zap.String("baseURL", cfg.SSLBaseURL), zap.Bool("sandbox", cfg.SSLSandbox))

	bkashClient := bkash.NewClient(bkash.Config{
		BaseURL:     cfg.BKashBaseURL,
		AppKey:      cfg.BKashAppKey,
		AppSecret:   cfg.BKashAppSecret,
		Username:    cfg.BKashUsername,
		Password:    cfg.BKashPassword,
		CallbackURL: cfg.BKashCallbackURL,
	}, rdb, zapLog)
	paymentService.SetBKashClient(bkashClient)
	zapLog.Info("Payment: bKash Tokenized Checkout enabled", zap.String("baseURL", cfg.BKashBaseURL))

	// Rider instant cash-deposit (bKash/SSLCommerz) — same gateway clients, wired into logistics
	// so a rider can clear their COD cash-in-hand debt directly instead of only the manual flow.
	logisticsService.SetBKashClient(bkashClient)
	logisticsService.SetSSLClient(sslClient)
	if rc, ok := logisticsService.(logistics.RiderCashService); ok {
		paymentService.SetRiderCashDepositService(rc)
	}

	paymentHandler := payment.NewPaymentHandler(paymentService)
	paymentHandler.SetRedis(rdb)

	adminRepo := admin.NewAdminRepository(db)
	adminService := admin.NewAdminService(adminRepo, rdb)
	adminService.SetOrderStatusService(orderService)
	adminHandler := admin.NewAdminHandler(adminService, s3Client)
	uploadHandler.SetGallery(adminService)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		count, err := adminService.SyncExistingMedia(ctx)
		if err != nil { log.Printf("gallery catalog sync failed: %v", err); return }
		log.Printf("gallery catalog sync indexed %d images", count)
	}()

	notifHub := notification.NewNotificationHub(rdb, cfg.JWTAccessSecret)
	presenceHub := presence.NewHub(db, rdb, cfg.JWTAccessSecret)
	notifRepo := notification.NewNotificationRepository(db)
	notifService := notification.NewNotificationServiceFull(notifRepo, rdb, pushSender, notifHub)
	notifHandler := notification.NewNotificationHandlerWithHub(notifService, notifHub)
	badgeSvc := notification.NewBadgeService(db, rdb, notifHub)
	badgeHandler := notification.NewBadgeHandler(badgeSvc)

	restService.SetNotificationService(notifService)
	restService.SetStorageBaseURL(cfg.StorageURL)
	importExportHandler := importexport.NewHandler(importexport.NewService(db, rdb, searchClient, cfg.StorageURL))
	logisticsService.SetNotificationService(notifService)

	supportRepo := support.NewSupportRepository(db)
	supportService := support.NewSupportService(supportRepo, db)
	supportHandler := support.NewSupportHandler(supportService)

	reviewRepo := review.NewReviewRepository(db)
	reviewService := review.NewReviewService(reviewRepo, db)
	reviewHandler := review.NewReviewHandler(reviewService)

	walletRepo := wallet.NewWalletRepository(db)
	walletService := wallet.NewWalletService(walletRepo, db, rdb,
		wallet.WithDevAutoConfirm(cfg.WalletTopupDevAutoConfirm && !strings.EqualFold(cfg.AppEnv, "production")),
		wallet.WithBKashClient(bkashClient),
		wallet.WithSSLClient(sslClient))
	paymentService.SetWalletService(walletService)
	paymentHandler.ConfigureSecurity(walletService, cfg.PaymentWebhookSecret, cfg.ClientURL)
	if ps, ok := paymentService.(interface {
		ConfigureStripe(secretKey, webhookSecret, publishableKey string)
		payment.StripeService
	}); ok {
		ps.ConfigureStripe(cfg.StripeSecretKey, cfg.StripeWebhookSecret, cfg.StripePublishableKey)
		paymentHandler.SetStripe(ps)
	}
	if pps, ok := paymentService.(payment.PayPalService); ok {
		pps.ConfigurePayPal(cfg.PayPalClientID, cfg.PayPalClientSecret, cfg.PayPalSandbox, cfg.ClientURL+"/orders/track", cfg.ClientURL+"/checkout")
		paymentHandler.SetPayPal(pps)
	}
	walletHandler := wallet.NewWalletHandler(walletService)

	promoRepo := promotion.NewPromotionRepository(db)
	promoService := promotion.NewPromotionService(promoRepo, db)
	promoHandler := promotion.NewPromotionHandler(promoService)

	loyaltyRepo := loyalty.NewLoyaltyRepository(db)
	loyaltyService := loyalty.NewLoyaltyService(loyaltyRepo, db)
	orderService.SetLoyaltyService(loyaltyService)
	loyaltyHandler := loyalty.NewLoyaltyHandler(loyaltyService)

	referralRepo := referral.NewReferralRepository(db)
	referralService := referral.NewReferralService(referralRepo, db)
	referralService.SetLoyaltyService(loyaltyService)
	referralHandler := referral.NewReferralHandler(referralService)
	// Qualification hooks: a referral is only credited once the referred person's role resolves
	// (stays customer + first delivered order, or promoted to driver/merchant) — see
	// internal/modules/referral/service.go QualifyReferral and each of these modules' call sites.
	orderService.SetReferralService(referralService)
	logisticsService.SetReferralService(referralService)
	restService.SetReferralService(referralService)
	adminService.SetReferralService(referralService)
	authService.SetReferralService(referralService)

	blogHandler := blog.NewHandler(blog.NewService(blog.NewRepository(db), db))

	// AI Core Engine (Gemini 2.0 Flash + Redis Caching + Rate Limiter)
	aiProvider, err := aicore.NewProvider(cfg)
	if err != nil {
		zapLog.Warn("AI provider initialization failed, using mock fallback", zap.Error(err))
		aiProvider = aicore.NewMockProvider()
	} else {
		zapLog.Info("AI Core provider initialized successfully", zap.String("model", aiProvider.ModelName()))
	}
	aiCache := aicore.NewAICache(rdb, time.Duration(cfg.AICacheTTL)*time.Second)
	aiLimiter := aicore.NewAIRateLimiter(rdb, cfg.AIRateLimitPerUser)

	aiService := ai.NewAIServiceWithProvider(db, aiProvider, aiCache, aiLimiter)
	wireAIOrdering(aiService, orderService)
	sourcingEngine := sourcing.NewEngine(db, rdb, searchClient, aiProvider, cfg)
	sourcingHandler := sourcing.NewHandler(sourcingEngine)
	sourcingHandler.SetNotifHub(notifHub)
	adminHandler.SetSourcingEngine(sourcingEngine)
	aiHandler := ai.NewAIHandler(aiService)
	aiHandler.SetRedis(rdb)
	aiHandler.SetNotifHub(notifHub)
	catalogSpellHandler := catalogspell.NewHandler(catalogspell.NewService(db, aiProvider))
	platformHandler := platform.NewHandler(db, rdb, aiService)
	platformHandler.SetNotifHub(notifHub)
	platformHandler.SetOrderService(orderService)
	platformHandler.SetLogisticsService(logisticsService)
	platformHandler.SetReferralService(referralService)
	platformHandler.SetAuthService(authService)

	// Smart Weather & Time-of-Day Contextual Notification Engine (Phase 2)
	smartNotifEngine := smartnotif.NewEngine(db, rdb, notifService, zapLog)
	if toneCompleter := llm.NewFromConfig(cfg.AnthropicAPIKey, cfg.AnthropicModel, cfg.GeminiAPIKey); toneCompleter != nil {
		smartNotifEngine.SetToneAdapter(smartnotif.NewToneAdapter(db, toneCompleter, zapLog))
	}
	platformHandler.SetSmartNotifEngine(smartNotifEngine)
	platformHandler.SetSmsProvider(smsProvider)
	bgCtx, bgCancel := context.WithCancel(context.Background())
	defer bgCancel()
	smartNotifEngine.StartScheduler(bgCtx)
	// Realtime frames published by the Kafka worker (order/ride/parcel alerts) reach connected sockets via Redis.
	notifHub.StartRedisBridge(bgCtx)
	notifHub.StartAdminBadgeBridge(bgCtx)
	sourcingHandler.StartBackgroundWorkers(bgCtx)
	platformHandler.StartFXSyncWorker(bgCtx)
	platformHandler.StartDispatchWatcher(bgCtx)
	platformHandler.SetNotifier(handlers.NewNotifier(db, rdb, pushSender, zapLog))
	platformHandler.SetPushSender(pushSender)

	authMiddleware := middleware.RequireAuth(cfg.JWTAccessSecret, rdb)
	optionalAuthMiddleware := middleware.OptionalAuth(cfg.JWTAccessSecret, rdb)

	// Router
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.SecurityHeadersMiddleware)
	r.Use(middleware.PrivateResponseHeaders)
	r.Use(middleware.IPBlockMiddleware(db, rdb))
	r.Use(middleware.BotTelemetryMiddleware(db, rdb))
	r.Use(chimiddleware.Recoverer)
	timeoutMw := chimiddleware.Timeout(60 * time.Second)
	r.Use(func(next http.Handler) http.Handler {
		timed := timeoutMw(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || strings.HasSuffix(r.URL.Path, "/ws") {
				next.ServeHTTP(w, r)
				return
			}
			timed.ServeHTTP(w, r)
		})
	})
	r.Use(middleware.CorsMiddleware(cfg.ClientURL, cfg.AppEnv))
	r.Use(middleware.ZapLogger(zapLog))
	r.Use(middleware.PrometheusMiddleware)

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
		fs := http.StripPrefix(pathPrefix, http.FileServer(noDirListingFS{http.Dir(uploadsDir)}))
		fs.ServeHTTP(w, r)
	})

	r.Route("/api/v1", func(api chi.Router) {
		// Populate UserIDKey/UserRoleKey for any request bearing a valid JWT
		// (never blocks guests) so GeoContextMiddleware can resolve an
		// authenticated user's own country without every handler re-deriving it.
		api.Use(optionalAuthMiddleware)
		// Resolves a typed GeoContext (country, zone, lat/lng) for every
		// request under /api/v1 — see internal/middleware/geo_context.go.
		api.Use(middleware.GeoContextMiddleware(db, rdb))
		// Resolves X-Manage-Merchant-ID & X-Manage-Rider-ID for authorized platform admins managing Merchant/Rider Panels.
		api.Use(middleware.ResolveManagedMerchant(db, rdb))
		api.Use(middleware.ResolveManagedRider(db, rdb))

		metricsToken := strings.TrimSpace(os.Getenv("METRICS_TOKEN"))
		api.Handle("/metrics", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := middleware.GetUserRole(r)
			if role == "admin" || role == "super_admin" {
				promhttp.Handler().ServeHTTP(w, r)
				return
			}
			if metricsToken != "" {
				got := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
				if subtle.ConstantTimeCompare([]byte(got), []byte(metricsToken)) == 1 {
					promhttp.Handler().ServeHTTP(w, r)
					return
				}
			}
			// Allow internal loopback scrapes only when request did not arrive via external proxy headers
			if r.Header.Get("X-Forwarded-For") == "" && r.Header.Get("CF-Connecting-IP") == "" {
				remote := strings.TrimSpace(r.RemoteAddr)
				if strings.HasPrefix(remote, "127.0.0.1:") || strings.HasPrefix(remote, "[::1]:") || remote == "127.0.0.1" || remote == "::1" {
					promhttp.Handler().ServeHTTP(w, r)
					return
				}
			}
			response.Error(w, http.StatusForbidden, "Forbidden")
		}))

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
		platformHandler.RegisterPublicSettingsRoutes(api)
		platformHandler.RegisterServiceRoutes(api, authMiddleware)
		catalogSpellHandler.RegisterRoutes(api, authMiddleware)
		platformHandler.RegisterScheduledAndGroupRoutes(api, authMiddleware)
		platformHandler.RegisterCatalogFiltersAndUnitsRoutes(api, authMiddleware, middleware.RequireRole("admin", "super_admin"))
		platformHandler.RegisterZoneRoadsAndControlTowerRoutes(api, authMiddleware, middleware.RequireRole("admin", "super_admin"))
		platformHandler.RegisterCombineOrderRoutes(api, authMiddleware)
		platformHandler.RegisterUberVerticalRoutes(api, authMiddleware)
		platformHandler.RegisterCategoryDrilldownRoutes(api)
		countrycfg.NewHandler(db).Register(api)
		api.Get("/geo/geocode", logisticsHandler.GeocodeSearch)
		api.Get("/geo/reverse", logisticsHandler.ReverseGeocode)
		blogHandler.RegisterPublicRoutes(api)
		logisticsHandler.RegisterKidsRideRoutes(api, authMiddleware)
		callingHandler := calling.NewHandler(db, pushSender, s3Client)
		callingHandler.SetSecurityDeps(rdb, cfg.JWTAccessSecret)
		callingHandler.RegisterRoutes(api, authMiddleware, optionalAuthMiddleware)
		api.Post("/analytics/track", adminHandler.TrackVisitorEvent)
		api.Post("/webhooks/courier/{provider}", adminHandler.HandleCourierWebhook)

		api.Route("/auth", func(r chi.Router) {
			authHandler.RegisterRoutes(r, authMiddleware)
			authSecCtrl.RegisterRoutes(r, authMiddleware)
			platformHandler.RegisterAuthRoutes(r, authMiddleware)
		})
		authHandler.RegisterMultiAccountRoutes(api, authMiddleware)

		api.Route("/upload", func(r chi.Router) {
			uploadHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/restaurants", func(r chi.Router) {
			// Register specific /my/* and /onboarding/* routes BEFORE wildcard /{id}/menu & /{idOrSlug}
			restHandler.RegisterExtendedRoutes(r, authMiddleware)
			platformHandler.RegisterMerchantRoutes(r, authMiddleware)
			restHandler.RegisterRoutes(r, authMiddleware)
			restHandler.RegisterMultiStoreRoutes(r, authMiddleware)
		})

		api.Route("/ads", func(r chi.Router) {
			r.Use(optionalAuthMiddleware)
			r.Get("/active", platformHandler.ServeActiveAds)
			r.Post("/{id}/event", platformHandler.TrackPublicAdEvent)
		})

		api.Route("/orders", func(r chi.Router) {
			platformHandler.RegisterPhase3OrderRoutes(r, authMiddleware, optionalAuthMiddleware)
			orderHandler.RegisterRoutes(r, authMiddleware, optionalAuthMiddleware)
			groupOrderHandler.RegisterRoutes(r, authMiddleware, optionalAuthMiddleware)
		})

		api.Route("/logistics", func(r chi.Router) {
			logisticsHandler.RegisterRoutes(r, authMiddleware)
			logisticsHandler.RegisterExtendedRoutes(r, authMiddleware, optionalAuthMiddleware)
		})

		api.Route("/payments", func(r chi.Router) {
			paymentHandler.RegisterRoutes(r, authMiddleware)
		})
		api.Route("/payment", func(r chi.Router) {
			paymentHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Get("/kyc-templates", adminHandler.PublicResolveKYCTemplates)

		api.Route("/admin", func(r chi.Router) {
			adminHandler.RegisterRoutes(r, authMiddleware)
			adminHandler.RegisterExtendedRoutes(r, authMiddleware)
			blogHandler.RegisterAdminRoutes(r, authMiddleware)
			platformHandler.RegisterAdminRoutes(r, authMiddleware)
			finance.NewAdminHandler(db).RegisterAdminRoutes(r, authMiddleware)
			admin.NewCountriesHandler(db, rdb).RegisterAdminRoutes(r, authMiddleware)
			admin.NewVerticalsTreeHandler(db).RegisterAdminRoutes(r, authMiddleware)
			admin.NewClaimableOffersHandler(db).RegisterAdminRoutes(r, authMiddleware)
			importExportHandler.RegisterAdminRoutes(r, authMiddleware)
			logisticsHandler.RegisterKidsRideAdminRoutes(r, authMiddleware)
			groupOrderHandler.RegisterAdminRoutes(r, authMiddleware)
			sourcingHandler.RegisterAdminRoutes(r, authMiddleware)

			r.Route("/rider-incentives", func(sub chi.Router) {
				sub.Use(authMiddleware, middleware.RequireRole("admin", "super_admin"))
				sub.Get("/", logisticsHandler.AdminGetIncentives)
				sub.Post("/", logisticsHandler.AdminCreateIncentive)
				sub.Put("/{id}", logisticsHandler.AdminUpdateIncentive)
				sub.Patch("/{id}/toggle", logisticsHandler.AdminToggleIncentive)
				sub.Delete("/{id}", logisticsHandler.AdminDeleteIncentive)
				sub.Get("/{id}/participants", logisticsHandler.AdminGetIncentiveParticipants)
			})

			r.Route("/cash-deposits", func(sub chi.Router) {
				sub.Use(authMiddleware, middleware.RequireRole("admin", "super_admin"))
				sub.Get("/", logisticsHandler.AdminListCashDeposits)
				sub.Get("/summary", logisticsHandler.AdminGetCashDepositSummary)
				sub.Get("/riders", logisticsHandler.AdminSearchDriversForCash)
				sub.Post("/manual", logisticsHandler.AdminCreateManualCashDeposit)
				sub.Post("/{id}/confirm", logisticsHandler.AdminConfirmCashDeposit)
				sub.Post("/{id}/reject", logisticsHandler.AdminRejectCashDeposit)
			})

			r.Route("/rider-shifts", func(sub chi.Router) {
				sub.Use(authMiddleware, middleware.RequireRole("admin", "super_admin"))
				sub.Get("/overview", logisticsHandler.AdminGetShiftsOverview)
				sub.Get("/cancellations", logisticsHandler.AdminListShiftCancellations)
				sub.Post("/cancellations/{id}/approve", logisticsHandler.AdminApproveShiftCancellation)
				sub.Post("/cancellations/{id}/reject", logisticsHandler.AdminRejectShiftCancellation)
			})

			// Global Shipping Zones (admin)
			r.Route("/shipping-zones", func(sub chi.Router) {
				sub.Use(authMiddleware, middleware.RequireRole("admin", "super_admin"))
				sub.Get("/", restaurant.GetShippingZones(db))
				sub.Post("/", restaurant.CreateShippingZone(db))
				sub.Put("/{id}", restaurant.UpdateShippingZone(db))
				sub.Delete("/{id}", restaurant.DeleteShippingZone(db))
			})
			r.Group(func(sub chi.Router) {
				sub.Use(authMiddleware, middleware.RequireRole("admin", "super_admin"))
				sub.Get("/global-shipping/stats", restaurant.GetGlobalShippingStats(db))
			})
		})

		api.Route("/sourcing", func(r chi.Router) {
			sourcingHandler.RegisterPublicRoutes(r, optionalAuthMiddleware)
			sourcingHandler.RegisterCustomerRoutes(r, authMiddleware)
		})

		api.Route("/merchant", func(r chi.Router) {
			importExportHandler.RegisterMerchantRoutes(r, authMiddleware)
			restHandler.RegisterPharmacyMerchantRoutes(r, authMiddleware, db)
			sourcingHandler.RegisterMerchantRoutes(r, authMiddleware)
		})

		api.Route("/pharmacy", func(r chi.Router) {
			restHandler.RegisterPharmacyPublicRoutes(r, db)
		})

		api.Route("/notifications", func(r chi.Router) {
			notifHandler.RegisterRoutes(r, authMiddleware)
			badgeHandler.RegisterBadgeRoutes(r, authMiddleware)
		})

		api.Route("/presence", func(r chi.Router) {
			presenceHub.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/support", func(r chi.Router) {
			supportHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/reviews", func(r chi.Router) {
			reviewHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/wallet", func(r chi.Router) {
			walletHandler.RegisterRoutes(r, authMiddleware)
			platformHandler.RegisterWalletRoutes(r, authMiddleware)
		})

		api.Route("/promotions", func(r chi.Router) {
			promoHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/offers", func(r chi.Router) {
			promotion.NewOffersHandler(db).RegisterRoutes(r, authMiddleware, optionalAuthMiddleware)
		})

		api.Route("/loyalty", func(r chi.Router) {
			loyaltyHandler.RegisterRoutes(r, authMiddleware)
			platformHandler.RegisterPhase3LoyaltyRoutes(r, authMiddleware)
		})

		api.Route("/referrals", func(r chi.Router) {
			referralHandler.RegisterRoutes(r, authMiddleware)
		})

		api.Route("/tutorials", func(r chi.Router) {
			platformHandler.RegisterTutorialRoutes(r)
		})

		api.Route("/ai", func(r chi.Router) {
			r.Use(optionalAuthMiddleware)
			aiHandler.SetStorage(s3Client)
			aiHandler.RegisterRoutes(r, authMiddleware)
			platformHandler.RegisterAIRoutes(r, authMiddleware)
		})

		api.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.With(middleware.RequireAdminPermission(db, rdb, "catalog.create")).Post("/admin/ai/generate-product-image", aiHandler.AdminGenerateProductImage)
		})
		aiHandler.RegisterAdminLiveChatRoutes(api, authMiddleware)

		api.Route("/home", func(r chi.Router) {
			platformHandler.RegisterHomeRoutes(r, authMiddleware, optionalAuthMiddleware)
		})

		api.Route("/products", func(r chi.Router) {
			platformHandler.RegisterPublicProductRoutes(r, optionalAuthMiddleware)
		})

		api.Route("/personalization", func(r chi.Router) {
			platformHandler.RegisterPersonalizationRoutes(r, authMiddleware, optionalAuthMiddleware)
		})

		api.Route("/verticals", func(r chi.Router) {
			platformHandler.RegisterVerticalsRoutes(r, authMiddleware, optionalAuthMiddleware)
		})

		platformHandler.RegisterPhase2IdentityRoutes(api, authMiddleware)
		api.Group(func(p chi.Router) {
			p.Use(authMiddleware)
			platformHandler.RegisterPhase2DriverRoutes(p)
		})
		platformHandler.RegisterPhase3DineInAndReturnRoutes(api, authMiddleware, optionalAuthMiddleware)
		platformHandler.RegisterPhase4SubscriptionRoutes(api, authMiddleware, optionalAuthMiddleware)
		platformHandler.RegisterPhase5ReelsLiveRoutes(api, authMiddleware, optionalAuthMiddleware)
		platformHandler.RegisterPhase5CreatorsAndWetMarketRoutes(api, authMiddleware, optionalAuthMiddleware)
		platformHandler.RegisterPhase6CorporateAndExperimentRoutes(api, authMiddleware, optionalAuthMiddleware)
		platformHandler.RegisterPhase7Routes(api, authMiddleware, optionalAuthMiddleware)
		platformHandler.RegisterPhase8DeveloperRoutes(api, authMiddleware, optionalAuthMiddleware)
		platformHandler.RegisterPhase8EcosystemRoutes(api, authMiddleware, optionalAuthMiddleware)
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      r,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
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

// noDirListingFS wraps an http.FileSystem and rejects directory listings.
type noDirListingFS struct {
	fs http.FileSystem
}

func (n noDirListingFS) Open(name string) (http.File, error) {
	f, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}
	stat, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if stat.IsDir() {
		_ = f.Close()
		return nil, os.ErrNotExist
	}
	return f, nil
}
