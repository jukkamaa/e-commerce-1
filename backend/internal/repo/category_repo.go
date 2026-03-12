package repo

import (
	"context"

	"ecommerce/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CategoryRepo database connection on the pool
type CategoryRepo struct {
	pool *pgxpool.Pool
}

func NewCategoryRepo(pool *pgxpool.Pool) *CategoryRepo {
	return &CategoryRepo{pool: pool}
}

func (r *CategoryRepo) List(ctx context.Context) ([]domain.Category, error) {

	// Prepping SQL query and executing it.
	rows, err := r.pool.Query(ctx, "SELECT id, name, parent_id FROM categories ORDER BY name ASC")

	// If there is any errors executing query
	if err != nil {
		return nil, err
	}

	// Closing connection when function is done.
	defer rows.Close()

	// Creating empty list for categories
	categories := []domain.Category{}

	// Looping every row
	for rows.Next() {

		// Temporary object.
		var c domain.Category

		// Reading columns values to the object fields.
		if err := rows.Scan(&c.ID, &c.Name, &c.ParentID); err != nil {
			return nil, err // return error if any
		}

		// Adding to the category list.
		categories = append(categories, c)
	}

	// Returning category list or errors
	return categories, rows.Err()
}
