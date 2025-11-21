// repository/user_repository.go
package repository

import (
	database "ecomorce/config"
	"ecomorce/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		db: database.GetDB(),
	}
}

// CREATE - Create new user
func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// READ - Get user by ID
func (r *UserRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.Preload("CartItems.Product").Preload("Wishlist").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// READ - Get user by email
func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// CHECK - Check if email exists
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	var count int64
	err := r.db.Model(&model.User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}

// READ - Get all users with pagination
func (r *UserRepository) FindAll(page, limit int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	// Count total users
	if err := r.db.Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get users with pagination
	offset := (page - 1) * limit
	err := r.db.Offset(offset).Limit(limit).Find(&users).Error

	return users, total, err
}

// UPDATE - Update user
func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

// UPDATE - Update user profile (partial update)
func (r *UserRepository) UpdateProfile(id uint, updates map[string]interface{}) error {
	return r.db.Model(&model.User{}).Where("id = ?", id).Updates(updates).Error
}

// DELETE - Delete user (soft delete)
func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&model.User{}, id).Error
}

// WISHLIST OPERATIONS
func (r *UserRepository) AddToWishlist(userID uint, productID uint) error {
	var user model.User
	if err := r.db.First(&user, userID).Error; err != nil {
		return err
	}

	var product model.Product
	if err := r.db.First(&product, productID).Error; err != nil {
		return err
	}

	return r.db.Model(&user).Association("Wishlist").Append(&product)
}

func (r *UserRepository) RemoveFromWishlist(userID uint, productID uint) error {
	var user model.User
	if err := r.db.First(&user, userID).Error; err != nil {
		return err
	}

	var product model.Product
	if err := r.db.First(&product, productID).Error; err != nil {
		return err
	}

	return r.db.Model(&user).Association("Wishlist").Delete(&product)
}

func (r *UserRepository) GetWishlist(userID uint) ([]model.Product, error) {
	var user model.User
	err := r.db.Preload("Wishlist").First(&user, userID).Error
	if err != nil {
		return nil, err
	}
	return user.Wishlist, nil
}

// Get user with cart items
func (r *UserRepository) GetUserWithCart(userID uint) (*model.User, error) {
	var user model.User
	err := r.db.Preload("CartItems.Product").First(&user, userID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
