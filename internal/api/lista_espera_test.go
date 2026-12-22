package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/educhile1/hackaton-uc-api/internal/api"
	"github.com/educhile1/hackaton-uc-api/internal/auth"
	"github.com/educhile1/hackaton-uc-api/internal/config"
	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/observability"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

type fakeListaEsperaStore struct {
	items []db.ListaEsperaItem
}

func (f *fakeListaEsperaStore) ListListaEspera(_ context.Context) ([]db.ListaEsperaItem, error) {
	return f.items, nil
}

func (f *fakeListaEsperaStore) GetListaEsperaByID(_ context.Context, id int32) (db.ListaEsperaItem, error) {
	for _, it := range f.items {
		if it.ListaEsperaID == id {
			return it, nil
		}
	}
	return db.ListaEsperaItem{}, db.ErrNotFound
}

func (f *fakeListaEsperaStore) ListListaEsperaByCentroAndEspecialidad(_ context.Context, centroID int32, especialidadCodigo int16) ([]db.ListaEsperaItem, error) {
	out := make([]db.ListaEsperaItem, 0)
	for _, it := range f.items {
		if it.CentroID == centroID && it.EspecialidadCodigo == especialidadCodigo {
			out = append(out, it)
		}
	}
	return out, nil
}

func newListaEsperaTestRouter(t *testing.T, store api.ListaEsperaStore) http.Handler {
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
		Logger:           observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator:    authn,
		Readiness:        fakeReady{},
		ListaEsperaStore: store,
	})
}

func TestListaEsperaEndpoints(t *testing.T) {
	store := &fakeListaEsperaStore{
		items: []db.ListaEsperaItem{
			{
				ListaEsperaID:       1,
				PacienteID:          60,
				NumeroIdentificador: "PAC-060",
				CentroID:            1,
				CentroNombre:        "Centro Médico Aurora Providencia (ficticio)",
				EspecialidadCodigo:  12,
				EspecialidadNombre:  "Dermatología",
				PrioridadID:         1,
				PrioridadNombre:     "Alta",
				FechaIngreso:        timex.NewChileDate(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)),
			},
			{
				ListaEsperaID:       2,
				PacienteID:          70,
				NumeroIdentificador: "PAC-070",
				CentroID:            2,
				CentroNombre:        "Centro Médico Aurora Ñuñoa (ficticio)",
				EspecialidadCodigo:  3,
				EspecialidadNombre:  "Cardiología",
				PrioridadID:         1,
				PrioridadNombre:     "Alta",
				FechaIngreso:        timex.NewChileDate(time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)),
			},
		},
	}

	router := newListaEsperaTestRouter(t, store)

	// 1. Auth boundary
	for _, path := range []string{"/api/v1/lista-espera", "/api/v1/lista-espera/centro/1/especialidad/12"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertProblemJSON(t, rec, http.StatusUnauthorized)
	}

	// 2. List all -> strict DD/MM/YYYY fecha_ingreso
	reqAll := httptest.NewRequest(http.MethodGet, "/api/v1/demo/lista-espera", nil)
	recAll := httptest.NewRecorder()
	router.ServeHTTP(recAll, reqAll)
	if recAll.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", recAll.Code, recAll.Body.String())
	}
	if !strings.Contains(recAll.Body.String(), `"fecha_ingreso":"24/11/2026"`) {
		t.Fatalf("expected strict DD/MM/YYYY fecha_ingreso 24/11/2026, got %s", recAll.Body.String())
	}

	// 3. Filter by centro_id + especialidad_codigo
	reqFilter := httptest.NewRequest(http.MethodGet, "/api/v1/demo/lista-espera/centro/1/especialidad/12", nil)
	recFilter := httptest.NewRecorder()
	router.ServeHTTP(recFilter, reqFilter)
	if recFilter.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recFilter.Code)
	}
	var filtered []map[string]any
	if err := json.Unmarshal(recFilter.Body.Bytes(), &filtered); err != nil || len(filtered) != 1 || filtered[0]["numero_identificador"] != "PAC-060" {
		t.Fatalf("unexpected filtered result: %+v err=%v", filtered, err)
	}

	// 4. Empty filter -> []
	reqEmpty := httptest.NewRequest(http.MethodGet, "/api/v1/demo/lista-espera/centro/2/especialidad/12", nil)
	recEmpty := httptest.NewRecorder()
	router.ServeHTTP(recEmpty, reqEmpty)
	if recEmpty.Code != http.StatusOK || strings.TrimSpace(recEmpty.Body.String()) != "[]" {
		t.Fatalf("expected 200 [], got %d (%q)", recEmpty.Code, recEmpty.Body.String())
	}

	// 5. Get by ID + 404 + 400
	reqID := httptest.NewRequest(http.MethodGet, "/api/v1/demo/lista-espera/1", nil)
	recID := httptest.NewRecorder()
	router.ServeHTTP(recID, reqID)
	if recID.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recID.Code)
	}

	req404 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/lista-espera/999", nil)
	rec404 := httptest.NewRecorder()
	router.ServeHTTP(rec404, req404)
	assertProblemJSON(t, rec404, http.StatusNotFound)

	req400 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/lista-espera/centro/abc/especialidad/12", nil)
	rec400 := httptest.NewRecorder()
	router.ServeHTTP(rec400, req400)
	assertProblemJSON(t, rec400, http.StatusBadRequest)
}
