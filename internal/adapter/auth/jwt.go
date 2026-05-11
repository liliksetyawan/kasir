// Package auth implements JWT issuance + verification and an
// in-memory demo user store. Production would swap the user store
// for a real users table; the JWT layer stays as-is.
package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/liliksetyawan/kasir/internal/domain"
)

// Claims is what we put inside the JWT. KISS — id + username + role
// is enough for authz; everything else is looked up via repos.
type Claims struct {
	UserID   string      `json:"uid"`
	Username string      `json:"usr"`
	Role     domain.Role `json:"rol"`
	jwt.RegisteredClaims
}

// Issuer mints tokens. Constructed once at boot and shared.
type Issuer struct {
	secret []byte
	ttl    time.Duration
}

func NewIssuer(secret string, ttl time.Duration) *Issuer {
	return &Issuer{secret: []byte(secret), ttl: ttl}
}

// Issue signs a new token for u, expiring after the configured TTL.
func (i *Issuer) Issue(u *domain.User) (string, time.Time, error) {
	exp := time.Now().Add(i.ttl)
	c := Claims{
		UserID:   u.ID,
		Username: u.Username,
		Role:     u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	signed, err := t.SignedString(i.secret)
	return signed, exp, err
}

// ErrInvalidToken is returned for any verification failure. We
// intentionally collapse causes — clients shouldn't learn whether the
// token was expired, malformed, or signed by a different key.
var ErrInvalidToken = errors.New("auth: invalid token")

// Verify parses and validates a token signature + expiry, returning
// claims on success.
func (i *Issuer) Verify(raw string) (*Claims, error) {
	c := &Claims{}
	t, err := jwt.ParseWithClaims(raw, c, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return i.secret, nil
	})
	if err != nil || !t.Valid {
		return nil, ErrInvalidToken
	}
	return c, nil
}
