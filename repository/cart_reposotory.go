// repository/cart_repository.go
package repository

import (
	database "ecomorce/config"
	"ecomorce/model"

	"gorm.io/gorm"
)

type CartRepository struct {
	db *gorm.DB
}

func NewCartRepository() *CartRepository {
	return &CartRepository{
		db: database.GetDB(),
	}
}

// CREATE - Add item to cart
func (r *CartRepository) AddToCart(userID uint, productID uint, quantity int) error {
	var existingItem model.CartItem
	err := r.db.Where("user_id = ? AND product_id = ?", userID, productID).First(&existingItem).Error

	if err == gorm.ErrRecordNotFound {
		// Create new cart item
		cartItem := &model.CartItem{
			UserID:    userID,
			ProductID: productID,
			Quantity:  quantity,
		}
		return r.db.Create(cartItem).Error
	} else if err != nil {
		return err
	}

	// Update existing item quantity
	existingItem.Quantity += quantity
	return r.db.Save(&existingItem).Error
}

// READ - Get cart items for user
func (r *CartRepository) GetCartItems(userID uint) ([]model.CartItem, error) {
	var cartItems []model.CartItem
	err := r.db.Preload("Product").Where("user_id = ?", userID).Find(&cartItems).Error
	return cartItems, err
}

// READ - Get specific cart item
func (r *CartRepository) GetCartItem(userID uint, productID uint) (*model.CartItem, error) {
	var cartItem model.CartItem
	err := r.db.Preload("Product").
		Where("user_id = ? AND product_id = ?", userID, productID).
		First(&cartItem).Error
	return &cartItem, err
}

// UPDATE - Update cart item quantity
func (r *CartRepository) UpdateCartItem(userID uint, productID uint, quantity int) error {
	if quantity <= 0 {
		return r.RemoveFromCart(userID, productID)
	}

	return r.db.Model(&model.CartItem{}).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Update("quantity", quantity).
		Error
}

// DELETE - Remove item from cart
func (r *CartRepository) RemoveFromCart(userID uint, productID uint) error {
	return r.db.Where("user_id = ? AND product_id = ?", userID, productID).
		Delete(&model.CartItem{}).
		Error
}

// DELETE - Clear user's cart
func (r *CartRepository) ClearCart(userID uint) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.CartItem{}).Error
}

// READ - Get cart total amount
func (r *CartRepository) GetCartTotal(userID uint) (float64, error) {
	var total float64
	err := r.db.Model(&model.CartItem{}).
		Joins("JOIN products ON cart_items.product_id = products.id").
		Where("cart_items.user_id = ?", userID).
		Select("SUM(products.price * cart_items.quantity)").
		Scan(&total).Error
	return total, err
}

// READ - Get cart items count
func (r *CartRepository) GetCartItemsCount(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.CartItem{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}

// CHECK - Check if product is in cart
func (r *CartRepository) IsInCart(userID uint, productID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.CartItem{}).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Count(&count).Error
	return count > 0, err
}
