-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00018: Permisos mínimos para flujo CA2 (responder ofertas de cupo)
-- =============================================================================
-- app_runtime puede insertar y actualizar estado/fecha en app.ofertas_cupo
-- (NUNCA DELETE — bloqueado además por trg_ofertas_cupo_no_delete) y actualizar
-- solo paciente_id y estado_cita_id en app.agenda cuando un paciente acepta.
-- =============================================================================

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT INSERT, UPDATE (estado_oferta_id, fecha_hora)
      ON TABLE app.ofertas_cupo TO app_runtime;
    GRANT USAGE, SELECT
      ON SEQUENCE app.ofertas_cupo_oferta_id_seq TO app_runtime;
    GRANT UPDATE (paciente_id, estado_cita_id)
      ON TABLE app.agenda TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    REVOKE INSERT, UPDATE (estado_oferta_id, fecha_hora)
      ON TABLE app.ofertas_cupo FROM app_runtime;
    REVOKE USAGE, SELECT
      ON SEQUENCE app.ofertas_cupo_oferta_id_seq FROM app_runtime;
    REVOKE UPDATE (paciente_id, estado_cita_id)
      ON TABLE app.agenda FROM app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd
