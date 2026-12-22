-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00017: Catálogo app.estados_oferta y tabla app.ofertas_cupo
-- =============================================================================
-- Registra cada oferta/contacto de un cupo de cita (a quién, cuándo y respuesta).
-- Nunca se elimina: trigger BEFORE DELETE + revocación de DELETE a app_runtime.
-- Usa app.fn_fecha_referencia() (NO NOW()) para fecha_hora por defecto.
-- =============================================================================

CREATE TABLE IF NOT EXISTS app.estados_oferta (
  estado_oferta_id SMALLINT NOT NULL,
  codigo           TEXT NOT NULL,
  nombre           TEXT NOT NULL,
  es_final         BOOLEAN NOT NULL DEFAULT FALSE,
  CONSTRAINT pk_estados_oferta PRIMARY KEY (estado_oferta_id),
  CONSTRAINT uq_estados_oferta_codigo UNIQUE (codigo),
  CONSTRAINT chk_estados_oferta_id_positivo CHECK (estado_oferta_id > 0),
  CONSTRAINT chk_estados_oferta_codigo_no_vacio CHECK (btrim(codigo) <> ''),
  CONSTRAINT chk_estados_oferta_nombre_no_vacio CHECK (btrim(nombre) <> '')
);

INSERT INTO app.estados_oferta (estado_oferta_id, codigo, nombre, es_final) VALUES
  (1, 'pendiente',     'Pendiente de respuesta', FALSE),
  (2, 'aceptada',      'Aceptada',               TRUE),
  (3, 'rechazada',     'Rechazada',              TRUE),
  (4, 'sin_respuesta', 'Sin respuesta',          TRUE)
ON CONFLICT (estado_oferta_id) DO UPDATE
  SET codigo   = EXCLUDED.codigo,
      nombre   = EXCLUDED.nombre,
      es_final = EXCLUDED.es_final;

CREATE TABLE IF NOT EXISTS app.ofertas_cupo (
  oferta_id        INTEGER GENERATED ALWAYS AS IDENTITY,
  cita_id          INTEGER NOT NULL,
  paciente_id      INTEGER NOT NULL,
  estado_oferta_id SMALLINT NOT NULL,
  fecha_hora       TIMESTAMPTZ NOT NULL DEFAULT app.fn_fecha_referencia(),
  CONSTRAINT pk_ofertas_cupo PRIMARY KEY (oferta_id),
  CONSTRAINT fk_ofertas_cupo_cita
    FOREIGN KEY (cita_id) REFERENCES app.agenda (cita_id) ON DELETE RESTRICT,
  CONSTRAINT fk_ofertas_cupo_paciente
    FOREIGN KEY (paciente_id) REFERENCES app.pacientes (paciente_id) ON DELETE RESTRICT,
  CONSTRAINT fk_ofertas_cupo_estado
    FOREIGN KEY (estado_oferta_id) REFERENCES app.estados_oferta (estado_oferta_id)
);

-- Solo una oferta pendiente activa por cita a la vez.
CREATE UNIQUE INDEX IF NOT EXISTS ux_ofertas_cupo_cita_pendiente
  ON app.ofertas_cupo (cita_id)
  WHERE estado_oferta_id = 1;

CREATE INDEX IF NOT EXISTS ix_ofertas_cupo_cita
  ON app.ofertas_cupo (cita_id, oferta_id);

CREATE INDEX IF NOT EXISTS ix_ofertas_cupo_paciente
  ON app.ofertas_cupo (paciente_id, fecha_hora DESC);

CREATE OR REPLACE FUNCTION app.fn_ofertas_cupo_no_delete()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
  RAISE EXCEPTION 'Las ofertas de cupo no se pueden eliminar';
END;
$$;

DROP TRIGGER IF EXISTS trg_ofertas_cupo_no_delete ON app.ofertas_cupo;
CREATE TRIGGER trg_ofertas_cupo_no_delete
  BEFORE DELETE ON app.ofertas_cupo
  FOR EACH ROW
  EXECUTE FUNCTION app.fn_ofertas_cupo_no_delete();

DO $$
BEGIN
  REVOKE ALL ON TABLE app.estados_oferta FROM PUBLIC;
  REVOKE ALL ON TABLE app.ofertas_cupo FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE app.estados_oferta FROM app_runtime;
    GRANT SELECT ON TABLE app.estados_oferta TO app_runtime;
    REVOKE ALL ON TABLE app.ofertas_cupo FROM app_runtime;
    GRANT SELECT ON TABLE app.ofertas_cupo TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app.ofertas_cupo;
DROP FUNCTION IF EXISTS app.fn_ofertas_cupo_no_delete();
DROP TABLE IF EXISTS app.estados_oferta;
-- +goose StatementEnd
