package service

import (
	"context"
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/identity"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/repository"
	"strings"
	"time"
)

type AuthService struct {
	Users      repository.UserRepo
	Sessions   repository.SessionRepo
	SessionTTL time.Duration
}
type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	User      domain.User
}

func (s AuthService) Login(ctx context.Context, email, password string) (LoginResult, error) {
	u, hash, err := s.Users.FindByEmail(ctx, strings.TrimSpace(strings.ToLower(email)))
	if err != nil {
		return LoginResult{}, domain.ErrUnauthorized
	}
	if !u.Active || !identity.CheckPassword(hash, password) {
		return LoginResult{}, domain.ErrUnauthorized
	}
	token := identity.NewToken()
	expires := time.Now().UTC().Add(s.SessionTTL)
	if err := s.Sessions.Create(ctx, fmt.Sprintf("session-%d", time.Now().UnixNano()), u.ID, identity.TokenHash(token), expires); err != nil {
		return LoginResult{}, fmt.Errorf("create session: %w", err)
	}
	return LoginResult{Token: token, ExpiresAt: expires, User: u}, nil
}
func (s AuthService) Authenticate(ctx context.Context, token string) (domain.User, error) {
	session, err := s.Sessions.Resolve(ctx, identity.TokenHash(token), time.Now().UTC())
	if err != nil {
		return domain.User{}, err
	}
	return s.Users.FindByID(ctx, session.UserID)
}
func (s AuthService) Logout(ctx context.Context, token string) error {
	return s.Sessions.Revoke(ctx, identity.TokenHash(token), time.Now().UTC())
}
func (s AuthService) Deactivate(ctx context.Context, userID string) error {
	if err := s.Users.SetActive(ctx, userID, false); err != nil {
		return fmt.Errorf("deactivate user: %w", err)
	}
	return nil
}
