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

type fakeOfertasCupoStore struct {
	estados []db.EstadoOfertaItem
	ofertas []db.OfertaCupoItem
}

func (f *fakeOfertasCupoStore) ListEstadosOferta(_ context.Context) ([]db.EstadoOfertaItem, error) {
	return f.estados, nil
}

func (f *fakeOfertasCupoStore) GetEstadoOfertaByID(_ context.Context, id int16) (db.EstadoOfertaItem, error) {
	for _, e := range f.estados {
		if e.EstadoOfertaID == id {
			return e, nil
		}
	}
	return db.EstadoOfertaItem{}, db.ErrNotFound
}

func (f *fakeOfertasCupoStore) ListOfertasCupo(_ context.Context) ([]db.OfertaCupoItem, error) {
	return f.ofertas, nil
}

func (f *fakeOfertasCupoStore) GetOfertaCupoByID(_ context.Context, id int32) (db.OfertaCupoItem, error) {
	for _, o := range f.ofertas {
		if o.OfertaID == id {
			return o, nil
		}
	}
	return db.OfertaCupoItem{}, db.ErrNotFound
}

func (f *fakeOfertasCupoStore) ListOfertasCupoByCita(_ context.Context, citaID int32) ([]db.OfertaCupoItem, error) {
	out := make([]db.OfertaCupoItem, 0)
	for _, o := range f.ofertas {
		if o.CitaID == citaID {
			out = append(out, o)
		}
	}
	return out, nil
}

func newOfertasCupoTestRouter(t *testing.T, store api.OfertasCupoStore) http.Handler {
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
		OfertasCupoStore: store,
	})
}

func TestOfertasCupoEndpoints(t *testing.T) {
	refTime := time.Date(2026, 12, 16, 12, 0, 0, 0, timex.ChileTZ)
	store := &fakeOfertasCupoStore{
		estados: []db.EstadoOfertaItem{
			{EstadoOfertaID: 1, Codigo: "pendiente", Nombre: "Pendiente de respuesta", EsFinal: false},
			{EstadoOfertaID: 2, Codigo: "aceptada", Nombre: "Aceptada", EsFinal: true},
			{EstadoOfertaID: 3, Codigo: "rechazada", Nombre: "Rechazada", EsFinal: true},
			{EstadoOfertaID: 4, Codigo: "sin_respuesta", Nombre: "Sin respuesta", EsFinal: true},
		},
		ofertas: []db.OfertaCupoItem{
			{
				OfertaID:            1,
				CitaID:              60,
				CitaCodigo:          "CIT-0060",
				PacienteID:          22,
				NumeroIdentificador: "PAC-022",
				EstadoOfertaID:      3,
				EstadoCodigo:        "rechazada",
				EstadoNombre:        "Rechazada",
				EsFinal:             true,
				FechaHora:           timex.NewChileDateTime(refTime),
			},
			{
				OfertaID:            2,
				CitaID:              60,
				CitaCodigo:          "CIT-0060",
				PacienteID:          14,
				NumeroIdentificador: "PAC-014",
				EstadoOfertaID:      1,
				EstadoCodigo:        "pendiente",
				EstadoNombre:        "Pendiente de respuesta",
				EsFinal:             false,
				FechaHora:           timex.NewChileDateTime(refTime),
			},
		},
	}

	router := newOfertasCupoTestRouter(t, store)

	// Estados oferta
	req := httptest.NewRequest(http.MethodGet, "/api/v1/demo/estados-oferta", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET estados-oferta status = %d, want 200", rec.Code)
	}

	// Ofertas por cita (CA2: 2 ofertas, PAC-022 rechazada + PAC-014 pendiente)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/ofertas-cupo/cita/60", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET ofertas-cupo/cita/60 status = %d, want 200", rec.Code)
	}
	var list []struct {
		OfertaID            int32  `json:"oferta_id"`
		NumeroIdentificador string `json:"numero_identificador"`
		EstadoCodigo        string `json:"estado_codigo"`
		FechaHora           string `json:"fecha_hora"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(list) != 2 || list[0].NumeroIdentificador != "PAC-022" || list[0].EstadoCodigo != "rechazada" || list[1].NumeroIdentificador != "PAC-014" || list[1].FechaHora != "16/12/2026 12:00:00" {
		t.Fatalf("unexpected CA2 list: %+v", list)
	}

	// Not found / invalid / unauthorized
	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/ofertas-cupo/9999", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET missing oferta status = %d, want 404", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/ofertas-cupo/cita/abc", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET invalid cita_id status = %d, want 400", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/ofertas-cupo", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET unauth ofertas-cupo status = %d, want 401", rec.Code)
	}
}
