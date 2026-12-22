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

type fakeHistorialStore struct {
	items []db.HistorialAsistenciaItem
}

func (f *fakeHistorialStore) ListHistorialAsistencia(_ context.Context) ([]db.HistorialAsistenciaItem, error) {
	return f.items, nil
}

func (f *fakeHistorialStore) GetHistorialAsistenciaByID(_ context.Context, id int32) (db.HistorialAsistenciaItem, error) {
	for _, it := range f.items {
		if it.HistorialID == id {
			return it, nil
		}
	}
	return db.HistorialAsistenciaItem{}, db.ErrNotFound
}

func (f *fakeHistorialStore) ListHistorialAsistenciaByPaciente(_ context.Context, pacienteID int32) ([]db.HistorialAsistenciaItem, error) {
	out := make([]db.HistorialAsistenciaItem, 0)
	for _, it := range f.items {
		if it.PacienteID == pacienteID {
			out = append(out, it)
		}
	}
	return out, nil
}

func newHistorialTestRouter(t *testing.T, store api.HistorialAsistenciaStore) http.Handler {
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
		Logger:                   observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator:            authn,
		Readiness:                fakeReady{},
		HistorialAsistenciaStore: store,
	})
}

func TestHistorialAsistenciaEndpoints(t *testing.T) {
	store := &fakeHistorialStore{
		items: []db.HistorialAsistenciaItem{
			{
				HistorialID:         1,
				PacienteID:          206,
				NumeroIdentificador: "PAC-206",
				Fecha:               timex.NewChileDate(time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)),
				EstadoCitaID:        4,
				EstadoCodigo:        "atendida",
				EstadoNombre:        "Atendida",
			},
			{
				HistorialID:         2,
				PacienteID:          206,
				NumeroIdentificador: "PAC-206",
				Fecha:               timex.NewChileDate(time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)),
				EstadoCitaID:        4,
				EstadoCodigo:        "atendida",
				EstadoNombre:        "Atendida",
			},
			{
				HistorialID:         3,
				PacienteID:          60,
				NumeroIdentificador: "PAC-060",
				Fecha:               timex.NewChileDate(time.Date(2026, 10, 12, 0, 0, 0, 0, time.UTC)),
				EstadoCitaID:        6,
				EstadoCodigo:        "no_asistio",
				EstadoNombre:        "No asistió",
			},
		},
	}

	router := newHistorialTestRouter(t, store)

	// 1. Auth boundary
	for _, path := range []string{"/api/v1/historial-asistencia", "/api/v1/historial-asistencia/paciente/206"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertProblemJSON(t, rec, http.StatusUnauthorized)
	}

	// 2. List all -> strict DD/MM/YYYY fecha & preserves duplicate rows
	reqAll := httptest.NewRequest(http.MethodGet, "/api/v1/demo/historial-asistencia", nil)
	recAll := httptest.NewRecorder()
	router.ServeHTTP(recAll, reqAll)
	if recAll.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", recAll.Code, recAll.Body.String())
	}
	if !strings.Contains(recAll.Body.String(), `"fecha":"02/11/2026"`) {
		t.Fatalf("expected strict DD/MM/YYYY fecha 02/11/2026, got %s", recAll.Body.String())
	}

	// 3. Filter by paciente_id = 206 -> returns both rows
	reqPac := httptest.NewRequest(http.MethodGet, "/api/v1/demo/historial-asistencia/paciente/206", nil)
	recPac := httptest.NewRecorder()
	router.ServeHTTP(recPac, reqPac)
	if recPac.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recPac.Code)
	}
	var pacRows []map[string]any
	if err := json.Unmarshal(recPac.Body.Bytes(), &pacRows); err != nil || len(pacRows) != 2 {
		t.Fatalf("expected 2 rows for PAC-206, got %+v err=%v", pacRows, err)
	}

	// 4. Empty patient filter -> []
	reqEmpty := httptest.NewRequest(http.MethodGet, "/api/v1/demo/historial-asistencia/paciente/9999", nil)
	recEmpty := httptest.NewRecorder()
	router.ServeHTTP(recEmpty, reqEmpty)
	if recEmpty.Code != http.StatusOK || strings.TrimSpace(recEmpty.Body.String()) != "[]" {
		t.Fatalf("expected 200 [], got %d (%q)", recEmpty.Code, recEmpty.Body.String())
	}

	// 5. Get by ID + 404 + 400
	reqID := httptest.NewRequest(http.MethodGet, "/api/v1/demo/historial-asistencia/3", nil)
	recID := httptest.NewRecorder()
	router.ServeHTTP(recID, reqID)
	if recID.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recID.Code)
	}

	req404 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/historial-asistencia/9999", nil)
	rec404 := httptest.NewRecorder()
	router.ServeHTTP(rec404, req404)
	assertProblemJSON(t, rec404, http.StatusNotFound)

	req400 := httptest.NewRequest(http.MethodGet, "/api/v1/demo/historial-asistencia/paciente/abc", nil)
	rec400 := httptest.NewRecorder()
	router.ServeHTTP(rec400, req400)
	assertProblemJSON(t, rec400, http.StatusBadRequest)
}
