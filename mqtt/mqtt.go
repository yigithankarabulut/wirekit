// Package mqtt provides MQTT client builder.
package mqtt

import (
	"errors"
	"fmt"
	"time"

	pahomqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	defaultConnectRetryInterval = 5 * time.Second
	defaultKeepAlive            = 30 * time.Second
	defaultPingTimeout          = 10 * time.Second
	defaultDisconnectTimeout    = uint(250)
)

// Client interface for MQTT operations.
type Client interface {
	Connect() error
	Disconnect()
	Publish(topic string, payload any, qos byte, retained bool) error
	Subscribe(topic string, qos byte, handler MessageHandler) error
	Unsubscribe(topics ...string) error
	IsConnected() bool
}

// MessageHandler is a function type for handling incoming MQTT messages.
type MessageHandler func(topic string, payload []byte)

// Builder builds an MQTT client.
type Builder struct {
	broker               string
	clientID             string
	username             string
	password             string
	autoReconnect        bool
	connectRetry         bool
	connectRetryInterval time.Duration
	keepAlive            time.Duration
	pingTimeout          time.Duration
	onConnect            func()
	onConnectionLost     func(error)
	onReconnecting       func()
}

// NewBuilder creates a new MQTT builder with sensible defaults.
func NewBuilder() *Builder {
	return &Builder{
		autoReconnect:        true,
		connectRetry:         true,
		connectRetryInterval: defaultConnectRetryInterval,
		keepAlive:            defaultKeepAlive,
		pingTimeout:          defaultPingTimeout,
	}
}

// WithBroker sets the MQTT broker address.
// Required.
func (b *Builder) WithBroker(broker string) *Builder {
	b.broker = broker
	return b
}

// WithClientID sets the client ID.
// Required.
func (b *Builder) WithClientID(clientID string) *Builder {
	b.clientID = clientID
	return b
}

// WithCredentials sets the username and password.
// Default: no authentication
func (b *Builder) WithCredentials(username, password string) *Builder {
	b.username = username
	b.password = password
	return b
}

// WithAutoReconnect enables/disables auto reconnect.
// Default: true
func (b *Builder) WithAutoReconnect(autoReconnect bool) *Builder {
	b.autoReconnect = autoReconnect
	return b
}

// WithConnectRetryInterval sets the connect retry interval.
// Default: 5 seconds
func (b *Builder) WithConnectRetryInterval(interval time.Duration) *Builder {
	b.connectRetryInterval = interval
	return b
}

// WithKeepAlive sets the keep alive interval.
// Default: 30 seconds
func (b *Builder) WithKeepAlive(keepAlive time.Duration) *Builder {
	b.keepAlive = keepAlive
	return b
}

// WithPingTimeout sets the ping timeout.
// Default: 10 seconds
func (b *Builder) WithPingTimeout(pingTimeout time.Duration) *Builder {
	b.pingTimeout = pingTimeout
	return b
}

// WithOnConnect sets the on connect callback.
func (b *Builder) WithOnConnect(fn func()) *Builder {
	b.onConnect = fn
	return b
}

// WithOnConnectionLost sets the on connection lost callback.
func (b *Builder) WithOnConnectionLost(fn func(error)) *Builder {
	b.onConnectionLost = fn
	return b
}

// WithOnReconnecting sets the on reconnecting callback.
func (b *Builder) WithOnReconnecting(fn func()) *Builder {
	b.onReconnecting = fn
	return b
}

// Build creates a new MQTT client without connecting.
func (b *Builder) Build() (Client, error) {
	if b.broker == "" {
		return nil, errors.New("wirekit: mqtt broker is required")
	}
	if b.clientID == "" {
		return nil, errors.New("wirekit: mqtt clientID is required")
	}

	opts := pahomqtt.NewClientOptions()
	opts.AddBroker(b.broker)
	opts.SetClientID(b.clientID)

	if b.username != "" {
		opts.SetUsername(b.username)
		opts.SetPassword(b.password)
	}

	opts.SetAutoReconnect(b.autoReconnect)
	opts.SetConnectRetry(b.connectRetry)
	opts.SetConnectRetryInterval(b.connectRetryInterval)
	opts.SetKeepAlive(b.keepAlive)
	opts.SetPingTimeout(b.pingTimeout)

	if b.onConnect != nil {
		opts.OnConnect = func(_ pahomqtt.Client) {
			b.onConnect()
		}
	}

	if b.onConnectionLost != nil {
		opts.OnConnectionLost = func(_ pahomqtt.Client, err error) {
			b.onConnectionLost(err)
		}
	}

	if b.onReconnecting != nil {
		opts.OnReconnecting = func(_ pahomqtt.Client, _ *pahomqtt.ClientOptions) {
			b.onReconnecting()
		}
	}

	client := pahomqtt.NewClient(opts)

	return &mqttClient{client: client}, nil
}

// Connect creates and connects an MQTT client.
func (b *Builder) Connect() (Client, error) {
	client, err := b.Build()
	if err != nil {
		return nil, err
	}

	if err := client.Connect(); err != nil {
		return nil, err
	}

	return client, nil
}

type mqttClient struct {
	client pahomqtt.Client
}

// Connect creates and connects an MQTT client.
func (c *mqttClient) Connect() error {
	token := c.client.Connect()
	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("wirekit: mqtt connection failed: %w", token.Error())
	}
	return nil
}

// Disconnect disconnects an MQTT client.
func (c *mqttClient) Disconnect() {
	c.client.Disconnect(defaultDisconnectTimeout)
}

// Publish publishes a message to an MQTT topic.
func (c *mqttClient) Publish(topic string, payload any, qos byte, retained bool) error {
	token := c.client.Publish(topic, qos, retained, payload)
	if !token.Wait() {
		return fmt.Errorf("wirekit: mqtt publish to topic %s timed out", topic)
	}
	return token.Error()
}

// Subscribe subscribes to an MQTT topic.
func (c *mqttClient) Subscribe(topic string, qos byte, handler MessageHandler) error {
	token := c.client.Subscribe(topic, qos, func(_ pahomqtt.Client, msg pahomqtt.Message) {
		handler(msg.Topic(), msg.Payload())
	})

	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("wirekit: mqtt subscribe failed: %w", token.Error())
	}

	return nil
}

// Unsubscribe unsubscribes from an MQTT topic.
func (c *mqttClient) Unsubscribe(topics ...string) error {
	token := c.client.Unsubscribe(topics...)
	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("wirekit: mqtt unsubscribe failed: %w", token.Error())
	}
	return nil
}

// IsConnected checks if an MQTT client is connected.
func (c *mqttClient) IsConnected() bool {
	return c.client.IsConnected()
}
