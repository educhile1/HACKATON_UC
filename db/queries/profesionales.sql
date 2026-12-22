-- Catálogo app.profesionales (solo lectura)
-- name: ListProfesionales :many
SELECT
  p.profesional_id,
  p.profesional_name,
  p.centro_id,
  p.especialidad_codigo,
  e.nombre AS especialidad_nombre
FROM app.profesionales AS p
INNER JOIN app.especialidades AS e
  ON e.especialidad_codigo = p.especialidad_codigo
ORDER BY p.profesional_id;

-- Búsqueda por profesional_id ($1 = profesional_id)
-- name: GetProfesionalByID :one
SELECT
  p.profesional_id,
  p.profesional_name,
  p.centro_id,
  p.especialidad_codigo,
  e.nombre AS especialidad_nombre
FROM app.profesionales AS p
INNER JOIN app.especialidades AS e
  ON e.especialidad_codigo = p.especialidad_codigo
WHERE p.profesional_id = $1;

-- Búsqueda por especialidad_codigo ($1 = especialidad_codigo)
-- name: ListProfesionalesByEspecialidad :many
SELECT
  p.profesional_id,
  p.profesional_name,
  p.centro_id,
  p.especialidad_codigo,
  e.nombre AS especialidad_nombre
FROM app.profesionales AS p
INNER JOIN app.especialidades AS e
  ON e.especialidad_codigo = p.especialidad_codigo
WHERE p.especialidad_codigo = $1
ORDER BY p.profesional_name, p.profesional_id;

-- Búsqueda combinada por centro_id ($1) y especialidad_codigo ($2)
-- name: ListProfesionalesByCentroAndEspecialidad :many
SELECT
  p.profesional_id,
  p.profesional_name,
  p.centro_id,
  p.especialidad_codigo,
  e.nombre AS especialidad_nombre
FROM app.profesionales AS p
INNER JOIN app.especialidades AS e
  ON e.especialidad_codigo = p.especialidad_codigo
WHERE p.centro_id = $1
  AND p.especialidad_codigo = $2
ORDER BY p.profesional_name, p.profesional_id;
