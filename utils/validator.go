// utils/validator.go
package utils

import (
	"net/mail"
	"regexp"
	"unicode"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

// InitValidator initializes the custom validator
func InitValidator() {
	validate = validator.New()

	// Register custom validations
	_ = validate.RegisterValidation("strong_password", validateStrongPassword)
	_ = validate.RegisterValidation("phone", validatePhone)
	_ = validate.RegisterValidation("username", validateUsername)
}

// ValidateStruct validates a struct using custom rules
func ValidateStruct(s interface{}) error {
	if validate == nil {
		InitValidator()
	}
	return validate.Struct(s)
}

// validateStrongPassword custom validation for strong passwords
func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	if len(password) < 8 {
		return false
	}

	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasNumber && hasSpecial
}

// validatePhone custom validation for phone numbers
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()

	// Basic international phone format validation
	phoneRegex := `^\+?[1-9]\d{1,14}$`
	matched, _ := regexp.MatchString(phoneRegex, phone)
	return matched
}

// validateUsername custom validation for usernames
func validateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()

	if len(username) < 3 || len(username) > 20 {
		return false
	}

	// Only allow alphanumeric characters and underscores
	usernameRegex := `^[a-zA-Z0-9_]+$`
	matched, _ := regexp.MatchString(usernameRegex, username)
	return matched
}

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// SanitizeInput removes potentially dangerous characters
func SanitizeInput(input string) string {
	// Remove script tags and other potentially dangerous content
	re := regexp.MustCompile(`<script.*?</script>`)
	sanitized := re.ReplaceAllString(input, "")

	// Remove other potentially dangerous tags
	re = regexp.MustCompile(`<[^>]*>`)
	sanitized = re.ReplaceAllString(sanitized, "")

	return sanitized
}
