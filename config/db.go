// database/db.go
package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"ecomorce/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Config database configuration
type Config struct {
	DatabaseURL string
}

func LoadConfig() *Config {
	databaseURL := getEnv("DATABASE_URL", "root:password@tcp(localhost:3306)/ecomorce?charset=utf8mb4&parseTime=True&loc=Local")
	return &Config{
		DatabaseURL: databaseURL,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Connect to MySQL database
func Connect() error {
	config := LoadConfig()

	dsn := config.DatabaseURL
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return fmt.Errorf("failed to connect to database: %v", err)
	}

	// Configure connection pool
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %v", err)
	}

	// Connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("✅ Connected to MySQL successfully!")
	return nil
}

// AutoMigrate creates tables automatically
func AutoMigrate() error {
	err := DB.AutoMigrate(
		&model.User{},
		&model.Product{},
		&model.CartItem{},
		&model.Order{},
		&model.OrderItem{},
	)

	if err != nil {
		return fmt.Errorf("failed to auto migrate: %v", err)
	}

	log.Println("✅ Database migration completed!")
	return nil
}

// Close database connection
func Close() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}
