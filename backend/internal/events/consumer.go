package events

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type HandlerFunc func(ctx context.Context, event Event) error

type Consumer struct {
	brokers  []string
	groupID  string
	handlers map[string]HandlerFunc
	log      *zap.Logger
}

func NewConsumer(brokers string, groupID string, log *zap.Logger) *Consumer {
	return &Consumer{
		brokers:  strings.Split(brokers, ","),
		groupID:  groupID,
		handlers: make(map[string]HandlerFunc),
		log:      log,
	}
}

func (c *Consumer) Register(topic string, handler HandlerFunc) {
	c.handlers[topic] = handler
}

func (c *Consumer) Start(ctx context.Context) {
	for topic, handler := range c.handlers {
		EnsureTopic(c.brokers, topic)
		go c.consumeTopic(ctx, topic, handler)
	}
}

func (c *Consumer) consumeTopic(ctx context.Context, topic string, handler HandlerFunc) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        c.brokers,
		Topic:          topic,
		GroupID:        c.groupID,
		StartOffset:    kafka.LastOffset,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})
	defer r.Close()

	c.log.Info("kafka consumer started", zap.String("topic", topic), zap.String("group", c.groupID))

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				c.log.Info("kafka consumer stopping", zap.String("topic", topic))
				return
			}
			c.log.Error("kafka read error", zap.String("topic", topic), zap.Error(err))
			time.Sleep(time.Second)
			continue
		}

		var event Event
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			c.log.Error("kafka unmarshal error",
				zap.String("topic", topic),
				zap.ByteString("value", msg.Value),
				zap.Error(err),
			)
			continue
		}

		if err := handler(ctx, event); err != nil {
			c.log.Error("kafka handler error",
				zap.String("topic", topic),
				zap.String("key", string(msg.Key)),
				zap.Error(err),
			)
		}
	}
}
