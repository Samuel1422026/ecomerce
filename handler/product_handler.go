// handler/product_handler.go
package handler

import (
	"net/http"
	"strconv"

	"ecomorce/model"
	"ecomorce/repository"
	"ecomorce/utils"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productRepo *repository.ProductRepository
}

func NewProductHandler(productRepo *repository.ProductRepository) *ProductHandler {
	return &ProductHandler{
		productRepo: productRepo,
	}
}

// GetProducts returns paginated and filtered products
func (h *ProductHandler) GetProducts(c *gin.Context) {
	page, limit := utils.GetPaginationParams(c)
	category := c.Query("category")
	search := c.Query("search")
	sort := c.DefaultQuery("sort", "createdAt")

	products, total, err := h.productRepo.FindAll(page, limit, category, search, sort)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch products", "DATABASE_ERROR")
		return
	}

	meta := utils.CalculatePaginationMeta(page, limit, total) // Sekarang return utils.Meta
	utils.PaginatedResponse(c, http.StatusOK, "Products fetched successfully", products, meta)
}

// GetProduct returns a single product by ID
func (h *ProductHandler) GetProduct(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", "INVALID_PRODUCT_ID")
		return
	}

	product, err := h.productRepo.FindByID(uint(productID))
	if err != nil {
		utils.NotFoundResponse(c, "Product")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product fetched successfully", product)
}

// CreateProduct creates a new product (Admin only)
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product data", "VALIDATION_ERROR")
		return
	}

	if err := h.productRepo.Create(&product); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create product", "CREATE_PRODUCT_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Product created successfully", product)
}

// UpdateProduct updates an existing product (Admin only)
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", "INVALID_PRODUCT_ID")
		return
	}

	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product data", "VALIDATION_ERROR")
		return
	}

	product.ID = uint(productID)
	if err := h.productRepo.Update(&product); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update product", "UPDATE_PRODUCT_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product updated successfully", product)
}

// DeleteProduct deletes a product (Admin only)
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", "INVALID_PRODUCT_ID")
		return
	}

	if err := h.productRepo.Delete(uint(productID)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete product", "DELETE_PRODUCT_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product deleted successfully", nil)
}

// SearchProducts searches products by query
func (h *ProductHandler) SearchProducts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Search query is required", "MISSING_QUERY")
		return
	}

	page, limit := utils.GetPaginationParams(c)
	products, total, err := h.productRepo.SearchProducts(query, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to search products", "SEARCH_ERROR")
		return
	}

	meta := utils.CalculatePaginationMeta(page, limit, total) // Sekarang return utils.Meta
	utils.PaginatedResponse(c, http.StatusOK, "Search completed successfully", products, meta)
}

// GetCategories returns all product categories
func (h *ProductHandler) GetCategories(c *gin.Context) {
	categories, err := h.productRepo.GetCategories()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch categories", "DATABASE_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Categories fetched successfully", categories)
}
