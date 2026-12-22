package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrNotFound is returned when a requested catalog or entity record does not exist.
var ErrNotFound = errors.New("resource not found")

// TipoIdentificador represents an official identifier type catalog entry.
type TipoIdentificador struct {
	Codigo int32
	Valor  string
}

// ListTiposIdentificador returns all official identifier types ordered by codigo.
func (s *Store) ListTiposIdentificador(ctx context.Context) ([]TipoIdentificador, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListTiposIdentificador(qCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to list tipo_identificador")
	}
	out := make([]TipoIdentificador, 0, len(rows))
	for _, r := range rows {
		out = append(out, TipoIdentificador{
			Codigo: r.Codigo,
			Valor:  r.Valor,
		})
	}
	return out, nil
}

// GetTipoIdentificadorByCodigo returns a single identifier type by its official codigo.
func (s *Store) GetTipoIdentificadorByCodigo(ctx context.Context, codigo int32) (TipoIdentificador, error) {
	if s == nil || s.Pool == nil {
		return TipoIdentificador{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row, err := s.Queries.GetTipoIdentificadorByCodigo(qCtx, codigo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TipoIdentificador{}, ErrNotFound
		}
		return TipoIdentificador{}, fmt.Errorf("failed to get tipo_identificador")
	}
	return TipoIdentificador{
		Codigo: row.Codigo,
		Valor:  row.Valor,
	}, nil
}
