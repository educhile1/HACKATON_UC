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

CREATE TABLE IF NOT EXISTS app.especialidades (
  especialidad_codigo SMALLINT PRIMARY KEY,
  nombre TEXT NOT NULL
);

INSERT INTO app.especialidades (especialidad_codigo, nombre) VALUES
  (1, 'Anatomía Patológica'),
  (2, 'Anestesiología'),
  (3, 'Cardiología'),
  (4, 'Cirugía General'),
  (5, 'Cirugía de Cabeza, Cuello y Maxilofacial'),
  (6, 'Cirugía Cardiovascular'),
  (7, 'Cirugía de Tórax'),
  (8, 'Cirugía Plástica y Reparadora'),
  (9, 'Cirugía Pediátrica'),
  (10, 'Cirugía Vascular Periférica'),
  (11, 'Coloproctología'),
  (12, 'Dermatología'),
  (13, 'Diabetología'),
  (14, 'Endocrinología Adulto'),
  (15, 'Endocrinología Pediátrica'),
  (16, 'Enfermedades Respiratorias del Adulto'),
  (17, 'Enfermedades Respiratorias Pediátricas'),
  (18, 'Gastroenterología Adulto'),
  (19, 'Gastroenterología Pediátrica'),
  (20, 'Genética Clínica'),
  (21, 'Geriatría'),
  (22, 'Ginecología Pediátrica y de la Adolescencia'),
  (23, 'Hematología'),
  (24, 'Imagenología'),
  (25, 'Infectología'),
  (26, 'Inmunología'),
  (27, 'Laboratorio Clínico'),
  (28, 'Medicina Familiar'),
  (29, 'Medicina Física y Rehabilitación Adulto'),
  (30, 'Medicina Interna'),
  (31, 'Medicina Intensiva Adulto'),
  (32, 'Medicina Intensiva Pediátrica'),
  (33, 'Medicina Legal'),
  (34, 'Medicina Materno Fetal'),
  (35, 'Medicina Nuclear'),
  (36, 'Medicina de Urgencia'),
  (37, 'Nefrología Adulto'),
  (38, 'Nefrología Pediátrica'),
  (39, 'Neonatología'),
  (40, 'Neurocirugía'),
  (41, 'Neurología Adulto'),
  (42, 'Neurología Pediátrica'),
  (43, 'Obstetricia y Ginecología'),
  (44, 'Oftalmología'),
  (45, 'Oncología Médica'),
  (46, 'Otorrinolaringología'),
  (47, 'Pediatría'),
  (48, 'Psiquiatría Adulto'),
  (49, 'Psiquiatría Pediátrica y de la Adolescencia'),
  (50, 'Radioterapia Oncológica'),
  (51, 'Reumatología'),
  (52, 'Salud Pública'),
  (53, 'Traumatología y Ortopedia'),
  (54, 'Urología'),
  (55, 'Cardiología Pediátrica'),
  (56, 'Cirugía Digestiva'),
  (57, 'Cirugía Plástica y Reparadora Pediátrica'),
  (58, 'Ginecología'),
  (59, 'Hemato-Oncología Pediátrica'),
  (60, 'Infectología Pediátrica'),
  (61, 'Medicina Familiar del Niño'),
  (62, 'Medicina Física y Rehabilitación Pediátrica'),
  (63, 'Nutrición Clínica del Adulto'),
  (64, 'Nutrición Clínica Pediátrica'),
  (65, 'Reumatología Pediátrica'),
  (66, 'Obstetricia'),
  (67, 'Traumatología y Ortopedia Pediátrica'),
  (68, 'Urología Pediátrica'),
  (69, 'Ginecología Oncológica'),
  (70, 'Mastología (Cirugía de mamas)'),
  (71, 'Medicina Paliativa y de Manejo del Dolor'),
  (72, 'Medicina Reproductiva e Infertilidad'),
  (73, 'Medicina del Adolescente'),
  (74, 'Medicina del Deporte'),
  (75, 'Microbiología'),
  (76, 'Neurorradiología')
ON CONFLICT (especialidad_codigo) DO UPDATE SET nombre = EXCLUDED.nombre;

DO $$
BEGIN
  REVOKE ALL ON TABLE app.especialidades FROM PUBLIC;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_runtime') THEN
    GRANT USAGE ON SCHEMA app TO app_runtime;
    REVOKE ALL ON TABLE app.especialidades FROM app_runtime;
    GRANT SELECT ON TABLE app.especialidades TO app_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app.especialidades;
-- +goose StatementEnd
