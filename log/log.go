// Package log provides a Zap-based logging wrapper with context support.
package log

import (
	"context"
	"strings"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	globalLogger     *zap.Logger
	globalLoggerOnce sync.Once
	contextFieldsFn  func(ctx context.Context) []zap.Field
)

// ZapBuilder builds a Zap logger configuration.
type ZapBuilder struct {
	level           zapcore.Level
	outputPaths     []string
	errorPaths      []string
	contextFieldsFn func(ctx context.Context) []zap.Field
	useSampling     bool
	samplingInitial int
	samplingAfter   int
	development     bool
}

// NewZapBuilder creates a new Zap builder with sensible defaults.
func NewZapBuilder() *ZapBuilder {
	return &ZapBuilder{
		level:       zapcore.InfoLevel,
		outputPaths: []string{"stdout"},
		errorPaths:  []string{"stderr"},
		useSampling: false,
		development: false,
	}
}

// WithLevel sets the log level.
// Default: info
func (b *ZapBuilder) WithLevel(level string) *ZapBuilder {
	switch strings.ToLower(level) {
	case "debug":
		b.level = zapcore.DebugLevel
	case "warn", "warning":
		b.level = zapcore.WarnLevel
	case "error":
		b.level = zapcore.ErrorLevel
	case "fatal":
		b.level = zapcore.FatalLevel
	case "panic":
		b.level = zapcore.PanicLevel
	default:
		b.level = zapcore.InfoLevel
	}
	return b
}

// WithOutputPaths sets the output paths.
// Default: ["stdout"]
func (b *ZapBuilder) WithOutputPaths(paths []string) *ZapBuilder {
	b.outputPaths = paths
	return b
}

// WithErrorPaths sets the error output paths.
// Default: ["stderr"]
func (b *ZapBuilder) WithErrorPaths(paths []string) *ZapBuilder {
	b.errorPaths = paths
	return b
}

// WithContextFields sets the context fields extractor function.
func (b *ZapBuilder) WithContextFields(fn func(ctx context.Context) []zap.Field) *ZapBuilder {
	b.contextFieldsFn = fn
	return b
}

// WithSampling enables log sampling.
// Default: disabled
func (b *ZapBuilder) WithSampling(initial, thereafter int) *ZapBuilder {
	b.useSampling = true
	b.samplingInitial = initial
	b.samplingAfter = thereafter
	return b
}

// WithDevelopment enables development mode.
// Default: false
func (b *ZapBuilder) WithDevelopment(dev bool) *ZapBuilder {
	b.development = dev
	return b
}

// Init initializes the global logger.
func (b *ZapBuilder) Init() {
	globalLoggerOnce.Do(func() {
		var cfg zap.Config
		if b.development {
			cfg = zap.NewDevelopmentConfig()
		} else {
			cfg = zap.NewProductionConfig()
		}

		cfg.Level = zap.NewAtomicLevelAt(b.level)
		cfg.OutputPaths = b.outputPaths
		cfg.ErrorOutputPaths = b.errorPaths
		cfg.EncoderConfig.MessageKey = "message"
		cfg.EncoderConfig.CallerKey = "caller"
		cfg.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
		cfg.EncoderConfig.EncodeTime = zapcore.RFC3339TimeEncoder

		if !b.useSampling {
			cfg.Sampling = nil
		} else {
			cfg.Sampling = &zap.SamplingConfig{
				Initial:    b.samplingInitial,
				Thereafter: b.samplingAfter,
			}
		}

		logger, err := cfg.Build(zap.AddCallerSkip(1))
		if err != nil {
			panic("wirekit: failed to initialize logger: " + err.Error())
		}

		globalLogger = logger
		contextFieldsFn = b.contextFieldsFn
	})
}

// Build returns a new logger instance without setting it as global.
func (b *ZapBuilder) Build() (*zap.Logger, error) {
	var cfg zap.Config
	if b.development {
		cfg = zap.NewDevelopmentConfig()
	} else {
		cfg = zap.NewProductionConfig()
	}

	cfg.Level = zap.NewAtomicLevelAt(b.level)
	cfg.OutputPaths = b.outputPaths
	cfg.ErrorOutputPaths = b.errorPaths
	cfg.EncoderConfig.MessageKey = "message"
	cfg.EncoderConfig.CallerKey = "caller"
	cfg.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	cfg.EncoderConfig.EncodeTime = zapcore.RFC3339TimeEncoder

	if !b.useSampling {
		cfg.Sampling = nil
	} else {
		cfg.Sampling = &zap.SamplingConfig{
			Initial:    b.samplingInitial,
			Thereafter: b.samplingAfter,
		}
	}

	return cfg.Build(zap.AddCallerSkip(1))
}

// getLogger returns the global logger, initializing it if necessary.
func getLogger() *zap.Logger {
	// Init() uses sync.Once internally, safe to call multiple times
	NewZapBuilder().Init()
	return globalLogger
}

// getContextFields extracts fields from context.
func getContextFields(ctx context.Context) []zap.Field {
	if ctx != nil && contextFieldsFn != nil {
		return contextFieldsFn(ctx)
	}
	return nil
}

// ============================================================================
// GLOBAL LOGGING FUNCTIONS
// ============================================================================

// Info logs an info message.
func Info(msg string, fields ...zap.Field) {
	getLogger().Info(msg, fields...)
}

// Error logs an error message.
func Error(msg string, fields ...zap.Field) {
	getLogger().Error(msg, fields...)
}

// Warn logs a warning message.
func Warn(msg string, fields ...zap.Field) {
	getLogger().Warn(msg, fields...)
}

// Debug logs a debug message.
func Debug(msg string, fields ...zap.Field) {
	getLogger().Debug(msg, fields...)
}

// Fatal logs a fatal message and exits.
func Fatal(msg string, fields ...zap.Field) {
	getLogger().Fatal(msg, fields...)
}

// Panic logs a panic message and panics.
func Panic(msg string, fields ...zap.Field) {
	getLogger().Panic(msg, fields...)
}

// ============================================================================
// CONTEXT-AWARE LOGGING FUNCTIONS
// ============================================================================

// InfoCtx logs an info message with context fields.
func InfoCtx(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(getContextFields(ctx), fields...)
	getLogger().Info(msg, allFields...)
}

// ErrorCtx logs an error message with context fields.
func ErrorCtx(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(getContextFields(ctx), fields...)
	getLogger().Error(msg, allFields...)
}

// WarnCtx logs a warning message with context fields.
func WarnCtx(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(getContextFields(ctx), fields...)
	getLogger().Warn(msg, allFields...)
}

// DebugCtx logs a debug message with context fields.
func DebugCtx(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(getContextFields(ctx), fields...)
	getLogger().Debug(msg, allFields...)
}

// FatalCtx logs a fatal message with context fields and exits.
func FatalCtx(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(getContextFields(ctx), fields...)
	getLogger().Fatal(msg, allFields...)
}

// PanicCtx logs a panic message with context fields and panics.
func PanicCtx(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(getContextFields(ctx), fields...)
	getLogger().Panic(msg, allFields...)
}

// ============================================================================
// UTILITY FUNCTIONS
// ============================================================================

// Sync flushes any buffered log entries.
func Sync() error {
	return getLogger().Sync()
}

// Logger returns the underlying zap.Logger.
func Logger() *zap.Logger {
	return getLogger()
}
