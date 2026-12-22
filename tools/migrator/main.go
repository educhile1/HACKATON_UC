package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"
	_ "time/tzdata"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cmd := "up"
	if len(os.Args) > 1 && strings.TrimSpace(os.Args[1]) != "" {
		cmd = strings.TrimSpace(os.Args[1])
	}

	dsn, err := buildMigratorDSN()
	if err != nil {
		logger.Error("invalid migrator configuration", "error", err.Error())
		os.Exit(1)
	}

	migrationsDir := getEnv("MIGRATIONS_DIR", "/migrations")
	tableName := getEnv("GOOSE_TABLE", "app.goose_db_version")

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		logger.Error("failed to open database driver")
		os.Exit(1)
	}
	defer db.Close()

	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		logger.Error("database connectivity check failed", "command", cmd)
		os.Exit(1)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		logger.Error("failed to set goose dialect", "error", err.Error())
		os.Exit(1)
	}
	goose.SetTableName(tableName)

	logger.Info("running migrations", "command", cmd, "dir", migrationsDir, "table", tableName)

	switch cmd {
	case "up":
		err = goose.UpContext(ctx, db, migrationsDir)
	case "down":
		err = goose.DownContext(ctx, db, migrationsDir)
	case "status":
		err = goose.StatusContext(ctx, db, migrationsDir)
	case "version":
		var v int64
		v, err = goose.GetDBVersionContext(ctx, db)
		if err == nil {
			logger.Info("current database version", "version", v)
		}
	default:
		err = fmt.Errorf("unsupported migration command %q (allowed: up, down, status, version)", cmd)
	}

	if err != nil {
		logger.Error("migration command failed", "command", cmd, "error", err.Error())
		os.Exit(1)
	}

	logger.Info("migration command completed", "command", cmd)
}

func buildMigratorDSN() (string, error) {
	if raw := strings.TrimSpace(os.Getenv("MIGRATOR_DATABASE_URL")); raw != "" {
		return raw, nil
	}

	appEnv := strings.ToLower(getEnv("APP_ENV", "development"))
	host := strings.TrimSpace(os.Getenv("DB_HOST"))
	port := getEnv("DB_PORT", "5432")
	dbName := strings.TrimSpace(os.Getenv("POSTGRES_DB"))
	user := getEnv("DB_MIGRATOR_USER", "app_migrator")
	pass := os.Getenv("DB_MIGRATOR_PASSWORD")
	sslMode := getEnv("DB_SSLMODE", "verify-full")
	sslRootCert := strings.TrimSpace(os.Getenv("DB_SSLROOTCERT"))

	if host == "" || dbName == "" || pass == "" {
		return "", errors.New("DB_HOST, POSTGRES_DB, and DB_MIGRATOR_PASSWORD are required")
	}
	if appEnv == "production" && sslMode != "verify-full" {
		return "", errors.New("DB_SSLMODE must be 'verify-full' in production")
	}

	q := url.Values{}
	q.Set("sslmode", sslMode)
	q.Set("default_query_exec_mode", "cache_statement")
	q.Set("TimeZone", getEnv("TZ", "America/Santiago"))
	if sslRootCert != "" {
		q.Set("sslrootcert", sslRootCert)
	}

	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, pass),
		Host:     fmt.Sprintf("%s:%s", host, port),
		Path:     "/" + dbName,
		RawQuery: q.Encode(),
	}
	return u.String(), nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
