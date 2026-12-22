-- Catálogo unificado estados_cita (solo lectura)
-- name: ListEstadosCita :many
SELECT
  estado_cita_id,
  codigo,
  nombre,
  es_final
FROM app.estados_cita
ORDER BY estado_cita_id;

-- Búsqueda por estado_cita_id ($1 = estado_cita_id)
-- name: GetEstadoCitaByID :one
SELECT
  estado_cita_id,
  codigo,
  nombre,
  es_final
FROM app.estados_cita
WHERE estado_cita_id = $1;
