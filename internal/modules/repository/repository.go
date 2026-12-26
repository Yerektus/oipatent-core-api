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
	ListIpObjects(ctx context.Context, filter entity.IpObjectFilter, limit int, offset int) ([]*entity.IpObject, error)
	CountIpObjects(ctx context.Context, filter entity.IpObjectFilter) (int, error)
	GetIpObjectsById(ctx context.Context, id string) (*entity.IpObject, error)
	UpdateIpObject(ctx context.Context, id string, expectedStatus string, update entity.IpObjectUpdate) (*entity.IpObject, error)
	ChangeIpObjectStatus(ctx context.Context, id string, from string, to string, changedBy string, comment *string) (*entity.IpObject, error)
	GetIpObjectStatusHistory(ctx context.Context, id string) ([]*entity.IpObjectStatusChange, error)
	DeleteIpObject(ctx context.Context, id string) error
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
