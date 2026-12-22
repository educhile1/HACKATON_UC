package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
)

// TerritorioStore abstracts read-only queries for the 3-step cascading selector.
type TerritorioStore interface {
	ListRegionesConCentros(ctx context.Context) ([]db.RegionConCentros, error)
	ListComunasConCentrosByRegion(ctx context.Context, regionCodigo int16) ([]db.ComunaConCentros, error)
	ListCentrosSaludByComuna(ctx context.Context, comunaCodigo int32) ([]db.CentroSalud, error)
}

// RegionDTO is the explicit output DTO for regions with at least one health center.
type RegionDTO struct {
	RegionCodigo int16  `json:"region_codigo"`
	RegionNombre string `json:"region_nombre"`
}

// ComunaDTO is the explicit output DTO for communes with at least one health center.
type ComunaDTO struct {
	ComunaCodigo int32  `json:"comuna_codigo"`
	ComunaNombre string `json:"comuna_nombre"`
	RegionCodigo int16  `json:"region_codigo"`
	RegionNombre string `json:"region_nombre"`
}

// CentroSaludDTO is the explicit output DTO for health centers inside a commune.
type CentroSaludDTO struct {
	CentroID     int32  `json:"centro_id"`
	CentroNombre string `json:"centro_nombre"`
	CodigoDeis   string `json:"codigo_deis"`
	ComunaCodigo int32  `json:"comuna_codigo"`
}

func parsePositiveInt16Param(r *http.Request, name string) (int16, bool) {
	raw := strings.TrimSpace(chi.URLParam(r, name))
	if raw == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil || v <= 0 {
		return 0, false
	}
	return int16(v), true
}

func parsePositiveInt32Param(r *http.Request, name string) (int32, bool) {
	raw := strings.TrimSpace(chi.URLParam(r, name))
	if raw == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || v <= 0 {
		return 0, false
	}
	return int32(v), true
}

func handleListRegionesConCentros(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.TerritorioStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "territorio store unavailable")
			return
		}
		rows, err := deps.TerritorioStore.ListRegionesConCentros(r.Context())
		if err != nil {
			deps.Logger.Error("list_regiones_con_centros_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar regiones")
			return
		}
		out := make([]RegionDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, RegionDTO{
				RegionCodigo: row.RegionCodigo,
				RegionNombre: row.RegionNombre,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}

func handleListComunasConCentrosByRegion(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		regionCodigo, ok := parsePositiveInt16Param(r, "region_codigo")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"código de región inválido: debe ser un entero positivo (1 a 32767)",
				httpx.FieldError{Field: "region_codigo", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.TerritorioStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "territorio store unavailable")
			return
		}
		rows, err := deps.TerritorioStore.ListComunasConCentrosByRegion(r.Context(), regionCodigo)
		if err != nil {
			deps.Logger.Error("list_comunas_con_centros_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar comunas")
			return
		}
		out := make([]ComunaDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, ComunaDTO{
				ComunaCodigo: row.ComunaCodigo,
				ComunaNombre: row.ComunaNombre,
				RegionCodigo: row.RegionCodigo,
				RegionNombre: row.RegionNombre,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}

func handleListCentrosSaludByComuna(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		comunaCodigo, ok := parsePositiveInt32Param(r, "comuna_codigo")
		if !ok {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				"código de comuna inválido: debe ser un entero positivo",
				httpx.FieldError{Field: "comuna_codigo", Message: "debe ser un entero positivo"},
			)
			return
		}
		if deps.TerritorioStore == nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "territorio store unavailable")
			return
		}
		rows, err := deps.TerritorioStore.ListCentrosSaludByComuna(r.Context(), comunaCodigo)
		if err != nil {
			deps.Logger.Error("list_centros_salud_failed")
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "no fue posible consultar centros de salud")
			return
		}
		out := make([]CentroSaludDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, CentroSaludDTO{
				CentroID:     row.CentroID,
				CentroNombre: row.CentroNombre,
				CodigoDeis:   row.CodigoDeis,
				ComunaCodigo: row.ComunaCodigo,
			})
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	}
}
