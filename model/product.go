package model

import (
	"time"
)

type Product struct {
	ID             uint                   `json:"id" gorm:"primaryKey"`
	Name           string                 `json:"name" gorm:"not null"`
	Description    string                 `json:"description"`
	Price          float64                `json:"price" gorm:"not null"`
	Category       string                 `json:"category" gorm:"not null"` // smartphone, laptop, kitchen, etc.
	Brand          string                 `json:"brand" gorm:"not null"`
	Specifications map[string]interface{} `json:"specifications" gorm:"type:jsonb"`
	Stock          int                    `json:"stock" gorm:"default:0"`
	Images         []string               `json:"images" gorm:"type:text[]"`
	Rating         float64                `json:"rating" gorm:"default:0"`
	Discount       float64                `json:"discount" gorm:"default:0"`
	IsFeatured     bool                   `json:"is_featured" gorm:"default:false"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type ProductResponse struct {
	ID             uint                   `json:"id"`
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	Price          float64                `json:"price"`
	Category       string                 `json:"category"`
	Brand          string                 `json:"brand"`
	Specifications map[string]interface{} `json:"specifications"`
	Stock          int                    `json:"stock"`
	Images         []string               `json:"images"`
	Rating         float64                `json:"rating"`
	Discount       float64                `json:"discount"`
	IsFeatured     bool                   `json:"is_featured"`
	FinalPrice     float64                `json:"final_price"`
}

type FilterRequest struct {
	Category string   `form:"category"`
	Brands   []string `form:"brands[]"`
	MinPrice float64  `form:"min_price"`
	MaxPrice float64  `form:"max_price"`
	Search   string   `form:"search"`
	SortBy   string   `form:"sort_by"` // price_asc, price_desc, newest, rating, name
	InStock  bool     `form:"in_stock"`
	Discount bool     `form:"discount"`
	Featured bool     `form:"featured"`
	Page     int      `form:"page" binding:"min=1"`
	Limit    int      `form:"limit" binding:"min=1,max=50"`
}

type FilterResponse struct {
	Success    bool              `json:"success"`
	Data       []ProductResponse `json:"data"`
	Pagination PaginationInfo    `json:"pagination"`
	Filters    FilterInfo        `json:"filters"`
}

type PaginationInfo struct {
	CurrentPage int  `json:"current_page"`
	TotalPages  int  `json:"total_pages"`
	TotalItems  int  `json:"total_items"`
	HasNext     bool `json:"has_next"`
	HasPrev     bool `json:"has_prev"`
}

type FilterInfo struct {
	Applied   FilterRequest    `json:"applied"`
	Available AvailableFilters `json:"available"`
}

type AvailableFilters struct {
	Brands     []string `json:"brands"`
	Categories []string `json:"categories"`
	MinPrice   float64  `json:"min_price"`
	MaxPrice   float64  `json:"max_price"`
}
