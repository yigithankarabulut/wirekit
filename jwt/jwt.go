// Package jwt provides JWT token generation and validation.
package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Builder builds JWT tokens and validates them.
type Builder struct {
	secret     string
	expiration time.Duration
	issuer     string
	claims     map[string]any
}

// NewBuilder creates a new JWT builder with sensible defaults.
func NewBuilder() *Builder {
	return &Builder{
		expiration: 1 * time.Hour,
		issuer:     "wirekit",
		claims:     make(map[string]any),
	}
}

// WithSecret sets the signing secret.
// Required for both generation and validation.
func (b *Builder) WithSecret(secret string) *Builder {
	b.secret = secret
	return b
}

// WithExpiration sets the token expiration duration.
// Default: 1 hour
func (b *Builder) WithExpiration(d time.Duration) *Builder {
	b.expiration = d
	return b
}

// WithIssuer sets the token issuer.
// Default: "wirekit"
func (b *Builder) WithIssuer(issuer string) *Builder {
	b.issuer = issuer
	return b
}

// WithClaims sets additional claims.
func (b *Builder) WithClaims(claims map[string]any) *Builder {
	for k, v := range claims {
		b.claims[k] = v
	}
	return b
}

// WithClaim sets a single claim.
func (b *Builder) WithClaim(key string, value any) *Builder {
	b.claims[key] = value
	return b
}

// Generate generates a new JWT token.
func (b *Builder) Generate(userID string) (string, error) {
	if b.secret == "" {
		return "", errors.New("wirekit: jwt secret is required")
	}

	now := time.Now()

	claims := jwt.MapClaims{
		"sub": userID,
		"iss": b.issuer,
		"iat": now.Unix(),
		"exp": now.Add(b.expiration).Unix(),
	}

	for k, v := range b.claims {
		claims[k] = v
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(b.secret))
}

// GenerateWithSubject is an alias for Generate.
func (b *Builder) GenerateWithSubject(subject string) (string, error) {
	return b.Generate(subject)
}

// Validate validates a JWT token and returns the claims.
func (b *Builder) Validate(tokenString string) (*Claims, error) {
	if b.secret == "" {
		return nil, errors.New("wirekit: jwt secret is required")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("wirekit: unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(b.secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("wirekit: invalid token: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("wirekit: token is not valid")
	}

	mapClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("wirekit: invalid claims type")
	}

	if exp, ok := mapClaims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			return nil, errors.New("wirekit: token has expired")
		}
	}

	return &Claims{claims: mapClaims}, nil
}

// Claims wraps jwt.MapClaims with helper methods.
type Claims struct {
	claims jwt.MapClaims
}

// GetString returns a string claim value.
func (c *Claims) GetString(key string) string {
	if v, ok := c.claims[key].(string); ok {
		return v
	}
	return ""
}

// GetInt returns an int claim value.
func (c *Claims) GetInt(key string) int {
	if v, ok := c.claims[key].(float64); ok {
		return int(v)
	}
	return 0
}

// GetInt64 returns an int64 claim value.
func (c *Claims) GetInt64(key string) int64 {
	if v, ok := c.claims[key].(float64); ok {
		return int64(v)
	}
	return 0
}

// GetFloat64 returns a float64 claim value.
func (c *Claims) GetFloat64(key string) float64 {
	if v, ok := c.claims[key].(float64); ok {
		return v
	}
	return 0
}

// GetBool returns a bool claim value.
func (c *Claims) GetBool(key string) bool {
	if v, ok := c.claims[key].(bool); ok {
		return v
	}
	return false
}

// GetTime returns a time.Time claim value from a Unix timestamp.
func (c *Claims) GetTime(key string) time.Time {
	if v, ok := c.claims[key].(float64); ok {
		return time.Unix(int64(v), 0)
	}
	return time.Time{}
}

// Get returns a raw claim value.
func (c *Claims) Get(key string) any {
	return c.claims[key]
}

// Subject returns the "sub" claim.
func (c *Claims) Subject() string {
	return c.GetString("sub")
}

// Issuer returns the "iss" claim.
func (c *Claims) Issuer() string {
	return c.GetString("iss")
}

// ExpiresAt returns the "exp" claim as time.Time.
func (c *Claims) ExpiresAt() time.Time {
	return c.GetTime("exp")
}

// IssuedAt returns the "iat" claim as time.Time.
func (c *Claims) IssuedAt() time.Time {
	return c.GetTime("iat")
}

// Raw returns the underlying map claims.
func (c *Claims) Raw() jwt.MapClaims {
	return c.claims
}
