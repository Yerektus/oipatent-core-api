package service_test

import (
	"context"
	"errors"
	"server/internal/common/dto"
	"server/internal/common/entity"
	"server/internal/common/errs"
	"server/internal/config"
	"server/internal/modules/repository"
	"server/internal/modules/repository/mocks"
	"server/internal/modules/service"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
)

type authMocks struct {
	users  *mocks.MockUserRepository
	tokens *mocks.MockRefreshToken
}

func testConfig(issuer string) *config.Config {
	return &config.Config{
		Token: config.Token{
			AccessSecret:  "access-secret",
			RefreshSecret: "refresh-secret",
			AccessTTL:     time.Minute,
			RefreshTTL:    time.Hour,
			Issuer:        issuer,
		},
	}
}

func newAuthService(t *testing.T, issuer string) (*service.AuthorizationService, authMocks) {
	ctrl := gomock.NewController(t)
	m := authMocks{
		users:  mocks.NewMockUserRepository(ctrl),
		tokens: mocks.NewMockRefreshToken(ctrl),
	}
	repos := &repository.Repository{UserRepository: m.users, RefreshToken: m.tokens}
	return service.NewAuthorizationService(repos, testConfig(issuer)), m
}

var testUser = &dto.UserDto{Id: ownerId, Username: "ivan", Role: "user"}

func issue(t *testing.T, svc *service.AuthorizationService, m authMocks) (*dto.TokensDto, string) {
	t.Helper()

	var jti string
	m.tokens.EXPECT().CreateRefreshToken(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, token *entity.RefreshToken) error {
		jti = token.Id
		if token.UserId != testUser.Id {
			t.Errorf("refresh token stored for %s, want %s", token.UserId, testUser.Id)
		}
		return nil
	})

	tokens, err := svc.IssueTokens(context.Background(), testUser)
	if err != nil {
		t.Fatalf("IssueTokens: %v", err)
	}
	if jti == "" {
		t.Fatal("refresh token id was not stored")
	}
	return tokens, jti
}

func TestIssueTokensProducesValidAccessToken(t *testing.T) {
	svc, m := newAuthService(t, "oipatent")
	tokens, _ := issue(t, svc, m)

	claims, err := svc.ParseAccessToken(tokens.AccessToken)
	if err != nil {
		t.Fatalf("ParseAccessToken: %v", err)
	}
	if claims.UserId != testUser.Id || claims.Role != testUser.Role {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestParseAccessTokenRejectsRefreshToken(t *testing.T) {
	svc, m := newAuthService(t, "oipatent")
	tokens, _ := issue(t, svc, m)

	if _, err := svc.ParseAccessToken(tokens.RefreshToken); err == nil {
		t.Fatal("refresh token accepted as access token")
	}
}

func TestParseAccessTokenRejectsOtherIssuer(t *testing.T) {
	issuerA, m := newAuthService(t, "issuer-a")
	tokens, _ := issue(t, issuerA, m)

	issuerB, _ := newAuthService(t, "issuer-b")
	if _, err := issuerB.ParseAccessToken(tokens.AccessToken); err == nil {
		t.Fatal("token from another issuer accepted")
	}
}

func TestRefreshTokensRotates(t *testing.T) {
	svc, m := newAuthService(t, "oipatent")
	tokens, jti := issue(t, svc, m)

	gomock.InOrder(
		m.tokens.EXPECT().RevokeRefreshToken(gomock.Any(), jti, testUser.Id).Return(true, nil),
		m.users.EXPECT().GetUserById(gomock.Any(), testUser.Id).Return(&entity.User{Id: testUser.Id, Username: "ivan", Role: "user"}, nil),
		m.tokens.EXPECT().CreateRefreshToken(gomock.Any(), gomock.Any()).Return(nil),
	)

	user, next, err := svc.RefreshTokens(context.Background(), tokens.RefreshToken)
	if err != nil {
		t.Fatalf("RefreshTokens: %v", err)
	}
	if user.Id != testUser.Id {
		t.Fatalf("unexpected user: %+v", user)
	}
	if next.RefreshToken == tokens.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}
}

func TestRefreshTokensReuseRevokesAllSessions(t *testing.T) {
	svc, m := newAuthService(t, "oipatent")
	tokens, jti := issue(t, svc, m)

	m.tokens.EXPECT().RevokeRefreshToken(gomock.Any(), jti, testUser.Id).Return(false, nil)
	m.tokens.EXPECT().RevokeAllUserRefreshTokens(gomock.Any(), testUser.Id).Return(nil)

	_, _, err := svc.RefreshTokens(context.Background(), tokens.RefreshToken)
	if !errors.Is(err, errs.ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestRefreshTokensRejectsGarbage(t *testing.T) {
	svc, _ := newAuthService(t, "oipatent")

	_, _, err := svc.RefreshTokens(context.Background(), "not-a-jwt")
	if !errors.Is(err, errs.ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestRefreshTokensRejectsAccessToken(t *testing.T) {
	svc, m := newAuthService(t, "oipatent")
	tokens, _ := issue(t, svc, m)

	_, _, err := svc.RefreshTokens(context.Background(), tokens.AccessToken)
	if !errors.Is(err, errs.ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestRefreshTokensDeletedUser(t *testing.T) {
	svc, m := newAuthService(t, "oipatent")
	tokens, jti := issue(t, svc, m)

	m.tokens.EXPECT().RevokeRefreshToken(gomock.Any(), jti, testUser.Id).Return(true, nil)
	m.users.EXPECT().GetUserById(gomock.Any(), testUser.Id).Return(nil, errs.ErrNotFound)

	_, _, err := svc.RefreshTokens(context.Background(), tokens.RefreshToken)
	if !errors.Is(err, errs.ErrInvalidToken) || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("expected only ErrInvalidToken, got %v", err)
	}
}

func TestRevokeRefreshToken(t *testing.T) {
	svc, m := newAuthService(t, "oipatent")
	tokens, jti := issue(t, svc, m)

	m.tokens.EXPECT().RevokeRefreshToken(gomock.Any(), jti, testUser.Id).Return(true, nil)

	if err := svc.RevokeRefreshToken(context.Background(), tokens.RefreshToken); err != nil {
		t.Fatalf("RevokeRefreshToken: %v", err)
	}
}
