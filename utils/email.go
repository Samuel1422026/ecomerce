package utils

import (
	"fmt"
	"regexp"
	"strings"
)

// EmailService handles email-related utilities
type EmailService struct{}

// NewEmailService creates a new email service instance
func NewEmailService() *EmailService {
	return &EmailService{}
}

// ValidateEmailFormat validates email format
func (es *EmailService) ValidateEmailFormat(email string) bool {
	emailRegex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(emailRegex, email)
	return matched
}

// NormalizeEmail normalizes email address (lowercase, trim spaces)
func (es *EmailService) NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ExtractDomain extracts domain from email address
func (es *EmailService) ExtractDomain(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) == 2 {
		return parts[1]
	}
	return ""
}

// IsDisposableEmail checks if email is from disposable email service
func (es *EmailService) IsDisposableEmail(email string) bool {
	domain := es.ExtractDomain(email)

	disposableDomains := map[string]bool{
		"tempmail.com":      true,
		"guerrillamail.com": true,
		"mailinator.com":    true,
		"10minutemail.com":  true,
		"yopmail.com":       true,
		"throwaway.com":     true,
	}

	return disposableDomains[domain]
}

// GenerateOrderConfirmationEmail generates order confirmation email content
func (es *EmailService) GenerateOrderConfirmationEmail(orderNumber string, customerName string, totalAmount float64) (subject, body string) {
	subject = fmt.Sprintf("Order Confirmation - %s", orderNumber)

	body = fmt.Sprintf(`
Dear %s,

Thank you for your order! Your order has been confirmed.

Order Details:
- Order Number: %s
- Total Amount: %s

We will notify you when your order ships.

Best regards,
Ecomorce Team
	`, customerName, orderNumber, FormatCurrency(totalAmount))

	return subject, strings.TrimSpace(body)
}

// GeneratePasswordResetEmail generates password reset email content
func (es *EmailService) GeneratePasswordResetEmail(resetToken string, userName string) (subject, body string) {
	subject = "Password Reset Request - Ecomorce"

	body = fmt.Sprintf(`
Dear %s,

You have requested to reset your password. Please use the following token to reset your password:

Reset Token: %s

If you didn't request this, please ignore this email.

Best regards,
Ecomorce Team
	`, userName, resetToken)

	return subject, strings.TrimSpace(body)
}
