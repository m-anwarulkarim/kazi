package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/database"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/events/handlers"
	"github.com/kazi/delivery-platform/internal/llm"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/modules/platform"
	"github.com/kazi/delivery-platform/internal/modules/scheduled"
	"github.com/kazi/delivery-platform/internal/modules/smartnotif"
	"go.uber.org/zap"
	"gorm.io/gorm"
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

	orderHandler := handlers.NewOrderEventHandler(db, producer, zapLog, nil)
	paymentHandler := handlers.NewPaymentEventHandler(db, producer, zapLog)
	notifHandler := handlers.NewNotificationHandler(zapLog, nil)
	driverHandler := handlers.NewDriverEventHandler(db, rdb, zapLog)

	consumer.Register(events.TopicOrderPlaced, orderHandler.HandleOrderPlaced)
	consumer.Register(events.TopicOrderStatusChanged, orderHandler.HandleOrderStatusChanged)
	consumer.Register(events.TopicOrderCancelled, orderHandler.HandleOrderCancelled)
	consumer.Register(events.TopicPaymentCompleted, paymentHandler.HandlePaymentCompleted)
	consumer.Register(events.TopicPaymentFailed, paymentHandler.HandlePaymentFailed)
	consumer.Register(events.TopicDriverAssigned, driverHandler.HandleDriverAssigned)
	consumer.Register(events.TopicDriverLocationUpdated, driverHandler.HandleDriverLocationUpdated)
	consumer.Register(events.TopicNotificationSend, notifHandler.HandleSendNotification)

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

	// Order auto-cancel sweep: cancels orders still "pending" past the
	// admin-configured order-settings.auto_cancel_minutes window. This is a
	// pragmatic direct-SQL stopgap (bypassing the order service layer,
	// which a parallel task owns right now) — worth consolidating into a
	// proper OrderService method later.
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				autoCancelStaleOrders(ctx, db, zapLog)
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

// autoCancelStaleOrders reads order-settings.auto_cancel_minutes from
// system_settings (falling back to 15 if unset/unparseable) and cancels any
// order still in "pending" status older than that window. Direct SQL is
// used deliberately here — see the comment at this ticker's registration.
func autoCancelStaleOrders(ctx context.Context, db *gorm.DB, zapLog *zap.Logger) {
	minutes := 15
	var row struct{ Value string }
	if err := db.WithContext(ctx).Raw(
		`SELECT value FROM system_settings WHERE key = 'order-settings.auto_cancel_minutes'`,
	).Scan(&row).Error; err == nil && row.Value != "" {
		var v int
		if err := json.Unmarshal([]byte(row.Value), &v); err == nil && v > 0 {
			minutes = v
		}
	}

	result := db.WithContext(ctx).Exec(
		`UPDATE orders SET status = 'cancelled', updated_at = now()
		 WHERE status = 'pending' AND created_at < now() - (?||' minutes')::interval`,
		minutes,
	)
	if result.Error != nil {
		zapLog.Warn("auto-cancel sweep failed", zap.Error(result.Error))
		return
	}
	if result.RowsAffected > 0 {
		zapLog.Info("auto-cancel sweep cancelled stale pending orders",
			zap.Int64("count", result.RowsAffected),
			zap.Int("window_minutes", minutes),
		)
	}
}
