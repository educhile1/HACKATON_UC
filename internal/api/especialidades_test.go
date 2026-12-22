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

type fakeEspecialidadesStore struct {
	items []db.Especialidad
}

func (f *fakeEspecialidadesStore) ListEspecialidades(_ context.Context) ([]db.Especialidad, error) {
	return f.items, nil
}

func (f *fakeEspecialidadesStore) GetEspecialidadByCodigo(_ context.Context, codigo int16) (db.Especialidad, error) {
	for _, it := range f.items {
		if it.EspecialidadCodigo == codigo {
			return it, nil
		}
	}
	return db.Especialidad{}, db.ErrNotFound
}

func newEspecialidadesTestRouter(t *testing.T, store api.EspecialidadesStore) http.Handler {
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
		Logger:              observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator:       authn,
		Readiness:           fakeReady{},
		EspecialidadesStore: store,
	})
}

func TestEspecialidadesEndpoints(t *testing.T) {
	store := &fakeEspecialidadesStore{
		items: []db.Especialidad{
			{EspecialidadCodigo: 1, Nombre: "Anatomía Patológica"},
			{EspecialidadCodigo: 5, Nombre: "Cirugía de Cabeza, Cuello y Maxilofacial"},
			{EspecialidadCodigo: 59, Nombre: "Hemato-Oncología Pediátrica"},
			{EspecialidadCodigo: 70, Nombre: "Mastología (Cirugía de mamas)"},
			{EspecialidadCodigo: 76, Nombre: "Neurorradiología"},
		},
	}

	router := newEspecialidadesTestRouter(t, store)

	// 1. Protected route without auth -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/especialidades", nil)
	recUnauth := httptest.NewRecorder()
	router.ServeHTTP(recUnauth, reqUnauth)
	assertProblemJSON(t, recUnauth, http.StatusUnauthorized)

	// 2. Public demo list all -> 200 OK
	reqAll := httptest.NewRequest(http.MethodGet, "/api/v1/demo/especialidades", nil)
	recAll := httptest.NewRecorder()
	router.ServeHTTP(recAll, reqAll)
	if recAll.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", recAll.Code, recAll.Body.String())
	}
	var all []api.EspecialidadDTO
	if err := json.Unmarshal(recAll.Body.Bytes(), &all); err != nil {
		t.Fatalf("failed to decode list: %v", err)
	}
	if len(all) != 5 || all[1].Nombre != "Cirugía de Cabeza, Cuello y Maxilofacial" {
		t.Fatalf("unexpected list: %+v", all)
	}

	// 3. Get by id = 1 (authenticated) and 70 (public demo)
	reqOneAuth := httptest.NewRequest(http.MethodGet, "/api/v1/especialidades/1", nil)
	reqOneAuth.Header.Set("X-Dev-Tenant-ID", "t1")
	reqOneAuth.Header.Set("X-Dev-User-ID", "u1")
	recOneAuth := httptest.NewRecorder()
	router.ServeHTTP(recOneAuth, reqOneAuth)
	if recOneAuth.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/especialidades/1, got %d", recOneAuth.Code)
	}
	var one api.EspecialidadDTO
	if err := json.Unmarshal(recOneAuth.Body.Bytes(), &one); err != nil || one.EspecialidadCodigo != 1 || one.Nombre != "Anatomía Patológica" {
		t.Fatalf("unexpected get by id=1: %+v (err=%v)", one, err)
	}

	req70 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/especialidades/70", nil)
	rec70 := httptest.NewRecorder()
	router.ServeHTTP(rec70, req70)
	if rec70.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/demo/especialidades/70, got %d", rec70.Code)
	}
	var e70 api.EspecialidadDTO
	if err := json.Unmarshal(rec70.Body.Bytes(), &e70); err != nil || e70.Nombre != "Mastología (Cirugía de mamas)" {
		t.Fatalf("unexpected get by id=70: %+v (err=%v)", e70, err)
	}

	// 4. Missing id = 99 -> 404 RFC 9457 in Spanish
	reqMissing := httptest.NewRequest(http.MethodGet, "/api/v1/demo/especialidades/99", nil)
	recMissing := httptest.NewRecorder()
	router.ServeHTTP(recMissing, reqMissing)
	p404 := assertProblemJSON(t, recMissing, http.StatusNotFound)
	if !strings.Contains(p404.Detail, "especialidad no encontrada") {
		t.Fatalf("expected Spanish 404 detail, got %q", p404.Detail)
	}

	// 5. Invalid id -> 400 RFC 9457 in Spanish
	for _, bad := range []string{"abc", "0", "-1", "99999"} {
		reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/demo/especialidades/"+bad, nil)
		recBad := httptest.NewRecorder()
		router.ServeHTTP(recBad, reqBad)
		p400 := assertProblemJSON(t, recBad, http.StatusBadRequest)
		if !strings.Contains(p400.Detail, "código de especialidad inválido") {
			t.Fatalf("expected Spanish 400 detail for %q, got %q", bad, p400.Detail)
		}
	}
}
