package repo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OAuthAccount struct {
	ID             string
	UserID         string
	Provider       string
	ProviderUserID string
}

type OAuthAccountRepo struct {
	pool *pgxpool.Pool
}

func NewOAuthAccountRepo(pool *pgxpool.Pool) *OAuthAccountRepo {
	return &OAuthAccountRepo{pool: pool}
}

/*
FindUserIDByProvider returns local user_id if oauth account exists.
*/
func (r *OAuthAccountRepo) FindUserIDByProvider(
	ctx context.Context,
	provider string,
	providerUserID string,
) (string, error) {

	var userID string
	err := r.pool.QueryRow(ctx, `
		SELECT user_id
		FROM oauth_accounts
		WHERE provider = $1 AND provider_user_id = $2
	`, provider, providerUserID).Scan(&userID)

	return userID, err
}

/*
Create links a user to an oauth provider.
*/
func (r *OAuthAccountRepo) Create(
	ctx context.Context,
	userID string,
	provider string,
	providerUserID string,
) error {

	_, err := r.pool.Exec(ctx, `
		INSERT INTO oauth_accounts (user_id, provider, provider_user_id)
		VALUES ($1, $2, $3)
	`, userID, provider, providerUserID)

	return err
}