package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/educhile1/hackaton-uc-api/internal/api"
	"github.com/educhile1/hackaton-uc-api/internal/auth"
	"github.com/educhile1/hackaton-uc-api/internal/clock"
	"github.com/educhile1/hackaton-uc-api/internal/config"
	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
	"github.com/educhile1/hackaton-uc-api/internal/observability"
)

type fakeReady struct{ err error }

func (f fakeReady) ReadyCheck(_ context.Context) error { return f.err }

func newTestRouter(t *testing.T, extra func(r chi.Router)) http.Handler {
	t.Helper()
	authn, err := auth.NewDevMockAuthenticator("development", "app_session")
	if err != nil {
		t.Fatalf("failed to create dev_mock authenticator: %v", err)
	}
	cfg := config.Config{
		AppEnv:               "development",
		AllowedOrigins:       []string{"http://localhost:3000"},
		AuthMode:             "dev_mock",
		AuthCookieName:       "app_session",
		AuthCSRFCookieName:   "csrf_token",
		RateLimitRPS:         100,
		RateLimitBurst:       100,
		PublicRateLimitRPS:   100,
		PublicRateLimitBurst: 100,
	}
	return api.NewRouter(api.RouterDeps{
		Config:        cfg,
		Logger:        observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator: authn,
		Readiness:     fakeReady{},
		ExtraV1Routes: extra,
	})
}

func assertProblemJSON(t *testing.T, resp *httptest.ResponseRecorder, expectedStatus int) httpx.ProblemDetail {
	t.Helper()
	if resp.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d (body=%s)", expectedStatus, resp.Code, resp.Body.String())
	}
	ct := resp.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "application/problem+json") {
		t.Fatalf("expected RFC 9457 Content-Type application/problem+json, got %q", ct)
	}
	var p httpx.ProblemDetail
	if err := json.Unmarshal(resp.Body.Bytes(), &p); err != nil {
		t.Fatalf("failed to parse ProblemDetail JSON: %v", err)
	}
	if p.Status != expectedStatus {
		t.Fatalf("expected ProblemDetail.Status %d, got %d", expectedStatus, p.Status)
	}
	return p
}

// TestAntiBOLA verifies that User A cannot read or mutate User B's resource.
func TestAntiBOLA(t *testing.T) {
	type ownedItem struct {
		ID       string
		TenantID string
		OwnerID  string
		Secret   string
	}
	store := map[string]ownedItem{
		"item-b": {ID: "item-b", TenantID: "tenant-1", OwnerID: "user-b", Secret: "private-b"},
		"item-c": {ID: "item-c", TenantID: "tenant-2", OwnerID: "user-a", Secret: "other-tenant"},
	}

	router := newTestRouter(t, func(r chi.Router) {
		handler := func(w http.ResponseWriter, r *http.Request) {
			itemID := chi.URLParam(r, "id")
			item, exists := store[itemID]
			if !exists || !auth.CheckOwnership(r.Context(), item.TenantID, item.OwnerID) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "resource not found")
				return
			}
			httpx.WriteJSON(w, http.StatusOK, map[string]string{"id": item.ID, "secret": item.Secret})
		}
		r.Get("/items/{id}", handler)
		r.Patch("/items/{id}", handler)
	})

	// Same tenant, different owner -> 404 RFC 9457
	for _, method := range []string{http.MethodGet, http.MethodPatch} {
		req := httptest.NewRequest(method, "/api/v1/items/item-b", nil)
		req.Header.Set("X-Dev-Tenant-ID", "tenant-1")
		req.Header.Set("X-Dev-User-ID", "user-a")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertProblemJSON(t, rec, http.StatusNotFound)
		if strings.Contains(rec.Body.String(), "private-b") {
			t.Fatalf("BOLA data leak detected in response body: %s", rec.Body.String())
		}
	}

	// Same user ID, different tenant -> 404 RFC 9457
	req := httptest.NewRequest(http.MethodGet, "/api/v1/items/item-c", nil)
	req.Header.Set("X-Dev-Tenant-ID", "tenant-1")
	req.Header.Set("X-Dev-User-ID", "user-a")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assertProblemJSON(t, rec, http.StatusNotFound)

	// Legitimate owner -> 200 OK
	reqOK := httptest.NewRequest(http.MethodGet, "/api/v1/items/item-b", nil)
	reqOK.Header.Set("X-Dev-Tenant-ID", "tenant-1")
	reqOK.Header.Set("X-Dev-User-ID", "user-b")
	recOK := httptest.NewRecorder()
	router.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected owner access 200, got %d", recOK.Code)
	}
}

// TestAntiBOPLA_UnknownFieldAndMultipleJSON verifies strict JSON decoding.
func TestAntiBOPLA_UnknownFieldAndMultipleJSON(t *testing.T) {
	router := newTestRouter(t, nil)

	cases := []struct {
		name string
		body string
	}{
		{name: "mass_assignment_role", body: `{"label":"ok","role":"admin"}`},
		{name: "unknown_only", body: `{"role":"admin"}`},
		{name: "multiple_json_objects", body: `{"label":"a"}{"label":"b"}`},
		{name: "empty_body", body: ``},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/security/validate", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Dev-Tenant-ID", "t1")
			req.Header.Set("X-Dev-User-ID", "u1")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			assertProblemJSON(t, rec, http.StatusBadRequest)
		})
	}
}

// TestPayloadTooLarge verifies that payloads > 1 MiB return 413 RFC 9457.
func TestPayloadTooLarge(t *testing.T) {
	router := newTestRouter(t, nil)

	oversized := `{"label":"` + strings.Repeat("A", (1<<20)+1024) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/security/validate", strings.NewReader(oversized))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Dev-Tenant-ID", "t1")
	req.Header.Set("X-Dev-User-ID", "u1")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assertProblemJSON(t, rec, http.StatusRequestEntityTooLarge)
}

// TestStrictCORS verifies unlisted and null origins never receive ACAO headers.
func TestStrictCORS(t *testing.T) {
	router := newTestRouter(t, nil)

	for _, origin := range []string{"https://evil.example", "null"} {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if acao := rec.Header().Get("Access-Control-Allow-Origin"); acao != "" {
			t.Fatalf("disallowed origin %q received Access-Control-Allow-Origin: %q", origin, acao)
		}

		// Preflight must be rejected with 403 RFC 9457.
		pre := httptest.NewRequest(http.MethodOptions, "/api/v1/me", nil)
		pre.Header.Set("Origin", origin)
		pre.Header.Set("Access-Control-Request-Method", "GET")
		preRec := httptest.NewRecorder()
		router.ServeHTTP(preRec, pre)
		assertProblemJSON(t, preRec, http.StatusForbidden)
	}

	// Allowed origin gets exact echo (never '*').
	reqOK := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	reqOK.Header.Set("Origin", "http://localhost:3000")
	recOK := httptest.NewRecorder()
	router.ServeHTTP(recOK, reqOK)
	if got := recOK.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("expected exact ACAO http://localhost:3000, got %q", got)
	}
}

// TestSecurityHeaders checks required response hardening headers.
func TestSecurityHeaders(t *testing.T) {
	router := newTestRouter(t, nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	expected := map[string]string{
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"Referrer-Policy":           "no-referrer",
		"Content-Security-Policy":   "default-src 'none'; frame-ancestors 'none'",
		"Strict-Transport-Security": "max-age=63072000; includeSubDomains",
		"Cache-Control":             "no-store",
	}
	for k, want := range expected {
		if got := rec.Header().Get(k); got != want {
			t.Fatalf("header %s: want %q, got %q", k, want, got)
		}
	}
}

// TestCSRFProtectionForBFFCookie verifies state-changing BFF cookie calls require CSRF proof.
func TestCSRFProtectionForBFFCookie(t *testing.T) {
	router := newTestRouter(t, nil)

	// Missing CSRF token & Sec-Fetch-Site -> 403
	req := httptest.NewRequest(http.MethodPost, "/api/v1/security/validate", strings.NewReader(`{"label":"hello"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "app_session", Value: "dev:t1:u1:user"})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assertProblemJSON(t, rec, http.StatusForbidden)

	// Matching double-submit CSRF token -> 200
	reqOK := httptest.NewRequest(http.MethodPost, "/api/v1/security/validate", strings.NewReader(`{"label":"hello"}`))
	reqOK.Header.Set("Content-Type", "application/json")
	reqOK.Header.Set("X-CSRF-Token", "tok-12345")
	reqOK.AddCookie(&http.Cookie{Name: "app_session", Value: "dev:t1:u1:user"})
	reqOK.AddCookie(&http.Cookie{Name: "csrf_token", Value: "tok-12345"})
	recOK := httptest.NewRecorder()
	router.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid CSRF token, got %d (%s)", recOK.Code, recOK.Body.String())
	}
}

// TestDevMockBlockedInProduction verifies fail-fast production guards.
func TestDevMockBlockedInProduction(t *testing.T) {
	if _, err := auth.NewDevMockAuthenticator("production", "app_session"); err == nil {
		t.Fatal("expected NewDevMockAuthenticator to fail in production")
	}

	cfg := config.Config{
		AppEnv:               "production",
		AuthMode:             "dev_mock",
		Timezone:             "America/Santiago",
		ReferenceTime:        "2026-12-16T12:00:00-03:00",
		DBHost:               "db",
		DBName:               "app",
		DBUser:               "app_runtime",
		DBPassword:           "secret",
		DBAuthProvider:       "env",
		DBSSLMode:            "verify-full",
		RateLimitRPS:         10,
		RateLimitBurst:       20,
		PublicRateLimitRPS:   10,
		PublicRateLimitBurst: 20,
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected config.Validate() to reject AUTH_MODE=dev_mock in production")
	}
}

// TestLogRedaction verifies secrets and PII are masked in structured JSON logs.
func TestLogRedaction(t *testing.T) {
	var buf bytes.Buffer
	logger := observability.NewLoggerWithWriter(&buf, "production")
	logger.Info("auth_event",
		"password", "supersecret",
		"authorization", "Bearer abc.def.ghi",
		"email", "alice@example.com",
		"raw_note", "saw eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.signature123",
	)
	out := buf.String()
	for _, leak := range []string{"supersecret", "abc.def.ghi", "alice@example.com", "signature123"} {
		if strings.Contains(out, leak) {
			t.Fatalf("log leaked sensitive value %q in output: %s", leak, out)
		}
	}
	if !strings.Contains(out, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] markers in log output: %s", out)
	}
}

type fakeClockStore struct {
	ref time.Time
}

func (f *fakeClockStore) GetSystemClock(_ context.Context) (db.SystemClockSnapshot, error) {
	return db.SystemClockSnapshot{
		ReferenceTime: f.ref,
		RealNow:       time.Now(),
		DBTimezone:    "America/Santiago",
	}, nil
}

func (f *fakeClockStore) SetReferenceTime(_ context.Context, ref time.Time) (db.SystemClockSnapshot, error) {
	f.ref = ref
	return f.GetSystemClock(context.Background())
}

// TestSystemClockSimulation validates dual-clock controls, Anti-BOPLA and feature-flag gating.
func TestSystemClockSimulation(t *testing.T) {
	appClock, err := clock.New("America/Santiago", "2026-12-16T12:00:00-03:00")
	if err != nil {
		t.Fatalf("clock.New failed: %v", err)
	}
	authn, err := auth.NewDevMockAuthenticator("development", "app_session")
	if err != nil {
		t.Fatalf("dev_mock failed: %v", err)
	}
	store := &fakeClockStore{ref: appClock.ReferenceTime()}

	makeRouter := func(allow bool) http.Handler {
		return api.NewRouter(api.RouterDeps{
			Config: config.Config{
				AppEnv:               "development",
				Timezone:             "America/Santiago",
				ReferenceTime:        "2026-12-16T12:00:00-03:00",
				AllowClockSimulation: allow,
				AuthMode:             "dev_mock",
				AuthCookieName:       "app_session",
				AuthCSRFCookieName:   "csrf_token",
				RateLimitRPS:         100,
				RateLimitBurst:       100,
				PublicRateLimitRPS:   100,
				PublicRateLimitBurst: 100,
			},
			Logger:        observability.NewLoggerWithWriter(io.Discard, "development"),
			Authenticator: authn,
			Readiness:     fakeReady{},
			Clock:         appClock,
			ClockStore:    store,
		})
	}

	// Disabled flag -> 403 Forbidden
	reqDisabled := httptest.NewRequest(http.MethodPut, "/api/v1/system/clock", strings.NewReader(`{"reference_time":"16/12/2026 14:00:00"}`))
	reqDisabled.Header.Set("Content-Type", "application/json")
	reqDisabled.Header.Set("X-Dev-Tenant-ID", "t1")
	reqDisabled.Header.Set("X-Dev-User-ID", "u1")
	recDisabled := httptest.NewRecorder()
	makeRouter(false).ServeHTTP(recDisabled, reqDisabled)
	assertProblemJSON(t, recDisabled, http.StatusForbidden)

	// Enabled + Anti-BOPLA unknown field -> 400
	enabled := makeRouter(true)
	reqBopla := httptest.NewRequest(http.MethodPut, "/api/v1/system/clock", strings.NewReader(`{"reference_time":"16/12/2026 14:00:00","role":"admin"}`))
	reqBopla.Header.Set("Content-Type", "application/json")
	reqBopla.Header.Set("X-Dev-Tenant-ID", "t1")
	reqBopla.Header.Set("X-Dev-User-ID", "u1")
	recBopla := httptest.NewRecorder()
	enabled.ServeHTTP(recBopla, reqBopla)
	assertProblemJSON(t, recBopla, http.StatusBadRequest)

	// Strict format rejections -> HTTP 400 in Spanish
	invalidBodies := []struct {
		name string
		body string
	}{
		{"missing_seconds", `{"reference_time":"16/12/2026 14:30"}`},
		{"hyphen_separator", `{"reference_time":"16-12-2026 14:30:00"}`},
		{"iso_date", `{"reference_time":"2026-12-16"}`},
		{"rfc3339", `{"reference_time":"2026-12-16T14:30:00-03:00"}`},
		{"impossible_date", `{"reference_time":"31/02/2026 10:00:00"}`},
		{"single_digit", `{"reference_time":"5/12/2026 9:05:00"}`},
		{"ampm", `{"reference_time":"16/12/2026 02:30:00 PM"}`},
		{"null_value", `{"reference_time":null}`},
		{"missing_field", `{}`},
	}
	for _, tc := range invalidBodies {
		t.Run("reject_"+tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/api/v1/system/clock", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Dev-Tenant-ID", "t1")
			req.Header.Set("X-Dev-User-ID", "u1")
			rec := httptest.NewRecorder()
			enabled.ServeHTTP(rec, req)
			p := assertProblemJSON(t, rec, http.StatusBadRequest)
			if !strings.Contains(p.Detail, "DD/MM/YYYY HH:MM:SS") {
				t.Fatalf("expected Spanish format detail containing DD/MM/YYYY HH:MM:SS, got %q", p.Detail)
			}
		})
	}

	// Valid strict Chilean timestamp -> 200 and DD/MM/YYYY HH:MM:SS
	reqOK := httptest.NewRequest(http.MethodPut, "/api/v1/system/clock", strings.NewReader(`{"reference_time":"16/12/2026 14:00:00"}`))
	reqOK.Header.Set("Content-Type", "application/json")
	reqOK.Header.Set("X-Dev-Tenant-ID", "t1")
	reqOK.Header.Set("X-Dev-User-ID", "u1")
	recOK := httptest.NewRecorder()
	enabled.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", recOK.Code, recOK.Body.String())
	}
	var rawMap map[string]any
	if err := json.Unmarshal(recOK.Body.Bytes(), &rawMap); err != nil {
		t.Fatalf("failed to parse clock response JSON: %v", err)
	}
	if rawMap["reference_time"] != "16/12/2026 14:00:00" {
		t.Fatalf("expected 16/12/2026 14:00:00, got %v", rawMap["reference_time"])
	}
	if rawMap["real_now"] == rawMap["reference_time"] {
		t.Fatal("real_now must remain separated from simulated reference_time")
	}
}

// TestDemoSystemClockPublic verifies that GET /api/v1/demo/system/clock works without
// authentication while GET /api/v1/system/clock remains protected (401).
func TestDemoSystemClockPublic(t *testing.T) {
	appClock, err := clock.New("America/Santiago", "2026-12-16T12:00:00-03:00")
	if err != nil {
		t.Fatalf("clock.New failed: %v", err)
	}
	authn, err := auth.NewDevMockAuthenticator("development", "app_session")
	if err != nil {
		t.Fatalf("dev_mock failed: %v", err)
	}
	store := &fakeClockStore{ref: appClock.ReferenceTime()}

	router := api.NewRouter(api.RouterDeps{
		Config: config.Config{
			AppEnv:               "development",
			Timezone:             "America/Santiago",
			ReferenceTime:        "2026-12-16T12:00:00-03:00",
			AllowClockSimulation: true,
			AuthMode:             "dev_mock",
			AuthCookieName:       "app_session",
			AuthCSRFCookieName:   "csrf_token",
			RateLimitRPS:         100,
			RateLimitBurst:       100,
			PublicRateLimitRPS:   100,
			PublicRateLimitBurst: 100,
		},
		Logger:        observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator: authn,
		Readiness:     fakeReady{},
		Clock:         appClock,
		ClockStore:    store,
	})

	// Public demo route -> 200 OK without auth headers
	reqDemo := httptest.NewRequest(http.MethodGet, "/api/v1/demo/system/clock", nil)
	recDemo := httptest.NewRecorder()
	router.ServeHTTP(recDemo, reqDemo)
	if recDemo.Code != http.StatusOK {
		t.Fatalf("expected 200 on demo clock, got %d (%s)", recDemo.Code, recDemo.Body.String())
	}
	var rawMap map[string]any
	if err := json.Unmarshal(recDemo.Body.Bytes(), &rawMap); err != nil {
		t.Fatalf("failed to parse demo clock response: %v", err)
	}
	if rawMap["timezone"] != "America/Santiago" {
		t.Fatalf("expected timezone America/Santiago, got %v", rawMap["timezone"])
	}
	if rawMap["reference_time"] != "16/12/2026 12:00:00" {
		t.Fatalf("expected reference_time 16/12/2026 12:00:00, got %v", rawMap["reference_time"])
	}
	realNow, _ := rawMap["real_now"].(string)
	if len(realNow) != len("02/01/2006 15:04:05") || realNow[2] != '/' || realNow[5] != '/' || realNow[10] != ' ' || realNow[13] != ':' || realNow[16] != ':' {
		t.Fatalf("expected real_now in strict DD/MM/YYYY HH:MM:SS format, got %q", realNow)
	}

	// Protected route -> still 401 without auth headers
	reqProtected := httptest.NewRequest(http.MethodGet, "/api/v1/system/clock", nil)
	recProtected := httptest.NewRecorder()
	router.ServeHTTP(recProtected, reqProtected)
	assertProblemJSON(t, recProtected, http.StatusUnauthorized)
}
