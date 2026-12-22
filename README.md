# GALE AURORA — Agenda Ambulatoria y Lista de Espera (No-Show)

Aplicación web full-stack endurecida (**Centro Médico Aurora**) para la gestión de **agenda ambulatoria por boxes**, **reducción del ausentismo (no-show)**, **reasignación trazable de cupos liberados** y **monitoreo ejecutivo en tiempo real**, alineada con la **Norma Técnica N°231** de Chile.

Construida sobre **Go `1.27.5` (Distroless)**, **PostgreSQL `18.7-trixie` con TLS 1.3 Post-Cuántico (`X25519MLKEM768`)** y **React `19.3.1` + Vite `8.4.4` + TypeScript** servido por `nginx-unprivileged` (`UID 101`, sin Node.js ni `node_modules` en runtime). Lista para ejecutarse **100% en local con Docker Compose** y **desplegada en vivo en Google Cloud Platform (`southamerica-west1` — Santiago de Chile)**.

> **Demo en vivo (GCP Cloud Run):** **https://aurora-frontend-131876034273.southamerica-west1.run.app**
>
> **Estado actual:** **Aplicación completa operativa y verificada** — migraciones **Goose `v20`** (`17` tablas en esquema `app`), API Go con suite **`-race` y checks de seguridad 4/4 en verde**, frontend offline con **checks de seguridad 5/5 en verde**, imagen Nginx con **`0` CVEs `HIGH`/`CRITICAL` en Trivy** (`apk upgrade --no-cache`) y despliegue activo en **GCP Cloud Run + Cloud SQL PostgreSQL 18**.

---

## ¿Qué hace el aplicativo?

Permite a los equipos de admisión y jefatura clínica gestionar el ciclo de vida completo de las citas ambulatorias:

1. **Prevenir y reaccionar ante el ausentismo (no-show):** marca automáticamente como `Riesgo de inasistencia` (regla **R7**) a pacientes con `2` o más inasistencias en los últimos `90` días respecto a la fecha de referencia (`16/12/2026`).
2. **Proteger la agenda con reglas reales en base de datos y API:** impide transiciones inválidas de estado (**R1**) y solapamientos de box/horario (**R6**) mediante triggers y restricciones `EXCLUDE USING gist`.
3. **Recuperar cupos cancelados a tiempo (≥ 60 min):** clasifica las cancelaciones (**R2**), prioriza candidatos elegibles de la lista de espera (**R3 / R4**) y registra cada contacto/oferta de forma **inmutable** (**R5**).
4. **Dar visibilidad ejecutiva en tiempo real:** calcula indicadores, causas de pérdida, desglose por especialidad NT N°231, historial de auditoría R5 y recordatorios priorizados directamente desde PostgreSQL.

---

## Módulos del Sistema

La barra superior institucional (**Centro Médico Aurora**) mantiene el acceso limpio con indicador de contexto y estado en vivo (`API OK` / `BD OK`). El **Portal de Acceso** presenta los tres módulos principales:

| Módulo | Perfil / Uso | Funcionalidades clave |
|---|---|---|
| **Portal de Acceso (`Inicio`)** | Navegación principal | Resumen institucional (fecha de corte `16/12/2026`, centros `CEN-01 · CEN-02`, estándar `NT N°231`) y tarjetas de ingreso a cada módulo. |
| **Agenda Secretaria** | Admisión médica | Calendario diario por boxes (`09:00`–`19:00`, bloques de 30 min) con encabezados sticky (`BOX`, código NT N°231, especialidad y profesional), barra compacta con selector de sede colapsable (Región → Comuna → Centro DEIS), secretaria activa, reloj de referencia editable (`DD/MM/YYYY HH:MM:SS`), buscador y chips por estado, alertas rojas de riesgo **R7**, acciones rápidas según **R1** y panel lateral (Drawer) para ofrecer cupos **R2/R3/R4** y revisar el historial inmutable **R5**. |
| **Dashboard Jefa del Centro** | Dirección / Jefatura | Filtros globales en una línea (`Centro`, `Especialidad NT N°231`, `Desde`, `Hasta`, `Limpiar`, `Aplicar Filtros` y recarga rápida `↻`), 4 KPIs ejecutivos con gauge SVG (`Cupos Liberados`, `Cupos Recuperados`, `Tasa de Recuperación %`, `Perdidos Irrecuperables`), gráfico de **dona** de distribución y gráfico de **barras agrupadas** por especialidad con ejes enteros, auditoría inmutable **R5** y tabla de **Recordatorios Priorizados (R7)** filtrada por rango de fechas. |
| **Modo QA** | Verificación funcional y técnica | Grilla estandarizada de pruebas interactivas contra los endpoints reales del backend: **CA1**, **CA1-R4**, **CA3**, **CA4**, **CA5** (suite segura masiva sin escritura) y **CA2** (ejecución explícita con `POST` porque persiste en `app.ofertas_cupo`). Incluye contadores `PASS`/`FAIL`, código HTTP y payload JSON completo. |

---

## Reglas de Negocio (R1–R7)

| Regla | Descripción | Dónde se exige |
|---|---|---|
| **R1** | Flujo válido: `agendada` → `confirmada` → `llegó` → `atendida`. Desde `agendada` o `confirmada` se permite pasar a `cancelada` o `no_asistio`. Cualquier otro cambio se rechaza (`HTTP 409`). | BD (`app.estados_cita_transiciones` + trigger `trg_agenda_validar_transicion_estado`), API (`PATCH /agenda/{cita_id}/estado`, CA4) y UI. |
| **R2** | Un cupo se libera **solo** si la cita se cancela con **60 minutos o más** de anticipación. Un `no_asistio` nunca libera cupo. | API (`POST /agenda/evaluar-cancelacion`, dashboard SQL) y UI (`SecretariaPanel`). |
| **R3** | Lista de espera ordenada por prioridad clínica (`Alta` > `Media` > `Baja`) y, a igual prioridad, por `fecha_ingreso` más antigua primero. | SQL (`lista_espera`, candidatos CA1) y UI. |
| **R4** | Solo se ofrece un cupo a quien espere esa **misma especialidad**, en ese **mismo centro** y **no tenga otra cita a esa misma hora**. | SQL/API (`GET .../candidatos?cita_id={id}`, CA1-R4). |
| **R5** | Si el paciente rechaza o no contesta, el cupo pasa al siguiente elegible. Toda oferta es **inmutable** (no se puede borrar). | BD (trigger `trg_ofertas_cupo_no_delete`, permisos `app_runtime` sin `DELETE`), API (`POST /ofertas-cupo/cita/{id}/responder`) y UI. |
| **R6** | Dos citas no pueden ocupar el mismo `box` a la misma hora en el mismo centro. | BD (`btree_gist` + restricción `excl_agenda_box_horario` en `00020_r6_no_overlap_box.sql`). |
| **R7** | Todo paciente con `2` o más `no_asistio` en los últimos `90` días respecto a la fecha de referencia aparece marcado como `Riesgo de inasistencia`. | SQL/API (`GET .../riesgo-inasistencia`, agenda diaria, dashboard recordatorios) y UI. |

---

## Arquitectura General y Promoción Multi-Cloud

```mermaid
flowchart TB
    subgraph CLIENTS["Clientes Multi-Frontend"]
        SPA["Web SPA (React 19.3.1 + Nginx BFF, zero tokens en Storage)"]
        MOB["Clientes M2M / Móviles (OpenAPI 3.1.0 + Bearer JWT / Hook DPoP)"]
    end

    subgraph LOCAL["Entorno Local (Docker Compose — Loopback 127.0.0.1)"]
        NGX["hackaton_uc_frontend (nginx-unprivileged 1.31.7, UID 101, read-only)"]
        API["hackaton_uc_api (Go 1.27.5 Distroless, UID 65532, read-only)"]
        MIG["migrator (goose v3.30.2, one-shot, app_migrator)"]
        PG["hackaton_uc_postgres (PG 18.7-trixie, TLS 1.3 X25519MLKEM768 + SCRAM)"]
        VD["hackaton_uc_verdaccio (6.11.5, --profile registry, solo build)"]
    end

    subgraph CLOUD["Promoción de los MISMOS Artefactos (Cero Rebuild de Código)"]
        GCP["GCP: Cloud Armor + LB/CDN + Cloud Run + Cloud SQL PG 18 (PSC + IAM Auth)"]
        AWS["AWS: WAF + CloudFront/S3 + ECS Fargate + RDS Proxy PG 18 (IAM Auth)"]
        OCI["OCI: WAF + LB/Object Storage + Container Instances/OKE + PG 18 Privado"]
    end

    SPA -->|"http://127.0.0.1:3001"| NGX
    MOB -->|"http://127.0.0.1:8081/api/v1"| API
    NGX -->|"/api/* y /auth/* (sin fallback HTML)"| API
    API -->|"TLS 1.3 PQC (app_runtime, solo DML)"| PG
    MIG -.->|"TLS 1.3 PQC (app_migrator, DDL)"| PG
    VD -.->|"Descarga aislada --ignore-scripts"| NGX
    NGX -.->|"Mismo dist/ / imagen"| CLOUD
    API -.->|"Misma imagen Distroless"| CLOUD
```

---

## Modelo de Datos (`app.*` — Goose `v20`)

Base de datos `hackaton_uc` con zona horaria `America/Santiago`, `datestyle = SQL, DMY` y `17` tablas de negocio/catálogo verificadas en vivo:

| Tabla | Filas | Propósito |
|---|---:|---|
| `app.regiones` | `16` | División político-administrativa (NT N°231). |
| `app.comunas` | `346` | Comunas enlazadas por `region_codigo`. |
| `app.centros_salud` | `2` | Centros activos con código DEIS (`CEN-01`, `CEN-02`). |
| `app.tipo_identificador` | `7` | Catálogo oficial de identificadores de paciente (NT N°231, v1.0.0). |
| `app.especialidades` | `76` | Catálogo oficial de especialidades médicas (NT N°231). |
| `app.tipos_consulta` | `2` | `Primera consulta` y `Consulta de seguimiento` (NT N°231). |
| `app.estados_cita` | `6` | Estados operativos de la cita (`agendada`, `confirmada`, `llegó`, `atendida`, `cancelada`, `no_asistio`). |
| `app.estados_cita_transiciones` | `7` | Matriz de transiciones válidas exigida por trigger (**R1**). |
| `app.prioridades_espera` | `3` | Prioridades clínicas (`Alta`, `Media`, `Baja`). |
| `app.profesionales` | `8` | Profesionales vinculados a centro y especialidad. |
| `app.pacientes` | `132` | Pacientes de agenda y lista de espera. |
| `app.lista_espera` | `40` | Pacientes en espera por centro, especialidad y prioridad (**R3 / R4**). |
| `app.historial_asistencia` | `396` | Historial de los últimos 6 meses para cálculo de riesgo (**R7**). |
| `app.agenda` | `153` | Citas (`CIT-0001`..`CIT-0153`) con `excl_agenda_box_horario` (**R6**). |
| `app.estados_oferta` | `4` | Estados de oferta (`pendiente`, `aceptada`, `rechazada`, `sin_respuesta`). |
| `app.ofertas_cupo` | `0` | Registro inmutable de contactos/ofertas (**R5**, `trg_ofertas_cupo_no_delete`). |
| `app.configuracion_sistema` | `1` | Fecha de referencia del sistema (`app.fn_fecha_referencia()` = `16/12/2026 12:00:00`). |

> Existe una copia limpia de respaldo en `db/backups/` (`hackaton_uc_baseline_v19.dump` y `.sql`, ver [db/backups/README.md](db/backups/README.md)).

---

## Endpoints Principales de la API REST

Todos los endpoints de fecha/hora respetan estrictamente el contrato chileno: **`DD/MM/YYYY`** y **`DD/MM/YYYY HH:MM:SS`** (24h, `America/Santiago`).

| Grupo | Endpoint | Uso |
|---|---|---|
| **Salud** | `GET /healthz` · `GET /readyz` | Liveness y readiness (incluye ping TLS 1.3 PQC a PostgreSQL). |
| **Territorio** | `GET /api/v1/demo/regiones` · `/comunas` · `/centros` | Filtros territoriales en cascada (solo regiones/comunas con centros activos). |
| **Catálogos** | `GET /api/v1/demo/especialidades` · `/tipos-identificador` · `/tipos-consulta` · `/estados-cita` · `/prioridades-espera` · `/profesionales` · `/pacientes` · `/lista-espera` · `/historial-asistencia` | Consulta de catálogos NT N°231 y entidades maestras. |
| **Agenda** | `GET /api/v1/demo/agenda/centro/{centro_id}/dia?fecha=DD/MM/YYYY` | Agenda diaria agrupada por box (`box ASC, fecha_hora ASC`) con flags **R7**. |
| **Estado (R1)** | `PATCH /api/v1/demo/agenda/{cita_id}/estado` | Cambia el estado validando la matriz **R1** en BD (`409 Conflict` si es inválida). |
| **Ofertas (R5)** | `GET /api/v1/demo/ofertas-cupo/...` · `POST /api/v1/demo/ofertas-cupo/cita/{cita_id}/responder` | Consulta historial inmutable y registra respuestas avanzando al siguiente elegible. |
| **Dashboard Jefa** | `GET /api/v1/demo/dashboard/resumen` · `/ofertas` · `/recordatorios-priorizados` | Métricas en tiempo real filtrables por `centro_id`, `especialidad_codigo`, `desde` y `hasta`. |
| **CA1–CA5** | `GET .../candidatos?cita_id=` · `POST .../responder` · `POST .../evaluar-cancelacion` · `POST .../validar-transicion` · `GET .../riesgo-inasistencia?fecha=` | Verificación directa de los criterios de aceptación (expuestos también en `/api/v1/...`). |

Contrato completo en [docs/openapi.yaml](docs/openapi.yaml).

---

## Despliegue Local (100% Dockerizado)

**No necesitas instalar Go, Node.js, `npm`, `pnpm`, `sqlc`, `goose`, `openssl` ni `make` en tu equipo.**

> **Regla de seguridad:** Nunca ejecutes `npm install`, `pnpm install`, `npx` ni `vite --host` directamente en el host. Todas las dependencias de frontend pasan por **Verdaccio** con `--ignore-scripts` y el build corre con `--network=none`.

### Windows PowerShell

```powershell
# 1. Crear archivo de entorno local (solo la primera vez)
Copy-Item .env.example .env
# Reemplaza los valores CHANGE_ME_* por contraseñas fuertes.

# 2. Backend: generar certificados TLS P-384, levantar PostgreSQL 18.7 + API Go y aplicar migraciones
.\scripts\dev.ps1 up
.\scripts\dev.ps1 migrate

# 3. Frontend aislado: levantar Verdaccio, descargar dependencias y compilar offline
.\frontend\scripts\dev.ps1 registry-up
.\frontend\scripts\dev.ps1 deps-fetch
.\frontend\scripts\dev.ps1 build-offline
.\frontend\scripts\dev.ps1 audit-deps
.\frontend\scripts\dev.ps1 build-prod

# 4. Levantar stack completo (PostgreSQL + API Go + Frontend Nginx)
.\frontend\scripts\dev.ps1 up

# 5. Ejecutar pruebas y verificaciones de seguridad
.\scripts\dev.ps1 test
.\scripts\dev.ps1 security-check
.\frontend\scripts\dev.ps1 security-check
```

### Linux / macOS / WSL (`Makefile`)

```bash
cp .env.example .env
make up && make migrate && make test && make security-check
make -C frontend registry-up deps-fetch build-offline audit-deps build-prod up security-check
```

### Puertos locales (`127.0.0.1`)

| Servicio | Default (`.env.example`) | Entorno actual (`.env`) | Uso |
|---|---|---|---|
| **Frontend estático (Nginx)** | `http://127.0.0.1:3000` | `http://127.0.0.1:3001` | Aplicación web + proxy `/api/*` y `/auth/*` |
| **Backend Go API** | `http://127.0.0.1:8080` | `http://127.0.0.1:8081` | `/healthz`, `/readyz`, `/api/v1/*` |
| **PostgreSQL 18.7** | `127.0.0.1:5432` | `127.0.0.1:5433` | DBeaver / pgAdmin (`sslmode=verify-full` + `certs/ca.crt`) |
| **Verdaccio (`--profile registry`)** | `http://127.0.0.1:4873` | `http://127.0.0.1:4873` | Proxy npm privado (solo para `deps-fetch` / `audit-deps`) |

### Conexión a Base de Datos (DBeaver / pgAdmin 4)
- **Host:** `127.0.0.1` · **Puerto:** `5433` (o `DB_HOST_PORT` en `.env`) · **BD:** `hackaton_uc` · **Esquema:** `app`
- **SSL Mode:** `verify-full` · **Root CA:** `certs/ca.crt` *(nunca `ca.key` ni `server.key`)*
- **Roles:** `app_migrator` (DDL / migraciones) y `app_runtime` (solo DML en runtime).

### Restaurar copia limpia inicial
```powershell
docker cp .\db\backups\hackaton_uc_baseline_v19.dump hackaton_uc_postgres:/tmp/restore.dump
docker exec -u postgres hackaton_uc_postgres pg_restore --clean --if-exists --no-owner -d hackaton_uc /tmp/restore.dump
docker exec -u postgres hackaton_uc_postgres rm -f /tmp/restore.dump
```

*(Nota: si luego restauras `v19`, ejecuta `.\scripts\dev.ps1 migrate` para reaplicar `00020_r6_no_overlap_box.sql`.)*

---

## Despliegue Activo en GCP (`southamerica-west1` — Santiago de Chile)

La aplicación está desplegada en modo **Demo / bajo costo** en el proyecto **`gdp-event-vody4v`** usando **Cloud Build**, **Artifact Registry**, **Secret Manager**, **Cloud SQL PostgreSQL 18** y **Cloud Run** (sin Docker Desktop local).

| Recurso | Detalle |
|---|---|
| **Frontend (`aurora-frontend`)** | https://aurora-frontend-131876034273.southamerica-west1.run.app (`nginx-unprivileged` UID `101`, `apk upgrade --no-cache`, proxy HTTPS `/api/*`, `/auth/*` y `/readyz`) |
| **Backend API (`aurora-api`)** | https://aurora-api-131876034273.southamerica-west1.run.app (Go `1.27.5` Distroless + sidecar `cloud-sql-proxy` en `127.0.0.1:5432`, health-check `/readiness:9090`, `scale-to-zero`) |
| **Migrador (`aurora-migrator`)** | Cloud Run Job one-shot (`goose up`, **v20**) con sidecar `cloud-sql-proxy` |
| **Base de Datos (`aurora-pg18`)** | Cloud SQL **PostgreSQL 18** (`db-f1-micro`, 10 GB SSD, `America/Santiago`, BD `hackaton_uc`, roles `app_migrator` y `app_runtime`, extensión `btree_gist`) |
| **Artifact Registry** | `southamerica-west1-docker.pkg.dev/gdp-event-vody4v/aurora` (`api`, `migrator`, `frontend`) |
| **Secret Manager** | `aurora-db-admin-pass`, `aurora-db-migrator-pass`, `aurora-db-runtime-pass` |

### Manifiestos de despliegue GCP incluidos en el repo
- [cloudbuild.gcp.yaml](cloudbuild.gcp.yaml): compila y sube las 3 imágenes (`api`, `migrator`, `frontend`) a Artifact Registry.
- [cloudbuild.dbinit.yaml](cloudbuild.dbinit.yaml): endurecimiento inicial de `aurora-pg18` (`schema app`, `btree_gist`, `timezone=America/Santiago`, `DateStyle=SQL, DMY`, permisos mínimos).
- [cloudrun-migrator.yaml](cloudrun-migrator.yaml): Cloud Run Job `aurora-migrator` + sidecar `cloud-sql-proxy`.
- [cloudrun-api.yaml](cloudrun-api.yaml): Cloud Run Service `aurora-api` + sidecar `cloud-sql-proxy`.
- [.gcloudignore](.gcloudignore): excluye secretos/cachés y permite subir `frontend/dist/` a Cloud Build.

### Notas técnicas del despliegue en Cloud Run
- **Proxy HTTPS en Nginx:** [frontend/nginx/default.conf.template](frontend/nginx/default.conf.template) ahora usa `proxy_pass ${BACKEND_ORIGIN};`, `proxy_ssl_server_name on;` y `Host $proxy_host;` para funcionar tanto en local (`http://api:8080` en [docker-compose.yml](docker-compose.yml)) como contra Cloud Run (`https://aurora-api-...run.app`).
- **Sonda de salud en barra superior:** Google Cloud Run reserva `/healthz` en su borde con `404`; por eso [frontend/src/App.tsx](frontend/src/App.tsx) valida `API OK` y `BD OK` primero con `/readyz` y usa `/healthz` solo como fallback.
- **Dar de baja la demo (volver a costo \$0):**
  ```powershell
  $REGION = "southamerica-west1"
  $PROJECT_ID = "<TU_PROJECT_ID>"
  gcloud run services delete aurora-frontend aurora-api --region $REGION --project $PROJECT_ID --quiet
  gcloud run jobs delete aurora-migrator --region $REGION --project $PROJECT_ID --quiet
  gcloud sql instances delete aurora-pg18 --project $PROJECT_ID --quiet
  ```

---

## Despliegue en la Nube (GCP, AWS y OCI)

Los **mismos artefactos inmutables** (`frontend/dist/`, `hackaton-uc-frontend:prod`, `hackaton-uc-api:prod` y `hackaton-uc-migrator:prod`) se promueven sin modificar código cambiando únicamente infraestructura, secretos y variables de entorno.

### Variables obligatorias en producción

```env
APP_ENV=production
AUTH_MODE=oidc                          # dev_mock falla al arranque en production (fail-fast)
OIDC_ISSUER_URL=https://idp.tu-dominio.cl/...
OIDC_AUDIENCE=hackaton-uc-api
OIDC_JWKS_URL=https://idp.tu-dominio.cl/.../jwks
ALLOWED_ORIGINS=https://app.tu-dominio.cl
TRUST_PROXY_HEADERS=true                # Solo detrás del Load Balancer / WAF gestionado
DB_SSLMODE=verify-full
DB_AUTH_PROVIDER=gcp_cloudsql_iam       # o aws_rds_iam
```

### Equivalencia por nube

| Capa | **GCP** | **AWS** | **OCI** |
|---|---|---|---|
| **Frontend estático** | Cloud Storage + HTTPS LB + Cloud CDN (o Cloud Run UID `101`, `read-only`) | S3 privado (OAC) + CloudFront + Response Headers Policy (o ECS Fargate UID `101`) | Object Storage + LB + WAF (o Container Instances / OKE) |
| **WAF / Enrutamiento** | Cloud Armor + URL Map (`/api/*`, `/auth/*` → API sin fallback HTML) | AWS WAF + CloudFront Behaviors / ALB | OCI WAF + Load Balancer |
| **Backend API (Go)** | Cloud Run (Direct VPC Egress) o GKE Autopilot | ECS Fargate (subred privada) o EKS | Container Instances / OKE |
| **PostgreSQL 18** | Cloud SQL PG 18 (IP privada / PSC) + IAM Auth | RDS PG 18 (privada) + RDS Proxy IAM Auth + `global-bundle.pem` | OCI Database with PostgreSQL (privada) |
| **Migraciones** | Cloud Run Job (`app_migrator`, previo al rollout) | ECS One-Off Task (`app_migrator`, previo al rollout) | Job / Pod one-shot (`app_migrator`) |
| **Secretos / Registry** | Secret Manager + Artifact Registry | Secrets Manager + Amazon ECR | Vault + OCIR |

### Comandos de referencia — GCP

```bash
# 1. Etiquetar y subir imágenes inmutables a Artifact Registry
docker tag hackaton-uc-api:prod ${REGION}-docker.pkg.dev/${PROJECT_ID}/aurora/api:${TAG}
docker tag hackaton-uc-migrator:prod ${REGION}-docker.pkg.dev/${PROJECT_ID}/aurora/migrator:${TAG}
docker tag hackaton-uc-frontend:prod ${REGION}-docker.pkg.dev/${PROJECT_ID}/aurora/frontend:${TAG}
docker push ${REGION}-docker.pkg.dev/${PROJECT_ID}/aurora/api:${TAG}
docker push ${REGION}-docker.pkg.dev/${PROJECT_ID}/aurora/migrator:${TAG}
docker push ${REGION}-docker.pkg.dev/${PROJECT_ID}/aurora/frontend:${TAG}

# 2. Ejecutar migraciones aisladas ANTES del rollout
gcloud run jobs execute aurora-migrator --region=${REGION} --wait

# 3. Desplegar API Go con salida privada hacia Cloud SQL PG 18 (sslmode=verify-full)
gcloud run deploy aurora-api \
  --image=${REGION}-docker.pkg.dev/${PROJECT_ID}/aurora/api:${TAG} \
  --region=${REGION} --ingress=internal-and-cloud-load-balancing \
  --vpc-egress=private-ranges-only --network=${VPC} --subnet=${SUBNET} \
  --set-env-vars="APP_ENV=production,AUTH_MODE=oidc,DB_SSLMODE=verify-full,TRUST_PROXY_HEADERS=true"

# 4. Exponer vía External HTTPS Load Balancer + Cloud Armor (/api/* y /auth/* -> aurora-api; /* -> frontend)
```

### Comandos de referencia — AWS

```bash
# 1. Autenticar y subir imágenes a Amazon ECR
aws ecr get-login-password --region ${REGION} | docker login --username AWS --password-stdin ${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com
docker tag hackaton-uc-api:prod ${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com/aurora-api:${TAG}
docker push ${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com/aurora-api:${TAG}

# 2. Ejecutar tarea one-off de migración (rol app_migrator) ANTES del rollout
aws ecs run-task --cluster ${CLUSTER} --task-definition aurora-migrator --launch-type FARGATE \
  --network-configuration "awsvpcConfiguration={subnets=[${PRIV_SUBNETS}],securityGroups=[${SG_MIGRATOR}],assignPublicIp=DISABLED}"

# 3. Actualizar servicio ECS Fargate de la API (subred privada -> RDS Proxy IAM + global-bundle.pem)
aws ecs update-service --cluster ${CLUSTER} --service aurora-api --force-new-deployment

# 4. Sincronizar frontend/dist/ a S3 privado (OAC) detrás de CloudFront + Response Headers Policy + AWS WAF
```

### Comandos de referencia — OCI
1. Subir `api`, `migrator` y `frontend` a **OCIR** con tags inmutables.
2. Ejecutar `migrator` en subred privada con `app_migrator` antes de actualizar la API.
3. Desplegar `api` en **Container Instances / OKE** con acceso privado a PostgreSQL 18 (`verify-full`).
4. Publicar el frontend detrás de **OCI Load Balancer + WAF** encaminando `/api/*` y `/auth/*` a la API sin fallback HTML.

---

## Seguridad y Calidad Verificadas

| Verificación | Resultado |
|---|---|
| `.\scripts\dev.ps1 test` (Go + `-race`) | **PASS** — 25+ tests de endpoints, reglas R1–R7, CA1–CA5, `clock` y `timex`. |
| `.\scripts\dev.ps1 security-check` (Backend) | **4/4 PASS** — `-race`, handshake **TLS 1.3 PQC (`X25519MLKEM768`)**, `app_runtime` sin DDL, pruebas negativas live (`400`, `413`, CORS, headers). |
| `.\frontend\scripts\dev.ps1 security-check` (Frontend) | **5/5 PASS** — escaneo estático limpio, `vite 8.4.4` / `rolldown 1.5.1` sin vulnerabilidades, `build-offline` (`--network=none`, `0` archivos `.map`), imagen Nginx `UID 101` sin Node/`node_modules`, headers CSP/Trusted Types y proxy `/api/*` sin fallback HTML. |
| `vitest` (`src/api/client.test.ts`) | **5/5 PASS** |

---

## Índice de Documentación

| Documento | Contenido |
|---|---|
| [docs/openapi.yaml](docs/openapi.yaml) | Contrato oficial OpenAPI `3.1.0`. |
| [docs/GUIA_TRABAJO_LOCAL.md](docs/GUIA_TRABAJO_LOCAL.md) | Guía detallada para Windows, DBeaver / pgAdmin 4 y roles. |
| [docs/GUIA_FORMA_DE_TRABAJO_FULLSTACK.md](docs/GUIA_FORMA_DE_TRABAJO_FULLSTACK.md) | Flujo diario full-stack y buenas prácticas del repositorio. |
| [docs/ARQUITECTURA_Y_COMPARATIVA.md](docs/ARQUITECTURA_Y_COMPARATIVA.md) | Arquitectura detallada, trade-offs y comparativa técnica. |
| [docs/deploy-multicloud.md](docs/deploy-multicloud.md) | Checklist operativa de promoción a AWS, GCP y OCI. |
| [db/backups/README.md](db/backups/README.md) | Respaldo limpio inicial (`v19`) y comandos de restauración. |
| [frontend/README.md](frontend/README.md) | Operación aislada del frontend (Verdaccio, `build-offline`, CSP). |
