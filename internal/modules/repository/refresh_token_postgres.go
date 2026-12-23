package repository

import (
	"context"
	"fmt"
	"server/internal/common/entity"

	"github.com/jmoiron/sqlx"
)

type RefreshTokenPostgres struct {
	db *sqlx.DB
}

const refreshTokensTable = "refresh_tokens"

func NewRefreshTokenPostgres(db *sqlx.DB) *RefreshTokenPostgres {
	return &RefreshTokenPostgres{
		db: db,
	}
}

func (r *RefreshTokenPostgres) CreateRefreshToken(ctx context.Context, token *entity.RefreshToken) error {
	query := fmt.Sprintf("INSERT INTO %s (id, user_id, expires_at) VALUES ($1, $2, $3)", refreshTokensTable)
	_, err := r.db.ExecContext(ctx, query, token.Id, token.UserId, token.ExpiresAt)
	return mapError(err)
}

func (r *RefreshTokenPostgres) RevokeRefreshToken(ctx context.Context, id string, userId string) (bool, error) {
	query := fmt.Sprintf("UPDATE %s SET revoked_at = NOW() WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > NOW()", refreshTokensTable)
	res, err := r.db.ExecContext(ctx, query, id, userId)
	if err != nil {
		return false, mapError(err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	return n > 0, nil
}

func (r *RefreshTokenPostgres) RevokeAllUserRefreshTokens(ctx context.Context, userId string) error {
	query := fmt.Sprintf("UPDATE %s SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL", refreshTokensTable)
	_, err := r.db.ExecContext(ctx, query, userId)
	return mapError(err)
}
