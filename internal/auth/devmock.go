package auth

import (
	"errors"
	"net/http"
	"strings"
)

// DevMockAuthenticator allows local testing of BFF cookie and Bearer profiles
// without an external IdP. It is HARD-BLOCKED when APP_ENV=production.
type DevMockAuthenticator struct {
	cookieName string
}

// NewDevMockAuthenticator refuses to initialize in production.
func NewDevMockAuthenticator(appEnv, cookieName string) (*DevMockAuthenticator, error) {
	if strings.EqualFold(strings.TrimSpace(appEnv), "production") {
		return nil, errors.New("security violation: dev_mock authenticator is forbidden in production")
	}
	if cookieName == "" {
		cookieName = "app_session"
	}
	return &DevMockAuthenticator{cookieName: cookieName}, nil
}

// Authenticate accepts explicit local dev credentials via:
//  1. Headers: X-Dev-Tenant-ID + X-Dev-User-ID (optional X-Dev-Roles)
//  2. Authorization: Bearer dev:<tenant>:<user>[:<comma-roles>]
//  3. Cookie: <cookieName>=dev:<tenant>:<user>[:<comma-roles>] (sets bff_cookie profile)
func (d *DevMockAuthenticator) Authenticate(r *http.Request) (Identity, error) {
	if user := strings.TrimSpace(r.Header.Get("X-Dev-User-ID")); user != "" {
		tenant := strings.TrimSpace(r.Header.Get("X-Dev-Tenant-ID"))
		if tenant == "" {
			tenant = "dev-tenant"
		}
		return Identity{
			Subject:     user,
			TenantID:    tenant,
			Roles:       splitRoles(r.Header.Get("X-Dev-Roles")),
			AuthProfile: ProfileDevMock,
		}, nil
	}

	if authz := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(strings.ToLower(authz), "bearer dev:") {
		spec := strings.TrimSpace(authz[len("bearer "):])
		return parseDevSpec(spec, ProfileBearer)
	}

	if c, err := r.Cookie(d.cookieName); err == nil && strings.HasPrefix(c.Value, "dev:") {
		return parseDevSpec(c.Value, ProfileBFFCookie)
	}

	return Identity{}, ErrUnauthenticated
}

func parseDevSpec(spec, profile string) (Identity, error) {
	parts := strings.Split(strings.TrimPrefix(spec, "dev:"), ":")
	if len(parts) < 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return Identity{}, ErrUnauthenticated
	}
	var roles []string
	if len(parts) >= 3 {
		roles = splitRoles(parts[2])
	}
	return Identity{
		TenantID:    strings.TrimSpace(parts[0]),
		Subject:     strings.TrimSpace(parts[1]),
		Roles:       roles,
		AuthProfile: profile,
	}, nil
}

func splitRoles(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{"user"}
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
