-- Catálogo prioridades_espera (solo lectura)
-- name: ListPrioridadesEspera :many
SELECT
  prioridad_id,
  codigo,
  nombre
FROM app.prioridades_espera
ORDER BY prioridad_id;

-- Búsqueda por prioridad_id ($1 = prioridad_id)
-- name: GetPrioridadEsperaByID :one
SELECT
  prioridad_id,
  codigo,
  nombre
FROM app.prioridades_espera
WHERE prioridad_id = $1;
