// Purpose: SQL-queries for products
package repo

import (
	"context" // For query context.
	"errors"  // For sentinel errors.
	"fmt"

	"ecommerce/internal/domain" // Domain model types

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool" // DB pool
)

// ProductRepo contains the DB pool and provides product queries.
// Principle: repos hide SQL details from the service layer.
type ProductRepo struct {
	pool *pgxpool.Pool // Shared connection pool.
}

// NewProductRepo creates a new repo instance.
// Principle: dependency injection (pool provided by main at startup)
func NewProductRepo(pool *pgxpool.Pool) *ProductRepo {
	return &ProductRepo{pool: pool} // Store pool inside repo.
}

// List returns products based on provided filters (search, price, category).
// Principle: Dynamic SQL building allows flexible searching while preventing SQL injection.
func (r *ProductRepo) List(ctx context.Context, filter domain.ProductFilter) ([]domain.Product, error) {

	// Base query: price::text ensures numeric precision is kept as string in Go.
	// COALESCE with json_agg retrieves related product_images as a single JSON array per product.
	query := `
		SELECT 
			p.id, p.name, p.description, p.price::text, p.stock_qty, p.category_id, p.brand, p.attributes, 
			COALESCE(
				(
					SELECT json_agg(json_build_object('id', pi.id, 'url', pi.url, 'is_main', (pi.sort_order = 0))) 
					FROM product_images pi 
					WHERE pi.product_id = p.id
				), 
				'[]'::json
			) AS images,
			p.created_at, p.updated_at
		FROM products p
		WHERE 1=1`

	var args []interface{}
	argID := 1

	// Dynamic Filtering logic:
	// Only append conditions if the user provided a value.

	// Filter by category
	if filter.CategoryID != "" {
		query += fmt.Sprintf(" AND p.category_id = $%d", argID)
		args = append(args, filter.CategoryID)
		argID++
	}

	// Filter by minimum price
	if filter.MinPrice > 0 {
		query += fmt.Sprintf(" AND p.price >= $%d", argID)
		args = append(args, filter.MinPrice)
		argID++
	}

	// Filter by Maximum price
	if filter.MaxPrice > 0 {
		query += fmt.Sprintf(" AND p.price <= $%d", argID)
		args = append(args, filter.MaxPrice)
		argID++
	}

	// Partial match search (name or description)
	if filter.Query != "" {
		// Use ILIKE for case-insensive search.
		query += fmt.Sprintf(" AND (p.name ILIKE $%d OR p.description ILIKE $%d)", argID, argID)
		args = append(args, "%"+filter.Query+"%")
		argID++
	}

	// Sort order
	switch filter.Sort {
	case "price_asc":
		query += " ORDER BY p.price ASC"
	case "price_desc":
		query += " ORDER BY p.price DESC"
	default:
		// Default to newest
		query += " ORDER BY p.created_at DESC"
	}

	// Execute the dynamic query
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("repo query failed: %w", err)
	}
	defer rows.Close()
	out := []domain.Product{}
	for rows.Next() {
		var p domain.Product

		// pgx handles scanning directly into map[string]any for JSONB columns!
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Price, &p.StockQty, &p.CategoryID, &p.Brand, &p.Attributes, &p.Images, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("repo scan failed: %w", err)
		}
		out = append(out, p)
	}

	return out, rows.Err()

}

// GetByID returns a single product by its ID.
// Principle: Mapping DB-specific errors to domain errors decouples layers.
func (r *ProductRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	row := r.pool.QueryRow(ctx, `
        SELECT 
			p.id, p.name, p.description, p.price::text, p.stock_qty, p.category_id, p.brand, p.attributes,
			COALESCE(
				(
					SELECT json_agg(json_build_object('id', pi.id, 'url', pi.url, 'is_main', (pi.sort_order = 0))) 
					FROM product_images pi 
					WHERE pi.product_id = p.id
				), 
				'[]'::json
			) AS images,
			p.created_at, p.updated_at
        FROM products p
        WHERE p.id = $1
    `, id)

	var p domain.Product
	err := row.Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.StockQty,
		&p.CategoryID, &p.Brand, &p.Attributes, &p.Images, &p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		// Here we map the database error to our custom sentinel error
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound // Using the reusable error value
		}
		return nil, fmt.Errorf("repo scan failed: %w", err)
	}

	return &p, nil
}
