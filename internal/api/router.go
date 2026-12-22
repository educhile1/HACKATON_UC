package api

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/educhile1/hackaton-uc-api/internal/auth"
	"github.com/educhile1/hackaton-uc-api/internal/clock"
	"github.com/educhile1/hackaton-uc-api/internal/config"
	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/httpx"
	"github.com/educhile1/hackaton-uc-api/internal/middleware"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// ReadinessChecker abstracts database readiness checks for /readyz.
type ReadinessChecker interface {
	ReadyCheck(ctx context.Context) error
}

// ClockStore abstracts reading and updating the simulated business clock in PostgreSQL.
type ClockStore interface {
	GetSystemClock(ctx context.Context) (db.SystemClockSnapshot, error)
	SetReferenceTime(ctx context.Context, ref time.Time) (db.SystemClockSnapshot, error)
}

// RouterDeps groups dependencies injected into the HTTP router.
type RouterDeps struct {
	Config          config.Config
	Logger          *slog.Logger
	Authenticator   auth.Authenticator
	Readiness       ReadinessChecker
	Clock                  *clock.DualClock
	ClockStore             ClockStore
	TerritorioStore        TerritorioStore
	TipoIdentificadorStore TipoIdentificadorStore
	EspecialidadesStore    EspecialidadesStore
	TiposConsultaStore     TiposConsultaStore
	EstadosCitaStore       EstadosCitaStore
	PrioridadesEsperaStore PrioridadesEsperaStore
	ProfesionalesStore     ProfesionalesStore
	PacientesStore         PacientesStore
	ListaEsperaStore         ListaEsperaStore
	HistorialAsistenciaStore HistorialAsistenciaStore
	AgendaStore              AgendaStore
	OfertasCupoStore         OfertasCupoStore
	CasosAceptacionStore     CasosAceptacionStore
	DashboardStore           DashboardStore
	// ExtraV1Routes allows tests or future domain modules to register versioned routes
	// inside the authenticated /api/v1 middleware boundary.
	ExtraV1Routes func(r chi.Router)
}

// SystemClockResponse is the explicit output DTO for GET/PUT /api/v1/system/clock.
type SystemClockResponse struct {
	ReferenceTime     timex.ChileDateTime `json:"reference_time"`
	RealNow           timex.ChileDateTime `json:"real_now"`
	Timezone          string              `json:"timezone"`
	SimulationEnabled bool                `json:"simulation_enabled"`
}

// UpdateSystemClockRequest is the explicit input DTO for PUT /api/v1/system/clock.
type UpdateSystemClockRequest struct {
	ReferenceTime timex.ChileDateTime `json:"reference_time"`
}

// MeResponse is the explicit output DTO for GET /api/v1/me.
type MeResponse struct {
	Subject     string   `json:"subject"`
	TenantID    string   `json:"tenant_id"`
	Roles       []string `json:"roles"`
	AuthProfile string   `json:"auth_profile"`
}

// ValidateRequest is the explicit input DTO for POST /api/v1/security/validate.
// Unknown fields such as {"role":"admin"} are rejected with 400 Bad Request.
type ValidateRequest struct {
	Label string `json:"label"`
}

// ValidateResponse is the explicit output DTO for POST /api/v1/security/validate.
type ValidateResponse struct {
	Accepted bool   `json:"accepted"`
	Label    string `json:"label"`
}

// NewRouter constructs the hardened HTTP router with all security middlewares.
func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Recover(deps.Logger))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS(deps.Config.AllowedOrigins))
	r.Use(middleware.Logging(deps.Logger))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteProblem(w, r, http.StatusNotFound, "Not Found", "the requested resource was not found")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteProblem(w, r, http.StatusMethodNotAllowed, "Method Not Allowed", "method is not allowed on this resource")
	})

	publicLimiter := middleware.NewRateLimiter(
		deps.Config.PublicRateLimitRPS,
		deps.Config.PublicRateLimitBurst,
		deps.Config.TrustProxyHeaders,
	)
	authLimiter := middleware.NewRateLimiter(
		deps.Config.RateLimitRPS,
		deps.Config.RateLimitBurst,
		deps.Config.TrustProxyHeaders,
	)

	// Operational probes (public, IP rate-limited, leak-free).
	r.Group(func(pub chi.Router) {
		pub.Use(publicLimiter.Middleware)
		pub.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
			httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		})
		pub.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
			if deps.Readiness == nil {
				httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "service is not ready")
				return
			}
			if err := deps.Readiness.ReadyCheck(r.Context()); err != nil {
				deps.Logger.Error("readiness_check_failed")
				httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "service dependencies are unavailable")
				return
			}
			httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
		})
		// Public demo endpoint (read-only, no login required) for viewing app.fn_fecha_referencia() in browser.
		pub.Get("/api/v1/demo/system/clock", handleGetSystemClock(deps))
		// Public demo endpoints (read-only, no login required) for the 3-step territorial selector.
		pub.Get("/api/v1/demo/regiones", handleListRegionesConCentros(deps))
		pub.Get("/api/v1/demo/regiones/{region_codigo}/comunas", handleListComunasConCentrosByRegion(deps))
		pub.Get("/api/v1/demo/comunas/{comuna_codigo}/centros", handleListCentrosSaludByComuna(deps))
		// Public demo endpoints (read-only, no login required) for tipo_identificador catalog.
		pub.Get("/api/v1/demo/tipos-identificador", handleListTiposIdentificador(deps))
		pub.Get("/api/v1/demo/tipos-identificador/{codigo}", handleGetTipoIdentificadorByCodigo(deps))
		// Public demo endpoints (read-only, no login required) for especialidades catalog.
		pub.Get("/api/v1/demo/especialidades", handleListEspecialidades(deps))
		pub.Get("/api/v1/demo/especialidades/{especialidad_codigo}", handleGetEspecialidadByCodigo(deps))
		// Public demo endpoints (read-only, no login required) for tipos_consulta catalog.
		pub.Get("/api/v1/demo/tipos-consulta", handleListTiposConsulta(deps))
		pub.Get("/api/v1/demo/tipos-consulta/{tipo_consulta_codigo}", handleGetTipoConsultaByCodigo(deps))
		// Public demo endpoints (read-only, no login required) for estados_cita and prioridades_espera catalogs.
		pub.Get("/api/v1/demo/estados-cita", handleListEstadosCita(deps))
		pub.Get("/api/v1/demo/estados-cita/{estado_cita_id}", handleGetEstadoCitaByID(deps))
		pub.Get("/api/v1/demo/prioridades-espera", handleListPrioridadesEspera(deps))
		pub.Get("/api/v1/demo/prioridades-espera/{prioridad_id}", handleGetPrioridadEsperaByID(deps))
		// Public demo endpoints (read-only, no login required) for profesionales catalog.
		pub.Get("/api/v1/demo/profesionales", handleListProfesionales(deps))
		pub.Get("/api/v1/demo/profesionales/centro/{centro_id}/especialidad/{especialidad_codigo}", handleListProfesionalesByCentroAndEspecialidad(deps))
		pub.Get("/api/v1/demo/profesionales/especialidad/{especialidad_codigo}", handleListProfesionalesByEspecialidad(deps))
		pub.Get("/api/v1/demo/profesionales/{profesional_id}", handleGetProfesionalByID(deps))
		// Public demo endpoints (read-only, no login required) for pacientes.
		pub.Get("/api/v1/demo/pacientes", handleListPacientes(deps))
		pub.Get("/api/v1/demo/pacientes/{paciente_id}", handleGetPacienteByID(deps))
		// Public demo endpoints (read-only, no login required) for lista_espera.
		pub.Get("/api/v1/demo/lista-espera", handleListListaEspera(deps))
		pub.Get("/api/v1/demo/lista-espera/centro/{centro_id}/especialidad/{especialidad_codigo}", handleListListaEsperaByCentroAndEspecialidad(deps))
		pub.Get("/api/v1/demo/lista-espera/{lista_espera_id}", handleGetListaEsperaByID(deps))
		// Public demo endpoints (read-only, no login required) for historial_asistencia.
		pub.Get("/api/v1/demo/historial-asistencia", handleListHistorialAsistencia(deps))
		pub.Get("/api/v1/demo/historial-asistencia/paciente/{paciente_id}", handleListHistorialAsistenciaByPaciente(deps))
		pub.Get("/api/v1/demo/historial-asistencia/{historial_id}", handleGetHistorialAsistenciaByID(deps))
		// Public demo endpoints (read-only, no login required) for agenda.
		pub.Get("/api/v1/demo/agenda", handleListAgenda(deps))
		pub.Get("/api/v1/demo/agenda/centro/{centro_id}/dia", handleListAgendaByCentroAndDia(deps))
		pub.Get("/api/v1/demo/agenda/centro/{centro_id}/especialidad/{especialidad_codigo}", handleListAgendaByCentroAndEspecialidad(deps))
		pub.Get("/api/v1/demo/agenda/paciente/{paciente_id}", handleListAgendaByPaciente(deps))
		pub.Get("/api/v1/demo/agenda/{cita_id}", handleGetAgendaByID(deps))
		pub.Patch("/api/v1/demo/agenda/{cita_id}/estado", handleUpdateAgendaEstado(deps))
		// Public demo endpoints (read-only, no login required) for estados_oferta and ofertas_cupo.
		pub.Get("/api/v1/demo/estados-oferta", handleListEstadosOferta(deps))
		pub.Get("/api/v1/demo/estados-oferta/{estado_oferta_id}", handleGetEstadoOfertaByID(deps))
		pub.Get("/api/v1/demo/ofertas-cupo", handleListOfertasCupo(deps))
		pub.Get("/api/v1/demo/ofertas-cupo/cita/{cita_id}", handleListOfertasCupoByCita(deps))
		pub.Get("/api/v1/demo/ofertas-cupo/{oferta_id}", handleGetOfertaCupoByID(deps))
		// Public demo endpoints for CA1..CA5 (standalone manual testing, explicit date inputs).
		pub.Get("/api/v1/demo/agenda/centro/{centro_id}/especialidad/{especialidad_codigo}/candidatos", handleListCandidatosEspera(deps))
		pub.Post("/api/v1/demo/ofertas-cupo/cita/{cita_id}/responder", handleResponderOfertaCupo(deps))
		pub.Post("/api/v1/demo/agenda/evaluar-cancelacion", handleEvaluarCancelacion)
		pub.Post("/api/v1/demo/agenda/validar-transicion", handleValidarTransicion)
		pub.Get("/api/v1/demo/pacientes/{paciente_id}/riesgo-inasistencia", handleGetRiesgoInasistenciaPaciente(deps))
		// Public demo endpoints for the Jefa del Centro dynamic dashboard.
		pub.Get("/api/v1/demo/dashboard/resumen", handleDashboardResumen(deps))
		pub.Get("/api/v1/demo/dashboard/ofertas", handleDashboardOfertas(deps))
		pub.Get("/api/v1/demo/dashboard/recordatorios-priorizados", handleDashboardRecordatorios(deps))
	})

	// Strictly versioned API surface (/api/v1/).
	r.Route("/api/v1", func(v1 chi.Router) {
		v1.Use(middleware.Authenticate(deps.Authenticator))
		v1.Use(authLimiter.Middleware)
		v1.Use(middleware.CSRF(deps.Config.AuthCSRFCookieName))

		v1.Get("/me", handleMe)
		v1.Post("/security/validate", handleSecurityValidate)
		v1.Get("/system/clock", handleGetSystemClock(deps))
		v1.Put("/system/clock", handlePutSystemClock(deps))
		v1.Get("/regiones", handleListRegionesConCentros(deps))
		v1.Get("/regiones/{region_codigo}/comunas", handleListComunasConCentrosByRegion(deps))
		v1.Get("/comunas/{comuna_codigo}/centros", handleListCentrosSaludByComuna(deps))
		v1.Get("/tipos-identificador", handleListTiposIdentificador(deps))
		v1.Get("/tipos-identificador/{codigo}", handleGetTipoIdentificadorByCodigo(deps))
		v1.Get("/especialidades", handleListEspecialidades(deps))
		v1.Get("/especialidades/{especialidad_codigo}", handleGetEspecialidadByCodigo(deps))
		v1.Get("/tipos-consulta", handleListTiposConsulta(deps))
		v1.Get("/tipos-consulta/{tipo_consulta_codigo}", handleGetTipoConsultaByCodigo(deps))
		v1.Get("/estados-cita", handleListEstadosCita(deps))
		v1.Get("/estados-cita/{estado_cita_id}", handleGetEstadoCitaByID(deps))
		v1.Get("/prioridades-espera", handleListPrioridadesEspera(deps))
		v1.Get("/prioridades-espera/{prioridad_id}", handleGetPrioridadEsperaByID(deps))
		v1.Get("/profesionales", handleListProfesionales(deps))
		v1.Get("/profesionales/centro/{centro_id}/especialidad/{especialidad_codigo}", handleListProfesionalesByCentroAndEspecialidad(deps))
		v1.Get("/profesionales/especialidad/{especialidad_codigo}", handleListProfesionalesByEspecialidad(deps))
		v1.Get("/profesionales/{profesional_id}", handleGetProfesionalByID(deps))
		v1.Get("/pacientes", handleListPacientes(deps))
		v1.Get("/pacientes/{paciente_id}", handleGetPacienteByID(deps))
		v1.Get("/lista-espera", handleListListaEspera(deps))
		v1.Get("/lista-espera/centro/{centro_id}/especialidad/{especialidad_codigo}", handleListListaEsperaByCentroAndEspecialidad(deps))
		v1.Get("/lista-espera/{lista_espera_id}", handleGetListaEsperaByID(deps))
		v1.Get("/historial-asistencia", handleListHistorialAsistencia(deps))
		v1.Get("/historial-asistencia/paciente/{paciente_id}", handleListHistorialAsistenciaByPaciente(deps))
		v1.Get("/historial-asistencia/{historial_id}", handleGetHistorialAsistenciaByID(deps))
		v1.Get("/agenda", handleListAgenda(deps))
		v1.Get("/agenda/centro/{centro_id}/dia", handleListAgendaByCentroAndDia(deps))
		v1.Get("/agenda/centro/{centro_id}/especialidad/{especialidad_codigo}", handleListAgendaByCentroAndEspecialidad(deps))
		v1.Get("/agenda/paciente/{paciente_id}", handleListAgendaByPaciente(deps))
		v1.Get("/agenda/{cita_id}", handleGetAgendaByID(deps))
		v1.Patch("/agenda/{cita_id}/estado", handleUpdateAgendaEstado(deps))
		v1.Get("/estados-oferta", handleListEstadosOferta(deps))
		v1.Get("/estados-oferta/{estado_oferta_id}", handleGetEstadoOfertaByID(deps))
		v1.Get("/ofertas-cupo", handleListOfertasCupo(deps))
		v1.Get("/ofertas-cupo/cita/{cita_id}", handleListOfertasCupoByCita(deps))
		v1.Get("/ofertas-cupo/{oferta_id}", handleGetOfertaCupoByID(deps))
		// Authenticated endpoints for CA1..CA5.
		v1.Get("/agenda/centro/{centro_id}/especialidad/{especialidad_codigo}/candidatos", handleListCandidatosEspera(deps))
		v1.Post("/ofertas-cupo/cita/{cita_id}/responder", handleResponderOfertaCupo(deps))
		v1.Post("/agenda/evaluar-cancelacion", handleEvaluarCancelacion)
		v1.Post("/agenda/validar-transicion", handleValidarTransicion)
		v1.Get("/pacientes/{paciente_id}/riesgo-inasistencia", handleGetRiesgoInasistenciaPaciente(deps))
		// Authenticated endpoints for the Jefa del Centro dynamic dashboard.
		v1.Get("/dashboard/resumen", handleDashboardResumen(deps))
		v1.Get("/dashboard/ofertas", handleDashboardOfertas(deps))
		v1.Get("/dashboard/recordatorios-priorizados", handleDashboardRecordatorios(deps))

		if deps.ExtraV1Routes != nil {
			deps.ExtraV1Routes(v1)
		}
	})

	return r
}

func handleMe(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.FromContext(r.Context())
	if !ok {
		httpx.WriteProblem(w, r, http.StatusUnauthorized, "Unauthorized", "valid authentication credentials are required")
		return
	}
	roles := id.Roles
	if roles == nil {
		roles = []string{}
	}
	httpx.WriteJSON(w, http.StatusOK, MeResponse{
		Subject:     id.Subject,
		TenantID:    id.TenantID,
		Roles:       roles,
		AuthProfile: id.AuthProfile,
	})
}

func handleSecurityValidate(w http.ResponseWriter, r *http.Request) {
	var req ValidateRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteDecodeError(w, r, err)
		return
	}

	label := strings.TrimSpace(req.Label)
	if label == "" || len(label) > 120 {
		httpx.WriteProblem(
			w, r,
			http.StatusBadRequest,
			"Bad Request",
			"input validation failed",
			httpx.FieldError{Field: "label", Message: "must be between 1 and 120 characters"},
		)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, ValidateResponse{
		Accepted: true,
		Label:    label,
	})
}

func resolveClock(deps RouterDeps) (*clock.DualClock, error) {
	if deps.Clock != nil {
		return deps.Clock, nil
	}
	tz := deps.Config.Timezone
	if tz == "" {
		tz = clock.DefaultTimezone
	}
	ref := deps.Config.ReferenceTime
	if ref == "" {
		ref = clock.DefaultReferenceTimeRFC3339
	}
	return clock.New(tz, ref)
}

func handleGetSystemClock(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		appClock, err := resolveClock(deps)
		if err != nil {
			deps.Logger.Error("clock_resolve_error")
			httpx.WriteProblem(w, r, http.StatusInternalServerError, "Internal Server Error", "system clock unavailable")
			return
		}

		ref := appClock.ReferenceTime()
		now := appClock.Now()
		tz := appClock.Timezone()

		if deps.ClockStore != nil {
			snap, err := deps.ClockStore.GetSystemClock(r.Context())
			if err != nil {
				deps.Logger.Error("system_clock_read_failed")
				httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "system clock store unavailable")
				return
			}
			ref = snap.ReferenceTime.In(appClock.Location())
			now = snap.RealNow.In(appClock.Location())
			if snap.DBTimezone != "" {
				tz = snap.DBTimezone
			}
		}

		httpx.WriteJSON(w, http.StatusOK, SystemClockResponse{
			ReferenceTime:     timex.NewChileDateTime(ref),
			RealNow:           timex.NewChileDateTime(now),
			Timezone:          tz,
			SimulationEnabled: deps.Config.AllowClockSimulation,
		})
	}
}

func handlePutSystemClock(deps RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !deps.Config.AllowClockSimulation {
			httpx.WriteProblem(w, r, http.StatusForbidden, "Forbidden", "clock simulation is disabled in this environment")
			return
		}

		if deps.Config.AuthMode == "oidc" {
			id, ok := auth.FromContext(r.Context())
			if !ok || !id.HasRole("admin") {
				httpx.WriteProblem(w, r, http.StatusForbidden, "Forbidden", "admin role is required to update the simulated clock")
				return
			}
		}

		var req UpdateSystemClockRequest
		if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
			httpx.WriteDecodeError(w, r, err)
			return
		}

		if req.ReferenceTime.IsZero() {
			httpx.WriteProblem(
				w, r,
				http.StatusBadRequest,
				"Bad Request",
				timex.ErrInvalidDateTime.Error(),
				httpx.FieldError{Field: "reference_time", Message: timex.ErrInvalidDateTime.Error()},
			)
			return
		}

		appClock, err := resolveClock(deps)
		if err != nil {
			deps.Logger.Error("clock_resolve_error")
			httpx.WriteProblem(w, r, http.StatusInternalServerError, "Internal Server Error", "system clock unavailable")
			return
		}

		parsed := req.ReferenceTime.Time
		ref := parsed
		now := appClock.Now()
		tz := appClock.Timezone()

		if deps.ClockStore != nil {
			snap, err := deps.ClockStore.SetReferenceTime(r.Context(), parsed)
			if err != nil {
				deps.Logger.Error("system_clock_update_failed")
				httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "Service Unavailable", "failed to persist simulated clock")
				return
			}
			ref = snap.ReferenceTime.In(appClock.Location())
			now = snap.RealNow.In(appClock.Location())
			if snap.DBTimezone != "" {
				tz = snap.DBTimezone
			}
		}

		httpx.WriteJSON(w, http.StatusOK, SystemClockResponse{
			ReferenceTime:     timex.NewChileDateTime(ref),
			RealNow:           timex.NewChileDateTime(now),
			Timezone:          tz,
			SimulationEnabled: deps.Config.AllowClockSimulation,
		})
	}
}
