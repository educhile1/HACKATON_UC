package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/educhile1/hackaton-uc-api/internal/db/sqlc"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// ErrInvalidTransition indicates a state change rejected by R1 (app.estados_cita_transiciones / trigger).
var ErrInvalidTransition = errors.New("transición de estado no permitida")

// AgendaItem represents an appointment row joined with its catalog labels.
type AgendaItem struct {
	CitaID              int32
	CitaCodigo          string
	CentroID            int32
	CentroNombre        string
	FechaHora           timex.ChileDateTime
	DuracionMin         int16
	FechaFin            timex.ChileDateTime
	ProfesionalID       int32
	ProfesionalName     string
	Box                 string
	EspecialidadCodigo  int16
	EspecialidadNombre  string
	TipoConsultaCodigo  int16
	TipoConsultaNombre  string
	PacienteID          int32
	NumeroIdentificador string
	EstadoCitaID        int16
	EstadoCodigo        string
	EstadoNombre        string
}

func mapAgendaFromSQLC(
	citaID int32,
	citaCodigo string,
	centroID int32,
	centroNombre string,
	fechaHora time.Time,
	duracionMin int16,
	fechaFin time.Time,
	profesionalID int32,
	profesionalName string,
	box string,
	especialidadCodigo int16,
	especialidadNombre string,
	tipoConsultaCodigo int16,
	tipoConsultaNombre string,
	pacienteID int32,
	numeroIdentificador string,
	estadoCitaID int16,
	estadoCodigo string,
	estadoNombre string,
) AgendaItem {
	return AgendaItem{
		CitaID:              citaID,
		CitaCodigo:          citaCodigo,
		CentroID:            centroID,
		CentroNombre:        centroNombre,
		FechaHora:           timex.NewChileDateTime(fechaHora),
		DuracionMin:         duracionMin,
		FechaFin:            timex.NewChileDateTime(fechaFin),
		ProfesionalID:       profesionalID,
		ProfesionalName:     profesionalName,
		Box:                 box,
		EspecialidadCodigo:  especialidadCodigo,
		EspecialidadNombre:  especialidadNombre,
		TipoConsultaCodigo:  tipoConsultaCodigo,
		TipoConsultaNombre:  tipoConsultaNombre,
		PacienteID:          pacienteID,
		NumeroIdentificador: numeroIdentificador,
		EstadoCitaID:        estadoCitaID,
		EstadoCodigo:        estadoCodigo,
		EstadoNombre:        estadoNombre,
	}
}

// ListAgenda returns all appointments ordered chronologically.
func (s *Store) ListAgenda(ctx context.Context) ([]AgendaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListAgenda(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list agenda")
	}
	out := make([]AgendaItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapAgendaFromSQLC(
			r.CitaID, r.CitaCodigo, r.CentroID, r.CentroNombre,
			r.FechaHora.Time, r.DuracionMin, r.FechaFin.Time,
			r.ProfesionalID, r.ProfesionalName, r.Box,
			r.EspecialidadCodigo, r.EspecialidadNombre,
			r.TipoConsultaCodigo, r.TipoConsultaNombre,
			r.PacienteID, r.NumeroIdentificador,
			r.EstadoCitaID, r.EstadoCodigo, r.EstadoNombre,
		))
	}
	return out, nil
}

// GetAgendaByID returns a single appointment by its incremental cita_id.
func (s *Store) GetAgendaByID(ctx context.Context, citaID int32) (AgendaItem, error) {
	if s == nil || s.Pool == nil {
		return AgendaItem{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	r, err := s.Queries.GetAgendaByID(qCtx, citaID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AgendaItem{}, ErrNotFound
		}
		return AgendaItem{}, fmt.Errorf("failed to get agenda")
	}
	return mapAgendaFromSQLC(
		r.CitaID, r.CitaCodigo, r.CentroID, r.CentroNombre,
		r.FechaHora.Time, r.DuracionMin, r.FechaFin.Time,
		r.ProfesionalID, r.ProfesionalName, r.Box,
		r.EspecialidadCodigo, r.EspecialidadNombre,
		r.TipoConsultaCodigo, r.TipoConsultaNombre,
		r.PacienteID, r.NumeroIdentificador,
		r.EstadoCitaID, r.EstadoCodigo, r.EstadoNombre,
	), nil
}

// ListAgendaByCentroAndEspecialidad returns appointments filtered by center and specialty.
func (s *Store) ListAgendaByCentroAndEspecialidad(ctx context.Context, centroID int32, especialidadCodigo int16) ([]AgendaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListAgendaByCentroAndEspecialidad(qCtx, sqlc.ListAgendaByCentroAndEspecialidadParams{
		CentroID:           centroID,
		EspecialidadCodigo: especialidadCodigo,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list agenda by centro and especialidad")
	}
	out := make([]AgendaItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapAgendaFromSQLC(
			r.CitaID, r.CitaCodigo, r.CentroID, r.CentroNombre,
			r.FechaHora.Time, r.DuracionMin, r.FechaFin.Time,
			r.ProfesionalID, r.ProfesionalName, r.Box,
			r.EspecialidadCodigo, r.EspecialidadNombre,
			r.TipoConsultaCodigo, r.TipoConsultaNombre,
			r.PacienteID, r.NumeroIdentificador,
			r.EstadoCitaID, r.EstadoCodigo, r.EstadoNombre,
		))
	}
	return out, nil
}

// ListAgendaByPaciente returns appointments for a given patient ordered chronologically.
func (s *Store) ListAgendaByPaciente(ctx context.Context, pacienteID int32) ([]AgendaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListAgendaByPaciente(qCtx, pacienteID)
	if err != nil {
		return nil, fmt.Errorf("failed to list agenda by paciente")
	}
	out := make([]AgendaItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapAgendaFromSQLC(
			r.CitaID, r.CitaCodigo, r.CentroID, r.CentroNombre,
			r.FechaHora.Time, r.DuracionMin, r.FechaFin.Time,
			r.ProfesionalID, r.ProfesionalName, r.Box,
			r.EspecialidadCodigo, r.EspecialidadNombre,
			r.TipoConsultaCodigo, r.TipoConsultaNombre,
			r.PacienteID, r.NumeroIdentificador,
			r.EstadoCitaID, r.EstadoCodigo, r.EstadoNombre,
		))
	}
	return out, nil
}

// ListAgendaByCentroAndDia returns all appointments for a center on a Chile calendar day,
// ordered by box ASC and start time ASC (earliest hour first within each box).
func (s *Store) ListAgendaByCentroAndDia(ctx context.Context, centroID int32, fecha time.Time) ([]AgendaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	start := time.Date(fecha.Year(), fecha.Month(), fecha.Day(), 0, 0, 0, 0, timex.ChileTZ)
	end := start.AddDate(0, 0, 1)

	rows, err := s.Queries.ListAgendaByCentroAndDia(qCtx, sqlc.ListAgendaByCentroAndDiaParams{
		CentroID:    centroID,
		FechaHora:   pgtype.Timestamptz{Time: start, Valid: true},
		FechaHora_2: pgtype.Timestamptz{Time: end, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list agenda by centro and dia")
	}
	out := make([]AgendaItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapAgendaFromSQLC(
			r.CitaID, r.CitaCodigo, r.CentroID, r.CentroNombre,
			r.FechaHora.Time, r.DuracionMin, r.FechaFin.Time,
			r.ProfesionalID, r.ProfesionalName, r.Box,
			r.EspecialidadCodigo, r.EspecialidadNombre,
			r.TipoConsultaCodigo, r.TipoConsultaNombre,
			r.PacienteID, r.NumeroIdentificador,
			r.EstadoCitaID, r.EstadoCodigo, r.EstadoNombre,
		))
	}
	return out, nil
}

// UpdateAgendaEstado transitions an appointment state in app.agenda.
// The PostgreSQL trigger trg_agenda_validar_transicion_estado enforces R1.
func (s *Store) UpdateAgendaEstado(ctx context.Context, citaID int32, nuevoEstadoCodigo string) (AgendaItem, error) {
	if s == nil || s.Pool == nil {
		return AgendaItem{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var estadoID int16
	err := s.Pool.QueryRow(qCtx,
		`SELECT estado_cita_id FROM app.estados_cita WHERE codigo = $1`,
		nuevoEstadoCodigo,
	).Scan(&estadoID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AgendaItem{}, ErrInvalidTransition
		}
		return AgendaItem{}, fmt.Errorf("failed to resolve estado_cita")
	}

	tag, err := s.Pool.Exec(qCtx,
		`UPDATE app.agenda SET estado_cita_id = $2 WHERE cita_id = $1`,
		citaID, estadoID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23514" {
			return AgendaItem{}, fmt.Errorf("%w: %s", ErrInvalidTransition, pgErr.Message)
		}
		return AgendaItem{}, fmt.Errorf("failed to update agenda estado")
	}
	if tag.RowsAffected() == 0 {
		return AgendaItem{}, ErrNotFound
	}
	return s.GetAgendaByID(qCtx, citaID)
}
