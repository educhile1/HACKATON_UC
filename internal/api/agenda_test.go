package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/educhile1/hackaton-uc-api/internal/api"
	"github.com/educhile1/hackaton-uc-api/internal/auth"
	"github.com/educhile1/hackaton-uc-api/internal/config"
	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/observability"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

type fakeAgendaStore struct {
	items []db.AgendaItem
}

func (f *fakeAgendaStore) ListAgenda(_ context.Context) ([]db.AgendaItem, error) {
	return f.items, nil
}

func (f *fakeAgendaStore) GetAgendaByID(_ context.Context, citaID int32) (db.AgendaItem, error) {
	for _, it := range f.items {
		if it.CitaID == citaID {
			return it, nil
		}
	}
	return db.AgendaItem{}, db.ErrNotFound
}

func (f *fakeAgendaStore) ListAgendaByCentroAndEspecialidad(_ context.Context, centroID int32, espCodigo int16) ([]db.AgendaItem, error) {
	out := make([]db.AgendaItem, 0)
	for _, it := range f.items {
		if it.CentroID == centroID && it.EspecialidadCodigo == espCodigo {
			out = append(out, it)
		}
	}
	return out, nil
}

func (f *fakeAgendaStore) ListAgendaByPaciente(_ context.Context, pacienteID int32) ([]db.AgendaItem, error) {
	out := make([]db.AgendaItem, 0)
	for _, it := range f.items {
		if it.PacienteID == pacienteID {
			out = append(out, it)
		}
	}
	return out, nil
}

func (f *fakeAgendaStore) ListAgendaByCentroAndDia(_ context.Context, centroID int32, fecha time.Time) ([]db.AgendaItem, error) {
	out := make([]db.AgendaItem, 0)
	for _, it := range f.items {
		t := it.FechaHora.Time.In(timex.ChileTZ)
		if it.CentroID == centroID && t.Year() == fecha.Year() && t.Month() == fecha.Month() && t.Day() == fecha.Day() {
			out = append(out, it)
		}
	}
	return out, nil
}

func (f *fakeAgendaStore) UpdateAgendaEstado(_ context.Context, citaID int32, nuevoEstadoCodigo string) (db.AgendaItem, error) {
	for _, it := range f.items {
		if it.CitaID == citaID {
			if it.EstadoCodigo == "atendida" && nuevoEstadoCodigo == "no_asistio" {
				return db.AgendaItem{}, db.ErrInvalidTransition
			}
			it.EstadoCodigo = nuevoEstadoCodigo
			return it, nil
		}
	}
	return db.AgendaItem{}, db.ErrNotFound
}

func newAgendaTestRouter(t *testing.T, store api.AgendaStore) http.Handler {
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
		Logger:        observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator: authn,
		Readiness:     fakeReady{},
		AgendaStore:   store,
	})
}

func TestAgendaEndpoints(t *testing.T) {
	start := time.Date(2026, 12, 16, 9, 0, 0, 0, timex.ChileTZ)
	end := time.Date(2026, 12, 16, 9, 30, 0, 0, timex.ChileTZ)

	store := &fakeAgendaStore{
		items: []db.AgendaItem{
			{
				CitaID:              1,
				CitaCodigo:          "CIT-0001",
				CentroID:            1,
				CentroNombre:        "Centro Aurora Providencia",
				FechaHora:           timex.NewChileDateTime(start),
				DuracionMin:         30,
				FechaFin:            timex.NewChileDateTime(end),
				ProfesionalID:       1,
				ProfesionalName:     "Profesional 1",
				Box:                 "B1",
				EspecialidadCodigo:  3,
				EspecialidadNombre:  "Cardiología",
				TipoConsultaCodigo:  2,
				TipoConsultaNombre:  "Consulta de seguimiento",
				PacienteID:          191,
				NumeroIdentificador: "PAC-191",
				EstadoCitaID:        4,
				EstadoCodigo:        "atendida",
				EstadoNombre:        "Atendida",
			},
		},
	}

	router := newAgendaTestRouter(t, store)

	// 1. List all (demo, public)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/demo/agenda", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/demo/agenda status = %d, want 200", rec.Code)
	}
	var list []struct {
		CitaID     int32  `json:"cita_id"`
		CitaCodigo string `json:"cita_codigo"`
		FechaHora  string `json:"fecha_hora"`
		FechaFin   string `json:"fecha_fin"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(list) != 1 || list[0].CitaCodigo != "CIT-0001" {
		t.Fatalf("unexpected list: %+v", list)
	}
	if list[0].FechaHora != "16/12/2026 09:00:00" || list[0].FechaFin != "16/12/2026 09:30:00" {
		t.Fatalf("unexpected Chilean datetime format: %+v", list[0])
	}

	// 2. Filter by centro & especialidad
	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/agenda/centro/1/especialidad/3", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET filtro status = %d, want 200", rec.Code)
	}

	// 3. Filter by paciente
	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/agenda/paciente/191", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET paciente status = %d, want 200", rec.Code)
	}

	// 4. Get by ID (found & not found)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/agenda/1", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET by ID status = %d, want 200", rec.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/agenda/9999", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET missing ID status = %d, want 404", rec.Code)
	}

	// 5. Invalid param -> 400
	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/agenda/paciente/abc", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET invalid paciente_id status = %d, want 400", rec.Code)
	}

	// 6. Auth route without credentials -> 401
	req = httptest.NewRequest(http.MethodGet, "/api/v1/agenda", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/v1/agenda unauth status = %d, want 401", rec.Code)
	}

	// 7. Agenda by centro and dia grouped by box (strict DD/MM/YYYY)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/agenda/centro/1/dia?fecha=16/12/2026", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET agenda/dia status = %d, want 200", rec.Code)
	}
	var dia struct {
		CentroID   int32  `json:"centro_id"`
		Fecha      string `json:"fecha"`
		Timezone   string `json:"timezone"`
		TotalCitas int    `json:"total_citas"`
		Boxes      []struct {
			Box        string `json:"box"`
			TotalCitas int    `json:"total_citas"`
		} `json:"boxes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &dia); err != nil {
		t.Fatalf("unmarshal dia: %v", err)
	}
	if dia.Fecha != "16/12/2026" || dia.TotalCitas != 1 || len(dia.Boxes) != 1 || dia.Boxes[0].Box != "B1" {
		t.Fatalf("unexpected dia payload: %+v", dia)
	}

	// 8. Reject ISO or missing fecha with 400
	for _, bad := range []string{
		"/api/v1/demo/agenda/centro/1/dia",
		"/api/v1/demo/agenda/centro/1/dia?fecha=2026-12-16",
		"/api/v1/demo/agenda/centro/1/dia?fecha=16-12-2026",
		"/api/v1/demo/agenda/centro/1/dia?fecha=31/02/2026",
	} {
		req = httptest.NewRequest(http.MethodGet, bad, nil)
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("GET %s status = %d, want 400", bad, rec.Code)
		}
	}
}
