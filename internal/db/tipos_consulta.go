package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// TipoConsulta represents an official clinical consultation type catalog entry (Norma Técnica N°231).
type TipoConsulta struct {
	TipoConsultaCodigo int16
	Nombre             string
}

// ListTiposConsulta returns all consultation types ordered by tipo_consulta_codigo.
func (s *Store) ListTiposConsulta(ctx context.Context) ([]TipoConsulta, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListTiposConsulta(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list tipos_consulta")
	}
	out := make([]TipoConsulta, 0, len(rows))
	for _, r := range rows {
		out = append(out, TipoConsulta{
			TipoConsultaCodigo: r.TipoConsultaCodigo,
			Nombre:             r.Nombre,
		})
	}
	return out, nil
}

// GetTipoConsultaByCodigo returns a single consultation type by its official codigo.
func (s *Store) GetTipoConsultaByCodigo(ctx context.Context, codigo int16) (TipoConsulta, error) {
	if s == nil || s.Pool == nil {
		return TipoConsulta{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row, err := s.Queries.GetTipoConsultaByCodigo(qCtx, codigo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TipoConsulta{}, ErrNotFound
		}
		return TipoConsulta{}, fmt.Errorf("failed to get tipo_consulta")
	}
	return TipoConsulta{
		TipoConsultaCodigo: row.TipoConsultaCodigo,
		Nombre:             row.Nombre,
	}, nil
}
