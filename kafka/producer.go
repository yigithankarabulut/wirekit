package kafka

import (
	"context"
	"errors"
	"time"

	"github.com/segmentio/kafka-go"
)

// Producer interface for Kafka producer operations.
type Producer interface {
	Write(ctx context.Context, key, value []byte) error
	WriteMessages(ctx context.Context, messages ...kafka.Message) error
	Close() error
}

// ProducerBuilder builds a Kafka producer.
type ProducerBuilder struct {
	brokers      []string
	topic        string
	batchSize    int
	batchTimeout time.Duration
	async        bool
}

// NewProducerBuilder creates a new producer builder with sensible defaults.
func NewProducerBuilder() *ProducerBuilder {
	return &ProducerBuilder{
		batchSize:    100,
		batchTimeout: 1 * time.Second,
		async:        false,
	}
}

// WithBrokers sets the Kafka broker addresses.
// Required.
func (b *ProducerBuilder) WithBrokers(brokers []string) *ProducerBuilder {
	b.brokers = brokers
	return b
}

// WithTopic sets the target topic.
// Required.
func (b *ProducerBuilder) WithTopic(topic string) *ProducerBuilder {
	b.topic = topic
	return b
}

// WithBatchSize sets the batch size.
// Default: 100
func (b *ProducerBuilder) WithBatchSize(size int) *ProducerBuilder {
	b.batchSize = size
	return b
}

// WithBatchTimeout sets the batch timeout.
// Default: 1 second
func (b *ProducerBuilder) WithBatchTimeout(timeout time.Duration) *ProducerBuilder {
	b.batchTimeout = timeout
	return b
}

// WithAsync enables async writes.
// Default: false
func (b *ProducerBuilder) WithAsync(async bool) *ProducerBuilder {
	b.async = async
	return b
}

// Connect creates a new Kafka producer.
func (b *ProducerBuilder) Connect() (Producer, error) {
	if len(b.brokers) == 0 {
		return nil, errors.New("wirekit: kafka brokers are required")
	}
	if b.topic == "" {
		return nil, errors.New("wirekit: kafka topic is required")
	}

	writer := &kafka.Writer{
		Addr:         kafka.TCP(b.brokers...),
		Topic:        b.topic,
		BatchSize:    b.batchSize,
		BatchTimeout: b.batchTimeout,
		Async:        b.async,
		Balancer:     &kafka.LeastBytes{},
	}

	return &producer{writer: writer}, nil
}

type producer struct {
	writer *kafka.Writer
}

// Write writes a message to the Kafka topic.
func (p *producer) Write(ctx context.Context, key, value []byte) error {
	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: value,
	})
}

// WriteMessages writes multiple messages to the Kafka topic.
func (p *producer) WriteMessages(ctx context.Context, messages ...kafka.Message) error {
	return p.writer.WriteMessages(ctx, messages...)
}

// Close closes the Kafka producer.
func (p *producer) Close() error {
	if p.writer != nil {
		return p.writer.Close()
	}
	return nil
}

// NewMessage creates a new basic Kafka message.
func NewMessage(key, value []byte) kafka.Message {
	return kafka.Message{Key: key, Value: value}
}

// NewMessageWithHeaders creates a new Kafka message with headers.
func NewMessageWithHeaders(key, value []byte, headers map[string]string) kafka.Message {
	msg := kafka.Message{Key: key, Value: value}
	for k, v := range headers {
		msg.Headers = append(msg.Headers, kafka.Header{Key: k, Value: []byte(v)})
	}
	return msg
}
