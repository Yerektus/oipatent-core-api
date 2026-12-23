package repository

import (
	"context"
	"server/internal/common/entity"

	"github.com/jmoiron/sqlx"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *entity.User) error
	GetUserById(ctx context.Context, id string) (*entity.User, error)
	GetUserByUsername(ctx context.Context, username string) (*entity.User, error)
}

type IpObject interface {
	CreateIpObject(ctx context.Context, ipObject *entity.IpObject) error
	GetIpObjectsByUserId(ctx context.Context, userId string) ([]*entity.IpObject, error)
	GetIpObjectsById(ctx context.Context, id string) (*entity.IpObject, error)
}

type RefreshToken interface {
	CreateRefreshToken(ctx context.Context, token *entity.RefreshToken) error
	RevokeRefreshToken(ctx context.Context, id string, userId string) (bool, error)
	RevokeAllUserRefreshTokens(ctx context.Context, userId string) error
}

type Repository struct {
	UserRepository
	IpObject
	RefreshToken
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		UserRepository: NewUserPostgres(db),
		IpObject:       NewIpObjectPostgres(db),
		RefreshToken:   NewRefreshTokenPostgres(db),
	}
}
