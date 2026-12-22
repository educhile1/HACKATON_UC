package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

// TiposConsultaStore abstracts read-only queries over app.tipos_consulta.
type TiposConsultaStore interface {
	ListTiposConsulta(ctx context.Context) ([]db.TipoConsulta, error)
	GetTipoConsultaByCodigo(ctx context.Context, codigo int16) (db.TipoConsulta, error)
}

// TipoConsultaDTO is the explicit output DTO for app.tipos_consulta.
type TipoConsultaDTO struct {
	TipoConsultaCodigo int16  `json:"tipo_consulta_codigo"`
	Nombre             string `json:"nombre"`
}

func handleListTiposConsulta(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.TiposConsultaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "tipos_consulta store unavailable")
			return
		}
		rows, err := deps.TiposConsultaStore.ListTiposConsulta(r.Context())
		if err != nil {
			deps.Logger.Error("list_tipos_consulta_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar tipos de consulta")
			return
		}
		out := make([]TipoConsultaDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, TipoConsultaDTO{
				TipoConsultaCodigo: row.TipoConsultaCodigo,
				Nombre:             row.Nombre,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}

func handleGetTipoConsultaByCodigo(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		codigo, ok := parsePositiveInt16Param(r, "tipo_consulta_codigo")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"código de tipo de consulta inválido: debe ser un entero positivo (1 a 32767)",
				httpx.FieldError{Field: "tipo_consulta_codigo", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.TiposConsultaStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "tipos_consulta store unavailable")
			return
		}
		row, err := deps.TiposConsultaStore.GetTipoConsultaByCodigo(r.Context(), codigo)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "tipo de consulta no encontrado")
				return
			}
			deps.Logger.Error("get_tipo_consulta_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el tipo de consulta")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, TipoConsultaDTO{
			TipoConsultaCodigo: row.TipoConsultaCodigo,
			Nombre:             row.Nombre,
		})
	}
}
