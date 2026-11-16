package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/events/handlers"
)

func main() {
	log.Println("Starting Kazi Worker (Kafka Consumer)...")

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	producer := events.NewProducer(cfg.KafkaBrokers)
	defer producer.Close()

	consumer := events.NewConsumer(cfg.KafkaBrokers, cfg.KafkaConsumerGroup)

	orderHandler := handlers.NewOrderEventHandler(producer)
	paymentHandler := handlers.NewPaymentEventHandler(producer)
	notificationHandler := handlers.NewNotificationHandler()

	consumer.Register(events.TopicOrderPlaced, orderHandler.HandleOrderPlaced)
	consumer.Register(events.TopicOrderStatusChanged, orderHandler.HandleOrderStatusChanged)
	consumer.Register(events.TopicPaymentCompleted, paymentHandler.HandlePaymentCompleted)
	consumer.Register(events.TopicNotificationSend, notificationHandler.HandleSendNotification)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	consumer.Start(ctx)

	log.Println("Worker is running. Listening for events...")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Worker shutting down...")
	cancel()
	log.Println("Worker stopped.")
}
