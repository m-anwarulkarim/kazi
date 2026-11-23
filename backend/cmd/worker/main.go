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
	"github.com/kazi/delivery-platform/internal/modules/loyalty"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/modules/platform"
	"github.com/kazi/delivery-platform/internal/modules/scheduled"
	"github.com/kazi/delivery-platform/internal/modules/smartnotif"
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
	notifSvc := notification.NewNotificationService(notifRepo, rdb)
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
