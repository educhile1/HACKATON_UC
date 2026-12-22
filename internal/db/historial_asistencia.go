package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// HistorialAsistenciaItem represents an attendance history record joined with patient and state.
type HistorialAsistenciaItem struct {
	HistorialID         int32
	PacienteID          int32
	NumeroIdentificador string
	Fecha               timex.ChileDate
	EstadoCitaID        int16
	EstadoCodigo        string
	EstadoNombre        string
}

// ListHistorialAsistencia returns all attendance history records ordered by most recent date first.
func (s *Store) ListHistorialAsistencia(ctx context.Context) ([]HistorialAsistenciaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListHistorialAsistencia(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list historial_asistencia")
	}
	out := make([]HistorialAsistenciaItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, HistorialAsistenciaItem{
			HistorialID:         r.HistorialID,
			PacienteID:          r.PacienteID,
			NumeroIdentificador: r.NumeroIdentificador,
			Fecha:               timex.NewChileDate(r.Fecha.Time),
			EstadoCitaID:        r.EstadoCitaID,
			EstadoCodigo:        r.EstadoCodigo,
			EstadoNombre:        r.EstadoNombre,
		})
	}
	return out, nil
}

// GetHistorialAsistenciaByID returns a single attendance history record by ID.
func (s *Store) GetHistorialAsistenciaByID(ctx context.Context, id int32) (HistorialAsistenciaItem, error) {
	if s == nil || s.Pool == nil {
		return HistorialAsistenciaItem{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	r, err := s.Queries.GetHistorialAsistenciaByID(qCtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return HistorialAsistenciaItem{}, ErrNotFound
		}
		return HistorialAsistenciaItem{}, fmt.Errorf("failed to get historial_asistencia")
	}
	return HistorialAsistenciaItem{
		HistorialID:         r.HistorialID,
		PacienteID:          r.PacienteID,
		NumeroIdentificador: r.NumeroIdentificador,
		Fecha:               timex.NewChileDate(r.Fecha.Time),
		EstadoCitaID:        r.EstadoCitaID,
		EstadoCodigo:        r.EstadoCodigo,
		EstadoNombre:        r.EstadoNombre,
	}, nil
}

// ListHistorialAsistenciaByPaciente returns attendance history for a given patient ordered by most recent date first.
func (s *Store) ListHistorialAsistenciaByPaciente(ctx context.Context, pacienteID int32) ([]HistorialAsistenciaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListHistorialAsistenciaByPaciente(qCtx, pacienteID)
	if err != nil {
		return nil, fmt.Errorf("failed to list historial_asistencia by paciente")
	}
	out := make([]HistorialAsistenciaItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, HistorialAsistenciaItem{
			HistorialID:         r.HistorialID,
			PacienteID:          r.PacienteID,
			NumeroIdentificador: r.NumeroIdentificador,
			Fecha:               timex.NewChileDate(r.Fecha.Time),
			EstadoCitaID:        r.EstadoCitaID,
			EstadoCodigo:        r.EstadoCodigo,
			EstadoNombre:        r.EstadoNombre,
		})
	}
	return out, nil
}
