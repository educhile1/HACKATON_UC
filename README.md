# GALE AURORA — Gestión de Agenda Ambulatoria y Lista de Espera

**Plataforma clínica para reducir el ausentismo (*no-show*), recuperar horas médicas liberadas con trazabilidad inmutable y priorizar recordatorios según riesgo de inasistencia**, alineada con la **Norma Técnica N°231** (DEIS / MINSAL Chile).

> **Demo en vivo (GCP Cloud Run):** **https://aurora-frontend-131876034273.southamerica-west1.run.app**
>
> **Estado ejecutivo:** Operativa y verificada extremo a extremo — **`17` tablas** en PostgreSQL `18` (`Goose v20`), **reglas R1–R7** activas, **5/5** criterios de aceptación de solo lectura en **`PASS`** (más `CA2` de escritura bajo clic explícito), **`0` vulnerabilidades `HIGH`/`CRITICAL`** en Trivy y cadena de suministro aislada.

---

## 1. Resumen Ejecutivo y Problema de Negocio

En la atención ambulatoria, cada cita perdida por ausentismo (*no-show*) o cancelación tardía representa **capacidad clínica desaprovechada**, **mayores tiempos de espera** para pacientes prioritarios y **falta de visibilidad** para la jefatura sobre por qué se pierden las horas.

**GALE AURORA (Centro Médico Aurora)** resuelve este desafío en un flujo operativo integrado:

| Actor | Dolor actual | Valor que entrega GALE AURORA |
|---|---|---|
| **Secretaría / Admisión** | Gestión manual de estados, riesgo de errores de agenda y llamadas desordenadas a lista de espera. | Tablero diario por boxes (`09:00`–`19:00`), solo acciones válidas (**R1**), alerta roja de riesgo (**R7**) y ranking automático de candidatos elegibles (**R3 / R4**) con registro inmutable de ofertas (**R5**). |
| **Jefatura del Centro** | Sin visibilidad en tiempo real sobre cupos liberados, recuperados o causas de pérdida. | Dashboard ejecutivo en vivo desde PostgreSQL con filtros por centro, especialidad NT N°231 y rango de fechas en formato chileno (`DD/MM/YYYY`), gráficos SVG propios, auditoría **R5** y recordatorios priorizados **R7**. |
| **Pacientes** | Esperas prolongadas aunque existan horas liberadas el mismo día. | Reasignación oportuna y justa por prioridad clínica (`Alta > Media > Baja`) y antigüedad (`fecha_ingreso`), evitando choques horarios y errores de centro o especialidad. |
| **TI / Seguridad / QA** | Integraciones frágiles, falta de trazabilidad o dependencias inseguras. | Reglas críticas blindadas en base de datos, verificación interactiva en **Modo QA** (**CA1–CA5**), API contractual **OpenAPI 3.1.0** y arquitectura endurecida lista para nube. |

### Aspectos clave del piloto / demo
- **Fecha de corte de referencia:** `16/12/2026` (`America/Santiago`, formato estricto `DD/MM/YYYY`).
- **Alcance de datos:** `153` citas reales de demostración (`16/12/2026` al `18/12/2026`), `132` pacientes, `40` personas en lista de espera, `396` registros históricos de asistencia (6 meses), `8` profesionales (`PROF-01`..`PROF-08`), `2` centros DEIS (`CEN-01`, `CEN-02`) y catálogos oficiales **NT N°231**.
- **Sin dependencias innecesarias en demo:** sin login real ni envío efectivo de SMS/llamadas; todo registro queda auditado manualmente con selección de secretaria activa.

---

## 2. Módulos Funcionales y Pantallas

La barra superior institucional (**Centro Médico Aurora**) mantiene el acceso limpio con indicador del módulo activo, botón `← Inicio` y estado en tiempo real de los servicios (`✓ API OK` / `✓ BD OK`, validados vía `/readyz`).

### 2.1 Portal de Acceso (`Inicio`)
Punto de entrada ejecutivo con resumen de fecha de corte (`16/12/2026`) y acceso directo a los tres módulos operativos.

![Portal de Acceso GALE AURORA](docs/images/01-portal.png)

### 2.2 Agenda Secretaria (`Admisión Médica`)
Herramienta operativa diaria para administrar la agenda por boxes en paralelo (`09:00`–`19:00`, bloques de 30 minutos):
- **Filtros territoriales en cascada:** Región → Comuna → Centro DEIS (mostrando únicamente ubicaciones con centros activos).
- **Controles de operación:** navegación por fecha, selector de **Secretaria activa**, reloj de referencia editable para simular escenarios **R2** (en desarrollo local actualizado a `16/12/2026 12:00:00`), buscador en tiempo real y chips con contadores por estado.
- **Encabezados sticky por BOX:** badge `BOX`, código **NT N°231** (ej. `07-003`), especialidad completa y profesional.
- **Operación guiada y Drawer lateral:** alertas rojas **`⚠ Riesgo (90d)`** (**R7**), botones rápidos restringidos a transiciones válidas (**R1**), liberación de cupos (**R2**), ranking elegible (**R3/R4**) e historial inmutable de ofertas (**R5**).

![Agenda Secretaria por Boxes](docs/images/02-agenda-secretaria.png)

### 2.3 Dashboard Jefa del Centro
Vista ejecutiva en tiempo real alimentada directamente desde PostgreSQL:
- **Filtros globales alineados:** Centro, Especialidad (**NT N°231**) y selectores de calendario propios **`ChileDatePicker`** (`Desde` / `Hasta`), independientes del idioma del navegador y siempre en **`DD/MM/YYYY`**.
- **KPIs principales:** Cupos Liberados (`≥ 60 min`), Cupos Recuperados, Tasa de Recuperación (`%` con gauge SVG) y Cupos Perdidos Irrecuperables.
- **Visualizaciones:** gráfico de **dona** de distribución de pérdidas/recuperación y gráfico de **barras agrupadas** por especialidad con ejes enteros y tablas alineadas de detalle y totales.
- **Auditoría y prevención:** historial inmutable de ofertas (**R5**, solo lectura) y **Recordatorios Priorizados (R7)** filtrados por rango de fechas.

![Dashboard Jefa del Centro](docs/images/03-dashboard-jefa.png)

### 2.4 Modo QA (`Verificación de Casos CA1–CA5`)
Banco interactivo para validar en vivo las reglas de negocio directamente contra la API REST:
- **Barra de resumen:** contadores dinámicos de casos (`6 casos`, `PASS`, `FAIL`, `pendientes`) y botón para ejecutar en bloque la **suite segura de solo lectura** (`CA1`, `CA1-R4`, `CA3`, `CA4`, `CA5`).
- **Seguridad en pruebas:** **`CA2`** está claramente diferenciado con `⚠ Escritura en BD` y solo se ejecuta mediante clic explícito porque registra filas inmutables en `app.ofertas_cupo`.
- **Trazabilidad:** cada tarjeta muestra código de caso, regla asociada, método/endpoint, código HTTP real y payload JSON devuelto.

![Modo QA ejecutando suite segura](docs/images/04-modo-qa.png)

---

## 3. Reglas de Negocio (R1–R7)

| Regla | Definición de negocio | Capa donde se aplica |
|---|---|---|
| **R1** | **Flujo de estados de la cita:** `agendada → confirmada → llegó → atendida`. Desde `agendada` o `confirmada` se permite pasar a `cancelada` o `no_asistio`. Cualquier otro cambio es rechazado (`HTTP 409`). | **BD** (`app.estados_cita_transiciones` + trigger `trg_agenda_validar_transicion_estado`), **API Go** y **UI**. |
| **R2** | **Liberación de cupo:** un cupo queda liberado solo si la cita se cancela con **60 minutos o más** de anticipación. Un `no_asistio` **nunca** libera cupo porque la hora ya pasó. | **API Go** (`evaluar-cancelacion` y métricas Dashboard) y **UI** (`SecretariaPanel`). |
| **R3** | **Orden de lista de espera:** prioridad clínica (`Alta > Media > Baja`) y, a igual prioridad, `fecha_ingreso` más antigua primero. | **SQL / API Go** (índice compuesto `ix_lista_espera_cola`) y **UI**. |
| **R4** | **Elegibilidad del candidato:** solo se ofrece un cupo a quien espere la **misma especialidad**, en el **mismo centro** y **no tenga otra cita a esa misma hora**. | **SQL / API Go** (consulta de candidatos por `cita_id`). |
| **R5** | **Trazabilidad inmutable de ofertas:** si el paciente rechaza o no contesta, el cupo avanza automáticamente al siguiente elegible. Toda oferta registrada es **inmutable** (no se puede editar ni eliminar). | **BD** (trigger `trg_ofertas_cupo_no_delete` y permisos sin `DELETE`), **API Go** y **UI** (solo lectura). |
| **R6** | **Sin solapamiento de box:** dos citas activas no pueden ocupar el mismo `box` a la misma hora en el mismo centro. | **BD** (`btree_gist` + restricción `excl_agenda_box_horario`). |
| **R7** | **Marca de riesgo de inasistencia:** todo paciente con **2 o más `no_asistio`** en los últimos **90 días** respecto a la fecha de referencia aparece marcado como `Riesgo de inasistencia`. | **SQL / API Go** y **UI** (Agenda Secretaria y Recordatorios Priorizados). |

---

## 4. Criterios de Aceptación (CA1–CA5)

Todos los criterios pueden verificarse desde **Modo QA** y están detallados paso a paso en [docs/PLAN_DE_PRUEBAS.md](docs/PLAN_DE_PRUEBAS.md).

| Caso | Regla | Escenario validado | Resultado esperado | Estado en demo |
|---|---|---|---|---|
| **CA1** | R3 / R4 | Cupo de Cardiología en `CEN-01` (`CIT-0068`). `PAC-070` espera Cardiología pero en `CEN-02`. | `HTTP 200`. Excluye `PAC-070` y ordena: **`PAC-022 → PAC-014 → PAC-031`**. | `PASS` (solo lectura) |
| **CA1-R4** | R4 | Cupo de Dermatología (`CIT-0088`, `17/12/2026 11:00`). `PAC-060` ya tiene `CIT-0086` a esa hora. | `HTTP 200`. Salta a `PAC-060` y deja a **`PAC-061`** como `1°` candidato. | `PASS` (solo lectura) |
| **CA2** | R5 | `PAC-022` rechaza la oferta de `CIT-0068` (`17/12/2026 10:00`). | `HTTP 200`. Registra ambas ofertas de forma inmutable y avanza a **`PAC-014`**. | Ejecución manual (`POST`) |
| **CA3** | R2 | Cita `17/12/2026 10:00` cancelada el `17/12/2026 09:30` (`30 min` antes). | `HTTP 200`. `minutos_anticipacion: 30`, **`cupo_liberado: false`**. | `PASS` (solo lectura) |
| **CA4** | R1 | Intento de cambiar una cita en estado `atendida` a `no_asistio`. | **`HTTP 409`**. `permitido: false`, `resultado: "rechazado"`. | `PASS` (solo lectura) |
| **CA5** | R7 | `PAC-052` con inasistencias el `05/10/2026` y `20/11/2026` evaluado al `16/12/2026`. | `HTTP 200`. `inasistencias_ultimos_90_dias: 2`, **`riesgo_inasistencia: true`**. | `PASS` (solo lectura) |

---

## 5. Modelo de Base de Datos (`app.*` — PostgreSQL 18, Goose `v20`)

El modelo está normalizado con claves numéricas enteras, zona horaria **`America/Santiago`**, estilo de fecha **`SQL, DMY`** y migraciones versionadas (**Goose `v20`**).

```mermaid
erDiagram
    REGIONES ||--o{ COMUNAS : "region_codigo"
    COMUNAS ||--o{ CENTROS_SALUD : "comuna_codigo"
    CENTROS_SALUD ||--o{ PROFESIONALES : "centro_id"
    ESPECIALIDADES ||--o{ PROFESIONALES : "especialidad_codigo"
    TIPO_IDENTIFICADOR ||--o{ PACIENTES : "tipo_identificador_codigo"

    CENTROS_SALUD ||--o{ LISTA_ESPERA : "centro_id"
    ESPECIALIDADES ||--o{ LISTA_ESPERA : "especialidad_codigo"
    PRIORIDADES_ESPERA ||--o{ LISTA_ESPERA : "prioridad_id"
    PACIENTES ||--o{ LISTA_ESPERA : "paciente_id"

    PACIENTES ||--o{ HISTORIAL_ASISTENCIA : "paciente_id"
    ESTADOS_CITA ||--o{ HISTORIAL_ASISTENCIA : "estado_cita_id"

    CENTROS_SALUD ||--o{ AGENDA : "centro_id"
    PROFESIONALES ||--o{ AGENDA : "profesional_id"
    ESPECIALIDADES ||--o{ AGENDA : "especialidad_codigo"
    TIPOS_CONSULTA ||--o{ AGENDA : "tipo_consulta_codigo"
    PACIENTES ||--o{ AGENDA : "paciente_id"
    ESTADOS_CITA ||--o{ AGENDA : "estado_cita_id"

    ESTADOS_CITA ||--o{ ESTADOS_CITA_TRANSICIONES : "origen_destino"
    AGENDA ||--o{ OFERTAS_CUPO : "cita_id"
    PACIENTES ||--o{ OFERTAS_CUPO : "paciente_id"
    ESTADOS_OFERTA ||--o{ OFERTAS_CUPO : "estado_oferta_id"
```

### Inventario de tablas en el esquema `app` (`17` tablas)

| Dominio | Tabla | Filas base | Función |
|---|---|---:|---|
| **Territorio (NT N°231)** | `app.regiones` | `16` | Regiones de Chile. |
| | `app.comunas` | `346` | Comunas vinculadas por `region_codigo`. |
| | `app.centros_salud` | `2` | Centros activos con código DEIS (`CEN-01`, `CEN-02`). |
| **Catálogos (NT N°231 / Operación)** | `app.tipo_identificador` | `7` | Catálogo oficial de tipos de identificador (`v1.0.0`). |
| | `app.especialidades` | `76` | Catálogo oficial de especialidades médicas. |
| | `app.tipos_consulta` | `2` | `Primera consulta` y `Consulta de seguimiento`. |
| | `app.estados_cita` | `6` | Estados del ciclo de vida de la cita. |
| | `app.estados_cita_transiciones` | `7` | Matriz de transiciones permitidas (**R1**). |
| | `app.prioridades_espera` | `3` | Prioridades clínicas (`Alta`, `Media`, `Baja`). |
| | `app.estados_oferta` | `4` | Estados de respuesta (`pendiente`, `aceptada`, `rechazada`, `sin_respuesta`). |
| **Maestros** | `app.profesionales` | `8` | Profesionales (`PROF-01`..`PROF-08`) por centro y especialidad. |
| | `app.pacientes` | `132` | Pacientes de agenda y lista de espera. |
| **Operación Clínica** | `app.lista_espera` | `40` | Cola de espera indexada por centro, especialidad, prioridad y antigüedad (**R3/R4**). |
| | `app.historial_asistencia` | `396` | Historial de 6 meses para cálculo de riesgo (**R7**). |
| | `app.agenda` | `153` | Citas (`CIT-0001`..`CIT-0153`) con `excl_agenda_box_horario` (**R6**). |
| | `app.ofertas_cupo` | `0` | Trazabilidad inmutable de contactos/ofertas (**R5**). |
| **Sistema** | `app.configuracion_sistema` | `1` | Fecha de referencia (`app.fn_fecha_referencia()` = `16/12/2026 12:00:00`). |

---

## 6. Tecnología y Ciberseguridad

### Stack tecnológico
- **Frontend:** `React 19.3.1`, `TypeScript 5.9.3`, `Vite 8.4.4` (`rolldown 1.5.1`), gráficos SVG nativos y selector de calendario propio `ChileDatePicker` (sin librerías UI/gráficos externas), servido por **`nginxinc/nginx-unprivileged:1.31.7-alpine3.24`** (`UID 101`, `read-only`, sin Node.js ni `node_modules`).
- **Backend:** **Go `1.27.5`** (`chi/v5`, `pgx/v5`, `sqlc`), compilado en binario estático sobre **`distroless/static-debian13:nonroot`** (`UID 65532`, `read-only`), contrato **OpenAPI `3.1.0`** y errores **RFC 9457**.
- **Base de datos y migraciones:** **PostgreSQL `18.7-trixie`** con **`goose v3.30.2`** aislado en `tools/migrator`.
- **Nube y CI:** **Google Cloud Platform** (`Cloud Run`, `Cloud SQL PG 18`, `Artifact Registry`, `Secret Manager`, `Cloud Build`) y **GitHub Actions** (`Gitleaks`, `Trivy`, `CycloneDX SBOM`).

### Controles de ciberseguridad aplicados
| Capa | Control implementado |
|---|---|
| **Cadena de suministro Frontend** | Proxy privado **Verdaccio**, `ignore-scripts=true`, compilación offline (`--network=none`), cero source maps (`.map`), cero SDKs cloud en navegador. |
| **Contenedores y CVEs** | `apk upgrade --no-cache` en `runtime-base` (**`0` CVEs `HIGH`/`CRITICAL` en Trivy**), imágenes no-root (`UID 101` / `65532`) y sistema de archivos `read-only`. |
| **Navegador (Headers / CSP)** | `Content-Security-Policy` estricta (`style-src 'self'`, cero estilos inline), *Trusted Types* (`Report-Only`), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, cero tokens en Web Storage. |
| **API Go** | Decodificación JSON estricta (`1 MiB` máx.), protección **Anti-BOLA / Anti-BOPLA**, **CORS** estricto, **CSRF** para cookies BFF, rate limiting, redacción de logs y `dev_mock` bloqueado en `APP_ENV=production`. |
| **Base de Datos** | En local: **TLS 1.3 Post-Cuántico (`X25519MLKEM768`)** + `scram-sha-256`; en GCP: túnel cifrado **Cloud SQL Auth Proxy**. Separación estricta de roles (`app_migrator` DDL vs `app_runtime` solo DML, sin `DELETE` en `ofertas_cupo`). |
| **Integridad de negocio** | Triggers **R1** y **R5**, restricción de exclusión **R6** y consultas parametrizadas (`sqlc`). |
| **Prevención de fugas** | Escaneo automático con **Gitleaks** en GitHub Actions; secretos locales fuera de Git y en producción vía **Secret Manager**. |

---

## 7. Auditoría de Calidad de Código y Calificación

Evaluación técnica directa sobre el repositorio actual (**excluyendo** archivos autogenerados `sqlc/` y `schema.d.ts`):

- **Backend Go (`internal/`, `cmd/`, `tools/`):** `66` archivos (`17` `*_test.go`), `8.921` líneas de código.
- **Frontend (`frontend/src/`):** `14` archivos TS/TSX (`1` archivo de test `client.test.ts` con `5` tests), `3.141` líneas + `1.873` líneas en `styles.css`.
- **Sinks peligrosos en `frontend/src/`:** **`0`** ocurrencias de `dangerouslySetInnerHTML`, `innerHTML`, `eval(`, `localStorage`, `sessionStorage` ni `document.write`.

### Calificación por dimensión

| Dimensión | Nota | Evidencia concreta en el repositorio | Oportunidad de mejora |
|---|---:|---|---|
| **Ciberseguridad y Arquitectura Defensiva** | **8,8 / 10** | Cabeceras estrictas en Nginx y API (`CSP`, `nosniff`, `DENY`, `no-referrer`, `Permissions-Policy`), *Trusted Types* (`app-default` con `DOMPurify`), `DecodeStrictJSON` (`1 MiB`, Anti-BOPLA), RFC 9457, redacción de logs (`rut`, `email`, `phone`, `dni`, `jwt`, `bearer`/`dpop`), `dev_mock` bloqueado en `APP_ENV=production`. | En demo, `AUTH_MODE=dev_mock` y `/api/v1/demo/*` están abiertos sin WAF/OIDC; *Trusted Types* sigue en `Report-Only`; `gcp_cloudsql_iam` está como stub. |
| **Integridad de Datos y Reglas de Negocio (R1–R7)** | **9,0 / 10** | **R1** (trigger `trg_agenda_validar_transicion_estado`), **R5** (trigger `trg_ofertas_cupo_no_delete` + `app_runtime` sin `DELETE`) y **R6** (`excl_agenda_box_horario` con `btree_gist`) blindadas en PostgreSQL; **R3**, **R4** y **R7** en SQL parametrizado (`sqlc`). | Persistir columna `cancelada_en` en `app.agenda` para auditar **R2** directamente en base de datos. |
| **Calidad de Código Backend (Go)** | **8,7 / 10** | Arquitectura modular limpia (`chi/v5`, `pgx/v5`, `sqlc`), manejo explícito de zona horaria (`America/Santiago`) y fechas (`DD/MM/YYYY`), `17` archivos de test pasando con `-race`. | Ampliar pruebas unitarias/integración en `internal/db`, `internal/auth` y `internal/middleware`, y ejecutar tests live contra PostgreSQL en CI. |
| **Calidad de Código Frontend (React + TS)** | **7,6 / 10** | `React 19.3.1`, TypeScript estricto, ESLint limpio, cero librerías UI/gráficos innecesarias, `ChileDatePicker` independiente del idioma y cero estilos inline. | Sumar pruebas de componentes (Vitest + Testing Library) para `SecretariaPanel`, `JefaDashboard` y `ChileDatePicker`; modularizar `styles.css` (`1.873` líneas) y `SecretariaPanel.tsx`. |
| **Cadena de Suministro y DevSecOps** | **9,2 / 10** | Verdaccio + `--ignore-scripts` + build offline (`--network=none`), imágenes no-root (`UID 101` / `65532`) y `read-only`, `apk upgrade --no-cache`, **Trivy `0` CVEs `HIGH`/`CRITICAL`**, Gitleaks y CycloneDX SBOM. | Fijar todas las GitHub Actions por SHA completo de 40 caracteres y activar firma **Cosign** antes de producción. |
| **UX, Accesibilidad y Funcionalidad** | **8,4 / 10** | Diseño clínico consistente, contraste WCAG 2.1 AA, foco visible, estados comunicados con ícono + texto, calendario `DD/MM/YYYY` multi-idioma y diseño responsive. | Desplegar en GCP el ajuste local de `refClock` (`16/12/2026 12:00:00`) y añadir tests E2E (Playwright). |
| **Calificación Global Ponderada** | **8,6 / 10** | **Nivel sobresaliente para MVP / Hackathon**, con base sólida pensada para evolucionar a producción clínica. | Ruta clara y acotada hacia **9,5+ / 10** en entorno productivo. |

### Prioridades para llevarla a producción clínica (`9,5+ / 10`)
1. Activar **`APP_ENV=production` + `AUTH_MODE=oidc`**, deshabilitar rutas `/api/v1/demo/*`, habilitar **Cloud Armor / WAF** e implementar el provider **`gcp_cloudsql_iam`** (`cloudsqlconn`).
2. Promover ***Trusted Types*** de `Report-Only` a *enforce*, fijar GitHub Actions por SHA completo y activar firma **Cosign**.
3. Añadir columna **`cancelada_en`** en `app.agenda` para auditar **R2** a nivel de base de datos.
4. Ampliar cobertura de **tests de componentes frontend, E2E (Playwright) e integración PostgreSQL en CI**, y modularizar `styles.css`.

---

## 8. Cumplimiento Proactivo: Ley Marco de Ciberseguridad y Ley de Protección de Datos (Chile)

Aunque **no era un requisito** del reto, en este proyecto se decidió construir la arquitectura **basada en ciberseguridad y privacidad desde el diseño** (*Security & Privacy by Design*), tomando como referencia técnica los principios de:
- **Ley Marco de Ciberseguridad de Chile (Ley N°21.663)**
- **Ley de Protección de Datos Personales de Chile (Ley N°21.719)**

La decisión buscó demostrar que un sistema de salud **no debe priorizar solo la funcionalidad**, ya que las agendas médicas y listas de espera manejan información crítica y sensible para los pacientes.

### Alineación técnica aplicada

| Marco normativo | Principio | Implementación técnica en GALE AURORA |
|---|---|---|
| **Ley Marco de Ciberseguridad (Ley N°21.663)** | **Mínimo privilegio y segmentación** | Separación estricta de roles (`app_migrator` solo DDL en migrador aislado vs `app_runtime` solo DML sin `DELETE` en `ofertas_cupo`), contenedores sin privilegios (`UID 101` / `65532`) y `read-only`. |
| | **Gestión de vulnerabilidades y cadena de suministro** | Proxy privado **Verdaccio** con `--ignore-scripts`, compilación offline (`--network=none`), `apk upgrade --no-cache`, escaneo **Trivy** (`0` CVEs `HIGH`/`CRITICAL`), **Gitleaks** y **SBOM CycloneDX**. |
| | **Cifrado y resiliencia** | **TLS 1.3 Post-Cuántico (`X25519MLKEM768`)** + `scram-sha-256` en local; túnel cifrado **Cloud SQL Auth Proxy** en GCP; *rate limiting*, timeouts y manejo de errores **RFC 9457** sin filtrar detalles internos. |
| | **Trazabilidad y observabilidad segura** | Logs JSON estructurados con `request_id` en cada petición y auditoría inmutable de ofertas (**R5**) para trazabilidad operativa. |
| **Ley de Protección de Datos Personales (Ley N°21.719)** | **Minimización de datos y seudonimización** | Uso exclusivo de identificadores sintéticos en demo (`PAC-xxx`, `PROF-xx`), sin RUT, nombres reales, teléfonos ni fichas clínicas en el repositorio ni en la BD de demostración. |
| | **Prevención de exposición de datos personales** | Cero tokens o PII en `localStorage` / `sessionStorage`, `Referrer-Policy: no-referrer`, `Cache-Control: no-store` y **redacción automática** de campos sensibles (`rut`, `dni`, `email`, `phone`, `cookie`, `token`, `password`, JWT/Bearer/DPoP) en `internal/observability/logger.go`. |
| | **Exactitud, integridad e inmutabilidad** | Reglas críticas forzadas en PostgreSQL (**R1**, **R5**, **R6**) y consultas parametrizadas (`sqlc`) que impiden corrupción o borrado indebido de registros. |
| | **Control de acceso preparado para producción** | Rutas `/api/v1/*` protegidas tras middleware de autenticación OIDC/JWKS + CSRF (cookie BFF `HttpOnly`) y funciones base de aislamiento por tenant/usuario para RLS. |

### Estrategia aplicada
1. **Defensa en profundidad:** cada control se replica en la capa correcta (**Navegador/CSP → Nginx → API Go → PostgreSQL**), evitando puntos únicos de fallo.
2. ***Shift-Left Security*:** las validaciones de seguridad (`security-check`, `-race`, Gitleaks, Trivy y pruebas negativas Anti-BOPLA/`413`/CORS) se ejecutan desde desarrollo y CI, no al final.
3. ***Fail-Fast* por configuración:** la API se niega a arrancar si detecta configuraciones inseguras en producción (por ejemplo `AUTH_MODE=dev_mock` o `DB_SSLMODE` distinto de `verify-full`).
4. ***Zero Trust* en la cadena de suministro:** ningún paquete npm ejecuta scripts de instalación, el compilado corre sin red y las imágenes finales no incluyen Node.js ni gestores de paquetes.

### Qué se evitó (anti-patrones comunes)

| Riesgo evitado | Qué se hace comúnmente en MVPs | Qué hizo GALE AURORA en su lugar |
|---|---|---|
| **Robo de sesión vía XSS** | Guardar JWT/tokens en `localStorage` o `sessionStorage`. | Patrón **BFF** con cookies `HttpOnly` + `CSRF`, **CSP** estricta sin `'unsafe-inline'` y *Trusted Types*. |
| **Bypass de reglas de negocio** | Validar estados, solapamientos y auditoría solo en frontend. | Triggers **R1** y **R5**, restricción `excl_agenda_box_horario` (**R6**) y permisos mínimos en PostgreSQL. |
| **Inyección SQL y *Mass Assignment*** | Concatenar SQL o aceptar JSON arbitrario en endpoints. | Consultas parametrizadas generadas con **`sqlc`** y `DecodeStrictJSON` (`DisallowUnknownFields`, máx. `1 MiB`). |
| **Ataques a cadena de suministro** | Ejecutar `npm install` directo y desplegar imágenes con `node_modules`. | **Verdaccio** + `--ignore-scripts` + build `--network=none` + runtime Nginx/Distroless sin Node. |
| **Fuga de secretos y PII** | Credenciales en código/Git o logs imprimiendo RUT, correos y tokens. | Secretos en `.env` (ignorado) / **Secret Manager**, **Gitleaks** en CI y redacción automática en `slog`. |
| **Modo demo accidental en producción** | Dejar usuarios de prueba o login desactivado por descuido. | Bloqueo explícito al arranque (*fail-fast*) cuando `APP_ENV=production` y `AUTH_MODE=dev_mock`. |
| **Borrado de evidencia clínica** | Permitir `DELETE` o edición libre del historial de ofertas. | Tabla `app.ofertas_cupo` protegida con trigger `trg_ofertas_cupo_no_delete` y rol `app_runtime` sin `DELETE`. |
| **Rutas API devolviendo HTML** | Fallback SPA global que oculta errores `401/403/404`. | Proxy explícito para `/api/*` y `/auth/*` devolviendo `application/problem+json` (**RFC 9457**). |

> **Nota de transparencia:** este proyecto incorpora la **base técnica** alineada con la Ley N°21.663 y la Ley N°21.719 utilizando datos sintéticos. Para un **despliegue clínico productivo con datos reales de pacientes**, se deben sumar los controles organizacionales y legales correspondientes (oficial de protección de datos / DPO, evaluación de impacto, política de retención, notificación formal de incidentes, autenticación **OIDC** activa, **WAF/Cloud Armor** e **IAM Auth** hacia la base de datos).

---

## 9. Documentación Técnica y Despliegue

Para mantener este `README.md` enfocado en la visión funcional y ejecutiva, **todos los procedimientos técnicos de instalación, despliegue, arquitectura y pruebas** viven en sus documentos específicos:

| Documento | Qué encontrarás |
|---|---|
| [docs/GUIA_TRABAJO_LOCAL.md](docs/GUIA_TRABAJO_LOCAL.md) | Instalación y operación **local** 100% dockerizada en Windows, puertos, conexión DBeaver/pgAdmin y roles de BD. |
| [docs/deploy-multicloud.md](docs/deploy-multicloud.md) | **Despliegue activo en GCP** (`Cloud Run` + `Cloud SQL PG 18`, manifiestos, notas de proxy HTTPS/`/readyz`, baja de recursos) y matriz multi-cloud (**AWS / GCP / OCI**). |
| [docs/PLAN_DE_PRUEBAS.md](docs/PLAN_DE_PRUEBAS.md) | Plan de pruebas completo, casos **CA1–CA5**, pruebas funcionales (`POR`, `SEC`, `JEF`, `DB`), suites automatizadas y plantilla QA. |
| [docs/ARQUITECTURA_Y_COMPARATIVA.md](docs/ARQUITECTURA_Y_COMPARATIVA.md) | Arquitectura detallada, decisiones técnicas, trade-offs y comparativa con otras 4 arquitecturas de la industria. |
| [docs/GUIA_FORMA_DE_TRABAJO_FULLSTACK.md](docs/GUIA_FORMA_DE_TRABAJO_FULLSTACK.md) | Metodología de trabajo diario full-stack y buenas prácticas del repositorio. |
| [docs/openapi.yaml](docs/openapi.yaml) | Contrato oficial **OpenAPI `3.1.0`** de todos los endpoints REST. |
| [frontend/README.md](frontend/README.md) | Operación aislada del frontend (Verdaccio, `build-offline`, CSP / Trusted Types). |
| [db/backups/README.md](db/backups/README.md) | Respaldo limpio inicial (`v19`) e instrucciones de restauración. |
