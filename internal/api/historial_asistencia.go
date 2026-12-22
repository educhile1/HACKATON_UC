package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// HistorialAsistenciaStore abstracts read-only queries over app.historial_asistencia.
type HistorialAsistenciaStore interface {
	ListHistorialAsistencia(ctx context.Context) ([]db.HistorialAsistenciaItem, error)
	GetHistorialAsistenciaByID(ctx context.Context, id int32) (db.HistorialAsistenciaItem, error)
	ListHistorialAsistenciaByPaciente(ctx context.Context, pacienteID int32) ([]db.HistorialAsistenciaItem, error)
}

// HistorialAsistenciaDTO is the explicit output DTO for app.historial_asistencia.
// fecha is strictly serialized as DD/MM/YYYY via timex.ChileDate.
type HistorialAsistenciaDTO struct {
	HistorialID         int32           `json:"historial_id"`
	PacienteID          int32           `json:"paciente_id"`
	NumeroIdentificador string          `json:"numero_identificador"`
	Fecha               timex.ChileDate `json:"fecha"`
	EstadoCitaID        int16           `json:"estado_cita_id"`
	EstadoCodigo        string          `json:"estado_codigo"`
	EstadoNombre        string          `json:"estado_nombre"`
}

func mapHistorialAsistenciaDTO(rows []db.HistorialAsistenciaItem) []HistorialAsistenciaDTO {
	out := make([]HistorialAsistenciaDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, HistorialAsistenciaDTO{
			HistorialID:         row.HistorialID,
			PacienteID:          row.PacienteID,
			NumeroIdentificador: row.NumeroIdentificador,
			Fecha:               row.Fecha,
			EstadoCitaID:        row.EstadoCitaID,
			EstadoCodigo:        row.EstadoCodigo,
			EstadoNombre:        row.EstadoNombre,
		})
	}
	return out
}

func handleListHistorialAsistencia(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.HistorialAsistenciaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "historial_asistencia store unavailable")
			return
		}
		rows, err := deps.HistorialAsistenciaStore.ListHistorialAsistencia(r.Context())
		if err != nil {
			deps.Logger.Error("list_historial_asistencia_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el historial de asistencia")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapHistorialAsistenciaDTO(rows))
	}
}

func handleGetHistorialAsistenciaByID(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePositiveInt32Param(r, "historial_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de historial inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "historial_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.HistorialAsistenciaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "historial_asistencia store unavailable")
			return
		}
		row, err := deps.HistorialAsistenciaStore.GetHistorialAsistenciaByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "registro de historial no encontrado")
				return
			}
			deps.Logger.Error("get_historial_asistencia_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el registro de historial")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapHistorialAsistenciaDTO([]db.HistorialAsistenciaItem{row})[0])
	}
}

func handleListHistorialAsistenciaByPaciente(deps RouterDeps) http.HandlerFunc {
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
		if deps.HistorialAsistenciaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "historial_asistencia store unavailable")
			return
		}
		rows, err := deps.HistorialAsistenciaStore.ListHistorialAsistenciaByPaciente(r.Context(), pacienteID)
		if err != nil {
			deps.Logger.Error("list_historial_asistencia_by_paciente_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el historial del paciente")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapHistorialAsistenciaDTO(rows))
	}
}
