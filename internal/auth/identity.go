package auth

import (
	"context"
	"errors"
	"net/http"
)

type ctxKey string

const identityCtxKey ctxKey = "auth_identity"

const (
	// ProfileBFFCookie indicates a Web SPA request authenticated via HttpOnly BFF cookie.
	ProfileBFFCookie = "bff_cookie"
	// ProfileBearer indicates a mobile/M2M request authenticated via Authorization: Bearer.
	ProfileBearer = "bearer"
	// ProfileDPoP indicates a sender-constrained RFC 9449 DPoP request.
	ProfileDPoP = "dpop"
	// ProfileDevMock indicates a local-only development mock identity.
	ProfileDevMock = "dev_mock"
)

// ErrUnauthenticated is returned when no valid credentials are present.
var ErrUnauthenticated = errors.New("authentication required")

// Identity represents the verified caller extracted from the auth boundary.
type Identity struct {
	Subject     string
	TenantID    string
	Roles       []string
	AuthProfile string
	DPoPJKT     string
}

// Authenticator validates an inbound HTTP request and returns its verified Identity.
type Authenticator interface {
	Authenticate(r *http.Request) (Identity, error)
}

// WithIdentity stores an authenticated Identity in the request context.
func WithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, identityCtxKey, id)
}

// FromContext retrieves the authenticated Identity from context.
func FromContext(ctx context.Context) (Identity, bool) {
	if ctx == nil {
		return Identity{}, false
	}
	id, ok := ctx.Value(identityCtxKey).(Identity)
	return id, ok
}

// RequireTenantScope returns the authenticated tenant_id and subject for Anti-BOLA
// SQL queries. Never trust tenant/owner IDs supplied in URLs or request bodies.
func RequireTenantScope(ctx context.Context) (tenantID, subject string, err error) {
	id, ok := FromContext(ctx)
	if !ok || id.TenantID == "" || id.Subject == "" {
		return "", "", ErrUnauthenticated
	}
	return id.TenantID, id.Subject, nil
}

// CheckOwnership enforces Anti-BOLA tenant and owner checks against a resource.
// Handlers should return 404 Not Found on false to avoid existence oracle leaks.
func CheckOwnership(ctx context.Context, resourceTenantID, resourceOwnerID string) bool {
	id, ok := FromContext(ctx)
	if !ok || id.TenantID == "" || id.Subject == "" {
		return false
	}
	return id.TenantID == resourceTenantID && id.Subject == resourceOwnerID
}

// HasRole reports whether the caller has the specified role.
func (id Identity) HasRole(role string) bool {
	for _, r := range id.Roles {
		if r == role {
			return true
		}
	}
	return false
}
