package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/database"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/events/handlers"
	"github.com/kazi/delivery-platform/internal/llm"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/modules/loyalty"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/modules/platform"
	"github.com/kazi/delivery-platform/internal/modules/scheduled"
	"github.com/kazi/delivery-platform/internal/modules/smartnotif"
	"github.com/kazi/delivery-platform/internal/modules/subscriptions"
	"github.com/kazi/delivery-platform/internal/push"
	"github.com/kazi/delivery-platform/internal/settingscrypt"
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

	zapLog.Info("Starting Kazi Worker (Kafka Consumer)...")

	cfg, err := config.LoadConfig()
	if err != nil {
		zapLog.Fatal("Failed to load config", zap.Error(err))
	}

	settingscrypt.Configure(cfg.SettingsEncKey, cfg.JWTAccessSecret)

	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		zapLog.Fatal("PostgreSQL connection failed", zap.Error(err))
	}
	zapLog.Info("Database connected", zap.String("db", cfg.DBName))

	rdb, err := database.ConnectRedis(cfg)
	if err != nil {
		zapLog.Warn("Redis not accessible", zap.Error(err))
	} else {
		zapLog.Info("Redis connected", zap.String("host", cfg.RedisHost))
	}

	producer := events.NewProducer(cfg.KafkaBrokers)
	defer producer.Close()

	consumer := events.NewConsumer(cfg.KafkaBrokers, cfg.KafkaConsumerGroup, zapLog)

	pushSender := push.NewSenderFromConfig(context.Background(), cfg.FirebaseProjectID, cfg.FirebaseServiceAccountJSON, zapLog)
	notifier := handlers.NewNotifier(db, rdb, pushSender, zapLog)

	orderHandler := handlers.NewOrderEventHandler(db, producer, zapLog, nil)
	orderHandler.SetNotifier(notifier)

	// Wire offer-based dispatch: when an order is confirmed, compute ring time
	// and trigger SmartDispatchWithOffer at the right moment.
	dispatchSvc := logistics.NewLogisticsService(logistics.NewLogisticsRepository(db), db, rdb, producer)
	dispatchSvc.SetPusher(pushSender)
	orderHandler.OnConfirmedForDispatch = func(ctx context.Context, orderID uuid.UUID, merchantLat, merchantLng float64) {
		// Check if auto-assign is enabled for food orders
		if !dispatchSvc.IsAutoAssignEnabled("food") {
			zapLog.Debug("auto-assign disabled for food orders, skipping dispatch", zap.String("order_id", orderID.String()))
			return
		}
		// Look up order prep time
		var prepTime *int
		_ = db.WithContext(ctx).Raw(`SELECT estimated_prep_time FROM orders WHERE id = ?`, orderID).Scan(&prepTime).Error
		prepMinutes := 25
		if prepTime != nil && *prepTime > 0 {
			prepMinutes = *prepTime
		}

		timing, err := dispatchSvc.CalculateDispatchRingTime(ctx, time.Now().UTC(), prepMinutes, merchantLat, merchantLng)
		if err != nil {
			zapLog.Warn("dispatch ring time calculation failed", zap.Error(err), zap.String("order_id", orderID.String()))
			return
		}

		if timing.ShouldDispatchNow {
			// Dispatch immediately
			if _, err := dispatchSvc.SmartDispatchWithOffer(ctx, orderID, merchantLat, merchantLng); err != nil {
				zapLog.Warn("immediate dispatch failed", zap.Error(err), zap.String("order_id", orderID.String()))
			}
		} else {
			// Schedule dispatch at ring time
			go func(oID uuid.UUID, mLat, mLng float64, delay time.Duration) {
				time.Sleep(delay)
				if _, err := dispatchSvc.SmartDispatchWithOffer(context.Background(), oID, mLat, mLng); err != nil {
					zapLog.Warn("delayed dispatch failed", zap.Error(err), zap.String("order_id", oID.String()))
				}
			}(orderID, merchantLat, merchantLng, time.Until(timing.DispatchAt))
		}
	}
	orderHandler.OnReadyForDispatch = func(ctx context.Context, orderID uuid.UUID, merchantLat, merchantLng float64) {
		if !dispatchSvc.IsAutoAssignEnabled("food") {
			return
		}
		if _, err := dispatchSvc.SmartDispatchWithOffer(ctx, orderID, merchantLat, merchantLng); err != nil {
			zapLog.Debug("ready immediate dispatch skipped or failed", zap.Error(err), zap.String("order_id", orderID.String()))
		}
	}
	paymentHandler := handlers.NewPaymentEventHandler(db, producer, zapLog)
	paymentHandler.SetNotifier(notifier)
	notifHandler := handlers.NewNotificationHandler(zapLog, nil)
	notifHandler.SetNotifier(notifier)
	driverHandler := handlers.NewDriverEventHandler(db, rdb, zapLog)
	driverHandler.SetNotifier(notifier)
	rideHandler := handlers.NewRideEventHandler(db, zapLog)
	rideHandler.SetNotifier(notifier)

	consumer.Register(events.TopicOrderPlaced, orderHandler.HandleOrderPlaced)
	consumer.Register(events.TopicOrderStatusChanged, orderHandler.HandleOrderStatusChanged)
	consumer.Register(events.TopicOrderCancelled, orderHandler.HandleOrderCancelled)
	consumer.Register(events.TopicPaymentCompleted, paymentHandler.HandlePaymentCompleted)
	consumer.Register(events.TopicPaymentFailed, paymentHandler.HandlePaymentFailed)
	consumer.Register(events.TopicDriverAssigned, driverHandler.HandleDriverAssigned)
	consumer.Register(events.TopicDriverLocationUpdated, driverHandler.HandleDriverLocationUpdated)
	consumer.Register(events.TopicNotificationSend, notifHandler.HandleSendNotification)
	consumer.Register(events.TopicRideRequested, rideHandler.HandleRideRequested)
	consumer.Register(events.TopicRideStatusChanged, rideHandler.HandleRideStatusChanged)

	// Bizmation ERP webhook sync — a separate consumer group so it never
	// competes with or overrides the primary order/payment/driver handlers
	// registered above (Consumer.Register only keeps one handler per topic
	// per Consumer instance).
	bizmationConsumer := events.NewConsumer(cfg.KafkaBrokers, cfg.KafkaConsumerGroup+"-bizmation", zapLog)
	bizmationHandler := platform.NewBizmationWebhookHandler(db, zapLog)
	bizmationConsumer.Register(events.TopicOrderPlaced, bizmationHandler.HandleEvent)
	bizmationConsumer.Register(events.TopicOrderStatusChanged, bizmationHandler.HandleEvent)

	scheduledRepo := scheduled.NewScheduledOrderRepository(db)
	scheduledService := scheduled.NewScheduledOrderService(scheduledRepo, db)

	notifRepo := notification.NewNotificationRepository(db)
	notifSvc := notification.NewNotificationServiceWithPush(notifRepo, rdb, pushSender)
	smartNotifEngine := smartnotif.NewEngine(db, rdb, notifSvc, zapLog)
	if toneCompleter := llm.NewFromConfig(cfg.AnthropicAPIKey, cfg.AnthropicModel, cfg.GeminiAPIKey); toneCompleter != nil {
		smartNotifEngine.SetToneAdapter(smartnotif.NewToneAdapter(db, toneCompleter, zapLog))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	consumer.Start(ctx)
	bizmationConsumer.Start(ctx)
	smartNotifEngine.StartScheduler(ctx)

	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := scheduledService.ProcessDueOrders(ctx)
				if err != nil {
					zapLog.Error("Scheduled order processing failed", zap.Error(err))
				} else if n > 0 {
					zapLog.Info("Processed scheduled orders", zap.Int("count", n))
				}
			}
		}
	}()

	// Order auto-cancel sweep: cancels orders a merchant hasn't answered within the
	// admin-configured order-settings.auto_cancel_minutes window. It goes through the
	// order service so stock is restored and the status event is published.
	sweepOrderSvc := order.NewOrderService(order.NewOrderRepository(db), db, producer)
	sweepOrderSvc.SetLoyaltyService(loyalty.NewLoyaltyService(loyalty.NewLoyaltyRepository(db), db))
	// Rider-driven deliveries (verify-delivery) never pass through order.UpdateStatus, so
	// reward points are granted here, on the delivered event. The award is idempotent.
	orderHandler.OnDelivered = func(ctx context.Context, orderID uuid.UUID) {
		if err := sweepOrderSvc.AwardDeliveryLoyaltyPoints(ctx, orderID); err != nil {
			zapLog.Warn("loyalty award failed", zap.String("order_id", orderID.String()), zap.Error(err))
		}
	}

	// Scheduled merchant deliveries: offer them to riders shortly before the requested pickup time.
	scheduledParcels := platform.NewHandler(db, rdb, nil)
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := scheduledParcels.ReleaseDueScheduledParcels(ctx)
				if err != nil {
					zapLog.Error("Scheduled parcel release failed", zap.Error(err))
				} else if n > 0 {
					zapLog.Info("Released scheduled parcels", zap.Int("count", n))
				}
			}
		}
	}()

	// Alert admins to bookings no rider has accepted (orders, rides, parcels).
	dispatchWatcher := handlers.NewDispatchWatcher(db, rdb, notifier, zapLog)
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				dispatchWatcher.Run(ctx)
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				dispatchWatcher.RunCashCheck(ctx)
			}
		}
	}()
	// Autonomous subscription boxes + replenishment rules (claims due rows with SKIP LOCKED, retries with backoff).
	subRunner := subscriptions.NewRunner(db, sweepOrderSvc, notifier, zapLog)
	go func() {
		subRunner.Run(ctx)
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				subRunner.Run(ctx)
			}
		}
	}()
	// Daily money reconciliation (journal balance, legacy mirrors, settlement gaps, payouts clearing).
	financeReconciler := handlers.NewFinanceReconciler(db, rdb, notifier, zapLog)
	go func() {
		financeReconciler.Run(ctx)
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				financeReconciler.Run(ctx)
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if n, err := sweepOrderSvc.AutoCancelStalePendingOrders(ctx); err != nil {
					zapLog.Warn("auto-cancel sweep failed", zap.Error(err))
				} else if n > 0 {
					zapLog.Info("auto-cancel sweep cancelled stale pending orders", zap.Int("count", n))
				}
			}
		}
	}()

	// Auto-offline sweep: a rider's app can crash, lose network, or have its battery die
	// without ever calling the "go offline" duty toggle, which otherwise leaves them stuck
	// showing "Online" on the admin dispatch map forever. If a rider still marked online
	// hasn't sent a GPS update in 10 minutes, flip them offline (closes their open shift and
	// clears their cached live location, same as a manual toggle would).
	logisticsSvc := logistics.NewLogisticsService(logistics.NewLogisticsRepository(db), db, rdb, producer)
	logisticsSvc.SetNotifier(notifier)
	go func() {
		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if n, err := logisticsSvc.AutoOfflineStaleDrivers(ctx, 10*time.Minute); err != nil {
					zapLog.Warn("auto-offline stale drivers sweep failed", zap.Error(err))
				} else if n > 0 {
					zapLog.Info("auto-offline sweep marked stale drivers offline", zap.Int("count", n))
				}
			}
		}
	}()

	// Rider zone-violation sweep: flags (and logs) riders found outside every zone they're
	// assigned to, with no active override and no active zone surge-assist covering them.
	go func() {
		ticker := time.NewTicker(3 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if n, err := logisticsSvc.SweepDriverZoneViolations(ctx); err != nil {
					zapLog.Warn("driver zone violation sweep failed", zap.Error(err))
				} else if n > 0 {
					zapLog.Info("driver zone violation sweep found violations", zap.Int("count", n))
				}
			}
		}
	}()

	// Zone surge detection: when a zone's unassigned order/ride/parcel backlog outstrips its
	// online riders, either auto-activates surge-assist (if dispatch.zone_surge_automation_enabled
	// is true) or notifies admins so they can declare it manually.
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := logisticsSvc.RunSurgeDetection(ctx); err != nil {
					zapLog.Warn("zone surge detection failed", zap.Error(err))
				}
			}
		}
	}()

	// Return-point dynamic load balancing: detects demand imbalance across return
	// points within each zone and moves idle drivers from oversupplied points to
	// underserved ones, sending navigation push notifications.
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := logisticsSvc.RunReturnPointRebalance(ctx); err != nil {
					zapLog.Warn("return point rebalance failed", zap.Error(err))
				}
			}
		}
	}()

	// Ride offer expiry sweep: cycles timed-out ride offers to the next driver every 15s
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				logisticsSvc.ProcessExpiredRideOffers(ctx)
			}
		}
	}()

	zapLog.Info("Worker is running. Listening for events...",
		zap.String("brokers", cfg.KafkaBrokers),
		zap.String("group", cfg.KafkaConsumerGroup),
	)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	zapLog.Info("Worker shutting down...")
	cancel()
	zapLog.Info("Worker stopped.")
}
