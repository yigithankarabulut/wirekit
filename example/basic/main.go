// Package main demonstrates basic wirekit usage.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/yigithankarabulut/wirekit"
	"go.uber.org/zap"
)

// LoggingExample demonstrates logging functionality.
func LoggingExample() {
	// Initialize logger with custom configuration
	wirekit.Log(wirekit.Zap).
		WithLevel("debug").
		WithDevelopment(true).
		Init()

	wirekit.Info("application started", zap.String("version", "1.0.0"))
	wirekit.Debug("debug message", zap.Int("count", 42))

	// Context-aware logging
	ctx := wirekit.Ctx.SetRequestID(context.Background(), "req-123")
	ctx = wirekit.Ctx.SetUserID(ctx, "user-456")
	wirekit.InfoCtx(ctx, "processing request")
}

// StringUtilsExample demonstrates string utilities.
func StringUtilsExample() {
	fmt.Println("\n--- String Utilities ---")

	// Slugify
	slug := wirekit.Str.Slugify("Hello World! Türkçe Karakterler")
	fmt.Println("Slug:", slug) // hello-world-turkce-karakterler

	// Random strings
	randomHex := wirekit.Str.RandomString(16)
	randomAlpha := wirekit.Str.RandomAlphanumeric(12)
	fmt.Println("Random Hex:", randomHex)
	fmt.Println("Random Alpha:", randomAlpha)

	// Case conversions
	snake := wirekit.Str.CamelToSnake("UserAccountSettings")
	camel := wirekit.Str.SnakeToCamel("user_account_settings")
	fmt.Println("Snake:", snake) // user_account_settings
	fmt.Println("Camel:", camel) // userAccountSettings

	// Masking
	masked := wirekit.Str.Mask("1234567890", 2, 2)
	fmt.Println("Masked:", masked) // 12******90
}

// CryptoUtilsExample demonstrates crypto utilities.
func CryptoUtilsExample() {
	fmt.Println("\n--- Crypto Utilities ---")

	// Password hashing
	hash, err := wirekit.Crypto.HashPassword("mySecretPassword123!")
	if err != nil {
		wirekit.Error("failed to hash password", zap.Error(err))
		return
	}
	fmt.Println("Password Hash:", hash)

	isValid := wirekit.Crypto.CheckPassword("mySecretPassword123!", hash)
	fmt.Println("Password Valid:", isValid)

	// Encryption/Decryption
	encrypted, err := wirekit.Crypto.Encrypt("sensitive data", "my-secret-key")
	if err != nil {
		wirekit.Error("failed to encrypt", zap.Error(err))
		return
	}

	decrypted, err := wirekit.Crypto.Decrypt(encrypted, "my-secret-key")
	if err != nil {
		wirekit.Error("failed to decrypt", zap.Error(err))
		return
	}
	fmt.Println("Decrypted:", decrypted)

	// UUID generation
	uuid := wirekit.Crypto.UUID()
	fmt.Println("UUID:", uuid)

	// Hashing
	sha256Hash := wirekit.Crypto.SHA256("hello world")
	fmt.Println("SHA256:", sha256Hash)
}

// TimeUtilsExample demonstrates time utilities.
func TimeUtilsExample() {
	fmt.Println("\n--- Time Utilities ---")

	now := wirekit.Time.Now()
	fmt.Println("Now (UTC):", now)

	startOfDay := wirekit.Time.StartOfDay(now)
	endOfDay := wirekit.Time.EndOfDay(now)
	fmt.Println("Start of Day:", startOfDay)
	fmt.Println("End of Day:", endOfDay)

	// Business days
	nextBusinessDay := wirekit.Time.AddBusinessDays(now, 5)
	fmt.Println("5 Business Days Later:", nextBusinessDay)

	// Human readable durations
	duration := 3*time.Hour + 30*time.Minute
	fmt.Println("Duration:", wirekit.Time.HumanDuration(duration))
}

// ConversionUtilsExample demonstrates conversion utilities.
func ConversionUtilsExample() {
	fmt.Println("\n--- Conversion Utilities ---")

	// String to int with default
	num := wirekit.Conv.ToIntOr("invalid", 42)
	fmt.Println("Number:", num) // 42

	// Struct to JSON
	user := map[string]any{"name": "John", "age": 30}
	jsonStr, err := wirekit.Conv.ToJSONPretty(user)
	if err != nil {
		wirekit.Error("failed to convert to JSON", zap.Error(err))
		return
	}
	fmt.Println("JSON:", jsonStr)
}

// EmailUtilsExample demonstrates email utilities.
func EmailUtilsExample() {
	fmt.Println("\n--- Email Utilities ---")

	email := "john.doe@example.com"
	fmt.Println("Email Valid:", wirekit.Email.IsValid(email))
	fmt.Println("Email Domain:", wirekit.Email.Domain(email))
	fmt.Println("Email Masked:", wirekit.Email.Mask(email))
	fmt.Println("Is Corporate:", wirekit.Email.IsCorporate(email))
}

// ContextUtilsExample demonstrates context utilities.
func ContextUtilsExample() {
	fmt.Println("\n--- Context Utilities ---")

	ctx := context.Background()
	ctx = wirekit.Ctx.SetUserID(ctx, "user-123")
	ctx = wirekit.Ctx.SetRequestID(ctx, "req-456")
	ctx = wirekit.Ctx.SetTraceID(ctx, "trace-789")

	fmt.Println("User ID:", wirekit.Ctx.UserID(ctx))
	fmt.Println("Request ID:", wirekit.Ctx.RequestID(ctx))
	fmt.Println("Trace ID:", wirekit.Ctx.TraceID(ctx))
}

func main() {
	LoggingExample()
	StringUtilsExample()
	CryptoUtilsExample()
	TimeUtilsExample()
	ConversionUtilsExample()
	EmailUtilsExample()
	ContextUtilsExample()

	wirekit.Info("example completed successfully")
}
