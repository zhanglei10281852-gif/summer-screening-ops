package service

import (
	"context"
	"database/sql"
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
	u, err := s.Users.FindByID(ctx, session.UserID)
	if err != nil {
		return domain.User{}, err
	}
	if !u.Active {
		return domain.User{}, domain.ErrUnauthorized
	}
	return u, nil
}
func (s AuthService) Logout(ctx context.Context, token string) error {
	return s.Sessions.Revoke(ctx, identity.TokenHash(token), time.Now().UTC())
}
func (s AuthService) Deactivate(ctx context.Context, userID string) (DeactivateResult, error) {
	now := time.Now().UTC()
	var revoked int64
	err := repository.WithTransaction(ctx, s.Users.DB, func(tx *sql.Tx) error {
		if err := s.Users.SetActiveTx(ctx, tx, userID, false); err != nil {
			return fmt.Errorf("deactivate user: %w", err)
		}
		n, err := s.Sessions.RevokeForUserTx(ctx, tx, userID, now)
		if err != nil {
			return fmt.Errorf("revoke sessions: %w", err)
		}
		revoked = n
		return nil
	})
	if err != nil {
		return DeactivateResult{}, err
	}
	return DeactivateResult{RevokedSessions: revoked}, nil
}

// DeactivateResult summarizes a deactivation, including how many live sessions were revoked.
type DeactivateResult struct {
	RevokedSessions int64
}
