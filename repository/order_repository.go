// repository/order_repository.go
package repository

import (
	database "ecomorce/config"
	"ecomorce/model"
	"ecomorce/utils"
	"time"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		db: database.GetDB(),
	}
}

// CREATE - Create new order
func (r *OrderRepository) Create(order *model.Order) error {
	// Generate order number if not provided
	if order.OrderNumber == "" {
		order.OrderNumber = utils.GenerateOrderNumber()
	}
	return r.db.Create(order).Error
}

// READ - Get order by ID
func (r *OrderRepository) FindByID(id uint) (*model.Order, error) {
	var order model.Order
	err := r.db.Preload("Items.Product").Preload("User").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// READ - Get order by order number
func (r *OrderRepository) FindByOrderNumber(orderNumber string) (*model.Order, error) {
	var order model.Order
	err := r.db.Preload("Items.Product").Preload("User").
		Where("order_number = ?", orderNumber).
		First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// READ - Get user's orders
func (r *OrderRepository) FindByUserID(userID uint, page, limit int) ([]model.Order, int64, error) {
	var orders []model.Order
	var total int64

	// Count total orders
	if err := r.db.Model(&model.Order{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get orders with pagination
	offset := (page - 1) * limit
	err := r.db.Preload("Items.Product").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&orders).Error

	return orders, total, err
}

// READ - Get all orders with pagination (for admin)
func (r *OrderRepository) FindAll(page, limit int, status string) ([]model.Order, int64, error) {
	var orders []model.Order
	var total int64

	query := r.db.Model(&model.Order{})

	// Filter by status if provided
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Count total orders
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get orders with pagination
	offset := (page - 1) * limit
	err := query.Preload("Items.Product").Preload("User").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&orders).Error

	return orders, total, err
}

// UPDATE - Update order
func (r *OrderRepository) Update(order *model.Order) error {
	return r.db.Save(order).Error
}

// UPDATE - Update order status
func (r *OrderRepository) UpdateStatus(orderID uint, status model.OrderStatus) error {
	return r.db.Model(&model.Order{}).
		Where("id = ?", orderID).
		Update("status", status).
		Error
}

// UPDATE - Update payment status
func (r *OrderRepository) UpdatePaymentStatus(orderID uint, paymentStatus model.PaymentStatus) error {
	return r.db.Model(&model.Order{}).
		Where("id = ?", orderID).
		Update("payment_status", paymentStatus).
		Error
}

// DELETE - Delete order (soft delete)
func (r *OrderRepository) Delete(id uint) error {
	return r.db.Delete(&model.Order{}, id).Error
}

// READ - Get orders by status
func (r *OrderRepository) FindByStatus(status model.OrderStatus, page, limit int) ([]model.Order, int64, error) {
	var orders []model.Order
	var total int64

	query := r.db.Model(&model.Order{}).Where("status = ?", status)

	// Count total orders
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get orders with pagination
	offset := (page - 1) * limit
	err := query.Preload("Items.Product").Preload("User").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&orders).Error

	return orders, total, err
}

// READ - Get today's orders count (for dashboard)
func (r *OrderRepository) GetTodaysOrderCount() (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02") // Use time package directly
	err := r.db.Model(&model.Order{}).
		Where("DATE(created_at) = ?", today).
		Count(&count).Error
	return count, err
}

// READ - Get total sales amount
func (r *OrderRepository) GetTotalSales() (float64, error) {
	var total float64
	err := r.db.Model(&model.Order{}).
		Where("payment_status = ?", model.PaymentPaid).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&total).Error
	return total, err
}

// READ - Get recent orders (for dashboard)
func (r *OrderRepository) FindRecent(limit int) ([]model.Order, error) {
	var orders []model.Order
	err := r.db.Preload("Items.Product").Preload("User").
		Order("created_at DESC").
		Limit(limit).
		Find(&orders).Error
	return orders, err
}

// READ - Get order statistics
func (r *OrderRepository) GetOrderStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total orders count
	var totalOrders int64
	if err := r.db.Model(&model.Order{}).Count(&totalOrders).Error; err != nil {
		return nil, err
	}
	stats["total_orders"] = totalOrders

	// Pending orders count
	var pendingOrders int64
	if err := r.db.Model(&model.Order{}).Where("status = ?", model.OrderPending).Count(&pendingOrders).Error; err != nil {
		return nil, err
	}
	stats["pending_orders"] = pendingOrders

	// Completed orders count
	var completedOrders int64
	if err := r.db.Model(&model.Order{}).Where("status = ?", model.OrderDelivered).Count(&completedOrders).Error; err != nil {
		return nil, err
	}
	stats["completed_orders"] = completedOrders

	// Total revenue
	var totalRevenue float64
	if err := r.db.Model(&model.Order{}).
		Where("payment_status = ?", model.PaymentPaid).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&totalRevenue).Error; err != nil {
		return nil, err
	}
	stats["total_revenue"] = totalRevenue

	return stats, nil
}
