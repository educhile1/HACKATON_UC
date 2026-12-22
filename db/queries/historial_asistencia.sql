-- Tabla app.historial_asistencia (solo lectura)
-- name: ListHistorialAsistencia :many
SELECT
  h.historial_id,
  h.paciente_id,
  p.numero_identificador,
  h.fecha,
  h.estado_cita_id,
  e.codigo AS estado_codigo,
  e.nombre AS estado_nombre
FROM app.historial_asistencia AS h
INNER JOIN app.pacientes AS p
  ON p.paciente_id = h.paciente_id
INNER JOIN app.estados_cita AS e
  ON e.estado_cita_id = h.estado_cita_id
ORDER BY h.fecha DESC, h.paciente_id ASC, h.historial_id ASC;

-- Búsqueda por historial_id ($1 = historial_id)
-- name: GetHistorialAsistenciaByID :one
SELECT
  h.historial_id,
  h.paciente_id,
  p.numero_identificador,
  h.fecha,
  h.estado_cita_id,
  e.codigo AS estado_codigo,
  e.nombre AS estado_nombre
FROM app.historial_asistencia AS h
INNER JOIN app.pacientes AS p
  ON p.paciente_id = h.paciente_id
INNER JOIN app.estados_cita AS e
  ON e.estado_cita_id = h.estado_cita_id
WHERE h.historial_id = $1;

-- Búsqueda por paciente_id ($1 = paciente_id)
-- name: ListHistorialAsistenciaByPaciente :many
SELECT
  h.historial_id,
  h.paciente_id,
  p.numero_identificador,
  h.fecha,
  h.estado_cita_id,
  e.codigo AS estado_codigo,
  e.nombre AS estado_nombre
FROM app.historial_asistencia AS h
INNER JOIN app.pacientes AS p
  ON p.paciente_id = h.paciente_id
INNER JOIN app.estados_cita AS e
  ON e.estado_cita_id = h.estado_cita_id
WHERE h.paciente_id = $1
ORDER BY h.fecha DESC, h.historial_id ASC;
