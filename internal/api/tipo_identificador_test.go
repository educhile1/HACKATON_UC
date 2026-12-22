package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/educhile1/hackaton-uc-api/internal/api"
	"github.com/educhile1/hackaton-uc-api/internal/auth"
	"github.com/educhile1/hackaton-uc-api/internal/config"
	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/observability"
)

type fakeTipoIdentificadorStore struct {
	items []db.TipoIdentificador
}

func (f *fakeTipoIdentificadorStore) ListTiposIdentificador(_ context.Context) ([]db.TipoIdentificador, error) {
	return f.items, nil
}

func (f *fakeTipoIdentificadorStore) GetTipoIdentificadorByCodigo(_ context.Context, codigo int32) (db.TipoIdentificador, error) {
	for _, it := range f.items {
		if it.Codigo == codigo {
			return it, nil
		}
	}
	return db.TipoIdentificador{}, db.ErrNotFound
}

func newTipoIDTestRouter(t *testing.T, store api.TipoIdentificadorStore) http.Handler {
	t.Helper()
	authn, err := auth.NewDevMockAuthenticator("development", "app_session")
	if err != nil {
		t.Fatalf("dev_mock failed: %v", err)
	}
	return api.NewRouter(api.RouterDeps{
		Config: config.Config{
			AppEnv:               "development",
			AuthMode:             "dev_mock",
			AuthCookieName:       "app_session",
			AuthCSRFCookieName:   "csrf_token",
			RateLimitRPS:         100,
			RateLimitBurst:       100,
			PublicRateLimitRPS:   100,
			PublicRateLimitBurst: 100,
		},
		Logger:                 observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator:          authn,
		Readiness:              fakeReady{},
		TipoIdentificadorStore: store,
	})
}

func TestTipoIdentificadorEndpoints(t *testing.T) {
	store := &fakeTipoIdentificadorStore{
		items: []db.TipoIdentificador{
			{Codigo: 1, Valor: "RUN"},
			{Codigo: 2, Valor: "RUN Materno / Progenitor (a)"},
			{Codigo: 4, Valor: "Número de Pasaporte"},
			{Codigo: 5, Valor: "Número de Documento Identificador de País de Origen"},
			{Codigo: 6, Valor: "Número de Identificador Provisorio (NIP)"},
			{Codigo: 7, Valor: "Número de Historia Clínica"},
			{Codigo: 8, Valor: "Identificación Provisoria del Estudiante (IPE)"},
		},
	}

	router := newTipoIDTestRouter(t, store)

	// 1. Protected route without auth -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/tipos-identificador", nil)
	recUnauth := httptest.NewRecorder()
	router.ServeHTTP(recUnauth, reqUnauth)
	assertProblemJSON(t, recUnauth, http.StatusUnauthorized)

	// 2. Public demo list all -> 200 OK with 7 entries and intact accents
	reqAll := httptest.NewRequest(http.MethodGet, "/api/v1/demo/tipos-identificador", nil)
	recAll := httptest.NewRecorder()
	router.ServeHTTP(recAll, reqAll)
	if recAll.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", recAll.Code, recAll.Body.String())
	}
	var all []api.TipoIdentificadorDTO
	if err := json.Unmarshal(recAll.Body.Bytes(), &all); err != nil {
		t.Fatalf("failed to decode list: %v", err)
	}
	if len(all) != 7 {
		t.Fatalf("expected 7 entries, got %d", len(all))
	}
	if all[2].Codigo != 4 || all[2].Valor != "Número de Pasaporte" {
		t.Fatalf("unexpected entry at index 2: %+v", all[2])
	}

	// 3. Get by codigo = 1 (authenticated) and codigo = 4 (public demo)
	reqOneAuth := httptest.NewRequest(http.MethodGet, "/api/v1/tipos-identificador/1", nil)
	reqOneAuth.Header.Set("X-Dev-Tenant-ID", "t1")
	reqOneAuth.Header.Set("X-Dev-User-ID", "u1")
	recOneAuth := httptest.NewRecorder()
	router.ServeHTTP(recOneAuth, reqOneAuth)
	if recOneAuth.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/tipos-identificador/1, got %d", recOneAuth.Code)
	}
	var one api.TipoIdentificadorDTO
	if err := json.Unmarshal(recOneAuth.Body.Bytes(), &one); err != nil || one.Codigo != 1 || one.Valor != "RUN" {
		t.Fatalf("unexpected get by id result: %+v (err=%v)", one, err)
	}

	reqFour := httptest.NewRequest(http.MethodGet, "/api/v1/demo/tipos-identificador/4", nil)
	recFour := httptest.NewRecorder()
	router.ServeHTTP(recFour, reqFour)
	if recFour.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/demo/tipos-identificador/4, got %d", recFour.Code)
	}
	var four api.TipoIdentificadorDTO
	if err := json.Unmarshal(recFour.Body.Bytes(), &four); err != nil || four.Valor != "Número de Pasaporte" {
		t.Fatalf("unexpected get by id=4 result: %+v (err=%v)", four, err)
	}

	// 4. Missing codigo = 3 -> 404 RFC 9457 in Spanish
	reqMissing := httptest.NewRequest(http.MethodGet, "/api/v1/demo/tipos-identificador/3", nil)
	recMissing := httptest.NewRecorder()
	router.ServeHTTP(recMissing, reqMissing)
	p404 := assertProblemJSON(t, recMissing, http.StatusNotFound)
	if !strings.Contains(p404.Detail, "no encontrado") {
		t.Fatalf("expected Spanish 404 detail, got %q", p404.Detail)
	}

	// 5. Invalid codigo -> 400 RFC 9457 in Spanish
	for _, bad := range []string{"abc", "0", "-1"} {
		reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/demo/tipos-identificador/"+bad, nil)
		recBad := httptest.NewRecorder()
		router.ServeHTTP(recBad, reqBad)
		p400 := assertProblemJSON(t, recBad, http.StatusBadRequest)
		if !strings.Contains(p400.Detail, "código de tipo de identificador inválido") {
			t.Fatalf("expected Spanish 400 detail for %q, got %q", bad, p400.Detail)
		}
	}
}
