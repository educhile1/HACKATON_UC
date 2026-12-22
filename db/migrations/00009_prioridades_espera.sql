-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00009: Catálogo app.prioridades_espera
-- =============================================================================
-- Usado por app.lista_espera. Orden clínico natural: 1=Alta, 2=Media, 3=Baja.
-- =============================================================================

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

CREATE TABLE IF NOT EXISTS app.prioridades_espera (
  prioridad_id SMALLINT NOT NULL,
  codigo       TEXT NOT NULL,
  nombre       TEXT NOT NULL,
  CONSTRAINT pk_prioridades_espera PRIMARY KEY (prioridad_id),
  CONSTRAINT chk_prioridades_espera_id_positivo CHECK (prioridad_id > 0),
  CONSTRAINT uq_prioridades_espera_codigo UNIQUE (codigo),
  CONSTRAINT chk_prioridades_espera_codigo_no_vacio CHECK (btrim(codigo) <> ''),
  CONSTRAINT uq_prioridades_espera_nombre UNIQUE (nombre),
  CONSTRAINT chk_prioridades_espera_nombre_no_vacio CHECK (btrim(nombre) <> '')
);

INSERT INTO app.prioridades_espera (prioridad_id, codigo, nombre) VALUES
  (1, 'alta',  'Alta'),
  (2, 'media', 'Media'),
  (3, 'baja',  'Baja')
ON CONFLICT (prioridad_id) DO UPDATE
  SET codigo = EXCLUDED.codigo,
      nombre = EXCLUDED.nombre;

DO $$
BEGIN
  REVOKE ALL ON TABLE app.prioridades_espera FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE app.prioridades_espera FROM app_runtime;
    GRANT SELECT ON TABLE app.prioridades_espera TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app.prioridades_espera;
-- +goose StatementEnd
