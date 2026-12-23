package service

import (
	"context"
	"errors"
	"fmt"
	"server/internal/common/dto"
	"server/internal/common/entity"
	"server/internal/common/errs"
	"server/internal/common/mapper"
	"server/internal/config"
	"server/internal/modules/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AuthorizationService struct {
	repos *repository.Repository
	cfg   *config.Config
}

func NewAuthorizationService(repository *repository.Repository, cfg *config.Config) *AuthorizationService {
	return &AuthorizationService{
		repos: repository,
		cfg:   cfg,
	}
}

const (
	accessSubject  = "access"
	refreshSubject = "refresh"
)

type AccessClaims struct {
	UserId string
	Role   string
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	UserId string
	jwt.RegisteredClaims
}

func (s *AuthorizationService) IssueTokens(ctx context.Context, user *dto.UserDto) (*dto.TokensDto, error) {
	accessToken, aexp, err := s.signAccess(user.Id, user.Role)
	if err != nil {
		return nil, err
	}

	refreshToken, rexp, err := s.signRefresh(ctx, user.Id)
	if err != nil {
		return nil, err
	}

	return &dto.TokensDto{
		AccessToken:    accessToken,
		RefreshToken:   refreshToken,
		AccessExpires:  aexp,
		RefreshExpires: rexp,
	}, nil
}

func (s *AuthorizationService) RefreshTokens(ctx context.Context, refreshToken string) (*dto.UserDto, *dto.TokensDto, error) {
	claims, err := s.parseRefreshToken(refreshToken)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errs.ErrInvalidToken, err)
	}

	revoked, err := s.repos.RevokeRefreshToken(ctx, claims.ID, claims.UserId)
	if err != nil {
		return nil, nil, err
	}
	if !revoked {
		if err := s.repos.RevokeAllUserRefreshTokens(ctx, claims.UserId); err != nil {
			return nil, nil, err
		}
		return nil, nil, fmt.Errorf("%w: refresh token reused or unknown, all sessions of user %s revoked", errs.ErrInvalidToken, claims.UserId)
	}

	userEntity, err := s.repos.GetUserById(ctx, claims.UserId)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, nil, fmt.Errorf("%w: user %s not found", errs.ErrInvalidToken, claims.UserId)
		}
		return nil, nil, err
	}

	user := mapper.MapUserEntityToUserDto(userEntity)
	tokens, err := s.IssueTokens(ctx, user)
	if err != nil {
		return nil, nil, err
	}

	return user, tokens, nil
}

func (s *AuthorizationService) RevokeRefreshToken(ctx context.Context, refreshToken string) error {
	claims, err := s.parseRefreshToken(refreshToken)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrInvalidToken, err)
	}

	_, err = s.repos.RevokeRefreshToken(ctx, claims.ID, claims.UserId)
	return err
}

func (s *AuthorizationService) ParseAccessToken(accessToken string) (*AccessClaims, error) {
	claims := &AccessClaims{}
	if err := s.parseToken(accessToken, claims, s.cfg.Token.AccessSecret, accessSubject); err != nil {
		return nil, err
	}

	return claims, nil
}

func (s *AuthorizationService) signAccess(userId string, role string) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(s.cfg.Token.AccessTTL)
	claims := AccessClaims{
		UserId: userId,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
			Issuer:    s.cfg.Token.Issuer,
			Subject:   accessSubject,
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	str, err := t.SignedString([]byte(s.cfg.Token.AccessSecret))
	return str, exp, err
}

func (s *AuthorizationService) signRefresh(ctx context.Context, userId string) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(s.cfg.Token.RefreshTTL)
	id := uuid.New().String()

	claims := RefreshClaims{
		UserId: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        id,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
			Issuer:    s.cfg.Token.Issuer,
			Subject:   refreshSubject,
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	str, err := t.SignedString([]byte(s.cfg.Token.RefreshSecret))
	if err != nil {
		return "", time.Time{}, err
	}

	if err := s.repos.CreateRefreshToken(ctx, &entity.RefreshToken{
		Id:        id,
		UserId:    userId,
		ExpiresAt: exp,
	}); err != nil {
		return "", time.Time{}, err
	}

	return str, exp, nil
}

func (s *AuthorizationService) parseRefreshToken(refreshToken string) (*RefreshClaims, error) {
	claims := &RefreshClaims{}
	if err := s.parseToken(refreshToken, claims, s.cfg.Token.RefreshSecret, refreshSubject); err != nil {
		return nil, err
	}
	if claims.ID == "" || claims.UserId == "" {
		return nil, errors.New("refresh token has no id or user id")
	}

	return claims, nil
}

func (s *AuthorizationService) parseToken(tokenString string, claims jwt.Claims, secret string, subject string) error {
	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(s.cfg.Token.Issuer),
		jwt.WithSubject(subject),
		jwt.WithExpirationRequired(),
	)

	return err
}
