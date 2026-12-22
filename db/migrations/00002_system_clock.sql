-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migration 00002: Configurable Simulated Business Clock (Aurora Salud)
-- =============================================================================
-- Keeps PostgreSQL built-in NOW() untouched for real audit timestamps and
-- 2-minute logical leases, while letting operators/demos update the business
-- reference clock dynamically via SQL INSERT/UPDATE or PUT /api/v1/system/clock.
-- =============================================================================

CREATE TABLE IF NOT EXISTS app.configuracion_sistema (
  clave          text PRIMARY KEY,
  valor          text NOT NULL,
  actualizado_en timestamptz NOT NULL DEFAULT NOW()
);

INSERT INTO app.configuracion_sistema (clave, valor, actualizado_en)
VALUES ('fecha_referencia', '2026-12-16 12:00:00-03', NOW())
ON CONFLICT (clave) DO NOTHING;

CREATE OR REPLACE FUNCTION app.fn_fecha_referencia()
RETURNS timestamptz
LANGUAGE sql
STABLE
SECURITY INVOKER
AS $$
  SELECT COALESCE(
    (SELECT valor::timestamptz FROM app.configuracion_sistema WHERE clave = 'fecha_referencia'),
    TIMESTAMPTZ '2026-12-16 12:00:00-03'
  );
$$;

REVOKE ALL ON TABLE app.configuracion_sistema FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE app.configuracion_sistema TO app_runtime;

REVOKE ALL ON FUNCTION app.fn_fecha_referencia() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION app.fn_fecha_referencia() TO app_runtime;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS app.fn_fecha_referencia();
DROP TABLE IF EXISTS app.configuracion_sistema;
-- +goose StatementEnd
