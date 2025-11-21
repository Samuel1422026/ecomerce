package routes

import (
	"ecomorce/handler"
	"ecomorce/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	productHandler *handler.ProductHandler,
	cartHandler *handler.CartHandler) {

	// Health check route
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "OK",
			"service": "Ecomorce API",
			"version": "1.0.0",
		})
	})

	// API Routes
	api := router.Group("/api/v1")
	{
		// ==================== PUBLIC ROUTES ====================

		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authHandler.Logout)
		}

		// Product routes (public)
		products := api.Group("/products")
		{
			products.GET("/", productHandler.GetProducts)
			products.GET("/:id", productHandler.GetProduct)
			products.GET("/search", productHandler.SearchProducts)
			products.GET("/categories", productHandler.GetCategories)
		}

		// ==================== PROTECTED ROUTES ====================
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			// User profile routes
			user := protected.Group("/user")
			{
				user.GET("/profile", userHandler.GetProfile)
				user.PUT("/profile", userHandler.UpdateProfile)
				user.GET("/orders", userHandler.GetOrders)
			}

			// Wishlist routes
			wishlist := protected.Group("/wishlist")
			{
				wishlist.GET("/", userHandler.GetWishlist)
				wishlist.POST("/:productId", userHandler.AddToWishlist)
				wishlist.DELETE("/:productId", userHandler.RemoveFromWishlist)
			}

			// Cart routes
			cart := protected.Group("/cart")
			{
				cart.GET("/", cartHandler.GetCart)
				cart.POST("/add", cartHandler.AddToCart)
				cart.PUT("/update", cartHandler.UpdateCartItem)
				cart.DELETE("/remove/:productId", cartHandler.RemoveFromCart)
				cart.DELETE("/clear", cartHandler.ClearCart)
			}

			// ==================== ADMIN ROUTES ====================
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware())
			{
				// Product management (admin only)
				adminProducts := admin.Group("/products")
				{
					adminProducts.POST("/", productHandler.CreateProduct)
					adminProducts.PUT("/:id", productHandler.UpdateProduct)
					adminProducts.DELETE("/:id", productHandler.DeleteProduct)
				}

				// User management (admin only)
				adminUsers := admin.Group("/users")
				{
					adminUsers.GET("/", userHandler.GetAllUsers)
					adminUsers.GET("/:id", userHandler.GetUserByID)
					adminUsers.PUT("/:id", userHandler.UpdateUser)
				}
			}
		}
	}

	// 404 handler - Catch all undefined routes
	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"error":   "Endpoint not found",
			"message": "The requested endpoint does not exist",
			"path":    c.Request.URL.Path,
		})
	})
}
