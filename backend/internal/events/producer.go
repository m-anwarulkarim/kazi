package events

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	mu      sync.Mutex
	writers map[string]*kafka.Writer
	brokers []string
}

func NewProducer(brokers string) *Producer {
	return &Producer{
		writers: make(map[string]*kafka.Writer),
		brokers: strings.Split(brokers, ","),
	}
}

func (p *Producer) getWriter(topic string) *kafka.Writer {
	p.mu.Lock()
	defer p.mu.Unlock()
	if w, ok := p.writers[topic]; ok {
		return w
	}
	p.ensureTopic(topic)
	w := &kafka.Writer{
		Addr:         kafka.TCP(p.brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    100,
		BatchTimeout: 10 * time.Millisecond,
		Async:        true,
		RequiredAcks: kafka.RequireOne,

		AllowAutoTopicCreation: true,
	}
	p.writers[topic] = w
	return w
}

// ensureTopic creates the topic if missing so the first async publish is not lost.
func (p *Producer) ensureTopic(topic string) {
	EnsureTopic(p.brokers, topic)
}

// EnsureTopic creates the topic on the cluster if it does not exist (best effort).
func EnsureTopic(brokers []string, topic string) {
	if len(brokers) == 0 {
		return
	}
	conn, err := kafka.Dial("tcp", brokers[0])
	if err != nil {
		log.Printf("kafka ensure topic [%s]: dial: %v", topic, err)
		return
	}
	defer conn.Close()
	controller, err := conn.Controller()
	if err != nil {
		log.Printf("kafka ensure topic [%s]: controller: %v", topic, err)
		return
	}
	cc, err := kafka.Dial("tcp", net.JoinHostPort(controller.Host, strconv.Itoa(controller.Port)))
	if err != nil {
		log.Printf("kafka ensure topic [%s]: controller dial: %v", topic, err)
		return
	}
	defer cc.Close()
	if err := cc.CreateTopics(kafka.TopicConfig{Topic: topic, NumPartitions: 3, ReplicationFactor: 1}); err != nil {
		log.Printf("kafka ensure topic [%s]: %v", topic, err)
	}
}

func (p *Producer) Publish(ctx context.Context, topic string, key string, payload interface{}) error {
	data, err := json.Marshal(&Event{
		Topic:     topic,
		Key:       key,
		Payload:   payload,
		Timestamp: time.Now().UnixMilli(),
	})
	if err != nil {
		return err
	}

	w := p.getWriter(topic)
	err = w.WriteMessages(ctx, kafka.Message{
		Key:   []byte(key),
		Value: data,
	})
	if err != nil {
		log.Printf("kafka publish error [%s]: %v", topic, err)
	}
	return err
}

func (p *Producer) Close() {
	for topic, w := range p.writers {
		if err := w.Close(); err != nil {
			log.Printf("kafka writer close error [%s]: %v", topic, err)
		}
	}
}
