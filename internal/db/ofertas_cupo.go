package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// EstadoOfertaItem represents a row from app.estados_oferta.
type EstadoOfertaItem struct {
	EstadoOfertaID int16
	Codigo         string
	Nombre         string
	EsFinal        bool
}

// OfertaCupoItem represents an offer/contact row from app.ofertas_cupo.
type OfertaCupoItem struct {
	OfertaID            int32
	CitaID              int32
	CitaCodigo          string
	PacienteID          int32
	NumeroIdentificador string
	EstadoOfertaID      int16
	EstadoCodigo        string
	EstadoNombre        string
	EsFinal             bool
	FechaHora           timex.ChileDateTime
}

// ListEstadosOferta returns all offer states ordered by ID.
func (s *Store) ListEstadosOferta(ctx context.Context) ([]EstadoOfertaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListEstadosOferta(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list estados_oferta")
	}
	out := make([]EstadoOfertaItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, EstadoOfertaItem{
			EstadoOfertaID: r.EstadoOfertaID,
			Codigo:         r.Codigo,
			Nombre:         r.Nombre,
			EsFinal:        r.EsFinal,
		})
	}
	return out, nil
}

// GetEstadoOfertaByID returns a single offer state by ID.
func (s *Store) GetEstadoOfertaByID(ctx context.Context, id int16) (EstadoOfertaItem, error) {
	if s == nil || s.Pool == nil {
		return EstadoOfertaItem{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	r, err := s.Queries.GetEstadoOfertaByID(qCtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return EstadoOfertaItem{}, ErrNotFound
		}
		return EstadoOfertaItem{}, fmt.Errorf("failed to get estado_oferta")
	}
	return EstadoOfertaItem{
		EstadoOfertaID: r.EstadoOfertaID,
		Codigo:         r.Codigo,
		Nombre:         r.Nombre,
		EsFinal:        r.EsFinal,
	}, nil
}

// ListOfertasCupo returns all offer records ordered by cita_id and oferta_id.
func (s *Store) ListOfertasCupo(ctx context.Context) ([]OfertaCupoItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListOfertasCupo(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list ofertas_cupo")
	}
	out := make([]OfertaCupoItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, OfertaCupoItem{
			OfertaID:            r.OfertaID,
			CitaID:              r.CitaID,
			CitaCodigo:          r.CitaCodigo,
			PacienteID:          r.PacienteID,
			NumeroIdentificador: r.NumeroIdentificador,
			EstadoOfertaID:      r.EstadoOfertaID,
			EstadoCodigo:        r.EstadoCodigo,
			EstadoNombre:        r.EstadoNombre,
			EsFinal:             r.EsFinal,
			FechaHora:           timex.NewChileDateTime(r.FechaHora.Time),
		})
	}
	return out, nil
}

// GetOfertaCupoByID returns a single offer record by ID.
func (s *Store) GetOfertaCupoByID(ctx context.Context, id int32) (OfertaCupoItem, error) {
	if s == nil || s.Pool == nil {
		return OfertaCupoItem{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	r, err := s.Queries.GetOfertaCupoByID(qCtx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return OfertaCupoItem{}, ErrNotFound
		}
		return OfertaCupoItem{}, fmt.Errorf("failed to get oferta_cupo")
	}
	return OfertaCupoItem{
		OfertaID:            r.OfertaID,
		CitaID:              r.CitaID,
		CitaCodigo:          r.CitaCodigo,
		PacienteID:          r.PacienteID,
		NumeroIdentificador: r.NumeroIdentificador,
		EstadoOfertaID:      r.EstadoOfertaID,
		EstadoCodigo:        r.EstadoCodigo,
		EstadoNombre:        r.EstadoNombre,
		EsFinal:             r.EsFinal,
		FechaHora:           timex.NewChileDateTime(r.FechaHora.Time),
	}, nil
}

// ListOfertasCupoByCita returns all offer records for a given cita_id ordered by oferta_id ASC.
func (s *Store) ListOfertasCupoByCita(ctx context.Context, citaID int32) ([]OfertaCupoItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListOfertasCupoByCita(qCtx, citaID)
	if err != nil {
		return nil, fmt.Errorf("failed to list ofertas_cupo by cita")
	}
	out := make([]OfertaCupoItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, OfertaCupoItem{
			OfertaID:            r.OfertaID,
			CitaID:              r.CitaID,
			CitaCodigo:          r.CitaCodigo,
			PacienteID:          r.PacienteID,
			NumeroIdentificador: r.NumeroIdentificador,
			EstadoOfertaID:      r.EstadoOfertaID,
			EstadoCodigo:        r.EstadoCodigo,
			EstadoNombre:        r.EstadoNombre,
			EsFinal:             r.EsFinal,
			FechaHora:           timex.NewChileDateTime(r.FechaHora.Time),
		})
	}
	return out, nil
}
