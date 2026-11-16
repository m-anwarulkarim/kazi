package events

import (
	"context"
	"encoding/json"
	"log"
	"strings"

	"github.com/segmentio/kafka-go"
)

type HandlerFunc func(ctx context.Context, event Event) error

type Consumer struct {
	brokers  []string
	groupID  string
	handlers map[string]HandlerFunc
}

func NewConsumer(brokers string, groupID string) *Consumer {
	return &Consumer{
		brokers:  strings.Split(brokers, ","),
		groupID:  groupID,
		handlers: make(map[string]HandlerFunc),
	}
}

func (c *Consumer) Register(topic string, handler HandlerFunc) {
	c.handlers[topic] = handler
}

func (c *Consumer) Start(ctx context.Context) {
	for topic, handler := range c.handlers {
		go c.consumeTopic(ctx, topic, handler)
	}
}

func (c *Consumer) consumeTopic(ctx context.Context, topic string, handler HandlerFunc) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     c.brokers,
		Topic:       topic,
		GroupID:     c.groupID,
		StartOffset: kafka.LastOffset,
		MinBytes:    1,
		MaxBytes:    10e6,
	})
	defer r.Close()

	log.Printf("kafka consumer started: topic=%s group=%s", topic, c.groupID)

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("kafka read error [%s]: %v", topic, err)
			continue
		}

		var event Event
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("kafka unmarshal error [%s]: %v", topic, err)
			continue
		}

		if err := handler(ctx, event); err != nil {
			log.Printf("kafka handler error [%s] key=%s: %v", topic, string(msg.Key), err)
		}
	}
}
