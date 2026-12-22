-- Catálogo oficial especialidades (solo lectura)
-- name: ListEspecialidades :many
SELECT
  especialidad_codigo,
  nombre
FROM app.especialidades
ORDER BY especialidad_codigo;

-- Búsqueda por código oficial ($1 = especialidad_codigo)
-- name: GetEspecialidadByCodigo :one
SELECT
  especialidad_codigo,
  nombre
FROM app.especialidades
WHERE especialidad_codigo = $1;
