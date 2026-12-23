package service

import (
	"context"
	"errors"
	"server/internal/common/dto"
	"server/internal/common/entity"
	"server/internal/common/errs"
	"server/internal/common/mapper"
	"server/internal/modules/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repos *repository.Repository
}

func NewUserService(repository *repository.Repository) *UserService {
	return &UserService{
		repos: repository,
	}
}

func (s *UserService) CreateUser(ctx context.Context, user dto.SignUpDto) (*dto.UserDto, error) {
	hash, err := hashPassword(user.Password)
	if err != nil {
		return nil, err
	}

	userEntity := &entity.User{
		Username:  user.Username,
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
		Email:     user.Email,
		Password:  hash,
	}

	if err := s.repos.CreateUser(ctx, userEntity); err != nil {
		return nil, err
	}

	return mapper.MapUserEntityToUserDto(userEntity), nil
}

func (s *UserService) GetUserById(ctx context.Context, id string) (*dto.UserDto, error) {
	userEntity, err := s.repos.GetUserById(ctx, id)
	if err != nil {
		return nil, err
	}

	return mapper.MapUserEntityToUserDto(userEntity), nil
}

func (s *UserService) GetUserByUsername(ctx context.Context, username string) (*dto.UserDto, error) {
	userEntity, err := s.repos.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return mapper.MapUserEntityToUserDto(userEntity), nil
}

func (s *UserService) GetUserByUsernameAndPassword(ctx context.Context, username string, password string) (*dto.UserDto, error) {
	userEntity, err := s.repos.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userEntity.Password), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, errs.ErrInvalidCredentials
		}
		return nil, err
	}

	return mapper.MapUserEntityToUserDto(userEntity), nil
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
