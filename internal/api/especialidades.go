package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

// EspecialidadesStore abstracts read-only queries over app.especialidades.
type EspecialidadesStore interface {
	ListEspecialidades(ctx context.Context) ([]db.Especialidad, error)
	GetEspecialidadByCodigo(ctx context.Context, codigo int16) (db.Especialidad, error)
}

// EspecialidadDTO is the explicit output DTO for app.especialidades.
type EspecialidadDTO struct {
	EspecialidadCodigo int16  `json:"especialidad_codigo"`
	Nombre             string `json:"nombre"`
}

func handleListEspecialidades(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.EspecialidadesStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "especialidades store unavailable")
			return
		}
		rows, err := deps.EspecialidadesStore.ListEspecialidades(r.Context())
		if err != nil {
			deps.Logger.Error("list_especialidades_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar especialidades")
			return
		}
		out := make([]EspecialidadDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, EspecialidadDTO{
				EspecialidadCodigo: row.EspecialidadCodigo,
				Nombre:             row.Nombre,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}

func handleGetEspecialidadByCodigo(deps RouterDeps) http.HandlerFunc {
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
		if deps.EspecialidadesStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "especialidades store unavailable")
			return
		}
		row, err := deps.EspecialidadesStore.GetEspecialidadByCodigo(r.Context(), codigo)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "especialidad no encontrada")
				return
			}
			deps.Logger.Error("get_especialidad_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar la especialidad")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, EspecialidadDTO{
			EspecialidadCodigo: row.EspecialidadCodigo,
			Nombre:             row.Nombre,
		})
	}
}
