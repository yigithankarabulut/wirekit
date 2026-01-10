package rabbitmq

import (
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Subscriber interface for RabbitMQ subscribing operations.
type Subscriber interface {
	Consume() (<-chan amqp.Delivery, error)
	Ack(delivery amqp.Delivery, multiple bool) error
	Nack(delivery amqp.Delivery, multiple, requeue bool) error
	Close() error
}

// SubscriberBuilder builds a RabbitMQ subscriber.
type SubscriberBuilder struct {
	url       string
	queue     string
	consumer  string
	autoAck   bool
	exclusive bool
	noLocal   bool
	noWait    bool
	prefetch  int
}

// NewSubscriberBuilder creates a new subscriber builder with sensible defaults.
func NewSubscriberBuilder() *SubscriberBuilder {
	return &SubscriberBuilder{
		consumer:  "",
		autoAck:   false,
		exclusive: false,
		noLocal:   false,
		noWait:    false,
		prefetch:  10,
	}
}

// WithURL sets the RabbitMQ connection URL.
// Required.
func (b *SubscriberBuilder) WithURL(url string) *SubscriberBuilder {
	b.url = url
	return b
}

// WithQueue sets the queue to consume from.
// Required.
func (b *SubscriberBuilder) WithQueue(queue string) *SubscriberBuilder {
	b.queue = queue
	return b
}

// WithConsumer sets the consumer tag.
// Default: "" (auto-generated)
func (b *SubscriberBuilder) WithConsumer(consumer string) *SubscriberBuilder {
	b.consumer = consumer
	return b
}

// WithAutoAck sets the auto-ack flag.
// Default: false
func (b *SubscriberBuilder) WithAutoAck(autoAck bool) *SubscriberBuilder {
	b.autoAck = autoAck
	return b
}

// WithExclusive sets the exclusive flag.
// Default: false
func (b *SubscriberBuilder) WithExclusive(exclusive bool) *SubscriberBuilder {
	b.exclusive = exclusive
	return b
}

// WithPrefetch sets the prefetch count.
// Default: 10
func (b *SubscriberBuilder) WithPrefetch(prefetch int) *SubscriberBuilder {
	b.prefetch = prefetch
	return b
}

// Connect creates a new RabbitMQ subscriber.
func (b *SubscriberBuilder) Connect() (Subscriber, error) {
	if b.url == "" {
		return nil, errors.New("wirekit: rabbitmq URL is required")
	}
	if b.queue == "" {
		return nil, errors.New("wirekit: rabbitmq queue is required")
	}

	conn, err := amqp.Dial(b.url)
	if err != nil {
		return nil, fmt.Errorf("wirekit: rabbitmq connection failed: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		if err := conn.Close(); err != nil {
			return nil, fmt.Errorf("wirekit: failed to close connection: %w", err)
		}
		return nil, fmt.Errorf("wirekit: failed to open channel: %w", err)
	}

	if err := ch.Qos(b.prefetch, 0, false); err != nil {
		if err := ch.Close(); err != nil {
			return nil, fmt.Errorf("wirekit: failed to close channel: %w", err)
		}
		if err := conn.Close(); err != nil {
			return nil, fmt.Errorf("wirekit: failed to close connection: %w", err)
		}
		return nil, fmt.Errorf("wirekit: failed to set QoS: %w", err)
	}

	return &subscriber{
		conn:      conn,
		channel:   ch,
		queue:     b.queue,
		consumer:  b.consumer,
		autoAck:   b.autoAck,
		exclusive: b.exclusive,
		noLocal:   b.noLocal,
		noWait:    b.noWait,
	}, nil
}

type subscriber struct {
	conn      *amqp.Connection
	channel   *amqp.Channel
	queue     string
	consumer  string
	autoAck   bool
	exclusive bool
	noLocal   bool
	noWait    bool
}

// Consume starts consuming messages from the queue.
func (s *subscriber) Consume() (<-chan amqp.Delivery, error) {
	msgs, err := s.channel.Consume(
		s.queue,
		s.consumer,
		s.autoAck,
		s.exclusive,
		s.noLocal,
		s.noWait,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("wirekit: failed to consume: %w", err)
	}
	return msgs, nil
}

// Ack acknowledges a message.
func (subscriber) Ack(delivery amqp.Delivery, multiple bool) error {
	return delivery.Ack(multiple)
}

// Nack negatively acknowledges a message.
func (subscriber) Nack(delivery amqp.Delivery, multiple, requeue bool) error {
	return delivery.Nack(multiple, requeue)
}

// Close closes the RabbitMQ connection.
func (s *subscriber) Close() error {
	if s.channel != nil {
		if err := s.channel.Close(); err != nil {
			return err
		}
	}
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}
