-- Catálogo app.estados_oferta (solo lectura)
-- name: ListEstadosOferta :many
SELECT estado_oferta_id, codigo, nombre, es_final
FROM app.estados_oferta
ORDER BY estado_oferta_id ASC;

-- name: GetEstadoOfertaByID :one
SELECT estado_oferta_id, codigo, nombre, es_final
FROM app.estados_oferta
WHERE estado_oferta_id = $1;

-- Historial inmutable app.ofertas_cupo (solo lectura)
-- name: ListOfertasCupo :many
SELECT
  o.oferta_id,
  o.cita_id,
  a.cita_codigo,
  o.paciente_id,
  p.numero_identificador,
  o.estado_oferta_id,
  eo.codigo AS estado_codigo,
  eo.nombre AS estado_nombre,
  eo.es_final,
  o.fecha_hora
FROM app.ofertas_cupo AS o
INNER JOIN app.agenda AS a
  ON a.cita_id = o.cita_id
INNER JOIN app.pacientes AS p
  ON p.paciente_id = o.paciente_id
INNER JOIN app.estados_oferta AS eo
  ON eo.estado_oferta_id = o.estado_oferta_id
ORDER BY o.cita_id ASC, o.oferta_id ASC;

-- name: GetOfertaCupoByID :one
SELECT
  o.oferta_id,
  o.cita_id,
  a.cita_codigo,
  o.paciente_id,
  p.numero_identificador,
  o.estado_oferta_id,
  eo.codigo AS estado_codigo,
  eo.nombre AS estado_nombre,
  eo.es_final,
  o.fecha_hora
FROM app.ofertas_cupo AS o
INNER JOIN app.agenda AS a
  ON a.cita_id = o.cita_id
INNER JOIN app.pacientes AS p
  ON p.paciente_id = o.paciente_id
INNER JOIN app.estados_oferta AS eo
  ON eo.estado_oferta_id = o.estado_oferta_id
WHERE o.oferta_id = $1;

-- name: ListOfertasCupoByCita :many
SELECT
  o.oferta_id,
  o.cita_id,
  a.cita_codigo,
  o.paciente_id,
  p.numero_identificador,
  o.estado_oferta_id,
  eo.codigo AS estado_codigo,
  eo.nombre AS estado_nombre,
  eo.es_final,
  o.fecha_hora
FROM app.ofertas_cupo AS o
INNER JOIN app.agenda AS a
  ON a.cita_id = o.cita_id
INNER JOIN app.pacientes AS p
  ON p.paciente_id = o.paciente_id
INNER JOIN app.estados_oferta AS eo
  ON eo.estado_oferta_id = o.estado_oferta_id
WHERE o.cita_id = $1
ORDER BY o.oferta_id ASC;
