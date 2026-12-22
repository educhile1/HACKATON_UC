package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// DashboardStore abstracts read-only analytics queries for the Jefa Dashboard.
type DashboardStore interface {
	GetDashboardResumen(ctx context.Context, f db.DashboardFilter) (db.DashboardResumenResult, error)
	ListDashboardOfertas(ctx context.Context, f db.DashboardFilter) ([]db.DashboardOfertaItem, error)
	ListDashboardRecordatoriosPriorizados(ctx context.Context, f db.DashboardFilter) ([]db.DashboardRecordatorioItem, error)
}

type DashboardPerdidasDTO struct {
	NoAsistio                    int32 `json:"no_asistio"`
	CanceladaTardiaLt60          int32 `json:"cancelada_tardia_lt_60"`
	CanceladaATiempoSinRecuperar int32 `json:"cancelada_a_tiempo_sin_recuperar"`
}

type DashboardGrupoDTO struct {
	Codigo                       string `json:"codigo"`
	Nombre                       string `json:"nombre"`
	TotalCitas                   int32  `json:"total_citas"`
	CuposLiberados               int32  `json:"cupos_liberados"`
	CuposRecuperados             int32  `json:"cupos_recuperados"`
	NoAsistio                    int32  `json:"no_asistio"`
	CanceladaTardiaLt60          int32  `json:"cancelada_tardia_lt_60"`
	CanceladaATiempoSinRecuperar int32  `json:"cancelada_a_tiempo_sin_recuperar"`
}

type DashboardResumenDTO struct {
	FechaReferencia             timex.ChileDateTime  `json:"fecha_referencia"`
	Desde                       timex.ChileDate      `json:"desde"`
	Hasta                       timex.ChileDate      `json:"hasta"`
	TotalCitas                  int32                `json:"total_citas"`
	CuposLiberados              int32                `json:"cupos_liberados"`
	CuposRecuperados            int32                `json:"cupos_recuperados"`
	TasaRecuperacionPct         float64              `json:"tasa_recuperacion_pct"`
	CuposPerdidosIrrecuperables int32                `json:"cupos_perdidos_irrecuperables"`
	Perdidas                    DashboardPerdidasDTO `json:"perdidas"`
	PorEspecialidad             []DashboardGrupoDTO  `json:"por_especialidad"`
	PorCentro                   []DashboardGrupoDTO  `json:"por_centro"`
}

type DashboardOfertaDTO struct {
	OfertaID            int32               `json:"oferta_id"`
	FechaHora           timex.ChileDateTime `json:"fecha_hora"`
	CitaID              int32               `json:"cita_id"`
	CitaCodigo          string              `json:"cita_codigo"`
	Box                 string              `json:"box"`
	CentroID            int32               `json:"centro_id"`
	CentroNombre        string              `json:"centro_nombre"`
	EspecialidadCodigo  int16               `json:"especialidad_codigo"`
	EspecialidadNT231   string              `json:"especialidad_nt231"`
	PacienteID          int32               `json:"paciente_id"`
	NumeroIdentificador string              `json:"numero_identificador"`
	PrioridadNombre     string              `json:"prioridad_nombre"`
	EstadoCodigo        string              `json:"estado_codigo"`
	EstadoNombre        string              `json:"estado_nombre"`
	GestionadoPor       string              `json:"gestionado_por"`
}

type DashboardRecordatorioDTO struct {
	CitaID                     int32               `json:"cita_id"`
	CitaCodigo                 string              `json:"cita_codigo"`
	Box                        string              `json:"box"`
	FechaHora                  timex.ChileDateTime `json:"fecha_hora"`
	CentroID                   int32               `json:"centro_id"`
	CentroNombre               string              `json:"centro_nombre"`
	EspecialidadCodigo         int16               `json:"especialidad_codigo"`
	EspecialidadNT231          string              `json:"especialidad_nt231"`
	PacienteID                 int32               `json:"paciente_id"`
	NumeroIdentificador        string              `json:"numero_identificador"`
	EstadoNombre               string              `json:"estado_nombre"`
	InasistenciasUltimos90Dias int32               `json:"inasistencias_ultimos_90_dias"`
	RiesgoInasistencia         bool                `json:"riesgo_inasistencia"`
}

func parseDashboardFilter(r *http.Request) (db.DashboardFilter, string) {
	q := r.URL.Query()
	f := db.DashboardFilter{
		Desde:           time.Date(2026, 12, 16, 0, 0, 0, 0, timex.ChileTZ),
		Hasta:           time.Date(2026, 12, 18, 0, 0, 0, 0, timex.ChileTZ),
		FechaReferencia: time.Date(2026, 12, 16, 0, 0, 0, 0, timex.ChileTZ),
		EstadoOferta:    strings.TrimSpace(q.Get("estado")),
		Query:           strings.TrimSpace(q.Get("q")),
	}
	if raw := strings.TrimSpace(q.Get("centro_id")); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || n < 0 {
			return f, "centro_id inválido: debe ser un entero positivo"
		}
		f.CentroID = int32(n)
	}
	if raw := strings.TrimSpace(q.Get("especialidad_codigo")); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 16)
		if err != nil || n < 0 {
			return f, "especialidad_codigo inválido: debe ser un entero positivo"
		}
		f.EspecialidadCodigo = int16(n)
	}
	if raw := strings.TrimSpace(q.Get("desde")); raw != "" {
		d, err := timex.ParseChileDate(raw)
		if err != nil {
			return f, "parámetro desde inválido: use DD/MM/YYYY"
		}
		f.Desde = d
	}
	if raw := strings.TrimSpace(q.Get("hasta")); raw != "" {
		d, err := timex.ParseChileDate(raw)
		if err != nil {
			return f, "parámetro hasta inválido: use DD/MM/YYYY"
		}
		f.Hasta = d
	}
	if raw := strings.TrimSpace(q.Get("fecha_referencia")); raw != "" {
		d, err := timex.ParseChileDate(raw)
		if err != nil {
			return f, "parámetro fecha_referencia inválido: use DD/MM/YYYY"
		}
		f.FechaReferencia = d
	}
	if f.Hasta.Before(f.Desde) {
		return f, "el rango de fechas es inválido: hasta no puede ser menor que desde"
	}
	return f, ""
}

func mapGrupos(in []db.DashboardGrupoMetrics) []DashboardGrupoDTO {
	out := make([]DashboardGrupoDTO, 0, len(in))
	for _, g := range in {
		out = append(out, DashboardGrupoDTO{
			Codigo:                       g.Codigo,
			Nombre:                       g.Nombre,
			TotalCitas:                   g.TotalCitas,
			CuposLiberados:               g.CuposLiberados,
			CuposRecuperados:             g.CuposRecuperados,
			NoAsistio:                    g.NoAsistio,
			CanceladaTardiaLt60:          g.CanceladaTardiaLt60,
			CanceladaATiempoSinRecuperar: g.CanceladaATiempoSinRecuperar,
		})
	}
	return out
}

func handleDashboardResumen(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, errMsg := parseDashboardFilter(r)
		if errMsg != "" {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", errMsg)
			return
		}
		if deps.DashboardStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "dashboard store unavailable")
			return
		}
		res, err := deps.DashboardStore.GetDashboardResumen(r.Context(), f)
		if err != nil {
			deps.Logger.Error("dashboard_resumen_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible calcular el resumen del dashboard")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, DashboardResumenDTO{
			FechaReferencia:             res.FechaReferencia,
			Desde:                       res.Desde,
			Hasta:                       res.Hasta,
			TotalCitas:                  res.TotalCitas,
			CuposLiberados:              res.CuposLiberados,
			CuposRecuperados:            res.CuposRecuperados,
			TasaRecuperacionPct:         res.TasaRecuperacionPct,
			CuposPerdidosIrrecuperables: res.CuposPerdidosIrrecuperables,
			Perdidas: DashboardPerdidasDTO{
				NoAsistio:                    res.Perdidas.NoAsistio,
				CanceladaTardiaLt60:          res.Perdidas.CanceladaTardiaLt60,
				CanceladaATiempoSinRecuperar: res.Perdidas.CanceladaATiempoSinRecuperar,
			},
			PorEspecialidad: mapGrupos(res.PorEspecialidad),
			PorCentro:       mapGrupos(res.PorCentro),
		})
	}
}

func handleDashboardOfertas(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, errMsg := parseDashboardFilter(r)
		if errMsg != "" {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", errMsg)
			return
		}
		if deps.DashboardStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "dashboard store unavailable")
			return
		}
		rows, err := deps.DashboardStore.ListDashboardOfertas(r.Context(), f)
		if err != nil {
			deps.Logger.Error("dashboard_ofertas_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el historial de ofertas")
			return
		}
		out := make([]DashboardOfertaDTO, 0, len(rows))
		for _, o := range rows {
			out = append(out, DashboardOfertaDTO{
				OfertaID:            o.OfertaID,
				FechaHora:           o.FechaHora,
				CitaID:              o.CitaID,
				CitaCodigo:          o.CitaCodigo,
				Box:                 o.Box,
				CentroID:            o.CentroID,
				CentroNombre:        o.CentroNombre,
				EspecialidadCodigo:  o.EspecialidadCodigo,
				EspecialidadNT231:   o.EspecialidadNT231,
				PacienteID:          o.PacienteID,
				NumeroIdentificador: o.NumeroIdentificador,
				PrioridadNombre:     o.PrioridadNombre,
				EstadoCodigo:        o.EstadoCodigo,
				EstadoNombre:        o.EstadoNombre,
				GestionadoPor:       o.GestionadoPor,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}

func handleDashboardRecordatorios(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, errMsg := parseDashboardFilter(r)
		if errMsg != "" {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", errMsg)
			return
		}
		if deps.DashboardStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "dashboard store unavailable")
			return
		}
		rows, err := deps.DashboardStore.ListDashboardRecordatoriosPriorizados(r.Context(), f)
		if err != nil {
			deps.Logger.Error("dashboard_recordatorios_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar los recordatorios priorizados")
			return
		}
		out := make([]DashboardRecordatorioDTO, 0, len(rows))
		for _, it := range rows {
			out = append(out, DashboardRecordatorioDTO{
				CitaID:                     it.CitaID,
				CitaCodigo:                 it.CitaCodigo,
				Box:                        it.Box,
				FechaHora:                  it.FechaHora,
				CentroID:                   it.CentroID,
				CentroNombre:               it.CentroNombre,
				EspecialidadCodigo:         it.EspecialidadCodigo,
				EspecialidadNT231:          it.EspecialidadNT231,
				PacienteID:                 it.PacienteID,
				NumeroIdentificador:        it.NumeroIdentificador,
				EstadoNombre:               it.EstadoNombre,
				InasistenciasUltimos90Dias: it.InasistenciasUltimos90Dias,
				RiesgoInasistencia:         it.RiesgoInasistencia,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}
