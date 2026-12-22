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

type fakeProfesionalesStore struct {
	items []db.Profesional
}

func (f *fakeProfesionalesStore) ListProfesionales(_ context.Context) ([]db.Profesional, error) {
	return f.items, nil
}

func (f *fakeProfesionalesStore) ListProfesionalesByEspecialidad(_ context.Context, especialidadCodigo int16) ([]db.Profesional, error) {
	out := make([]db.Profesional, 0)
	for _, it := range f.items {
		if it.EspecialidadCodigo == especialidadCodigo {
			out = append(out, it)
		}
	}
	return out, nil
}

func (f *fakeProfesionalesStore) ListProfesionalesByCentroAndEspecialidad(_ context.Context, centroID int32, especialidadCodigo int16) ([]db.Profesional, error) {
	out := make([]db.Profesional, 0)
	for _, it := range f.items {
		if it.CentroID == centroID && it.EspecialidadCodigo == especialidadCodigo {
			out = append(out, it)
		}
	}
	return out, nil
}

func (f *fakeProfesionalesStore) GetProfesionalByID(_ context.Context, id int32) (db.Profesional, error) {
	for _, it := range f.items {
		if it.ProfesionalID == id {
			return it, nil
		}
	}
	return db.Profesional{}, db.ErrNotFound
}

func newProfesionalesTestRouter(t *testing.T, store api.ProfesionalesStore) http.Handler {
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
		Logger:             observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator:      authn,
		Readiness:          fakeReady{},
		ProfesionalesStore: store,
	})
}

func TestProfesionalesEndpoints(t *testing.T) {
	store := &fakeProfesionalesStore{
		items: []db.Profesional{
			{ProfesionalID: 1, ProfesionalName: "Dra. Camila Rojas (PROF-01)", CentroID: 1, EspecialidadCodigo: 3, EspecialidadNombre: "Cardiología"},
			{ProfesionalID: 5, ProfesionalName: "Dra. Francisca Morales (PROF-05)", CentroID: 1, EspecialidadCodigo: 12, EspecialidadNombre: "Dermatología"},
		},
	}

	router := newProfesionalesTestRouter(t, store)

	// 1. Auth boundary
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/profesionales", nil)
	recUnauth := httptest.NewRecorder()
	router.ServeHTTP(recUnauth, reqUnauth)
	assertProblemJSON(t, recUnauth, http.StatusUnauthorized)

	// 2. Public demo list all
	reqAll := httptest.NewRequest(http.MethodGet, "/api/v1/demo/profesionales", nil)
	recAll := httptest.NewRecorder()
	router.ServeHTTP(recAll, reqAll)
	if recAll.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", recAll.Code, recAll.Body.String())
	}
	var all []api.ProfesionalDTO
	if err := json.Unmarshal(recAll.Body.Bytes(), &all); err != nil || len(all) != 2 {
		t.Fatalf("unexpected list: len=%d err=%v", len(all), err)
	}

	// 3. Get by id = 1
	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/profesionales/1", nil)
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec1.Code)
	}
	var p1 api.ProfesionalDTO
	if err := json.Unmarshal(rec1.Body.Bytes(), &p1); err != nil || p1.CentroID != 1 || p1.EspecialidadCodigo != 3 || p1.EspecialidadNombre != "Cardiología" {
		t.Fatalf("unexpected profesional 1: %+v err=%v", p1, err)
	}

	// 4. Missing id = 99 -> 404
	req99 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/profesionales/99", nil)
	rec99 := httptest.NewRecorder()
	router.ServeHTTP(rec99, req99)
	p404 := assertProblemJSON(t, rec99, http.StatusNotFound)
	if !strings.Contains(p404.Detail, "profesional no encontrado") {
		t.Fatalf("unexpected 404 detail: %q", p404.Detail)
	}

	// 5. Invalid id -> 400
	for _, bad := range []string{"abc", "0", "-1"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/demo/profesionales/"+bad, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertProblemJSON(t, rec, http.StatusBadRequest)
	}

	// 6. Filter by especialidad_codigo
	reqEspUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/profesionales/especialidad/3", nil)
	recEspUnauth := httptest.NewRecorder()
	router.ServeHTTP(recEspUnauth, reqEspUnauth)
	assertProblemJSON(t, recEspUnauth, http.StatusUnauthorized)

	reqEsp3 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/profesionales/especialidad/3", nil)
	recEsp3 := httptest.NewRecorder()
	router.ServeHTTP(recEsp3, reqEsp3)
	if recEsp3.Code != http.StatusOK {
		t.Fatalf("expected 200 on especialidad/3, got %d", recEsp3.Code)
	}
	var esp3 []api.ProfesionalDTO
	if err := json.Unmarshal(recEsp3.Body.Bytes(), &esp3); err != nil || len(esp3) != 1 || esp3[0].ProfesionalID != 1 {
		t.Fatalf("unexpected especialidad/3 result: %+v err=%v", esp3, err)
	}

	reqEspEmpty := httptest.NewRequest(http.MethodGet, "/api/v1/demo/profesionales/especialidad/99", nil)
	recEspEmpty := httptest.NewRecorder()
	router.ServeHTTP(recEspEmpty, reqEspEmpty)
	if recEspEmpty.Code != http.StatusOK || strings.TrimSpace(recEspEmpty.Body.String()) != "[]" {
		t.Fatalf("expected 200 [], got %d (%q)", recEspEmpty.Code, recEspEmpty.Body.String())
	}

	reqEspBad := httptest.NewRequest(http.MethodGet, "/api/v1/demo/profesionales/especialidad/abc", nil)
	recEspBad := httptest.NewRecorder()
	router.ServeHTTP(recEspBad, reqEspBad)
	assertProblemJSON(t, recEspBad, http.StatusBadRequest)

	// 7. Combined filter: centro_id + especialidad_codigo
	reqCEUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/profesionales/centro/1/especialidad/3", nil)
	recCEUnauth := httptest.NewRecorder()
	router.ServeHTTP(recCEUnauth, reqCEUnauth)
	assertProblemJSON(t, recCEUnauth, http.StatusUnauthorized)

	reqCE1 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/profesionales/centro/1/especialidad/3", nil)
	recCE1 := httptest.NewRecorder()
	router.ServeHTTP(recCE1, reqCE1)
	if recCE1.Code != http.StatusOK {
		t.Fatalf("expected 200 on centro/1/especialidad/3, got %d", recCE1.Code)
	}
	var ce1 []api.ProfesionalDTO
	if err := json.Unmarshal(recCE1.Body.Bytes(), &ce1); err != nil || len(ce1) != 1 || ce1[0].CentroID != 1 || ce1[0].EspecialidadCodigo != 3 {
		t.Fatalf("unexpected centro/1/especialidad/3 result: %+v err=%v", ce1, err)
	}

	reqCEEmpty := httptest.NewRequest(http.MethodGet, "/api/v1/demo/profesionales/centro/2/especialidad/3", nil)
	recCEEmpty := httptest.NewRecorder()
	router.ServeHTTP(recCEEmpty, reqCEEmpty)
	if recCEEmpty.Code != http.StatusOK || strings.TrimSpace(recCEEmpty.Body.String()) != "[]" {
		t.Fatalf("expected 200 [], got %d (%q)", recCEEmpty.Code, recCEEmpty.Body.String())
	}

	reqCEBad := httptest.NewRequest(http.MethodGet, "/api/v1/demo/profesionales/centro/abc/especialidad/3", nil)
	recCEBad := httptest.NewRecorder()
	router.ServeHTTP(recCEBad, reqCEBad)
	assertProblemJSON(t, recCEBad, http.StatusBadRequest)
}
