package usecase

import (
	"context"
	"time"

	"github.com/liliksetyawan/kasir/internal/adapter/auth"
	"github.com/liliksetyawan/kasir/internal/domain"
)

// AuthUseCase exchanges username/password for a JWT.
type AuthUseCase struct {
	Users  *auth.UserStore
	Issuer *auth.Issuer
}

type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	User      *domain.User
}

func (u *AuthUseCase) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	user, err := u.Users.Authenticate(username, password)
	if err != nil {
		return nil, err
	}
	token, exp, err := u.Issuer.Issue(user)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, ExpiresAt: exp, User: user}, nil
}
