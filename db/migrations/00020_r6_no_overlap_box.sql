-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00020: Regla R6 — Sin solapamiento de box en app.agenda
-- =============================================================================
-- Dos citas no canceladas no pueden ocupar el mismo box a la misma hora
-- en el mismo centro.
-- =============================================================================

CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE app.agenda
  DROP CONSTRAINT IF EXISTS excl_agenda_box_horario;

ALTER TABLE app.agenda
  ADD CONSTRAINT excl_agenda_box_horario
  EXCLUDE USING gist (
    centro_id WITH =,
    box WITH =,
    tstzrange(fecha_hora, fecha_fin, '[)') WITH &&
  )
  WHERE (estado_cita_id <> 5);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE app.agenda
  DROP CONSTRAINT IF EXISTS excl_agenda_box_horario;
-- +goose StatementEnd
