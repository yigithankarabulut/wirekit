// Package str provides string utility functions.
package str

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Utils provides string utility functions.
type Utils struct{}

// Slugify converts a string to a URL-friendly slug.
func (Utils) Slugify(input string) string {
	// Turkish character replacements
	replacer := strings.NewReplacer(
		"ç", "c", "ğ", "g", "ı", "i", "ö", "o", "ş", "s", "ü", "u",
		"Ç", "c", "Ğ", "g", "İ", "i", "Ö", "o", "Ş", "s", "Ü", "u",
	)
	slug := replacer.Replace(strings.ToLower(input))

	// Replace non-word characters with hyphens
	slug = regexp.MustCompile(`[^\w]+`).ReplaceAllString(slug, "-")

	// Trim hyphens from start and end
	slug = strings.Trim(slug, "-")

	// Replace multiple hyphens with single hyphen
	slug = regexp.MustCompile(`-+`).ReplaceAllString(slug, "-")

	return slug
}

// ToUintArray converts a string slice to a uint slice.
func (Utils) ToUintArray(arr []string) []uint {
	result := make([]uint, 0, len(arr))
	for _, item := range arr {
		num, err := strconv.ParseUint(item, 10, 64)
		if err != nil {
			continue
		}
		result = append(result, uint(num))
	}
	return result
}

// ExtractKeys extracts keys from a map.
func (Utils) ExtractKeys(m map[string]struct{}) []string {
	result := make([]string, 0, len(m))
	for k := range m {
		result = append(result, k)
	}
	return result
}

// Truncate truncates a string to the specified length with ellipsis.
// The result will be at most maxLen characters (including ellipsis).
func (Utils) Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	const ellipsisLength = 3
	if maxLen <= ellipsisLength {
		// For very short maxLen, just truncate without ellipsis
		if maxLen <= 0 {
			return ""
		}
		return s[:maxLen]
	}
	return s[:maxLen-ellipsisLength] + "..."
}

// PadLeft pads a string on the left with the specified character.
func (Utils) PadLeft(s string, length int, pad rune) string {
	if len(s) >= length {
		return s
	}
	return strings.Repeat(string(pad), length-len(s)) + s
}

// PadRight pads a string on the right with the specified character.
func (Utils) PadRight(s string, length int, pad rune) string {
	if len(s) >= length {
		return s
	}
	return s + strings.Repeat(string(pad), length-len(s))
}

// Reverse reverses a string.
func (Utils) Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// CamelToSnake converts CamelCase to snake_case.
func (Utils) CamelToSnake(s string) string {
	var result strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				_, _ = result.WriteRune('_')
			}
			_, _ = result.WriteRune(unicode.ToLower(r))
		} else {
			_, _ = result.WriteRune(r)
		}
	}
	return result.String()
}

// SnakeToCamel converts snake_case to camelCase.
func (Utils) SnakeToCamel(s string) string {
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) > 0 {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

// SnakeToPascal converts snake_case to PascalCase.
func (Utils) SnakeToPascal(s string) string {
	parts := strings.Split(s, "_")
	for i := 0; i < len(parts); i++ {
		if len(parts[i]) > 0 {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

// RandomString generates a random hex string of the specified length.
func (Utils) RandomString(length int) string {
	bytes := make([]byte, (length+1)/2)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)[:length]
}

// RandomAlphanumeric generates a random alphanumeric string.
func (Utils) RandomAlphanumeric(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	bytes := make([]byte, length)
	_, _ = rand.Read(bytes)
	for i := 0; i < length; i++ {
		result[i] = charset[int(bytes[i])%len(charset)]
	}
	return string(result)
}

// Contains checks if a string slice contains a value.
func (Utils) Contains(slice []string, value string) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

// Unique removes duplicates from a string slice.
func (Utils) Unique(slice []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(slice))
	for _, v := range slice {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}

// Mask masks a portion of a string.
func (Utils) Mask(s string, keepStart, keepEnd int) string {
	runes := []rune(s)
	length := len(runes)

	if keepStart+keepEnd >= length {
		return s
	}

	masked := make([]rune, length)
	for i := 0; i < length; i++ {
		if i < keepStart || i >= length-keepEnd {
			masked[i] = runes[i]
		} else {
			masked[i] = '*'
		}
	}
	return string(masked)
}

// MaskEmail masks an email address.
func (Utils) MaskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}

	local := parts[0]
	domain := parts[1]

	if len(local) <= 2 {
		return local + "@" + domain
	}

	return local[:1] + strings.Repeat("*", len(local)-1) + "@" + domain
}

// IsEmpty checks if a string is empty or whitespace only.
func (Utils) IsEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}

// DefaultIfEmpty returns the default value if string is empty.
func (Utils) DefaultIfEmpty(s, defaultVal string) string {
	if strings.TrimSpace(s) == "" {
		return defaultVal
	}
	return s
}

// Split splits a string by separator and trims whitespace.
func (Utils) Split(s, sep string) []string {
	parts := strings.Split(s, sep)
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
