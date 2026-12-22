-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00011: centros_salud.centro_id a INTEGER + profesionales.centro_id
-- =============================================================================
-- Convierte en caliente (sin DROP TABLE ni TRUNCATE, preservando todos los datos):
--   - app.centros_salud.centro_id: TEXT ('CEN-01','CEN-02') -> INTEGER (1, 2)
-- Agrega app.profesionales.centro_id INTEGER NOT NULL DEFAULT 1 con FK hacia
-- app.centros_salud(centro_id) e índice compuesto (centro_id, especialidad_codigo, profesional_name).
-- =============================================================================

-- 1. Quitar vistas e índice cubriente dependientes temporalmente
DROP VIEW IF EXISTS app.v_comunas_con_centros;
DROP VIEW IF EXISTS app.v_regiones_con_centros;
DROP INDEX IF EXISTS app.ix_centros_salud_comuna_nombre_deis;

-- 2. Convertir centro_id de 'CEN-01'/'CEN-02' a 1/2 (INTEGER)
ALTER TABLE app.centros_salud
  ALTER COLUMN centro_id TYPE INTEGER
  USING NULLIF(regexp_replace(centro_id, '[^0-9]', '', 'g'), '')::integer;

ALTER TABLE app.centros_salud
  ADD CONSTRAINT chk_centros_salud_id_positivo CHECK (centro_id > 0);

-- 3. Recrear índice cubriente y vistas
CREATE INDEX IF NOT EXISTS ix_centros_salud_comuna_nombre_deis
  ON app.centros_salud (comuna_codigo, nombre, codigo_deis)
  INCLUDE (centro_id);

CREATE OR REPLACE VIEW app.v_regiones_con_centros AS
SELECT
  r.region_codigo,
  r.nombre AS region_nombre
FROM app.regiones AS r
WHERE EXISTS (
  SELECT 1
  FROM app.comunas AS c
  INNER JOIN app.centros_salud AS cs
    ON cs.comuna_codigo = c.comuna_codigo
  WHERE c.region_codigo = r.region_codigo
);

CREATE OR REPLACE VIEW app.v_comunas_con_centros AS
SELECT
  c.comuna_codigo,
  c.nombre AS comuna_nombre,
  r.region_codigo,
  r.nombre AS region_nombre
FROM app.comunas AS c
INNER JOIN app.regiones AS r
  ON r.region_codigo = c.region_codigo
WHERE EXISTS (
  SELECT 1
  FROM app.centros_salud AS cs
  WHERE cs.comuna_codigo = c.comuna_codigo
);

-- 4. Agregar centro_id = 1 a app.profesionales con FK e índice compuesto
ALTER TABLE app.profesionales
  ADD COLUMN IF NOT EXISTS centro_id INTEGER NOT NULL DEFAULT 1;

UPDATE app.profesionales SET centro_id = 1 WHERE centro_id IS NULL OR centro_id <> 1;

ALTER TABLE app.profesionales
  ADD CONSTRAINT fk_profesionales_centro
    FOREIGN KEY (centro_id)
    REFERENCES app.centros_salud (centro_id);

CREATE INDEX IF NOT EXISTS ix_profesionales_centro_especialidad
  ON app.profesionales (centro_id, especialidad_codigo, profesional_name);

-- 5. Reaplicar permisos seguros: solo SELECT para app_runtime
DO $$
BEGIN
  REVOKE ALL ON TABLE
    app.centros_salud,
    app.v_regiones_con_centros,
    app.v_comunas_con_centros,
    app.profesionales
  FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE
      app.centros_salud,
      app.v_regiones_con_centros,
      app.v_comunas_con_centros,
      app.profesionales
    FROM app_runtime;
    GRANT SELECT ON TABLE
      app.centros_salud,
      app.v_regiones_con_centros,
      app.v_comunas_con_centros,
      app.profesionales
    TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS app.ix_profesionales_centro_especialidad;
ALTER TABLE app.profesionales DROP CONSTRAINT IF EXISTS fk_profesionales_centro;
ALTER TABLE app.profesionales DROP COLUMN IF EXISTS centro_id;

DROP VIEW IF EXISTS app.v_comunas_con_centros;
DROP VIEW IF EXISTS app.v_regiones_con_centros;
DROP INDEX IF EXISTS app.ix_centros_salud_comuna_nombre_deis;
ALTER TABLE app.centros_salud DROP CONSTRAINT IF EXISTS chk_centros_salud_id_positivo;

ALTER TABLE app.centros_salud
  ALTER COLUMN centro_id TYPE TEXT
  USING 'CEN-' || LPAD(centro_id::text, 2, '0');

CREATE INDEX IF NOT EXISTS ix_centros_salud_comuna_nombre_deis
  ON app.centros_salud (comuna_codigo, nombre, codigo_deis)
  INCLUDE (centro_id);

CREATE OR REPLACE VIEW app.v_regiones_con_centros AS
SELECT
  r.region_codigo,
  r.nombre AS region_nombre
FROM app.regiones AS r
WHERE EXISTS (
  SELECT 1
  FROM app.comunas AS c
  INNER JOIN app.centros_salud AS cs
    ON cs.comuna_codigo = c.comuna_codigo
  WHERE c.region_codigo = r.region_codigo
);

CREATE OR REPLACE VIEW app.v_comunas_con_centros AS
SELECT
  c.comuna_codigo,
  c.nombre AS comuna_nombre,
  r.region_codigo,
  r.nombre AS region_nombre
FROM app.comunas AS c
INNER JOIN app.regiones AS r
  ON r.region_codigo = c.region_codigo
WHERE EXISTS (
  SELECT 1
  FROM app.centros_salud AS cs
  WHERE cs.comuna_codigo = c.comuna_codigo
);

DO $$
BEGIN
  REVOKE ALL ON TABLE
    app.centros_salud,
    app.v_regiones_con_centros,
    app.v_comunas_con_centros,
    app.profesionales
  FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE
      app.centros_salud,
      app.v_regiones_con_centros,
      app.v_comunas_con_centros,
      app.profesionales
    FROM app_runtime;
    GRANT SELECT ON TABLE
      app.centros_salud,
      app.v_regiones_con_centros,
      app.v_comunas_con_centros,
      app.profesionales
    TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd
