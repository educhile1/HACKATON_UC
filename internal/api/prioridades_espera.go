package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

// PrioridadesEsperaStore abstracts read-only queries over app.prioridades_espera.
type PrioridadesEsperaStore interface {
	ListPrioridadesEspera(ctx context.Context) ([]db.PrioridadEspera, error)
	GetPrioridadEsperaByID(ctx context.Context, id int16) (db.PrioridadEspera, error)
}

// PrioridadEsperaDTO is the explicit output DTO for app.prioridades_espera.
type PrioridadEsperaDTO struct {
	PrioridadID int16  `json:"prioridad_id"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
}

func handleListPrioridadesEspera(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.PrioridadesEsperaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "prioridades_espera store unavailable")
			return
		}
		rows, err := deps.PrioridadesEsperaStore.ListPrioridadesEspera(r.Context())
		if err != nil {
			deps.Logger.Error("list_prioridades_espera_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar prioridades de espera")
			return
		}
		out := make([]PrioridadEsperaDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, PrioridadEsperaDTO{
				PrioridadID: row.PrioridadID,
				Codigo:      row.Codigo,
				Nombre:      row.Nombre,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}

func handleGetPrioridadEsperaByID(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePositiveInt16Param(r, "prioridad_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de prioridad de espera inválido: debe ser un entero positivo (1 a 32767)",
				httpx.FieldError{Field: "prioridad_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.PrioridadesEsperaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "prioridades_espera store unavailable")
			return
		}
		row, err := deps.PrioridadesEsperaStore.GetPrioridadEsperaByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "prioridad de espera no encontrada")
				return
			}
			deps.Logger.Error("get_prioridad_espera_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar la prioridad de espera")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, PrioridadEsperaDTO{
			PrioridadID: row.PrioridadID,
			Codigo:      row.Codigo,
			Nombre:      row.Nombre,
		})
	}
}
