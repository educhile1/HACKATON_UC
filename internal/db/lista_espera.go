package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/educhile1/hackaton-uc-api/internal/db/sqlc"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// ListaEsperaItem represents a waitlist entry joined with patient, center, specialty, and priority.
type ListaEsperaItem struct {
	ListaEsperaID       int32
	PacienteID          int32
	NumeroIdentificador string
	CentroID            int32
	CentroNombre        string
	EspecialidadCodigo  int16
	EspecialidadNombre  string
	PrioridadID         int16
	PrioridadNombre     string
	FechaIngreso        timex.ChileDate
}

// ListListaEspera returns all waitlist entries ordered by center, specialty, priority, and entry date.
func (s *Store) ListListaEspera(ctx context.Context) ([]ListaEsperaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListListaEspera(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list lista_espera")
	}
	out := make([]ListaEsperaItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, ListaEsperaItem{
			ListaEsperaID:       r.ListaEsperaID,
			PacienteID:          r.PacienteID,
			NumeroIdentificador: r.NumeroIdentificador,
			CentroID:            r.CentroID,
			CentroNombre:        r.CentroNombre,
			EspecialidadCodigo:  r.EspecialidadCodigo,
			EspecialidadNombre:  r.EspecialidadNombre,
			PrioridadID:         r.PrioridadID,
			PrioridadNombre:     r.PrioridadNombre,
			FechaIngreso:        timex.NewChileDate(r.FechaIngreso.Time),
		})
	}
	return out, nil
}

// GetListaEsperaByID returns a single waitlist entry by lista_espera_id.
func (s *Store) GetListaEsperaByID(ctx context.Context, id int32) (ListaEsperaItem, error) {
	if s == nil || s.Pool == nil {
		return ListaEsperaItem{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	r, err := s.Queries.GetListaEsperaByID(qCtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ListaEsperaItem{}, ErrNotFound
		}
		return ListaEsperaItem{}, fmt.Errorf("failed to get lista_espera")
	}
	return ListaEsperaItem{
		ListaEsperaID:       r.ListaEsperaID,
		PacienteID:          r.PacienteID,
		NumeroIdentificador: r.NumeroIdentificador,
		CentroID:            r.CentroID,
		CentroNombre:        r.CentroNombre,
		EspecialidadCodigo:  r.EspecialidadCodigo,
		EspecialidadNombre:  r.EspecialidadNombre,
		PrioridadID:         r.PrioridadID,
		PrioridadNombre:     r.PrioridadNombre,
		FechaIngreso:        timex.NewChileDate(r.FechaIngreso.Time),
	}, nil
}

// ListListaEsperaByCentroAndEspecialidad returns the prioritized waitlist queue for a center and specialty.
func (s *Store) ListListaEsperaByCentroAndEspecialidad(ctx context.Context, centroID int32, especialidadCodigo int16) ([]ListaEsperaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListListaEsperaByCentroAndEspecialidad(qCtx, sqlc.ListListaEsperaByCentroAndEspecialidadParams{
		CentroID:           centroID,
		EspecialidadCodigo: especialidadCodigo,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list lista_espera by centro and especialidad")
	}
	out := make([]ListaEsperaItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, ListaEsperaItem{
			ListaEsperaID:       r.ListaEsperaID,
			PacienteID:          r.PacienteID,
			NumeroIdentificador: r.NumeroIdentificador,
			CentroID:            r.CentroID,
			CentroNombre:        r.CentroNombre,
			EspecialidadCodigo:  r.EspecialidadCodigo,
			EspecialidadNombre:  r.EspecialidadNombre,
			PrioridadID:         r.PrioridadID,
			PrioridadNombre:     r.PrioridadNombre,
			FechaIngreso:        timex.NewChileDate(r.FechaIngreso.Time),
		})
	}
	return out, nil
}
