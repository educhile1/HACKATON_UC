package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// AgendaStore abstracts read-only queries over app.agenda.
type AgendaStore interface {
	ListAgenda(ctx context.Context) ([]db.AgendaItem, error)
	GetAgendaByID(ctx context.Context, citaID int32) (db.AgendaItem, error)
	ListAgendaByCentroAndEspecialidad(ctx context.Context, centroID int32, especialidadCodigo int16) ([]db.AgendaItem, error)
	ListAgendaByPaciente(ctx context.Context, pacienteID int32) ([]db.AgendaItem, error)
	ListAgendaByCentroAndDia(ctx context.Context, centroID int32, fecha time.Time) ([]db.AgendaItem, error)
	UpdateAgendaEstado(ctx context.Context, citaID int32, nuevoEstadoCodigo string) (db.AgendaItem, error)
}

// UpdateAgendaEstadoRequest is the explicit input DTO for PATCH /agenda/{cita_id}/estado (R1).
type UpdateAgendaEstadoRequest struct {
	EstadoCodigo string `json:"estado_codigo"`
}

// AgendaBoxGroupDTO groups a day's appointments for a single box, ordered by hour ASC.
type AgendaBoxGroupDTO struct {
	Box        string      `json:"box"`
	TotalCitas int         `json:"total_citas"`
	Citas      []AgendaDTO `json:"citas"`
}

// AgendaDiaResponse is the explicit output DTO for GET /agenda/centro/{centro_id}/dia?fecha=DD/MM/YYYY.
type AgendaDiaResponse struct {
	CentroID   int32               `json:"centro_id"`
	Fecha      timex.ChileDate     `json:"fecha"`
	Timezone   string              `json:"timezone"`
	TotalCitas int                 `json:"total_citas"`
	Boxes      []AgendaBoxGroupDTO `json:"boxes"`
}

// AgendaDTO is the explicit output DTO for app.agenda.
// fecha_hora and fecha_fin are strictly serialized as DD/MM/YYYY HH:MM:SS (America/Santiago).
type AgendaDTO struct {
	CitaID              int32               `json:"cita_id"`
	CitaCodigo          string              `json:"cita_codigo"`
	CentroID            int32               `json:"centro_id"`
	CentroNombre        string              `json:"centro_nombre"`
	FechaHora           timex.ChileDateTime `json:"fecha_hora"`
	DuracionMin         int16               `json:"duracion_min"`
	FechaFin            timex.ChileDateTime `json:"fecha_fin"`
	ProfesionalID       int32               `json:"profesional_id"`
	ProfesionalName     string              `json:"profesional_name"`
	Box                 string              `json:"box"`
	EspecialidadCodigo  int16               `json:"especialidad_codigo"`
	EspecialidadNombre  string              `json:"especialidad_nombre"`
	TipoConsultaCodigo  int16               `json:"tipo_consulta_codigo"`
	TipoConsultaNombre  string              `json:"tipo_consulta_nombre"`
	PacienteID          int32               `json:"paciente_id"`
	NumeroIdentificador string              `json:"numero_identificador"`
	EstadoCitaID               int16               `json:"estado_cita_id"`
	EstadoCodigo               string              `json:"estado_codigo"`
	EstadoNombre               string              `json:"estado_nombre"`
	InasistenciasUltimos90Dias int32               `json:"inasistencias_ultimos_90_dias,omitempty"`
	RiesgoInasistencia         bool                `json:"riesgo_inasistencia"`
}

func mapAgendaDTO(rows []db.AgendaItem) []AgendaDTO {
	out := make([]AgendaDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, AgendaDTO{
			CitaID:              r.CitaID,
			CitaCodigo:          r.CitaCodigo,
			CentroID:            r.CentroID,
			CentroNombre:        r.CentroNombre,
			FechaHora:           r.FechaHora,
			DuracionMin:         r.DuracionMin,
			FechaFin:            r.FechaFin,
			ProfesionalID:       r.ProfesionalID,
			ProfesionalName:     r.ProfesionalName,
			Box:                 r.Box,
			EspecialidadCodigo:  r.EspecialidadCodigo,
			EspecialidadNombre:  r.EspecialidadNombre,
			TipoConsultaCodigo:  r.TipoConsultaCodigo,
			TipoConsultaNombre:  r.TipoConsultaNombre,
			PacienteID:          r.PacienteID,
			NumeroIdentificador: r.NumeroIdentificador,
			EstadoCitaID:        r.EstadoCitaID,
			EstadoCodigo:        r.EstadoCodigo,
			EstadoNombre:        r.EstadoNombre,
		})
	}
	return out
}

func handleListAgenda(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.AgendaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "agenda store unavailable")
			return
		}
		rows, err := deps.AgendaStore.ListAgenda(r.Context())
		if err != nil {
			deps.Logger.Error("list_agenda_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar la agenda")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapAgendaDTO(rows))
	}
}

func handleGetAgendaByID(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		citaID, ok := parsePositiveInt32Param(r, "cita_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de cita inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "cita_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.AgendaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "agenda store unavailable")
			return
		}
		row, err := deps.AgendaStore.GetAgendaByID(r.Context(), citaID)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "cita no encontrada")
				return
			}
			deps.Logger.Error("get_agenda_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar la cita")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapAgendaDTO([]db.AgendaItem{row})[0])
	}
}

func handleListAgendaByCentroAndEspecialidad(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		centroID, ok := parsePositiveInt32Param(r, "centro_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de centro inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "centro_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		espCodigo, ok := parsePositiveInt16Param(r, "especialidad_codigo")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"código de especialidad inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "especialidad_codigo", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.AgendaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "agenda store unavailable")
			return
		}
		rows, err := deps.AgendaStore.ListAgendaByCentroAndEspecialidad(r.Context(), centroID, espCodigo)
		if err != nil {
			deps.Logger.Error("list_agenda_by_centro_especialidad_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar la agenda filtrada")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapAgendaDTO(rows))
	}
}

func handleListAgendaByPaciente(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pacienteID, ok := parsePositiveInt32Param(r, "paciente_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de paciente inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "paciente_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.AgendaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "agenda store unavailable")
			return
		}
		rows, err := deps.AgendaStore.ListAgendaByPaciente(r.Context(), pacienteID)
		if err != nil {
			deps.Logger.Error("list_agenda_by_paciente_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar la agenda del paciente")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapAgendaDTO(rows))
	}
}

func handleListAgendaByCentroAndDia(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		centroID, ok := parsePositiveInt32Param(r, "centro_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de centro inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "centro_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		fechaRaw := strings.TrimSpace(r.URL.Query().Get("fecha"))
		if fechaRaw == "" {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"el parámetro fecha es obligatorio en formato DD/MM/YYYY",
				httpx.FieldError{Field: "fecha", Message: "formato de fecha inválido: use DD/MM/YYYY"},
			)
			return
		}
		fecha, err := timex.ParseChileDate(fechaRaw)
		if err != nil {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"formato de fecha inválido: use DD/MM/YYYY",
				httpx.FieldError{Field: "fecha", Message: "formato de fecha inválido: use DD/MM/YYYY"},
			)
			return
		}
		if deps.AgendaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "agenda store unavailable")
			return
		}
		rows, err := deps.AgendaStore.ListAgendaByCentroAndDia(r.Context(), centroID, fecha)
		if err != nil {
			deps.Logger.Error("list_agenda_by_centro_dia_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar la agenda diaria por box")
			return
		}

		// Rows arrive ordered by box ASC, fecha_hora ASC, cita_id ASC.
		dtos := mapAgendaDTO(rows)
		if deps.CasosAceptacionStore != nil {
			if counts, err := deps.CasosAceptacionStore.GetConteoInasistenciasEnVentana(r.Context(), fecha); err == nil {
				for i := range dtos {
					cnt := counts[dtos[i].PacienteID]
					dtos[i].InasistenciasUltimos90Dias = cnt
					dtos[i].RiesgoInasistencia = cnt >= 2
				}
			}
		}
		boxes := make([]AgendaBoxGroupDTO, 0)
		for _, item := range dtos {
			if len(boxes) == 0 || boxes[len(boxes)-1].Box != item.Box {
				boxes = append(boxes, AgendaBoxGroupDTO{
					Box:   item.Box,
					Citas: []AgendaDTO{},
				})
			}
			last := &boxes[len(boxes)-1]
			last.Citas = append(last.Citas, item)
			last.TotalCitas++
		}

		httpx.WriteJSON(w, http.StatusOK, AgendaDiaResponse{
			CentroID:   centroID,
			Fecha:      timex.NewChileDate(fecha),
			Timezone:   "America/Santiago",
			TotalCitas: len(dtos),
			Boxes:      boxes,
		})
	}
}

// R1: PATCH /api/v1/[demo/]agenda/{cita_id}/estado
func handleUpdateAgendaEstado(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		citaID, ok := parsePositiveInt32Param(r, "cita_id")
		if !ok {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "ID de cita inválido: debe ser un entero positivo")
			return
		}
		var req UpdateAgendaEstadoRequest
		if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
			httpx.WriteDecodeError(w, r, err)
			return
		}
		codigo := strings.ToLower(strings.TrimSpace(req.EstadoCodigo))
		if _, ok := validCitaTransitions[codigo]; !ok {
			httpx.WriteProblem(w, r, http.StatusBadRequest, "Bad Request", "estado_codigo inválido: use agendada, confirmada, llego, atendida, cancelada o no_asistio")
			return
		}
		if deps.AgendaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "agenda store unavailable")
			return
		}
		row, err := deps.AgendaStore.UpdateAgendaEstado(r.Context(), citaID, codigo)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "cita no encontrada")
				return
			}
			if errors.Is(err, db.ErrInvalidTransition) {
				httpx.WriteProblem(w, r, http.StatusConflict, "Conflict", err.Error())
				return
			}
			deps.Logger.Error("update_agenda_estado_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible actualizar el estado de la cita")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapAgendaDTO([]db.AgendaItem{row})[0])
	}
}
