--
-- PostgreSQL database dump
--

\restrict TsdLMB2JoAfhtFlRHJwRix7yv4CpWg4Pd4gGKe4ZaPV7zmbYAYTS4fRHpNwQdeJ

-- Dumped from database version 18.7 (Debian 18.7-1.pgdg13+5)
-- Dumped by pg_dump version 18.7 (Debian 18.7-1.pgdg13+5)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

ALTER TABLE IF EXISTS ONLY app.estados_cita_transiciones DROP CONSTRAINT IF EXISTS fk_transicion_hacia;
ALTER TABLE IF EXISTS ONLY app.estados_cita_transiciones DROP CONSTRAINT IF EXISTS fk_transicion_desde;
ALTER TABLE IF EXISTS ONLY app.profesionales DROP CONSTRAINT IF EXISTS fk_profesionales_especialidad;
ALTER TABLE IF EXISTS ONLY app.profesionales DROP CONSTRAINT IF EXISTS fk_profesionales_centro;
ALTER TABLE IF EXISTS ONLY app.pacientes DROP CONSTRAINT IF EXISTS fk_pacientes_tipo_identificador;
ALTER TABLE IF EXISTS ONLY app.ofertas_cupo DROP CONSTRAINT IF EXISTS fk_ofertas_cupo_paciente;
ALTER TABLE IF EXISTS ONLY app.ofertas_cupo DROP CONSTRAINT IF EXISTS fk_ofertas_cupo_estado;
ALTER TABLE IF EXISTS ONLY app.ofertas_cupo DROP CONSTRAINT IF EXISTS fk_ofertas_cupo_cita;
ALTER TABLE IF EXISTS ONLY app.lista_espera DROP CONSTRAINT IF EXISTS fk_lista_espera_prioridad;
ALTER TABLE IF EXISTS ONLY app.lista_espera DROP CONSTRAINT IF EXISTS fk_lista_espera_paciente;
ALTER TABLE IF EXISTS ONLY app.lista_espera DROP CONSTRAINT IF EXISTS fk_lista_espera_especialidad;
ALTER TABLE IF EXISTS ONLY app.lista_espera DROP CONSTRAINT IF EXISTS fk_lista_espera_centro;
ALTER TABLE IF EXISTS ONLY app.historial_asistencia DROP CONSTRAINT IF EXISTS fk_historial_paciente;
ALTER TABLE IF EXISTS ONLY app.historial_asistencia DROP CONSTRAINT IF EXISTS fk_historial_estado_cita;
ALTER TABLE IF EXISTS ONLY app.comunas DROP CONSTRAINT IF EXISTS fk_comunas_region;
ALTER TABLE IF EXISTS ONLY app.centros_salud DROP CONSTRAINT IF EXISTS fk_centros_salud_comuna;
ALTER TABLE IF EXISTS ONLY app.agenda DROP CONSTRAINT IF EXISTS fk_agenda_tipo_consulta;
ALTER TABLE IF EXISTS ONLY app.agenda DROP CONSTRAINT IF EXISTS fk_agenda_profesional;
ALTER TABLE IF EXISTS ONLY app.agenda DROP CONSTRAINT IF EXISTS fk_agenda_paciente;
ALTER TABLE IF EXISTS ONLY app.agenda DROP CONSTRAINT IF EXISTS fk_agenda_estado_cita;
ALTER TABLE IF EXISTS ONLY app.agenda DROP CONSTRAINT IF EXISTS fk_agenda_especialidad;
ALTER TABLE IF EXISTS ONLY app.agenda DROP CONSTRAINT IF EXISTS fk_agenda_centro;
DROP TRIGGER IF EXISTS trg_ofertas_cupo_no_delete ON app.ofertas_cupo;
DROP TRIGGER IF EXISTS trg_agenda_validar_transicion_estado ON app.agenda;
DROP TRIGGER IF EXISTS trg_agenda_calcular_fecha_fin ON app.agenda;
DROP INDEX IF EXISTS app.ux_tipos_consulta_nombre_norm;
DROP INDEX IF EXISTS app.ux_ofertas_cupo_cita_pendiente;
DROP INDEX IF EXISTS app.ix_profesionales_especialidad_codigo;
DROP INDEX IF EXISTS app.ix_profesionales_centro_especialidad;
DROP INDEX IF EXISTS app.ix_ofertas_cupo_paciente;
DROP INDEX IF EXISTS app.ix_ofertas_cupo_cita;
DROP INDEX IF EXISTS app.ix_lista_espera_cola;
DROP INDEX IF EXISTS app.ix_historial_asistencia_paciente_fecha;
DROP INDEX IF EXISTS app.ix_comunas_region_nombre;
DROP INDEX IF EXISTS app.ix_centros_salud_comuna_nombre_deis;
DROP INDEX IF EXISTS app.ix_agenda_profesional_fecha;
DROP INDEX IF EXISTS app.ix_agenda_paciente_fecha;
DROP INDEX IF EXISTS app.ix_agenda_estado_fecha;
DROP INDEX IF EXISTS app.ix_agenda_centro_especialidad_fecha;
ALTER TABLE IF EXISTS ONLY app.tipo_identificador DROP CONSTRAINT IF EXISTS uq_tipo_identificador_valor;
ALTER TABLE IF EXISTS ONLY app.prioridades_espera DROP CONSTRAINT IF EXISTS uq_prioridades_espera_nombre;
ALTER TABLE IF EXISTS ONLY app.prioridades_espera DROP CONSTRAINT IF EXISTS uq_prioridades_espera_codigo;
ALTER TABLE IF EXISTS ONLY app.pacientes DROP CONSTRAINT IF EXISTS uq_pacientes_tipo_numero;
ALTER TABLE IF EXISTS ONLY app.lista_espera DROP CONSTRAINT IF EXISTS uq_lista_espera_paciente_centro_esp;
ALTER TABLE IF EXISTS ONLY app.estados_oferta DROP CONSTRAINT IF EXISTS uq_estados_oferta_codigo;
ALTER TABLE IF EXISTS ONLY app.estados_cita DROP CONSTRAINT IF EXISTS uq_estados_cita_nombre;
ALTER TABLE IF EXISTS ONLY app.estados_cita DROP CONSTRAINT IF EXISTS uq_estados_cita_codigo;
ALTER TABLE IF EXISTS ONLY app.centros_salud DROP CONSTRAINT IF EXISTS uq_centros_salud_codigo_deis;
ALTER TABLE IF EXISTS ONLY app.agenda DROP CONSTRAINT IF EXISTS uq_agenda_cita_codigo;
ALTER TABLE IF EXISTS ONLY app.tipos_consulta DROP CONSTRAINT IF EXISTS tipos_consulta_pkey;
ALTER TABLE IF EXISTS ONLY app.tipo_identificador DROP CONSTRAINT IF EXISTS pk_tipo_identificador;
ALTER TABLE IF EXISTS ONLY app.regiones DROP CONSTRAINT IF EXISTS pk_regiones;
ALTER TABLE IF EXISTS ONLY app.profesionales DROP CONSTRAINT IF EXISTS pk_profesionales;
ALTER TABLE IF EXISTS ONLY app.prioridades_espera DROP CONSTRAINT IF EXISTS pk_prioridades_espera;
ALTER TABLE IF EXISTS ONLY app.pacientes DROP CONSTRAINT IF EXISTS pk_pacientes;
ALTER TABLE IF EXISTS ONLY app.ofertas_cupo DROP CONSTRAINT IF EXISTS pk_ofertas_cupo;
ALTER TABLE IF EXISTS ONLY app.lista_espera DROP CONSTRAINT IF EXISTS pk_lista_espera;
ALTER TABLE IF EXISTS ONLY app.historial_asistencia DROP CONSTRAINT IF EXISTS pk_historial_asistencia;
ALTER TABLE IF EXISTS ONLY app.estados_oferta DROP CONSTRAINT IF EXISTS pk_estados_oferta;
ALTER TABLE IF EXISTS ONLY app.estados_cita_transiciones DROP CONSTRAINT IF EXISTS pk_estados_cita_transiciones;
ALTER TABLE IF EXISTS ONLY app.estados_cita DROP CONSTRAINT IF EXISTS pk_estados_cita;
ALTER TABLE IF EXISTS ONLY app.comunas DROP CONSTRAINT IF EXISTS pk_comunas;
ALTER TABLE IF EXISTS ONLY app.centros_salud DROP CONSTRAINT IF EXISTS pk_centros_salud;
ALTER TABLE IF EXISTS ONLY app.agenda DROP CONSTRAINT IF EXISTS pk_agenda;
ALTER TABLE IF EXISTS ONLY app.goose_db_version DROP CONSTRAINT IF EXISTS goose_db_version_pkey;
ALTER TABLE IF EXISTS ONLY app.especialidades DROP CONSTRAINT IF EXISTS especialidades_pkey;
ALTER TABLE IF EXISTS ONLY app.configuracion_sistema DROP CONSTRAINT IF EXISTS configuracion_sistema_pkey;
DROP VIEW IF EXISTS app.v_regiones_con_centros;
DROP VIEW IF EXISTS app.v_comunas_con_centros;
DROP TABLE IF EXISTS app.tipos_consulta;
DROP TABLE IF EXISTS app.tipo_identificador;
DROP TABLE IF EXISTS app.regiones;
DROP TABLE IF EXISTS app.profesionales;
DROP TABLE IF EXISTS app.prioridades_espera;
DROP TABLE IF EXISTS app.pacientes;
DROP TABLE IF EXISTS app.ofertas_cupo;
DROP TABLE IF EXISTS app.lista_espera;
DROP TABLE IF EXISTS app.historial_asistencia;
DROP TABLE IF EXISTS app.goose_db_version;
DROP TABLE IF EXISTS app.estados_oferta;
DROP TABLE IF EXISTS app.estados_cita_transiciones;
DROP TABLE IF EXISTS app.estados_cita;
DROP TABLE IF EXISTS app.especialidades;
DROP TABLE IF EXISTS app.configuracion_sistema;
DROP TABLE IF EXISTS app.comunas;
DROP TABLE IF EXISTS app.centros_salud;
DROP TABLE IF EXISTS app.agenda;
DROP FUNCTION IF EXISTS app.fn_ofertas_cupo_no_delete();
DROP FUNCTION IF EXISTS app.fn_fecha_referencia();
DROP FUNCTION IF EXISTS app.fn_agenda_validar_transicion_estado();
DROP FUNCTION IF EXISTS app.fn_agenda_calcular_fecha_fin();
DROP FUNCTION IF EXISTS app.current_user_id();
DROP FUNCTION IF EXISTS app.current_tenant_id();
DROP SCHEMA IF EXISTS app;
--
-- Name: app; Type: SCHEMA; Schema: -; Owner: app_migrator
--

CREATE SCHEMA app;


ALTER SCHEMA app OWNER TO app_migrator;

--
-- Name: current_tenant_id(); Type: FUNCTION; Schema: app; Owner: app_migrator
--

CREATE FUNCTION app.current_tenant_id() RETURNS text
    LANGUAGE sql STABLE
    AS $$
  SELECT NULLIF(current_setting('app.tenant_id', true), '');
$$;


ALTER FUNCTION app.current_tenant_id() OWNER TO app_migrator;

--
-- Name: current_user_id(); Type: FUNCTION; Schema: app; Owner: app_migrator
--

CREATE FUNCTION app.current_user_id() RETURNS text
    LANGUAGE sql STABLE
    AS $$
  SELECT NULLIF(current_setting('app.user_id', true), '');
$$;


ALTER FUNCTION app.current_user_id() OWNER TO app_migrator;

--
-- Name: fn_agenda_calcular_fecha_fin(); Type: FUNCTION; Schema: app; Owner: app_migrator
--

CREATE FUNCTION app.fn_agenda_calcular_fecha_fin() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  NEW.fecha_fin := NEW.fecha_hora + make_interval(mins => NEW.duracion_min::INTEGER);
  RETURN NEW;
END;
$$;


ALTER FUNCTION app.fn_agenda_calcular_fecha_fin() OWNER TO app_migrator;

--
-- Name: fn_agenda_validar_transicion_estado(); Type: FUNCTION; Schema: app; Owner: app_migrator
--

CREATE FUNCTION app.fn_agenda_validar_transicion_estado() RETURNS trigger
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


ALTER FUNCTION app.fn_agenda_validar_transicion_estado() OWNER TO app_migrator;

--
-- Name: fn_fecha_referencia(); Type: FUNCTION; Schema: app; Owner: app_migrator
--

CREATE FUNCTION app.fn_fecha_referencia() RETURNS timestamp with time zone
    LANGUAGE sql STABLE
    AS $$
  SELECT COALESCE(
    (SELECT valor::timestamptz FROM app.configuracion_sistema WHERE clave = 'fecha_referencia'),
    TIMESTAMPTZ '2026-12-16 12:00:00-03'
  );
$$;


ALTER FUNCTION app.fn_fecha_referencia() OWNER TO app_migrator;

--
-- Name: fn_ofertas_cupo_no_delete(); Type: FUNCTION; Schema: app; Owner: app_migrator
--

CREATE FUNCTION app.fn_ofertas_cupo_no_delete() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  RAISE EXCEPTION 'Las ofertas de cupo no se pueden eliminar';
END;
$$;


ALTER FUNCTION app.fn_ofertas_cupo_no_delete() OWNER TO app_migrator;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: agenda; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.agenda (
    cita_id integer NOT NULL,
    cita_codigo text NOT NULL,
    centro_id integer NOT NULL,
    fecha_hora timestamp with time zone NOT NULL,
    duracion_min smallint NOT NULL,
    fecha_fin timestamp with time zone NOT NULL,
    profesional_id integer NOT NULL,
    box text NOT NULL,
    especialidad_codigo smallint NOT NULL,
    tipo_consulta_codigo smallint NOT NULL,
    paciente_id integer NOT NULL,
    estado_cita_id smallint NOT NULL,
    CONSTRAINT chk_agenda_box_no_vacio CHECK ((btrim(box) <> ''::text)),
    CONSTRAINT chk_agenda_cita_codigo_no_vacio CHECK ((btrim(cita_codigo) <> ''::text)),
    CONSTRAINT chk_agenda_duracion_positiva CHECK ((duracion_min > 0)),
    CONSTRAINT chk_agenda_fecha_fin_valida CHECK ((fecha_fin > fecha_hora))
);


ALTER TABLE app.agenda OWNER TO app_migrator;

--
-- Name: agenda_cita_id_seq; Type: SEQUENCE; Schema: app; Owner: app_migrator
--

ALTER TABLE app.agenda ALTER COLUMN cita_id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME app.agenda_cita_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: centros_salud; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.centros_salud (
    centro_id integer NOT NULL,
    nombre text NOT NULL,
    codigo_deis text NOT NULL,
    comuna_codigo integer NOT NULL,
    CONSTRAINT chk_centros_salud_id_positivo CHECK ((centro_id > 0))
);


ALTER TABLE app.centros_salud OWNER TO app_migrator;

--
-- Name: comunas; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.comunas (
    comuna_codigo integer NOT NULL,
    region_codigo smallint NOT NULL,
    nombre text NOT NULL,
    CONSTRAINT ck_comunas_codigo_pos CHECK ((comuna_codigo > 0))
);


ALTER TABLE app.comunas OWNER TO app_migrator;

--
-- Name: configuracion_sistema; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.configuracion_sistema (
    clave text NOT NULL,
    valor text NOT NULL,
    actualizado_en timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE app.configuracion_sistema OWNER TO app_migrator;

--
-- Name: especialidades; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.especialidades (
    especialidad_codigo smallint NOT NULL,
    nombre text NOT NULL
);


ALTER TABLE app.especialidades OWNER TO app_migrator;

--
-- Name: estados_cita; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.estados_cita (
    estado_cita_id smallint NOT NULL,
    codigo text NOT NULL,
    nombre text NOT NULL,
    es_final boolean DEFAULT false NOT NULL,
    CONSTRAINT chk_estados_cita_codigo_no_vacio CHECK ((btrim(codigo) <> ''::text)),
    CONSTRAINT chk_estados_cita_id_positivo CHECK ((estado_cita_id > 0)),
    CONSTRAINT chk_estados_cita_nombre_no_vacio CHECK ((btrim(nombre) <> ''::text))
);


ALTER TABLE app.estados_cita OWNER TO app_migrator;

--
-- Name: estados_cita_transiciones; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.estados_cita_transiciones (
    desde_estado_id smallint NOT NULL,
    hacia_estado_id smallint NOT NULL,
    CONSTRAINT chk_transicion_no_mismo_estado CHECK ((desde_estado_id <> hacia_estado_id))
);


ALTER TABLE app.estados_cita_transiciones OWNER TO app_migrator;

--
-- Name: estados_oferta; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.estados_oferta (
    estado_oferta_id smallint NOT NULL,
    codigo text NOT NULL,
    nombre text NOT NULL,
    es_final boolean DEFAULT false NOT NULL,
    CONSTRAINT chk_estados_oferta_codigo_no_vacio CHECK ((btrim(codigo) <> ''::text)),
    CONSTRAINT chk_estados_oferta_id_positivo CHECK ((estado_oferta_id > 0)),
    CONSTRAINT chk_estados_oferta_nombre_no_vacio CHECK ((btrim(nombre) <> ''::text))
);


ALTER TABLE app.estados_oferta OWNER TO app_migrator;

--
-- Name: goose_db_version; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.goose_db_version (
    id integer NOT NULL,
    version_id bigint NOT NULL,
    is_applied boolean NOT NULL,
    tstamp timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE app.goose_db_version OWNER TO app_migrator;

--
-- Name: goose_db_version_id_seq; Type: SEQUENCE; Schema: app; Owner: app_migrator
--

ALTER TABLE app.goose_db_version ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME app.goose_db_version_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: historial_asistencia; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.historial_asistencia (
    historial_id integer NOT NULL,
    paciente_id integer NOT NULL,
    fecha date NOT NULL,
    estado_cita_id smallint NOT NULL,
    CONSTRAINT chk_historial_estado_final CHECK ((estado_cita_id = ANY (ARRAY[4, 5, 6])))
);


ALTER TABLE app.historial_asistencia OWNER TO app_migrator;

--
-- Name: historial_asistencia_historial_id_seq; Type: SEQUENCE; Schema: app; Owner: app_migrator
--

ALTER TABLE app.historial_asistencia ALTER COLUMN historial_id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME app.historial_asistencia_historial_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: lista_espera; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.lista_espera (
    lista_espera_id integer NOT NULL,
    paciente_id integer NOT NULL,
    centro_id integer NOT NULL,
    especialidad_codigo smallint NOT NULL,
    prioridad_id smallint NOT NULL,
    fecha_ingreso date NOT NULL
);


ALTER TABLE app.lista_espera OWNER TO app_migrator;

--
-- Name: lista_espera_lista_espera_id_seq; Type: SEQUENCE; Schema: app; Owner: app_migrator
--

ALTER TABLE app.lista_espera ALTER COLUMN lista_espera_id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME app.lista_espera_lista_espera_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: ofertas_cupo; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.ofertas_cupo (
    oferta_id integer NOT NULL,
    cita_id integer NOT NULL,
    paciente_id integer NOT NULL,
    estado_oferta_id smallint NOT NULL,
    fecha_hora timestamp with time zone DEFAULT app.fn_fecha_referencia() NOT NULL
);


ALTER TABLE app.ofertas_cupo OWNER TO app_migrator;

--
-- Name: ofertas_cupo_oferta_id_seq; Type: SEQUENCE; Schema: app; Owner: app_migrator
--

ALTER TABLE app.ofertas_cupo ALTER COLUMN oferta_id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME app.ofertas_cupo_oferta_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: pacientes; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.pacientes (
    paciente_id integer NOT NULL,
    numero_identificador text NOT NULL,
    tipo_identificador_codigo integer DEFAULT 7 NOT NULL,
    CONSTRAINT chk_pacientes_id_positivo CHECK ((paciente_id > 0)),
    CONSTRAINT chk_pacientes_num_no_vacio CHECK ((btrim(numero_identificador) <> ''::text))
);


ALTER TABLE app.pacientes OWNER TO app_migrator;

--
-- Name: prioridades_espera; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.prioridades_espera (
    prioridad_id smallint NOT NULL,
    codigo text NOT NULL,
    nombre text NOT NULL,
    CONSTRAINT chk_prioridades_espera_codigo_no_vacio CHECK ((btrim(codigo) <> ''::text)),
    CONSTRAINT chk_prioridades_espera_id_positivo CHECK ((prioridad_id > 0)),
    CONSTRAINT chk_prioridades_espera_nombre_no_vacio CHECK ((btrim(nombre) <> ''::text))
);


ALTER TABLE app.prioridades_espera OWNER TO app_migrator;

--
-- Name: profesionales; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.profesionales (
    profesional_id integer NOT NULL,
    profesional_name text NOT NULL,
    especialidad_codigo smallint NOT NULL,
    centro_id integer DEFAULT 1 NOT NULL,
    CONSTRAINT chk_profesionales_id_positivo CHECK ((profesional_id > 0)),
    CONSTRAINT chk_profesionales_name_no_vacio CHECK ((btrim(profesional_name) <> ''::text))
);


ALTER TABLE app.profesionales OWNER TO app_migrator;

--
-- Name: regiones; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.regiones (
    region_codigo smallint NOT NULL,
    nombre text NOT NULL,
    CONSTRAINT ck_regiones_codigo_pos CHECK ((region_codigo > 0))
);


ALTER TABLE app.regiones OWNER TO app_migrator;

--
-- Name: tipo_identificador; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.tipo_identificador (
    codigo integer NOT NULL,
    valor character varying(100) NOT NULL,
    CONSTRAINT ck_tipo_identificador_codigo_pos CHECK ((codigo > 0))
);


ALTER TABLE app.tipo_identificador OWNER TO app_migrator;

--
-- Name: tipos_consulta; Type: TABLE; Schema: app; Owner: app_migrator
--

CREATE TABLE app.tipos_consulta (
    tipo_consulta_codigo smallint NOT NULL,
    nombre text NOT NULL,
    CONSTRAINT chk_tipos_consulta_codigo_positivo CHECK ((tipo_consulta_codigo > 0)),
    CONSTRAINT chk_tipos_consulta_nombre_no_vacio CHECK ((btrim(nombre) <> ''::text))
);


ALTER TABLE app.tipos_consulta OWNER TO app_migrator;

--
-- Name: TABLE tipos_consulta; Type: COMMENT; Schema: app; Owner: app_migrator
--

COMMENT ON TABLE app.tipos_consulta IS 'Catálogo oficial de tipos de consulta clínica según Norma Técnica N°231 (origen: consulta_clinica_v1.0.0.csv).';


--
-- Name: COLUMN tipos_consulta.tipo_consulta_codigo; Type: COMMENT; Schema: app; Owner: app_migrator
--

COMMENT ON COLUMN app.tipos_consulta.tipo_consulta_codigo IS 'Código oficial numérico del tipo de consulta según Norma Técnica N°231 (origen: consulta_clinica_v1.0.0.csv, columna Código).';


--
-- Name: COLUMN tipos_consulta.nombre; Type: COMMENT; Schema: app; Owner: app_migrator
--

COMMENT ON COLUMN app.tipos_consulta.nombre IS 'Glosa oficial del tipo de consulta según Norma Técnica N°231 (origen: consulta_clinica_v1.0.0.csv, columna Valor).';


--
-- Name: v_comunas_con_centros; Type: VIEW; Schema: app; Owner: app_migrator
--

CREATE VIEW app.v_comunas_con_centros AS
 SELECT c.comuna_codigo,
    c.nombre AS comuna_nombre,
    r.region_codigo,
    r.nombre AS region_nombre
   FROM (app.comunas c
     JOIN app.regiones r ON ((r.region_codigo = c.region_codigo)))
  WHERE (EXISTS ( SELECT 1
           FROM app.centros_salud cs
          WHERE (cs.comuna_codigo = c.comuna_codigo)));


ALTER VIEW app.v_comunas_con_centros OWNER TO app_migrator;

--
-- Name: v_regiones_con_centros; Type: VIEW; Schema: app; Owner: app_migrator
--

CREATE VIEW app.v_regiones_con_centros AS
 SELECT region_codigo,
    nombre AS region_nombre
   FROM app.regiones r
  WHERE (EXISTS ( SELECT 1
           FROM (app.comunas c
             JOIN app.centros_salud cs ON ((cs.comuna_codigo = c.comuna_codigo)))
          WHERE (c.region_codigo = r.region_codigo)));


ALTER VIEW app.v_regiones_con_centros OWNER TO app_migrator;

--
-- Data for Name: agenda; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.agenda (cita_id, cita_codigo, centro_id, fecha_hora, duracion_min, fecha_fin, profesional_id, box, especialidad_codigo, tipo_consulta_codigo, paciente_id, estado_cita_id) FROM stdin;
1	CIT-0001	1	2026-12-16 09:00:00-03	30	2026-12-16 09:30:00-03	1	B1	3	2	191	4
2	CIT-0002	1	2026-12-16 09:00:00-03	30	2026-12-16 09:30:00-03	2	B2	3	1	206	4
3	CIT-0003	1	2026-12-16 09:00:00-03	30	2026-12-16 09:30:00-03	3	B3	53	2	144	4
4	CIT-0004	1	2026-12-16 09:00:00-03	30	2026-12-16 09:30:00-03	4	B4	53	1	136	4
5	CIT-0005	1	2026-12-16 09:00:00-03	30	2026-12-16 09:30:00-03	5	B5	12	2	138	4
6	CIT-0006	1	2026-12-16 09:00:00-03	30	2026-12-16 09:30:00-03	6	B6	18	1	203	6
7	CIT-0007	1	2026-12-16 09:00:00-03	30	2026-12-16 09:30:00-03	7	B7	30	2	156	4
8	CIT-0008	1	2026-12-16 09:00:00-03	30	2026-12-16 09:30:00-03	8	B8	48	1	202	4
9	CIT-0009	1	2026-12-16 09:30:00-03	30	2026-12-16 10:00:00-03	1	B1	3	2	168	6
10	CIT-0010	1	2026-12-16 09:30:00-03	30	2026-12-16 10:00:00-03	2	B2	3	2	235	4
11	CIT-0011	1	2026-12-16 09:30:00-03	30	2026-12-16 10:00:00-03	3	B3	53	1	155	4
12	CIT-0012	1	2026-12-16 09:30:00-03	30	2026-12-16 10:00:00-03	4	B4	53	1	178	4
13	CIT-0013	1	2026-12-16 09:30:00-03	30	2026-12-16 10:00:00-03	5	B5	12	1	115	6
14	CIT-0014	1	2026-12-16 09:30:00-03	30	2026-12-16 10:00:00-03	6	B6	18	2	194	4
15	CIT-0015	1	2026-12-16 09:30:00-03	30	2026-12-16 10:00:00-03	7	B7	30	1	210	4
16	CIT-0016	1	2026-12-16 09:30:00-03	30	2026-12-16 10:00:00-03	8	B8	48	1	152	4
17	CIT-0017	1	2026-12-16 10:00:00-03	30	2026-12-16 10:30:00-03	1	B1	3	1	122	4
18	CIT-0018	1	2026-12-16 10:00:00-03	30	2026-12-16 10:30:00-03	2	B2	3	2	172	4
19	CIT-0019	1	2026-12-16 10:00:00-03	30	2026-12-16 10:30:00-03	3	B3	53	1	138	4
20	CIT-0020	1	2026-12-16 10:00:00-03	30	2026-12-16 10:30:00-03	4	B4	53	1	217	4
21	CIT-0021	1	2026-12-16 10:00:00-03	30	2026-12-16 10:30:00-03	5	B5	12	2	184	6
22	CIT-0022	1	2026-12-16 10:00:00-03	30	2026-12-16 10:30:00-03	6	B6	18	2	220	4
23	CIT-0023	1	2026-12-16 10:00:00-03	30	2026-12-16 10:30:00-03	7	B7	30	2	134	4
24	CIT-0024	1	2026-12-16 10:00:00-03	30	2026-12-16 10:30:00-03	8	B8	48	2	222	4
25	CIT-0025	1	2026-12-16 10:30:00-03	30	2026-12-16 11:00:00-03	1	B1	3	1	193	4
26	CIT-0026	1	2026-12-16 10:30:00-03	30	2026-12-16 11:00:00-03	2	B2	3	2	239	6
27	CIT-0027	1	2026-12-16 10:30:00-03	30	2026-12-16 11:00:00-03	3	B3	53	1	178	4
28	CIT-0028	1	2026-12-16 10:30:00-03	30	2026-12-16 11:00:00-03	4	B4	53	2	220	4
29	CIT-0029	1	2026-12-16 10:30:00-03	30	2026-12-16 11:00:00-03	5	B5	12	1	188	4
30	CIT-0030	1	2026-12-16 10:30:00-03	30	2026-12-16 11:00:00-03	6	B6	18	2	181	6
31	CIT-0031	1	2026-12-16 10:30:00-03	30	2026-12-16 11:00:00-03	7	B7	30	2	231	4
32	CIT-0032	1	2026-12-16 10:30:00-03	30	2026-12-16 11:00:00-03	8	B8	48	2	153	4
33	CIT-0033	1	2026-12-16 11:00:00-03	30	2026-12-16 11:30:00-03	1	B1	3	1	175	4
34	CIT-0034	1	2026-12-16 11:00:00-03	30	2026-12-16 11:30:00-03	2	B2	3	2	212	4
35	CIT-0035	1	2026-12-16 11:00:00-03	30	2026-12-16 11:30:00-03	3	B3	53	2	101	4
36	CIT-0036	1	2026-12-16 11:00:00-03	30	2026-12-16 11:30:00-03	4	B4	53	1	100	4
37	CIT-0037	1	2026-12-16 11:00:00-03	30	2026-12-16 11:30:00-03	5	B5	12	2	222	4
38	CIT-0038	1	2026-12-16 11:00:00-03	30	2026-12-16 11:30:00-03	6	B6	18	2	195	4
39	CIT-0039	1	2026-12-16 11:00:00-03	30	2026-12-16 11:30:00-03	7	B7	30	2	114	6
40	CIT-0040	1	2026-12-16 11:00:00-03	30	2026-12-16 11:30:00-03	8	B8	48	1	211	4
41	CIT-0041	1	2026-12-16 11:30:00-03	30	2026-12-16 12:00:00-03	1	B1	3	1	188	4
42	CIT-0042	1	2026-12-16 11:30:00-03	30	2026-12-16 12:00:00-03	2	B2	3	2	236	4
43	CIT-0043	1	2026-12-16 11:30:00-03	30	2026-12-16 12:00:00-03	3	B3	53	1	103	4
44	CIT-0044	1	2026-12-16 11:30:00-03	30	2026-12-16 12:00:00-03	4	B4	53	2	229	4
45	CIT-0045	1	2026-12-16 11:30:00-03	30	2026-12-16 12:00:00-03	5	B5	12	2	190	6
46	CIT-0046	1	2026-12-16 11:30:00-03	30	2026-12-16 12:00:00-03	6	B6	18	2	127	4
47	CIT-0047	1	2026-12-16 11:30:00-03	30	2026-12-16 12:00:00-03	7	B7	30	2	240	4
48	CIT-0048	1	2026-12-16 11:30:00-03	30	2026-12-16 12:00:00-03	8	B8	48	1	228	6
49	CIT-0049	1	2026-12-16 14:00:00-03	30	2026-12-16 14:30:00-03	1	B1	3	1	52	1
50	CIT-0050	1	2026-12-16 14:30:00-03	30	2026-12-16 15:00:00-03	1	B1	3	1	124	2
51	CIT-0051	1	2026-12-16 15:00:00-03	30	2026-12-16 15:30:00-03	1	B1	3	2	206	2
52	CIT-0052	1	2026-12-17 09:00:00-03	30	2026-12-17 09:30:00-03	1	B1	3	1	126	5
53	CIT-0053	1	2026-12-17 09:00:00-03	30	2026-12-17 09:30:00-03	2	B2	3	1	111	1
54	CIT-0054	1	2026-12-17 09:00:00-03	30	2026-12-17 09:30:00-03	3	B3	53	2	209	1
55	CIT-0055	1	2026-12-17 09:00:00-03	30	2026-12-17 09:30:00-03	4	B4	53	2	213	2
56	CIT-0056	1	2026-12-17 09:00:00-03	30	2026-12-17 09:30:00-03	5	B5	12	2	104	2
57	CIT-0057	1	2026-12-17 09:00:00-03	30	2026-12-17 09:30:00-03	6	B6	18	1	176	2
58	CIT-0058	1	2026-12-17 09:00:00-03	30	2026-12-17 09:30:00-03	7	B7	30	1	148	2
59	CIT-0059	1	2026-12-17 09:00:00-03	30	2026-12-17 09:30:00-03	8	B8	48	2	208	1
60	CIT-0060	1	2026-12-17 09:30:00-03	30	2026-12-17 10:00:00-03	1	B1	3	1	193	2
61	CIT-0061	1	2026-12-17 09:30:00-03	30	2026-12-17 10:00:00-03	2	B2	3	2	221	1
62	CIT-0062	1	2026-12-17 09:30:00-03	30	2026-12-17 10:00:00-03	3	B3	53	2	144	2
63	CIT-0063	1	2026-12-17 09:30:00-03	30	2026-12-17 10:00:00-03	4	B4	53	2	199	2
64	CIT-0064	1	2026-12-17 09:30:00-03	30	2026-12-17 10:00:00-03	5	B5	12	2	100	2
65	CIT-0065	1	2026-12-17 09:30:00-03	30	2026-12-17 10:00:00-03	6	B6	18	2	141	1
66	CIT-0066	1	2026-12-17 09:30:00-03	30	2026-12-17 10:00:00-03	7	B7	30	2	158	2
67	CIT-0067	1	2026-12-17 09:30:00-03	30	2026-12-17 10:00:00-03	8	B8	48	2	220	2
68	CIT-0068	1	2026-12-17 10:00:00-03	30	2026-12-17 10:30:00-03	1	B1	3	1	200	2
69	CIT-0069	1	2026-12-17 10:00:00-03	30	2026-12-17 10:30:00-03	2	B2	3	1	166	1
70	CIT-0070	1	2026-12-17 10:00:00-03	30	2026-12-17 10:30:00-03	3	B3	53	1	161	2
71	CIT-0071	1	2026-12-17 10:00:00-03	30	2026-12-17 10:30:00-03	4	B4	53	2	139	2
72	CIT-0072	1	2026-12-17 10:00:00-03	30	2026-12-17 10:30:00-03	5	B5	12	1	128	1
73	CIT-0073	1	2026-12-17 10:00:00-03	30	2026-12-17 10:30:00-03	6	B6	18	1	145	1
74	CIT-0074	1	2026-12-17 10:00:00-03	30	2026-12-17 10:30:00-03	7	B7	30	2	203	1
75	CIT-0075	1	2026-12-17 10:00:00-03	30	2026-12-17 10:30:00-03	8	B8	48	2	199	2
76	CIT-0076	1	2026-12-17 10:30:00-03	30	2026-12-17 11:00:00-03	1	B1	3	2	144	1
77	CIT-0077	1	2026-12-17 10:30:00-03	30	2026-12-17 11:00:00-03	2	B2	3	2	108	1
78	CIT-0078	1	2026-12-17 10:30:00-03	30	2026-12-17 11:00:00-03	3	B3	53	2	213	1
79	CIT-0079	1	2026-12-17 10:30:00-03	30	2026-12-17 11:00:00-03	4	B4	53	2	158	2
80	CIT-0080	1	2026-12-17 10:30:00-03	30	2026-12-17 11:00:00-03	5	B5	12	2	210	1
81	CIT-0081	1	2026-12-17 10:30:00-03	30	2026-12-17 11:00:00-03	6	B6	18	2	202	2
82	CIT-0082	1	2026-12-17 10:30:00-03	30	2026-12-17 11:00:00-03	7	B7	30	2	194	2
83	CIT-0083	1	2026-12-17 10:30:00-03	30	2026-12-17 11:00:00-03	8	B8	48	1	125	2
84	CIT-0084	1	2026-12-17 11:00:00-03	30	2026-12-17 11:30:00-03	1	B1	3	1	199	2
85	CIT-0085	1	2026-12-17 11:00:00-03	30	2026-12-17 11:30:00-03	2	B2	3	1	112	2
86	CIT-0086	1	2026-12-17 11:00:00-03	30	2026-12-17 11:30:00-03	3	B3	53	2	60	2
87	CIT-0087	1	2026-12-17 11:00:00-03	30	2026-12-17 11:30:00-03	4	B4	53	1	212	2
88	CIT-0088	1	2026-12-17 11:00:00-03	30	2026-12-17 11:30:00-03	5	B5	12	2	201	2
89	CIT-0089	1	2026-12-17 11:00:00-03	30	2026-12-17 11:30:00-03	6	B6	18	2	110	2
90	CIT-0090	1	2026-12-17 11:00:00-03	30	2026-12-17 11:30:00-03	7	B7	30	2	113	2
91	CIT-0091	1	2026-12-17 11:00:00-03	30	2026-12-17 11:30:00-03	8	B8	48	2	153	1
92	CIT-0092	1	2026-12-17 11:30:00-03	30	2026-12-17 12:00:00-03	1	B1	3	2	160	5
93	CIT-0093	1	2026-12-17 11:30:00-03	30	2026-12-17 12:00:00-03	2	B2	3	2	170	2
94	CIT-0094	1	2026-12-17 11:30:00-03	30	2026-12-17 12:00:00-03	3	B3	53	1	219	1
95	CIT-0095	1	2026-12-17 11:30:00-03	30	2026-12-17 12:00:00-03	4	B4	53	2	131	2
96	CIT-0096	1	2026-12-17 11:30:00-03	30	2026-12-17 12:00:00-03	5	B5	12	2	139	1
97	CIT-0097	1	2026-12-17 11:30:00-03	30	2026-12-17 12:00:00-03	6	B6	18	2	140	5
98	CIT-0098	1	2026-12-17 11:30:00-03	30	2026-12-17 12:00:00-03	7	B7	30	1	161	1
99	CIT-0099	1	2026-12-17 11:30:00-03	30	2026-12-17 12:00:00-03	8	B8	48	1	125	1
100	CIT-0100	1	2026-12-17 14:00:00-03	30	2026-12-17 14:30:00-03	1	B1	3	2	105	2
101	CIT-0101	1	2026-12-17 14:30:00-03	30	2026-12-17 15:00:00-03	1	B1	3	2	207	2
102	CIT-0102	1	2026-12-17 15:00:00-03	30	2026-12-17 15:30:00-03	1	B1	3	2	122	1
103	CIT-0103	1	2026-12-18 09:00:00-03	30	2026-12-18 09:30:00-03	1	B1	3	1	213	1
104	CIT-0104	1	2026-12-18 09:00:00-03	30	2026-12-18 09:30:00-03	2	B2	3	1	219	2
105	CIT-0105	1	2026-12-18 09:00:00-03	30	2026-12-18 09:30:00-03	3	B3	53	2	228	2
106	CIT-0106	1	2026-12-18 09:00:00-03	30	2026-12-18 09:30:00-03	4	B4	53	1	124	2
107	CIT-0107	1	2026-12-18 09:00:00-03	30	2026-12-18 09:30:00-03	5	B5	12	1	173	2
108	CIT-0108	1	2026-12-18 09:00:00-03	30	2026-12-18 09:30:00-03	6	B6	18	2	130	2
109	CIT-0109	1	2026-12-18 09:00:00-03	30	2026-12-18 09:30:00-03	7	B7	30	1	240	2
110	CIT-0110	1	2026-12-18 09:00:00-03	30	2026-12-18 09:30:00-03	8	B8	48	2	216	2
111	CIT-0111	1	2026-12-18 09:30:00-03	30	2026-12-18 10:00:00-03	1	B1	3	2	101	1
112	CIT-0112	1	2026-12-18 09:30:00-03	30	2026-12-18 10:00:00-03	2	B2	3	2	125	1
113	CIT-0113	1	2026-12-18 09:30:00-03	30	2026-12-18 10:00:00-03	3	B3	53	1	114	2
114	CIT-0114	1	2026-12-18 09:30:00-03	30	2026-12-18 10:00:00-03	4	B4	53	1	180	1
115	CIT-0115	1	2026-12-18 09:30:00-03	30	2026-12-18 10:00:00-03	5	B5	12	2	161	2
116	CIT-0116	1	2026-12-18 09:30:00-03	30	2026-12-18 10:00:00-03	6	B6	18	2	230	1
117	CIT-0117	1	2026-12-18 09:30:00-03	30	2026-12-18 10:00:00-03	7	B7	30	2	194	2
118	CIT-0118	1	2026-12-18 09:30:00-03	30	2026-12-18 10:00:00-03	8	B8	48	2	105	2
119	CIT-0119	1	2026-12-18 10:00:00-03	30	2026-12-18 10:30:00-03	1	B1	3	2	130	2
120	CIT-0120	1	2026-12-18 10:00:00-03	30	2026-12-18 10:30:00-03	2	B2	3	2	194	2
121	CIT-0121	1	2026-12-18 10:00:00-03	30	2026-12-18 10:30:00-03	3	B3	53	2	202	1
122	CIT-0122	1	2026-12-18 10:00:00-03	30	2026-12-18 10:30:00-03	4	B4	53	1	206	2
123	CIT-0123	1	2026-12-18 10:00:00-03	30	2026-12-18 10:30:00-03	5	B5	12	1	203	2
124	CIT-0124	1	2026-12-18 10:00:00-03	30	2026-12-18 10:30:00-03	6	B6	18	1	124	2
125	CIT-0125	1	2026-12-18 10:00:00-03	30	2026-12-18 10:30:00-03	7	B7	30	2	142	1
126	CIT-0126	1	2026-12-18 10:00:00-03	30	2026-12-18 10:30:00-03	8	B8	48	2	238	2
127	CIT-0127	1	2026-12-18 10:30:00-03	30	2026-12-18 11:00:00-03	1	B1	3	2	208	2
128	CIT-0128	1	2026-12-18 10:30:00-03	30	2026-12-18 11:00:00-03	2	B2	3	1	105	2
129	CIT-0129	1	2026-12-18 10:30:00-03	30	2026-12-18 11:00:00-03	3	B3	53	2	150	2
130	CIT-0130	1	2026-12-18 10:30:00-03	30	2026-12-18 11:00:00-03	4	B4	53	2	196	2
131	CIT-0131	1	2026-12-18 10:30:00-03	30	2026-12-18 11:00:00-03	5	B5	12	2	236	1
132	CIT-0132	1	2026-12-18 10:30:00-03	30	2026-12-18 11:00:00-03	6	B6	18	1	173	2
133	CIT-0133	1	2026-12-18 10:30:00-03	30	2026-12-18 11:00:00-03	7	B7	30	2	218	2
134	CIT-0134	1	2026-12-18 10:30:00-03	30	2026-12-18 11:00:00-03	8	B8	48	1	194	1
135	CIT-0135	1	2026-12-18 11:00:00-03	30	2026-12-18 11:30:00-03	1	B1	3	1	173	1
136	CIT-0136	1	2026-12-18 11:00:00-03	30	2026-12-18 11:30:00-03	2	B2	3	1	150	2
137	CIT-0137	1	2026-12-18 11:00:00-03	30	2026-12-18 11:30:00-03	3	B3	53	1	139	1
138	CIT-0138	1	2026-12-18 11:00:00-03	30	2026-12-18 11:30:00-03	4	B4	53	2	148	1
139	CIT-0139	1	2026-12-18 11:00:00-03	30	2026-12-18 11:30:00-03	5	B5	12	2	166	1
140	CIT-0140	1	2026-12-18 11:00:00-03	30	2026-12-18 11:30:00-03	6	B6	18	2	145	1
141	CIT-0141	1	2026-12-18 11:00:00-03	30	2026-12-18 11:30:00-03	7	B7	30	2	164	2
142	CIT-0142	1	2026-12-18 11:00:00-03	30	2026-12-18 11:30:00-03	8	B8	48	2	230	2
143	CIT-0143	1	2026-12-18 11:30:00-03	30	2026-12-18 12:00:00-03	1	B1	3	2	202	1
144	CIT-0144	1	2026-12-18 11:30:00-03	30	2026-12-18 12:00:00-03	2	B2	3	2	119	2
145	CIT-0145	1	2026-12-18 11:30:00-03	30	2026-12-18 12:00:00-03	3	B3	53	2	105	2
146	CIT-0146	1	2026-12-18 11:30:00-03	30	2026-12-18 12:00:00-03	4	B4	53	2	100	5
147	CIT-0147	1	2026-12-18 11:30:00-03	30	2026-12-18 12:00:00-03	5	B5	12	2	231	2
148	CIT-0148	1	2026-12-18 11:30:00-03	30	2026-12-18 12:00:00-03	6	B6	18	1	226	5
149	CIT-0149	1	2026-12-18 11:30:00-03	30	2026-12-18 12:00:00-03	7	B7	30	2	106	2
150	CIT-0150	1	2026-12-18 11:30:00-03	30	2026-12-18 12:00:00-03	8	B8	48	2	142	2
151	CIT-0151	1	2026-12-18 14:00:00-03	30	2026-12-18 14:30:00-03	1	B1	3	2	198	1
152	CIT-0152	1	2026-12-18 14:30:00-03	30	2026-12-18 15:00:00-03	1	B1	3	2	188	1
153	CIT-0153	1	2026-12-18 15:00:00-03	30	2026-12-18 15:30:00-03	1	B1	3	2	151	1
\.


--
-- Data for Name: centros_salud; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.centros_salud (centro_id, nombre, codigo_deis, comuna_codigo) FROM stdin;
1	Centro Médico Aurora Providencia (ficticio)	999001	13123
2	Centro Médico Aurora Ñuñoa (ficticio)	999002	13120
\.


--
-- Data for Name: comunas; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.comunas (comuna_codigo, region_codigo, nombre) FROM stdin;
1101	1	Iquique
1107	1	Alto Hospicio
1401	1	Pozo Almonte
1402	1	Camiña
1403	1	Colchane
1404	1	Huara
1405	1	Pica
2101	2	Antofagasta
2102	2	Mejillones
2103	2	Sierra Gorda
2104	2	Taltal
2201	2	Calama
2202	2	Ollagüe
2203	2	San Pedro de Atacama
2301	2	Tocopilla
2302	2	María Elena
3101	3	Copiapó
3102	3	Caldera
3103	3	Tierra Amarilla
3201	3	Chañaral
3202	3	Diego de Almagro
3301	3	Vallenar
3302	3	Alto del Carmen
3303	3	Freirina
3304	3	Huasco
4101	4	La Serena
4102	4	Coquimbo
4103	4	Andacollo
4104	4	La Higuera
4105	4	Paiguano
4106	4	Vicuña
4201	4	Illapel
4202	4	Canela
4203	4	Los Vilos
4204	4	Salamanca
4301	4	Ovalle
4302	4	Combarbalá
4303	4	Monte Patria
4304	4	Punitaqui
4305	4	Río Hurtado
5101	5	Valparaíso
5102	5	Casablanca
5103	5	Concón
5104	5	Juan Fernández
5105	5	Puchuncaví
5107	5	Quintero
5109	5	Viña del Mar
5201	5	Isla de Pascua
5301	5	Los Andes
5302	5	Calle Larga
5303	5	Rinconada
5304	5	San Esteban
5401	5	La Ligua
5402	5	Cabildo
5403	5	Papudo
5404	5	Petorca
5405	5	Zapallar
5501	5	Quillota
5502	5	Calera
5503	5	Hijuelas
5504	5	La Cruz
5506	5	Nogales
5601	5	San Antonio
5602	5	Algarrobo
5603	5	Cartagena
5604	5	El Quisco
5605	5	El Tabo
5606	5	Santo Domingo
5701	5	San Felipe
5702	5	Catemu
5703	5	Llaillay
5704	5	Panquehue
5705	5	Putaendo
5706	5	Santa María
5801	5	Quilpué
5802	5	Limache
5803	5	Olmué
5804	5	Villa Alemana
6101	6	Rancagua
6102	6	Codegua
6103	6	Coinco
6104	6	Coltauco
6105	6	Doñihue
6106	6	Graneros
6107	6	Las Cabras
6108	6	Machalí
6109	6	Malloa
6110	6	Mostazal
6111	6	Olivar
6112	6	Peumo
6113	6	Pichidegua
6114	6	Quinta de Tilcoco
6115	6	Rengo
6116	6	Requínoa
6117	6	San Vicente
6201	6	Pichilemu
6202	6	La Estrella
6203	6	Litueche
6204	6	Marchihue
6205	6	Navidad
6206	6	Paredones
6301	6	San Fernando
6302	6	Chépica
6303	6	Chimbarongo
6304	6	Lolol
6305	6	Nancagua
6306	6	Palmilla
6307	6	Peralillo
6308	6	Placilla
6309	6	Pumanque
6310	6	Santa Cruz
7101	7	Talca
7102	7	Constitución
7103	7	Curepto
7104	7	Empedrado
7105	7	Maule
7106	7	Pelarco
7107	7	Pencahue
7108	7	Río Claro
7109	7	San Clemente
7110	7	San Rafael
7201	7	Cauquenes
7202	7	Chanco
7203	7	Pelluhue
7301	7	Curicó
7302	7	Hualañé
7303	7	Licantén
7304	7	Molina
7305	7	Rauco
7306	7	Romeral
7307	7	Sagrada Familia
7308	7	Teno
7309	7	Vichuquén
7401	7	Linares
7402	7	Colbún
7403	7	Longaví
7404	7	Parral
7405	7	Retiro
7406	7	San Javier
7407	7	Villa Alegre
7408	7	Yerbas Buenas
8101	8	Concepción
8102	8	Coronel
8103	8	Chiguayante
8104	8	Florida
8105	8	Hualqui
8106	8	Lota
8107	8	Penco
8108	8	San Pedro de la Paz
8109	8	Santa Juana
8110	8	Talcahuano
8111	8	Tomé
8112	8	Hualpén
8201	8	Lebu
8202	8	Arauco
8203	8	Cañete
8204	8	Contulmo
8205	8	Curanilahue
8206	8	Los Alamos
8207	8	Tirúa
8301	8	Los Angeles
8302	8	Antuco
8303	8	Cabrero
8304	8	Laja
8305	8	Mulchén
8306	8	Nacimiento
8307	8	Negrete
8308	8	Quilaco
8309	8	Quilleco
8310	8	San Rosendo
8311	8	Santa Bárbara
8312	8	Tucapel
8313	8	Yumbel
8314	8	Alto Biobío
9101	9	Temuco
9102	9	Carahue
9103	9	Cunco
9104	9	Curarrehue
9105	9	Freire
9106	9	Galvarino
9107	9	Gorbea
9108	9	Lautaro
9109	9	Loncoche
9110	9	Melipeuco
9111	9	Nueva Imperial
9112	9	Padre Las Casas
9113	9	Perquenco
9114	9	Pitrufquén
9115	9	Pucón
9116	9	Saavedra
9117	9	Teodoro Schmidt
9118	9	Toltén
9119	9	Vilcún
9120	9	Villarrica
9121	9	Cholchol
9201	9	Angol
9202	9	Collipulli
9203	9	Curacautín
9204	9	Ercilla
9205	9	Lonquimay
9206	9	Los Sauces
9207	9	Lumaco
9208	9	Purén
9209	9	Renaico
9210	9	Traiguén
9211	9	Victoria
10101	10	Puerto Montt
10102	10	Calbuco
10103	10	Cochamó
10104	10	Fresia
10105	10	Frutillar
10106	10	Los Muermos
10107	10	Llanquihue
10108	10	Maullín
10109	10	Puerto Varas
10201	10	Castro
10202	10	Ancud
10203	10	Chonchi
10204	10	Curaco de Vélez
10205	10	Dalcahue
10206	10	Puqueldón
10207	10	Queilén
10208	10	Quellón
10209	10	Quemchi
10210	10	Quinchao
10301	10	Osorno
10302	10	Puerto Octay
10303	10	Purranque
10304	10	Puyehue
10305	10	Río Negro
10306	10	San Juan de la Costa
10307	10	San Pablo
10401	10	Chaitén
10402	10	Futaleufú
10403	10	Hualaihué
10404	10	Palena
11101	11	Coyhaique
11102	11	Lago Verde
11201	11	Aysén
11202	11	Cisnes
11203	11	Guaitecas
11301	11	Cochrane
11302	11	O'Higgins
11303	11	Tortel
11401	11	Chile Chico
11402	11	Río Ibáñez
12101	12	Punta Arenas
12102	12	Laguna Blanca
12103	12	Río Verde
12104	12	San Gregorio
12201	12	Cabo de Hornos
12202	12	Antártica
12301	12	Porvenir
12302	12	Primavera
12303	12	Timaukel
12401	12	Natales
12402	12	Torres del Paine
13101	13	Santiago
13102	13	Cerrillos
13103	13	Cerro Navia
13104	13	Conchalí
13105	13	El Bosque
13106	13	Estación Central
13107	13	Huechuraba
13108	13	Independencia
13109	13	La Cisterna
13110	13	La Florida
13111	13	La Granja
13112	13	La Pintana
13113	13	La Reina
13114	13	Las Condes
13115	13	Lo Barnechea
13116	13	Lo Espejo
13117	13	Lo Prado
13118	13	Macul
13119	13	Maipú
13120	13	Ñuñoa
13121	13	Pedro Aguirre Cerda
13122	13	Peñalolén
13123	13	Providencia
13124	13	Pudahuel
13125	13	Quilicura
13126	13	Quinta Normal
13127	13	Recoleta
13128	13	Renca
13129	13	San Joaquín
13130	13	San Miguel
13131	13	San Ramón
13132	13	Vitacura
13201	13	Puente Alto
13202	13	Pirque
13203	13	San José de Maipo
13301	13	Colina
13302	13	Lampa
13303	13	Tiltil
13401	13	San Bernardo
13402	13	Buin
13403	13	Calera de Tango
13404	13	Paine
13501	13	Melipilla
13502	13	Alhué
13503	13	Curacaví
13504	13	María Pinto
13505	13	San Pedro
13601	13	Talagante
13602	13	El Monte
13603	13	Isla de Maipo
13604	13	Padre Hurtado
13605	13	Peñaflor
14101	14	Valdivia
14102	14	Corral
14103	14	Lanco
14104	14	Los Lagos
14105	14	Máfil
14106	14	Mariquina
14107	14	Paillaco
14108	14	Panguipulli
14201	14	La Unión
14202	14	Futrono
14203	14	Lago Ranco
14204	14	Río Bueno
15101	15	Arica
15102	15	Camarones
15201	15	Putre
15202	15	General Lagos
16101	16	Chillán
16102	16	Bulnes
16103	16	Chillán Viejo
16104	16	El Carmen
16105	16	Pemuco
16106	16	Pinto
16107	16	Quillón
16108	16	San Ignacio
16109	16	Yungay
16201	16	Quirihue
16202	16	Cobquecura
16203	16	Coelemu
16204	16	Ninhue
16205	16	Portezuelo
16206	16	Ranquil
16207	16	Treguaco
16301	16	San Carlos
16302	16	Coihueco
16303	16	Ñiquén
16304	16	San Fabián
16305	16	San Nicolás
\.


--
-- Data for Name: configuracion_sistema; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.configuracion_sistema (clave, valor, actualizado_en) FROM stdin;
fecha_referencia	2026-12-16 12:00:00-03:00	2026-12-20 22:02:44.678505-03
\.


--
-- Data for Name: especialidades; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.especialidades (especialidad_codigo, nombre) FROM stdin;
1	Anatomía Patológica
2	Anestesiología
3	Cardiología
4	Cirugía General
5	Cirugía de Cabeza, Cuello y Maxilofacial
6	Cirugía Cardiovascular
7	Cirugía de Tórax
8	Cirugía Plástica y Reparadora
9	Cirugía Pediátrica
10	Cirugía Vascular Periférica
11	Coloproctología
12	Dermatología
13	Diabetología
14	Endocrinología Adulto
15	Endocrinología Pediátrica
16	Enfermedades Respiratorias del Adulto
17	Enfermedades Respiratorias Pediátricas
18	Gastroenterología Adulto
19	Gastroenterología Pediátrica
20	Genética Clínica
21	Geriatría
22	Ginecología Pediátrica y de la Adolescencia
23	Hematología
24	Imagenología
25	Infectología
26	Inmunología
27	Laboratorio Clínico
28	Medicina Familiar
29	Medicina Física y Rehabilitación Adulto
30	Medicina Interna
31	Medicina Intensiva Adulto
32	Medicina Intensiva Pediátrica
33	Medicina Legal
34	Medicina Materno Fetal
35	Medicina Nuclear
36	Medicina de Urgencia
37	Nefrología Adulto
38	Nefrología Pediátrica
39	Neonatología
40	Neurocirugía
41	Neurología Adulto
42	Neurología Pediátrica
43	Obstetricia y Ginecología
44	Oftalmología
45	Oncología Médica
46	Otorrinolaringología
47	Pediatría
48	Psiquiatría Adulto
49	Psiquiatría Pediátrica y de la Adolescencia
50	Radioterapia Oncológica
51	Reumatología
52	Salud Pública
53	Traumatología y Ortopedia
54	Urología
55	Cardiología Pediátrica
56	Cirugía Digestiva
57	Cirugía Plástica y Reparadora Pediátrica
58	Ginecología
59	Hemato-Oncología Pediátrica
60	Infectología Pediátrica
61	Medicina Familiar del Niño
62	Medicina Física y Rehabilitación Pediátrica
63	Nutrición Clínica del Adulto
64	Nutrición Clínica Pediátrica
65	Reumatología Pediátrica
66	Obstetricia
67	Traumatología y Ortopedia Pediátrica
68	Urología Pediátrica
69	Ginecología Oncológica
70	Mastología (Cirugía de mamas)
71	Medicina Paliativa y de Manejo del Dolor
72	Medicina Reproductiva e Infertilidad
73	Medicina del Adolescente
74	Medicina del Deporte
75	Microbiología
76	Neurorradiología
\.


--
-- Data for Name: estados_cita; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.estados_cita (estado_cita_id, codigo, nombre, es_final) FROM stdin;
1	agendada	Agendada	f
2	confirmada	Confirmada	f
3	llego	Llegó	f
4	atendida	Atendida	t
5	cancelada	Cancelada	t
6	no_asistio	No asistió	t
\.


--
-- Data for Name: estados_cita_transiciones; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.estados_cita_transiciones (desde_estado_id, hacia_estado_id) FROM stdin;
1	2
1	5
1	6
2	3
2	5
2	6
3	4
\.


--
-- Data for Name: estados_oferta; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.estados_oferta (estado_oferta_id, codigo, nombre, es_final) FROM stdin;
1	pendiente	Pendiente de respuesta	f
2	aceptada	Aceptada	t
3	rechazada	Rechazada	t
4	sin_respuesta	Sin respuesta	t
\.


--
-- Data for Name: goose_db_version; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.goose_db_version (id, version_id, is_applied, tstamp) FROM stdin;
1	0	t	2026-12-20 00:52:38.647588
34	1	t	2026-12-20 00:53:08.339242
67	2	t	2026-12-20 20:46:32.572348
68	3	t	2026-12-21 02:09:37.876779
69	4	t	2026-12-21 02:48:49.847303
70	5	t	2026-12-21 09:42:37.113172
71	6	t	2026-12-21 10:23:03.060834
72	7	t	2026-12-21 11:51:50.177593
73	8	t	2026-12-21 22:49:13.307742
74	9	t	2026-12-21 22:54:34.355639
75	10	t	2026-12-21 23:08:27.210256
76	11	t	2026-12-21 23:36:17.685621
77	12	t	2026-12-21 23:50:51.110546
78	13	t	2026-12-22 00:21:25.371096
79	14	t	2026-12-22 00:29:32.910539
80	15	t	2026-12-22 00:44:59.904313
81	16	t	2026-12-22 00:55:32.666018
82	17	t	2026-12-22 02:07:21.937142
83	18	t	2026-12-22 02:24:13.163548
84	19	t	2026-12-22 02:30:11.631725
\.


--
-- Data for Name: historial_asistencia; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.historial_asistencia (historial_id, paciente_id, fecha, estado_cita_id) FROM stdin;
1	68	2026-06-16	4
2	144	2026-06-16	4
3	134	2026-06-17	4
4	148	2026-06-18	6
5	170	2026-06-18	4
6	20	2026-06-21	4
7	33	2026-06-22	4
8	56	2026-06-22	4
9	128	2026-06-22	4
10	220	2026-06-23	4
11	17	2026-06-24	4
12	114	2026-06-24	4
13	125	2026-06-24	4
14	139	2026-06-25	4
15	110	2026-06-26	4
16	111	2026-06-26	4
17	176	2026-06-26	4
18	128	2026-06-27	4
19	219	2026-06-28	4
20	229	2026-06-28	4
21	128	2026-06-29	4
22	151	2026-06-29	5
23	219	2026-06-29	5
24	14	2026-06-30	4
25	26	2026-06-30	4
26	131	2026-07-01	4
27	136	2026-07-01	4
28	148	2026-07-01	4
29	144	2026-07-02	4
30	229	2026-07-02	4
31	13	2026-07-03	4
32	20	2026-07-03	4
33	57	2026-07-03	4
34	175	2026-07-04	4
35	21	2026-07-05	4
36	142	2026-07-05	4
37	33	2026-07-06	4
38	144	2026-07-06	4
39	170	2026-07-06	4
40	16	2026-07-07	4
41	130	2026-07-07	4
42	173	2026-07-07	5
43	28	2026-07-08	6
44	42	2026-07-08	6
45	104	2026-07-09	4
46	188	2026-07-10	4
47	206	2026-07-10	4
48	56	2026-07-11	4
49	184	2026-07-12	4
50	196	2026-07-12	4
51	207	2026-07-12	5
52	31	2026-07-13	4
53	219	2026-07-13	4
54	52	2026-07-14	4
55	128	2026-07-14	6
56	152	2026-07-14	5
57	37	2026-07-15	4
58	63	2026-07-15	4
59	110	2026-07-15	4
60	208	2026-07-15	6
61	40	2026-07-16	4
62	178	2026-07-16	4
63	7	2026-07-17	4
64	38	2026-07-17	4
65	212	2026-07-17	4
66	238	2026-07-17	4
67	26	2026-07-18	4
68	55	2026-07-18	4
69	161	2026-07-18	4
70	7	2026-07-19	4
71	61	2026-07-20	4
72	126	2026-07-20	4
73	236	2026-07-20	5
74	11	2026-07-21	4
75	38	2026-07-21	6
76	127	2026-07-21	5
77	217	2026-07-21	4
78	222	2026-07-21	4
79	3	2026-07-22	4
80	151	2026-07-22	4
81	191	2026-07-22	4
82	200	2026-07-22	5
83	11	2026-07-23	4
84	136	2026-07-23	4
85	153	2026-07-23	5
86	218	2026-07-23	4
87	152	2026-07-24	4
88	191	2026-07-24	4
89	7	2026-07-25	4
90	21	2026-07-25	4
91	152	2026-07-26	4
92	115	2026-07-27	4
93	231	2026-07-28	4
94	212	2026-07-29	4
95	101	2026-07-31	4
96	67	2026-08-01	4
97	140	2026-08-02	4
98	160	2026-08-02	4
99	158	2026-08-03	4
100	191	2026-08-03	4
101	213	2026-08-03	4
102	18	2026-08-04	4
103	33	2026-08-04	6
104	55	2026-08-04	6
105	67	2026-08-04	4
106	145	2026-08-04	5
107	152	2026-08-04	4
108	184	2026-08-04	4
109	22	2026-08-05	4
110	127	2026-08-05	4
111	195	2026-08-05	4
112	153	2026-08-06	4
113	196	2026-08-06	4
114	226	2026-08-06	4
115	70	2026-08-07	4
116	228	2026-08-08	4
117	240	2026-08-08	4
118	198	2026-08-09	5
119	26	2026-08-11	4
120	43	2026-08-11	4
121	140	2026-08-11	4
122	155	2026-08-11	4
123	151	2026-08-12	4
124	181	2026-08-12	4
125	101	2026-08-13	4
126	203	2026-08-13	4
127	51	2026-08-14	4
128	228	2026-08-14	4
129	172	2026-08-15	4
130	199	2026-08-15	4
131	22	2026-08-16	4
132	101	2026-08-16	4
133	127	2026-08-16	4
134	210	2026-08-16	4
135	130	2026-08-17	4
136	196	2026-08-17	4
137	211	2026-08-17	4
138	13	2026-08-18	4
139	126	2026-08-19	4
140	141	2026-08-19	4
141	173	2026-08-20	6
142	201	2026-08-20	5
143	218	2026-08-20	4
144	235	2026-08-20	4
145	236	2026-08-20	4
146	178	2026-08-21	5
147	43	2026-08-22	5
148	218	2026-08-22	4
149	51	2026-08-23	4
150	175	2026-08-23	4
151	38	2026-08-24	4
152	158	2026-08-24	4
153	212	2026-08-24	4
154	57	2026-08-25	4
155	213	2026-08-25	4
156	220	2026-08-25	4
157	16	2026-08-27	4
158	202	2026-08-27	5
159	3	2026-08-28	4
160	22	2026-08-28	4
161	202	2026-08-28	4
162	20	2026-08-29	4
163	112	2026-08-29	4
164	148	2026-08-29	5
165	152	2026-08-29	4
166	194	2026-08-30	6
167	210	2026-08-30	4
168	130	2026-08-31	4
169	203	2026-09-01	4
170	229	2026-09-01	6
171	14	2026-09-02	4
172	188	2026-09-02	6
173	13	2026-09-03	4
174	17	2026-09-03	4
175	176	2026-09-03	4
176	2	2026-09-06	4
177	56	2026-09-06	4
178	231	2026-09-06	4
179	48	2026-09-07	4
180	150	2026-09-07	4
181	231	2026-09-07	4
182	70	2026-09-08	4
183	101	2026-09-08	5
184	13	2026-09-09	5
185	113	2026-09-09	5
186	190	2026-09-09	4
187	240	2026-09-09	4
188	42	2026-09-10	5
189	48	2026-09-10	4
190	104	2026-09-10	6
191	170	2026-09-10	4
192	220	2026-09-10	4
193	28	2026-09-11	4
194	105	2026-09-13	6
195	170	2026-09-13	5
196	175	2026-09-13	4
197	229	2026-09-13	5
198	148	2026-09-14	5
199	110	2026-09-15	4
200	198	2026-09-15	4
201	191	2026-09-17	4
202	126	2026-09-18	4
203	198	2026-09-18	4
204	9	2026-09-19	4
205	173	2026-09-19	6
206	181	2026-09-19	4
207	28	2026-09-20	6
208	198	2026-09-20	4
209	42	2026-09-21	6
210	70	2026-09-21	4
211	131	2026-09-21	4
212	209	2026-09-21	4
213	156	2026-09-22	4
214	158	2026-09-22	4
215	53	2026-09-23	4
216	178	2026-09-23	4
217	119	2026-09-24	4
218	14	2026-09-25	4
219	51	2026-09-25	4
220	178	2026-09-25	4
221	211	2026-09-25	6
222	38	2026-09-28	4
223	61	2026-09-28	4
224	136	2026-09-28	4
225	195	2026-09-28	4
226	111	2026-09-29	4
227	200	2026-09-29	4
228	201	2026-09-29	4
229	222	2026-09-29	4
230	48	2026-10-01	4
231	142	2026-10-01	6
232	139	2026-10-02	4
233	190	2026-10-02	4
234	240	2026-10-02	6
235	1	2026-10-03	6
236	155	2026-10-03	5
237	67	2026-10-04	4
238	168	2026-10-04	4
239	52	2026-10-05	6
240	191	2026-10-05	6
241	217	2026-10-05	5
242	31	2026-10-06	4
243	53	2026-10-07	5
244	130	2026-10-07	4
245	103	2026-10-08	4
246	126	2026-10-08	4
247	231	2026-10-08	6
248	70	2026-10-09	4
249	124	2026-10-09	4
250	208	2026-10-09	4
251	212	2026-10-09	6
252	184	2026-10-10	6
253	203	2026-10-10	4
254	230	2026-10-10	4
255	53	2026-10-11	4
256	56	2026-10-11	5
257	60	2026-10-11	4
258	139	2026-10-11	4
259	142	2026-10-11	4
260	194	2026-10-11	4
261	230	2026-10-11	6
262	219	2026-10-12	4
263	32	2026-10-13	6
264	140	2026-10-13	4
265	141	2026-10-13	4
266	158	2026-10-13	4
267	226	2026-10-13	4
268	211	2026-10-14	4
269	60	2026-10-15	4
270	166	2026-10-16	4
271	209	2026-10-16	5
272	18	2026-10-17	6
273	184	2026-10-17	6
274	216	2026-10-18	4
275	28	2026-10-20	4
276	65	2026-10-20	4
277	124	2026-10-20	6
278	184	2026-10-20	6
279	221	2026-10-20	4
280	11	2026-10-21	4
281	14	2026-10-21	4
282	122	2026-10-21	4
283	209	2026-10-21	6
284	230	2026-10-21	4
285	201	2026-10-23	4
286	21	2026-10-24	4
287	60	2026-10-24	4
288	178	2026-10-24	6
289	195	2026-10-24	4
290	220	2026-10-24	4
291	11	2026-10-25	4
292	68	2026-10-25	4
293	193	2026-10-26	4
294	134	2026-10-27	4
295	166	2026-10-27	4
296	190	2026-10-27	4
297	195	2026-10-27	4
298	176	2026-10-28	4
299	194	2026-10-28	4
300	212	2026-10-28	6
301	219	2026-10-28	4
302	43	2026-10-30	4
303	235	2026-10-30	4
304	28	2026-11-01	4
305	106	2026-11-01	4
306	156	2026-11-02	4
307	164	2026-11-02	5
308	206	2026-11-02	4
309	206	2026-11-02	4
310	218	2026-11-02	4
311	181	2026-11-03	6
312	11	2026-11-04	5
313	236	2026-11-04	4
314	140	2026-11-06	4
315	164	2026-11-06	6
316	201	2026-11-06	4
317	31	2026-11-07	4
318	32	2026-11-07	5
319	153	2026-11-07	4
320	161	2026-11-07	4
321	10	2026-11-08	4
322	48	2026-11-08	5
323	238	2026-11-08	4
324	148	2026-11-09	4
325	217	2026-11-09	4
326	1	2026-11-10	4
327	200	2026-11-10	4
328	202	2026-11-10	4
329	67	2026-11-11	4
330	180	2026-11-11	4
331	2	2026-11-12	4
332	181	2026-11-12	6
333	70	2026-11-13	4
334	108	2026-11-13	4
335	155	2026-11-13	4
336	103	2026-11-15	4
337	128	2026-11-15	4
338	184	2026-11-15	4
339	198	2026-11-17	6
340	55	2026-11-18	5
341	144	2026-11-18	4
342	196	2026-11-19	5
343	2	2026-11-20	6
344	13	2026-11-20	4
345	17	2026-11-20	4
346	52	2026-11-20	6
347	202	2026-11-20	4
348	222	2026-11-20	4
349	240	2026-11-20	6
350	166	2026-11-21	4
351	206	2026-11-21	6
352	18	2026-11-22	5
353	100	2026-11-22	4
354	127	2026-11-22	4
355	155	2026-11-23	4
356	36	2026-11-24	4
357	2	2026-11-26	6
358	9	2026-11-26	4
359	63	2026-11-26	4
360	105	2026-11-26	6
361	136	2026-11-26	4
362	17	2026-11-27	4
363	217	2026-11-27	4
364	60	2026-11-28	4
365	211	2026-11-28	4
366	14	2026-11-30	4
367	18	2026-11-30	4
368	125	2026-11-30	4
369	18	2026-12-01	4
370	105	2026-12-01	6
371	57	2026-12-02	4
372	210	2026-12-02	4
373	69	2026-12-03	4
374	67	2026-12-04	5
375	141	2026-12-05	4
376	164	2026-12-05	6
377	61	2026-12-06	4
378	138	2026-12-06	4
379	239	2026-12-06	6
380	9	2026-12-07	4
381	26	2026-12-07	4
382	130	2026-12-07	4
383	209	2026-12-07	6
384	218	2026-12-07	4
385	142	2026-12-08	6
386	122	2026-12-09	4
387	208	2026-12-09	4
388	1	2026-12-10	4
389	196	2026-12-10	4
390	230	2026-12-10	4
391	220	2026-12-11	6
392	20	2026-12-13	5
393	231	2026-12-13	4
394	208	2026-12-14	4
395	164	2026-12-15	4
396	236	2026-12-15	4
\.


--
-- Data for Name: lista_espera; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.lista_espera (lista_espera_id, paciente_id, centro_id, especialidad_codigo, prioridad_id, fecha_ingreso) FROM stdin;
1	48	1	53	3	2026-11-16
2	38	1	53	1	2026-11-26
3	53	1	53	3	2026-11-22
4	36	1	3	3	2026-09-11
5	43	1	53	3	2026-10-18
6	51	1	48	2	2026-10-11
7	70	2	3	1	2026-10-15
8	57	1	53	2	2026-09-27
9	16	1	48	3	2026-12-05
10	63	1	18	3	2026-10-30
11	56	1	12	2	2026-10-01
12	10	1	18	3	2026-10-14
13	61	1	12	1	2026-11-30
14	65	1	30	2	2026-11-24
15	68	1	48	2	2026-11-03
16	7	1	3	3	2026-10-12
17	11	1	48	1	2026-12-03
18	13	1	53	1	2026-10-11
19	60	1	12	1	2026-11-24
20	32	1	18	1	2026-11-10
21	42	1	3	2	2026-11-22
22	9	1	48	2	2026-09-11
23	18	2	30	2	2026-11-03
24	1	1	30	3	2026-09-26
25	21	1	48	1	2026-11-07
26	69	1	18	2	2026-09-07
27	26	1	53	2	2026-10-13
28	14	1	3	1	2026-12-01
29	2	1	3	2	2026-12-04
30	55	1	18	2	2026-11-11
31	31	1	3	2	2026-11-20
32	17	1	3	2	2026-11-30
33	37	1	53	3	2026-10-22
34	3	1	12	2	2026-12-07
35	22	1	3	1	2026-11-28
36	67	1	3	2	2026-11-28
37	28	1	48	3	2026-10-23
38	40	1	18	3	2026-11-29
39	20	1	18	2	2026-09-14
40	33	1	12	2	2026-11-01
\.


--
-- Data for Name: ofertas_cupo; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.ofertas_cupo (oferta_id, cita_id, paciente_id, estado_oferta_id, fecha_hora) FROM stdin;
\.


--
-- Data for Name: pacientes; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.pacientes (paciente_id, numero_identificador, tipo_identificador_codigo) FROM stdin;
52	PAC-052	7
60	PAC-060	7
100	PAC-100	7
101	PAC-101	7
103	PAC-103	7
104	PAC-104	7
105	PAC-105	7
106	PAC-106	7
108	PAC-108	7
110	PAC-110	7
111	PAC-111	7
112	PAC-112	7
113	PAC-113	7
114	PAC-114	7
115	PAC-115	7
119	PAC-119	7
122	PAC-122	7
124	PAC-124	7
125	PAC-125	7
126	PAC-126	7
127	PAC-127	7
128	PAC-128	7
130	PAC-130	7
131	PAC-131	7
134	PAC-134	7
136	PAC-136	7
138	PAC-138	7
139	PAC-139	7
140	PAC-140	7
141	PAC-141	7
142	PAC-142	7
144	PAC-144	7
145	PAC-145	7
148	PAC-148	7
150	PAC-150	7
151	PAC-151	7
152	PAC-152	7
153	PAC-153	7
155	PAC-155	7
156	PAC-156	7
158	PAC-158	7
160	PAC-160	7
161	PAC-161	7
164	PAC-164	7
166	PAC-166	7
168	PAC-168	7
170	PAC-170	7
172	PAC-172	7
173	PAC-173	7
175	PAC-175	7
176	PAC-176	7
178	PAC-178	7
180	PAC-180	7
181	PAC-181	7
184	PAC-184	7
188	PAC-188	7
190	PAC-190	7
191	PAC-191	7
193	PAC-193	7
194	PAC-194	7
195	PAC-195	7
196	PAC-196	7
198	PAC-198	7
199	PAC-199	7
200	PAC-200	7
201	PAC-201	7
202	PAC-202	7
203	PAC-203	7
206	PAC-206	7
207	PAC-207	7
208	PAC-208	7
209	PAC-209	7
210	PAC-210	7
211	PAC-211	7
212	PAC-212	7
213	PAC-213	7
216	PAC-216	7
217	PAC-217	7
218	PAC-218	7
219	PAC-219	7
220	PAC-220	7
221	PAC-221	7
222	PAC-222	7
226	PAC-226	7
228	PAC-228	7
229	PAC-229	7
230	PAC-230	7
231	PAC-231	7
235	PAC-235	7
236	PAC-236	7
238	PAC-238	7
239	PAC-239	7
240	PAC-240	7
1	PAC-001	7
2	PAC-002	7
3	PAC-003	7
7	PAC-007	7
9	PAC-009	7
10	PAC-010	7
11	PAC-011	7
13	PAC-013	7
14	PAC-014	7
16	PAC-016	7
17	PAC-017	7
18	PAC-018	7
20	PAC-020	7
21	PAC-021	7
22	PAC-022	7
26	PAC-026	7
28	PAC-028	7
31	PAC-031	7
32	PAC-032	7
33	PAC-033	7
36	PAC-036	7
37	PAC-037	7
38	PAC-038	7
40	PAC-040	7
42	PAC-042	7
43	PAC-043	7
48	PAC-048	7
51	PAC-051	7
53	PAC-053	7
55	PAC-055	7
56	PAC-056	7
57	PAC-057	7
61	PAC-061	7
63	PAC-063	7
65	PAC-065	7
67	PAC-067	7
68	PAC-068	7
69	PAC-069	7
70	PAC-070	7
\.


--
-- Data for Name: prioridades_espera; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.prioridades_espera (prioridad_id, codigo, nombre) FROM stdin;
1	alta	Alta
2	media	Media
3	baja	Baja
\.


--
-- Data for Name: profesionales; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.profesionales (profesional_id, profesional_name, especialidad_codigo, centro_id) FROM stdin;
1	Dra. Camila Rojas (PROF-01)	3	1
2	Dr. Matías Fuentes (PROF-02)	3	1
3	Dr. Rodrigo Silva (PROF-03)	53	1
4	Dra. Valentina Muñoz (PROF-04)	53	1
5	Dra. Francisca Morales (PROF-05)	12	1
6	Dr. Sebastián Torres (PROF-06)	18	1
7	Dra. Paula Contreras (PROF-07)	30	1
8	Dr. Ignacio Paredes (PROF-08)	48	1
\.


--
-- Data for Name: regiones; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.regiones (region_codigo, nombre) FROM stdin;
1	Tarapacá
2	Antofagasta
3	Atacama
4	Coquimbo
5	Valparaíso
6	Libertador General Bernardo O'Higgins
7	Maule
8	Biobío
9	La Araucanía
10	Los Lagos
11	Aysén del General Carlos Ibáñez del Campo
12	Magallanes y Antártica Chilena
13	Metropolitana de Santiago
14	Los Ríos
15	Arica y Parinacota
16	Ñuble
\.


--
-- Data for Name: tipo_identificador; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.tipo_identificador (codigo, valor) FROM stdin;
1	RUN
2	RUN Materno / Progenitor (a)
4	Número de Pasaporte
5	Número de Documento Identificador de País de Origen
6	Número de Identificador Provisorio (NIP)
7	Número de Historia Clínica
8	Identificación Provisoria del Estudiante (IPE)
\.


--
-- Data for Name: tipos_consulta; Type: TABLE DATA; Schema: app; Owner: app_migrator
--

COPY app.tipos_consulta (tipo_consulta_codigo, nombre) FROM stdin;
1	Primera consulta
2	Consulta de seguimiento
\.


--
-- Name: agenda_cita_id_seq; Type: SEQUENCE SET; Schema: app; Owner: app_migrator
--

SELECT pg_catalog.setval('app.agenda_cita_id_seq', 153, true);


--
-- Name: goose_db_version_id_seq; Type: SEQUENCE SET; Schema: app; Owner: app_migrator
--

SELECT pg_catalog.setval('app.goose_db_version_id_seq', 84, true);


--
-- Name: historial_asistencia_historial_id_seq; Type: SEQUENCE SET; Schema: app; Owner: app_migrator
--

SELECT pg_catalog.setval('app.historial_asistencia_historial_id_seq', 396, true);


--
-- Name: lista_espera_lista_espera_id_seq; Type: SEQUENCE SET; Schema: app; Owner: app_migrator
--

SELECT pg_catalog.setval('app.lista_espera_lista_espera_id_seq', 40, true);


--
-- Name: ofertas_cupo_oferta_id_seq; Type: SEQUENCE SET; Schema: app; Owner: app_migrator
--

SELECT pg_catalog.setval('app.ofertas_cupo_oferta_id_seq', 1, false);


--
-- Name: configuracion_sistema configuracion_sistema_pkey; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.configuracion_sistema
    ADD CONSTRAINT configuracion_sistema_pkey PRIMARY KEY (clave);


--
-- Name: especialidades especialidades_pkey; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.especialidades
    ADD CONSTRAINT especialidades_pkey PRIMARY KEY (especialidad_codigo);


--
-- Name: goose_db_version goose_db_version_pkey; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.goose_db_version
    ADD CONSTRAINT goose_db_version_pkey PRIMARY KEY (id);


--
-- Name: agenda pk_agenda; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.agenda
    ADD CONSTRAINT pk_agenda PRIMARY KEY (cita_id);


--
-- Name: centros_salud pk_centros_salud; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.centros_salud
    ADD CONSTRAINT pk_centros_salud PRIMARY KEY (centro_id);


--
-- Name: comunas pk_comunas; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.comunas
    ADD CONSTRAINT pk_comunas PRIMARY KEY (comuna_codigo);


--
-- Name: estados_cita pk_estados_cita; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.estados_cita
    ADD CONSTRAINT pk_estados_cita PRIMARY KEY (estado_cita_id);


--
-- Name: estados_cita_transiciones pk_estados_cita_transiciones; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.estados_cita_transiciones
    ADD CONSTRAINT pk_estados_cita_transiciones PRIMARY KEY (desde_estado_id, hacia_estado_id);


--
-- Name: estados_oferta pk_estados_oferta; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.estados_oferta
    ADD CONSTRAINT pk_estados_oferta PRIMARY KEY (estado_oferta_id);


--
-- Name: historial_asistencia pk_historial_asistencia; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.historial_asistencia
    ADD CONSTRAINT pk_historial_asistencia PRIMARY KEY (historial_id);


--
-- Name: lista_espera pk_lista_espera; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.lista_espera
    ADD CONSTRAINT pk_lista_espera PRIMARY KEY (lista_espera_id);


--
-- Name: ofertas_cupo pk_ofertas_cupo; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.ofertas_cupo
    ADD CONSTRAINT pk_ofertas_cupo PRIMARY KEY (oferta_id);


--
-- Name: pacientes pk_pacientes; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.pacientes
    ADD CONSTRAINT pk_pacientes PRIMARY KEY (paciente_id);


--
-- Name: prioridades_espera pk_prioridades_espera; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.prioridades_espera
    ADD CONSTRAINT pk_prioridades_espera PRIMARY KEY (prioridad_id);


--
-- Name: profesionales pk_profesionales; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.profesionales
    ADD CONSTRAINT pk_profesionales PRIMARY KEY (profesional_id);


--
-- Name: regiones pk_regiones; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.regiones
    ADD CONSTRAINT pk_regiones PRIMARY KEY (region_codigo);


--
-- Name: tipo_identificador pk_tipo_identificador; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.tipo_identificador
    ADD CONSTRAINT pk_tipo_identificador PRIMARY KEY (codigo);


--
-- Name: tipos_consulta tipos_consulta_pkey; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.tipos_consulta
    ADD CONSTRAINT tipos_consulta_pkey PRIMARY KEY (tipo_consulta_codigo);


--
-- Name: agenda uq_agenda_cita_codigo; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.agenda
    ADD CONSTRAINT uq_agenda_cita_codigo UNIQUE (cita_codigo);


--
-- Name: centros_salud uq_centros_salud_codigo_deis; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.centros_salud
    ADD CONSTRAINT uq_centros_salud_codigo_deis UNIQUE (codigo_deis);


--
-- Name: estados_cita uq_estados_cita_codigo; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.estados_cita
    ADD CONSTRAINT uq_estados_cita_codigo UNIQUE (codigo);


--
-- Name: estados_cita uq_estados_cita_nombre; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.estados_cita
    ADD CONSTRAINT uq_estados_cita_nombre UNIQUE (nombre);


--
-- Name: estados_oferta uq_estados_oferta_codigo; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.estados_oferta
    ADD CONSTRAINT uq_estados_oferta_codigo UNIQUE (codigo);


--
-- Name: lista_espera uq_lista_espera_paciente_centro_esp; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.lista_espera
    ADD CONSTRAINT uq_lista_espera_paciente_centro_esp UNIQUE (paciente_id, centro_id, especialidad_codigo);


--
-- Name: pacientes uq_pacientes_tipo_numero; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.pacientes
    ADD CONSTRAINT uq_pacientes_tipo_numero UNIQUE (tipo_identificador_codigo, numero_identificador);


--
-- Name: prioridades_espera uq_prioridades_espera_codigo; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.prioridades_espera
    ADD CONSTRAINT uq_prioridades_espera_codigo UNIQUE (codigo);


--
-- Name: prioridades_espera uq_prioridades_espera_nombre; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.prioridades_espera
    ADD CONSTRAINT uq_prioridades_espera_nombre UNIQUE (nombre);


--
-- Name: tipo_identificador uq_tipo_identificador_valor; Type: CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.tipo_identificador
    ADD CONSTRAINT uq_tipo_identificador_valor UNIQUE (valor);


--
-- Name: ix_agenda_centro_especialidad_fecha; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_agenda_centro_especialidad_fecha ON app.agenda USING btree (centro_id, especialidad_codigo, fecha_hora);


--
-- Name: ix_agenda_estado_fecha; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_agenda_estado_fecha ON app.agenda USING btree (estado_cita_id, fecha_hora);


--
-- Name: ix_agenda_paciente_fecha; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_agenda_paciente_fecha ON app.agenda USING btree (paciente_id, fecha_hora);


--
-- Name: ix_agenda_profesional_fecha; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_agenda_profesional_fecha ON app.agenda USING btree (profesional_id, fecha_hora);


--
-- Name: ix_centros_salud_comuna_nombre_deis; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_centros_salud_comuna_nombre_deis ON app.centros_salud USING btree (comuna_codigo, nombre, codigo_deis) INCLUDE (centro_id);


--
-- Name: ix_comunas_region_nombre; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_comunas_region_nombre ON app.comunas USING btree (region_codigo, nombre) INCLUDE (comuna_codigo);


--
-- Name: ix_historial_asistencia_paciente_fecha; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_historial_asistencia_paciente_fecha ON app.historial_asistencia USING btree (paciente_id, fecha DESC) INCLUDE (estado_cita_id);


--
-- Name: ix_lista_espera_cola; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_lista_espera_cola ON app.lista_espera USING btree (centro_id, especialidad_codigo, prioridad_id, fecha_ingreso, lista_espera_id);


--
-- Name: ix_ofertas_cupo_cita; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_ofertas_cupo_cita ON app.ofertas_cupo USING btree (cita_id, oferta_id);


--
-- Name: ix_ofertas_cupo_paciente; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_ofertas_cupo_paciente ON app.ofertas_cupo USING btree (paciente_id, fecha_hora DESC);


--
-- Name: ix_profesionales_centro_especialidad; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_profesionales_centro_especialidad ON app.profesionales USING btree (centro_id, especialidad_codigo, profesional_name);


--
-- Name: ix_profesionales_especialidad_codigo; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE INDEX ix_profesionales_especialidad_codigo ON app.profesionales USING btree (especialidad_codigo);


--
-- Name: ux_ofertas_cupo_cita_pendiente; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE UNIQUE INDEX ux_ofertas_cupo_cita_pendiente ON app.ofertas_cupo USING btree (cita_id) WHERE (estado_oferta_id = 1);


--
-- Name: ux_tipos_consulta_nombre_norm; Type: INDEX; Schema: app; Owner: app_migrator
--

CREATE UNIQUE INDEX ux_tipos_consulta_nombre_norm ON app.tipos_consulta USING btree (lower(btrim(nombre)));


--
-- Name: agenda trg_agenda_calcular_fecha_fin; Type: TRIGGER; Schema: app; Owner: app_migrator
--

CREATE TRIGGER trg_agenda_calcular_fecha_fin BEFORE INSERT OR UPDATE OF fecha_hora, duracion_min ON app.agenda FOR EACH ROW EXECUTE FUNCTION app.fn_agenda_calcular_fecha_fin();


--
-- Name: agenda trg_agenda_validar_transicion_estado; Type: TRIGGER; Schema: app; Owner: app_migrator
--

CREATE TRIGGER trg_agenda_validar_transicion_estado BEFORE UPDATE OF estado_cita_id ON app.agenda FOR EACH ROW EXECUTE FUNCTION app.fn_agenda_validar_transicion_estado();


--
-- Name: ofertas_cupo trg_ofertas_cupo_no_delete; Type: TRIGGER; Schema: app; Owner: app_migrator
--

CREATE TRIGGER trg_ofertas_cupo_no_delete BEFORE DELETE ON app.ofertas_cupo FOR EACH ROW EXECUTE FUNCTION app.fn_ofertas_cupo_no_delete();


--
-- Name: agenda fk_agenda_centro; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.agenda
    ADD CONSTRAINT fk_agenda_centro FOREIGN KEY (centro_id) REFERENCES app.centros_salud(centro_id);


--
-- Name: agenda fk_agenda_especialidad; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.agenda
    ADD CONSTRAINT fk_agenda_especialidad FOREIGN KEY (especialidad_codigo) REFERENCES app.especialidades(especialidad_codigo);


--
-- Name: agenda fk_agenda_estado_cita; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.agenda
    ADD CONSTRAINT fk_agenda_estado_cita FOREIGN KEY (estado_cita_id) REFERENCES app.estados_cita(estado_cita_id);


--
-- Name: agenda fk_agenda_paciente; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.agenda
    ADD CONSTRAINT fk_agenda_paciente FOREIGN KEY (paciente_id) REFERENCES app.pacientes(paciente_id);


--
-- Name: agenda fk_agenda_profesional; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.agenda
    ADD CONSTRAINT fk_agenda_profesional FOREIGN KEY (profesional_id) REFERENCES app.profesionales(profesional_id);


--
-- Name: agenda fk_agenda_tipo_consulta; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.agenda
    ADD CONSTRAINT fk_agenda_tipo_consulta FOREIGN KEY (tipo_consulta_codigo) REFERENCES app.tipos_consulta(tipo_consulta_codigo);


--
-- Name: centros_salud fk_centros_salud_comuna; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.centros_salud
    ADD CONSTRAINT fk_centros_salud_comuna FOREIGN KEY (comuna_codigo) REFERENCES app.comunas(comuna_codigo);


--
-- Name: comunas fk_comunas_region; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.comunas
    ADD CONSTRAINT fk_comunas_region FOREIGN KEY (region_codigo) REFERENCES app.regiones(region_codigo);


--
-- Name: historial_asistencia fk_historial_estado_cita; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.historial_asistencia
    ADD CONSTRAINT fk_historial_estado_cita FOREIGN KEY (estado_cita_id) REFERENCES app.estados_cita(estado_cita_id);


--
-- Name: historial_asistencia fk_historial_paciente; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.historial_asistencia
    ADD CONSTRAINT fk_historial_paciente FOREIGN KEY (paciente_id) REFERENCES app.pacientes(paciente_id);


--
-- Name: lista_espera fk_lista_espera_centro; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.lista_espera
    ADD CONSTRAINT fk_lista_espera_centro FOREIGN KEY (centro_id) REFERENCES app.centros_salud(centro_id);


--
-- Name: lista_espera fk_lista_espera_especialidad; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.lista_espera
    ADD CONSTRAINT fk_lista_espera_especialidad FOREIGN KEY (especialidad_codigo) REFERENCES app.especialidades(especialidad_codigo);


--
-- Name: lista_espera fk_lista_espera_paciente; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.lista_espera
    ADD CONSTRAINT fk_lista_espera_paciente FOREIGN KEY (paciente_id) REFERENCES app.pacientes(paciente_id);


--
-- Name: lista_espera fk_lista_espera_prioridad; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.lista_espera
    ADD CONSTRAINT fk_lista_espera_prioridad FOREIGN KEY (prioridad_id) REFERENCES app.prioridades_espera(prioridad_id);


--
-- Name: ofertas_cupo fk_ofertas_cupo_cita; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.ofertas_cupo
    ADD CONSTRAINT fk_ofertas_cupo_cita FOREIGN KEY (cita_id) REFERENCES app.agenda(cita_id) ON DELETE RESTRICT;


--
-- Name: ofertas_cupo fk_ofertas_cupo_estado; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.ofertas_cupo
    ADD CONSTRAINT fk_ofertas_cupo_estado FOREIGN KEY (estado_oferta_id) REFERENCES app.estados_oferta(estado_oferta_id);


--
-- Name: ofertas_cupo fk_ofertas_cupo_paciente; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.ofertas_cupo
    ADD CONSTRAINT fk_ofertas_cupo_paciente FOREIGN KEY (paciente_id) REFERENCES app.pacientes(paciente_id) ON DELETE RESTRICT;


--
-- Name: pacientes fk_pacientes_tipo_identificador; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.pacientes
    ADD CONSTRAINT fk_pacientes_tipo_identificador FOREIGN KEY (tipo_identificador_codigo) REFERENCES app.tipo_identificador(codigo);


--
-- Name: profesionales fk_profesionales_centro; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.profesionales
    ADD CONSTRAINT fk_profesionales_centro FOREIGN KEY (centro_id) REFERENCES app.centros_salud(centro_id);


--
-- Name: profesionales fk_profesionales_especialidad; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.profesionales
    ADD CONSTRAINT fk_profesionales_especialidad FOREIGN KEY (especialidad_codigo) REFERENCES app.especialidades(especialidad_codigo);


--
-- Name: estados_cita_transiciones fk_transicion_desde; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.estados_cita_transiciones
    ADD CONSTRAINT fk_transicion_desde FOREIGN KEY (desde_estado_id) REFERENCES app.estados_cita(estado_cita_id);


--
-- Name: estados_cita_transiciones fk_transicion_hacia; Type: FK CONSTRAINT; Schema: app; Owner: app_migrator
--

ALTER TABLE ONLY app.estados_cita_transiciones
    ADD CONSTRAINT fk_transicion_hacia FOREIGN KEY (hacia_estado_id) REFERENCES app.estados_cita(estado_cita_id);


--
-- Name: SCHEMA app; Type: ACL; Schema: -; Owner: app_migrator
--

GRANT USAGE ON SCHEMA app TO app_runtime;


--
-- Name: SCHEMA public; Type: ACL; Schema: -; Owner: pg_database_owner
--

REVOKE USAGE ON SCHEMA public FROM PUBLIC;


--
-- Name: FUNCTION current_tenant_id(); Type: ACL; Schema: app; Owner: app_migrator
--

REVOKE ALL ON FUNCTION app.current_tenant_id() FROM PUBLIC;
GRANT ALL ON FUNCTION app.current_tenant_id() TO app_runtime;


--
-- Name: FUNCTION current_user_id(); Type: ACL; Schema: app; Owner: app_migrator
--

REVOKE ALL ON FUNCTION app.current_user_id() FROM PUBLIC;
GRANT ALL ON FUNCTION app.current_user_id() TO app_runtime;


--
-- Name: FUNCTION fn_fecha_referencia(); Type: ACL; Schema: app; Owner: app_migrator
--

REVOKE ALL ON FUNCTION app.fn_fecha_referencia() FROM PUBLIC;
GRANT ALL ON FUNCTION app.fn_fecha_referencia() TO app_runtime;


--
-- Name: TABLE agenda; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.agenda TO app_runtime;


--
-- Name: COLUMN agenda.paciente_id; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT UPDATE(paciente_id) ON TABLE app.agenda TO app_runtime;


--
-- Name: COLUMN agenda.estado_cita_id; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT UPDATE(estado_cita_id) ON TABLE app.agenda TO app_runtime;


--
-- Name: SEQUENCE agenda_cita_id_seq; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT,USAGE ON SEQUENCE app.agenda_cita_id_seq TO app_runtime;


--
-- Name: TABLE centros_salud; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.centros_salud TO app_runtime;


--
-- Name: TABLE comunas; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.comunas TO app_runtime;


--
-- Name: TABLE configuracion_sistema; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE app.configuracion_sistema TO app_runtime;


--
-- Name: TABLE especialidades; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.especialidades TO app_runtime;


--
-- Name: TABLE estados_cita; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.estados_cita TO app_runtime;


--
-- Name: TABLE estados_cita_transiciones; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.estados_cita_transiciones TO app_runtime;


--
-- Name: TABLE estados_oferta; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.estados_oferta TO app_runtime;


--
-- Name: TABLE goose_db_version; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE app.goose_db_version TO app_runtime;


--
-- Name: SEQUENCE goose_db_version_id_seq; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT,USAGE ON SEQUENCE app.goose_db_version_id_seq TO app_runtime;


--
-- Name: TABLE historial_asistencia; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.historial_asistencia TO app_runtime;


--
-- Name: SEQUENCE historial_asistencia_historial_id_seq; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT,USAGE ON SEQUENCE app.historial_asistencia_historial_id_seq TO app_runtime;


--
-- Name: TABLE lista_espera; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.lista_espera TO app_runtime;


--
-- Name: SEQUENCE lista_espera_lista_espera_id_seq; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT,USAGE ON SEQUENCE app.lista_espera_lista_espera_id_seq TO app_runtime;


--
-- Name: TABLE ofertas_cupo; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT,INSERT ON TABLE app.ofertas_cupo TO app_runtime;


--
-- Name: COLUMN ofertas_cupo.estado_oferta_id; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT UPDATE(estado_oferta_id) ON TABLE app.ofertas_cupo TO app_runtime;


--
-- Name: COLUMN ofertas_cupo.fecha_hora; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT UPDATE(fecha_hora) ON TABLE app.ofertas_cupo TO app_runtime;


--
-- Name: SEQUENCE ofertas_cupo_oferta_id_seq; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT,USAGE ON SEQUENCE app.ofertas_cupo_oferta_id_seq TO app_runtime;


--
-- Name: TABLE pacientes; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.pacientes TO app_runtime;


--
-- Name: TABLE prioridades_espera; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.prioridades_espera TO app_runtime;


--
-- Name: TABLE profesionales; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.profesionales TO app_runtime;


--
-- Name: TABLE regiones; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.regiones TO app_runtime;


--
-- Name: TABLE tipo_identificador; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.tipo_identificador TO app_runtime;


--
-- Name: TABLE tipos_consulta; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.tipos_consulta TO app_runtime;


--
-- Name: TABLE v_comunas_con_centros; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.v_comunas_con_centros TO app_runtime;


--
-- Name: TABLE v_regiones_con_centros; Type: ACL; Schema: app; Owner: app_migrator
--

GRANT SELECT ON TABLE app.v_regiones_con_centros TO app_runtime;


--
-- Name: DEFAULT PRIVILEGES FOR SEQUENCES; Type: DEFAULT ACL; Schema: app; Owner: app_migrator
--

ALTER DEFAULT PRIVILEGES FOR ROLE app_migrator IN SCHEMA app GRANT SELECT,USAGE ON SEQUENCES TO app_runtime;


--
-- Name: DEFAULT PRIVILEGES FOR TABLES; Type: DEFAULT ACL; Schema: app; Owner: app_migrator
--

ALTER DEFAULT PRIVILEGES FOR ROLE app_migrator IN SCHEMA app GRANT SELECT,INSERT,DELETE,UPDATE ON TABLES TO app_runtime;


--
-- PostgreSQL database dump complete
--

\unrestrict TsdLMB2JoAfhtFlRHJwRix7yv4CpWg4Pd4gGKe4ZaPV7zmbYAYTS4fRHpNwQdeJ

