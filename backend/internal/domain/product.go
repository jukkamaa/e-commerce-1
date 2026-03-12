package domain // Domain models (pure “business objects”).

import (
	"errors" // For defining standard domain errors
	"time"   // Time fields for created/updated timestamps.
)

// Standard domain errors
var (
	ErrNotFound = errors.New("resource not found")
	ErrInternal = errors.New("internal system error")
)

// ProductImage represents a single image URL attached to a product
type ProductImage struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	IsMain bool   `json:"is_main"`
}

// Product is the domain representation of a product.
// Principle: domain models are “what the system knows”, independent of HTTP or DB specifics.
type Product struct {
	ID          string         `json:"id"`                    // UUID as string for JSON convenience.
	Name        string         `json:"name"`                  // Product name.
	Description string         `json:"description"`           // Product description.
	Price       string         `json:"price"`                 // Store numeric as string (avoids float rounding issues).
	StockQty    int            `json:"stock_qty"`             // Inventory quantity.
	CategoryID  *string        `json:"category_id,omitempty"` // Optional category reference.
	Brand       *string        `json:"brand,omitempty"`       // Optional brand.
	Attributes  map[string]any `json:"attributes"`            // Flexible attributes (jsonb in DB).
	Images      []ProductImage `json:"images"`                // Array of image objects.
	CreatedAt   time.Time      `json:"created_at"`            // Creation timestamp.
	UpdatedAt   time.Time      `json:"updated_at"`            // Update timestamp.
}

// ProductFilter defines the available search and filter criteria.
// This is used to build dynamic SQL queries based on URL parameters.
type ProductFilter struct {
	CategoryID string
	MinPrice   float64
	MaxPrice   float64
	Query      string // Used for searching by name or description.
	Sort       string // "price_asc", "price_desc", "newest"
}
