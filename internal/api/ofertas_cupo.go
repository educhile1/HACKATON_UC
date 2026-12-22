package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// OfertasCupoStore abstracts read-only queries over app.estados_oferta and app.ofertas_cupo.
type OfertasCupoStore interface {
	ListEstadosOferta(ctx context.Context) ([]db.EstadoOfertaItem, error)
	GetEstadoOfertaByID(ctx context.Context, id int16) (db.EstadoOfertaItem, error)
	ListOfertasCupo(ctx context.Context) ([]db.OfertaCupoItem, error)
	GetOfertaCupoByID(ctx context.Context, id int32) (db.OfertaCupoItem, error)
	ListOfertasCupoByCita(ctx context.Context, citaID int32) ([]db.OfertaCupoItem, error)
}

// EstadoOfertaDTO is the explicit output DTO for app.estados_oferta.
type EstadoOfertaDTO struct {
	EstadoOfertaID int16  `json:"estado_oferta_id"`
	Codigo         string `json:"codigo"`
	Nombre         string `json:"nombre"`
	EsFinal        bool   `json:"es_final"`
}

// OfertaCupoDTO is the explicit output DTO for app.ofertas_cupo.
// fecha_hora is strictly serialized as DD/MM/YYYY HH:MM:SS (America/Santiago).
type OfertaCupoDTO struct {
	OfertaID            int32               `json:"oferta_id"`
	CitaID              int32               `json:"cita_id"`
	CitaCodigo          string              `json:"cita_codigo"`
	PacienteID          int32               `json:"paciente_id"`
	NumeroIdentificador string              `json:"numero_identificador"`
	EstadoOfertaID      int16               `json:"estado_oferta_id"`
	EstadoCodigo        string              `json:"estado_codigo"`
	EstadoNombre        string              `json:"estado_nombre"`
	EsFinal             bool                `json:"es_final"`
	FechaHora           timex.ChileDateTime `json:"fecha_hora"`
}

func mapEstadosOfertaDTO(rows []db.EstadoOfertaItem) []EstadoOfertaDTO {
	out := make([]EstadoOfertaDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, EstadoOfertaDTO{
			EstadoOfertaID: r.EstadoOfertaID,
			Codigo:         r.Codigo,
			Nombre:         r.Nombre,
			EsFinal:        r.EsFinal,
		})
	}
	return out
}

func mapOfertasCupoDTO(rows []db.OfertaCupoItem) []OfertaCupoDTO {
	out := make([]OfertaCupoDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, OfertaCupoDTO{
			OfertaID:            r.OfertaID,
			CitaID:              r.CitaID,
			CitaCodigo:          r.CitaCodigo,
			PacienteID:          r.PacienteID,
			NumeroIdentificador: r.NumeroIdentificador,
			EstadoOfertaID:      r.EstadoOfertaID,
			EstadoCodigo:        r.EstadoCodigo,
			EstadoNombre:        r.EstadoNombre,
			EsFinal:             r.EsFinal,
			FechaHora:           r.FechaHora,
		})
	}
	return out
}

func handleListEstadosOferta(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.OfertasCupoStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "ofertas_cupo store unavailable")
			return
		}
		rows, err := deps.OfertasCupoStore.ListEstadosOferta(r.Context())
		if err != nil {
			deps.Logger.Error("list_estados_oferta_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar los estados de oferta")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapEstadosOfertaDTO(rows))
	}
}

func handleGetEstadoOfertaByID(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePositiveInt16Param(r, "estado_oferta_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de estado de oferta inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "estado_oferta_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.OfertasCupoStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "ofertas_cupo store unavailable")
			return
		}
		row, err := deps.OfertasCupoStore.GetEstadoOfertaByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "estado de oferta no encontrado")
				return
			}
			deps.Logger.Error("get_estado_oferta_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar el estado de oferta")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapEstadosOfertaDTO([]db.EstadoOfertaItem{row})[0])
	}
}

func handleListOfertasCupo(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.OfertasCupoStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "ofertas_cupo store unavailable")
			return
		}
		rows, err := deps.OfertasCupoStore.ListOfertasCupo(r.Context())
		if err != nil {
			deps.Logger.Error("list_ofertas_cupo_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar las ofertas de cupo")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapOfertasCupoDTO(rows))
	}
}

func handleGetOfertaCupoByID(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePositiveInt32Param(r, "oferta_id")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"ID de oferta inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "oferta_id", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.OfertasCupoStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "ofertas_cupo store unavailable")
			return
		}
		row, err := deps.OfertasCupoStore.GetOfertaCupoByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "oferta de cupo no encontrada")
				return
			}
			deps.Logger.Error("get_oferta_cupo_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar la oferta de cupo")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapOfertasCupoDTO([]db.OfertaCupoItem{row})[0])
	}
}

func handleListOfertasCupoByCita(deps RouterDeps) http.HandlerFunc {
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
		if deps.OfertasCupoStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "ofertas_cupo store unavailable")
			return
		}
		rows, err := deps.OfertasCupoStore.ListOfertasCupoByCita(r.Context(), citaID)
		if err != nil {
			deps.Logger.Error("list_ofertas_cupo_by_cita_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar las ofertas de la cita")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, mapOfertasCupoDTO(rows))
	}
}
