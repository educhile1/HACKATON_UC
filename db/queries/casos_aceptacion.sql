-- CA1: Candidatos en lista de espera para un (centro_id, especialidad_codigo),
-- ordenados por prioridad (Alta -> Media -> Baja) y fecha más antigua primero.
-- Si $3 > 0 (cita_id), excluye pacientes ya registrados en app.ofertas_cupo para esa cita.
-- name: ListCandidatosEspera :many
SELECT
  le.lista_espera_id,
  le.paciente_id,
  p.numero_identificador,
  le.centro_id,
  c.nombre AS centro_nombre,
  le.especialidad_codigo,
  e.nombre AS especialidad_nombre,
  le.prioridad_id,
  pr.nombre AS prioridad_nombre,
  le.fecha_ingreso
FROM app.lista_espera AS le
INNER JOIN app.pacientes AS p
  ON p.paciente_id = le.paciente_id
INNER JOIN app.centros_salud AS c
  ON c.centro_id = le.centro_id
INNER JOIN app.especialidades AS e
  ON e.especialidad_codigo = le.especialidad_codigo
INNER JOIN app.prioridades_espera AS pr
  ON pr.prioridad_id = le.prioridad_id
WHERE le.centro_id = $1
  AND le.especialidad_codigo = $2
  AND (
    $3::INTEGER <= 0
    OR (
      NOT EXISTS (
        SELECT 1
        FROM app.ofertas_cupo AS o
        WHERE o.cita_id = $3::INTEGER
          AND o.paciente_id = le.paciente_id
      )
      AND NOT EXISTS (
        SELECT 1
        FROM app.agenda AS target
        INNER JOIN app.agenda AS ac
          ON ac.paciente_id = le.paciente_id
         AND ac.cita_id <> target.cita_id
         AND ac.estado_cita_id <> 5
         AND tstzrange(ac.fecha_hora, ac.fecha_fin, '[)') && tstzrange(target.fecha_hora, target.fecha_fin, '[)')
        WHERE target.cita_id = $3::INTEGER
      )
    )
  )
ORDER BY le.prioridad_id ASC, le.fecha_ingreso ASC, le.lista_espera_id ASC;

-- CA5: Fechas de inasistencia (estado_cita_id = 6) de un paciente en una ventana de fechas.
-- name: ListInasistenciasPacienteEnVentana :many
SELECT h.fecha
FROM app.historial_asistencia AS h
WHERE h.paciente_id = $1
  AND h.estado_cita_id = 6
  AND h.fecha >= $2
  AND h.fecha <= $3
ORDER BY h.fecha ASC;

-- CA5: Conteo de inasistencias por paciente en una ventana de fechas (para enriquecer agenda diaria).
-- name: ListConteoInasistenciasEnVentana :many
SELECT
  h.paciente_id,
  COUNT(*)::INTEGER AS total_inasistencias
FROM app.historial_asistencia AS h
WHERE h.estado_cita_id = 6
  AND h.fecha >= $1
  AND h.fecha <= $2
GROUP BY h.paciente_id;
