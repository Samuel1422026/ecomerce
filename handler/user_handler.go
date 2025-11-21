// handler/user_handler.go
package handler

import (
	"net/http"
	"strconv"

	"ecomorce/repository"
	"ecomorce/utils"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userRepo *repository.UserRepository
}

func NewUserHandler(userRepo *repository.UserRepository) *UserHandler {
	return &UserHandler{
		userRepo: userRepo,
	}
}

// GetProfile returns current user profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	user, err := h.userRepo.FindByID(userID.(uint))
	if err != nil {
		utils.NotFoundResponse(c, "User")
		return
	}

	user.Password = "" // Remove password
	utils.SuccessResponse(c, http.StatusOK, "Profile fetched successfully", user)
}

// UpdateProfile updates user profile
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("userID")

	var updateData struct {
		Name   string `json:"name"`
		Email  string `json:"email"`
		Avatar string `json:"avatar"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		utils.ValidationErrorResponse(c, "Invalid update data", err.Error())
		return
	}

	updates := map[string]interface{}{
		"name": updateData.Name,
	}

	// Only update email if provided and different
	if updateData.Email != "" {
		// Check if email already exists
		exists, err := h.userRepo.ExistsByEmail(updateData.Email)
		if err != nil {
			utils.InternalServerErrorResponse(c, "Failed to check email")
			return
		}
		if exists {
			utils.ErrorResponse(c, http.StatusConflict, "Email already exists", "EMAIL_EXISTS")
			return
		}
		updates["email"] = updateData.Email
	}

	if updateData.Avatar != "" {
		updates["avatar"] = updateData.Avatar
	}

	if err := h.userRepo.UpdateProfile(userID.(uint), updates); err != nil {
		utils.InternalServerErrorResponse(c, "Failed to update profile")
		return
	}

	// Get updated user
	user, _ := h.userRepo.FindByID(userID.(uint))
	user.Password = ""

	utils.SuccessResponse(c, http.StatusOK, "Profile updated successfully", user)
}

// GetWishlist returns user's wishlist
func (h *UserHandler) GetWishlist(c *gin.Context) {
	userID, _ := c.Get("userID")

	wishlist, err := h.userRepo.GetWishlist(userID.(uint))
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to fetch wishlist")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Wishlist fetched successfully", wishlist)
}

// AddToWishlist adds product to user's wishlist
func (h *UserHandler) AddToWishlist(c *gin.Context) {
	userID, _ := c.Get("userID")
	productID, err := strconv.Atoi(c.Param("productId"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", "INVALID_PRODUCT_ID")
		return
	}

	if err := h.userRepo.AddToWishlist(userID.(uint), uint(productID)); err != nil {
		utils.InternalServerErrorResponse(c, "Failed to add to wishlist")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product added to wishlist successfully", nil)
}

// RemoveFromWishlist removes product from user's wishlist
func (h *UserHandler) RemoveFromWishlist(c *gin.Context) {
	userID, _ := c.Get("userID")
	productID, err := strconv.Atoi(c.Param("productId"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", "INVALID_PRODUCT_ID")
		return
	}

	if err := h.userRepo.RemoveFromWishlist(userID.(uint), uint(productID)); err != nil {
		utils.InternalServerErrorResponse(c, "Failed to remove from wishlist")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product removed from wishlist successfully", nil)
}

// ADMIN ROUTES

// GetAllUsers returns all users (Admin only)
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	page, limit := utils.GetPaginationParams(c)

	users, total, err := h.userRepo.FindAll(page, limit)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to fetch users")
		return
	}

	// Remove passwords from response
	for i := range users {
		users[i].Password = ""
	}

	meta := utils.CalculatePaginationMeta(page, limit, total)
	utils.PaginatedResponse(c, http.StatusOK, "Users fetched successfully", users, meta)
}

// GetUserByID returns user by ID (Admin only)
func (h *UserHandler) GetUserByID(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", "INVALID_USER_ID")
		return
	}

	user, err := h.userRepo.FindByID(uint(userID))
	if err != nil {
		utils.NotFoundResponse(c, "User")
		return
	}

	user.Password = ""
	utils.SuccessResponse(c, http.StatusOK, "User fetched successfully", user)
}

// UpdateUser updates user (Admin only)
func (h *UserHandler) UpdateUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", "INVALID_USER_ID")
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		utils.ValidationErrorResponse(c, "Invalid update data", err.Error())
		return
	}

	// Remove password from updates for security
	delete(updateData, "password")

	if err := h.userRepo.UpdateProfile(uint(userID), updateData); err != nil {
		utils.InternalServerErrorResponse(c, "Failed to update user")
		return
	}

	user, _ := h.userRepo.FindByID(uint(userID))
	user.Password = ""

	utils.SuccessResponse(c, http.StatusOK, "User updated successfully", user)
}

// DeleteUser deletes user (Admin only)
func (h *UserHandler) DeleteUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", "INVALID_USER_ID")
		return
	}

	if err := h.userRepo.Delete(uint(userID)); err != nil {
		utils.InternalServerErrorResponse(c, "Failed to delete user")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User deleted successfully", nil)
}

// GetOrders returns user's orders (placeholder)
func (h *UserHandler) GetOrders(c *gin.Context) {
	// This will be implemented in order handler
	utils.SuccessResponse(c, http.StatusOK, "Orders endpoint", gin.H{"message": "Orders will be implemented in order handler"})
}
