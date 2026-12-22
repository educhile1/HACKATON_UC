package db

import (
	"context"
	"fmt"
	"time"
)

// RegionConCentros represents a region that has at least one health center.
type RegionConCentros struct {
	RegionCodigo int16
	RegionNombre string
}

// ComunaConCentros represents a commune that has at least one health center, including its region.
type ComunaConCentros struct {
	ComunaCodigo int32
	ComunaNombre string
	RegionCodigo int16
	RegionNombre string
}

// CentroSalud represents a health center belonging to a commune (Option B: no region_codigo column).
type CentroSalud struct {
	CentroID     int32
	CentroNombre string
	CodigoDeis   string
	ComunaCodigo int32
}

// ListRegionesConCentros executes sqlc query over app.v_regiones_con_centros.
func (s *Store) ListRegionesConCentros(ctx context.Context) ([]RegionConCentros, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListRegionesConCentros(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list regions with health centers")
	}
	out := make([]RegionConCentros, 0, len(rows))
	for _, r := range rows {
		out = append(out, RegionConCentros{
			RegionCodigo: r.RegionCodigo,
			RegionNombre: r.RegionNombre,
		})
	}
	return out, nil
}

// ListComunasConCentrosByRegion executes sqlc query over app.v_comunas_con_centros filtered by region_codigo.
func (s *Store) ListComunasConCentrosByRegion(ctx context.Context, regionCodigo int16) ([]ComunaConCentros, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListComunasConCentrosByRegion(qCtx, regionCodigo)
	if err != nil {
		return nil, fmt.Errorf("failed to list communes with health centers")
	}
	out := make([]ComunaConCentros, 0, len(rows))
	for _, r := range rows {
		out = append(out, ComunaConCentros{
			ComunaCodigo: r.ComunaCodigo,
			ComunaNombre: r.ComunaNombre,
			RegionCodigo: r.RegionCodigo,
			RegionNombre: r.RegionNombre,
		})
	}
	return out, nil
}

// ListCentrosSaludByComuna executes sqlc query over app.centros_salud filtered by comuna_codigo.
func (s *Store) ListCentrosSaludByComuna(ctx context.Context, comunaCodigo int32) ([]CentroSalud, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListCentrosSaludByComuna(qCtx, comunaCodigo)
	if err != nil {
		return nil, fmt.Errorf("failed to list health centers")
	}
	out := make([]CentroSalud, 0, len(rows))
	for _, r := range rows {
		out = append(out, CentroSalud{
			CentroID:     r.CentroID,
			CentroNombre: r.CentroNombre,
			CodigoDeis:   r.CodigoDeis,
			ComunaCodigo: r.ComunaCodigo,
		})
	}
	return out, nil
}
