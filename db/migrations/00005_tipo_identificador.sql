-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00005: Catálogo oficial tipo_identificador (v1.0.0)
-- =============================================================================
-- Códigos oficiales sin autoincremental. El código 3 no existe intencionalmente.
-- =============================================================================

CREATE TABLE IF NOT EXISTS app.tipo_identificador (
  codigo INTEGER NOT NULL,
  valor  VARCHAR(100) NOT NULL,
  CONSTRAINT pk_tipo_identificador PRIMARY KEY (codigo),
  CONSTRAINT ck_tipo_identificador_codigo_pos CHECK (codigo > 0),
  CONSTRAINT uq_tipo_identificador_valor UNIQUE (valor)
);

-- Carga idempotente (v1.0.0 — 7 registros, codificación UTF-8)
INSERT INTO app.tipo_identificador (codigo, valor) VALUES
  (1, 'RUN'),
  (2, 'RUN Materno / Progenitor (a)'),
  (4, 'Número de Pasaporte'),
  (5, 'Número de Documento Identificador de País de Origen'),
  (6, 'Número de Identificador Provisorio (NIP)'),
  (7, 'Número de Historia Clínica'),
  (8, 'Identificación Provisoria del Estudiante (IPE)')
ON CONFLICT (codigo) DO UPDATE
  SET valor = EXCLUDED.valor;

-- Permisos seguros: solo SELECT para app_runtime (si el rol existe)
DO $$
BEGIN
  REVOKE ALL ON TABLE app.tipo_identificador FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE app.tipo_identificador FROM app_runtime;
    GRANT SELECT ON TABLE app.tipo_identificador TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app.tipo_identificador;
-- +goose StatementEnd
