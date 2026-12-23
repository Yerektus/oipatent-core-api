package service

import (
	"net/http"
	"server/internal/common/dto"
	"server/internal/config"
	"server/internal/modules/repository"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
)

type AuthorizationService struct {
	repos *repository.Repository
	cfg   *config.Config
	v     *validator.Validate
}

func NewAuthorizationService(repository *repository.Repository, cfg *config.Config, v *validator.Validate) *AuthorizationService {
	return &AuthorizationService{
		repos: repository,
		cfg:   cfg,
		v:     v,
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

func (s *AuthorizationService) GenerateTokenByUser(user *dto.UserDto) (*dto.TokensDto, error) {
	accessToken, aexp, err := s.SignAccess(user.Id, user.Role)
	if err != nil {
		return nil, err
	}

	refreshToken, rexp, err := s.SignRefresh(user.Id)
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

func (s *AuthorizationService) SignAccess(userId string, role string) (string, time.Time, error) {
	now := time.Now()
	exp := time.Now().Add(s.cfg.Token.AccessTTL)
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

func (s *AuthorizationService) SignRefresh(userId string) (string, time.Time, error) {
	now := time.Now()
	exp := time.Now().Add(s.cfg.Token.RefreshTTL)
	claims := RefreshClaims{
		UserId: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
			Issuer:    s.cfg.Token.Issuer,
			Subject:   refreshSubject,
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	str, err := t.SignedString([]byte(s.cfg.Token.RefreshSecret))
	return str, exp, err
}

func (s *AuthorizationService) ParseAccessToken(accessToken string) (*AccessClaims, error) {
	claims := &AccessClaims{}
	if err := s.parseToken(accessToken, claims, s.cfg.Token.AccessSecret, accessSubject); err != nil {
		return nil, err
	}

	return claims, nil
}

func (s *AuthorizationService) ParseRefreshToken(refreshToken string) (*RefreshClaims, error) {
	claims := &RefreshClaims{}
	if err := s.parseToken(refreshToken, claims, s.cfg.Token.RefreshSecret, refreshSubject); err != nil {
		return nil, err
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

func (s *AuthorizationService) SetCookie(c *gin.Context, name, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		name,
		value,
		maxAge,
		s.cfg.Cookie.Path,
		s.cfg.Cookie.Domain,
		s.cfg.Cookie.Secure,
		s.cfg.Cookie.HttpOnly,
	)
}

func (s *AuthorizationService) GetCookie(c *gin.Context, name string) (string, error) {
	token, err := c.Cookie(name)
	if err != nil {
		return "", err
	}

	return token, nil
}
