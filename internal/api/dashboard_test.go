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

type fakeDashboardStore struct{}

func (f *fakeDashboardStore) GetDashboardResumen(_ context.Context, _ db.DashboardFilter) (db.DashboardResumenResult, error) {
	ref := time.Date(2026, 12, 16, 12, 0, 0, 0, timex.ChileTZ)
	return db.DashboardResumenResult{
		FechaReferencia:             timex.NewChileDateTime(ref),
		Desde:                       timex.NewChileDate(time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)),
		Hasta:                       timex.NewChileDate(time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)),
		TotalCitas:                  153,
		CuposLiberados:              5,
		CuposRecuperados:            0,
		TasaRecuperacionPct:         0,
		CuposPerdidosIrrecuperables: 9,
		Perdidas:                    db.DashboardPerdidas{NoAsistio: 9, CanceladaTardiaLt60: 0, CanceladaATiempoSinRecuperar: 5},
	}, nil
}

func (f *fakeDashboardStore) ListDashboardOfertas(_ context.Context, _ db.DashboardFilter) ([]db.DashboardOfertaItem, error) {
	return []db.DashboardOfertaItem{}, nil
}

func (f *fakeDashboardStore) ListDashboardRecordatoriosPriorizados(_ context.Context, _ db.DashboardFilter) ([]db.DashboardRecordatorioItem, error) {
	return []db.DashboardRecordatorioItem{
		{
			CitaID:                     49,
			CitaCodigo:                 "CIT-0049",
			Box:                        "B1",
			FechaHora:                  timex.NewChileDateTime(time.Date(2026, 12, 16, 14, 0, 0, 0, timex.ChileTZ)),
			CentroID:                   1,
			EspecialidadCodigo:         3,
			EspecialidadNT231:          "07-003 - Cardiología",
			PacienteID:                 52,
			NumeroIdentificador:        "PAC-052",
			EstadoNombre:               "Agendada",
			InasistenciasUltimos90Dias: 2,
			RiesgoInasistencia:         true,
		},
	}, nil
}

func TestDashboardEndpoints(t *testing.T) {
	authn, err := auth.NewDevMockAuthenticator("development", "app_session")
	if err != nil {
		t.Fatalf("dev_mock failed: %v", err)
	}
	r := api.NewRouter(api.RouterDeps{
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
		DashboardStore: &fakeDashboardStore{},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/demo/dashboard/resumen?desde=16/12/2026&hasta=18/12/2026", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("resumen status = %d, want 200", rec.Code)
	}
	var res api.DashboardResumenDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if res.CuposLiberados != 5 || res.CuposPerdidosIrrecuperables != 9 {
		t.Fatalf("unexpected resumen: %+v", res)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/dashboard/resumen?desde=2026-12-16", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid desde status = %d, want 400", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/dashboard/recordatorios-priorizados", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("recordatorios status = %d, want 200", rec.Code)
	}
}
