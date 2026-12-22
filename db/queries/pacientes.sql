-- Tabla app.pacientes (solo lectura)
-- name: ListPacientes :many
SELECT
  p.paciente_id,
  p.numero_identificador,
  p.tipo_identificador_codigo,
  t.valor AS tipo_identificador_valor
FROM app.pacientes AS p
INNER JOIN app.tipo_identificador AS t
  ON t.codigo = p.tipo_identificador_codigo
ORDER BY p.paciente_id;

-- Búsqueda por paciente_id ($1 = paciente_id)
-- name: GetPacienteByID :one
SELECT
  p.paciente_id,
  p.numero_identificador,
  p.tipo_identificador_codigo,
  t.valor AS tipo_identificador_valor
FROM app.pacientes AS p
INNER JOIN app.tipo_identificador AS t
  ON t.codigo = p.tipo_identificador_codigo
WHERE p.paciente_id = $1;
