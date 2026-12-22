package config

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/educhile1/hackaton-uc-api/internal/clock"
)

// DBCredentialProvider abstracts PostgreSQL DSN construction so local env vars
// can be replaced cleanly with GCP Cloud SQL IAM Auth or AWS RDS IAM Auth in cloud.
type DBCredentialProvider interface {
	BuildDSN(ctx context.Context) (string, error)
}

// Config holds all validated runtime configuration. Fail-fast at startup.
type Config struct {
	AppEnv               string
	HTTPAddr             string
	Timezone             string
	ReferenceTime        string
	AllowClockSimulation bool
	AllowedOrigins       []string
	TrustProxyHeaders bool

	AuthMode           string
	OIDCIssuerURL      string
	OIDCAudience       string
	OIDCJWKSURL        string
	AuthCookieName     string
	AuthCSRFCookieName string
	AuthRequireDPoP    bool

	RateLimitRPS         float64
	RateLimitBurst       int
	PublicRateLimitRPS   float64
	PublicRateLimitBurst int

	DBAuthProvider string
	DBHost         string
	DBPort         string
	DBName         string
	DBUser         string
	DBPassword     string
	DBSSLMode      string
	DBSSLRootCert  string
}

// Load reads and strictly validates configuration from environment variables.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:               strings.ToLower(getEnv("APP_ENV", "development")),
		HTTPAddr:             getEnv("HTTP_ADDR", ":8080"),
		Timezone:             getEnv("TZ", clock.DefaultTimezone),
		ReferenceTime:        getEnv("APP_REFERENCE_TIME", clock.DefaultReferenceTimeRFC3339),
		AllowClockSimulation: getBool("ALLOW_CLOCK_SIMULATION", false),
		TrustProxyHeaders:    getBool("TRUST_PROXY_HEADERS", false),
		AuthMode:             strings.ToLower(getEnv("AUTH_MODE", "oidc")),
		OIDCIssuerURL:        strings.TrimSpace(os.Getenv("OIDC_ISSUER_URL")),
		OIDCAudience:         strings.TrimSpace(os.Getenv("OIDC_AUDIENCE")),
		OIDCJWKSURL:          strings.TrimSpace(os.Getenv("OIDC_JWKS_URL")),
		AuthCookieName:       getEnv("AUTH_COOKIE_NAME", "app_session"),
		AuthCSRFCookieName:   getEnv("AUTH_CSRF_COOKIE_NAME", "csrf_token"),
		AuthRequireDPoP:      getBool("AUTH_REQUIRE_DPOP", false),
		RateLimitRPS:         getFloat("RATE_LIMIT_RPS", 20),
		RateLimitBurst:       getInt("RATE_LIMIT_BURST", 40),
		PublicRateLimitRPS:   getFloat("PUBLIC_RATE_LIMIT_RPS", 30),
		PublicRateLimitBurst: getInt("PUBLIC_RATE_LIMIT_BURST", 60),
		DBAuthProvider:       strings.ToLower(getEnv("DB_AUTH_PROVIDER", "env")),
		DBHost:               strings.TrimSpace(os.Getenv("DB_HOST")),
		DBPort:               getEnv("DB_PORT", "5432"),
		DBName:               strings.TrimSpace(os.Getenv("POSTGRES_DB")),
		DBUser:               getEnv("DB_RUNTIME_USER", "app_runtime"),
		DBPassword:           os.Getenv("DB_RUNTIME_PASSWORD"),
		DBSSLMode:            strings.ToLower(getEnv("DB_SSLMODE", "verify-full")),
		DBSSLRootCert:        strings.TrimSpace(os.Getenv("DB_SSLROOTCERT")),
	}

	rawOrigins := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS"))
	if rawOrigins != "" {
		origins, err := parseAllowedOrigins(rawOrigins)
		if err != nil {
			return Config{}, err
		}
		cfg.AllowedOrigins = origins
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate enforces fail-fast security invariants across environments.
func (c Config) Validate() error {
	switch c.AppEnv {
	case "development", "staging", "production":
	default:
		return fmt.Errorf("invalid APP_ENV %q (must be development, staging, or production)", c.AppEnv)
	}

	switch c.AuthMode {
	case "oidc", "dev_mock":
	default:
		return fmt.Errorf("invalid AUTH_MODE %q (must be oidc or dev_mock)", c.AuthMode)
	}

	// Hard guardrail: NEVER allow dev_mock auth in production.
	if c.AppEnv == "production" && c.AuthMode == "dev_mock" {
		return errors.New("security violation: AUTH_MODE=dev_mock is forbidden when APP_ENV=production")
	}

	if c.AuthMode == "oidc" {
		if c.OIDCIssuerURL == "" || c.OIDCAudience == "" {
			return errors.New("OIDC_ISSUER_URL and OIDC_AUDIENCE are required when AUTH_MODE=oidc")
		}
		if c.OIDCJWKSURL == "" {
			return errors.New("OIDC_JWKS_URL is required when AUTH_MODE=oidc")
		}
		if c.AppEnv == "production" {
			if !strings.HasPrefix(strings.ToLower(c.OIDCIssuerURL), "https://") ||
				!strings.HasPrefix(strings.ToLower(c.OIDCJWKSURL), "https://") {
				return errors.New("OIDC_ISSUER_URL and OIDC_JWKS_URL must use HTTPS in production")
			}
		}
	}

	if c.DBHost == "" || c.DBName == "" || c.DBUser == "" {
		return errors.New("DB_HOST, POSTGRES_DB, and DB_RUNTIME_USER are required")
	}
	if c.DBAuthProvider == "env" && c.DBPassword == "" {
		return errors.New("DB_RUNTIME_PASSWORD is required when DB_AUTH_PROVIDER=env")
	}
	if c.AppEnv == "production" && c.DBSSLMode != "verify-full" {
		return errors.New("security violation: DB_SSLMODE must be 'verify-full' in production")
	}

	if c.RateLimitRPS <= 0 || c.RateLimitBurst <= 0 || c.PublicRateLimitRPS <= 0 || c.PublicRateLimitBurst <= 0 {
		return errors.New("rate limit RPS and burst values must be positive")
	}

	if _, err := clock.New(c.Timezone, c.ReferenceTime); err != nil {
		return err
	}

	return nil
}

// NewDBCredentialProvider returns the configured DSN/token provider.
func (c Config) NewDBCredentialProvider() (DBCredentialProvider, error) {
	switch c.DBAuthProvider {
	case "env":
		return &EnvCredentialProvider{cfg: c}, nil
	case "gcp_cloudsql_iam":
		return nil, errors.New("gcp_cloudsql_iam provider stub: wire cloud.google.com/go/cloudsqlconn when deploying to GCP")
	case "aws_rds_iam":
		return nil, errors.New("aws_rds_iam provider stub: wire aws-sdk-go-v2/feature/rds/auth when deploying to AWS")
	default:
		return nil, fmt.Errorf("unsupported DB_AUTH_PROVIDER %q", c.DBAuthProvider)
	}
}

// EnvCredentialProvider builds a safe URL-encoded PostgreSQL DSN enforcing extended protocol.
type EnvCredentialProvider struct {
	cfg Config
}

// BuildDSN returns a DSN configured for pgx extended query protocol and TLS verification.
func (p *EnvCredentialProvider) BuildDSN(_ context.Context) (string, error) {
	q := url.Values{}
	q.Set("sslmode", p.cfg.DBSSLMode)
	q.Set("default_query_exec_mode", "cache_statement")
	tz := strings.TrimSpace(p.cfg.Timezone)
	if tz == "" {
		tz = clock.DefaultTimezone
	}
	q.Set("TimeZone", tz)
	if p.cfg.DBSSLRootCert != "" {
		q.Set("sslrootcert", p.cfg.DBSSLRootCert)
	}

	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.cfg.DBUser, p.cfg.DBPassword),
		Host:     fmt.Sprintf("%s:%s", p.cfg.DBHost, p.cfg.DBPort),
		Path:     "/" + p.cfg.DBName,
		RawQuery: q.Encode(),
	}
	return u.String(), nil
}

func parseAllowedOrigins(raw string) ([]string, error) {
	parts := strings.Split(raw, ",")
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))

	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if origin == "" {
			continue
		}
		if origin == "*" || strings.EqualFold(origin, "null") {
			return nil, fmt.Errorf("invalid ALLOWED_ORIGINS entry %q: wildcard '*' and 'null' are forbidden", origin)
		}
		u, err := url.Parse(origin)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("invalid ALLOWED_ORIGINS entry %q: must be scheme://host[:port]", origin)
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return nil, fmt.Errorf("invalid ALLOWED_ORIGINS entry %q: scheme must be http or https", origin)
		}
		if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
			return nil, fmt.Errorf("invalid ALLOWED_ORIGINS entry %q: origin must not contain path, query, or fragment", origin)
		}
		normalized := u.Scheme + "://" + u.Host
		if _, exists := seen[normalized]; !exists {
			seen[normalized] = struct{}{}
			out = append(out, normalized)
		}
	}
	return out, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getFloat(key string, fallback float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return f
}
