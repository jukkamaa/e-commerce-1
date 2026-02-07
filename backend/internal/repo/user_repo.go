package repo

import (
	"context"
	"errors"

	"ecommerce/internal/domain" // Domain types.
	"github.com/jackc/pgx/v5"   // For pgx errors like ErrNoRows.
	"github.com/jackc/pgx/v5/pgxpool" // DB pool.
)

// UserRepo provides DB operations for users.
// Principle: keep SQL in repo; service shouldn't know SQL.
type UserRepo struct {
	pool *pgxpool.Pool // Shared DB pool.
}

// NewUserRepo constructs repo with pool injected.
func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool} // Store pool.
}

// Create inserts a new user and returns created user ID.
// Principle: return the generated UUID from DB
func (r *UserRepo) Create(ctx context.Context, email string, passwordHash *string, role string) (string, error) {

		var id string // Variable to store returned ID.

		// Insert user row and return ID.
		err := r.pool.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, role)
			VALUES ($1, $2, $3)
			RETURNING id
		`, email, passwordHash, role).Scan(&id) // Scan returned id into variable.

		if err != nil { // If insert fails (e.g unique violation), return error.
			return "", err	
		}
		return id, nil // Return created user id.
}

// GetByEmail fetches user by email (needed for login).
func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User // We'll scan fields into this.

	// Query user row by email.
	err := r.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, role, is_email_verified, created_at, updated_at
		FROM users
		WHERE email = $1
	`, email).Scan( // Scan maps data to the domain.User struct
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.IsEmailVerified,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err != nil { // Handle not found vs other errors.
		if errors.Is(err, pgx.ErrNoRows) { // If no row found...
			return nil, ErrNotFound        // ...map to our sentinel ErrNotFound.
		}
		return nil, err // Otherwise return raw error.
	}

	return &u, nil // Return pointer to user.
}

// GetByID fetches user by id (used by /me).
func (r *UserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var u domain.User // destination struct

	err := r.pool.QueryRow(ctx, `
		SELECT id, email, NULL::text as password_hash, role, is_email_verified, created_at, updated_at
		FROM users
		WHERE id = $1
	`, id).Scan( // Scan maps data to the domain.User struct
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.IsEmailVerified,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err != nil { // Handle not found vs other errors.
		if errors.Is(err, pgx.ErrNoRows) { // If no row found...
			return nil, ErrNotFound        // ...map to our sentinel ErrNotFound.
		}
		return nil, err // Otherwise return raw error.
	}

	return &u, nil // Return pointer to user.
}