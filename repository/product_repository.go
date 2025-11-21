package repository

import (
	"ecomorce/model"
	"strings"

	"gorm.io/gorm"
)

type ProductRepository interface {
	FilterProducts(filter model.FilterRequest) ([]model.ProductResponse, int64, error)
	GetFilterOptions() (model.AvailableFilters, error)
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) FilterProducts(filter model.FilterRequest) ([]model.ProductResponse, int64, error) {
	var products []model.Product
	var total int64

	query := r.db.Model(&model.Product{})

	// Apply filters
	query = applyFilters(query, filter)

	// Get total count for pagination
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	query = applySorting(query, filter.SortBy)

	// Apply pagination
	offset := (filter.Page - 1) * filter.Limit
	query = query.Offset(offset).Limit(filter.Limit)

	// Execute query
	if err := query.Find(&products).Error; err != nil {
		return nil, 0, err
	}

	// Convert to response format
	productResponses := make([]model.ProductResponse, len(products))
	for i, product := range products {
		productResponses[i] = toProductResponse(product)
	}

	return productResponses, total, nil
}

func applyFilters(query *gorm.DB, filter model.FilterRequest) *gorm.DB {
	// Category filter
	if filter.Category != "" {
		if filter.Category == "mobile" {
			query = query.Where("category IN ?", []string{"smartphone", "tablet"})
		} else if filter.Category == "computer" {
			query = query.Where("category IN ?", []string{"laptop", "desktop"})
		} else {
			query = query.Where("category = ?", filter.Category)
		}
	}

	// Brand filter
	if len(filter.Brands) > 0 {
		query = query.Where("brand IN ?", filter.Brands)
	}

	// Price range filter
	if filter.MinPrice > 0 {
		query = query.Where("price >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		query = query.Where("price <= ?", filter.MaxPrice)
	}

	// Search filter
	if filter.Search != "" {
		searchTerm := "%" + strings.ToLower(filter.Search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(brand) LIKE ?",
			searchTerm, searchTerm, searchTerm)
	}

	// Stock filter
	if filter.InStock {
		query = query.Where("stock > 0")
	}

	// Discount filter
	if filter.Discount {
		query = query.Where("discount > 0")
	}

	// Featured filter
	if filter.Featured {
		query = query.Where("is_featured = ?", true)
	}

	return query
}

func applySorting(query *gorm.DB, sortBy string) *gorm.DB {
	switch sortBy {
	case "price_asc":
		return query.Order("price ASC")
	case "price_desc":
		return query.Order("price DESC")
	case "newest":
		return query.Order("created_at DESC")
	case "rating":
		return query.Order("rating DESC")
	case "name":
		return query.Order("name ASC")
	default:
		return query.Order("created_at DESC")
	}
}

func toProductResponse(product model.Product) model.ProductResponse {
	finalPrice := product.Price * (1 - product.Discount/100)

	return model.ProductResponse{
		ID:             product.ID,
		Name:           product.Name,
		Description:    product.Description,
		Price:          product.Price,
		Category:       product.Category,
		Brand:          product.Brand,
		Specifications: product.Specifications,
		Stock:          product.Stock,
		Images:         product.Images,
		Rating:         product.Rating,
		Discount:       product.Discount,
		IsFeatured:     product.IsFeatured,
		FinalPrice:     finalPrice,
	}
}

func (r *productRepository) GetFilterOptions() (model.AvailableFilters, error) {
	var filters model.AvailableFilters

	// Get distinct brands
	if err := r.db.Model(&model.Product{}).Distinct("brand").Pluck("brand", &filters.Brands).Error; err != nil {
		return filters, err
	}

	// Get distinct categories
	if err := r.db.Model(&model.Product{}).Distinct("category").Pluck("category", &filters.Categories).Error; err != nil {
		return filters, err
	}

	// Get price range
	var priceStats struct {
		MinPrice float64
		MaxPrice float64
	}
	if err := r.db.Model(&model.Product{}).Select("MIN(price) as min_price, MAX(price) as max_price").Scan(&priceStats).Error; err != nil {
		return filters, err
	}

	filters.MinPrice = priceStats.MinPrice
	filters.MaxPrice = priceStats.MaxPrice

	return filters, nil
}
