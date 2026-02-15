package handler

import (
	"net/http" // HTTP status codes.
	"strconv"  // String-to-int conversion for query params.

	"ecommerce/internal/domain"  // Domain types
	"ecommerce/internal/service" // Business logic layer.

	"github.com/gin-gonic/gin" // Gin context.
)

// ProductHandler holds dependecies for product endpoints.
// Principle: handlers are thin; they parse input and call the service.
type ProductHandler struct {
	svc *service.ProductService // Service dependency for business logic.
}

// NewProductHandler constructs a ProductHandler.
// Principle: inject dependencies at startup.
func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc} // Store service in handler.
}

// List handles GET /products.
// Principle: parse query -> call service -> return JSON.
func (h *ProductHandler) List(c *gin.Context) {
	// Parse query parameters into domain.ProductFilter
	var filter domain.ProductFilter

	filter.CategoryID = c.Query("category_id")
	filter.Query = c.Query("q") // "q" is standard for search queries

	if minPriceStr := c.Query("min_price"); minPriceStr != "" {
		if v, err := strconv.ParseFloat(minPriceStr, 64); err == nil {
			filter.MinPrice = v
		}
	}

	if maxPriceStr := c.Query("max_price"); maxPriceStr != "" {
		if v, err := strconv.ParseFloat(maxPriceStr, 64); err == nil {
			filter.MaxPrice = v
		}
	}

	// Call service with request context (supports cancellation/timeouts).
	items, err := h.svc.List(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list products"})
		return // Stop further execution.
	}

	// Return items in a predictable JSON envelope.
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// GetByID handles GET /products/:id.
// Principle: read path param -> call service -> return JSON.
func (h *ProductHandler) GetByID(c *gin.Context) {
	id := c.Param("id") // Get path parameter "id".

	// Call service to fetch product by id.
	p, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil { // If not found or error, return 404 for now.
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	// Return the product JSON.
	c.JSON(http.StatusOK, p)
}
