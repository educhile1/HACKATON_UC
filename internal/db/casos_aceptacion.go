package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/educhile1/hackaton-uc-api/internal/db/sqlc"
	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// RiesgoInasistenciaResult summarizes a patient's no-show risk in a 90-day window.
type RiesgoInasistenciaResult struct {
	PacienteID                 int32
	NumeroIdentificador        string
	FechaReferencia            timex.ChileDate
	InasistenciasUltimos90Dias int32
	RiesgoInasistencia         bool
	FechasInasistencia         []timex.ChileDate
}

// ResponderOfertaResult summarizes the atomic CA2 transaction outcome.
type ResponderOfertaResult struct {
	CitaID             int32
	OfertaActual       OfertaCupoItem
	SiguienteOferta    *OfertaCupoItem
	TotalOfertasCita   int32
	CitaReasignada     bool
	NuevoPacienteCita  *int32
}

// ListCandidatosEspera returns ordered waitlist candidates for a center/specialty,
// optionally excluding patients already offered the given citaID.
func (s *Store) ListCandidatosEspera(ctx context.Context, centroID int32, especialidadCodigo int16, citaID int32) ([]ListaEsperaItem, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.Queries.ListCandidatosEspera(qCtx, sqlc.ListCandidatosEsperaParams{
		CentroID:           centroID,
		EspecialidadCodigo: especialidadCodigo,
		Column3:            citaID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list candidatos espera")
	}
	out := make([]ListaEsperaItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, ListaEsperaItem{
			ListaEsperaID:      r.ListaEsperaID,
			PacienteID:         r.PacienteID,
			NumeroIdentificador: r.NumeroIdentificador,
			CentroID:           r.CentroID,
			CentroNombre:       r.CentroNombre,
			EspecialidadCodigo: r.EspecialidadCodigo,
			EspecialidadNombre: r.EspecialidadNombre,
			PrioridadID:        r.PrioridadID,
			PrioridadNombre:    r.PrioridadNombre,
			FechaIngreso:       timex.NewChileDate(r.FechaIngreso.Time),
		})
	}
	return out, nil
}

// GetRiesgoInasistenciaPaciente computes CA5 no-show risk (>= 2 no_asistio in [fecha-90d, fecha]).
func (s *Store) GetRiesgoInasistenciaPaciente(ctx context.Context, pacienteID int32, fechaRef time.Time) (RiesgoInasistenciaResult, error) {
	if s == nil || s.Pool == nil {
		return RiesgoInasistenciaResult{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	pac, err := s.Queries.GetPacienteByID(qCtx, pacienteID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RiesgoInasistenciaResult{}, ErrNotFound
		}
		return RiesgoInasistenciaResult{}, fmt.Errorf("failed to get paciente")
	}

	endUTC := time.Date(fechaRef.Year(), fechaRef.Month(), fechaRef.Day(), 0, 0, 0, 0, time.UTC)
	startUTC := endUTC.AddDate(0, 0, -90)

	fechas, err := s.Queries.ListInasistenciasPacienteEnVentana(qCtx, sqlc.ListInasistenciasPacienteEnVentanaParams{
		PacienteID: pacienteID,
		Fecha:      pgtype.Date{Time: startUTC, Valid: true},
		Fecha_2:    pgtype.Date{Time: endUTC, Valid: true},
	})
	if err != nil {
		return RiesgoInasistenciaResult{}, fmt.Errorf("failed to list inasistencias")
	}

	outFechas := make([]timex.ChileDate, 0, len(fechas))
	for _, f := range fechas {
		outFechas = append(outFechas, timex.NewChileDate(f.Time))
	}
	count := int32(len(outFechas))
	return RiesgoInasistenciaResult{
		PacienteID:                 pac.PacienteID,
		NumeroIdentificador:        pac.NumeroIdentificador,
		FechaReferencia:            timex.NewChileDate(endUTC),
		InasistenciasUltimos90Dias: count,
		RiesgoInasistencia:         count >= 2,
		FechasInasistencia:         outFechas,
	}, nil
}

// GetConteoInasistenciasEnVentana returns a map[paciente_id]no_show_count for [fechaRef-90d, fechaRef].
func (s *Store) GetConteoInasistenciasEnVentana(ctx context.Context, fechaRef time.Time) (map[int32]int32, error) {
	if s == nil || s.Pool == nil {
		return nil, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	endUTC := time.Date(fechaRef.Year(), fechaRef.Month(), fechaRef.Day(), 0, 0, 0, 0, time.UTC)
	startUTC := endUTC.AddDate(0, 0, -90)

	rows, err := s.Queries.ListConteoInasistenciasEnVentana(qCtx, sqlc.ListConteoInasistenciasEnVentanaParams{
		Fecha:   pgtype.Date{Time: startUTC, Valid: true},
		Fecha_2: pgtype.Date{Time: endUTC, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to count inasistencias")
	}
	res := make(map[int32]int32, len(rows))
	for _, r := range rows {
		res[r.PacienteID] = r.TotalInasistencias
	}
	return res, nil
}

// ResponderOfertaCupo executes the CA2 atomic workflow:
// - Inserts or updates the current offer for (citaID, pacienteID) to the given state (2=aceptada, 3=rechazada, 4=sin_respuesta)
// - If aceptada (2): keeps the same cita_id and updates app.agenda.paciente_id and estado_cita_id=2 (confirmada)
// - If rechazada (3) or sin_respuesta (4): picks the next candidate from app.lista_espera and inserts a new pendiente (1) offer
// - Uses explicit fechaHora when provided; otherwise defaults to app.fn_fecha_referencia()
func (s *Store) ResponderOfertaCupo(ctx context.Context, citaID, pacienteID int32, estadoOfertaID int16, fechaHora *time.Time) (ResponderOfertaResult, error) {
	if s == nil || s.Pool == nil {
		return ResponderOfertaResult{}, fmt.Errorf("database pool not initialized")
	}
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := s.Pool.Begin(qCtx)
	if err != nil {
		return ResponderOfertaResult{}, fmt.Errorf("failed to begin tx")
	}
	defer func() { _ = tx.Rollback(qCtx) }()

	// 1. Read appointment center, specialty & slot window (lock row to prevent concurrent offers)
	var centroID int32
	var espCodigo int16
	var slotStart, slotEnd time.Time
	err = tx.QueryRow(qCtx,
		`SELECT centro_id, especialidad_codigo, fecha_hora, fecha_fin FROM app.agenda WHERE cita_id = $1 FOR UPDATE`,
		citaID,
	).Scan(&centroID, &espCodigo, &slotStart, &slotEnd)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ResponderOfertaResult{}, ErrNotFound
		}
		return ResponderOfertaResult{}, fmt.Errorf("failed to load cita")
	}

	// 2. Determine timestamp (explicit if provided for standalone tests, else app.fn_fecha_referencia())
	var ts time.Time
	if fechaHora != nil {
		ts = fechaHora.In(timex.ChileTZ)
	} else {
		if err := tx.QueryRow(qCtx, `SELECT app.fn_fecha_referencia()`).Scan(&ts); err != nil {
			return ResponderOfertaResult{}, fmt.Errorf("failed to read reference time")
		}
	}

	// 3. Close existing pending offer for (citaID, pacienteID), or insert directly if none exists
	var ofertaActualID int32
	err = tx.QueryRow(qCtx,
		`UPDATE app.ofertas_cupo
		 SET estado_oferta_id = $3, fecha_hora = $4
		 WHERE cita_id = $1 AND paciente_id = $2 AND estado_oferta_id = 1
		 RETURNING oferta_id`,
		citaID, pacienteID, estadoOfertaID, ts,
	).Scan(&ofertaActualID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(qCtx,
			`INSERT INTO app.ofertas_cupo (cita_id, paciente_id, estado_oferta_id, fecha_hora)
			 VALUES ($1, $2, $3, $4)
			 RETURNING oferta_id`,
			citaID, pacienteID, estadoOfertaID, ts,
		).Scan(&ofertaActualID)
	}
	if err != nil {
		return ResponderOfertaResult{}, fmt.Errorf("failed to record offer response")
	}

	res := ResponderOfertaResult{CitaID: citaID}

	// 4. Branch on response
	if estadoOfertaID == 2 {
		// Aceptada: keep same cita_id, update patient and state to confirmada (2)
		if _, err := tx.Exec(qCtx, `SET LOCAL app.reasignando_cupo = 'on'`); err != nil {
			return ResponderOfertaResult{}, fmt.Errorf("failed to set reassignment context")
		}
		if _, err := tx.Exec(qCtx,
			`UPDATE app.agenda SET paciente_id = $2, estado_cita_id = 2 WHERE cita_id = $1`,
			citaID, pacienteID,
		); err != nil {
			return ResponderOfertaResult{}, fmt.Errorf("failed to reassign cita")
		}
		res.CitaReasignada = true
		pCopy := pacienteID
		res.NuevoPacienteCita = &pCopy
	} else if estadoOfertaID == 3 || estadoOfertaID == 4 {
		// Rechazada or sin_respuesta: advance to next candidate in app.lista_espera
		// applying R3 (priority/oldest) and R4 (same center/specialty + no overlapping appointment)
		var nextPacID int32
		err = tx.QueryRow(qCtx,
			`SELECT le.paciente_id
			 FROM app.lista_espera AS le
			 WHERE le.centro_id = $1
			   AND le.especialidad_codigo = $2
			   AND NOT EXISTS (
			     SELECT 1 FROM app.ofertas_cupo AS o
			     WHERE o.cita_id = $3 AND o.paciente_id = le.paciente_id
			   )
			   AND NOT EXISTS (
			     SELECT 1 FROM app.agenda AS ac
			     WHERE ac.paciente_id = le.paciente_id
			       AND ac.cita_id <> $3
			       AND ac.estado_cita_id <> 5
			       AND tstzrange(ac.fecha_hora, ac.fecha_fin, '[)') && tstzrange($4::TIMESTAMPTZ, $5::TIMESTAMPTZ, '[)')
			   )
			 ORDER BY le.prioridad_id ASC, le.fecha_ingreso ASC, le.lista_espera_id ASC
			 LIMIT 1`,
			centroID, espCodigo, citaID, slotStart, slotEnd,
		).Scan(&nextPacID)
		if err == nil {
			var nextOfertaID int32
			if err := tx.QueryRow(qCtx,
				`INSERT INTO app.ofertas_cupo (cita_id, paciente_id, estado_oferta_id, fecha_hora)
				 VALUES ($1, $2, 1, $3)
				 RETURNING oferta_id`,
				citaID, nextPacID, ts,
			).Scan(&nextOfertaID); err != nil {
				return ResponderOfertaResult{}, fmt.Errorf("failed to create next offer")
			}
			nextItem, err := loadOfertaByIDTx(qCtx, tx, nextOfertaID)
			if err != nil {
				return ResponderOfertaResult{}, err
			}
			res.SiguienteOferta = &nextItem
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return ResponderOfertaResult{}, fmt.Errorf("failed to find next candidate")
		}
	}

	actualItem, err := loadOfertaByIDTx(qCtx, tx, ofertaActualID)
	if err != nil {
		return ResponderOfertaResult{}, err
	}
	res.OfertaActual = actualItem

	if err := tx.QueryRow(qCtx,
		`SELECT COUNT(*)::INTEGER FROM app.ofertas_cupo WHERE cita_id = $1`,
		citaID,
	).Scan(&res.TotalOfertasCita); err != nil {
		return ResponderOfertaResult{}, fmt.Errorf("failed to count ofertas for cita")
	}

	if err := tx.Commit(qCtx); err != nil {
		return ResponderOfertaResult{}, fmt.Errorf("failed to commit tx")
	}
	return res, nil
}

func loadOfertaByIDTx(ctx context.Context, tx pgx.Tx, ofertaID int32) (OfertaCupoItem, error) {
	var item OfertaCupoItem
	var fh time.Time
	err := tx.QueryRow(ctx,
		`SELECT o.oferta_id, o.cita_id, a.cita_codigo, o.paciente_id, p.numero_identificador,
		        o.estado_oferta_id, eo.codigo, eo.nombre, eo.es_final, o.fecha_hora
		 FROM app.ofertas_cupo AS o
		 INNER JOIN app.agenda AS a ON a.cita_id = o.cita_id
		 INNER JOIN app.pacientes AS p ON p.paciente_id = o.paciente_id
		 INNER JOIN app.estados_oferta AS eo ON eo.estado_oferta_id = o.estado_oferta_id
		 WHERE o.oferta_id = $1`,
		ofertaID,
	).Scan(
		&item.OfertaID, &item.CitaID, &item.CitaCodigo, &item.PacienteID, &item.NumeroIdentificador,
		&item.EstadoOfertaID, &item.EstadoCodigo, &item.EstadoNombre, &item.EsFinal, &fh,
	)
	if err != nil {
		return OfertaCupoItem{}, fmt.Errorf("failed to load oferta")
	}
	item.FechaHora = timex.NewChileDateTime(fh)
	return item, nil
}
