// Purpose: SQL-queries for products
package repo

import (
	"context" // For query context.
	"errors"  // For sentinel errors.

	"ecommerce/internal/domain" // Domain model types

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

// List returns latest product up to a limit.
// Principle: keep SQL in repo and return domain structs.
func (r *ProductRepo) List(ctx context.Context, limit int) ([]domain.Product, error) {

	if limit <= 0 || limit > 200 { // Validate limit: prevent abuse and silly values.
		limit = 50 // default limit if invalid
	}

	// Execute SQL query: get coumns matching domain.Product fields.
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, description, price::text, stock_qty, category_id, brand, attributes, created_at, updated_at
		FROM products
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)

	if err != nil { // If query fails, return error
		return nil, err
	}

	defer rows.Close() // Always close rows to free resources!

	out := make([]domain.Product, 0, limit) // Pre-allocate slice capacity.
	for rows.Next() {                       // Loop through each row returned.

		var p domain.Product // Create a product variable to scan into.

		// Scan DB columns into struct fields.
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Price, &p.StockQty, &p.CategoryID, &p.Brand, &p.Attributes, &p.CreatedAt, &p.UpdatedAt,
		); err != nil { // If scan fails, return error
			return nil, err
		}

		out = append(out, p) // Add product to output slice.
	}

	return out, rows.Err() // Return results and any iteration error.
}

// GetByID returns a single product by its ID.
// Principle: repo returns domain model or error.
func (r *ProductRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {

	// QueryRow returns a single row (or error on Scan)
	row := r.pool.QueryRow(ctx, `
		SELECT id, name, description, price::text, stock_qtym category_id, brand, attributes, created_at, updated_at
		FROM products
		WHERE id = $1
	`, id)

	var p domain.Product // Create product struct for scanning.
	if err := row.Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.StockQty,
		&p.CategoryID, &p.Brand, &p.Attributes, &p.CreatedAt, &p.UpdatedAt,
	); err != nil { // If not found or scan error occurs, return it.
		return nil, err
	}

	return &p, nil // Return pointer to product.
}

// ErrNotFound is a common sentinel error.
var ErrNotFound = errors.New("not found") // Declares a reusable error value.
