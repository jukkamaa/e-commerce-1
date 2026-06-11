package handler

import (
	"errors" // Added for error checking
	"net/http"
	"strconv"

	"ecommerce/internal/domain"
	"ecommerce/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ProductHandler holds dependencies for product endpoints.
type ProductHandler struct {
	svc *service.ProductService
}

// NewProductHandler constructs a ProductHandler.
func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// List handles GET /products.
func (h *ProductHandler) List(c *gin.Context) {
	var filter domain.ProductFilter

	// Match the frontend query parameter names
	filter.CategoryID = c.Query("category_id")
	filter.Query = c.Query("q")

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

	// Capture sort parameter
	filter.Sort = c.Query("sort")

	// Capture brand and min_rating parameters
	filter.Brand = c.Query("brand")
	if minRatingStr := c.Query("min_rating"); minRatingStr != "" {
		if v, err := strconv.ParseFloat(minRatingStr, 64); err == nil {
			filter.MinRating = v
		}
	}

	items, err := h.svc.List(c.Request.Context(), filter)
	if err != nil {
		// Technical errors get 500
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list products"})
		return
	}

	// Returning a wrapped object allows for future metadata like "total_count"
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// GetByID handles GET /products/:id.
func (h *ProductHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id format"})
		return
	}

	p, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		// Elite level: Check specifically for domain.ErrNotFound
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}

		// Real database or connection errors get 500
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, p)
}

// ListBrands handles GET /products/brands.
func (h *ProductHandler) ListBrands(c *gin.Context) {
	brands, err := h.svc.ListBrands(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list brands"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": brands})
}

// GetSuggestions handles GET /products/suggestions.
func (h *ProductHandler) GetSuggestions(c *gin.Context) {
	q := c.Query("q")
	if q == "" {
		c.JSON(http.StatusOK, gin.H{"items": []string{}})
		return
	}
	suggestions, err := h.svc.GetSuggestions(c.Request.Context(), q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get suggestions"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": suggestions})
}
