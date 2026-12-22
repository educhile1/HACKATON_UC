package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Paciente represents a patient row joined with its identifier type description.
type Paciente struct {
	PacienteID              int32
	NumeroIdentificador     string
	TipoIdentificadorCodigo int32
	TipoIdentificadorValor  string
}

// ListPacientes returns all patients ordered by paciente_id.
func (s *Store) ListPacientes(ctx context.Context) ([]Paciente, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListPacientes(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list pacientes")
	}
	out := make([]Paciente, 0, len(rows))
	for _, r := range rows {
		out = append(out, Paciente{
			PacienteID:              r.PacienteID,
			NumeroIdentificador:     r.NumeroIdentificador,
			TipoIdentificadorCodigo: r.TipoIdentificadorCodigo,
			TipoIdentificadorValor:  r.TipoIdentificadorValor,
		})
	}
	return out, nil
}

// GetPacienteByID returns a single patient by paciente_id.
func (s *Store) GetPacienteByID(ctx context.Context, id int32) (Paciente, error) {
	if s == nil || s.Pool == nil {
		return Paciente{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row, err := s.Queries.GetPacienteByID(qCtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Paciente{}, ErrNotFound
		}
		return Paciente{}, fmt.Errorf("failed to get paciente")
	}
	return Paciente{
		PacienteID:              row.PacienteID,
		NumeroIdentificador:     row.NumeroIdentificador,
		TipoIdentificadorCodigo: row.TipoIdentificadorCodigo,
		TipoIdentificadorValor:  row.TipoIdentificadorValor,
	}, nil
}
