package repo

import (
	"context"
	"errors"
	"time"

	"ecommerce/internal/domain" // Domain types.

	"github.com/jackc/pgx/v5"         // For pgx errors like ErrNoRows.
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
		SELECT id, email, password_hash, role, is_email_verified, totp_enabled, created_at, updated_at
		FROM users
		WHERE email = $1
	`, email).Scan( // Scan maps data to the domain.User struct
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.IsEmailVerified,
		&u.TOTPEnabled,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err != nil { // Handle not found vs other errors.
		if errors.Is(err, pgx.ErrNoRows) { // If no row found...
			return nil, domain.ErrNotFound // ...map to our sentinel ErrNotFound.
		}
		return nil, err // Otherwise return raw error.
	}

	return &u, nil // Return pointer to user.
}

// GetByID fetches user by id (used by /me).
func (r *UserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var u domain.User // destination struct

	err := r.pool.QueryRow(ctx, `
		SELECT id, email, NULL::text as password_hash, role, is_email_verified, totp_enabled, created_at, updated_at
		FROM users
		WHERE id = $1
	`, id).Scan( // Scan maps data to the domain.User struct
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.IsEmailVerified,
		&u.TOTPEnabled,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err != nil { // Handle not found vs other errors.
		if errors.Is(err, pgx.ErrNoRows) { // If no row found...
			return nil, domain.ErrNotFound // ...map to our sentinel ErrNotFound.
		}
		return nil, err // Otherwise return raw error.
	}

	return &u, nil // Return pointer to user.
}

// StorePasswordResetToken stores a generated token hash.
func (r *UserRepo) StorePasswordResetToken(ctx context.Context, userID string, tokenHash string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO password_resets (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, tokenHash, expiresAt)
	return err
}

// GetUserIDByResetToken finds a user ID by a valid reset token hash.
func (r *UserRepo) GetUserIDByResetToken(ctx context.Context, tokenHash string) (string, error) {
	var userID string
	err := r.pool.QueryRow(ctx, `
		SELECT user_id FROM password_resets
		WHERE token_hash = $1 AND expires_at > CURRENT_TIMESTAMP
		ORDER BY created_at DESC LIMIT 1
	`, tokenHash).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", domain.ErrNotFound
		}
		return "", err
	}
	return userID, nil
}

// UpdatePassword updates a user's password and invalidates tokens.
func (r *UserRepo) UpdatePassword(ctx context.Context, userID, newPasswordHash string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil { return err }
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "UPDATE users SET password_hash = $1 WHERE id = $2", newPasswordHash, userID)
	if err != nil { return err }

	_, err = tx.Exec(ctx, "DELETE FROM password_resets WHERE user_id = $1", userID)
	if err != nil { return err }

	return tx.Commit(ctx)
}

// StoreEmailVerificationToken stores a new verification token
func (r *UserRepo) StoreEmailVerificationToken(ctx context.Context, userID string, tokenHash string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO email_verifications (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, tokenHash, expiresAt)
	return err
}

// VerifyEmail marks a user as verified via token hash
func (r *UserRepo) VerifyEmail(ctx context.Context, tokenHash string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil { return err }
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
		SELECT user_id FROM email_verifications 
		WHERE token_hash = $1 AND expires_at > CURRENT_TIMESTAMP
	`, tokenHash).Scan(&userID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	}

	_, err = tx.Exec(ctx, "UPDATE users SET is_email_verified = true WHERE id = $1", userID)
	if err != nil { return err }

	_, err = tx.Exec(ctx, "DELETE FROM email_verifications WHERE user_id = $1", userID)
	if err != nil { return err }

	return tx.Commit(ctx)
}

// GetTOTPState retrieves the encrypted TOTP secret and enable flag for a user.
func (r *UserRepo) GetTOTPState(ctx context.Context, userID string) (encryptedSecret *string, enabled bool, err error) {
	err = r.pool.QueryRow(ctx, `
		SELECT totp_secret_encrypted, totp_enabled
		FROM users
		WHERE id = $1
	`, userID).Scan(&encryptedSecret, &enabled)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, domain.ErrNotFound
		}
		return nil, false, err
	}
	return encryptedSecret, enabled, nil
}

// UpdateTOTPSecret sets or updates the encrypted secret for a user.
func (r *UserRepo) UpdateTOTPSecret(ctx context.Context, userID string, encryptedSecret *string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users
		SET totp_secret_encrypted = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`, encryptedSecret, userID)
	return err
}

// UpdateTOTPEnabled toggles the 2FA activation flag for a user.
func (r *UserRepo) UpdateTOTPEnabled(ctx context.Context, userID string, enabled bool) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users
		SET totp_enabled = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`, enabled, userID)
	return err
}

