package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// EstadoCita represents an entry in the unified app.estados_cita catalog.
type EstadoCita struct {
	EstadoCitaID int16
	Codigo       string
	Nombre       string
	EsFinal      bool
}

// ListEstadosCita returns all appointment states ordered by estado_cita_id.
func (s *Store) ListEstadosCita(ctx context.Context) ([]EstadoCita, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListEstadosCita(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list estados_cita")
	}
	out := make([]EstadoCita, 0, len(rows))
	for _, r := range rows {
		out = append(out, EstadoCita{
			EstadoCitaID: r.EstadoCitaID,
			Codigo:       r.Codigo,
			Nombre:       r.Nombre,
			EsFinal:      r.EsFinal,
		})
	}
	return out, nil
}

// GetEstadoCitaByID returns a single appointment state by its ID.
func (s *Store) GetEstadoCitaByID(ctx context.Context, id int16) (EstadoCita, error) {
	if s == nil || s.Pool == nil {
		return EstadoCita{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row, err := s.Queries.GetEstadoCitaByID(qCtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return EstadoCita{}, ErrNotFound
		}
		return EstadoCita{}, fmt.Errorf("failed to get estado_cita")
	}
	return EstadoCita{
		EstadoCitaID: row.EstadoCitaID,
		Codigo:       row.Codigo,
		Nombre:       row.Nombre,
		EsFinal:      row.EsFinal,
	}, nil
}
