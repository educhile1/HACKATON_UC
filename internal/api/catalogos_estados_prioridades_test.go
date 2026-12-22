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

type fakeEstadosCitaStore struct {
	items []db.EstadoCita
}

func (f *fakeEstadosCitaStore) ListEstadosCita(_ context.Context) ([]db.EstadoCita, error) {
	return f.items, nil
}

func (f *fakeEstadosCitaStore) GetEstadoCitaByID(_ context.Context, id int16) (db.EstadoCita, error) {
	for _, it := range f.items {
		if it.EstadoCitaID == id {
			return it, nil
		}
	}
	return db.EstadoCita{}, db.ErrNotFound
}

type fakePrioridadesEsperaStore struct {
	items []db.PrioridadEspera
}

func (f *fakePrioridadesEsperaStore) ListPrioridadesEspera(_ context.Context) ([]db.PrioridadEspera, error) {
	return f.items, nil
}

func (f *fakePrioridadesEsperaStore) GetPrioridadEsperaByID(_ context.Context, id int16) (db.PrioridadEspera, error) {
	for _, it := range f.items {
		if it.PrioridadID == id {
			return it, nil
		}
	}
	return db.PrioridadEspera{}, db.ErrNotFound
}

func newEstadosPrioridadesTestRouter(t *testing.T, es api.EstadosCitaStore, ps api.PrioridadesEsperaStore) http.Handler {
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
		EstadosCitaStore:       es,
		PrioridadesEsperaStore: ps,
	})
}

func TestEstadosCitaAndPrioridadesEsperaEndpoints(t *testing.T) {
	estados := &fakeEstadosCitaStore{
		items: []db.EstadoCita{
			{EstadoCitaID: 1, Codigo: "agendada", Nombre: "Agendada", EsFinal: false},
			{EstadoCitaID: 2, Codigo: "confirmada", Nombre: "Confirmada", EsFinal: false},
			{EstadoCitaID: 3, Codigo: "llego", Nombre: "Llegó", EsFinal: false},
			{EstadoCitaID: 4, Codigo: "atendida", Nombre: "Atendida", EsFinal: true},
			{EstadoCitaID: 5, Codigo: "cancelada", Nombre: "Cancelada", EsFinal: true},
			{EstadoCitaID: 6, Codigo: "no_asistio", Nombre: "No asistió", EsFinal: true},
		},
	}
	prioridades := &fakePrioridadesEsperaStore{
		items: []db.PrioridadEspera{
			{PrioridadID: 1, Codigo: "alta", Nombre: "Alta"},
			{PrioridadID: 2, Codigo: "media", Nombre: "Media"},
			{PrioridadID: 3, Codigo: "baja", Nombre: "Baja"},
		},
	}

	router := newEstadosPrioridadesTestRouter(t, estados, prioridades)

	// 1. Auth boundary (401 without auth)
	for _, path := range []string{"/api/v1/estados-cita", "/api/v1/prioridades-espera"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertProblemJSON(t, rec, http.StatusUnauthorized)
	}

	// 2. estados_cita list all (6) & get by id = 3
	reqEsAll := httptest.NewRequest(http.MethodGet, "/api/v1/demo/estados-cita", nil)
	recEsAll := httptest.NewRecorder()
	router.ServeHTTP(recEsAll, reqEsAll)
	if recEsAll.Code != http.StatusOK {
		t.Fatalf("expected 200 on demo estados-cita, got %d", recEsAll.Code)
	}
	var esList []api.EstadoCitaDTO
	if err := json.Unmarshal(recEsAll.Body.Bytes(), &esList); err != nil || len(esList) != 6 {
		t.Fatalf("unexpected estados_cita list: len=%d err=%v", len(esList), err)
	}

	reqEs3 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/estados-cita/3", nil)
	recEs3 := httptest.NewRecorder()
	router.ServeHTTP(recEs3, reqEs3)
	if recEs3.Code != http.StatusOK {
		t.Fatalf("expected 200 on estados-cita/3, got %d", recEs3.Code)
	}
	var es3 api.EstadoCitaDTO
	if err := json.Unmarshal(recEs3.Body.Bytes(), &es3); err != nil || es3.Nombre != "Llegó" || es3.EsFinal {
		t.Fatalf("unexpected estado_cita 3: %+v err=%v", es3, err)
	}

	reqEs404 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/estados-cita/99", nil)
	recEs404 := httptest.NewRecorder()
	router.ServeHTTP(recEs404, reqEs404)
	pEs404 := assertProblemJSON(t, recEs404, http.StatusNotFound)
	if !strings.Contains(pEs404.Detail, "estado de cita no encontrado") {
		t.Fatalf("unexpected 404 detail: %q", pEs404.Detail)
	}

	for _, bad := range []string{"abc", "0", "-1"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/demo/estados-cita/"+bad, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertProblemJSON(t, rec, http.StatusBadRequest)
	}

	// 3. prioridades_espera list all (3) & get by id = 1
	reqPrAll := httptest.NewRequest(http.MethodGet, "/api/v1/demo/prioridades-espera", nil)
	recPrAll := httptest.NewRecorder()
	router.ServeHTTP(recPrAll, reqPrAll)
	if recPrAll.Code != http.StatusOK {
		t.Fatalf("expected 200 on demo prioridades-espera, got %d", recPrAll.Code)
	}
	var prList []api.PrioridadEsperaDTO
	if err := json.Unmarshal(recPrAll.Body.Bytes(), &prList); err != nil || len(prList) != 3 {
		t.Fatalf("unexpected prioridades_espera list: len=%d err=%v", len(prList), err)
	}

	reqPr1 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/prioridades-espera/1", nil)
	recPr1 := httptest.NewRecorder()
	router.ServeHTTP(recPr1, reqPr1)
	if recPr1.Code != http.StatusOK {
		t.Fatalf("expected 200 on prioridades-espera/1, got %d", recPr1.Code)
	}
	var pr1 api.PrioridadEsperaDTO
	if err := json.Unmarshal(recPr1.Body.Bytes(), &pr1); err != nil || pr1.Codigo != "alta" || pr1.Nombre != "Alta" {
		t.Fatalf("unexpected prioridad 1: %+v err=%v", pr1, err)
	}

	reqPr404 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/prioridades-espera/99", nil)
	recPr404 := httptest.NewRecorder()
	router.ServeHTTP(recPr404, reqPr404)
	pPr404 := assertProblemJSON(t, recPr404, http.StatusNotFound)
	if !strings.Contains(pPr404.Detail, "prioridad de espera no encontrada") {
		t.Fatalf("unexpected 404 detail: %q", pPr404.Detail)
	}

	for _, bad := range []string{"abc", "0", "-1"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/demo/prioridades-espera/"+bad, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertProblemJSON(t, rec, http.StatusBadRequest)
	}
}
