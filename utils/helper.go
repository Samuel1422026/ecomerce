// utils/helpers.go
package utils

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// GenerateUUID generates a random UUID
func GenerateUUID() string {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		// Fallback to timestamp-based ID
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

// GenerateOrderNumber generates a unique order number
func GenerateOrderNumber() string {
	timestamp := time.Now().Format("20060102150405")
	randomPart := GenerateUUID()[:8]
	return fmt.Sprintf("ORD-%s-%s", timestamp, strings.ToUpper(randomPart))
}

// FormatCurrency formats a float as currency
func FormatCurrency(amount float64) string {
	return fmt.Sprintf("$%.2f", amount)
}

// CalculateDiscount calculates discount percentage
func CalculateDiscount(originalPrice, salePrice float64) int {
	if originalPrice <= 0 {
		return 0
	}
	discount := ((originalPrice - salePrice) / originalPrice) * 100
	return int(math.Round(discount))
}

// ParseFloat safely parses a string to float64
func ParseFloat(s string) float64 {
	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0.0
	}
	return val
}

// ParseInt safely parses a string to int
func ParseInt(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return val
}

// GetPaginationParams extracts pagination parameters from request
func GetPaginationParams(c *gin.Context) (page, limit int) {
	page = ParseInt(c.DefaultQuery("page", "1"))
	limit = ParseInt(c.DefaultQuery("limit", "12"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 12
	}

	return page, limit
}

// CalculatePaginationMeta calculates pagination metadata
func CalculatePaginationMeta(page, limit int, total int64) map[string]interface{} {
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return map[string]interface{}{
		"page":       page,
		"limit":      limit,
		"total":      total,
		"totalPages": totalPages,
		"hasNext":    page < totalPages,
		"hasPrev":    page > 1,
	}
}

// GetClientIP gets the client IP address
func GetClientIP(c *gin.Context) string {
	// Check for forwarded IP first
	forwarded := c.GetHeader("X-Forwarded-For")
	if forwarded != "" {
		ips := strings.Split(forwarded, ",")
		return strings.TrimSpace(ips[0])
	}

	// Then check for real IP
	realIP := c.GetHeader("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fallback to remote address
	return c.RemoteIP()
}

// StructToMap converts a struct to map[string]interface{}
func StructToMap(obj interface{}) (map[string]interface{}, error) {
	data, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	return result, err
}

// Contains checks if a string slice contains a specific string
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// GetUserAgent gets the client user agent
func GetUserAgent(c *gin.Context) string {
	return c.GetHeader("User-Agent")
}

// IsMobileRequest checks if request is from mobile device
func IsMobileRequest(c *gin.Context) bool {
	userAgent := strings.ToLower(GetUserAgent(c))
	mobileKeywords := []string{"mobile", "android", "iphone", "ipod", "blackberry", "webos"}

	for _, keyword := range mobileKeywords {
		if strings.Contains(userAgent, keyword) {
			return true
		}
	}
	return false
}
