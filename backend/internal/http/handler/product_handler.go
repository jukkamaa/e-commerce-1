package handler

import (
	"net/http" // HTTP status codes.
	"strconv"  // String-to-int conversion for query params.

	"ecommerce/internal/service" // Business logic layer.
	"github.com/gin-gonic/gin"   // Gin context.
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
	limitStr := c.Query("limit") // Read optional "limit" query param.
	limit := 50                  // Default limit.

	if limitStr != "" { // If user provided limit...
		if v, err := strconv.Atoi(limitStr); err == nil { // Try converting to int.
			limit = v // Use parsed value if valid.
		}
	}

	// Call service with request context (supports cancellation/timeouts).
	items, err := h.svc.List(c.Request.Context(), limit)
	if err != nil { // If service fails, return 500.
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