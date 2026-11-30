package response

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	chimw "github.com/go-chi/chi/v5/middleware"
)

type contextKey string

const auditContextKey contextKey = "request_audit"

// RequestAudit collects per-request diagnostic metadata for the HTTP logger middleware.
type RequestAudit struct {
	UserID   int64
	UserRole string
	Message  string
	Err      error
}

// WithAudit attaches a RequestAudit carrier to ctx.
func WithAudit(ctx context.Context, audit *RequestAudit) context.Context {
	return context.WithValue(ctx, auditContextKey, audit)
}

// AuditFromContext retrieves the RequestAudit carrier from ctx if present.
func AuditFromContext(ctx context.Context) (*RequestAudit, bool) {
	a, ok := ctx.Value(auditContextKey).(*RequestAudit)
	return a, ok && a != nil
}

// SetAuditUser records authenticated user metadata onto the request audit carrier.
func SetAuditUser(ctx context.Context, userID int64, roleSlug string) {
	if a, ok := AuditFromContext(ctx); ok {
		a.UserID = userID
		a.UserRole = roleSlug
	}
}

// Envelope defines the standard API response wrapper documented in docs/backend/contract.md.
type Envelope struct {
	Success bool                `json:"success"`
	Message string              `json:"message"`
	Data    any                 `json:"data,omitempty"`
	Meta    *PaginationMeta     `json:"meta,omitempty"`
	Errors  map[string][]string `json:"errors,omitempty"`
}

// PaginationMeta provides paging metadata for collection endpoints.
type PaginationMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// JSON writes a successful JSON response with the given HTTP status code.
func JSON(w http.ResponseWriter, status int, message string, data any) {
	writeJSON(w, status, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Paginated writes a successful paginated JSON response.
func Paginated(w http.ResponseWriter, status int, message string, data any, meta PaginationMeta) {
	writeJSON(w, status, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    &meta,
	})
}

// Error writes an error JSON response without field-level details.
func Error(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, Envelope{
		Success: false,
		Message: message,
	})
}

// ErrorWithAudit writes an error JSON response and records the reason on the request audit carrier.
func ErrorWithAudit(w http.ResponseWriter, r *http.Request, status int, message string) {
	if a, ok := AuditFromContext(r.Context()); ok {
		a.Message = message
	}
	Error(w, status, message)
}

// InternalError logs the underlying internal error via slog and sends a safe 500 JSON response.
func InternalError(w http.ResponseWriter, r *http.Request, publicMessage string, err error) {
	if a, ok := AuditFromContext(r.Context()); ok {
		a.Message = publicMessage
		a.Err = err
	}
	slog.Error("internal server error",
		slog.String("request_id", chimw.GetReqID(r.Context())),
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		slog.String("public_message", publicMessage),
		slog.Any("error", err),
	)
	Error(w, http.StatusInternalServerError, publicMessage)
}

// ValidationError writes a 422 response containing per-field validation messages.
func ValidationError(w http.ResponseWriter, message string, fieldErrors map[string][]string) {
	writeJSON(w, http.StatusUnprocessableEntity, Envelope{
		Success: false,
		Message: message,
		Errors:  fieldErrors,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
