-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00004: Optimización de claves territoriales a enteros nativos
-- =============================================================================
-- Convierte en caliente (sin DROP TABLE ni TRUNCATE, preservando todos los datos):
--   - region_codigo: TEXT -> SMALLINT (2 bytes, > 0)
--   - comuna_codigo: TEXT -> INTEGER  (4 bytes, > 0)
-- Reemplaza índices simples por índices compuestos cubrientes (INCLUDE) para
-- soportar FKs, EXISTS y ordenamiento sin Sort en memoria al crecer el volumen.
-- =============================================================================

-- 1. Eliminar vistas dependientes temporalmente
DROP VIEW IF EXISTS app.v_comunas_con_centros;
DROP VIEW IF EXISTS app.v_regiones_con_centros;

-- 2. Eliminar FKs temporalmente para cambiar el tipo de las columnas referenciadas
ALTER TABLE app.centros_salud DROP CONSTRAINT IF EXISTS fk_centros_salud_comuna;
ALTER TABLE app.comunas DROP CONSTRAINT IF EXISTS fk_comunas_region;

-- 3. Convertir tipos en caliente preservando datos existentes
ALTER TABLE app.regiones
  ALTER COLUMN region_codigo TYPE SMALLINT USING BTRIM(region_codigo)::smallint;

ALTER TABLE app.comunas
  ALTER COLUMN region_codigo TYPE SMALLINT USING BTRIM(region_codigo)::smallint;

ALTER TABLE app.comunas
  ALTER COLUMN comuna_codigo TYPE INTEGER USING BTRIM(comuna_codigo)::integer;

ALTER TABLE app.centros_salud
  ALTER COLUMN comuna_codigo TYPE INTEGER USING BTRIM(comuna_codigo)::integer;

-- 4. Restricciones de dominio (> 0) y claves foráneas
ALTER TABLE app.regiones
  ADD CONSTRAINT ck_regiones_codigo_pos CHECK (region_codigo > 0);

ALTER TABLE app.comunas
  ADD CONSTRAINT ck_comunas_codigo_pos CHECK (comuna_codigo > 0);

ALTER TABLE app.comunas
  ADD CONSTRAINT fk_comunas_region
    FOREIGN KEY (region_codigo)
    REFERENCES app.regiones (region_codigo);

ALTER TABLE app.centros_salud
  ADD CONSTRAINT fk_centros_salud_comuna
    FOREIGN KEY (comuna_codigo)
    REFERENCES app.comunas (comuna_codigo);

-- 5. Reemplazar índices FK simples por índices compuestos cubrientes (INCLUDE)
DROP INDEX IF EXISTS app.ix_comunas_region_codigo;
DROP INDEX IF EXISTS app.ix_centros_salud_comuna_codigo;

CREATE INDEX IF NOT EXISTS ix_comunas_region_nombre
  ON app.comunas (region_codigo, nombre)
  INCLUDE (comuna_codigo);

CREATE INDEX IF NOT EXISTS ix_centros_salud_comuna_nombre_deis
  ON app.centros_salud (comuna_codigo, nombre, codigo_deis)
  INCLUDE (centro_id);

-- 6. Recrear vistas del selector en cascada (WHERE EXISTS, sin ORDER BY interno)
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

-- 7. Reaplicar permisos seguros: solo SELECT para app_runtime
DO $$
BEGIN
  REVOKE ALL ON TABLE
    app.regiones,
    app.comunas,
    app.centros_salud,
    app.v_regiones_con_centros,
    app.v_comunas_con_centros
  FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE
      app.regiones,
      app.comunas,
      app.centros_salud,
      app.v_regiones_con_centros,
      app.v_comunas_con_centros
    FROM app_runtime;
    GRANT SELECT ON TABLE
      app.regiones,
      app.comunas,
      app.centros_salud,
      app.v_regiones_con_centros,
      app.v_comunas_con_centros
    TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP VIEW IF EXISTS app.v_comunas_con_centros;
DROP VIEW IF EXISTS app.v_regiones_con_centros;

DROP INDEX IF EXISTS app.ix_centros_salud_comuna_nombre_deis;
DROP INDEX IF EXISTS app.ix_comunas_region_nombre;

ALTER TABLE app.centros_salud DROP CONSTRAINT IF EXISTS fk_centros_salud_comuna;
ALTER TABLE app.comunas DROP CONSTRAINT IF EXISTS fk_comunas_region;
ALTER TABLE app.comunas DROP CONSTRAINT IF EXISTS ck_comunas_codigo_pos;
ALTER TABLE app.regiones DROP CONSTRAINT IF EXISTS ck_regiones_codigo_pos;

ALTER TABLE app.centros_salud ALTER COLUMN comuna_codigo TYPE TEXT USING comuna_codigo::text;
ALTER TABLE app.comunas ALTER COLUMN comuna_codigo TYPE TEXT USING comuna_codigo::text;
ALTER TABLE app.comunas ALTER COLUMN region_codigo TYPE TEXT USING region_codigo::text;
ALTER TABLE app.regiones ALTER COLUMN region_codigo TYPE TEXT USING region_codigo::text;

ALTER TABLE app.comunas
  ADD CONSTRAINT fk_comunas_region
    FOREIGN KEY (region_codigo)
    REFERENCES app.regiones (region_codigo);

ALTER TABLE app.centros_salud
  ADD CONSTRAINT fk_centros_salud_comuna
    FOREIGN KEY (comuna_codigo)
    REFERENCES app.comunas (comuna_codigo);

CREATE INDEX IF NOT EXISTS ix_comunas_region_codigo
  ON app.comunas (region_codigo);

CREATE INDEX IF NOT EXISTS ix_centros_salud_comuna_codigo
  ON app.centros_salud (comuna_codigo);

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
    app.regiones,
    app.comunas,
    app.centros_salud,
    app.v_regiones_con_centros,
    app.v_comunas_con_centros
  FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE
      app.regiones,
      app.comunas,
      app.centros_salud,
      app.v_regiones_con_centros,
      app.v_comunas_con_centros
    FROM app_runtime;
    GRANT SELECT ON TABLE
      app.regiones,
      app.comunas,
      app.centros_salud,
      app.v_regiones_con_centros,
      app.v_comunas_con_centros
    TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd
