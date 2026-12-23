package repository

import (
	"context"
	"fmt"
	"server/internal/common/entity"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type UserPostgres struct {
	db *sqlx.DB
}

const usersTable = "users"

func NewUserPostgres(db *sqlx.DB) *UserPostgres {
	return &UserPostgres{
		db: db,
	}
}

func (r *UserPostgres) CreateUser(ctx context.Context, user *entity.User) error {
	query := fmt.Sprintf("INSERT INTO %s (id, firstname, lastname, username, email, password) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at, updated_at, role", usersTable)
	id := uuid.New()
	err := r.db.QueryRowContext(ctx, query, id, user.Firstname, user.Lastname, user.Username, user.Email, user.Password).Scan(&user.Id, &user.CreatedAt, &user.UpdatedAt, &user.Role)
	return mapError(err)
}

func (r *UserPostgres) GetUserById(ctx context.Context, id string) (*entity.User, error) {
	var user entity.User
	query := fmt.Sprintf("SELECT * FROM %s WHERE id=$1", usersTable)
	if err := r.db.GetContext(ctx, &user, query, id); err != nil {
		return nil, mapError(err)
	}

	return &user, nil
}

func (r *UserPostgres) GetUserByUsername(ctx context.Context, username string) (*entity.User, error) {
	var user entity.User
	query := fmt.Sprintf("SELECT * FROM %s WHERE lower(username) = lower($1)", usersTable)
	if err := r.db.GetContext(ctx, &user, query, username); err != nil {
		return nil, mapError(err)
	}

	return &user, nil
}
