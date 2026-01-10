package kafka

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

const (
	defaultMinBytes       = 10e3 // 10KB
	defaultMaxBytes       = 10e6 // 10MB
	defaultMaxWait        = 1 * time.Second
	defaultCommitInterval = 1 * time.Second
)

// Consumer interface for Kafka consumer operations.
type Consumer interface {
	Read(ctx context.Context) (kafka.Message, error)
	FetchMessage(ctx context.Context) (kafka.Message, error)
	CommitMessages(ctx context.Context, messages ...kafka.Message) error
	Close() error
}

// ConsumerBuilder builds a Kafka consumer.
type ConsumerBuilder struct {
	brokers        []string
	topic          string
	groupID        string
	partition      int
	minBytes       int
	maxBytes       int
	maxWait        time.Duration
	startOffset    int64
	commitInterval time.Duration
}

// NewConsumerBuilder creates a new consumer builder with sensible defaults.
func NewConsumerBuilder() *ConsumerBuilder {
	return &ConsumerBuilder{
		partition:      0,
		minBytes:       defaultMinBytes,
		maxBytes:       defaultMaxBytes,
		maxWait:        defaultMaxWait,
		startOffset:    kafka.LastOffset,
		commitInterval: defaultCommitInterval,
	}
}

// WithBrokers sets the Kafka broker addresses.
// Required.
func (b *ConsumerBuilder) WithBrokers(brokers []string) *ConsumerBuilder {
	b.brokers = brokers
	return b
}

// WithTopic sets the topic to consume.
// Required.
func (b *ConsumerBuilder) WithTopic(topic string) *ConsumerBuilder {
	b.topic = topic
	return b
}

// WithGroupID sets the consumer group ID.
// Required for consumer groups.
func (b *ConsumerBuilder) WithGroupID(groupID string) *ConsumerBuilder {
	b.groupID = groupID
	return b
}

// WithPartition sets the partition to consume.
// Default: 0
func (b *ConsumerBuilder) WithPartition(partition int) *ConsumerBuilder {
	b.partition = partition
	return b
}

// WithMinBytes sets the minimum bytes to fetch.
// Default: 10KB
func (b *ConsumerBuilder) WithMinBytes(minBytes int) *ConsumerBuilder {
	b.minBytes = minBytes
	return b
}

// WithMaxBytes sets the maximum bytes to fetch.
// Default: 10MB
func (b *ConsumerBuilder) WithMaxBytes(maxBytes int) *ConsumerBuilder {
	b.maxBytes = maxBytes
	return b
}

// WithMaxWait sets the maximum wait time for messages.
// Default: 1 second
func (b *ConsumerBuilder) WithMaxWait(maxWait time.Duration) *ConsumerBuilder {
	b.maxWait = maxWait
	return b
}

// WithStartOffset sets the start offset.
// Default: LastOffset
func (b *ConsumerBuilder) WithStartOffset(offset int64) *ConsumerBuilder {
	b.startOffset = offset
	return b
}

// WithCommitInterval sets the commit interval.
// Default: 1 second
func (b *ConsumerBuilder) WithCommitInterval(interval time.Duration) *ConsumerBuilder {
	b.commitInterval = interval
	return b
}

// Connect creates a new Kafka consumer.
func (b *ConsumerBuilder) Connect(ctx context.Context) (Consumer, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		if len(b.brokers) == 0 {
			return nil, errors.New("wirekit: kafka brokers are required")
		}
		if b.topic == "" {
			return nil, errors.New("wirekit: kafka topic is required")
		}

		config := kafka.ReaderConfig{
			Brokers:        b.brokers,
			Topic:          b.topic,
			Partition:      b.partition,
			MinBytes:       b.minBytes,
			MaxBytes:       b.maxBytes,
			MaxWait:        b.maxWait,
			StartOffset:    b.startOffset,
			CommitInterval: b.commitInterval,
		}

		if b.groupID != "" {
			config.GroupID = b.groupID
		}

		reader := kafka.NewReader(config)

		return &consumer{reader: reader}, nil
	}
}

type consumer struct {
	reader *kafka.Reader
}

func (c *consumer) Read(ctx context.Context) (kafka.Message, error) {
	msg, err := c.reader.ReadMessage(ctx)
	if err != nil {
		return kafka.Message{}, fmt.Errorf("wirekit: failed to read message: %w", err)
	}
	return msg, nil
}

// FetchMessage fetches a message from the Kafka topic.
func (c *consumer) FetchMessage(ctx context.Context) (kafka.Message, error) {
	msg, err := c.reader.FetchMessage(ctx)
	if err != nil {
		return kafka.Message{}, fmt.Errorf("wirekit: failed to fetch message: %w", err)
	}
	return msg, nil
}

// CommitMessages commits messages to the Kafka topic.
func (c *consumer) CommitMessages(ctx context.Context, messages ...kafka.Message) error {
	return c.reader.CommitMessages(ctx, messages...)
}

// Close closes the Kafka consumer.
func (c *consumer) Close() error {
	if c.reader != nil {
		return c.reader.Close()
	}
	return nil
}
