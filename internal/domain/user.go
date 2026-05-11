package domain

// Role gates manager-only actions (refund approval, product CRUD,
// closing other users' sessions, viewing Z-reports).
type Role string

const (
	RoleCashier Role = "cashier"
	RoleManager Role = "manager"
)

// User is the actor behind a sale / session. Auth is JWT-based; the
// claims carry id + role.
type User struct {
	ID       string
	Username string
	// Password is plaintext in this demo to keep the focus on the POS
	// domain. Production swaps for bcrypt + a real users table.
	Password string
	Role     Role
}
