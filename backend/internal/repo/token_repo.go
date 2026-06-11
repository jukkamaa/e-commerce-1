package repo

import (
	"context" // Context for DB operations.
	"errors"  // Sentinel error checks.
	"time"    // Expiration timestamps.

	"ecommerce/internal/domain" // Domain types

	"github.com/jackc/pgx/v5"         // ErrNoRows
	"github.com/jackc/pgx/v5/pgxpool" // Pool
)

// TokenRepo manages refresh token persistence.
// Principle: store only hashed refresh tokens (never raw token).
type TokenRepo struct {
	pool *pgxpool.Pool // Shared DB pool.
}

// NewTokenRepo constructs a TokenRepo.
func NewTokenRepo(pool *pgxpool.Pool) *TokenRepo {
	return &TokenRepo{pool: pool} // Save pool.
}

// Create stores a refresh token hash in DB and returns its row id.
// replacedBy can be nil now; used during rotation.
func (r *TokenRepo) Create(ctx context.Context, userID string, tokenHash string, expiresAt time.Time, replacedBy *string) (string, error) {
	var id string // Resulting refresh_tokens.id

	// Insert refresh token record.
	err := r.pool.QueryRow(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at, replaced_by)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, userID, tokenHash, expiresAt, replacedBy).Scan(&id)

	if err != nil { // Return error if insert fails.
		return "", err
	}
	return id, nil // Return row id.
}

// FindActiveByHash finds a refresh token record by hash that is not revoked and not expired.
func (r *TokenRepo) FindActiveByHash(ctx context.Context, tokenHash string) (string, string, time.Time, error) {
	var id string           // refresh_tokens.id
	var userID string       // refresh_tokens.user_id
	var expiresAt time.Time // refresh_tokens.expires_at

	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, expires_at
		FROM refresh_tokens
		WHERE token_hash = $1
		  AND revoked_at IS NULL
		  AND expires_at > now()
	`, tokenHash).Scan(&id, &userID, &expiresAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", time.Time{}, domain.ErrNotFound
		}
		return "", "", time.Time{}, err
	}

	return id, userID, expiresAt, nil
}

// TokenRecord represents a raw token row.
type TokenRecord struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

// FindByHash finds a refresh token record by hash, even if revoked.
func (r *TokenRepo) FindByHash(ctx context.Context, tokenHash string) (*TokenRecord, error) {
	var t TokenRecord
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, expires_at, revoked_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`, tokenHash).Scan(&t.ID, &t.UserID, &t.ExpiresAt, &t.RevokedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &t, nil
}

// RevokeAllForUser revokes all refresh tokens for a user (Security Alert).
func (r *TokenRepo) RevokeAllForUser(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = now()
		WHERE user_id = $1 AND revoked_at IS NULL
	`, userID)
	return err
}

// Revoke marks a refresh token row as revoked (logout).
func (r *TokenRepo) Revoke(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = now()
		WHERE id = $1
	`, id)
	return err
}

// RevokeAndRotate revokes old token and links it to new token id (rotation).
func (r *TokenRepo) RevokeAndRotate(ctx context.Context, oldID string, newID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = now(),
		    replaced_by = $2
		WHERE id = $1
	`, oldID, newID)
	return err
}

// BlacklistAccessToken records a revoked access token's JTI.
func (r *TokenRepo) BlacklistAccessToken(ctx context.Context, jti string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO revoked_tokens (jti, expires_at)
		VALUES ($1, $2)
		ON CONFLICT (jti) DO NOTHING
	`, jti, expiresAt)
	return err
}

// IsAccessTokenBlacklisted checks if an access token's JTI has been revoked.
func (r *TokenRepo) IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM revoked_tokens
			WHERE jti = $1
		)
	`, jti).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

