package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// PrioridadEspera represents an entry in app.prioridades_espera.
type PrioridadEspera struct {
	PrioridadID int16
	Codigo      string
	Nombre      string
}

// ListPrioridadesEspera returns all waitlist priorities ordered by prioridad_id.
func (s *Store) ListPrioridadesEspera(ctx context.Context) ([]PrioridadEspera, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListPrioridadesEspera(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list prioridades_espera")
	}
	out := make([]PrioridadEspera, 0, len(rows))
	for _, r := range rows {
		out = append(out, PrioridadEspera{
			PrioridadID: r.PrioridadID,
			Codigo:      r.Codigo,
			Nombre:      r.Nombre,
		})
	}
	return out, nil
}

// GetPrioridadEsperaByID returns a single waitlist priority by its ID.
func (s *Store) GetPrioridadEsperaByID(ctx context.Context, id int16) (PrioridadEspera, error) {
	if s == nil || s.Pool == nil {
		return PrioridadEspera{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row, err := s.Queries.GetPrioridadEsperaByID(qCtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PrioridadEspera{}, ErrNotFound
		}
		return PrioridadEspera{}, fmt.Errorf("failed to get prioridad_espera")
	}
	return PrioridadEspera{
		PrioridadID: row.PrioridadID,
		Codigo:      row.Codigo,
		Nombre:      row.Nombre,
	}, nil
}
