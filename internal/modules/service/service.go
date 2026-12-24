package service

import (
	"context"
	"server/internal/common/dto"
	"server/internal/config"
	"server/internal/modules/repository"
)

type Authorization interface {
	IssueTokens(ctx context.Context, user *dto.UserDto) (*dto.TokensDto, error)
	RefreshTokens(ctx context.Context, refreshToken string) (*dto.UserDto, *dto.TokensDto, error)
	RevokeRefreshToken(ctx context.Context, refreshToken string) error
	ParseAccessToken(token string) (*AccessClaims, error)
}

type User interface {
	CreateUser(ctx context.Context, user dto.SignUpDto) (*dto.UserDto, error)
	GetUserById(ctx context.Context, id string) (*dto.UserDto, error)
	GetUserByUsername(ctx context.Context, username string) (*dto.UserDto, error)
	GetUserByUsernameAndPassword(ctx context.Context, username string, password string) (*dto.UserDto, error)
}

type IpObject interface {
	CreateIpObject(ctx context.Context, userId string, ipObject dto.CreateIpObjectDto) (*dto.IpObjectDto, error)
	GetIpObjectsByUserId(ctx context.Context, requester Requester, userId string, page dto.PaginationQuery) (*dto.IpObjectsPageDto, error)
	GetIpObjectsById(ctx context.Context, requester Requester, id string) (*dto.IpObjectDto, error)
	UpdateIpObject(ctx context.Context, requester Requester, id string, input dto.UpdateIpObjectDto) (*dto.IpObjectDto, error)
	DeleteIpObject(ctx context.Context, requester Requester, id string) error
}

type Service struct {
	Authorization
	User
	IpObject
}

type Deps struct {
	Repos *repository.Repository
	Cfg   *config.Config
}

func NewService(deps *Deps) *Service {
	return &Service{
		Authorization: NewAuthorizationService(deps.Repos, deps.Cfg),
		User:          NewUserService(deps.Repos),
		IpObject:      NewIpObjectService(deps.Repos),
	}
}
