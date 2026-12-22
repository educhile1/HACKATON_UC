-- +goose Up
-- +goose StatementBegin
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

CREATE TABLE IF NOT EXISTS app.tipos_consulta (
  tipo_consulta_codigo SMALLINT PRIMARY KEY,
  nombre TEXT NOT NULL,
  CONSTRAINT chk_tipos_consulta_codigo_positivo CHECK (tipo_consulta_codigo > 0),
  CONSTRAINT chk_tipos_consulta_nombre_no_vacio CHECK (btrim(nombre) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_tipos_consulta_nombre_norm
  ON app.tipos_consulta (lower(btrim(nombre)));

COMMENT ON TABLE app.tipos_consulta IS
  'Catálogo oficial de tipos de consulta clínica según Norma Técnica N°231 (origen: consulta_clinica_v1.0.0.csv).';
COMMENT ON COLUMN app.tipos_consulta.tipo_consulta_codigo IS
  'Código oficial numérico del tipo de consulta según Norma Técnica N°231 (origen: consulta_clinica_v1.0.0.csv, columna Código).';
COMMENT ON COLUMN app.tipos_consulta.nombre IS
  'Glosa oficial del tipo de consulta según Norma Técnica N°231 (origen: consulta_clinica_v1.0.0.csv, columna Valor).';

INSERT INTO app.tipos_consulta (tipo_consulta_codigo, nombre) VALUES
  (1, 'Primera consulta'),
  (2, 'Consulta de seguimiento')
ON CONFLICT (tipo_consulta_codigo) DO UPDATE
  SET nombre = EXCLUDED.nombre
  WHERE app.tipos_consulta.nombre IS DISTINCT FROM EXCLUDED.nombre;

DO $$
BEGIN
  REVOKE ALL ON TABLE app.tipos_consulta FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE app.tipos_consulta FROM app_runtime;
    GRANT SELECT ON TABLE app.tipos_consulta TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app.tipos_consulta;
-- +goose StatementEnd
