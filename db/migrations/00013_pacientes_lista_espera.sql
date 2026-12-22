-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00013: Completar app.pacientes con los 39 pacientes de lista_espera.csv
-- =============================================================================
-- De los 40 registros de lista_espera.csv:
--   - 0 duplicados internos dentro del CSV.
--   - 1 duplicado contra agenda.csv / app.pacientes: paciente_id = 60 ('PAC-060').
--   - 39 pacientes nuevos insertados (total esperado en app.pacientes: 132).
-- =============================================================================

INSERT INTO app.pacientes (paciente_id, numero_identificador, tipo_identificador_codigo) VALUES
  (1, 'PAC-001', 7),
  (2, 'PAC-002', 7),
  (3, 'PAC-003', 7),
  (7, 'PAC-007', 7),
  (9, 'PAC-009', 7),
  (10, 'PAC-010', 7),
  (11, 'PAC-011', 7),
  (13, 'PAC-013', 7),
  (14, 'PAC-014', 7),
  (16, 'PAC-016', 7),
  (17, 'PAC-017', 7),
  (18, 'PAC-018', 7),
  (20, 'PAC-020', 7),
  (21, 'PAC-021', 7),
  (22, 'PAC-022', 7),
  (26, 'PAC-026', 7),
  (28, 'PAC-028', 7),
  (31, 'PAC-031', 7),
  (32, 'PAC-032', 7),
  (33, 'PAC-033', 7),
  (36, 'PAC-036', 7),
  (37, 'PAC-037', 7),
  (38, 'PAC-038', 7),
  (40, 'PAC-040', 7),
  (42, 'PAC-042', 7),
  (43, 'PAC-043', 7),
  (48, 'PAC-048', 7),
  (51, 'PAC-051', 7),
  (53, 'PAC-053', 7),
  (55, 'PAC-055', 7),
  (56, 'PAC-056', 7),
  (57, 'PAC-057', 7),
  (60, 'PAC-060', 7),
  (61, 'PAC-061', 7),
  (63, 'PAC-063', 7),
  (65, 'PAC-065', 7),
  (67, 'PAC-067', 7),
  (68, 'PAC-068', 7),
  (69, 'PAC-069', 7),
  (70, 'PAC-070', 7)
ON CONFLICT (paciente_id) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM app.pacientes
WHERE paciente_id IN (
  1, 2, 3, 7, 9, 10, 11, 13, 14, 16, 17, 18, 20, 21, 22, 26, 28,
  31, 32, 33, 36, 37, 38, 40, 42, 43, 48, 51, 53, 55, 56, 57,
  61, 63, 65, 67, 68, 69, 70
);
-- +goose StatementEnd
