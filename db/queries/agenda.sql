-- Tabla app.agenda (solo lectura, ordenada cronológicamente)
-- name: ListAgenda :many
SELECT
  a.cita_id,
  a.cita_codigo,
  a.centro_id,
  c.nombre AS centro_nombre,
  a.fecha_hora,
  a.duracion_min,
  a.fecha_fin,
  a.profesional_id,
  pr.profesional_name,
  a.box,
  a.especialidad_codigo,
  esp.nombre AS especialidad_nombre,
  a.tipo_consulta_codigo,
  tc.nombre AS tipo_consulta_nombre,
  a.paciente_id,
  p.numero_identificador,
  a.estado_cita_id,
  ec.codigo AS estado_codigo,
  ec.nombre AS estado_nombre
FROM app.agenda AS a
INNER JOIN app.centros_salud AS c
  ON c.centro_id = a.centro_id
INNER JOIN app.profesionales AS pr
  ON pr.profesional_id = a.profesional_id
INNER JOIN app.especialidades AS esp
  ON esp.especialidad_codigo = a.especialidad_codigo
INNER JOIN app.tipos_consulta AS tc
  ON tc.tipo_consulta_codigo = a.tipo_consulta_codigo
INNER JOIN app.pacientes AS p
  ON p.paciente_id = a.paciente_id
INNER JOIN app.estados_cita AS ec
  ON ec.estado_cita_id = a.estado_cita_id
ORDER BY a.fecha_hora ASC, a.cita_id ASC;

-- Búsqueda por cita_id ($1 = cita_id)
-- name: GetAgendaByID :one
SELECT
  a.cita_id,
  a.cita_codigo,
  a.centro_id,
  c.nombre AS centro_nombre,
  a.fecha_hora,
  a.duracion_min,
  a.fecha_fin,
  a.profesional_id,
  pr.profesional_name,
  a.box,
  a.especialidad_codigo,
  esp.nombre AS especialidad_nombre,
  a.tipo_consulta_codigo,
  tc.nombre AS tipo_consulta_nombre,
  a.paciente_id,
  p.numero_identificador,
  a.estado_cita_id,
  ec.codigo AS estado_codigo,
  ec.nombre AS estado_nombre
FROM app.agenda AS a
INNER JOIN app.centros_salud AS c
  ON c.centro_id = a.centro_id
INNER JOIN app.profesionales AS pr
  ON pr.profesional_id = a.profesional_id
INNER JOIN app.especialidades AS esp
  ON esp.especialidad_codigo = a.especialidad_codigo
INNER JOIN app.tipos_consulta AS tc
  ON tc.tipo_consulta_codigo = a.tipo_consulta_codigo
INNER JOIN app.pacientes AS p
  ON p.paciente_id = a.paciente_id
INNER JOIN app.estados_cita AS ec
  ON ec.estado_cita_id = a.estado_cita_id
WHERE a.cita_id = $1;

-- Búsqueda combinada por centro_id ($1) y especialidad_codigo ($2)
-- name: ListAgendaByCentroAndEspecialidad :many
SELECT
  a.cita_id,
  a.cita_codigo,
  a.centro_id,
  c.nombre AS centro_nombre,
  a.fecha_hora,
  a.duracion_min,
  a.fecha_fin,
  a.profesional_id,
  pr.profesional_name,
  a.box,
  a.especialidad_codigo,
  esp.nombre AS especialidad_nombre,
  a.tipo_consulta_codigo,
  tc.nombre AS tipo_consulta_nombre,
  a.paciente_id,
  p.numero_identificador,
  a.estado_cita_id,
  ec.codigo AS estado_codigo,
  ec.nombre AS estado_nombre
FROM app.agenda AS a
INNER JOIN app.centros_salud AS c
  ON c.centro_id = a.centro_id
INNER JOIN app.profesionales AS pr
  ON pr.profesional_id = a.profesional_id
INNER JOIN app.especialidades AS esp
  ON esp.especialidad_codigo = a.especialidad_codigo
INNER JOIN app.tipos_consulta AS tc
  ON tc.tipo_consulta_codigo = a.tipo_consulta_codigo
INNER JOIN app.pacientes AS p
  ON p.paciente_id = a.paciente_id
INNER JOIN app.estados_cita AS ec
  ON ec.estado_cita_id = a.estado_cita_id
WHERE a.centro_id = $1
  AND a.especialidad_codigo = $2
ORDER BY a.fecha_hora ASC, a.cita_id ASC;

-- Búsqueda por paciente_id ($1 = paciente_id)
-- name: ListAgendaByPaciente :many
SELECT
  a.cita_id,
  a.cita_codigo,
  a.centro_id,
  c.nombre AS centro_nombre,
  a.fecha_hora,
  a.duracion_min,
  a.fecha_fin,
  a.profesional_id,
  pr.profesional_name,
  a.box,
  a.especialidad_codigo,
  esp.nombre AS especialidad_nombre,
  a.tipo_consulta_codigo,
  tc.nombre AS tipo_consulta_nombre,
  a.paciente_id,
  p.numero_identificador,
  a.estado_cita_id,
  ec.codigo AS estado_codigo,
  ec.nombre AS estado_nombre
FROM app.agenda AS a
INNER JOIN app.centros_salud AS c
  ON c.centro_id = a.centro_id
INNER JOIN app.profesionales AS pr
  ON pr.profesional_id = a.profesional_id
INNER JOIN app.especialidades AS esp
  ON esp.especialidad_codigo = a.especialidad_codigo
INNER JOIN app.tipos_consulta AS tc
  ON tc.tipo_consulta_codigo = a.tipo_consulta_codigo
INNER JOIN app.pacientes AS p
  ON p.paciente_id = a.paciente_id
INNER JOIN app.estados_cita AS ec
  ON ec.estado_cita_id = a.estado_cita_id
WHERE a.paciente_id = $1
ORDER BY a.fecha_hora ASC, a.cita_id ASC;

-- Agenda completa por día y centro, separada por box y ordenada por hora (ASC)
-- ($1 = centro_id, $2 = inicio del día TIMESTAMPTZ, $3 = inicio del día siguiente TIMESTAMPTZ)
-- name: ListAgendaByCentroAndDia :many
SELECT
  a.cita_id,
  a.cita_codigo,
  a.centro_id,
  c.nombre AS centro_nombre,
  a.fecha_hora,
  a.duracion_min,
  a.fecha_fin,
  a.profesional_id,
  pr.profesional_name,
  a.box,
  a.especialidad_codigo,
  esp.nombre AS especialidad_nombre,
  a.tipo_consulta_codigo,
  tc.nombre AS tipo_consulta_nombre,
  a.paciente_id,
  p.numero_identificador,
  a.estado_cita_id,
  ec.codigo AS estado_codigo,
  ec.nombre AS estado_nombre
FROM app.agenda AS a
INNER JOIN app.centros_salud AS c
  ON c.centro_id = a.centro_id
INNER JOIN app.profesionales AS pr
  ON pr.profesional_id = a.profesional_id
INNER JOIN app.especialidades AS esp
  ON esp.especialidad_codigo = a.especialidad_codigo
INNER JOIN app.tipos_consulta AS tc
  ON tc.tipo_consulta_codigo = a.tipo_consulta_codigo
INNER JOIN app.pacientes AS p
  ON p.paciente_id = a.paciente_id
INNER JOIN app.estados_cita AS ec
  ON ec.estado_cita_id = a.estado_cita_id
WHERE a.centro_id = $1
  AND a.fecha_hora >= $2
  AND a.fecha_hora < $3
ORDER BY a.box ASC, a.fecha_hora ASC, a.cita_id ASC;
