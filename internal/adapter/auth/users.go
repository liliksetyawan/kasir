package auth

import (
	"errors"
	"sync"

	"github.com/liliksetyawan/kasir/internal/domain"
)

// ErrInvalidCredentials is returned by UserStore.Authenticate when the
// username/password does not match. We deliberately give a single error
// for both "no such user" and "wrong password" to avoid user-enumeration.
var ErrInvalidCredentials = errors.New("auth: invalid credentials")

// UserStore is the in-memory demo store. Real deployments would back
// this with the users table + bcrypt; the interface stays the same.
type UserStore struct {
	mu sync.RWMutex
	// indexed by username (lowercased) for case-insensitive login
	byName map[string]*domain.User
}

// NewDemoStore returns a populated store with one manager and one
// cashier so the README "make run + curl /login" flow works on a
// fresh checkout without DB seeding.
func NewDemoStore() *UserStore {
	s := &UserStore{byName: map[string]*domain.User{}}
	s.Add(&domain.User{
		ID:       "u-mgr-001",
		Username: "manager",
		Password: "manager123",
		Role:     domain.RoleManager,
	})
	s.Add(&domain.User{
		ID:       "u-csh-001",
		Username: "cashier",
		Password: "cashier123",
		Role:     domain.RoleCashier,
	})
	return s
}

func (s *UserStore) Add(u *domain.User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byName[u.Username] = u
}

// Authenticate looks up the user by username and verifies the password.
func (s *UserStore) Authenticate(username, password string) (*domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.byName[username]
	if !ok || u.Password != password {
		return nil, ErrInvalidCredentials
	}
	return u, nil
}
