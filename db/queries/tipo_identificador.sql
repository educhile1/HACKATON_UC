-- Catálogo oficial tipo_identificador (solo lectura)
-- name: ListTiposIdentificador :many
SELECT
  codigo,
  valor
FROM app.tipo_identificador
ORDER BY codigo;

-- Búsqueda por código oficial ($1 = codigo)
-- name: GetTipoIdentificadorByCodigo :one
SELECT
  codigo,
  valor
FROM app.tipo_identificador
WHERE codigo = $1;
