package domain // Domain models (pure “business objects”).

import "time" // Time fields for created/updated timestamps.

// Product is the domain representation of a product.
// Principle: domain models are “what the system knows”, independent of HTTP or DB specifics.
type Product struct {
	ID          string         `json:"id"`           			// UUID as string for JSON convenience.
	Name        string         `json:"name"`         			// Product name.
	Description string         `json:"description"`  			// Product description.
	Price       string         `json:"price"`        			// Store numeric as string (avoids float rounding issues).
	StockQty    int            `json:"stock_qty"`    			// Inventory quantity.
	CategoryID  *string        `json:"category_id,omitempty"` 	// Optional category reference.
	Brand       *string        `json:"brand,omitempty"`       	// Optional brand.
	Attributes  map[string]any `json:"attributes"`   			// Flexible attributes (jsonb in DB).
	CreatedAt   time.Time      `json:"created_at"`   			// Creation timestamp.
	UpdatedAt   time.Time      `json:"updated_at"`   			// Update timestamp.
}
