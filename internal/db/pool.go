package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/educhile1/hackaton-uc-api/internal/db/sqlc"
)

// Store wraps the hardened pgxpool and sqlc typed query runner.
type Store struct {
	Pool    *pgxpool.Pool
	Queries *sqlc.Queries
}

// Open initializes a pgxpool strictly using PostgreSQL extended protocol
// (QueryExecModeCacheStatement) with conservative timeouts and connection bounds.
func Open(ctx context.Context, dsn string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("invalid database configuration")
	}

	// Enforce extended query protocol (never simple protocol) against SQLi/batch issues.
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheStatement
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second
	if cfg.ConnConfig.RuntimeParams == nil {
		cfg.ConnConfig.RuntimeParams = make(map[string]string)
	}
	if cfg.ConnConfig.RuntimeParams["TimeZone"] == "" && cfg.ConnConfig.RuntimeParams["timezone"] == "" {
		cfg.ConnConfig.RuntimeParams["TimeZone"] = "America/Santiago"
	}

	cfg.MaxConns = 20
	cfg.MinConns = 2
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.HealthCheckPeriod = 30 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database pool")
	}

	return &Store{
		Pool:    pool,
		Queries: sqlc.New(pool),
	}, nil
}

// ReadyCheck executes a typed sqlc query to verify live database connectivity.
func (s *Store) ReadyCheck(ctx context.Context) error {
	if s == nil || s.Pool == nil {
		return fmt.Errorf("database pool not initialized")
	}
	checkCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	ok, err := s.Queries.PingDB(checkCtx)
	if err != nil || ok != 1 {
		return fmt.Errorf("database readiness check failed")
	}
	return nil
}

// SystemClockSnapshot holds the simulated business clock and real DB wall clock.
type SystemClockSnapshot struct {
	ReferenceTime time.Time
	RealNow       time.Time
	DBTimezone    string
}

// GetSystemClock reads app.fn_fecha_referencia() and real NOW() from PostgreSQL.
func (s *Store) GetSystemClock(ctx context.Context) (SystemClockSnapshot, error) {
	if s == nil || s.Pool == nil {
		return SystemClockSnapshot{}, fmt.Errorf("database pool not initialized")
	}
	checkCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row, err := s.Queries.GetSystemClock(checkCtx)
	if err != nil {
		return SystemClockSnapshot{}, fmt.Errorf("failed to read system clock")
	}
	return SystemClockSnapshot{
		ReferenceTime: row.ReferenceTime.Time,
		RealNow:       row.RealNow.Time,
		DBTimezone:    row.DbTimezone,
	}, nil
}

// SetReferenceTime persists a new simulated business clock value in app.configuracion_sistema
// without modifying PostgreSQL NOW(), keeping actualizado_en on the real wall clock.
func (s *Store) SetReferenceTime(ctx context.Context, ref time.Time) (SystemClockSnapshot, error) {
	if s == nil || s.Pool == nil {
		return SystemClockSnapshot{}, fmt.Errorf("database pool not initialized")
	}
	execCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	formatted := ref.Format("2006-01-02 15:04:05-07:00")
	if _, err := s.Queries.UpsertReferenceTime(execCtx, formatted); err != nil {
		return SystemClockSnapshot{}, fmt.Errorf("failed to update reference time")
	}
	return s.GetSystemClock(execCtx)
}

// Close shuts down the underlying pool cleanly.
func (s *Store) Close() {
	if s != nil && s.Pool != nil {
		s.Pool.Close()
	}
}
