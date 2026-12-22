package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Especialidad represents an official medical specialty catalog entry.
type Especialidad struct {
	EspecialidadCodigo int16
	Nombre             string
}

// ListEspecialidades returns all medical specialties ordered by especialidad_codigo.
func (s *Store) ListEspecialidades(ctx context.Context) ([]Especialidad, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListEspecialidades(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list especialidades")
	}
	out := make([]Especialidad, 0, len(rows))
	for _, r := range rows {
		out = append(out, Especialidad{
			EspecialidadCodigo: r.EspecialidadCodigo,
			Nombre:             r.Nombre,
		})
	}
	return out, nil
}

// GetEspecialidadByCodigo returns a single medical specialty by its official codigo.
func (s *Store) GetEspecialidadByCodigo(ctx context.Context, codigo int16) (Especialidad, error) {
	if s == nil || s.Pool == nil {
		return Especialidad{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row, err := s.Queries.GetEspecialidadByCodigo(qCtx, codigo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Especialidad{}, ErrNotFound
		}
		return Especialidad{}, fmt.Errorf("failed to get especialidad")
	}
	return Especialidad{
		EspecialidadCodigo: row.EspecialidadCodigo,
		Nombre:             row.Nombre,
	}, nil
}
