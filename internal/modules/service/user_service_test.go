package service_test

import (
	"context"
	"errors"
	"fmt"
	"server/internal/common/dto"
	"server/internal/common/entity"
	"server/internal/common/errs"
	"server/internal/modules/repository"
	"server/internal/modules/repository/mocks"
	"server/internal/modules/service"
	"testing"

	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"
)

func newUserService(t *testing.T) (*service.UserService, *mocks.MockUserRepository) {
	ctrl := gomock.NewController(t)
	users := mocks.NewMockUserRepository(ctrl)
	return service.NewUserService(&repository.Repository{UserRepository: users}), users
}

func hashed(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return string(hash)
}

func TestCreateUserHashesPassword(t *testing.T) {
	svc, users := newUserService(t)

	var stored *entity.User
	users.EXPECT().CreateUser(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, u *entity.User) error {
		stored = u
		u.Id = "user-1"
		u.Role = "user"
		return nil
	})

	user, err := svc.CreateUser(context.Background(), dto.SignUpDto{
		Firstname: "Ivan",
		Lastname:  "Ivanov",
		Username:  "ivan",
		Email:     "ivan@example.com",
		Password:  "Secret123",
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	if stored.Password == "Secret123" {
		t.Fatal("password stored in plain text")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.Password), []byte("Secret123")); err != nil {
		t.Fatalf("stored hash does not match password: %v", err)
	}
	if user.Id != "user-1" || user.Username != "ivan" {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func TestCreateUserReturnsRepositoryError(t *testing.T) {
	svc, users := newUserService(t)

	users.EXPECT().CreateUser(gomock.Any(), gomock.Any()).Return(fmt.Errorf("%w: duplicate", errs.ErrAlreadyExists))

	_, err := svc.CreateUser(context.Background(), dto.SignUpDto{Username: "ivan", Password: "Secret123"})
	if !errors.Is(err, errs.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestGetUserByUsernameAndPassword(t *testing.T) {
	dbErr := errors.New("connection refused")
	existing := &entity.User{Id: "user-1", Username: "ivan", Password: hashed(t, "Secret123")}

	tests := []struct {
		name     string
		password string
		repoUser *entity.User
		repoErr  error
		wantErr  error
	}{
		{name: "valid password", password: "Secret123", repoUser: existing},
		{name: "wrong password", password: "Wrong1234", repoUser: existing, wantErr: errs.ErrInvalidCredentials},
		{name: "unknown user", password: "Secret123", repoErr: fmt.Errorf("%w: no rows", errs.ErrNotFound), wantErr: errs.ErrInvalidCredentials},
		{name: "database error", password: "Secret123", repoErr: dbErr, wantErr: dbErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, users := newUserService(t)
			users.EXPECT().GetUserByUsername(gomock.Any(), "ivan").Return(tt.repoUser, tt.repoErr)

			user, err := svc.GetUserByUsernameAndPassword(context.Background(), "ivan", tt.password)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if user.Id != "user-1" {
				t.Fatalf("unexpected user: %+v", user)
			}
		})
	}
}
