package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/educhile1/hackaton-uc-api/internal/db/sqlc"
)

// Profesional represents a medical professional joined with their official specialty.
type Profesional struct {
	ProfesionalID      int32
	ProfesionalName    string
	CentroID           int32
	EspecialidadCodigo int16
	EspecialidadNombre string
}

// ListProfesionales returns all professionals ordered by profesional_id.
func (s *Store) ListProfesionales(ctx context.Context) ([]Profesional, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListProfesionales(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list profesionales")
	}
	out := make([]Profesional, 0, len(rows))
	for _, r := range rows {
		out = append(out, Profesional{
			ProfesionalID:      r.ProfesionalID,
			ProfesionalName:    r.ProfesionalName,
			CentroID:           r.CentroID,
			EspecialidadCodigo: r.EspecialidadCodigo,
			EspecialidadNombre: r.EspecialidadNombre,
		})
	}
	return out, nil
}

// GetProfesionalByID returns a single professional by ID.
func (s *Store) GetProfesionalByID(ctx context.Context, id int32) (Profesional, error) {
	if s == nil || s.Pool == nil {
		return Profesional{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row, err := s.Queries.GetProfesionalByID(qCtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Profesional{}, ErrNotFound
		}
		return Profesional{}, fmt.Errorf("failed to get profesional")
	}
	return Profesional{
		ProfesionalID:      row.ProfesionalID,
		ProfesionalName:    row.ProfesionalName,
		CentroID:           row.CentroID,
		EspecialidadCodigo: row.EspecialidadCodigo,
		EspecialidadNombre: row.EspecialidadNombre,
	}, nil
}

// ListProfesionalesByEspecialidad returns all professionals belonging to a given specialty code.
func (s *Store) ListProfesionalesByEspecialidad(ctx context.Context, especialidadCodigo int16) ([]Profesional, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListProfesionalesByEspecialidad(qCtx, especialidadCodigo)
	if err != nil {
		return nil, fmt.Errorf("failed to list profesionales by especialidad")
	}
	out := make([]Profesional, 0, len(rows))
	for _, r := range rows {
		out = append(out, Profesional{
			ProfesionalID:      r.ProfesionalID,
			ProfesionalName:    r.ProfesionalName,
			CentroID:           r.CentroID,
			EspecialidadCodigo: r.EspecialidadCodigo,
			EspecialidadNombre: r.EspecialidadNombre,
		})
	}
	return out, nil
}

// ListProfesionalesByCentroAndEspecialidad returns professionals filtered by centro_id and especialidad_codigo.
func (s *Store) ListProfesionalesByCentroAndEspecialidad(ctx context.Context, centroID int32, especialidadCodigo int16) ([]Profesional, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListProfesionalesByCentroAndEspecialidad(qCtx, sqlc.ListProfesionalesByCentroAndEspecialidadParams{
		CentroID:           centroID,
		EspecialidadCodigo: especialidadCodigo,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list profesionales by centro and especialidad")
	}
	out := make([]Profesional, 0, len(rows))
	for _, r := range rows {
		out = append(out, Profesional{
			ProfesionalID:      r.ProfesionalID,
			ProfesionalName:    r.ProfesionalName,
			CentroID:           r.CentroID,
			EspecialidadCodigo: r.EspecialidadCodigo,
			EspecialidadNombre: r.EspecialidadNombre,
		})
	}
	return out, nil
}
