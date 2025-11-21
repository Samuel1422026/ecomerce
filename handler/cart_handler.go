package handler

import (
	"net/http"
	"strconv"

	"ecomorce/repository"
	"ecomorce/utils"

	"github.com/gin-gonic/gin"
)

type CartHandler struct {
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
}

func NewCartHandler(cartRepo *repository.CartRepository, productRepo *repository.ProductRepository) *CartHandler {
	return &CartHandler{
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

type AddToCartRequest struct {
	ProductID uint `json:"productId" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=1"`
}

type UpdateCartRequest struct {
	ProductID uint `json:"productId" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=0"`
}

// GetCart returns user's cart items
func (h *CartHandler) GetCart(c *gin.Context) {
	userID, _ := c.Get("userID")

	cartItems, err := h.cartRepo.GetCartItems(userID.(uint))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch cart", "DATABASE_ERROR")
		return
	}

	total, err := h.cartRepo.GetCartTotal(userID.(uint))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to calculate total", "CALCULATION_ERROR")
		return
	}

	response := gin.H{
		"items": cartItems,
		"total": total,
		"count": len(cartItems),
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart fetched successfully", response)
}

// AddToCart adds item to user's cart
func (h *CartHandler) AddToCart(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req AddToCartRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request data", "VALIDATION_ERROR")
		return
	}

	// Check if product exists and has sufficient stock
	product, err := h.productRepo.FindByID(req.ProductID)
	if err != nil {
		utils.NotFoundResponse(c, "Product")
		return
	}

	if product.Stock < req.Quantity {
		utils.ErrorResponse(c, http.StatusBadRequest, "Insufficient stock", "INSUFFICIENT_STOCK")
		return
	}

	if err := h.cartRepo.AddToCart(userID.(uint), req.ProductID, req.Quantity); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to add item to cart", "ADD_CART_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Item added to cart successfully", nil)
}

// UpdateCartItem updates cart item quantity
func (h *CartHandler) UpdateCartItem(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req UpdateCartRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request data", "VALIDATION_ERROR")
		return
	}

	if req.Quantity == 0 {
		// Remove item if quantity is 0
		if err := h.cartRepo.RemoveFromCart(userID.(uint), req.ProductID); err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to remove item from cart", "REMOVE_CART_ERROR")
			return
		}
		utils.SuccessResponse(c, http.StatusOK, "Item removed from cart successfully", nil)
		return
	}

	// Check stock if increasing quantity
	if req.Quantity > 0 {
		cartItem, err := h.cartRepo.GetCartItem(userID.(uint), req.ProductID)
		if err == nil && req.Quantity > cartItem.Quantity {
			product, err := h.productRepo.FindByID(req.ProductID)
			if err != nil {
				utils.NotFoundResponse(c, "Product")
				return
			}

			quantityIncrease := req.Quantity - cartItem.Quantity
			if product.Stock < quantityIncrease {
				utils.ErrorResponse(c, http.StatusBadRequest, "Insufficient stock", "INSUFFICIENT_STOCK")
				return
			}
		}
	}

	if err := h.cartRepo.UpdateCartItem(userID.(uint), req.ProductID, req.Quantity); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update cart item", "UPDATE_CART_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart item updated successfully", nil)
}

// RemoveFromCart removes item from cart
func (h *CartHandler) RemoveFromCart(c *gin.Context) {
	userID, _ := c.Get("userID")
	productID, err := strconv.Atoi(c.Param("productId"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", "INVALID_PRODUCT_ID")
		return
	}

	if err := h.cartRepo.RemoveFromCart(userID.(uint), uint(productID)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to remove item from cart", "REMOVE_CART_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Item removed from cart successfully", nil)
}

// ClearCart removes all items from user's cart
func (h *CartHandler) ClearCart(c *gin.Context) {
	userID, _ := c.Get("userID")

	if err := h.cartRepo.ClearCart(userID.(uint)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to clear cart", "CLEAR_CART_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart cleared successfully", nil)
}
