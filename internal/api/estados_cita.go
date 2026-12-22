package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

// EstadosCitaStore abstracts read-only queries over app.estados_cita.
type EstadosCitaStore interface {
	ListEstadosCita(ctx context.Context) ([]db.EstadoCita, error)
	GetEstadoCitaByID(ctx context.Context, id int16) (db.EstadoCita, error)
}

// EstadoCitaDTO is the explicit output DTO for app.estados_cita.
type EstadoCitaDTO struct {
	EstadoCitaID int16  `json:"estado_cita_id"`
	Codigo       string `json:"codigo"`
	Nombre       string `json:"nombre"`
	EsFinal      bool   `json:"es_final"`
}

func handleListEstadosCita(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.EstadosCitaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "estados_cita store unavailable")
			return
		}
		rows, err := deps.EstadosCitaStore.ListEstadosCita(r.Context())
		if err != nil {
			deps.Logger.Error("list_estados_cita_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar estados de cita")
			return
		}
		out := make([]EstadoCitaDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, EstadoCitaDTO{
				EstadoCitaID: row.EstadoCitaID,
				Codigo:       row.Codigo,
				Nombre:       row.Nombre,
				EsFinal:      row.EsFinal,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}

func handleGetEstadoCitaByID(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePositiveInt16Param(r, "estado_cita_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de estado de cita inválido: debe ser un entero positivo (1 a 32767)",
				httpx.FieldError{Field: "estado_cita_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.EstadosCitaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "estados_cita store unavailable")
			return
		}
		row, err := deps.EstadosCitaStore.GetEstadoCitaByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "estado de cita no encontrado")
				return
			}
			deps.Logger.Error("get_estado_cita_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el estado de cita")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, EstadoCitaDTO{
			EstadoCitaID: row.EstadoCitaID,
			Codigo:       row.Codigo,
			Nombre:       row.Nombre,
			EsFinal:      row.EsFinal,
		})
	}
}
