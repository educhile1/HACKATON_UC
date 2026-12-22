-- Validación de consistencia de carga staging (stg_centros vs app.comunas).
-- Asume claves territoriales enteras (region_codigo SMALLINT, comuna_codigo INTEGER).
SELECT
  s.centro_id,
  s.codigo_deis,
  s.nombre AS centro_nombre,
  s.comuna_codigo,
  s.region_codigo AS region_codigo_staging,
  c.region_codigo AS region_codigo_oficial,
  CASE
    WHEN s.comuna_codigo IS NULL OR s.comuna_codigo <= 0
      OR s.region_codigo IS NULL OR s.region_codigo <= 0
      THEN 'CODIGO_TERRITORIAL_INVALIDO_O_NULO'
    WHEN c.comuna_codigo IS NULL
      THEN 'COMUNA_INEXISTENTE_EN_APP_COMUNAS'
    WHEN c.region_codigo <> s.region_codigo
      THEN 'REGION_NO_CORRESPONDE_A_COMUNA'
  END AS motivo_inconsistencia
FROM stg_centros AS s
LEFT JOIN app.comunas AS c
  ON c.comuna_codigo = s.comuna_codigo
WHERE s.comuna_codigo IS NULL
   OR s.comuna_codigo <= 0
   OR s.region_codigo IS NULL
   OR s.region_codigo <= 0
   OR c.comuna_codigo IS NULL
   OR c.region_codigo <> s.region_codigo
ORDER BY motivo_inconsistencia, s.comuna_codigo, s.codigo_deis;
