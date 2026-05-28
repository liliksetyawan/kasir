package usecase

import (
	"context"
	"time"

	"github.com/liliksetyawan/kasir/internal/adapter/auth"
	"github.com/liliksetyawan/kasir/internal/domain"
)

// AuthUseCase exchanges credentials with the shared auth service.
type AuthUseCase struct {
	Client *auth.Client
}

type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	User      *domain.User
}

func (u *AuthUseCase) Login(ctx context.Context, email, password, totpCode string) (*LoginResult, error) {
	res, err := u.Client.Login(ctx, email, password, totpCode)
	if err != nil {
		return nil, err
	}
	if len(res.Claims.Roles) == 0 {
		res.Claims.Roles = res.User.Roles
	}
	user := &domain.User{
		ID:       res.User.ID,
		Username: res.User.Email,
		Role:     res.Claims.PrimaryRole(),
	}
	if user.ID == "" {
		user.ID = res.Claims.Subject
	}
	if user.Username == "" {
		user.Username = res.Claims.Subject
	}
	return &LoginResult{Token: res.AccessToken, ExpiresAt: res.ExpiresAt, User: user}, nil
}
