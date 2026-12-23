package service

import (
	"database/sql"
	"errors"
	"server/internal/common/dto"
	"server/internal/common/entity"
	"server/internal/common/mapper"
	"server/internal/config"
	"server/internal/modules/repository"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

type UserService struct {
	repos *repository.Repository
	cfg   *config.Config
	v     *validator.Validate
}

func NewUserService(repository *repository.Repository, cfg *config.Config, v *validator.Validate) *UserService {
	return &UserService{
		repos: repository,
		cfg:   cfg,
		v:     v,
	}
}

func (s *UserService) CreateUser(user dto.SignUpDto) (*dto.UserDto, error) {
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

	if err := s.repos.CreateUser(userEntity); err != nil {
		return nil, err
	}

	return mapper.MapUserEntityToUserDto(userEntity), nil
}

func (s *UserService) GetUserById(id string) (*dto.UserDto, error) {
	userEntity, err := s.repos.GetUserById(id)
	if err != nil {
		return nil, err
	}

	return mapper.MapUserEntityToUserDto(userEntity), nil
}

func (s *UserService) GetUserByUsername(username string) (*dto.UserDto, error) {
	userEntity, err := s.repos.GetUserByUsername(username)
	if err != nil {
		return nil, err
	}

	return mapper.MapUserEntityToUserDto(userEntity), nil
}

func (s *UserService) GetUserByUsernameAndPassword(username string, password string) (*dto.UserDto, error) {
	userEntity, err := s.repos.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userEntity.Password), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, ErrInvalidCredentials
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
