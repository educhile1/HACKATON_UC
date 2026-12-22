-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00010: Catálogo app.profesionales
-- =============================================================================
-- profesional_id INTEGER (entero numérico de 4 bytes, alineado con PROF-01..PROF-08
-- de agenda.csv) con FK hacia app.especialidades(especialidad_codigo).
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

CREATE TABLE IF NOT EXISTS app.profesionales (
  profesional_id      INTEGER NOT NULL,
  profesional_name    TEXT NOT NULL,
  especialidad_codigo SMALLINT NOT NULL,
  CONSTRAINT pk_profesionales PRIMARY KEY (profesional_id),
  CONSTRAINT chk_profesionales_id_positivo CHECK (profesional_id > 0),
  CONSTRAINT chk_profesionales_name_no_vacio CHECK (btrim(profesional_name) <> ''),
  CONSTRAINT fk_profesionales_especialidad
    FOREIGN KEY (especialidad_codigo)
    REFERENCES app.especialidades (especialidad_codigo)
);

CREATE INDEX IF NOT EXISTS ix_profesionales_especialidad_codigo
  ON app.profesionales (especialidad_codigo);

INSERT INTO app.profesionales (profesional_id, profesional_name, especialidad_codigo) VALUES
  (1, 'Dra. Camila Rojas (PROF-01)', 3),
  (2, 'Dr. Matías Fuentes (PROF-02)', 3),
  (3, 'Dr. Rodrigo Silva (PROF-03)', 53),
  (4, 'Dra. Valentina Muñoz (PROF-04)', 53),
  (5, 'Dra. Francisca Morales (PROF-05)', 12),
  (6, 'Dr. Sebastián Torres (PROF-06)', 18),
  (7, 'Dra. Paula Contreras (PROF-07)', 30),
  (8, 'Dr. Ignacio Paredes (PROF-08)', 48)
ON CONFLICT (profesional_id) DO UPDATE
  SET profesional_name    = EXCLUDED.profesional_name,
      especialidad_codigo = EXCLUDED.especialidad_codigo;

DO $$
BEGIN
  REVOKE ALL ON TABLE app.profesionales FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE app.profesionales FROM app_runtime;
    GRANT SELECT ON TABLE app.profesionales TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app.profesionales;
-- +goose StatementEnd
