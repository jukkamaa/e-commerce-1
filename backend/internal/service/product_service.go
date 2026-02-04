package service

import (
	"context"	// pass context to repo methods
	"ecommerce/internal/domain" // Domain types
)

// ProductRepository defines what the service needs from the repo.
// Principle: depend on interfaces, not concrete implementations.
type ProductRepository interface {
	List(ctx context.Context, limit int) ([]domain.Product, error)		// List products.
	GetByID(ctx context.Context, id string) (*domain.Product, error)	// Get one product.
}

// ProductService implements product-related use-cases.
// Principle: service orchestrates validation/business rules, then calls repo.
type ProductService struct {
	repo ProductRepository // Interface depedency to data layer.
}

// NewProductService creates a new ProductService.
// Principle: inject dependecies at startup.
func NewProductService(repo ProductRepository) *ProductService {
	return &ProductService{repo: repo} // Store repo in service.
}

// List lists products with a limit.
// Principle: this is where you add business rules (e.g hide out-of-stock).
func (s *ProductService) List(ctx context.Context, limit int) ([]domain.Product, error) {
	return s.repo.List(ctx, limit) // Forward call to repo for now.
}

// GetByID returns a product by ID.
// Principles: this is where you add rules (e.g permission checks).
func (s *ProductService) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	return s.repo.GetByID(ctx, id) // Forward call to repo.
}