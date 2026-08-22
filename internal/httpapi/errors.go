package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/request"
	"net/http"
)

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	code, status, msg := errorInfo(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "message": msg, "request_id": request.ID(r.Context())})
}
func errorInfo(err error) (string, int, string) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return "not_found", 404, "resource not found"
	case errors.Is(err, domain.ErrForbidden):
		return "forbidden", 403, "operation is forbidden"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrLeaseHeld):
		return "conflict", 409, "resource changed or is owned by another operator"
	case errors.Is(err, domain.ErrState):
		return "invalid_state", 422, "operation is not allowed in the current state"
	case errors.Is(err, domain.ErrInvalid):
		return "invalid", 400, "request is invalid"
	case errors.Is(err, domain.ErrCancelled):
		return "cancelled", 408, "request was cancelled"
	default:
		return "internal", 500, "internal server error"
	}
}
