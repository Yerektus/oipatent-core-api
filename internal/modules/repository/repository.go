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

type Repository struct {
	UserRepository
	IpObject
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		UserRepository: NewUserPostgres(db),
		IpObject:       NewIpObjectPostgres(db),
	}
}
