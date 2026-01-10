// Package email provides email utility functions.
package email

import (
	"fmt"
	"net/mail"
	"strings"
)

// Utils provides email utility functions.
type Utils struct{}

// IsValid checks if an email address is valid.
func (Utils) IsValid(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// Normalize normalizes an email address (lowercase).
func (Utils) Normalize(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Domain extracts the domain from an email address.
func (Utils) Domain(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}

// LocalPart extracts the local part from an email address.
func (Utils) LocalPart(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return ""
	}
	return parts[0]
}

// Mask masks an email address for privacy.
func (Utils) Mask(email string) string {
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

// IsDisposable checks if an email is from a disposable email provider.
func (Utils) IsDisposable(email string) bool {
	domain := strings.ToLower(Utils{}.Domain(email))

	// Common disposable email domains
	disposable := map[string]bool{
		"tempmail.com":      true,
		"temp-mail.org":     true,
		"guerrillamail.com": true,
		"10minutemail.com":  true,
		"mailinator.com":    true,
		"throwaway.email":   true,
		"fakeinbox.com":     true,
		"trashmail.com":     true,
		"yopmail.com":       true,
		"sharklasers.com":   true,
		"getnada.com":       true,
		"maildrop.cc":       true,
		"discard.email":     true,
		"tempail.com":       true,
		"mohmal.com":        true,
	}

	return disposable[domain]
}

// IsCorporate checks if an email is from a known corporate/work domain.
func (Utils) IsCorporate(email string) bool {
	domain := strings.ToLower(Utils{}.Domain(email))

	// Common personal email domains
	personal := map[string]bool{
		"gmail.com":      true,
		"yahoo.com":      true,
		"hotmail.com":    true,
		"outlook.com":    true,
		"live.com":       true,
		"icloud.com":     true,
		"me.com":         true,
		"aol.com":        true,
		"protonmail.com": true,
		"mail.com":       true,
		"zoho.com":       true,
		"yandex.com":     true,
		"gmx.com":        true,
		"gmx.net":        true,
		"fastmail.com":   true,
	}

	return !personal[domain] && !Utils{}.IsDisposable(email)
}

// Parse parses an email address into name and address.
func (Utils) Parse(email string) (name, address string, err error) {
	parsed, err := mail.ParseAddress(email)
	if err != nil {
		return "", "", fmt.Errorf("wirekit: failed to parse email address: %w", err)
	}
	return parsed.Name, parsed.Address, nil
}

// Format formats a name and email into a proper email header format.
func (Utils) Format(name, email string) string {
	if name == "" {
		return email
	}
	return (&mail.Address{Name: name, Address: email}).String()
}

// SplitList splits a comma-separated list of email addresses.
func (Utils) SplitList(emails string) []string {
	parts := strings.Split(emails, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" && Utils.IsValid(Utils{}, trimmed) {
			result = append(result, trimmed)
		}
	}
	return result
}
