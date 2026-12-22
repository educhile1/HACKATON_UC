# HACKATON_UC — Arquitectura Full-Stack Endurecida (Dic 2026)

Plataforma base endurecida al estándar de ciberseguridad de **diciembre de 2026**, con **aislamiento estricto de cadena de suministro en Frontend**, **API REST en Go `1.27.5` (Distroless)** y **PostgreSQL `18.7-trixie` con TLS 1.3 Post-Cuántico (`X25519MLKEM768`)**, ejecutándose 100% en local con Docker Compose y preparada sin reescritura de código para desplegarse en **GCP**, **AWS** y **OCI**.

> **Estado actual:** **Fase 1 completada y verificada** (backend, base de datos endurecida, migrador aislado, proxy privado Verdaccio, frontend estático BFF y suites negativas de seguridad en verde; **sin tablas ni relaciones ER de negocio todavía**). El modelo Entidad-Relación se incorporará en la **Fase 2** sobre `db/migrations/` y `db/queries/`.

---

## Arquitectura General y Promoción Multi-Cloud

```mermaid
flowchart TB
    subgraph CLIENTS["Clientes Multi-Frontend (No Confiables)"]
        SPA["Web SPA (React 19.3.1 + BFF Cookie HttpOnly + CSRF)"]
        MOB["Apps Móviles / M2M (Bearer JWT / Hook DPoP RFC 9449)"]
    end

    subgraph LOCAL["Entorno Local (Docker Compose - Loopback 127.0.0.1)"]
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
    API -->|"TLS 1.3 PQC (app_runtime, DML)"| PG
    MIG -.->|"TLS 1.3 PQC (app_migrator, DDL)"| PG
    VD -.->|"Descarga aislada --ignore-scripts"| NGX
    NGX -.->|"Mismo dist/ / imagen"| CLOUD
    API -.->|"Misma imagen Distroless"| CLOUD
```

---

## Stack Tecnológico Verificado (Dic 2026)

| Capa | Tecnología y Versión Exacta | Endurecimiento Clave |
|---|---|---|
| **Frontend UI** | `react@19.3.1`, `react-dom@19.3.1`, `dompurify@3.5.1` | Soporte nativo *Trusted Types* (`app-default`), cero tokens en Web Storage, cero SDKs cloud. |
| **Build / Cadena de Suministro** | `vite@8.4.4` (`rolldown@1.5.1`), `typescript@5.9.3`, `pnpm@12.30.1`, `node:26.15.1-alpine` | Verdaccio `6.11.5`, `ignore-scripts=true`, compilación `--network=none`, `sourcemap: false`. |
| **Servidor Estático** | `nginxinc/nginx-unprivileged:1.31.7-alpine3.24` | UID `101`, `read_only: true`, sin Node.js, sin `npm`/`pnpm`, sin `node_modules`. CSP estricta. |
| **Backend API** | `Go 1.27.5` (`golang:1.27.5-trixie` → `distroless/static-debian13:nonroot`) | Binario estático `CGO_ENABLED=0`, UID `65532`, anti-Slowloris, RFC 9457, JSON estricto 1 MiB. |
| **Datos / SQL** | `postgres:18.7-trixie`, `pgx/v5 v5.13.0`, `sqlc/sqlc:1.31.1` | TLS 1.3 `X25519MLKEM768:secp384r1`, `scram-sha-256`, protocolo extendido, `app_runtime` sin DDL. |
| **Migraciones** | `goose/v3 v3.30.2` (módulo aislado `tools/migrator`) | Ejecutadas como job separado con rol `app_migrator`, nunca dentro del runtime API. |
| **Auth / Router / Contrato** | `chi/v5 v5.5.0`, `golang-jwt/jwt/v5 v5.4.0`, `openapi.yaml` (`3.1.0`) | OIDC/JWKS (Cookie BFF + Bearer + hook DPoP RFC 9449); `dev_mock` bloqueado en `production`. |
| **Certificados Dev** | `alpine/openssl:3.5.10` | CA y certificado servidor ECDSA P-384 con SAN (`postgres`, `localhost`, `127.0.0.1`). |

---

## Despliegue Local Completo (100% Dockerizado)

**No necesitas instalar Go, Node.js, `npm`, `pnpm`, `sqlc`, `goose`, `openssl` ni `make` en Windows.**

> **Regla estricta de seguridad:** Nunca ejecutes `npm install`, `pnpm install`, `npx` ni `vite --host` directamente en tu host. No montes `~/.aws`, `~/.config/gcloud`, `~/.oci` ni `~/.ssh` en contenedores de build.

### Opción A: Windows PowerShell

```powershell
# 1. Preparar variables de entorno (solo la primera vez)
Copy-Item .env.example .env
# Edita .env y reemplaza los valores CHANGE_ME_* por contraseñas aleatorias fuertes.

# 2. Backend: generar CA/certs P-384, levantar PostgreSQL 18.7 + API Go y migrar
.\scripts\dev.ps1 up
.\scripts\dev.ps1 migrate

# 3. Frontend aislado: levantar Verdaccio, descargar deps (--ignore-scripts) y compilar offline (--network=none)
.\frontend\scripts\dev.ps1 registry-up
.\frontend\scripts\dev.ps1 deps-fetch
.\frontend\scripts\dev.ps1 build-offline
.\frontend\scripts\dev.ps1 audit-deps
.\frontend\scripts\dev.ps1 build-prod

# 4. Levantar stack completo (PostgreSQL + API Go + Frontend Nginx)
.\frontend\scripts\dev.ps1 up

# 5. Ejecutar auditorías de seguridad completas (Backend 4/4 + Frontend 5/5)
.\scripts\dev.ps1 security-check
.\frontend\scripts\dev.ps1 security-check
```

### Opción B: Linux / macOS / WSL (`Makefile`)

```bash
cp .env.example .env
make up && make migrate && make security-check
make -C frontend registry-up deps-fetch build-offline audit-deps build-prod up security-check
```

### Puertos locales y acceso en tu PC (loopback `127.0.0.1`)

| Servicio | Valor por defecto (`.env.example`) | Puerto activo en este PC (`.env` local) | Uso |
|---|---|---|---|
| **Frontend estático (Nginx)** | `http://127.0.0.1:3000` | `http://127.0.0.1:3001` | Interfaz web + proxy `/api/*` y `/auth/*` |
| **Backend Go API** | `http://127.0.0.1:8080` | `http://127.0.0.1:8081` | `/healthz`, `/readyz`, `/api/v1/*` |
| **PostgreSQL 18.7** | `127.0.0.1:5432` | `127.0.0.1:5433` | DBeaver / pgAdmin (`sslmode=verify-full` + `certs/ca.crt`, usuario `app_migrator` o `app_runtime`) |
| **Verdaccio (perfil `registry`)** | `http://127.0.0.1:4873` | `http://127.0.0.1:4873` | Proxy privado npm (solo para `deps-fetch` / `audit-deps`) |

### Conexión rápida desde DBeaver / pgAdmin 4
- **Host:** `127.0.0.1` · **Puerto:** `5433` (o `DB_HOST_PORT` en tu `.env`) · **BD:** `hackaton_uc` · **Esquema:** `app`
- **SSL Mode:** `verify-full` · **Root CA:** `certs/ca.crt` *(nunca `ca.key` ni `server.key`)*
- **Roles:** `app_migrator` (DDL / scripts) y `app_runtime` (solo DML). El superusuario `postgres` está bloqueado por TCP.

*(Guía detallada paso a paso en [docs/GUIA_TRABAJO_LOCAL.md](docs/GUIA_TRABAJO_LOCAL.md).)*

---

## Despliegue en la Nube: GCP y AWS (sin Reescribir Código)

Los **mismos artefactos inmutables** (`dist/` o `hackaton-uc-frontend:prod`, `hackaton-uc-api:prod` y `hackaton-uc-migrator:prod`) se promueven directo a producción cambiando solo infraestructura, variables de entorno y `/config.json`.

### Resumen de Topología por Nube

| Capa | **Google Cloud Platform (GCP)** | **Amazon Web Services (AWS)** |
|---|---|---|
| **Frontend estático** | Cloud Storage + External HTTPS LB + Cloud CDN (o Cloud Run UID `101`, `read-only`) | S3 privado (OAC) + CloudFront + Response Headers Policy (o ECS Fargate UID `101`, `read-only`) |
| **WAF y Enrutamiento Borde** | **Cloud Armor** + URL Map (`/api/*`, `/auth/*` → Backend Go sin fallback HTML) | **AWS WAF** + CloudFront Behaviors / API Gateway / ALB (`/api/*`, `/auth/*` → Backend Go sin fallback HTML) |
| **Backend API (Go `1.27.5`)** | **Cloud Run** (Direct VPC Egress) o GKE Autopilot | **ECS Fargate** en subredes privadas o EKS |
| **Base de Datos (PG `18`)** | **Cloud SQL PostgreSQL 18** (IP privada / Private Service Connect) + `--auto-iam-authn` | **RDS PostgreSQL 18** (subred privada) + **RDS Proxy IAM Auth** + `global-bundle.pem` |
| **Migraciones (`app_migrator`)** | **Cloud Run Job** (ejecutado antes del rollout de la API) | **ECS One-Off Task** (ejecutada antes del rollout de la API) |
| **Secretos y TLS** | Secret Manager + Google Certificate Manager (CA P-384 / RSA-3072+) | AWS Secrets Manager + ACM / Private CA (P-384 / RSA-3072+) |
| **Registro de Imágenes** | Artifact Registry (escaneo de vulnerabilidades) | Amazon ECR (tags inmutables + scan on push) |
| **Proxy npm con cuarentena (48h–7d)** | Nexus / Artifactory / Verdaccio endurecido en VPC privada | **AWS CodeArtifact** (upstream npmjs + cuarentena) |
| **Identidad OIDC** | Identity Platform / Keycloak `>=26.8.3` | Amazon Cognito / Keycloak `>=26.8.3` |

### Variables Obligatorias en Producción (ambas nubes)
```env
APP_ENV=production
AUTH_MODE=oidc                          # dev_mock falla al arranque en production (fail-fast)
OIDC_ISSUER_URL=https://idp.tu-dominio.cl/...
OIDC_AUDIENCE=hackaton-uc-api
OIDC_JWKS_URL=https://idp.tu-dominio.cl/.../jwks
ALLOWED_ORIGINS=https://app.tu-dominio.cl
TRUST_PROXY_HEADERS=true                # Solo detrás del Load Balancer / WAF gestionado
DB_SSLMODE=verify-full
DB_AUTH_PROVIDER=gcp_cloudsql_iam       # o aws_rds_iam (conectar provider en config.go)
```

### Pasos Rápidos de Despliegue

#### En GCP (referencia)
```bash
# 1. Subir imágenes inmutables a Artifact Registry
docker tag hackaton-uc-api:prod ${REGION}-docker.pkg.dev/${PROJECT_ID}/hackaton/api:${TAG}
docker tag hackaton-uc-migrator:prod ${REGION}-docker.pkg.dev/${PROJECT_ID}/hackaton/migrator:${TAG}
docker tag hackaton-uc-frontend:prod ${REGION}-docker.pkg.dev/${PROJECT_ID}/hackaton/frontend:${TAG}
docker push --all-tags ${REGION}-docker.pkg.dev/${PROJECT_ID}/hackaton/api

# 2. Ejecutar migraciones aisladas (Cloud Run Job con app_migrator) ANTES del rollout
gcloud run jobs execute hackaton-migrator --region=${REGION} --wait

# 3. Desplegar API Go con Direct VPC Egress hacia Cloud SQL PG 18 privado (sslmode=verify-full)
gcloud run deploy hackaton-api \
  --image=${REGION}-docker.pkg.dev/${PROJECT_ID}/hackaton/api:${TAG} \
  --region=${REGION} --ingress=internal-and-cloud-load-balancing \
  --vpc-egress=private-ranges-only --network=${VPC} --subnet=${SUBNET} \
  --set-env-vars="APP_ENV=production,AUTH_MODE=oidc,DB_SSLMODE=verify-full,TRUST_PROXY_HEADERS=true"

# 4. Exponer vía External HTTPS Load Balancer + Cloud Armor (path /api/*, /auth/* -> API; /* -> Frontend/GCS)
```

#### En AWS (referencia)
```bash
# 1. Autenticar y subir imágenes a Amazon ECR
aws ecr get-login-password --region ${REGION} | docker login --username AWS --password-stdin ${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com
docker tag hackaton-uc-api:prod ${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com/hackaton-api:${TAG}
docker push ${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com/hackaton-api:${TAG}

# 2. Ejecutar tarea aislada de migración en ECS Fargate (rol app_migrator) ANTES del rollout
aws ecs run-task --cluster ${CLUSTER} --task-definition hackaton-migrator --launch-type FARGATE \
  --network-configuration "awsvpcConfiguration={subnets=[${PRIV_SUBNETS}],securityGroups=[${SG_MIGRATOR}],assignPublicIp=DISABLED}"

# 3. Actualizar servicio ECS Fargate de API (subred privada -> RDS Proxy IAM + global-bundle.pem)
aws ecs update-service --cluster ${CLUSTER} --service hackaton-api --force-new-deployment

# 4. Frontend: sincronizar dist/ a S3 privado (OAC) detrás de CloudFront + Response Headers Policy + AWS WAF
#    (o actualizar servicio ECS Fargate con hackaton-uc-frontend:prod, readOnlyRootFilesystem=true, user=101)
```

> **Hito criptográfico común (previo al 15 de marzo de 2027):** emitir certificados de borde desde CAs **ECDSA P-384** o **RSA-3072+** (fuera de CAs P-256) y habilitar **TLS 1.3 con `X25519MLKEM768`** donde el borde de la nube lo soporte.

*(Ver el runbook completo con comandos detallados, políticas de cabeceras y soporte **OCI** en [docs/ARQUITECTURA_Y_COMPARATIVA.md](docs/ARQUITECTURA_Y_COMPARATIVA.md) y [docs/deploy-multicloud.md](docs/deploy-multicloud.md).)*

---

## Comparativa Ejecutiva con Otras Arquitecturas

| Criterio | **HACKATON_UC (Go + React Estático + PG 18 PQC)** | Full-Stack JS (Next.js + Node + Prisma) | BaaS Directo (Firebase / Supabase) | Monolito Clásico (Spring/.NET + SPA `localStorage`) | Microservicios + K8s + Mesh Día 1 |
|---|---|---|---|---|---|
| **Superficie de ataque runtime** | **Mínima** (Distroless + Nginx sin Node) | Alta (Node.js + `node_modules` en prod) | Media (depende de reglas RLS del proveedor) | Media-Alta (JVM/CLR + runtime web) | Muy Alta (decenas de pods/proxies) |
| **Aislamiento cadena de suministro** | **Muy Alto** (Verdaccio + `--ignore-scripts` + `--network=none`) | Bajo-Medio por defecto | Medio (SDKs externos en navegador) | Medio | Complejo de gobernar |
| **Seguridad de sesiones y API** | **Muy Alta** (BFF `HttpOnly`, CSRF, RFC 9457, Anti-BOLA/BOPLA) | Alta si se endurece a mano | Variable (tokens frecuentemente en browser) | Media (riesgo XSS si usa `localStorage`) | Alta pero costosa de mantener |
| **Portabilidad AWS / GCP / OCI** | **Excelente** (cero SDKs cloud en FE) | Buena (pero acopla SSR/edge a veces) | Baja (*vendor lock-in* fuerte) | Buena | Buena (requiere EKS/GKE/OKE) |
| **Rendimiento / Cold Start / Costo** | **Excelente** (bajo RAM, binario estático, bajo TCO) | Medio (RAM alta en Node SSR) | Bajo al inicio, impredecible a escala | Medio-Alto (memoria JVM) | Caro desde el día 1 |
| **Velocidad inicial del equipo** | Media-Alta (curva inicial compensada por `sqlc` + OpenAPI) | **Muy Alta** | **Muy Alta** | Media | Baja |

**Análisis profundo, trade-offs honestos y guía de decisión** en [docs/ARQUITECTURA_Y_COMPARATIVA.md](docs/ARQUITECTURA_Y_COMPARATIVA.md).

---

## Cómo Agregar el Modelo ER (Fase 2)

1. Crear migración en `db/migrations/00002_<dominio>.sql` (formato Goose, `uuidv7()` y RLS con `USING` + `WITH CHECK`).
2. Reconstruir y aplicar: `docker compose --profile migrate build migrator` y `.\scripts\dev.ps1 migrate`.
3. Agregar consultas parametrizadas Anti-BOLA en `db/queries/<entidad>.sql` y ejecutar `.\scripts\dev.ps1 sqlc`.
4. Actualizar [docs/openapi.yaml](docs/openapi.yaml), implementar handler Go (`DecodeStrictJSON` + `WriteProblem`) y tests negativos.
5. Regenerar cliente TypeScript offline y verificar UI: `.\frontend\scripts\dev.ps1 build-offline` y `.\frontend\scripts\dev.ps1 security-check`.

---

## Índice de Documentación

| Documento | Contenido |
|---|---|
| [docs/ARQUITECTURA_Y_COMPARATIVA.md](docs/ARQUITECTURA_Y_COMPARATIVA.md) | **Documento maestro:** arquitectura, despliegue Local / GCP / AWS / OCI y comparativa profunda con 4 arquitecturas de la industria. |
| [docs/GUIA_TRABAJO_LOCAL.md](docs/GUIA_TRABAJO_LOCAL.md) | Guía práctica para Windows, DBeaver / pgAdmin 4, roles y carga de scripts SQL. |
| [docs/GUIA_FORMA_DE_TRABAJO_FULLSTACK.md](docs/GUIA_FORMA_DE_TRABAJO_FULLSTACK.md) | Metodología diaria full-stack, los 3 pilares, flujo de 7 pasos y las 10 reglas de oro. |
| [docs/deploy-multicloud.md](docs/deploy-multicloud.md) | Matriz y checklist operativa de promoción a AWS, GCP y OCI. |
| [docs/openapi.yaml](docs/openapi.yaml) | Contrato oficial OpenAPI `3.1.0` para múltiples frontends (Web SPA, móvil, M2M). |
| [frontend/README.md](frontend/README.md) | Operación aislada del frontend (Verdaccio, `build-offline`, Trusted Types / CSP). |
