// Package main demonstrates JWT token usage.
package main

import (
	"fmt"
	"time"

	"github.com/yigithankarabulut/wirekit"
	"go.uber.org/zap"
)

const jwtSecret = "your-256-bit-secret-key-here!!"

// BasicTokenGeneration demonstrates basic JWT generation.
func BasicTokenGeneration() {
	fmt.Println("\n--- Basic Token Generation ---")

	jwtBuilder := wirekit.JWT().
		WithSecret(jwtSecret).
		WithExpiration(24 * time.Hour).
		WithIssuer("my-app")

	token, err := jwtBuilder.Generate("user-123")
	if err != nil {
		wirekit.Error("failed to generate token", zap.Error(err))
		return
	}
	fmt.Println("Token:", token)
}

// TokenWithCustomClaims demonstrates JWT with custom claims.
func TokenWithCustomClaims() string {
	fmt.Println("\n--- Token With Custom Claims ---")

	token, err := wirekit.JWT().
		WithSecret(jwtSecret).
		WithExpiration(1*time.Hour).
		WithIssuer("my-app").
		WithClaim("role", "admin").
		WithClaim("email", "user@example.com").
		WithClaims(map[string]any{
			"permissions": []string{"read", "write", "delete"},
			"department":  "engineering",
		}).
		Generate("user-456")
	if err != nil {
		wirekit.Error("failed to generate token with claims", zap.Error(err))
		return ""
	}
	fmt.Println("Token with claims:", token[:50]+"...")
	return token
}

// TokenValidation demonstrates JWT validation.
func TokenValidation(tokenToValidate string) {
	fmt.Println("\n--- Token Validation ---")

	if tokenToValidate == "" {
		wirekit.Error("no token to validate")
		return
	}

	validator := wirekit.JWT().WithSecret(jwtSecret)

	claims, err := validator.Validate(tokenToValidate)
	if err != nil {
		wirekit.Error("token validation failed", zap.Error(err))
		return
	}

	// Access standard claims
	fmt.Println("Subject:", claims.Subject())
	fmt.Println("Issuer:", claims.Issuer())
	fmt.Println("Expires At:", claims.ExpiresAt())
	fmt.Println("Issued At:", claims.IssuedAt())

	// Access custom claims
	fmt.Println("Role:", claims.GetString("role"))
	fmt.Println("Email:", claims.GetString("email"))
	fmt.Println("Department:", claims.GetString("department"))

	// Get raw claims map
	rawClaims := claims.Raw()
	fmt.Printf("Raw Claims: %+v\n", rawClaims)
}

// AccessAndRefreshTokens demonstrates short/long lived tokens.
func AccessAndRefreshTokens() {
	fmt.Println("\n--- Access and Refresh Tokens ---")

	shortLivedToken, err := wirekit.JWT().
		WithSecret(jwtSecret).
		WithExpiration(15*time.Minute). // Short-lived access token
		WithClaim("type", "access").
		Generate("user-789")
	if err != nil {
		wirekit.Error("failed to generate access token", zap.Error(err))
		return
	}

	refreshToken, err := wirekit.JWT().
		WithSecret(jwtSecret).
		WithExpiration(7*24*time.Hour). // Long-lived refresh token
		WithClaim("type", "refresh").
		Generate("user-789")
	if err != nil {
		wirekit.Error("failed to generate refresh token", zap.Error(err))
		return
	}

	fmt.Println("Access Token:", shortLivedToken[:50]+"...")
	fmt.Println("Refresh Token:", refreshToken[:50]+"...")
}

func main() {
	wirekit.Log(wirekit.Zap).WithLevel("info").Init()

	BasicTokenGeneration()
	token := TokenWithCustomClaims()
	TokenValidation(token)
	AccessAndRefreshTokens()

	wirekit.Info("JWT example completed")
}
