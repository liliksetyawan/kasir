package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/liliksetyawan/kasir/internal/app/port"
	"github.com/liliksetyawan/kasir/internal/domain"
)

type errBody struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errBody{Error: msg})
}

// statusForError maps known domain/port errors to HTTP statuses.
// Falls back to 500 — callers should log the underlying err.
func statusForError(err error) int {
	switch {
	case errors.Is(err, port.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, port.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, port.ErrStockConflict),
		errors.Is(err, domain.ErrInsufficientStock):
		return http.StatusConflict
	case errors.Is(err, domain.ErrEmptyCart),
		errors.Is(err, domain.ErrInvalidQty),
		errors.Is(err, domain.ErrInvalidPayment),
		errors.Is(err, domain.ErrUnderpaid),
		errors.Is(err, domain.ErrInvalidTransition),
		errors.Is(err, domain.ErrCannotRefundOpenSale),
		errors.Is(err, domain.ErrAlreadyCompleted),
		errors.Is(err, domain.ErrInvalidFloat):
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

// writeErrorFor converts an error into an HTTP response with the
// appropriate status code.
func writeErrorFor(w http.ResponseWriter, err error) {
	writeError(w, statusForError(err), err.Error())
}
