-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migración 00012: Tabla app.pacientes (sin creado_en / actualizado_en)
-- =============================================================================
-- Poblada con los 93 pacientes únicos de agenda.csv.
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

CREATE TABLE IF NOT EXISTS app.pacientes (
  paciente_id               INTEGER NOT NULL,
  numero_identificador      TEXT NOT NULL,
  tipo_identificador_codigo INTEGER NOT NULL DEFAULT 7,
  CONSTRAINT pk_pacientes PRIMARY KEY (paciente_id),
  CONSTRAINT chk_pacientes_id_positivo CHECK (paciente_id > 0),
  CONSTRAINT chk_pacientes_num_no_vacio CHECK (btrim(numero_identificador) <> ''),
  CONSTRAINT uq_pacientes_tipo_numero UNIQUE (tipo_identificador_codigo, numero_identificador),
  CONSTRAINT fk_pacientes_tipo_identificador
    FOREIGN KEY (tipo_identificador_codigo)
    REFERENCES app.tipo_identificador (codigo)
);

INSERT INTO app.pacientes (paciente_id, numero_identificador, tipo_identificador_codigo) VALUES
  (52, 'PAC-052', 7),
  (60, 'PAC-060', 7),
  (100, 'PAC-100', 7),
  (101, 'PAC-101', 7),
  (103, 'PAC-103', 7),
  (104, 'PAC-104', 7),
  (105, 'PAC-105', 7),
  (106, 'PAC-106', 7),
  (108, 'PAC-108', 7),
  (110, 'PAC-110', 7),
  (111, 'PAC-111', 7),
  (112, 'PAC-112', 7),
  (113, 'PAC-113', 7),
  (114, 'PAC-114', 7),
  (115, 'PAC-115', 7),
  (119, 'PAC-119', 7),
  (122, 'PAC-122', 7),
  (124, 'PAC-124', 7),
  (125, 'PAC-125', 7),
  (126, 'PAC-126', 7),
  (127, 'PAC-127', 7),
  (128, 'PAC-128', 7),
  (130, 'PAC-130', 7),
  (131, 'PAC-131', 7),
  (134, 'PAC-134', 7),
  (136, 'PAC-136', 7),
  (138, 'PAC-138', 7),
  (139, 'PAC-139', 7),
  (140, 'PAC-140', 7),
  (141, 'PAC-141', 7),
  (142, 'PAC-142', 7),
  (144, 'PAC-144', 7),
  (145, 'PAC-145', 7),
  (148, 'PAC-148', 7),
  (150, 'PAC-150', 7),
  (151, 'PAC-151', 7),
  (152, 'PAC-152', 7),
  (153, 'PAC-153', 7),
  (155, 'PAC-155', 7),
  (156, 'PAC-156', 7),
  (158, 'PAC-158', 7),
  (160, 'PAC-160', 7),
  (161, 'PAC-161', 7),
  (164, 'PAC-164', 7),
  (166, 'PAC-166', 7),
  (168, 'PAC-168', 7),
  (170, 'PAC-170', 7),
  (172, 'PAC-172', 7),
  (173, 'PAC-173', 7),
  (175, 'PAC-175', 7),
  (176, 'PAC-176', 7),
  (178, 'PAC-178', 7),
  (180, 'PAC-180', 7),
  (181, 'PAC-181', 7),
  (184, 'PAC-184', 7),
  (188, 'PAC-188', 7),
  (190, 'PAC-190', 7),
  (191, 'PAC-191', 7),
  (193, 'PAC-193', 7),
  (194, 'PAC-194', 7),
  (195, 'PAC-195', 7),
  (196, 'PAC-196', 7),
  (198, 'PAC-198', 7),
  (199, 'PAC-199', 7),
  (200, 'PAC-200', 7),
  (201, 'PAC-201', 7),
  (202, 'PAC-202', 7),
  (203, 'PAC-203', 7),
  (206, 'PAC-206', 7),
  (207, 'PAC-207', 7),
  (208, 'PAC-208', 7),
  (209, 'PAC-209', 7),
  (210, 'PAC-210', 7),
  (211, 'PAC-211', 7),
  (212, 'PAC-212', 7),
  (213, 'PAC-213', 7),
  (216, 'PAC-216', 7),
  (217, 'PAC-217', 7),
  (218, 'PAC-218', 7),
  (219, 'PAC-219', 7),
  (220, 'PAC-220', 7),
  (221, 'PAC-221', 7),
  (222, 'PAC-222', 7),
  (226, 'PAC-226', 7),
  (228, 'PAC-228', 7),
  (229, 'PAC-229', 7),
  (230, 'PAC-230', 7),
  (231, 'PAC-231', 7),
  (235, 'PAC-235', 7),
  (236, 'PAC-236', 7),
  (238, 'PAC-238', 7),
  (239, 'PAC-239', 7),
  (240, 'PAC-240', 7)
ON CONFLICT (paciente_id) DO UPDATE
  SET numero_identificador      = EXCLUDED.numero_identificador,
      tipo_identificador_codigo = EXCLUDED.tipo_identificador_codigo;

DO $$
BEGIN
  REVOKE ALL ON TABLE app.pacientes FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE app.pacientes FROM app_runtime;
    GRANT SELECT ON TABLE app.pacientes TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app.pacientes;
-- +goose StatementEnd