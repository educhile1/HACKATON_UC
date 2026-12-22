package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/educhile1/hackaton-uc-api/internal/api"
	"github.com/educhile1/hackaton-uc-api/internal/auth"
	"github.com/educhile1/hackaton-uc-api/internal/clock"
	"github.com/educhile1/hackaton-uc-api/internal/config"
	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/observability"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fallback := observability.NewLogger("production")
		fallback.Error("startup_config_error", "error", err.Error())
		os.Exit(1)
	}

	logger := observability.NewLogger(cfg.AppEnv)

	appClock, err := clock.New(cfg.Timezone, cfg.ReferenceTime)
	if err != nil {
		logger.Error("clock_init_error", "error", err.Error())
		os.Exit(1)
	}
	time.Local = appClock.Location()

	credProvider, err := cfg.NewDBCredentialProvider()
	if err != nil {
		logger.Error("db_credential_provider_error", "error", err.Error())
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dsn, err := credProvider.BuildDSN(ctx)
	if err != nil {
		logger.Error("db_dsn_build_error", "error", err.Error())
		os.Exit(1)
	}

	store, err := db.Open(ctx, dsn)
	if err != nil {
		logger.Error("db_open_error", "error", err.Error())
		os.Exit(1)
	}
	defer store.Close()

	authn, err := buildAuthenticator(cfg)
	if err != nil {
		logger.Error("auth_init_error", "error", err.Error())
		os.Exit(1)
	}

	handler := api.NewRouter(api.RouterDeps{
		Config:                 cfg,
		Logger:                 logger,
		Authenticator:          authn,
		Readiness:              store,
		Clock:                  appClock,
		ClockStore:             store,
		TerritorioStore:        store,
		TipoIdentificadorStore: store,
		EspecialidadesStore:    store,
		TiposConsultaStore:     store,
		EstadosCitaStore:       store,
		PrioridadesEsperaStore: store,
		ProfesionalesStore:     store,
		PacientesStore:         store,
		ListaEsperaStore:         store,
		HistorialAsistenciaStore: store,
		AgendaStore:              store,
		OfertasCupoStore:         store,
		CasosAceptacionStore:     store,
		DashboardStore:           store,
	})

	// Strict anti-Slowloris HTTP timeouts & header limits.
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10, // 64 KiB
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("api_server_starting",
			"addr", cfg.HTTPAddr,
			"auth_mode", cfg.AuthMode,
			"db_sslmode", cfg.DBSSLMode,
			"timezone", appClock.Timezone(),
			"reference_time", appClock.ReferenceTime().Format(time.RFC3339),
		)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("api_server_failed", "error", err.Error())
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info("api_server_shutting_down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("api_server_shutdown_error", "error", err.Error())
		}
	}
}

func buildAuthenticator(cfg config.Config) (auth.Authenticator, error) {
	switch cfg.AuthMode {
	case "oidc":
		return auth.NewOIDCAuthenticator(auth.OIDCConfig{
			IssuerURL:   cfg.OIDCIssuerURL,
			Audience:    cfg.OIDCAudience,
			JWKSURL:     cfg.OIDCJWKSURL,
			CookieName:  cfg.AuthCookieName,
			RequireDPoP: cfg.AuthRequireDPoP,
		})
	case "dev_mock":
		return auth.NewDevMockAuthenticator(cfg.AppEnv, cfg.AuthCookieName)
	default:
		return nil, errors.New("unsupported AUTH_MODE")
	}
}
