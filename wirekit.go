// Package wirekit provides a unified interface for common Go infrastructure components.
// It follows the "Convention over Configuration" paradigm with sensible defaults.
//
// Example usage:
//
//	// Logging
//	wirekit.Log(wirekit.Zap).WithLevel("debug").Init()
//	wirekit.Info("server started")
//
//	// Database
//	db, err := wirekit.Postgres().GORM().WithDSN("...").Connect()
//
//	// Cache
//	redis, err := wirekit.Redis().Client().WithAddr("localhost:6379").Connect(ctx)
package wirekit

import (
	"github.com/yigithankarabulut/wirekit/conv"
	"github.com/yigithankarabulut/wirekit/crypt"
	"github.com/yigithankarabulut/wirekit/ctxutil"
	"github.com/yigithankarabulut/wirekit/email"
	"github.com/yigithankarabulut/wirekit/httpx"
	"github.com/yigithankarabulut/wirekit/jwt"
	"github.com/yigithankarabulut/wirekit/kafka"
	"github.com/yigithankarabulut/wirekit/log"
	"github.com/yigithankarabulut/wirekit/mongo"
	"github.com/yigithankarabulut/wirekit/mongox"
	"github.com/yigithankarabulut/wirekit/mqtt"
	"github.com/yigithankarabulut/wirekit/postgres"
	"github.com/yigithankarabulut/wirekit/rabbitmq"
	"github.com/yigithankarabulut/wirekit/ratelimit"
	"github.com/yigithankarabulut/wirekit/redis"
	"github.com/yigithankarabulut/wirekit/response"
	"github.com/yigithankarabulut/wirekit/retry"
	"github.com/yigithankarabulut/wirekit/str"
	"github.com/yigithankarabulut/wirekit/timex"
	"github.com/yigithankarabulut/wirekit/validation"
)

// ============================================================================
// LOG PROVIDERS
// ============================================================================

// LogProvider represents the logging implementation to use.
type LogProvider int

const (
	// Zap uses uber-go/zap for logging.
	Zap LogProvider = iota
)

// Log returns a new log builder for the specified provider.
func Log(provider LogProvider) *log.ZapBuilder {
	switch provider {
	case Zap:
		return log.NewZapBuilder()
	default:
		return log.NewZapBuilder()
	}
}

// Log functions - delegates to global logger
var (
	Info     = log.Info
	Error    = log.Error
	Warn     = log.Warn
	Debug    = log.Debug
	Fatal    = log.Fatal
	Panic    = log.Panic
	InfoCtx  = log.InfoCtx
	ErrorCtx = log.ErrorCtx
	WarnCtx  = log.WarnCtx
	DebugCtx = log.DebugCtx
	FatalCtx = log.FatalCtx
	PanicCtx = log.PanicCtx
	Logger   = log.Logger
	Sync     = log.Sync
)

// ============================================================================
// DATABASE BUILDERS
// ============================================================================

// Postgres returns a new PostgreSQL builder.
func Postgres() *postgres.Builder {
	return postgres.NewBuilder()
}

// Mongo returns a new MongoDB builder.
func Mongo() *mongo.Builder {
	return mongo.NewBuilder()
}

// ============================================================================
// CACHE/REDIS BUILDER
// ============================================================================

// Redis returns a new Redis builder.
func Redis() *redis.Builder {
	return redis.NewBuilder()
}

// ============================================================================
// MESSAGE BROKER BUILDERS
// ============================================================================

// Kafka returns a new Kafka builder.
func Kafka() *kafka.Builder {
	return kafka.NewBuilder()
}

// RabbitMQ returns a new RabbitMQ builder.
func RabbitMQ() *rabbitmq.Builder {
	return rabbitmq.NewBuilder()
}

// MQTT returns a new MQTT builder.
func MQTT() *mqtt.Builder {
	return mqtt.NewBuilder()
}

// ============================================================================
// JWT BUILDER
// ============================================================================

// JWT returns a new JWT builder.
func JWT() *jwt.Builder {
	return jwt.NewBuilder()
}

// ============================================================================
// HTTP CLIENT BUILDER
// ============================================================================

// HTTP returns a new HTTP client builder.
func HTTP() *httpx.Builder {
	return httpx.NewBuilder()
}

// ============================================================================
// RETRY BUILDER
// ============================================================================

// Retry returns a new retry builder.
func Retry() *retry.Builder {
	return retry.NewBuilder()
}

// ============================================================================
// RATE LIMIT BUILDER
// ============================================================================

// RateLimit returns a new rate limit builder.
func RateLimit() *ratelimit.Builder {
	return ratelimit.NewBuilder()
}

// ============================================================================
// VALIDATOR PROVIDERS
// ============================================================================

// ValidatorProvider represents the HTTP framework for validation.
type ValidatorProvider int

const (
	// Echo uses labstack/echo validator.
	Echo ValidatorProvider = iota
)

// Validator returns a new validator for the specified provider.
func Validator(provider ValidatorProvider) *validation.EchoBuilder {
	switch provider {
	case Echo:
		return validation.NewEchoBuilder()
	default:
		return validation.NewEchoBuilder()
	}
}

// ============================================================================
// UTILITY PACKAGES - Direct Access
// ============================================================================

// Str provides string utility functions.
var Str = str.Utils{}

// Crypto provides cryptography and password utility functions.
var Crypto = crypt.Utils{}

// Conv provides type conversion utility functions.
var Conv = conv.Utils{}

// Response provides API response presenter functions.
var Response = response.Utils{}

// Time provides time utility functions.
var Time = timex.Utils{}

// Ctx provides context utility functions.
var Ctx = ctxutil.Utils{}

// MongoX provides MongoDB helper functions.
var MongoX = mongox.Utils{}

// Email provides email utility functions.
var Email = email.Utils{}
