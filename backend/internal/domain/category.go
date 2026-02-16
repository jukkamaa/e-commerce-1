package domain

import "time"

// Category represents a product category.
// Principle: Categories help organize products for easier browsing.
type Category struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	ParentID  *string   `json:"parent_id,omitempty"` // Nullable for root categories.
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
