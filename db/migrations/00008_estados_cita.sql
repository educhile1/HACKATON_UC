-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00008: Catálogo unificado app.estados_cita
-- =============================================================================
-- Compartido por app.agenda y app.historial_asistencia.
-- Transiciones válidas: agendada -> confirmada -> llegó -> atendida;
-- desde agendada o confirmada -> cancelada o no_asistio.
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

CREATE TABLE IF NOT EXISTS app.estados_cita (
  estado_cita_id SMALLINT NOT NULL,
  codigo         TEXT NOT NULL,
  nombre         TEXT NOT NULL,
  es_final       BOOLEAN NOT NULL DEFAULT false,
  CONSTRAINT pk_estados_cita PRIMARY KEY (estado_cita_id),
  CONSTRAINT chk_estados_cita_id_positivo CHECK (estado_cita_id > 0),
  CONSTRAINT uq_estados_cita_codigo UNIQUE (codigo),
  CONSTRAINT chk_estados_cita_codigo_no_vacio CHECK (btrim(codigo) <> ''),
  CONSTRAINT uq_estados_cita_nombre UNIQUE (nombre),
  CONSTRAINT chk_estados_cita_nombre_no_vacio CHECK (btrim(nombre) <> '')
);

INSERT INTO app.estados_cita (estado_cita_id, codigo, nombre, es_final) VALUES
  (1, 'agendada',   'Agendada',   false),
  (2, 'confirmada', 'Confirmada', false),
  (3, 'llego',      'Llegó',      false),
  (4, 'atendida',   'Atendida',   true),
  (5, 'cancelada',  'Cancelada',  true),
  (6, 'no_asistio', 'No asistió', true)
ON CONFLICT (estado_cita_id) DO UPDATE
  SET codigo   = EXCLUDED.codigo,
      nombre   = EXCLUDED.nombre,
      es_final = EXCLUDED.es_final;

DO $$
BEGIN
  REVOKE ALL ON TABLE app.estados_cita FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE app.estados_cita FROM app_runtime;
    GRANT SELECT ON TABLE app.estados_cita TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app.estados_cita;
-- +goose StatementEnd
