package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

// PacientesStore abstracts read-only queries over app.pacientes.
type PacientesStore interface {
	ListPacientes(ctx context.Context) ([]db.Paciente, error)
	GetPacienteByID(ctx context.Context, id int32) (db.Paciente, error)
}

// PacienteDTO is the explicit output DTO for app.pacientes.
type PacienteDTO struct {
	PacienteID              int32  `json:"paciente_id"`
	NumeroIdentificador     string `json:"numero_identificador"`
	TipoIdentificadorCodigo int32  `json:"tipo_identificador_codigo"`
	TipoIdentificadorValor  string `json:"tipo_identificador_valor"`
}

func handleListPacientes(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.PacientesStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "pacientes store unavailable")
			return
		}
		rows, err := deps.PacientesStore.ListPacientes(r.Context())
		if err != nil {
			deps.Logger.Error("list_pacientes_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar pacientes")
			return
		}
		out := make([]PacienteDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, PacienteDTO{
				PacienteID:              row.PacienteID,
				NumeroIdentificador:     row.NumeroIdentificador,
				TipoIdentificadorCodigo: row.TipoIdentificadorCodigo,
				TipoIdentificadorValor:  row.TipoIdentificadorValor,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}

func handleGetPacienteByID(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePositiveInt32Param(r, "paciente_id")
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
		if deps.PacientesStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "pacientes store unavailable")
			return
		}
		row, err := deps.PacientesStore.GetPacienteByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "paciente no encontrado")
				return
			}
			deps.Logger.Error("get_paciente_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el paciente")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, PacienteDTO{
			PacienteID:              row.PacienteID,
			NumeroIdentificador:     row.NumeroIdentificador,
			TipoIdentificadorCodigo: row.TipoIdentificadorCodigo,
			TipoIdentificadorValor:  row.TipoIdentificadorValor,
		})
	}
}
