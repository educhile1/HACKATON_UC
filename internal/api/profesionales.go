package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

// ProfesionalesStore abstracts read-only queries over app.profesionales.
type ProfesionalesStore interface {
	ListProfesionales(ctx context.Context) ([]db.Profesional, error)
	ListProfesionalesByEspecialidad(ctx context.Context, especialidadCodigo int16) ([]db.Profesional, error)
	ListProfesionalesByCentroAndEspecialidad(ctx context.Context, centroID int32, especialidadCodigo int16) ([]db.Profesional, error)
	GetProfesionalByID(ctx context.Context, id int32) (db.Profesional, error)
}

// ProfesionalDTO is the explicit output DTO for app.profesionales.
type ProfesionalDTO struct {
	ProfesionalID      int32  `json:"profesional_id"`
	ProfesionalName    string `json:"profesional_name"`
	CentroID           int32  `json:"centro_id"`
	EspecialidadCodigo int16  `json:"especialidad_codigo"`
	EspecialidadNombre string `json:"especialidad_nombre"`
}

func mapProfesionalesDTO(rows []db.Profesional) []ProfesionalDTO {
	out := make([]ProfesionalDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, ProfesionalDTO{
			ProfesionalID:      row.ProfesionalID,
			ProfesionalName:    row.ProfesionalName,
			CentroID:           row.CentroID,
			EspecialidadCodigo: row.EspecialidadCodigo,
			EspecialidadNombre: row.EspecialidadNombre,
		})
	}
	return out
}

func handleListProfesionales(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ProfesionalesStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "profesionales store unavailable")
			return
		}
		rows, err := deps.ProfesionalesStore.ListProfesionales(r.Context())
		if err != nil {
			deps.Logger.Error("list_profesionales_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar profesionales")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapProfesionalesDTO(rows))
	}
}

func handleGetProfesionalByID(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePositiveInt32Param(r, "profesional_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de profesional inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "profesional_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.ProfesionalesStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "profesionales store unavailable")
			return
		}
		row, err := deps.ProfesionalesStore.GetProfesionalByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "profesional no encontrado")
				return
			}
			deps.Logger.Error("get_profesional_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el profesional")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, ProfesionalDTO{
			ProfesionalID:      row.ProfesionalID,
			ProfesionalName:    row.ProfesionalName,
			CentroID:           row.CentroID,
			EspecialidadCodigo: row.EspecialidadCodigo,
			EspecialidadNombre: row.EspecialidadNombre,
		})
	}
}

func handleListProfesionalesByEspecialidad(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		codigo, ok := parsePositiveInt16Param(r, "especialidad_codigo")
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
		if deps.ProfesionalesStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "profesionales store unavailable")
			return
		}
		rows, err := deps.ProfesionalesStore.ListProfesionalesByEspecialidad(r.Context(), codigo)
		if err != nil {
			deps.Logger.Error("list_profesionales_by_especialidad_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar profesionales por especialidad")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapProfesionalesDTO(rows))
	}
}

func handleListProfesionalesByCentroAndEspecialidad(deps RouterDeps) http.HandlerFunc {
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
		if deps.ProfesionalesStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "profesionales store unavailable")
			return
		}
		rows, err := deps.ProfesionalesStore.ListProfesionalesByCentroAndEspecialidad(r.Context(), centroID, espCodigo)
		if err != nil {
			deps.Logger.Error("list_profesionales_by_centro_especialidad_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar profesionales por centro y especialidad")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapProfesionalesDTO(rows))
	}
}
