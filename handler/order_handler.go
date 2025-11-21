// handler/order_handler.go
package handler

import (
	"log"
	"net/http"
	"strconv"

	"ecomorce/model"
	"ecomorce/repository"
	"ecomorce/utils"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderRepo   *repository.OrderRepository
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
}

func NewOrderHandler(orderRepo *repository.OrderRepository, cartRepo *repository.CartRepository, productRepo *repository.ProductRepository) *OrderHandler {
	return &OrderHandler{
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

type CreateOrderRequest struct {
	ShippingAddress model.Address `json:"shippingAddress" binding:"required"`
	PaymentMethod   string        `json:"paymentMethod" binding:"required"`
}

// CreateOrder creates a new order from user's cart
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req CreateOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request data", "VALIDATION_ERROR")
		return
	}

	// Get user's cart items
	cartItems, err := h.cartRepo.GetCartItems(userID.(uint))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get cart items", "CART_ERROR")
		return
	}

	if len(cartItems) == 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Cart is empty", "EMPTY_CART")
		return
	}

	// Calculate total amount and prepare order items
	var totalAmount float64
	var orderItems []model.OrderItem

	for _, cartItem := range cartItems {
		// Check stock
		if cartItem.Product.Stock < cartItem.Quantity {
			utils.ErrorResponse(c, http.StatusBadRequest,
				"Product '"+cartItem.Product.Name+"' is out of stock", "OUT_OF_STOCK")
			return
		}

		// Add to order items
		orderItems = append(orderItems, model.OrderItem{
			ProductID: cartItem.ProductID,
			Quantity:  cartItem.Quantity,
			Price:     cartItem.Product.Price,
		})

		// Calculate total
		totalAmount += cartItem.Product.Price * float64(cartItem.Quantity)
	}

	// Convert shipping address to JSON
	addressJSON, err := req.ShippingAddress.ToJSON()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to process address", "ADDRESS_ERROR")
		return
	}

	// Create order
	order := &model.Order{
		UserID:          userID.(uint),
		Items:           orderItems,
		TotalAmount:     totalAmount,
		ShippingAddress: addressJSON,
		PaymentMethod:   req.PaymentMethod,
		Status:          model.OrderPending,
		PaymentStatus:   model.PaymentPending,
	}

	if err := h.orderRepo.Create(order); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create order", "ORDER_CREATE_ERROR")
		return
	}

	// Update product stock and clear cart
	for _, cartItem := range cartItems {
		if err := h.productRepo.UpdateStock(cartItem.ProductID, cartItem.Quantity); err != nil {
			// Log error but don't fail the order
			log.Printf("Failed to update stock for product %d: %v", cartItem.ProductID, err)
		}
	}

	// Clear user's cart
	if err := h.cartRepo.ClearCart(userID.(uint)); err != nil {
		// Log error but don't fail the order
		log.Printf("Failed to clear cart for user %d: %v", userID.(uint), err)
	}

	utils.SuccessResponse(c, http.StatusCreated, "Order created successfully", order)
}

// GetUserOrders returns user's orders
func (h *OrderHandler) GetUserOrders(c *gin.Context) {
	userID, _ := c.Get("userID")
	page, limit := utils.GetPaginationParams(c)

	orders, total, err := h.orderRepo.FindByUserID(userID.(uint), page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch orders", "DATABASE_ERROR")
		return
	}

	meta := utils.CalculatePaginationMeta(page, limit, total)
	utils.PaginatedResponse(c, http.StatusOK, "Orders fetched successfully", orders, meta)
}

// GetOrder returns a single order
func (h *OrderHandler) GetOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID", "INVALID_ORDER_ID")
		return
	}

	order, err := h.orderRepo.FindByID(uint(orderID))
	if err != nil {
		utils.NotFoundResponse(c, "Order")
		return
	}

	// Check if order belongs to user (unless admin)
	if order.UserID != userID.(uint) {
		utils.UnauthorizedResponse(c, "You can only view your own orders")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Order fetched successfully", order)
}

// UpdateOrderStatus updates order status (Admin only)
func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID", "INVALID_ORDER_ID")
		return
	}

	var req struct {
		Status model.OrderStatus `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request data", "VALIDATION_ERROR")
		return
	}

	if err := h.orderRepo.UpdateStatus(uint(orderID), req.Status); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update order status", "UPDATE_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Order status updated successfully", nil)
}

// CancelOrder cancels an order
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID", "INVALID_ORDER_ID")
		return
	}

	order, err := h.orderRepo.FindByID(uint(orderID))
	if err != nil {
		utils.NotFoundResponse(c, "Order")
		return
	}

	// Check if order belongs to user
	if order.UserID != userID.(uint) {
		utils.UnauthorizedResponse(c, "You can only cancel your own orders")
		return
	}

	// Check if order can be cancelled
	if order.Status != model.OrderPending {
		utils.ErrorResponse(c, http.StatusBadRequest, "Order cannot be cancelled at this stage", "CANCEL_NOT_ALLOWED")
		return
	}

	if err := h.orderRepo.UpdateStatus(uint(orderID), model.OrderCancelled); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to cancel order", "CANCEL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Order cancelled successfully", nil)
}
