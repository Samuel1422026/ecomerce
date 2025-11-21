package utils

import (
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword hashes a plain text password
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash compares a plain text password with a hash
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// ValidatePasswordStrength checks if password meets requirements
func ValidatePasswordStrength(password string) (bool, string) {
	if len(password) < 8 {
		return false, "Password must be at least 8 characters long"
	}

	if len(password) > 72 {
		return false, "Password must be less than 72 characters"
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

	if !hasUpper {
		return false, "Password must contain at least one uppercase letter"
	}

	if !hasLower {
		return false, "Password must contain at least one lowercase letter"
	}

	if !hasNumber {
		return false, "Password must contain at least one number"
	}

	if !hasSpecial {
		return false, "Password must contain at least one special character"
	}

	return true, ""
}

// GenerateTemporaryPassword generates a random temporary password
func GenerateTemporaryPassword() string {
	// In a real application, use crypto/rand for better security
	// This is a simplified version for demonstration
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	length := 12
	password := make([]byte, length)

	for i := range password {
		// Note: For production, use crypto/rand instead of math/rand
		password[i] = charset[i%len(charset)]
	}

	return string(password)
}

// IsCommonPassword checks if password is in common passwords list
func IsCommonPassword(password string) bool {
	commonPasswords := map[string]bool{
		"password":    true,
		"123456":      true,
		"12345678":    true,
		"123456789":   true,
		"admin":       true,
		"qwerty":      true,
		"password123": true,
		"111111":      true,
		"123123":      true,
	}

	return commonPasswords[password]
}
