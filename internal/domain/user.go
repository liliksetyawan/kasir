package domain

// Role gates manager-only actions (refund approval, product CRUD,
// closing other users' sessions, viewing Z-reports).
type Role string

const (
	RoleCashier Role = "cashier"
	RoleManager Role = "manager"
)

// User is the actor behind a sale / session. Credentials live in the
// shared auth service; kasir only keeps identity for POS actions.
type User struct {
	ID       string
	Username string
	Role     Role
}
