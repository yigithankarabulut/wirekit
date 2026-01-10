package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Publisher interface for RabbitMQ publishing operations.
type Publisher interface {
	Publish(ctx context.Context, exchange, routingKey string, body []byte) error
	PublishJSON(ctx context.Context, exchange, routingKey string, body any) error
	Close() error
}

// PublisherBuilder builds a RabbitMQ publisher.
type PublisherBuilder struct {
	url         string
	exchange    string
	mandatory   bool
	immediate   bool
	contentType string
}

// NewPublisherBuilder creates a new publisher builder with sensible defaults.
func NewPublisherBuilder() *PublisherBuilder {
	return &PublisherBuilder{
		mandatory:   false,
		immediate:   false,
		contentType: "application/json",
	}
}

// WithURL sets the RabbitMQ connection URL.
// Required.
func (b *PublisherBuilder) WithURL(url string) *PublisherBuilder {
	b.url = url
	return b
}

// WithExchange sets the default exchange.
// Default: "" (default exchange)
func (b *PublisherBuilder) WithExchange(exchange string) *PublisherBuilder {
	b.exchange = exchange
	return b
}

// WithMandatory sets the mandatory flag.
// Default: false
func (b *PublisherBuilder) WithMandatory(mandatory bool) *PublisherBuilder {
	b.mandatory = mandatory
	return b
}

// WithContentType sets the content type.
// Default: "application/json"
func (b *PublisherBuilder) WithContentType(contentType string) *PublisherBuilder {
	b.contentType = contentType
	return b
}

// Connect creates a new RabbitMQ publisher.
func (b *PublisherBuilder) Connect() (Publisher, error) {
	if b.url == "" {
		return nil, errors.New("wirekit: rabbitmq URL is required")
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

	return &publisher{
		conn:        conn,
		channel:     ch,
		exchange:    b.exchange,
		mandatory:   b.mandatory,
		immediate:   b.immediate,
		contentType: b.contentType,
	}, nil
}

type publisher struct {
	conn        *amqp.Connection
	channel     *amqp.Channel
	exchange    string
	mandatory   bool
	immediate   bool
	contentType string
}

// Publish publishes a message to a RabbitMQ exchange.
func (p *publisher) Publish(ctx context.Context, exchange, routingKey string, body []byte) error {
	if exchange == "" {
		exchange = p.exchange
	}

	return p.channel.PublishWithContext(ctx,
		exchange,
		routingKey,
		p.mandatory,
		p.immediate,
		amqp.Publishing{
			ContentType: p.contentType,
			Body:        body,
		},
	)
}

// PublishJSON publishes a JSON-encoded message to a RabbitMQ exchange.
func (p *publisher) PublishJSON(ctx context.Context, exchange, routingKey string, body any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("wirekit: failed to marshal JSON: %w", err)
	}
	return p.Publish(ctx, exchange, routingKey, data)
}

// Close closes the RabbitMQ connection.
func (p *publisher) Close() error {
	if p.channel != nil {
		if err := p.channel.Close(); err != nil {
			return err
		}
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}
