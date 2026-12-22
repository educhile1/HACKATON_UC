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

type fakePacientesStore struct {
	items []db.Paciente
}

func (f *fakePacientesStore) ListPacientes(_ context.Context) ([]db.Paciente, error) {
	return f.items, nil
}

func (f *fakePacientesStore) GetPacienteByID(_ context.Context, id int32) (db.Paciente, error) {
	for _, it := range f.items {
		if it.PacienteID == id {
			return it, nil
		}
	}
	return db.Paciente{}, db.ErrNotFound
}

func newPacientesTestRouter(t *testing.T, store api.PacientesStore) http.Handler {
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
		Logger:         observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator:  authn,
		Readiness:      fakeReady{},
		PacientesStore: store,
	})
}

func TestPacientesEndpoints(t *testing.T) {
	store := &fakePacientesStore{
		items: []db.Paciente{
			{PacienteID: 60, NumeroIdentificador: "PAC-060", TipoIdentificadorCodigo: 7, TipoIdentificadorValor: "Número de Historia Clínica"},
			{PacienteID: 191, NumeroIdentificador: "PAC-191", TipoIdentificadorCodigo: 7, TipoIdentificadorValor: "Número de Historia Clínica"},
		},
	}

	router := newPacientesTestRouter(t, store)

	// 1. Auth boundary
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/pacientes", nil)
	recUnauth := httptest.NewRecorder()
	router.ServeHTTP(recUnauth, reqUnauth)
	assertProblemJSON(t, recUnauth, http.StatusUnauthorized)

	// 2. Public demo list all
	reqAll := httptest.NewRequest(http.MethodGet, "/api/v1/demo/pacientes", nil)
	recAll := httptest.NewRecorder()
	router.ServeHTTP(recAll, reqAll)
	if recAll.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", recAll.Code, recAll.Body.String())
	}
	var all []api.PacienteDTO
	if err := json.Unmarshal(recAll.Body.Bytes(), &all); err != nil || len(all) != 2 {
		t.Fatalf("unexpected list: len=%d err=%v", len(all), err)
	}

	// 3. Get by id = 60
	req60 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/pacientes/60", nil)
	rec60 := httptest.NewRecorder()
	router.ServeHTTP(rec60, req60)
	if rec60.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec60.Code)
	}
	var p60 api.PacienteDTO
	if err := json.Unmarshal(rec60.Body.Bytes(), &p60); err != nil || p60.NumeroIdentificador != "PAC-060" || p60.TipoIdentificadorCodigo != 7 {
		t.Fatalf("unexpected paciente 60: %+v err=%v", p60, err)
	}

	// 4. Missing id = 9999 -> 404
	req9999 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/pacientes/9999", nil)
	rec9999 := httptest.NewRecorder()
	router.ServeHTTP(rec9999, req9999)
	p404 := assertProblemJSON(t, rec9999, http.StatusNotFound)
	if !strings.Contains(p404.Detail, "paciente no encontrado") {
		t.Fatalf("unexpected 404 detail: %q", p404.Detail)
	}

	// 5. Invalid id -> 400
	for _, bad := range []string{"abc", "0", "-1"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/demo/pacientes/"+bad, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertProblemJSON(t, rec, http.StatusBadRequest)
	}
}
