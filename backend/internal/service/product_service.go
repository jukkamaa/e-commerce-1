package service

import (
	"context"                   // pass context to repo methods
	"ecommerce/internal/domain" // Domain types
)

// ProductRepository defines what the service needs from the repo.
// Principle: depend on interfaces, not concrete implementations.
type ProductRepository interface {
	List(ctx context.Context, filter domain.ProductFilter) ([]domain.Product, error) // List products.
	GetByID(ctx context.Context, id string) (*domain.Product, error)                 // Get one product.
	ListBrands(ctx context.Context) ([]string, error)                                // List all product brands.
	GetSuggestions(ctx context.Context, prefix string) ([]string, error)            // Get search autocomplete suggestions.
}

// ProductService implements product-related use-cases.
// Principle: service orchestrates validation/business rules, then calls repo.
type ProductService struct {
	repo ProductRepository // Interface dependency to data layer.
}

// NewProductService creates a new ProductService.
// Principle: inject dependencies at startup.
func NewProductService(repo ProductRepository) *ProductService {
	return &ProductService{repo: repo} // Store repo in service.
}

// List lists products with a filter.
// Principle: this is where you add business rules (e.g hide out-of-stock).
func (s *ProductService) List(ctx context.Context, filter domain.ProductFilter) ([]domain.Product, error) {
	// Example business rule: ensure default limit if not set? (Implementation specific)
	return s.repo.List(ctx, filter) // Forward call to repo.
}

// GetByID returns a product by ID.
// Principles: this is where you add rules (e.g permission checks).
func (s *ProductService) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	return s.repo.GetByID(ctx, id) // Forward call to repo.
}

// ListBrands returns a list of distinct product brands.
func (s *ProductService) ListBrands(ctx context.Context) ([]string, error) {
	return s.repo.ListBrands(ctx)
}

// GetSuggestions returns autocomplete search suggestions.
func (s *ProductService) GetSuggestions(ctx context.Context, prefix string) ([]string, error) {
	return s.repo.GetSuggestions(ctx, prefix)
}
