package model

import (
	"encoding/json"
	"time"
)

type Order struct {
	ID              uint          `json:"id" gorm:"primaryKey"`
	UserID          uint          `json:"userId" gorm:"not null;index"`
	OrderNumber     string        `json:"orderNumber" gorm:"size:50;uniqueIndex;not null"`
	Items           []OrderItem   `json:"items" gorm:"foreignKey:OrderID"`
	TotalAmount     float64       `json:"totalAmount" gorm:"type:decimal(10,2);not null"`
	Status          OrderStatus   `json:"status" gorm:"type:enum('pending','confirmed','processing','shipped','delivered','cancelled');default:'pending'"`
	ShippingAddress string        `json:"shippingAddress" gorm:"type:json"` // JSON string untuk Address struct
	PaymentMethod   string        `json:"paymentMethod" gorm:"size:50"`
	PaymentStatus   PaymentStatus `json:"paymentStatus" gorm:"type:enum('pending','paid','failed','refunded');default:'pending'"`
	User            User          `json:"user" gorm:"foreignKey:UserID"`
	CreatedAt       time.Time     `json:"createdAt"`
	UpdatedAt       time.Time     `json:"updatedAt"`
}

type OrderItem struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	OrderID   uint    `json:"orderId" gorm:"not null;index"`
	ProductID uint    `json:"productId" gorm:"not null;index"`
	Quantity  int     `json:"quantity" gorm:"not null"`
	Price     float64 `json:"price" gorm:"type:decimal(10,2);not null"`
	Product   Product `json:"product" gorm:"foreignKey:ProductID"`
}

type OrderStatus string

const (
	OrderPending    OrderStatus = "pending"
	OrderConfirmed  OrderStatus = "confirmed"
	OrderProcessing OrderStatus = "processing"
	OrderShipped    OrderStatus = "shipped"
	OrderDelivered  OrderStatus = "delivered"
	OrderCancelled  OrderStatus = "cancelled"
)

type PaymentStatus string

const (
	PaymentPending  PaymentStatus = "pending"
	PaymentPaid     PaymentStatus = "paid"
	PaymentFailed   PaymentStatus = "failed"
	PaymentRefunded PaymentStatus = "refunded"
)

type Address struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	State   string `json:"state"`
	ZipCode string `json:"zipCode"`
	Country string `json:"country"`
	Phone   string `json:"phone"`
}

// Helper function to convert Address to JSON string
func (a *Address) ToJSON() (string, error) {
	bytes, err := json.Marshal(a)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// Helper function to parse JSON string to Address
func (a *Address) FromJSON(jsonStr string) error {
	return json.Unmarshal([]byte(jsonStr), a)
}
