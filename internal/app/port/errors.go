package port

import "errors"

// Repository sentinel errors. Use cases translate these to HTTP status
// codes (404 for NotFound, 409 for Conflict, 412 for StockConflict).
var (
	ErrNotFound      = errors.New("port: not found")
	ErrConflict      = errors.New("port: conflict")
	ErrStockConflict = errors.New("port: stock version conflict (retry)")
)
