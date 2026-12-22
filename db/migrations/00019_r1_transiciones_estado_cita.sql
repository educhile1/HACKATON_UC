-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00019: Regla R1 — Transiciones válidas de estado de cita en BD
-- =============================================================================
-- Flujo permitido:
--   agendada (1)   -> confirmada (2), cancelada (5), no_asistio (6)
--   confirmada (2) -> llego (3),      cancelada (5), no_asistio (6)
--   llego (3)      -> atendida (4)
-- Estados finales (sin transiciones salientes): atendida (4), cancelada (5), no_asistio (6).
-- Excepción controlada únicamente para la transacción interna de reasignación CA2
-- (SET LOCAL app.reasignando_cupo = 'on' + cambio de paciente_id sobre cita cancelada).
-- =============================================================================

CREATE TABLE IF NOT EXISTS app.estados_cita_transiciones (
  desde_estado_id SMALLINT NOT NULL,
  hacia_estado_id SMALLINT NOT NULL,
  CONSTRAINT pk_estados_cita_transiciones PRIMARY KEY (desde_estado_id, hacia_estado_id),
  CONSTRAINT fk_transicion_desde
    FOREIGN KEY (desde_estado_id) REFERENCES app.estados_cita (estado_cita_id),
  CONSTRAINT fk_transicion_hacia
    FOREIGN KEY (hacia_estado_id) REFERENCES app.estados_cita (estado_cita_id),
  CONSTRAINT chk_transicion_no_mismo_estado CHECK (desde_estado_id <> hacia_estado_id)
);

INSERT INTO app.estados_cita_transiciones (desde_estado_id, hacia_estado_id) VALUES
  (1, 2), -- agendada   -> confirmada
  (1, 5), -- agendada   -> cancelada
  (1, 6), -- agendada   -> no_asistio
  (2, 3), -- confirmada -> llego
  (2, 5), -- confirmada -> cancelada
  (2, 6), -- confirmada -> no_asistio
  (3, 4)  -- llego      -> atendida
ON CONFLICT (desde_estado_id, hacia_estado_id) DO NOTHING;

CREATE OR REPLACE FUNCTION app.fn_agenda_validar_transicion_estado()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
  v_desde TEXT;
  v_hacia TEXT;
BEGIN
  -- Sin cambio de estado: permitir.
  IF NEW.estado_cita_id = OLD.estado_cita_id THEN
    RETURN NEW;
  END IF;

  -- Excepción explícita solo para reasignación de cupo liberado (CA2 / R5)
  -- cuando cambia el paciente de una cita cancelada (5) a confirmada (2).
  IF OLD.estado_cita_id = 5
     AND NEW.estado_cita_id = 2
     AND NEW.paciente_id <> OLD.paciente_id
     AND current_setting('app.reasignando_cupo', true) = 'on' THEN
    RETURN NEW;
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM app.estados_cita_transiciones AS t
    WHERE t.desde_estado_id = OLD.estado_cita_id
      AND t.hacia_estado_id = NEW.estado_cita_id
  ) THEN
    SELECT codigo INTO v_desde FROM app.estados_cita WHERE estado_cita_id = OLD.estado_cita_id;
    SELECT codigo INTO v_hacia FROM app.estados_cita WHERE estado_cita_id = NEW.estado_cita_id;
    RAISE EXCEPTION 'transición de estado no permitida: % -> %',
      COALESCE(v_desde, OLD.estado_cita_id::TEXT),
      COALESCE(v_hacia, NEW.estado_cita_id::TEXT)
      USING ERRCODE = '23514';
  END IF;

  RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS trg_agenda_validar_transicion_estado ON app.agenda;
CREATE TRIGGER trg_agenda_validar_transicion_estado
  BEFORE UPDATE OF estado_cita_id ON app.agenda
  FOR EACH ROW
  EXECUTE FUNCTION app.fn_agenda_validar_transicion_estado();

DO $$
BEGIN
  REVOKE ALL ON TABLE app.estados_cita_transiciones FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE app.estados_cita_transiciones FROM app_runtime;
    GRANT SELECT ON TABLE app.estados_cita_transiciones TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trg_agenda_validar_transicion_estado ON app.agenda;
DROP FUNCTION IF EXISTS app.fn_agenda_validar_transicion_estado();
DROP TABLE IF EXISTS app.estados_cita_transiciones;
-- +goose StatementEnd
