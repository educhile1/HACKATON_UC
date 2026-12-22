package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/observability"
)

const problemContentType = "application/problem+json; charset=utf-8"

// FieldError provides safe, non-sensitive input validation feedback.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ProblemDetail implements RFC 9457 Problem Details for HTTP APIs.
type ProblemDetail struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail,omitempty"`
	Instance  string       `json:"instance,omitempty"`
	RequestID string       `json:"request_id,omitempty"`
	Errors    []FieldError `json:"errors,omitempty"`
}

// WriteProblem writes an RFC 9457 JSON response without leaking internal errors,
// stack traces, SQL states, or database object names.
func WriteProblem(w http.ResponseWriter, r *http.Request, status int, title, detail string, fieldErrors ...FieldError) {
	instance := ""
	reqID := ""
	if r != nil {
		instance = r.URL.Path
		reqID = observability.RequestIDFromContext(r.Context())
	}

	p := ProblemDetail{
		Type:      problemTypeURI(status),
		Title:     title,
		Status:    status,
		Detail:    detail,
		Instance:  instance,
		RequestID: reqID,
		Errors:    fieldErrors,
	}

	w.Header().Set("Content-Type", problemContentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(p)
}

// WriteJSON encodes payload as JSON with an explicit status code.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func problemTypeURI(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "https://datatracker.ietf.org/doc/html/rfc9110#section-15.5.1"
	case http.StatusUnauthorized:
		return "https://datatracker.ietf.org/doc/html/rfc9110#section-15.5.2"
	case http.StatusForbidden:
		return "https://datatracker.ietf.org/doc/html/rfc9110#section-15.5.4"
	case http.StatusNotFound:
		return "https://datatracker.ietf.org/doc/html/rfc9110#section-15.5.5"
	case http.StatusMethodNotAllowed:
		return "https://datatracker.ietf.org/doc/html/rfc9110#section-15.5.6"
	case http.StatusRequestEntityTooLarge:
		return "https://datatracker.ietf.org/doc/html/rfc9110#section-15.5.14"
	case http.StatusUnsupportedMediaType:
		return "https://datatracker.ietf.org/doc/html/rfc9110#section-15.5.16"
	case http.StatusTooManyRequests:
		return "https://datatracker.ietf.org/doc/html/rfc6585#section-4"
	case http.StatusServiceUnavailable:
		return "https://datatracker.ietf.org/doc/html/rfc9110#section-15.6.4"
	default:
		return "about:blank"
	}
}
