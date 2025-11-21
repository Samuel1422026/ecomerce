// utils/response.go
package utils

import "github.com/gin-gonic/gin"

// Response represents standard API response structure
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Meta    interface{} `json:"meta,omitempty"` // Ubah ke interface{} untuk fleksibilitas
}

// Meta represents pagination metadata
type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
	HasNext    bool  `json:"hasNext"`
	HasPrev    bool  `json:"hasPrev"`
}

// SuccessResponse sends a successful API response
func SuccessResponse(c *gin.Context, statusCode int, message string, data interface{}) {
	response := Response{
		Success: true,
		Message: message,
		Data:    data,
	}
	c.JSON(statusCode, response)
}

// ErrorResponse sends an error API response
func ErrorResponse(c *gin.Context, statusCode int, message string, err string) {
	response := Response{
		Success: false,
		Message: message,
		Error:   err,
	}
	c.JSON(statusCode, response)
}

// PaginatedResponse sends a paginated API response
func PaginatedResponse(c *gin.Context, statusCode int, message string, data interface{}, meta interface{}) {
	response := Response{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	}
	c.JSON(statusCode, response)
}

// ValidationErrorResponse sends validation error response
func ValidationErrorResponse(c *gin.Context, message string, errors interface{}) {
	response := Response{
		Success: false,
		Message: message,
		Error:   "VALIDATION_ERROR",
		Data:    errors,
	}
	c.JSON(400, response)
}

// InternalServerErrorResponse sends internal server error response
func InternalServerErrorResponse(c *gin.Context, message string) {
	ErrorResponse(c, 500, message, "INTERNAL_SERVER_ERROR")
}

// NotFoundResponse sends not found error response
func NotFoundResponse(c *gin.Context, resource string) {
	ErrorResponse(c, 404, resource+" not found", "NOT_FOUND")
}

// UnauthorizedResponse sends unauthorized error response
func UnauthorizedResponse(c *gin.Context, message string) {
	ErrorResponse(c, 401, message, "UNAUTHORIZED")
}

// ForbiddenResponse sends forbidden error response
func ForbiddenResponse(c *gin.Context, message string) {
	ErrorResponse(c, 403, message, "FORBIDDEN")
}
