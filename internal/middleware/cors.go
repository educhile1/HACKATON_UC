package middleware

import (
	"net/http"
	"strings"

	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

// CORS enforces a strict explicit origin allowlist loaded from ALLOWED_ORIGINS.
// It never uses '*', never reflects arbitrary origins, and never allows 'null'.
func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	allowlist := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		norm := strings.TrimSpace(o)
		if norm != "" && norm != "*" && !strings.EqualFold(norm, "null") {
			allowlist[norm] = struct{}{}
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("Vary", "Origin")

			origin := strings.TrimSpace(r.Header.Get("Origin"))
			isPreflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""

			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			_, allowed := allowlist[origin]
			if !allowed || strings.EqualFold(origin, "null") {
				if isPreflight {
					httpx.WriteProblem(w, r, http.StatusForbidden, "Forbidden", "origin is not allowed by CORS policy")
					return
				}
				// Omit Access-Control-Allow-Origin completely for unlisted origins.
				next.ServeHTTP(w, r)
				return
			}

			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Expose-Headers", "X-Request-ID")

			if isPreflight {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Authorization, DPoP, Content-Type, X-CSRF-Token, X-Request-ID")
				h.Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
