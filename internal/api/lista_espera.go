package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// ListaEsperaStore abstracts read-only queries over app.lista_espera.
type ListaEsperaStore interface {
	ListListaEspera(ctx context.Context) ([]db.ListaEsperaItem, error)
	GetListaEsperaByID(ctx context.Context, id int32) (db.ListaEsperaItem, error)
	ListListaEsperaByCentroAndEspecialidad(ctx context.Context, centroID int32, especialidadCodigo int16) ([]db.ListaEsperaItem, error)
}

// ListaEsperaDTO is the explicit output DTO for app.lista_espera.
// fecha_ingreso is strictly serialized as DD/MM/YYYY via timex.ChileDate.
type ListaEsperaDTO struct {
	ListaEsperaID       int32           `json:"lista_espera_id"`
	PacienteID          int32           `json:"paciente_id"`
	NumeroIdentificador string          `json:"numero_identificador"`
	CentroID            int32           `json:"centro_id"`
	CentroNombre        string          `json:"centro_nombre"`
	EspecialidadCodigo  int16           `json:"especialidad_codigo"`
	EspecialidadNombre  string          `json:"especialidad_nombre"`
	PrioridadID         int16           `json:"prioridad_id"`
	PrioridadNombre     string          `json:"prioridad_nombre"`
	FechaIngreso        timex.ChileDate `json:"fecha_ingreso"`
}

func mapListaEsperaDTO(rows []db.ListaEsperaItem) []ListaEsperaDTO {
	out := make([]ListaEsperaDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, ListaEsperaDTO{
			ListaEsperaID:       row.ListaEsperaID,
			PacienteID:          row.PacienteID,
			NumeroIdentificador: row.NumeroIdentificador,
			CentroID:            row.CentroID,
			CentroNombre:        row.CentroNombre,
			EspecialidadCodigo:  row.EspecialidadCodigo,
			EspecialidadNombre:  row.EspecialidadNombre,
			PrioridadID:         row.PrioridadID,
			PrioridadNombre:     row.PrioridadNombre,
			FechaIngreso:        row.FechaIngreso,
		})
	}
	return out
}

func handleListListaEspera(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ListaEsperaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "lista_espera store unavailable")
			return
		}
		rows, err := deps.ListaEsperaStore.ListListaEspera(r.Context())
		if err != nil {
			deps.Logger.Error("list_lista_espera_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar la lista de espera")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapListaEsperaDTO(rows))
	}
}

func handleGetListaEsperaByID(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePositiveInt32Param(r, "lista_espera_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de lista de espera inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "lista_espera_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.ListaEsperaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "lista_espera store unavailable")
			return
		}
		row, err := deps.ListaEsperaStore.GetListaEsperaByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "registro de lista de espera no encontrado")
				return
			}
			deps.Logger.Error("get_lista_espera_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el registro de lista de espera")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapListaEsperaDTO([]db.ListaEsperaItem{row})[0])
	}
}

func handleListListaEsperaByCentroAndEspecialidad(deps RouterDeps) http.HandlerFunc {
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
				"código de especialidad inválido: debe ser un entero positivo (1 a 32767)",
				httpx.FieldError{Field: "especialidad_codigo", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.ListaEsperaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "lista_espera store unavailable")
			return
		}
		rows, err := deps.ListaEsperaStore.ListListaEsperaByCentroAndEspecialidad(r.Context(), centroID, espCodigo)
		if err != nil {
			deps.Logger.Error("list_lista_espera_by_centro_especialidad_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar la lista de espera por centro y especialidad")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapListaEsperaDTO(rows))
	}
}
