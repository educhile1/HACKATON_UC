package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// CasosAceptacionStore abstracts DB operations for CA1..CA5 endpoints.
type CasosAceptacionStore interface {
	ListCandidatosEspera(ctx context.Context, centroID int32, especialidadCodigo int16, citaID int32) ([]db.ListaEsperaItem, error)
	ResponderOfertaCupo(ctx context.Context, citaID, pacienteID int32, estadoOfertaID int16, fechaHora *time.Time) (db.ResponderOfertaResult, error)
	GetRiesgoInasistenciaPaciente(ctx context.Context, pacienteID int32, fechaRef time.Time) (db.RiesgoInasistenciaResult, error)
	GetConteoInasistenciasEnVentana(ctx context.Context, fechaRef time.Time) (map[int32]int32, error)
}

// --- CA2 DTOs ---
type ResponderOfertaRequest struct {
	PacienteID int32                `json:"paciente_id"`
	Respuesta  string               `json:"respuesta"`
	FechaHora  *timex.ChileDateTime `json:"fecha_hora,omitempty"`
}

type ResponderOfertaResponse struct {
	CitaID            int32          `json:"cita_id"`
	OfertaActual      OfertaCupoDTO  `json:"oferta_actual"`
	SiguienteOferta   *OfertaCupoDTO `json:"siguiente_oferta"`
	TotalOfertasCita  int32          `json:"total_ofertas_cita"`
	CitaReasignada    bool           `json:"cita_reasignada"`
	NuevoPacienteCita *int32         `json:"nuevo_paciente_cita"`
}

// --- CA3 DTOs ---
type EvaluarCancelacionRequest struct {
	CitaInicio  timex.ChileDateTime `json:"cita_inicio"`
	CanceladaEn timex.ChileDateTime `json:"cancelada_en"`
}

type EvaluarCancelacionResponse struct {
	CitaInicio           timex.ChileDateTime `json:"cita_inicio"`
	CanceladaEn          timex.ChileDateTime `json:"cancelada_en"`
	MinutosAnticipacion  int64               `json:"minutos_anticipacion"`
	MinimoRequeridoMin   int64               `json:"minimo_requerido_min"`
	CupoLiberado         bool                `json:"cupo_liberado"`
	Motivo               string              `json:"motivo"`
}

// --- CA4 DTOs ---
type ValidarTransicionRequest struct {
	EstadoActual string `json:"estado_actual"`
	Intento      string `json:"intento"`
}

type ValidarTransicionResponse struct {
	EstadoActual string `json:"estado_actual"`
	Intento      string `json:"intento"`
	Permitido    bool   `json:"permitido"`
	Resultado    string `json:"resultado"`
	Motivo       string `json:"motivo"`
}

// --- CA5 DTO ---
type RiesgoInasistenciaDTO struct {
	PacienteID                 int32             `json:"paciente_id"`
	NumeroIdentificador        string            `json:"numero_identificador"`
	FechaReferencia            timex.ChileDate   `json:"fecha_referencia"`
	InasistenciasUltimos90Dias int32             `json:"inasistencias_ultimos_90_dias"`
	RiesgoInasistencia         bool              `json:"riesgo_inasistencia"`
	InasistenciasEnHistorial   []timex.ChileDate `json:"inasistencias_en_historial"`
}

// validTransitions enforces the exact state machine of app.estados_cita.
var validCitaTransitions = map[string]map[string]bool{
	"agendada":   {"confirmada": true, "cancelada": true, "no_asistio": true},
	"confirmada": {"llego": true, "cancelada": true, "no_asistio": true},
	"llego":      {"atendida": true},
	"atendida":   {},
	"cancelada":  {},
	"no_asistio": {},
}

// CA1: GET /api/v1/[demo/]agenda/centro/{centro_id}/especialidad/{especialidad_codigo}/candidatos?cita_id=<opcional>
func handleListCandidatosEspera(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		centroID, ok := parsePositiveInt32Param(r, "centro_id")
		if !ok {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "ID de centro inválido: debe ser un entero positivo")
			return
		}
		espCodigo, ok := parsePositiveInt16Param(r, "especialidad_codigo")
		if !ok {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "código de especialidad inválido: debe ser un entero positivo")
			return
		}
		var citaID int32
		if raw := strings.TrimSpace(r.URL.Query().Get("cita_id")); raw != "" {
			n, err := strconv.ParseInt(raw, 10, 32)
			if err != nil || n <= 0 {
				httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "cita_id inválido: debe ser un entero positivo")
				return
			}
			citaID = int32(n)
		}
		if deps.CasosAceptacionStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "casos_aceptacion store unavailable")
			return
		}
		rows, err := deps.CasosAceptacionStore.ListCandidatosEspera(r.Context(), centroID, espCodigo, citaID)
		if err != nil {
			deps.Logger.Error("list_candidatos_espera_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar los candidatos en espera")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapListaEsperaDTO(rows))
	}
}

// CA2: POST /api/v1/[demo/]ofertas-cupo/cita/{cita_id}/responder
func handleResponderOfertaCupo(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		citaID, ok := parsePositiveInt32Param(r, "cita_id")
		if !ok {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "ID de cita inválido: debe ser un entero positivo")
			return
		}
		var req ResponderOfertaRequest
		if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
			httpx.WriteDecodeError(w, r, err)
			return
		}
		if req.PacienteID <= 0 {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "paciente_id debe ser un entero positivo")
			return
		}
		var estadoID int16
		switch strings.ToLower(strings.TrimSpace(req.Respuesta)) {
		case "acepta", "aceptada":
			estadoID = 2
		case "rechaza", "rechazada":
			estadoID = 3
		case "sin_respuesta", "no_contesta":
			estadoID = 4
		default:
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "respuesta inválida: use acepta, rechaza o sin_respuesta")
			return
		}
		var fechaPtr *time.Time
		if req.FechaHora != nil && !req.FechaHora.IsZero() {
			t := req.FechaHora.Time
			fechaPtr = &t
		}
		if deps.CasosAceptacionStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "casos_aceptacion store unavailable")
			return
		}
		res, err := deps.CasosAceptacionStore.ResponderOfertaCupo(r.Context(), citaID, req.PacienteID, estadoID, fechaPtr)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "cita no encontrada")
				return
			}
			deps.Logger.Error("responder_oferta_cupo_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible registrar la respuesta de la oferta")
			return
		}
		var sigDTO *OfertaCupoDTO
		if res.SiguienteOferta != nil {
			dto := mapOfertasCupoDTO([]db.OfertaCupoItem{*res.SiguienteOferta})[0]
			sigDTO = &dto
		}
		httpx.WriteJSON(w, http.StatusOK, ResponderOfertaResponse{
			CitaID:            res.CitaID,
			OfertaActual:      mapOfertasCupoDTO([]db.OfertaCupoItem{res.OfertaActual})[0],
			SiguienteOferta:   sigDTO,
			TotalOfertasCita:  res.TotalOfertasCita,
			CitaReasignada:    res.CitaReasignada,
			NuevoPacienteCita: res.NuevoPacienteCita,
		})
	}
}

// CA3: POST /api/v1/[demo/]agenda/evaluar-cancelacion
// Usa exclusivamente las fechas enviadas (NO app.fn_fecha_referencia()).
func handleEvaluarCancelacion(w http.ResponseWriter, r *http.Request) {
	var req EvaluarCancelacionRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteDecodeError(w, r, err)
		return
	}
	if req.CitaInicio.IsZero() || req.CanceladaEn.IsZero() {
		httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "cita_inicio y cancelada_en son obligatorios en formato DD/MM/YYYY HH:MM:SS")
		return
	}
	diff := req.CitaInicio.Time.Sub(req.CanceladaEn.Time)
	mins := int64(diff.Minutes())
	const minRequired = 60
	liberado := diff >= minRequired*time.Minute
	motivo := "cupo liberado: cancelación con al menos 60 minutos de anticipación"
	if !liberado {
		motivo = "cupo no se ofrece: cancelación con menos de 60 minutos de anticipación"
	}
	httpx.WriteJSON(w, http.StatusOK, EvaluarCancelacionResponse{
		CitaInicio:          req.CitaInicio,
		CanceladaEn:         req.CanceladaEn,
		MinutosAnticipacion: mins,
		MinimoRequeridoMin:  minRequired,
		CupoLiberado:        liberado,
		Motivo:              motivo,
	})
}

// CA4: POST /api/v1/[demo/]agenda/validar-transicion
func handleValidarTransicion(w http.ResponseWriter, r *http.Request) {
	var req ValidarTransicionRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteDecodeError(w, r, err)
		return
	}
	actual := strings.ToLower(strings.TrimSpace(req.EstadoActual))
	intento := strings.ToLower(strings.TrimSpace(req.Intento))
	allowed, ok := validCitaTransitions[actual]
	if !ok {
		httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "estado_actual inválido")
		return
	}
	if _, ok := validCitaTransitions[intento]; !ok {
		httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "intento inválido")
		return
	}
	if allowed[intento] {
		httpx.WriteJSON(w, http.StatusOK, ValidarTransicionResponse{
			EstadoActual: actual,
			Intento:      intento,
			Permitido:    true,
			Resultado:    "permitido",
			Motivo:       "transición válida de estado de cita",
		})
		return
	}
	httpx.WriteJSON(w, http.StatusConflict, ValidarTransicionResponse{
		EstadoActual: actual,
		Intento:      intento,
		Permitido:    false,
		Resultado:    "rechazado",
		Motivo:       "transición de estado no permitida: " + actual + " -> " + intento,
	})
}

// CA5: GET /api/v1/[demo/]pacientes/{paciente_id}/riesgo-inasistencia?fecha=DD/MM/YYYY
func handleGetRiesgoInasistenciaPaciente(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pacienteID, ok := parsePositiveInt32Param(r, "paciente_id")
		if !ok {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "ID de paciente inválido: debe ser un entero positivo")
			return
		}
		fechaRaw := strings.TrimSpace(r.URL.Query().Get("fecha"))
		if fechaRaw == "" {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "el parámetro fecha es obligatorio en formato DD/MM/YYYY")
			return
		}
		fecha, err := timex.ParseChileDate(fechaRaw)
		if err != nil {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "formato de fecha inválido: use DD/MM/YYYY")
			return
		}
		if deps.CasosAceptacionStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "casos_aceptacion store unavailable")
			return
		}
		res, err := deps.CasosAceptacionStore.GetRiesgoInasistenciaPaciente(r.Context(), pacienteID, fecha)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "paciente no encontrado")
				return
			}
			deps.Logger.Error("get_riesgo_inasistencia_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible calcular el riesgo de inasistencia")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, RiesgoInasistenciaDTO{
			PacienteID:                 res.PacienteID,
			NumeroIdentificador:        res.NumeroIdentificador,
			FechaReferencia:            res.FechaReferencia,
			InasistenciasUltimos90Dias: res.InasistenciasUltimos90Dias,
			RiesgoInasistencia:         res.RiesgoInasistencia,
			InasistenciasEnHistorial:   res.FechasInasistencia,
		})
	}
}
