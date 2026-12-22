-- Catálogo oficial tipos_consulta (solo lectura, Norma Técnica N°231)
-- name: ListTiposConsulta :many
SELECT
  tipo_consulta_codigo,
  nombre
FROM app.tipos_consulta
ORDER BY tipo_consulta_codigo;

-- Búsqueda por código oficial ($1 = tipo_consulta_codigo)
-- name: GetTipoConsultaByCodigo :one
SELECT
  tipo_consulta_codigo,
  nombre
FROM app.tipos_consulta
WHERE tipo_consulta_codigo = $1;
