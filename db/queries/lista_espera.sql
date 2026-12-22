-- Tabla app.lista_espera (solo lectura, ordenada por cola clínica)
-- name: ListListaEspera :many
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
ORDER BY le.prioridad_id ASC, le.fecha_ingreso ASC, le.lista_espera_id ASC;

-- Búsqueda por lista_espera_id ($1 = lista_espera_id)
-- name: GetListaEsperaByID :one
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
WHERE le.lista_espera_id = $1;

-- Búsqueda combinada por centro_id ($1) y especialidad_codigo ($2)
-- name: ListListaEsperaByCentroAndEspecialidad :many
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
ORDER BY le.prioridad_id, le.fecha_ingreso, le.lista_espera_id;
