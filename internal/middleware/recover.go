package middleware

import (
	"log/slog"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/httpx"
	"github.com/educhile1/hackaton-uc-api/internal/observability"
)

// Recover traps panics, logs them internally without leaking internals to callers,
// and replies with an RFC 9457 500 error.
func Recover(base *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					base.Error("unhandled_panic",
						"request_id", observability.RequestIDFromContext(r.Context()),
						"method", r.Method,
						"path", r.URL.Path,
					)
					httpx.WriteProblem(w, r, http.StatusInternalServerError, "Internal Server Error", "an unexpected error occurred")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
