// Package ctxutil provides context utility functions.
package ctxutil

import (
	"context"
)

// Key is a context key type.
type Key string

// Common context keys.
const (
	UserIDKey     Key = "user_id"
	RequestIDKey  Key = "request_id"
	TraceIDKey    Key = "trace_id"
	SessionIDKey  Key = "session_id"
	TenantIDKey   Key = "tenant_id"
	CorrelationID Key = "correlation_id"
)

// Utils provides context utility functions.
type Utils struct{}

// Set sets a value in the context.
func (Utils) Set(ctx context.Context, key Key, value any) context.Context {
	return context.WithValue(ctx, key, value)
}

// Get gets a value from the context.
func Get[T any](ctx context.Context, key Key) (T, bool) {
	val, ok := ctx.Value(key).(T)
	return val, ok
}

// GetOr gets a value from the context or returns a default.
func GetOr[T any](ctx context.Context, key Key, defaultVal T) T {
	val, ok := ctx.Value(key).(T)
	if !ok {
		return defaultVal
	}
	return val
}

// GetString gets a string value from the context.
func (Utils) GetString(ctx context.Context, key Key) string {
	val, ok := ctx.Value(key).(string)
	if !ok {
		return ""
	}
	return val
}

// GetStringOr gets a string value or returns a default.
func (Utils) GetStringOr(ctx context.Context, key Key, defaultVal string) string {
	val, ok := ctx.Value(key).(string)
	if !ok {
		return defaultVal
	}
	return val
}

// GetInt gets an int value from the context.
func (Utils) GetInt(ctx context.Context, key Key) int {
	val, ok := ctx.Value(key).(int)
	if !ok {
		return 0
	}
	return val
}

// GetIntOr gets an int value or returns a default.
func (Utils) GetIntOr(ctx context.Context, key Key, defaultVal int) int {
	val, ok := ctx.Value(key).(int)
	if !ok {
		return defaultVal
	}
	return val
}

// GetBool gets a bool value from the context.
func (Utils) GetBool(ctx context.Context, key Key) bool {
	val, ok := ctx.Value(key).(bool)
	if !ok {
		return false
	}

	return val
}

// GetBoolOr gets a bool value or returns a default.
func (Utils) GetBoolOr(ctx context.Context, key Key, defaultVal bool) bool {
	val, ok := ctx.Value(key).(bool)
	if !ok {
		return defaultVal
	}
	return val
}

// ============================================================================
// CONVENIENCE METHODS FOR COMMON KEYS
// ============================================================================

// SetUserID sets the user ID in the context.
func (u Utils) SetUserID(ctx context.Context, userID string) context.Context {
	return u.Set(ctx, UserIDKey, userID)
}

// UserID gets the user ID from the context.
func (u Utils) UserID(ctx context.Context) string {
	return u.GetString(ctx, UserIDKey)
}

// SetRequestID sets the request ID in the context.
func (u Utils) SetRequestID(ctx context.Context, requestID string) context.Context {
	return u.Set(ctx, RequestIDKey, requestID)
}

// RequestID gets the request ID from the context.
func (u Utils) RequestID(ctx context.Context) string {
	return u.GetString(ctx, RequestIDKey)
}

// SetTraceID sets the trace ID in the context.
func (u Utils) SetTraceID(ctx context.Context, traceID string) context.Context {
	return u.Set(ctx, TraceIDKey, traceID)
}

// TraceID gets the trace ID from the context.
func (u Utils) TraceID(ctx context.Context) string {
	return u.GetString(ctx, TraceIDKey)
}

// SetSessionID sets the session ID in the context.
func (u Utils) SetSessionID(ctx context.Context, sessionID string) context.Context {
	return u.Set(ctx, SessionIDKey, sessionID)
}

// SessionID gets the session ID from the context.
func (u Utils) SessionID(ctx context.Context) string {
	return u.GetString(ctx, SessionIDKey)
}

// SetTenantID sets the tenant ID in the context.
func (u Utils) SetTenantID(ctx context.Context, tenantID string) context.Context {
	return u.Set(ctx, TenantIDKey, tenantID)
}

// TenantID gets the tenant ID from the context.
func (u Utils) TenantID(ctx context.Context) string {
	return u.GetString(ctx, TenantIDKey)
}

// SetCorrelationID sets the correlation ID in the context.
func (u Utils) SetCorrelationID(ctx context.Context, correlationID string) context.Context {
	return u.Set(ctx, CorrelationID, correlationID)
}

// CorrelationID gets the correlation ID from the context.
func (u Utils) CorrelationID(ctx context.Context) string {
	return u.GetString(ctx, CorrelationID)
}

// ============================================================================
// BATCH OPERATIONS
// ============================================================================

// WithValues sets multiple values in the context.
func (u Utils) WithValues(ctx context.Context, values map[Key]any) context.Context {
	for k, v := range values {
		ctx = u.Set(ctx, k, v)
	}
	return ctx
}

// Clone creates a new context with all values from the original.
// Note: This only copies the values, not deadlines or cancellation.
func (Utils) Clone(ctx context.Context, keys ...Key) context.Context {
	newCtx := context.Background()
	for _, key := range keys {
		if val := ctx.Value(key); val != nil {
			newCtx = context.WithValue(newCtx, key, val)
		}
	}
	return newCtx
}
