package db

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// DashboardFilter holds optional global filters for all Jefa Dashboard endpoints.
type DashboardFilter struct {
	CentroID           int32
	EspecialidadCodigo int16
	Desde              time.Time
	Hasta              time.Time
	EstadoOferta       string
	Query              string
	FechaReferencia    time.Time
}

// DashboardPerdidas breaks down why appointment slots were lost.
type DashboardPerdidas struct {
	NoAsistio                   int32
	CanceladaTardiaLt60         int32
	CanceladaATiempoSinRecuperar int32
}

// DashboardGrupoMetrics holds metrics grouped by specialty or center.
type DashboardGrupoMetrics struct {
	Codigo                      string
	Nombre                      string
	CuposLiberados              int32
	CuposRecuperados            int32
	NoAsistio                   int32
	CanceladaTardiaLt60         int32
	CanceladaATiempoSinRecuperar int32
	TotalCitas                  int32
}

// DashboardResumenResult holds real-time KPIs and breakdowns.
type DashboardResumenResult struct {
	FechaReferencia             timex.ChileDateTime
	Desde                       timex.ChileDate
	Hasta                       timex.ChileDate
	TotalCitas                  int32
	CuposLiberados              int32
	CuposRecuperados            int32
	TasaRecuperacionPct         float64
	CuposPerdidosIrrecuperables int32
	Perdidas                    DashboardPerdidas
	PorEspecialidad             []DashboardGrupoMetrics
	PorCentro                   []DashboardGrupoMetrics
}

// DashboardOfertaItem represents an immutable audit record of a slot offer (R5).
type DashboardOfertaItem struct {
	OfertaID            int32
	FechaHora           timex.ChileDateTime
	CitaID              int32
	CitaCodigo          string
	Box                 string
	CentroID            int32
	CentroNombre        string
	EspecialidadCodigo  int16
	EspecialidadNT231   string
	PacienteID          int32
	NumeroIdentificador string
	PrioridadNombre     string
	EstadoCodigo        string
	EstadoNombre        string
	GestionadoPor       string
}

// DashboardRecordatorioItem represents an upcoming appointment for an R7 high-risk patient.
type DashboardRecordatorioItem struct {
	CitaID                     int32
	CitaCodigo                 string
	Box                        string
	FechaHora                  timex.ChileDateTime
	CentroID                   int32
	CentroNombre               string
	EspecialidadCodigo         int16
	EspecialidadNT231          string
	PacienteID                 int32
	NumeroIdentificador        string
	EstadoNombre               string
	InasistenciasUltimos90Dias int32
	RiesgoInasistencia         bool
}

func formatNT231(code int16, name string) string {
	return fmt.Sprintf("07-%03d - %s", code, name)
}

func (s *Store) GetDashboardResumen(ctx context.Context, f DashboardFilter) (DashboardResumenResult, error) {
	if s == nil || s.Pool == nil {
		return DashboardResumenResult{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var refTime time.Time
	if err := s.Pool.QueryRow(qCtx, `SELECT app.fn_fecha_referencia()`).Scan(&refTime); err != nil {
		return DashboardResumenResult{}, fmt.Errorf("failed to read reference time")
	}

	start := time.Date(f.Desde.Year(), f.Desde.Month(), f.Desde.Day(), 0, 0, 0, 0, timex.ChileTZ)
	end := time.Date(f.Hasta.Year(), f.Hasta.Month(), f.Hasta.Day(), 0, 0, 0, 0, timex.ChileTZ).AddDate(0, 0, 1)

	const kpiSQL = `
		WITH citas_base AS (
			SELECT
				a.cita_id,
				a.centro_id,
				c.nombre AS centro_nombre,
				a.especialidad_codigo,
				esp.nombre AS especialidad_nombre,
				a.estado_cita_id,
				a.fecha_hora,
				EXISTS (
					SELECT 1 FROM app.ofertas_cupo AS o
					WHERE o.cita_id = a.cita_id AND o.estado_oferta_id = 2
				) AS fue_recuperada
			FROM app.agenda AS a
			INNER JOIN app.centros_salud AS c ON c.centro_id = a.centro_id
			INNER JOIN app.especialidades AS esp ON esp.especialidad_codigo = a.especialidad_codigo
			WHERE a.fecha_hora >= $1
			  AND a.fecha_hora < $2
			  AND ($3::INTEGER <= 0 OR a.centro_id = $3::INTEGER)
			  AND ($4::SMALLINT <= 0 OR a.especialidad_codigo = $4::SMALLINT)
		),
		clasificadas AS (
			SELECT
				*,
				(estado_cita_id = 5 AND (fecha_hora - $5::TIMESTAMPTZ) >= INTERVAL '60 minutes') OR fue_recuperada AS es_liberado,
				(estado_cita_id = 5 AND NOT fue_recuperada AND (fecha_hora - $5::TIMESTAMPTZ) < INTERVAL '60 minutes') AS es_cancelada_tardia,
				(estado_cita_id = 6) AS es_no_asistio,
				(estado_cita_id = 5 AND NOT fue_recuperada AND (fecha_hora - $5::TIMESTAMPTZ) >= INTERVAL '60 minutes') AS es_liberada_sin_recuperar
			FROM citas_base
		)
		SELECT
			COUNT(*)::INTEGER AS total_citas,
			COUNT(*) FILTER (WHERE es_liberado)::INTEGER AS cupos_liberados,
			COUNT(*) FILTER (WHERE fue_recuperada)::INTEGER AS cupos_recuperados,
			COUNT(*) FILTER (WHERE es_no_asistio)::INTEGER AS no_asistio,
			COUNT(*) FILTER (WHERE es_cancelada_tardia)::INTEGER AS cancelada_tardia,
			COUNT(*) FILTER (WHERE es_liberada_sin_recuperar)::INTEGER AS liberada_sin_recuperar
		FROM clasificadas;`

	var res DashboardResumenResult
	res.FechaReferencia = timex.NewChileDateTime(refTime)
	res.Desde = timex.NewChileDate(start)
	res.Hasta = timex.NewChileDate(f.Hasta)

	err := s.Pool.QueryRow(qCtx, kpiSQL, start, end, f.CentroID, f.EspecialidadCodigo, refTime).Scan(
		&res.TotalCitas,
		&res.CuposLiberados,
		&res.CuposRecuperados,
		&res.Perdidas.NoAsistio,
		&res.Perdidas.CanceladaTardiaLt60,
		&res.Perdidas.CanceladaATiempoSinRecuperar,
	)
	if err != nil {
		return DashboardResumenResult{}, fmt.Errorf("failed to compute dashboard kpis")
	}

	res.CuposPerdidosIrrecuperables = res.Perdidas.NoAsistio + res.Perdidas.CanceladaTardiaLt60
	if res.CuposLiberados > 0 {
		res.TasaRecuperacionPct = math.Round((float64(res.CuposRecuperados)/float64(res.CuposLiberados))*1000) / 10
	}

	// Breakdown by specialty
	const espSQL = `
		WITH citas_base AS (
			SELECT
				a.cita_id,
				a.especialidad_codigo,
				esp.nombre AS especialidad_nombre,
				a.estado_cita_id,
				a.fecha_hora,
				EXISTS (
					SELECT 1 FROM app.ofertas_cupo AS o
					WHERE o.cita_id = a.cita_id AND o.estado_oferta_id = 2
				) AS fue_recuperada
			FROM app.agenda AS a
			INNER JOIN app.especialidades AS esp ON esp.especialidad_codigo = a.especialidad_codigo
			WHERE a.fecha_hora >= $1
			  AND a.fecha_hora < $2
			  AND ($3::INTEGER <= 0 OR a.centro_id = $3::INTEGER)
			  AND ($4::SMALLINT <= 0 OR a.especialidad_codigo = $4::SMALLINT)
		)
		SELECT
			especialidad_codigo,
			especialidad_nombre,
			COUNT(*)::INTEGER AS total_citas,
			COUNT(*) FILTER (WHERE (estado_cita_id = 5 AND (fecha_hora - $5::TIMESTAMPTZ) >= INTERVAL '60 minutes') OR fue_recuperada)::INTEGER AS liberados,
			COUNT(*) FILTER (WHERE fue_recuperada)::INTEGER AS recuperados,
			COUNT(*) FILTER (WHERE estado_cita_id = 6)::INTEGER AS no_asistio,
			COUNT(*) FILTER (WHERE estado_cita_id = 5 AND NOT fue_recuperada AND (fecha_hora - $5::TIMESTAMPTZ) < INTERVAL '60 minutes')::INTEGER AS cancelada_tardia,
			COUNT(*) FILTER (WHERE estado_cita_id = 5 AND NOT fue_recuperada AND (fecha_hora - $5::TIMESTAMPTZ) >= INTERVAL '60 minutes')::INTEGER AS sin_recuperar
		FROM citas_base
		GROUP BY especialidad_codigo, especialidad_nombre
		ORDER BY (COUNT(*) FILTER (WHERE estado_cita_id IN (5, 6))) DESC, especialidad_codigo ASC;`

	rowsEsp, err := s.Pool.Query(qCtx, espSQL, start, end, f.CentroID, f.EspecialidadCodigo, refTime)
	if err != nil {
		return DashboardResumenResult{}, fmt.Errorf("failed to compute specialty breakdown")
	}
	defer rowsEsp.Close()

	res.PorEspecialidad = make([]DashboardGrupoMetrics, 0)
	for rowsEsp.Next() {
		var code int16
		var name string
		var g DashboardGrupoMetrics
		if err := rowsEsp.Scan(
			&code, &name, &g.TotalCitas, &g.CuposLiberados, &g.CuposRecuperados,
			&g.NoAsistio, &g.CanceladaTardiaLt60, &g.CanceladaATiempoSinRecuperar,
		); err != nil {
			return DashboardResumenResult{}, fmt.Errorf("failed to scan specialty row")
		}
		g.Codigo = fmt.Sprintf("07-%03d", code)
		g.Nombre = formatNT231(code, name)
		res.PorEspecialidad = append(res.PorEspecialidad, g)
	}

	// Breakdown by center
	const centroSQL = `
		WITH citas_base AS (
			SELECT
				a.cita_id,
				a.centro_id,
				c.nombre AS centro_nombre,
				a.estado_cita_id,
				a.fecha_hora,
				EXISTS (
					SELECT 1 FROM app.ofertas_cupo AS o
					WHERE o.cita_id = a.cita_id AND o.estado_oferta_id = 2
				) AS fue_recuperada
			FROM app.agenda AS a
			INNER JOIN app.centros_salud AS c ON c.centro_id = a.centro_id
			WHERE a.fecha_hora >= $1
			  AND a.fecha_hora < $2
			  AND ($3::INTEGER <= 0 OR a.centro_id = $3::INTEGER)
			  AND ($4::SMALLINT <= 0 OR a.especialidad_codigo = $4::SMALLINT)
		)
		SELECT
			centro_id,
			centro_nombre,
			COUNT(*)::INTEGER AS total_citas,
			COUNT(*) FILTER (WHERE (estado_cita_id = 5 AND (fecha_hora - $5::TIMESTAMPTZ) >= INTERVAL '60 minutes') OR fue_recuperada)::INTEGER AS liberados,
			COUNT(*) FILTER (WHERE fue_recuperada)::INTEGER AS recuperados,
			COUNT(*) FILTER (WHERE estado_cita_id = 6)::INTEGER AS no_asistio,
			COUNT(*) FILTER (WHERE estado_cita_id = 5 AND NOT fue_recuperada AND (fecha_hora - $5::TIMESTAMPTZ) < INTERVAL '60 minutes')::INTEGER AS cancelada_tardia,
			COUNT(*) FILTER (WHERE estado_cita_id = 5 AND NOT fue_recuperada AND (fecha_hora - $5::TIMESTAMPTZ) >= INTERVAL '60 minutes')::INTEGER AS sin_recuperar
		FROM citas_base
		GROUP BY centro_id, centro_nombre
		ORDER BY centro_id ASC;`

	rowsCentro, err := s.Pool.Query(qCtx, centroSQL, start, end, f.CentroID, f.EspecialidadCodigo, refTime)
	if err != nil {
		return DashboardResumenResult{}, fmt.Errorf("failed to compute center breakdown")
	}
	defer rowsCentro.Close()

	res.PorCentro = make([]DashboardGrupoMetrics, 0)
	for rowsCentro.Next() {
		var cid int32
		var g DashboardGrupoMetrics
		if err := rowsCentro.Scan(
			&cid, &g.Nombre, &g.TotalCitas, &g.CuposLiberados, &g.CuposRecuperados,
			&g.NoAsistio, &g.CanceladaTardiaLt60, &g.CanceladaATiempoSinRecuperar,
		); err != nil {
			return DashboardResumenResult{}, fmt.Errorf("failed to scan center row")
		}
		g.Codigo = fmt.Sprintf("CEN-%02d", cid)
		res.PorCentro = append(res.PorCentro, g)
	}

	return res, nil
}

func (s *Store) ListDashboardOfertas(ctx context.Context, f DashboardFilter) ([]DashboardOfertaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	start := time.Date(f.Desde.Year(), f.Desde.Month(), f.Desde.Day(), 0, 0, 0, 0, timex.ChileTZ)
	end := time.Date(f.Hasta.Year(), f.Hasta.Month(), f.Hasta.Day(), 0, 0, 0, 0, timex.ChileTZ).AddDate(0, 0, 1)
	estado := strings.ToLower(strings.TrimSpace(f.EstadoOferta))
	q := strings.ToLower(strings.TrimSpace(f.Query))

	const sqlQuery = `
		SELECT
			o.oferta_id,
			o.fecha_hora,
			o.cita_id,
			a.cita_codigo,
			a.box,
			a.centro_id,
			c.nombre AS centro_nombre,
			a.especialidad_codigo,
			esp.nombre AS especialidad_nombre,
			o.paciente_id,
			p.numero_identificador,
			COALESCE(pr.nombre, '—') AS prioridad_nombre,
			eo.codigo AS estado_codigo,
			eo.nombre AS estado_nombre
		FROM app.ofertas_cupo AS o
		INNER JOIN app.agenda AS a ON a.cita_id = o.cita_id
		INNER JOIN app.centros_salud AS c ON c.centro_id = a.centro_id
		INNER JOIN app.especialidades AS esp ON esp.especialidad_codigo = a.especialidad_codigo
		INNER JOIN app.pacientes AS p ON p.paciente_id = o.paciente_id
		INNER JOIN app.estados_oferta AS eo ON eo.estado_oferta_id = o.estado_oferta_id
		LEFT JOIN LATERAL (
			SELECT le.prioridad_id
			FROM app.lista_espera AS le
			WHERE le.paciente_id = o.paciente_id
			  AND le.centro_id = a.centro_id
			  AND le.especialidad_codigo = a.especialidad_codigo
			ORDER BY le.prioridad_id ASC, le.fecha_ingreso ASC
			LIMIT 1
		) AS le_match ON TRUE
		LEFT JOIN app.prioridades_espera AS pr ON pr.prioridad_id = le_match.prioridad_id
		WHERE a.fecha_hora >= $1
		  AND a.fecha_hora < $2
		  AND ($3::INTEGER <= 0 OR a.centro_id = $3::INTEGER)
		  AND ($4::SMALLINT <= 0 OR a.especialidad_codigo = $4::SMALLINT)
		  AND ($5::TEXT = '' OR eo.codigo = $5::TEXT)
		  AND (
			$6::TEXT = ''
			OR lower(p.numero_identificador) LIKE '%' || $6::TEXT || '%'
			OR lower(a.cita_codigo) LIKE '%' || $6::TEXT || '%'
			OR lower(esp.nombre) LIKE '%' || $6::TEXT || '%'
		  )
		ORDER BY o.fecha_hora DESC, o.oferta_id DESC;`

	rows, err := s.Pool.Query(qCtx, sqlQuery, start, end, f.CentroID, f.EspecialidadCodigo, estado, q)
	if err != nil {
		return nil, fmt.Errorf("failed to list dashboard ofertas")
	}
	defer rows.Close()

	out := make([]DashboardOfertaItem, 0)
	for rows.Next() {
		var item DashboardOfertaItem
		var fh time.Time
		var espName string
		if err := rows.Scan(
			&item.OfertaID, &fh, &item.CitaID, &item.CitaCodigo, &item.Box,
			&item.CentroID, &item.CentroNombre, &item.EspecialidadCodigo, &espName,
			&item.PacienteID, &item.NumeroIdentificador, &item.PrioridadNombre,
			&item.EstadoCodigo, &item.EstadoNombre,
		); err != nil {
			return nil, fmt.Errorf("failed to scan dashboard oferta")
		}
		item.FechaHora = timex.NewChileDateTime(fh)
		item.EspecialidadNT231 = formatNT231(item.EspecialidadCodigo, espName)
		item.GestionadoPor = "—"
		out = append(out, item)
	}
	return out, nil
}

func (s *Store) ListDashboardRecordatoriosPriorizados(ctx context.Context, f DashboardFilter) ([]DashboardRecordatorioItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	endUTC := time.Date(f.FechaReferencia.Year(), f.FechaReferencia.Month(), f.FechaReferencia.Day(), 0, 0, 0, 0, time.UTC)
	startUTC := endUTC.AddDate(0, 0, -90)
	rangeStart := time.Date(f.Desde.Year(), f.Desde.Month(), f.Desde.Day(), 0, 0, 0, 0, timex.ChileTZ)
	rangeEnd := time.Date(f.Hasta.Year(), f.Hasta.Month(), f.Hasta.Day(), 0, 0, 0, 0, timex.ChileTZ).AddDate(0, 0, 1)

	const sqlQuery = `
		WITH riesgo AS (
			SELECT h.paciente_id, COUNT(*)::INTEGER AS total_no_asistio
			FROM app.historial_asistencia AS h
			WHERE h.estado_cita_id = 6
			  AND h.fecha >= $1::DATE
			  AND h.fecha <= $2::DATE
			GROUP BY h.paciente_id
			HAVING COUNT(*) >= 2
		)
		SELECT
			a.cita_id,
			a.cita_codigo,
			a.box,
			a.fecha_hora,
			a.centro_id,
			c.nombre AS centro_nombre,
			a.especialidad_codigo,
			esp.nombre AS especialidad_nombre,
			a.paciente_id,
			p.numero_identificador,
			ec.nombre AS estado_nombre,
			r.total_no_asistio
		FROM app.agenda AS a
		INNER JOIN riesgo AS r ON r.paciente_id = a.paciente_id
		INNER JOIN app.centros_salud AS c ON c.centro_id = a.centro_id
		INNER JOIN app.especialidades AS esp ON esp.especialidad_codigo = a.especialidad_codigo
		INNER JOIN app.pacientes AS p ON p.paciente_id = a.paciente_id
		INNER JOIN app.estados_cita AS ec ON ec.estado_cita_id = a.estado_cita_id
		WHERE a.estado_cita_id IN (1, 2)
		  AND a.fecha_hora >= $5
		  AND a.fecha_hora < $6
		  AND ($3::INTEGER <= 0 OR a.centro_id = $3::INTEGER)
		  AND ($4::SMALLINT <= 0 OR a.especialidad_codigo = $4::SMALLINT)
		ORDER BY a.fecha_hora ASC, r.total_no_asistio DESC, a.cita_id ASC;`

	rows, err := s.Pool.Query(qCtx, sqlQuery, startUTC, endUTC, f.CentroID, f.EspecialidadCodigo, rangeStart, rangeEnd)
	if err != nil {
		return nil, fmt.Errorf("failed to list recordatorios priorizados")
	}
	defer rows.Close()

	out := make([]DashboardRecordatorioItem, 0)
	for rows.Next() {
		var item DashboardRecordatorioItem
		var fh time.Time
		var espName string
		if err := rows.Scan(
			&item.CitaID, &item.CitaCodigo, &item.Box, &fh,
			&item.CentroID, &item.CentroNombre, &item.EspecialidadCodigo, &espName,
			&item.PacienteID, &item.NumeroIdentificador, &item.EstadoNombre,
			&item.InasistenciasUltimos90Dias,
		); err != nil {
			return nil, fmt.Errorf("failed to scan recordatorio row")
		}
		item.FechaHora = timex.NewChileDateTime(fh)
		item.EspecialidadNT231 = formatNT231(item.EspecialidadCodigo, espName)
		item.RiesgoInasistencia = true
		out = append(out, item)
	}
	return out, nil
}
