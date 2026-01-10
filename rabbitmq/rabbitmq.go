// Package rabbitmq provides RabbitMQ publisher and subscriber builders.
package rabbitmq

// Builder is the entry point for RabbitMQ connections.
type Builder struct{}

// NewBuilder creates a new RabbitMQ builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// Publisher returns a RabbitMQ publisher builder.
func (Builder) Publisher() *PublisherBuilder {
	return NewPublisherBuilder()
}

// Subscriber returns a RabbitMQ subscriber builder.
func (Builder) Subscriber() *SubscriberBuilder {
	return NewSubscriberBuilder()
}
