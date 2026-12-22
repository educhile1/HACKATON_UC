-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00014: Tabla app.lista_espera (40 registros de lista_espera.csv)
-- =============================================================================
-- Normalizada con FKs enteras a pacientes, centros_salud, especialidades y
-- prioridades_espera. fecha_ingreso como DATE nativo sin hora.
-- =============================================================================

CREATE TABLE IF NOT EXISTS app.lista_espera (
  lista_espera_id     INTEGER GENERATED ALWAYS AS IDENTITY,
  paciente_id         INTEGER NOT NULL,
  centro_id           INTEGER NOT NULL,
  especialidad_codigo SMALLINT NOT NULL,
  prioridad_id        SMALLINT NOT NULL,
  fecha_ingreso       DATE NOT NULL,
  CONSTRAINT pk_lista_espera PRIMARY KEY (lista_espera_id),
  CONSTRAINT uq_lista_espera_paciente_centro_esp UNIQUE (paciente_id, centro_id, especialidad_codigo),
  CONSTRAINT fk_lista_espera_paciente
    FOREIGN KEY (paciente_id) REFERENCES app.pacientes (paciente_id),
  CONSTRAINT fk_lista_espera_centro
    FOREIGN KEY (centro_id) REFERENCES app.centros_salud (centro_id),
  CONSTRAINT fk_lista_espera_especialidad
    FOREIGN KEY (especialidad_codigo) REFERENCES app.especialidades (especialidad_codigo),
  CONSTRAINT fk_lista_espera_prioridad
    FOREIGN KEY (prioridad_id) REFERENCES app.prioridades_espera (prioridad_id)
);

CREATE INDEX IF NOT EXISTS ix_lista_espera_cola
  ON app.lista_espera (centro_id, especialidad_codigo, prioridad_id, fecha_ingreso, lista_espera_id);

INSERT INTO app.lista_espera (paciente_id, centro_id, especialidad_codigo, prioridad_id, fecha_ingreso) VALUES
  (48, 1, 53, 3, DATE '2026-11-16'),
  (38, 1, 53, 1, DATE '2026-11-26'),
  (53, 1, 53, 3, DATE '2026-11-22'),
  (36, 1, 3, 3, DATE '2026-09-11'),
  (43, 1, 53, 3, DATE '2026-10-18'),
  (51, 1, 48, 2, DATE '2026-10-11'),
  (70, 2, 3, 1, DATE '2026-10-15'),
  (57, 1, 53, 2, DATE '2026-09-27'),
  (16, 1, 48, 3, DATE '2026-12-05'),
  (63, 1, 18, 3, DATE '2026-10-30'),
  (56, 1, 12, 2, DATE '2026-10-01'),
  (10, 1, 18, 3, DATE '2026-10-14'),
  (61, 1, 12, 1, DATE '2026-11-30'),
  (65, 1, 30, 2, DATE '2026-11-24'),
  (68, 1, 48, 2, DATE '2026-11-03'),
  (7, 1, 3, 3, DATE '2026-10-12'),
  (11, 1, 48, 1, DATE '2026-12-03'),
  (13, 1, 53, 1, DATE '2026-10-11'),
  (60, 1, 12, 1, DATE '2026-11-24'),
  (32, 1, 18, 1, DATE '2026-11-10'),
  (42, 1, 3, 2, DATE '2026-11-22'),
  (9, 1, 48, 2, DATE '2026-09-11'),
  (18, 2, 30, 2, DATE '2026-11-03'),
  (1, 1, 30, 3, DATE '2026-09-26'),
  (21, 1, 48, 1, DATE '2026-11-07'),
  (69, 1, 18, 2, DATE '2026-09-07'),
  (26, 1, 53, 2, DATE '2026-10-13'),
  (14, 1, 3, 1, DATE '2026-12-01'),
  (2, 1, 3, 2, DATE '2026-12-04'),
  (55, 1, 18, 2, DATE '2026-11-11'),
  (31, 1, 3, 2, DATE '2026-11-20'),
  (17, 1, 3, 2, DATE '2026-11-30'),
  (37, 1, 53, 3, DATE '2026-10-22'),
  (3, 1, 12, 2, DATE '2026-12-07'),
  (22, 1, 3, 1, DATE '2026-11-28'),
  (67, 1, 3, 2, DATE '2026-11-28'),
  (28, 1, 48, 3, DATE '2026-10-23'),
  (40, 1, 18, 3, DATE '2026-11-29'),
  (20, 1, 18, 2, DATE '2026-09-14'),
  (33, 1, 12, 2, DATE '2026-11-01')
ON CONFLICT (paciente_id, centro_id, especialidad_codigo) DO UPDATE
  SET prioridad_id  = EXCLUDED.prioridad_id,
      fecha_ingreso = EXCLUDED.fecha_ingreso;

DO $$
BEGIN
  REVOKE ALL ON TABLE app.lista_espera FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE app.lista_espera FROM app_runtime;
    GRANT SELECT ON TABLE app.lista_espera TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app.lista_espera;
-- +goose StatementEnd