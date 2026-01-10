// Package kafka provides Kafka producer and consumer builders.
package kafka

// Builder is the entry point for Kafka connections.
type Builder struct{}

// NewBuilder creates a new Kafka builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// Producer returns a Kafka producer builder.
func (Builder) Producer() *ProducerBuilder {
	return NewProducerBuilder()
}

// Consumer returns a Kafka consumer builder.
func (Builder) Consumer() *ConsumerBuilder {
	return NewConsumerBuilder()
}
