package api_test

import (
	"bytes"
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

type fakeCasosStore struct{}

func (f *fakeCasosStore) ListCandidatosEspera(_ context.Context, centroID int32, espCodigo int16, _ int32) ([]db.ListaEsperaItem, error) {
	return []db.ListaEsperaItem{
		{ListaEsperaID: 2, PacienteID: 22, NumeroIdentificador: "PAC-022", CentroID: centroID, EspecialidadCodigo: espCodigo, PrioridadID: 1, PrioridadNombre: "Alta", FechaIngreso: timex.NewChileDate(time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC))},
		{ListaEsperaID: 1, PacienteID: 14, NumeroIdentificador: "PAC-014", CentroID: centroID, EspecialidadCodigo: espCodigo, PrioridadID: 1, PrioridadNombre: "Alta", FechaIngreso: timex.NewChileDate(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))},
		{ListaEsperaID: 3, PacienteID: 31, NumeroIdentificador: "PAC-031", CentroID: centroID, EspecialidadCodigo: espCodigo, PrioridadID: 2, PrioridadNombre: "Media", FechaIngreso: timex.NewChileDate(time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC))},
	}, nil
}

func (f *fakeCasosStore) ResponderOfertaCupo(_ context.Context, citaID, pacienteID int32, estadoID int16, _ *time.Time) (db.ResponderOfertaResult, error) {
	ref := time.Date(2026, 12, 17, 10, 0, 0, 0, timex.ChileTZ)
	next := db.OfertaCupoItem{OfertaID: 2, CitaID: citaID, CitaCodigo: "CIT-0060", PacienteID: 14, NumeroIdentificador: "PAC-014", EstadoOfertaID: 1, EstadoCodigo: "pendiente", EstadoNombre: "Pendiente de respuesta", FechaHora: timex.NewChileDateTime(ref)}
	return db.ResponderOfertaResult{
		CitaID:           citaID,
		OfertaActual:     db.OfertaCupoItem{OfertaID: 1, CitaID: citaID, CitaCodigo: "CIT-0060", PacienteID: pacienteID, NumeroIdentificador: "PAC-022", EstadoOfertaID: estadoID, EstadoCodigo: "rechazada", EstadoNombre: "Rechazada", EsFinal: true, FechaHora: timex.NewChileDateTime(ref)},
		SiguienteOferta:  &next,
		TotalOfertasCita: 2,
	}, nil
}

func (f *fakeCasosStore) GetRiesgoInasistenciaPaciente(_ context.Context, pacienteID int32, fechaRef time.Time) (db.RiesgoInasistenciaResult, error) {
	return db.RiesgoInasistenciaResult{
		PacienteID:                 pacienteID,
		NumeroIdentificador:        "PAC-052",
		FechaReferencia:            timex.NewChileDate(fechaRef),
		InasistenciasUltimos90Dias: 2,
		RiesgoInasistencia:         true,
		FechasInasistencia: []timex.ChileDate{
			timex.NewChileDate(time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)),
			timex.NewChileDate(time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)),
		},
	}, nil
}

func (f *fakeCasosStore) GetConteoInasistenciasEnVentana(_ context.Context, _ time.Time) (map[int32]int32, error) {
	return map[int32]int32{52: 2}, nil
}

func newCasosTestRouter(t *testing.T) http.Handler {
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
		Logger:               observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator:        authn,
		Readiness:            fakeReady{},
		CasosAceptacionStore: &fakeCasosStore{},
	})
}

func TestCasosAceptacionCA1ToCA5(t *testing.T) {
	r := newCasosTestRouter(t)

	// CA1
	req := httptest.NewRequest(http.MethodGet, "/api/v1/demo/agenda/centro/1/especialidad/3/candidatos", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("CA1 status = %d, want 200", rec.Code)
	}
	var ca1 []struct {
		NumeroIdentificador string `json:"numero_identificador"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &ca1); err != nil {
		t.Fatalf("CA1 unmarshal: %v", err)
	}
	if len(ca1) != 3 || ca1[0].NumeroIdentificador != "PAC-022" || ca1[1].NumeroIdentificador != "PAC-014" || ca1[2].NumeroIdentificador != "PAC-031" {
		t.Fatalf("CA1 unexpected order: %+v", ca1)
	}

	// CA2
	body := `{"paciente_id":22,"respuesta":"rechaza","fecha_hora":"17/12/2026 10:00:00"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/demo/ofertas-cupo/cita/60/responder", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("CA2 status = %d, want 200 body=%s", rec.Code, rec.Body.String())
	}
	var ca2 api.ResponderOfertaResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &ca2); err != nil {
		t.Fatalf("CA2 unmarshal: %v", err)
	}
	if ca2.TotalOfertasCita != 2 || ca2.SiguienteOferta == nil || ca2.SiguienteOferta.NumeroIdentificador != "PAC-014" {
		t.Fatalf("CA2 unexpected response: %+v", ca2)
	}

	// CA3 (30 min before -> cupo_liberado = false)
	body = `{"cita_inicio":"17/12/2026 10:00:00","cancelada_en":"17/12/2026 09:30:00"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/demo/agenda/evaluar-cancelacion", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("CA3 status = %d, want 200 body=%s", rec.Code, rec.Body.String())
	}
	var ca3 api.EvaluarCancelacionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &ca3); err != nil {
		t.Fatalf("CA3 unmarshal: %v", err)
	}
	if ca3.CupoLiberado || ca3.MinutosAnticipacion != 30 {
		t.Fatalf("CA3 unexpected response: %+v", ca3)
	}

	// CA4 (atendida -> no_asistio -> 409 rechazado)
	body = `{"estado_actual":"atendida","intento":"no_asistio"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/demo/agenda/validar-transicion", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("CA4 status = %d, want 409", rec.Code)
	}
	var ca4 api.ValidarTransicionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &ca4); err != nil {
		t.Fatalf("CA4 unmarshal: %v", err)
	}
	if ca4.Permitido || ca4.Resultado != "rechazado" {
		t.Fatalf("CA4 unexpected response: %+v", ca4)
	}

	// CA5 (PAC-052 on 16/12/2026 -> riesgo_inasistencia = true)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/demo/pacientes/52/riesgo-inasistencia?fecha=16/12/2026", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("CA5 status = %d, want 200", rec.Code)
	}
	var ca5 api.RiesgoInasistenciaDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &ca5); err != nil {
		t.Fatalf("CA5 unmarshal: %v", err)
	}
	if !ca5.RiesgoInasistencia || ca5.InasistenciasUltimos90Dias != 2 {
		t.Fatalf("CA5 unexpected response: %+v", ca5)
	}
}
