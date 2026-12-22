-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00003: Territorio (Regiones, Comunas) y Centros de Salud (Opción B)
-- =============================================================================

-- Crea el esquema app solo si no existe (compatible con app_migrator de mínimo privilegio)
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.schemata
    WHERE schema_name = 'app'
  ) THEN
    EXECUTE 'CREATE SCHEMA app';
  END IF;
END
$$;

-- 1. Regiones (1:N hacia comunas)
CREATE TABLE IF NOT EXISTS app.regiones (
  region_codigo TEXT NOT NULL,
  nombre        TEXT NOT NULL,
  CONSTRAINT pk_regiones PRIMARY KEY (region_codigo)
);

-- 2. Comunas (N:1 con regiones; 1:0..N hacia centros_salud)
CREATE TABLE IF NOT EXISTS app.comunas (
  comuna_codigo TEXT NOT NULL,
  region_codigo TEXT NOT NULL,
  nombre        TEXT NOT NULL,
  CONSTRAINT pk_comunas PRIMARY KEY (comuna_codigo),
  CONSTRAINT fk_comunas_region
    FOREIGN KEY (region_codigo)
    REFERENCES app.regiones (region_codigo)
);

-- 3. Centros de salud (normalización estricta Opción B: sin region_codigo)
CREATE TABLE IF NOT EXISTS app.centros_salud (
  centro_id     TEXT NOT NULL,
  nombre        TEXT NOT NULL,
  codigo_deis   TEXT NOT NULL,
  comuna_codigo TEXT NOT NULL,
  CONSTRAINT pk_centros_salud PRIMARY KEY (centro_id),
  CONSTRAINT uq_centros_salud_codigo_deis UNIQUE (codigo_deis),
  CONSTRAINT fk_centros_salud_comuna
    FOREIGN KEY (comuna_codigo)
    REFERENCES app.comunas (comuna_codigo)
);

-- 4. Índices sobre claves foráneas
CREATE INDEX IF NOT EXISTS ix_comunas_region_codigo
  ON app.comunas (region_codigo);

CREATE INDEX IF NOT EXISTS ix_centros_salud_comuna_codigo
  ON app.centros_salud (comuna_codigo);

-- 5. Vistas para selector en cascada (WHERE EXISTS, sin ORDER BY interno)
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

-- 6. Permisos seguros para app_runtime (solo SELECT por ahora, si el rol existe)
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
DROP TABLE IF EXISTS app.centros_salud;
DROP TABLE IF EXISTS app.comunas;
DROP TABLE IF EXISTS app.regiones;
-- +goose StatementEnd
