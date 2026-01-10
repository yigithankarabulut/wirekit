// Package crypt provides cryptography and password utility functions.
package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	maxKeyLength int = 32
)

// Utils provides cryptography utility functions.
type Utils struct{}

// HashPassword hashes a password using bcrypt.
func (Utils) HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// CheckPassword compares a password with a bcrypt hash.
func (Utils) CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// IsStrongPassword checks if a password meets strength requirements.
func (Utils) IsStrongPassword(password string) bool {
	var hasMinLen, hasUpper, hasLower, hasNumber, hasSpecial bool
	const minPasswordLength = 8
	const specialChars = "!@#$%^&*()-_=+[]{}|;:'\",.<>?/`~"

	if len(password) >= minPasswordLength {
		hasMinLen = true
	}

	for _, char := range password {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= '0' && char <= '9':
			hasNumber = true
		case containsRune(specialChars, char):
			hasSpecial = true
		}
	}

	return hasMinLen && hasUpper && hasLower && hasNumber && hasSpecial
}

func containsRune(s string, r rune) bool {
	for _, char := range s {
		if char == r {
			return true
		}
	}
	return false
}

// SHA256 computes the SHA256 hash of data.
func (Utils) SHA256(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// MD5 computes the MD5 hash of data.
func (Utils) MD5(data string) string {
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

// HMAC computes the HMAC-SHA256 of data.
func (Utils) HMAC(data, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	_, _ = h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

// Encrypt encrypts plaintext using AES-GCM.
func (Utils) Encrypt(plaintext, key string) (string, error) {
	// Key must be 16, 24, or 32 bytes for AES-128, AES-192, AES-256
	keyBytes := deriveKey(key, maxKeyLength)

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts ciphertext encrypted with Encrypt.
func (Utils) Decrypt(ciphertext, key string) (string, error) {
	keyBytes := deriveKey(key, maxKeyLength)

	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("wirekit: ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// deriveKey derives a fixed-length key from a password.
func deriveKey(password string, length int) []byte {
	hash := sha256.Sum256([]byte(password))
	return hash[:length]
}

// GenerateKey generates a random key of the specified length.
func (Utils) GenerateKey(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// UUID generates a new UUID v4.
func (Utils) UUID() string {
	return uuid.New().String()
}

// RandomBytes generates random bytes.
func (Utils) RandomBytes(length int) ([]byte, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return nil, err
	}
	return bytes, nil
}

// Base64Encode encodes data to base64.
func (Utils) Base64Encode(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// Base64Decode decodes base64 data.
func (Utils) Base64Decode(data string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(data)
}

// Base64URLEncode encodes data to URL-safe base64.
func (Utils) Base64URLEncode(data []byte) string {
	return base64.URLEncoding.EncodeToString(data)
}

// Base64URLDecode decodes URL-safe base64 data.
func (Utils) Base64URLDecode(data string) ([]byte, error) {
	return base64.URLEncoding.DecodeString(data)
}
