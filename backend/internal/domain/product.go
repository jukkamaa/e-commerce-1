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
	
	// Weight and dimensions in metric units (kilograms and centimeters)
	WeightMetric *float64 `json:"weight_metric,omitempty"` // Weight in kilograms. Optional.
	WidthMetric  *float64 `json:"width_metric,omitempty"`  // Width in centimeters. Optional.
	HeightMetric *float64 `json:"height_metric,omitempty"` // Height in centimeters. Optional.
	DepthMetric  *float64 `json:"depth_metric,omitempty"`  // Depth in centimeters. Optional.

	// Weight and dimensions in imperial units (pounds and inches)
	WeightImperial *float64 `json:"weight_imperial,omitempty"` // Weight in pounds. Optional.
	WidthImperial  *float64 `json:"width_imperial,omitempty"`  // Width in inches. Optional.
	HeightImperial *float64 `json:"height_imperial,omitempty"` // Height in inches. Optional.
	DepthImperial  *float64 `json:"depth_imperial,omitempty"`  // Depth in inches. Optional.

	// Average customer rating computed dynamically from reviews
	AvgRating float64 `json:"avg_rating"` // Average customer rating (scale 1-5).

	Images    []ProductImage `json:"images"`     // Array of image objects.
	CreatedAt time.Time      `json:"created_at"` // Creation timestamp.
	UpdatedAt time.Time      `json:"updated_at"` // Update timestamp.
}

// ProductFilter defines the available search and filter criteria.
// This is used to build dynamic SQL queries based on URL parameters.
type ProductFilter struct {
	CategoryID string
	MinPrice   float64
	MaxPrice   float64
	Query      string // Used for searching by name or description.
	Sort       string // "price_asc", "price_desc", "newest"
	Brand      string // Filter by brand name
	MinRating  float64 // Filter by minimum average customer rating (e.g. 4.0+)
}
