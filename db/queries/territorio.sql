-- Paso 1: Regiones que tienen al menos un centro de salud
-- name: ListRegionesConCentros :many
SELECT
  region_codigo,
  region_nombre
FROM app.v_regiones_con_centros
ORDER BY region_nombre;

-- Paso 2: Comunas con centros filtradas por región elegida ($1 = region_codigo)
-- name: ListComunasConCentrosByRegion :many
SELECT
  comuna_codigo,
  comuna_nombre,
  region_codigo,
  region_nombre
FROM app.v_comunas_con_centros
WHERE region_codigo = $1
ORDER BY comuna_nombre;

-- Paso 3: Centros de salud de la comuna elegida ($1 = comuna_codigo)
-- name: ListCentrosSaludByComuna :many
SELECT
  centro_id,
  nombre AS centro_nombre,
  codigo_deis,
  comuna_codigo
FROM app.centros_salud
WHERE comuna_codigo = $1
ORDER BY nombre, codigo_deis;
