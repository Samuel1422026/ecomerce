package utils

import "os"

// Package utils provides common utility functions for the Ecomorce application
// including JWT token handling, password hashing, response formatting,
// validation, and other helper functions.

// Init initializes all utility packages
func Init() {
	InitValidator()

	// Create uploads directory if it doesn't exist
	fileService := NewFileService()
	_ = os.MkdirAll(fileService.UploadDir, 0755)
}

// Version returns the current version of the utils package
func Version() string {
	return "1.0.0"
}
