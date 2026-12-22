package auth

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	maxJWKSBytes = 1 << 20 // 1 MiB cap for JWKS fetches
	jwksCacheTTL = 10 * time.Minute
)

// DPoPVerifier validates sender-constrained RFC 9449 DPoP proof JWTs bound to cnf.jkt.
type DPoPVerifier interface {
	Verify(r *http.Request, expectedJKT string) error
}

// OIDCConfig configures the decoupled OIDC/JWKS authenticator.
type OIDCConfig struct {
	IssuerURL    string
	Audience     string
	JWKSURL      string
	CookieName   string
	RequireDPoP  bool
	DPoPVerifier DPoPVerifier
	HTTPClient   *http.Client
}

// OIDCAuthenticator validates JWTs from external OIDC IdPs (Cognito, Entra ID,
// Auth0, Keycloak >=26.8.3) supporting both Web SPA BFF cookies and Mobile/M2M Bearer/DPoP.
type OIDCAuthenticator struct {
	cfg  OIDCConfig
	jwks *jwksCache
}

type oidcClaims struct {
	TenantID string   `json:"tenant_id"`
	Roles    []string `json:"roles"`
	Cnf      *struct {
		JKT string `json:"jkt"`
	} `json:"cnf"`
	jwt.RegisteredClaims
}

// NewOIDCAuthenticator creates an OIDC/JWKS authenticator.
func NewOIDCAuthenticator(cfg OIDCConfig) (*OIDCAuthenticator, error) {
	if cfg.IssuerURL == "" || cfg.Audience == "" || cfg.JWKSURL == "" {
		return nil, errors.New("OIDC issuer, audience, and JWKS URL are required")
	}
	if cfg.CookieName == "" {
		cfg.CookieName = "app_session"
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return &OIDCAuthenticator{
		cfg: cfg,
		jwks: &jwksCache{
			url:    cfg.JWKSURL,
			client: client,
			keys:   make(map[string]crypto.PublicKey),
		},
	}, nil
}

// Authenticate extracts and validates a JWT from Authorization header or BFF cookie.
func (a *OIDCAuthenticator) Authenticate(r *http.Request) (Identity, error) {
	rawToken, profile, err := extractToken(r, a.cfg.CookieName)
	if err != nil {
		return Identity{}, err
	}

	if a.cfg.RequireDPoP && profile == ProfileBearer {
		return Identity{}, errors.New("DPoP-bound token required")
	}

	claims := &oidcClaims{}
	token, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		func(t *jwt.Token) (any, error) {
			kid, _ := t.Header["kid"].(string)
			if kid == "" {
				return nil, errors.New("missing kid header")
			}
			return a.jwks.getKey(kid)
		},
		jwt.WithValidMethods([]string{"RS256", "ES256", "ES384"}),
		jwt.WithIssuer(a.cfg.IssuerURL),
		jwt.WithAudience(a.cfg.Audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30*time.Second),
	)
	if err != nil || !token.Valid {
		return Identity{}, ErrUnauthenticated
	}

	if claims.Subject == "" {
		return Identity{}, ErrUnauthenticated
	}

	jkt := ""
	if claims.Cnf != nil {
		jkt = claims.Cnf.JKT
	}

	// Enforce RFC 9449 DPoP verification hook when DPoP scheme or binding is present.
	if profile == ProfileDPoP || (a.cfg.RequireDPoP && profile != ProfileBFFCookie) {
		if jkt == "" {
			return Identity{}, errors.New("missing cnf.jkt binding for DPoP token")
		}
		if a.cfg.DPoPVerifier == nil {
			return Identity{}, errors.New("DPoP verifier not configured")
		}
		if err := a.cfg.DPoPVerifier.Verify(r, jkt); err != nil {
			return Identity{}, ErrUnauthenticated
		}
	}

	tenantID := claims.TenantID
	if tenantID == "" {
		tenantID = claims.Subject
	}

	return Identity{
		Subject:     claims.Subject,
		TenantID:    tenantID,
		Roles:       claims.Roles,
		AuthProfile: profile,
		DPoPJKT:     jkt,
	}, nil
}

func extractToken(r *http.Request, cookieName string) (token, profile string, err error) {
	if authz := strings.TrimSpace(r.Header.Get("Authorization")); authz != "" {
		parts := strings.SplitN(authz, " ", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
			return "", "", ErrUnauthenticated
		}
		switch strings.ToLower(parts[0]) {
		case "bearer":
			return strings.TrimSpace(parts[1]), ProfileBearer, nil
		case "dpop":
			return strings.TrimSpace(parts[1]), ProfileDPoP, nil
		default:
			return "", "", ErrUnauthenticated
		}
	}

	if cookie, err := r.Cookie(cookieName); err == nil && strings.TrimSpace(cookie.Value) != "" {
		return strings.TrimSpace(cookie.Value), ProfileBFFCookie, nil
	}

	return "", "", ErrUnauthenticated
}

type jwksCache struct {
	mu        sync.RWMutex
	url       string
	client    *http.Client
	keys      map[string]crypto.PublicKey
	expiresAt time.Time
}

type jwkDocument struct {
	Keys []jwkEntry `json:"keys"`
}

type jwkEntry struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

func (c *jwksCache) getKey(kid string) (crypto.PublicKey, error) {
	c.mu.RLock()
	if time.Now().Before(c.expiresAt) {
		if k, ok := c.keys[kid]; ok {
			c.mu.RUnlock()
			return k, nil
		}
	}
	c.mu.RUnlock()

	if err := c.refresh(); err != nil {
		return nil, err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()
	k, ok := c.keys[kid]
	if !ok {
		return nil, fmt.Errorf("unknown JWK kid %q", kid)
	}
	return k, nil
}

func (c *jwksCache) refresh() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if time.Now().Before(c.expiresAt) && len(c.keys) > 0 {
		return nil
	}

	resp, err := c.client.Get(c.url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("JWKS endpoint returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxJWKSBytes))
	if err != nil {
		return err
	}

	var doc jwkDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return err
	}

	keys := make(map[string]crypto.PublicKey, len(doc.Keys))
	for _, entry := range doc.Keys {
		if entry.Kid == "" {
			continue
		}
		if entry.Use != "" && entry.Use != "sig" {
			continue
		}
		pub, err := parseJWK(entry)
		if err != nil {
			continue
		}
		keys[entry.Kid] = pub
	}

	c.keys = keys
	c.expiresAt = time.Now().Add(jwksCacheTTL)
	return nil
}

func parseJWK(j jwkEntry) (crypto.PublicKey, error) {
	switch j.Kty {
	case "RSA":
		nBytes, err := base64.RawURLEncoding.DecodeString(j.N)
		if err != nil {
			return nil, err
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(j.E)
		if err != nil {
			return nil, err
		}
		e := 0
		for _, b := range eBytes {
			e = (e << 8) | int(b)
		}
		if e <= 0 {
			return nil, errors.New("invalid RSA exponent")
		}
		return &rsa.PublicKey{
			N: new(big.Int).SetBytes(nBytes),
			E: e,
		}, nil
	case "EC":
		var curve elliptic.Curve
		switch j.Crv {
		case "P-256":
			curve = elliptic.P256()
		case "P-384":
			curve = elliptic.P384()
		default:
			return nil, errors.New("unsupported EC curve")
		}
		xBytes, err := base64.RawURLEncoding.DecodeString(j.X)
		if err != nil {
			return nil, err
		}
		yBytes, err := base64.RawURLEncoding.DecodeString(j.Y)
		if err != nil {
			return nil, err
		}
		return &ecdsa.PublicKey{
			Curve: curve,
			X:     new(big.Int).SetBytes(xBytes),
			Y:     new(big.Int).SetBytes(yBytes),
		}, nil
	default:
		return nil, errors.New("unsupported JWK key type")
	}
}
