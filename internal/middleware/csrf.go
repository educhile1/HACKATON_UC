package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/educhile1/hackaton-uc-api/internal/auth"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

// CSRF protects state-changing requests authenticated via Web SPA BFF cookies.
// Requests using Authorization Bearer/DPoP headers are exempt (non-ambient creds).
func CSRF(csrfCookieName string) func(http.Handler) http.Handler {
	if csrfCookieName == "" {
		csrfCookieName = "csrf_token"
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isSafeMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}

			id, ok := auth.FromContext(r.Context())
			if !ok || id.AuthProfile != auth.ProfileBFFCookie {
				next.ServeHTTP(w, r)
				return
			}

			// Primary defense: Fetch Metadata same-origin check when sent by browsers.
			secFetchSite := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")))
			if secFetchSite == "same-origin" {
				next.ServeHTTP(w, r)
				return
			}

			// Defense-in-depth / fallback: double-submit token with constant-time compare.
			headerToken := strings.TrimSpace(r.Header.Get("X-CSRF-Token"))
			cookie, err := r.Cookie(csrfCookieName)
			if err != nil || headerToken == "" || strings.TrimSpace(cookie.Value) == "" {
				httpx.WriteProblem(w, r, http.StatusForbidden, "Forbidden", "CSRF protection check failed")
				return
			}

			if subtle.ConstantTimeCompare([]byte(headerToken), []byte(strings.TrimSpace(cookie.Value))) != 1 {
				httpx.WriteProblem(w, r, http.StatusForbidden, "Forbidden", "CSRF protection check failed")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func isSafeMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}
