package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

// TipoIdentificadorStore abstracts read-only queries over app.tipo_identificador.
type TipoIdentificadorStore interface {
	ListTiposIdentificador(ctx context.Context) ([]db.TipoIdentificador, error)
	GetTipoIdentificadorByCodigo(ctx context.Context, codigo int32) (db.TipoIdentificador, error)
}

// TipoIdentificadorDTO is the explicit output DTO for app.tipo_identificador.
type TipoIdentificadorDTO struct {
	Codigo int32  `json:"codigo"`
	Valor  string `json:"valor"`
}

func handleListTiposIdentificador(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.TipoIdentificadorStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "tipo_identificador store unavailable")
			return
		}
		rows, err := deps.TipoIdentificadorStore.ListTiposIdentificador(r.Context())
		if err != nil {
			deps.Logger.Error("list_tipos_identificador_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar tipos de identificador")
			return
		}
		out := make([]TipoIdentificadorDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, TipoIdentificadorDTO{
				Codigo: row.Codigo,
				Valor:  row.Valor,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}

func handleGetTipoIdentificadorByCodigo(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		codigo, ok := parsePositiveInt32Param(r, "codigo")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"código de tipo de identificador inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "codigo", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.TipoIdentificadorStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "tipo_identificador store unavailable")
			return
		}
		row, err := deps.TipoIdentificadorStore.GetTipoIdentificadorByCodigo(r.Context(), codigo)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "tipo de identificador no encontrado")
				return
			}
			deps.Logger.Error("get_tipo_identificador_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el tipo de identificador")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, TipoIdentificadorDTO{
			Codigo: row.Codigo,
			Valor:  row.Valor,
		})
	}
}
