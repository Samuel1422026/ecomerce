package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	database "ecomorce/config"
	"ecomorce/handler"
	"ecomorce/middleware"
	"ecomorce/repository"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, using default values")
	}

	// Connect to MySQL Database
	if err := database.Connect(); err != nil {
		log.Fatal("❌ Failed to connect to database:", err)
	}
	defer database.Close()

	log.Println("✅ Database connected successfully!")

	// Auto migrate database tables
	if err := database.AutoMigrate(); err != nil {
		log.Fatal("❌ Database migration failed:", err)
	}

	log.Println("✅ Database migration completed!")

	// Initialize repositories
	userRepo := repository.NewUserRepository()
	productRepo := repository.NewProductRepository()
	cartRepo := repository.NewCartRepository()

	// Initialize handlers
	authHandler := handler.NewAuthHandler(userRepo)
	userHandler := handler.NewUserHandler(userRepo)
	productHandler := handler.NewProductHandler(productRepo)
	cartHandler := handler.NewCartHandler(cartRepo, productRepo)

	// Set Gin mode
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// Create router
	router := gin.Default()

	// Middleware
	router.Use(middleware.CORS())
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Health check route
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "OK",
			"service":   "Ecomorce API",
			"timestamp": gin.H{},
		})
	})

	// API Routes
	api := router.Group("/api/v1")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authHandler.Logout)
		}

		// Public product routes
		products := api.Group("/products")
		{
			products.GET("/", productHandler.GetProducts)
			products.GET("/:id", productHandler.GetProduct)
			products.GET("/search", productHandler.SearchProducts)
			products.GET("/categories", productHandler.GetCategories)
		}

		// Protected routes (require authentication)
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			// User profile
			user := protected.Group("/user")
			{
				user.GET("/profile", userHandler.GetProfile)
				user.PUT("/profile", userHandler.UpdateProfile)
				user.GET("/orders", userHandler.GetOrders)
			}

			// Wishlist
			wishlist := protected.Group("/wishlist")
			{
				wishlist.GET("/", userHandler.GetWishlist)
				wishlist.POST("/:productId", userHandler.AddToWishlist)
				wishlist.DELETE("/:productId", userHandler.RemoveFromWishlist)
			}

			// Cart
			cart := protected.Group("/cart")
			{
				cart.GET("/", cartHandler.GetCart)
				cart.POST("/add", cartHandler.AddToCart)
				cart.PUT("/update", cartHandler.UpdateCartItem)
				cart.DELETE("/remove/:productId", cartHandler.RemoveFromCart)
				cart.DELETE("/clear", cartHandler.ClearCart)
			}

			// Admin routes
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware()) // Additional admin middleware
			{
				// Product management
				adminProducts := admin.Group("/products")
				{
					adminProducts.POST("/", productHandler.CreateProduct)
					adminProducts.PUT("/:id", productHandler.UpdateProduct)
					adminProducts.DELETE("/:id", productHandler.DeleteProduct)
				}

				// User management
				adminUsers := admin.Group("/users")
				{
					adminUsers.GET("/", userHandler.GetAllUsers)
					adminUsers.GET("/:id", userHandler.GetUserByID)
					adminUsers.PUT("/:id", userHandler.UpdateUser)
				}
			}
		}
	}

	// 404 handler
	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"error":   "Endpoint not found",
			"message": "The requested endpoint does not exist",
			"path":    c.Request.URL.Path,
		})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Starting Ecomorce API Server...")
	log.Printf("📍 Port: %s", port)
	log.Printf("🌐 Environment: %s", os.Getenv("GIN_MODE"))
	log.Printf("📚 API Documentation: http://localhost:%s/api/v1", port)
	log.Printf("❤️  Health Check: http://localhost:%s/health", port)
	log.Printf("🗄️  Database: MySQL")

	if err := router.Run(":" + port); err != nil {
		log.Fatal("❌ Failed to start server:", err)
	}
}

// init function untuk setup awal (optional)
func init() {
	log.Println("🔧 Initializing Ecomorce Application...")
}
