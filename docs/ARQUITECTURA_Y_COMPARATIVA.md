# Arquitectura Endurecida, Despliegue (Local / GCP / AWS) y Comparativa de Industria — HACKATON_UC

**Versión del documento:** 1.0 (diciembre de 2026)  
**Ámbito:** Full-Stack (`hackaton-uc-frontend` + `hackaton-uc-api` + `hackaton-uc-migrator` + PostgreSQL `18.7-trixie`)  
**Audiencia:** Arquitectos Cloud, Equipos de Desarrollo Backend/Frontend, AppSec / DevSecOps y Revisores Técnicos / Jurado.

---

## 1. Resumen Ejecutivo

**HACKATON_UC** es una arquitectura base **cloud-agnostic y de seguridad por diseño** construida bajo el estándar de ciberseguridad de **diciembre de 2026**. Resuelve tres problemas críticos que suelen quedar relegados en proyectos modernos y hackatones:

1. **Ataques de cadena de suministro en el Frontend:** elimina la instalación directa de paquetes desde `registry.npmjs.org` en la máquina del desarrollador, desactiva scripts de terceros (`ignore-scripts=true`), usa proxy privado (**Verdaccio**) y compila con **`--network=none`** hacia una imagen **`nginx-unprivileged` sin Node.js**.
2. **Vulnerabilidades de API y Datos (OWASP API Top 10 / RFC 9700 / RFC 10017):** implementa patrón **BFF** con cookies `HttpOnly` + CSRF, validación estricta JSON (Anti-BOPLA, `1 MiB`), filtrado obligatorio por `tenant_id` / `owner_id` (Anti-BOLA), errores estandarizados **RFC 9457**, binario **Go `1.27.5` Distroless** sin shell y **PostgreSQL `18.7-trixie`** con roles mínimos (`app_migrator` vs `app_runtime`), **TLS 1.3 Post-Cuántico (`X25519MLKEM768`)** y **Row Level Security (RLS)** preparado con `USING` + `WITH CHECK`.
3. **Acoplamiento a proveedor cloud (*vendor lock-in*):** el Frontend no incluye ningún SDK de nube ni URLs fijas; un único artefacto inmutable (`dist/` + imágenes de contenedores) corre hoy en **Windows 11 + Docker Compose** y se promueve sin reescritura a **GCP**, **AWS** y **OCI**.

---

## 2. Arquitectura y Fronteras de Confianza

```mermaid
flowchart TB
    subgraph Z0["Zona 0: Internet / Clientes Multi-Frontend (No Confiables)"]
        WEB["Web SPA (React 19.3.1 + Vite 8.4.4, Patrón BFF Cookie + CSRF)"]
        MOB["App Móvil / Clientes M2M (Bearer JWT / Hook DPoP RFC 9449)"]
        EXT["Consumidores Externos (Contrato OpenAPI 3.1)"]
    end

    subgraph Z1["Zona 1: Perímetro / Borde (Local: Nginx | GCP: Cloud Armor | AWS: WAF + CloudFront)"]
        EDGE["TLS 1.3 (CA P-384/RSA-3072+) · WAF · CSP + Trusted Types · Rate Limit Perimetral"]
        STATIC["Artefacto estático dist/ (sin Node.js, sin .map, /config.json no-store)"]
    end

    subgraph Z2["Zona 2: Red Privada de Aplicación (VPC / Subred Privada)"]
        IDP["IdP OIDC Externo (Keycloak >=26.8.3 / Identity Platform / Cognito) — JWKS HTTPS"]
        API["API Go 1.27.5 (Distroless nonroot UID 65532, read-only, CGO_ENABLED=0)"]
        MIG["Migrator Job (goose v3.30.2, one-shot, app_migrator)"]
    end

    subgraph Z3["Zona 3: Datos y Secretos (Subred Aislada sin IP Pública)"]
        PG["PostgreSQL 18.7-trixie (TLS 1.3 X25519MLKEM768 + SCRAM-SHA-256 + RLS)"]
        SEC["Secret Manager / Vault + IAM DB Auth (Efímero)"]
    end

    WEB --> EDGE
    MOB --> EDGE
    EXT --> EDGE
    EDGE -->|"Rutas UI /*"| STATIC
    EDGE -->|"/api/* y /auth/* (sin fallback HTML)"| API
    API -.->|"JWKS / Validación JWT"| IDP
    API -->|"app_runtime (DML mínimo, protocolo extendido)"| PG
    MIG -.->|"app_migrator (DDL aislado previo a rollout)"| PG
    SEC -.->|"Inyección fail-fast"| API
```

### Controles de Endurecimiento por Contenedor

| Contenedor | Imagen Base | Usuario (UID) | Root FS | Capabilities | Shell / Gestor de paquetes |
|---|---|---|---|---|---|
| `hackaton_uc_frontend` | `nginxinc/nginx-unprivileged:1.31.7-alpine3.24` | `101` | `read_only: true` + `tmpfs` (`uid=101,noexec,nosuid`) | `cap_drop: ALL` | Sin Node.js, sin `npm`/`pnpm`, sin `node_modules` |
| `hackaton_uc_api` | `gcr.io/distroless/static-debian13:nonroot` | `65532` | `read_only: true` + `tmpfs` (`/tmp`) | `cap_drop: ALL` | **Sin shell**, sin `apt`, sin utilidades |
| `migrator` | `gcr.io/distroless/static-debian13:nonroot` | `65532` | `read_only: true` | `cap_drop: ALL` | **Sin shell**, job *one-shot* separado |
| `hackaton_uc_postgres` | `postgres:18.7-trixie` | `postgres` | Volumen `/var/lib/postgresql` | `cap_drop: ALL` + mínimos init | TLS 1.3 obligatorio (`hostnossl reject`) |
| `hackaton_uc_verdaccio` | `verdaccio/verdaccio:6.11.5` | `verdaccio` | Volumen `verdaccio_storage` | `cap_drop: ALL` | Solo perfil `--profile registry` (build local) |

---

## 3. Despliegue Local Completo (Windows 11 / Linux / macOS)

### Requisitos
- **Únicamente Docker Desktop** (con WSL2 en Windows). No se requiere instalar Go, Node.js, `npm`, `pnpm`, `sqlc`, `goose`, `openssl` ni `make` en el host.

### Secuencia Completa desde Cero

```powershell
# 1. Crear archivo .env desde la plantilla (NUNCA commitear .env)
Copy-Item .env.example .env
# Reemplazar CHANGE_ME_* por contraseñas aleatorias largas (32+ chars alfanuméricos).

# 2. Backend: generar certificados CA/Servidor ECDSA P-384, levantar PG 18.7 + API Go y migrar
.\scripts\dev.ps1 up
.\scripts\dev.ps1 migrate
.\scripts\dev.ps1 migrate-status

# 3. Frontend aislado: proxy Verdaccio -> deps-fetch -> build-offline -> audit -> imagen estática
.\frontend\scripts\dev.ps1 registry-up
.\frontend\scripts\dev.ps1 deps-fetch        # Solo habla con Verdaccio, --ignore-scripts
.\frontend\scripts\dev.ps1 build-offline     # --network=none: openapi-ts, tsc, eslint, vitest, vite build
.\frontend\scripts\dev.ps1 audit-deps        # Verifica vite >=8.3.7, rolldown >=1.2.17 y 0 CVEs
.\frontend\scripts\dev.ps1 build-prod        # Empaqueta dist/ en nginx-unprivileged sin Node.js

# 4. Levantar stack completo
.\frontend\scripts\dev.ps1 up

# 5. Verificaciones automatizadas de seguridad
.\scripts\dev.ps1 security-check             # Backend (4/4: -race, TLS PQC, DDL denegado, BOPLA/413/CORS)
.\frontend\scripts\dev.ps1 security-check    # Frontend (5/5: SAST, deps, offline, imagen, HTTP headers/routing)
```

### Evidencia Real Verificada en este Repositorio
- **Go binary metadata (`go version -m`):** `go1.27.5`, `-trimpath=true`, `CGO_ENABLED=0`.
- **PostgreSQL TLS 1.3 PQC:** `Protocol version: TLSv1.3`, `Ciphersuite: TLS_AES_256_GCM_SHA384`, `Signature type: ecdsa_secp384r1_sha384`, `Verification: OK`, `Negotiated TLS1.3 group: X25519MLKEM768`.
- **Privilegios mínimos BD:** `app_runtime` recibe `permission denied` al intentar `CREATE TABLE` tanto en esquema `app` como en `public`.
- **Frontend supply chain:** `vite: 8.4.4`, `rolldown: 1.5.1`, `0` vulnerabilidades conocidas, `0` archivos `.map`, `0` binarios de Node/npm/pnpm en imagen final (`uid=101`).
- **Rutas y cabeceras HTTP en vivo:** `/healthz` (`200`), `/readyz` (`200`), `/config.json` (`200`, `no-store`), `/api/v1/me` anónimo (`401 application/problem+json`, sin fallback HTML), CSP estricta + Trusted Types (`Report-Only`).

*(Para conectar DBeaver o pgAdmin 4, revisar [GUIA_TRABAJO_LOCAL.md](GUIA_TRABAJO_LOCAL.md).)*

---

## 4. Blueprint de Despliegue en Google Cloud Platform (GCP)

### Arquitectura de Referencia GCP

```mermaid
flowchart LR
    U["Usuarios / Apps"] --> LB["External HTTPS LB + Cloud Armor (WAF) + Cert Manager (P-384/RSA-3072+)"]
    LB -->|"/* (UI)"| FE["Cloud Storage + Cloud CDN (o Cloud Run nginx UID 101)"]
    LB -->|"/api/* y /auth/*"| CR["Cloud Run: hackaton-api (Direct VPC Egress)"]
    CR -->|"Private Service Connect / IAM Auth"| SQL["Cloud SQL PostgreSQL 18 (IP Privada, sslmode=verify-full)"]
    JOB["Cloud Run Job: hackaton-migrator"] -.->|"app_migrator (DDL)"| SQL
    SM["Secret Manager"] -.-> CR
    IDP["Identity Platform / Keycloak >=26.8.3"] -.-> CR
    AR["Artifact Registry (Docker)"] -.-> CR
    AR -.-> JOB
```

### Pasos de Despliegue en GCP

1. **Red y Seguridad Base:**
   - Crear VPC dedicada (`hackaton-vpc`) con subred privada para Direct VPC Egress y Private Service Connect / Private Services Access hacia Cloud SQL.
   - Habilitar APIs: `run.googleapis.com`, `sqladmin.googleapis.com`, `secretmanager.googleapis.com`, `artifactregistry.googleapis.com`, `compute.googleapis.com`, `certificatemanager.googleapis.com`.
2. **Registro de Imágenes y Cadena de Suministro:**
   - Crear repositorio Docker en **Artifact Registry** con escaneo de vulnerabilidades activado.
   - Desplegar un **proxy npm privado con cuarentena de 48h–7d** (Sonatype Nexus, JFrog Artifactory o Verdaccio endurecido en VPC privada) y apuntar `NPM_REGISTRY_URL` en CI hacia él.
   - Subir imágenes inmutables (`api`, `migrator`, `frontend`) fijando las bases por `@sha256:...`.
3. **Base de Datos (Cloud SQL PostgreSQL 18):**
   - Aprovisionar **sin IP pública** (solo IP privada), `SSL mode = ENCRYPTED_ONLY` (`verify-full`), flags `password_encryption=scram-sha-256`, `log_connections=on`, `log_disconnections=on`, y backups automáticos con PITR.
   - Crear roles `app_migrator` (DDL en esquema `app`) y `app_runtime` (DML mínimo o usuario IAM `--auto-iam-authn`).
   - Guardar credenciales/config en **Secret Manager** con rotación programada.
4. **Migraciones Aisladas (Previas al Rollout):**
   - Desplegar `hackaton-migrator` como **Cloud Run Job** con VPC Egress privado y ejecutarlo en CI/CD **antes** de actualizar el servicio API:
     ```bash
     gcloud run jobs create hackaton-migrator \
       --image="${REGION}-docker.pkg.dev/${PROJECT_ID}/hackaton/migrator:${TAG}" \
       --region="${REGION}" \
       --network=hackaton-vpc --subnet=app-subnet --vpc-egress=private-ranges-only \
       --set-secrets="DB_MIGRATOR_PASSWORD=hackaton-migrator-pass:latest" \
       --set-env-vars="APP_ENV=production,DB_HOST=${SQL_PRIVATE_IP},POSTGRES_DB=hackaton_uc,DB_SSLMODE=verify-full"
     gcloud run jobs execute hackaton-migrator --region="${REGION}" --wait
     ```
5. **Backend API (Cloud Run):**
   - Desplegar con `--ingress=internal-and-cloud-load-balancing` (nunca expuesto directo a internet saltándose Cloud Armor).
   - Configurar `APP_ENV=production`, `AUTH_MODE=oidc`, `OIDC_ISSUER_URL`, `OIDC_AUDIENCE`, `OIDC_JWKS_URL` (HTTPS), `ALLOWED_ORIGINS`, `TRUST_PROXY_HEADERS=true`, `DB_SSLMODE=verify-full` y `DB_AUTH_PROVIDER=gcp_cloudsql_iam` (o Secret Manager).
   - *(Para `gcp_cloudsql_iam`, cablear `cloud.google.com/go/cloudsqlconn` en `internal/config/config.go`.)*
6. **Frontend Estático (Cloud Storage + Cloud CDN o Cloud Run):**
   - **Opción A (menor costo / máxima escala):** subir `dist/` a un bucket Cloud Storage detrás del External HTTPS LB + Cloud CDN; mantener `/config.json` y `/index.html` con `Cache-Control: no-store` y `/assets/*` con `immutable`.
   - **Opción B (paridad exacta con local):** desplegar `hackaton-uc-frontend:prod` en Cloud Run (UID `101`, `read-only`).
7. **Perímetro (External HTTPS LB + Cloud Armor + Certificados):**
   - Configurar **URL Map** con path rules estrictas: `/api/*`, `/auth/*`, `/healthz`, `/readyz` → Serverless NEG de `hackaton-api`; `/*` → backend bucket/NEG del frontend.
   - Adjuntar política **Cloud Armor** (OWASP CRS, rate limit distribuido, bot/geo controls).
   - Emitir certificado TLS mediante **Google Certificate Manager** con CA **ECDSA P-384** o **RSA-3072+**, activar `HSTS` y promover Trusted Types de `Report-Only` a *enforce*.

---

## 5. Blueprint de Despliegue en Amazon Web Services (AWS)

### Arquitectura de Referencia AWS

```mermaid
flowchart LR
    U["Usuarios / Apps"] --> CF["CloudFront + AWS WAF + ACM (P-384/RSA-3072+)"]
    CF -->|"/* (OAC + Response Headers Policy)"| S3["S3 Privado: dist/ (o ECS Fargate Nginx UID 101)"]
    CF -->|"/api/* y /auth/* (sin fallback HTML)"| ALB["ALB / API Gateway (VPC Privada)"]
    ALB --> ECS["ECS Fargate: hackaton-api (Subred Privada, readonlyRootFS)"]
    ECS -->|"IAM Auth + global-bundle.pem"| PROXY["RDS Proxy -> RDS PostgreSQL 18 (Subred Aislada)"]
    TASK["ECS One-Off Task: hackaton-migrator"] -.->|"app_migrator (DDL)"| PROXY
    SM["AWS Secrets Manager"] -.-> ECS
    CA["AWS CodeArtifact (cuarentena 48h-7d)"] -.->|"Build CI"| S3
    ECR["Amazon ECR (inmutable)"] -.-> ECS
```

### Pasos de Despliegue en AWS

1. **Red y Seguridad Base (VPC):**
   - Crear VPC con subredes **públicas** (solo ALB/NAT si aplica), **privadas de aplicación** (ECS Fargate) y **aisladas de datos** (RDS PG 18, sin ruta a internet).
   - Security Groups estrictos: `sg-api` solo acepta tráfico desde `sg-alb` en puerto `8080`; `sg-rds` solo acepta `5432` desde `sg-rds-proxy` / `sg-api` / `sg-migrator`.
   - Agregar VPC Endpoints (`ecr.api`, `ecr.dkr`, `s3`, `secretsmanager`, `logs`) para reducir egress público y costos NAT.
2. **Registro de Imágenes y Proxy npm con Cuarentena:**
   - Repositorios **Amazon ECR** (`hackaton-api`, `hackaton-migrator`, `hackaton-frontend`) con `imageTagMutability: IMMUTABLE` y *Enhanced Scanning* activado.
   - Crear dominio y repositorio en **AWS CodeArtifact** con upstream `npmjs` y política de cuarentena/aprobación de **48h a 7 días**; apuntar `NPM_REGISTRY_URL` en CI hacia CodeArtifact.
3. **Base de Datos (RDS PostgreSQL 18 + RDS Proxy):**
   - Aprovisionar **RDS PostgreSQL 18** con `PubliclyAccessible=false`, cifrado KMS, `rds.force_ssl=1`, `password_encryption=scram-sha-256`, IAM Database Authentication habilitado y backups Multi-AZ.
   - Usar **RDS Proxy** con TLS obligatorio (`verify-full` + bundle oficial `global-bundle.pem`) y rotación de credenciales en **AWS Secrets Manager**.
4. **Migraciones Aisladas (ECS One-Off Task):**
   - Definir `task-definition` `hackaton-migrator` (`readonlyRootFilesystem: true`, `user: "65532:65532"`, `drop: ["ALL"]`) y ejecutarla en CI/CD **antes** del despliegue de la API:
     ```bash
     aws ecs run-task \
       --cluster hackaton-prod \
       --task-definition hackaton-migrator \
       --launch-type FARGATE \
       --network-configuration "awsvpcConfiguration={subnets=[${PRIV_SUBNET_A},${PRIV_SUBNET_B}],securityGroups=[${SG_MIGRATOR}],assignPublicIp=DISABLED}"
     ```
5. **Backend API (ECS Fargate):**
   - Task Definition con `readonlyRootFilesystem: true`, `user: "65532:65532"`, `linuxParameters.capabilities.drop: ["ALL"]`, logs hacia CloudWatch con retención definida.
   - Inyectar secretos desde **AWS Secrets Manager** (`valueFrom`), `APP_ENV=production`, `AUTH_MODE=oidc` (Cognito o Keycloak `>=26.8.3`), `DB_SSLMODE=verify-full`, `DB_SSLROOTCERT=/certs/global-bundle.pem`, `DB_AUTH_PROVIDER=aws_rds_iam` *(cablear `aws-sdk-go-v2/feature/rds/auth` en `internal/config/config.go`)*.
6. **Frontend Estático (S3 Privado + CloudFront + AWS WAF):**
   - Bucket S3 con **Block Public Access ON** y acceso exclusivamente mediante **CloudFront Origin Access Control (OAC)**.
   - Subir `dist/`:
     ```bash
     aws s3 sync ./frontend/dist/assets s3://${BUCKET}/assets --cache-control "public,max-age=31536000,immutable"
     aws s3 cp ./frontend/dist/index.html s3://${BUCKET}/index.html --cache-control "no-store"
     aws s3 cp ./frontend/dist/config.json s3://${BUCKET}/config.json --cache-control "no-store"
     ```
   - Crear **CloudFront Response Headers Policy** replicando exactamente `frontend/nginx/security-headers.conf` más `Strict-Transport-Security: max-age=63072000; includeSubDomains; preload`.
   - Configurar **Behaviors** separados: `/api/*`, `/auth/*`, `/healthz`, `/readyz` → origen ALB / API Gateway (**sin** mapear `403/404` hacia `/index.html`); `/*` → S3.
   - Adjuntar **AWS WAF** (AWS Managed Rules Core + KnownBadInputs + Rate-based rule) y certificado **ACM / Private CA** con clave **ECDSA P-384** o **RSA-3072+**.

### Portabilidad Adicional a OCI (Oracle Cloud Infrastructure)
- **Frontend:** OCI Object Storage + Flexible LB + OCI WAF (o Container Instances / OKE).
- **Imágenes y npm:** OCIR (inmutable + scan) + proxy npm propio (Verdaccio / Nexus / Artifactory) en VCN privada.
- **Backend y BD:** Container Instances / OKE + PostgreSQL 18 privado (`sslmode=verify-full`, `SCRAM-SHA-256`) + **OCI Vault**.

---

## 6. Comparativa Profunda con Otras Arquitecturas de la Industria

Comparamos nuestra arquitectura contra las **4 alternativas más comunes** hoy en producción y hackatones:

- **A (Nuestra — HACKATON_UC):** React `19.3.1` Estático (`nginx-unprivileged`, cadena aislada Verdaccio + `--network=none`) + Go `1.27.5` Distroless + PG `18.7` TLS 1.3 PQC (`sqlc`/`goose`).
- **B (Full-Stack JS/TS Monolítico):** Next.js App Router / Remix con Node.js en producción + ORM (Prisma / Drizzle).
- **C (BaaS / Serverless Directo):** SPA hablando directo desde el navegador con SDKs de Firebase / Supabase / Amplify.
- **D (Monolito Corporativo Clásico):** Spring Boot / .NET / Django + SPA guardando JWT en `localStorage`.
- **E (Microservicios + K8s + Mesh Día 1):** Múltiples servicios + Istio/Linkerd + EKS/GKE/OKE desde el arranque.

### Matriz de Evaluación (10 Dimensiones)

| Dimensión | **A. HACKATON_UC (Dic 2026)** | B. Next.js + Node + ORM | C. BaaS Directo (Firebase/Supabase) | D. Monolito Clásico + `localStorage` | E. Microservicios + K8s Día 1 |
|---|---|---|---|---|---|
| **1. Superficie de ataque en runtime** | **10/10** — Distroless + Nginx sin shell ni Node | 5/10 — Node.js + `node_modules` en prod | 6/10 — Delega en proveedor; SDK en cliente | 6/10 — JVM/CLR pesado, más CVEs de OS | 4/10 — Alta complejidad operativa y de red |
| **2. Seguridad cadena de suministro** | **10/10** — Verdaccio + `ignore-scripts` + `--network=none` + `sqlc` | 4/10 — cientos de transitivas JS en build y prod | 5/10 — SDKs externos en bundle | 7/10 — Ecosistema Maven/NuGet maduro | 6/10 — Difícil auditar N pipelines distintos |
| **3. Seguridad de sesión / OWASP API** | **9.5/10** — BFF `HttpOnly` + CSRF + RFC 9457 + Anti-BOLA/BOPLA | 7/10 — Depende de disciplina del equipo | 6/10 — Fácil fallar en reglas RLS/Storage | 5/10 — JWT en `localStorage` vulnerable a XSS | 8/10 — Buena si mTLS + gateway bien configurados |
| **4. Criptografía & PQC (pre-2027)** | **10/10** — Go 1.27 + PG 18 TLS 1.3 `X25519MLKEM768` + P-384 | 6/10 — Depende de versión Node/OpenSSL host | 7/10 — Depende del roadmap del proveedor | 7/10 — Depende de versión JDK/OpenSSL | 8/10 — Configurado en mesh |
| **5. Portabilidad AWS / GCP / OCI** | **10/10** — Cero SDKs cloud en FE; artefacto único | 6/10 — SSR/Edge suele acoplarse a Vercel/AWS | 2/10 — *Vendor lock-in* severo | 8/10 — Contenedores portables | 8/10 — Portable pero costoso de migrar |
| **6. Rendimiento, RAM y Cold Start** | **9.5/10** — ~15–30 MB RAM API Go, cold start ms | 6/10 — Alto consumo RAM en Node SSR | 8/10 — Serverless rápido (con cold starts) | 6/10 — Mayor RAM y arranque JVM | 5/10 — Overhead de sidecars y red |
| **7. Costo Cloud (TCO inicial/medio)** | **9/10** — Muy bajo (Cloud Run/Fargate + S3/GCS) | 7/10 — Mayor cómputo SSR que estático | 8/10 — Barato al inicio, caro al escalar | 7/10 — Más RAM por réplica | 2/10 — Plano de control + NAT + nodos caros |
| **8. Seguridad SQL y mantenibilidad** | **9.5/10** — `sqlc` tipado, protocolo extendido, `goose` | 7/10 — ORMs pueden emitir SQL ineficiente | 6/10 — Lógica de negocio dispersa en cliente/DB | 7/10 — ORM mágico propenso a N+1 / Mass Assignment | 7/10 — Datos distribuidos complican consistencia |
| **9. Velocidad de prototipado Día 1** | 7/10 — Setup inicial más riguroso (ya resuelto en Fase 1) | **9.5/10** — Muy rápido en equipos JS | **10/10** — MVP en horas | 7/10 — Productivo para equipos enterprise | 3/10 — Semanas de infraestructura antes de negocio |
| **10. Curva de aprendizaje del equipo** | 7/10 — Exige entender Docker + Go + SQL + BFF | **9/10** — Un solo lenguaje (TS) | **9/10** — Abstracción alta | 8/10 — Estándar conocido | 3/10 — Requiere SRE dedicados |

### Trade-offs Honestos (Lo Bueno y lo que Cuesta)

**Dónde gana claramente HACKATON_UC:**
- **Resistencia real ante incidentes de seguridad:** incluso si una librería npm intentara robar credenciales o un atacante explotara una ruta HTTP, no tiene shell, no tiene credenciales cloud en build, no tiene `CREATE TABLE` en la BD y no puede robar tokens de `localStorage`.
- **Costo y escalabilidad predecibles:** un binario Go estático y assets servidos por CDN/Nginx escalan a miles de peticiones por segundo con una fracción de la memoria de Node.js o JVM.
- **Soberanía multi-cloud:** puedes negociar costos o cumplir normativas de residencia de datos moviéndote entre AWS, GCP y OCI sin reescribir el código del producto.

**Trade-offs reales que aceptas conscientemente:**
- **Sin SSR nativo:** al ser SPA estática (no Next.js SSR), para sitios públicos que dependan 100% de SEO dinámico de miles de páginas indexables convendría añadir prerender o un front público separado. Para portales autenticados, apps SaaS, dashboards, salud, banca o APIs multi-cliente, el modelo estático + BFF es superior.
- **Dos lenguajes (Go + TypeScript):** el equipo debe manejar ambos (mitigado al máximo por `docs/openapi.yaml` + `openapi-typescript` + `sqlc`).
- **Mayor fricción para agregar dependencias:** cada paquete nuevo pasa por Verdaccio/CodeArtifact, `package.json` exacto y auditoría (excelente en producción y sectores regulados; ligeramente más lento que `npx` en un prototipo desechable).

### Guía Rápida de Decisión: ¿Cuándo Elegir Cada Arquitectura?

| Si tu prioridad es... | Elige |
|---|---|
| **Seguridad alta (datos sensibles, sector regulado, salud/finanzas), portabilidad AWS/GCP/OCI, bajo costo operativo y múltiples frontends (Web/Mobile/M2M)** | **A. HACKATON_UC (esta arquitectura)** |
| Un sitio de marketing/e-commerce con SEO dinámico intensivo y un solo equipo 100% TypeScript | B. Next.js SSR (añadiendo nuestras prácticas de cadena de suministro) |
| Validar una idea desechable en 48 horas con 1 persona sin requisitos regulatorios ni multi-cloud | C. BaaS directo (Firebase / Supabase) |
| Organización grande que ya tiene plataforma estándar Java/.NET y equipos consolidados en ella | D. Monolito corporativo (migrando tokens de `localStorage` a **BFF** + PG endurecido) |
| Empresa con 10+ equipos autónomos, tráfico masivo independiente y equipo SRE dedicado | E. Microservicios + Kubernetes (cuando el monolito modular ya no alcance) |

---

## 7. Hoja de Ruta Criptográfica y Próximos Pasos (Pre–15 de marzo de 2027)

- [ ] **Antes del 15 de marzo de 2027:** emitir todos los certificados de borde TLS (CloudFront/ACM, Google Certificate Manager, OCI Certificates) desde CAs **ECDSA P-384** o **RSA-3072+** (migrando fuera de CAs **P-256**).
- [ ] **TLS 1.3 Post-Cuántico:** habilitar negociación **`X25519MLKEM768`** en bordes, proxies y clientes que lo soporten (ya activo y verificado en local entre OpenSSL 3.5+ / Go 1.27.5 y PostgreSQL 18.7-trixie).
- [ ] **Trusted Types:** validar cero violaciones en `Content-Security-Policy-Report-Only` y promover `require-trusted-types-for 'script'; trusted-types app-default` a *enforce* en `Content-Security-Policy`.
- [ ] **Cadena CI/CD:** fijar todas las GitHub Actions en `.github/workflows/ci.yml` y `frontend-ci.yml` por SHA completo de 40 caracteres, generar SBOM CycloneDX y activar firma **Cosign**.
- [ ] **Fase 2 de producto:** definir modelo Entidad-Relación en `db/migrations/00002_*.sql` con RLS (`USING` + `WITH CHECK`), queries `sqlc` Anti-BOLA, actualización de `docs/openapi.yaml` y vistas React.
