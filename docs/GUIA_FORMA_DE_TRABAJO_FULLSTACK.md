# Guía de Forma de Trabajo Full-Stack Endurecida — HACKATON_UC

**Proyecto:** `hackaton-uc-api` + `hackaton-uc-frontend`  
**Estándar:** Ciberseguridad AppSec / DevSecOps (diciembre 2026)  
**Propósito:** Explicar de forma clara y práctica **por qué** trabajamos así, **cómo** interactúan todas las piezas que ya viste funcionando en `http://127.0.0.1:3001`, y **cuál es la rutina exacta** para desarrollar nuevas funcionalidades en tu PC sin comprometer seguridad ni portabilidad hacia **AWS, GCP u OCI**.

> **Nota de seguridad:** Este documento no incluye contraseñas reales. Todos los secretos locales permanecen únicamente en `.env` (ignorado por Git).

---

## 1. El Cambio de Mentalidad: Tradicional vs Endurecido (Dic 2026)

| Aspecto | Forma tradicional (riesgosa) | Nuestra forma de trabajo endurecida | ¿Por qué importa? |
|---|---|---|---|
| **Instalación de paquetes JS** | `npm install` o `npx` directo en tu PC con acceso a tus llaves `~/.ssh`, `~/.aws`, `~/.config/gcloud`, `~/.oci` y scripts `postinstall` activos. | **Cero `npm`/`pnpm`/`npx` en el host.** Todo corre en Docker desechable, vía proxy privado **Verdaccio**, con `ignore-scripts=true` y lockfile inmutable (`pnpm-lock.yaml`). | Evita ataques de cadena de suministro donde un paquete comprometido ejecuta código malicioso en tu PC o roba credenciales de nube. |
| **Compilación Frontend** | `vite build` con acceso abierto a internet. | **`build-offline` con `--network=none`**, `sourcemap: false` y `openapi-typescript` local. | Garantiza reproducibilidad total: durante la compilación no puede exfiltrar datos ni descargar código oculto. |
| **Servidor Frontend** | Contenedor Node.js corriendo `vite preview` o `serve` con `node_modules` adentro. | **`nginxinc/nginx-unprivileged:1.31.7-alpine3.24`** (UID `101`, `read_only: true`, **sin Node.js**, **sin `npm`/`pnpm`**, **sin `node_modules`**). | Reduce drásticamente la superficie de ataque y CVEs; el mismo artefacto `dist/` funciona en S3/CDN, Cloud Storage o contenedores. |
| **Sesiones y tokens Web** | JWT guardado en `localStorage` o `sessionStorage`. | **Patrón BFF (RFC 9700 / RFC 10017):** cookies `HttpOnly`, `Secure`, `SameSite=Lax` + protección CSRF (`Sec-Fetch-Site` / `X-CSRF-Token`). | Si ocurriera un XSS, JavaScript no puede leer ni robar el token de sesión desde Web Storage. |
| **Integración Frontend ↔ Backend** | Tipos escritos a mano, URLs fijas (`https://mi-api.aws...`) y errores genéricos. | **Contract-First (`docs/openapi.yaml`)**, rutas relativas (`/api/v1/*`, `/auth/*`), configuración runtime externa (`/config.json`) y errores **RFC 9457 (`application/problem+json`)**. | Cero drift de tipos, un único `dist/` portable a AWS/GCP/OCI sin recompilar, y errores sin fugas de stack traces ni tablas SQL. |
| **Backend API** | Binario dinámico con shell, usuario `root`, ORM mágico y sin límites HTTP. | **Go `1.27.5` estático (`CGO_ENABLED=0`) en `distroless:nonroot` (UID `65532`)**, timeouts anti-Slowloris, JSON estricto (1 MiB, `DisallowUnknownFields`) y `sqlc` sobre `pgx/v5` (protocolo extendido). | Sin shell para post-explotación, inmune a BOPLA/Mass Assignment, Slowloris e inyección SQL clásica. |
| **Base de Datos** | Usuario `postgres` sin TLS ni separación de permisos. | **PostgreSQL `18.7-trixie`**, **TLS 1.3 PQC (`X25519MLKEM768:secp384r1`) + `scram-sha-256`**, `app_migrator` (DDL) separado de `app_runtime` (solo DML) y helpers RLS (`USING` + `WITH CHECK`). | Si la API fuera comprometida, ni siquiera puede ejecutar `CREATE TABLE`, `DROP` o acceder al esquema `public`. |
| **Portabilidad Cloud** | SDKs de AWS/GCP/OCI mezclados dentro del código React. | **Cero SDKs cloud en el navegador**; toda integración de nube vive detrás del Backend Go / BFF y variables de entorno. | Puedes mover el proyecto entre AWS, GCP y OCI cambiando infraestructura y `.env`, no el código frontend. |

---

## 2. Anatomía Real de lo que Viste en tu Pantalla (`http://127.0.0.1:3001`)

Cuando abriste **`http://127.0.0.1:3001`**, ocurrieron exactamente estos pasos seguros en cadena:

1. **`GET /`** → `hackaton_uc_frontend` (Nginx UID `101`, `read_only: true`) entrega `index.html` y assets con hash desde `dist/` con:
   - `Content-Security-Policy` estricta (cero `'unsafe-inline'`, cero `'unsafe-eval'`, `frame-ancestors 'none'`).
   - `Content-Security-Policy-Report-Only` activando **Trusted Types** (`require-trusted-types-for 'script'; trusted-types app-default`).
   - `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Cache-Control: no-store`.
2. **`GET /config.json`** → la app React carga en tiempo de ejecución su configuración pública (`environment: local`, `authMode: bff`, rutas relativas `/api/v1` y `/auth`). **No hay secretos ni URLs fijas dentro del JS compilado.**
3. **`GET /healthz` y `GET /readyz` → `OK`** → Nginx reenvía la petición al contenedor Go `api:8080` dentro de la red privada `hackaton_uc_backend_net`. Go ejecuta `PingDB` vía `sqlc` + `pgxpool` contra `postgres:5432` sobre **TLS 1.3 `X25519MLKEM768` (`sslmode=verify-full`)**.
4. **`GET /api/v1/me` → `HTTP 401 — Unauthorized`** → **Este es exactamente el resultado correcto.**
   - Nginx **no** devolvió `index.html` (no hubo fallback SPA falso).
   - El middleware de autenticación en Go rechazó la petición anónima con **RFC 9457 (`application/problem+json`)** e incluyó un `request_id` único para rastrearlo en logs JSON redactados (sin contraseñas, tokens ni PII).

---

## 3. Los 3 Pilares de esta Forma de Trabajo

### Pilar 1: Aislamiento de Cadena de Suministro (Frontend)
En vez de instalar paquetes directamente en tu PC, el frontend sigue **dos fases estrictamente separadas**:

1. **Fase 1 — Descarga controlada (`registry-up` + `deps-fetch`):**
   - Verdaccio (`verdaccio/verdaccio:6.11.5`) actúa como proxy/caché local en `http://verdaccio:4873/`.
   - Un contenedor desechable `node:26.15.1-alpine` (sin montar `~/.aws`, `~/.config/gcloud`, `~/.oci`, `~/.ssh` ni `.env`) ejecuta `pnpm@12.30.1 install --ignore-scripts --registry="$NPM_REGISTRY_URL"`.
   - En producción/CI, `NPM_REGISTRY_URL` se cambia a **AWS CodeArtifact**, **Sonatype Nexus** o **JFrog Artifactory** con una **cuarentena mínima de 48 horas a 7 días**.
2. **Fase 2 — Compilación sin red (`build-offline`):**
   - Un contenedor con **`--network=none`** ejecuta:
     `openapi-typescript` → `tsc --noEmit` → `eslint .` → `vitest run` → `vite build` (sin `.map`).
3. **Empaquetado limpio (`build-prod`):**
   - Copia exclusivamente `dist/` y la configuración de Nginx dentro de `nginxinc/nginx-unprivileged:1.31.7-alpine3.24` (`target: runtime-local` en Compose; `target: runtime` en CI con BuildKit `RUN --network=none`).

**¿Cómo agregar o actualizar una dependencia JS de forma segura?**
1. Evalúa si realmente la necesitas (menos dependencias = menor superficie de ataque).
2. Fija la versión **exacta** en `frontend/package.json` (sin `^` ni `~`; nunca URLs `git+` ni `http://`).
3. Levanta Verdaccio: `.\frontend\scripts\dev.ps1 registry-up`.
4. Actualiza el lockfile dentro del contenedor aislado (sin tocar el host).
5. Ejecuta `.\frontend\scripts\dev.ps1 audit-deps` (valida `vite >= 8.3.7`, `rolldown >= 1.2.17` y cero vulnerabilidades) + `build-offline` + `build-prod` + `security-check`.

---

### Pilar 2: Contrato Único `docs/openapi.yaml` (Contract-First)
`docs/openapi.yaml` (OpenAPI `3.1.0`) es la **fuente de verdad** entre el Backend Go y cualquier Frontend futuro (Web SPA, móvil Flutter, clientes externos M2M):
- El backend implementa los endpoints exactamente bajo `/api/v1/` con DTOs explícitos y errores RFC 9457.
- El frontend ejecuta `openapi-typescript /docs/openapi.yaml -o src/api/schema.d.ts` **offline** y tipa `src/api/client.ts` contra esos tipos.
- Si cambias un campo en `openapi.yaml` y no lo actualizas en React, **`tsc --noEmit` detiene el build antes de llegar a producción**.

---

### Pilar 3: Backend Go + PostgreSQL Endurecido
- **Separación de roles:** `app_migrator` solo corre migraciones DDL (`goose v3` en `tools/migrator`, binario separado). `app_runtime` solo hace `SELECT/INSERT/UPDATE/DELETE` en esquema `app`. El superusuario `postgres` está bloqueado por TCP.
- **Anti-BOLA y RLS:** toda consulta `sqlc` en recursos privados filtra obligatoriamente por `tenant_id` / `owner_id` obtenidos del contexto autenticado (jamás solo del `id` en la URL). Toda política RLS `UPDATE` exige `USING (...)` **y** `WITH CHECK (...)`.
- **Anti-BOPLA / Mass Assignment:** `httpx.DecodeStrictJSON` impone `MaxBytesReader(1 MiB)`, `DisallowUnknownFields()` y exactamente un objeto JSON por petición.
- **Anti-XSS / Anti-CSRF:** ESLint prohíbe `dangerouslySetInnerHTML`, `innerHTML`, `eval`, `new Function`, `localStorage`/`sessionStorage`/`indexedDB` y SDKs cloud (`@aws-sdk/*`, `@google-cloud/*`, `oci-*`, `@azure/*`).

---

## 4. Flujo Completo para Construir una Nueva Funcionalidad (7 Pasos)

Cada vez que agregues un módulo de negocio (por ejemplo, usuarios, agendas, reservas, etc.), repite siempre este ciclo:

1. **Base de datos (`goose`):** crea `db/migrations/00002_<modulo>.sql` con `-- +goose Up` / `-- +goose Down`, `uuidv7()` y políticas **RLS (`USING` + `WITH CHECK`)**.
   - Reconstruye y aplica:
     ```powershell
     docker compose --profile migrate build migrator
     .\scripts\dev.ps1 migrate
     ```
2. **Consultas tipadas (`sqlc`):** agrega queries parametrizadas en `db/queries/<modulo>.sql` filtrando siempre por `tenant_id` / `owner_id`.
   - Regenera código Go:
     ```powershell
     .\scripts\dev.ps1 sqlc
     ```
3. **Contrato (`docs/openapi.yaml`):** documenta rutas, DTOs de entrada/salida, paginación cursor/limit y códigos RFC 9457.
4. **Handler Go (`internal/api/`):** decodifica con `httpx.DecodeStrictJSON`, usa `auth.RequireTenantScope(r.Context())` y responde errores con `httpx.WriteProblem`.
5. **Pruebas negativas Backend (`internal/api/security_test.go`):** verifica Anti-BOLA (`404`), Anti-BOPLA (`400`), `>1 MiB` (`413`) y CORS; ejecuta `.\scripts\dev.ps1 security-check`.
6. **Frontend React (`frontend/src/`):** agrega funciones en `src/api/client.ts` (rutas relativas `/api/v1/...`) y vistas sin Web Storage ni `dangerouslySetInnerHTML`.
7. **Build offline y auditoría Frontend:**
   ```powershell
   .\frontend\scripts\dev.ps1 build-offline
   .\frontend\scripts\dev.ps1 build-prod
   .\frontend\scripts\dev.ps1 up
   .\frontend\scripts\dev.ps1 security-check
   ```

---

## 5. Tabla Maestra de Comandos Diarios y Puertos Locales

### Mapa de puertos en tu PC (solo `127.0.0.1`)
| Servicio | URL / Puerto en tu PC | Puerto interno Docker | Nota |
|---|---|---|---|
| **Frontend (Nginx no-root)** | `http://127.0.0.1:3001` | `8080` | `FRONTEND_HOST_PORT=3001` (3000 ocupado por otro proyecto) |
| **Backend Go API** | `http://127.0.0.1:8081` | `8080` | `API_HOST_PORT=8081` (8080 ocupado por Next.js local) |
| **PostgreSQL 18.7-trixie** | `127.0.0.1:5433` | `5432` | `DB_HOST_PORT=5433` (5432 ocupado por otro proyecto) |
| **Verdaccio (proxy npm)** | `http://127.0.0.1:4873` | `4873` | Solo se enciende con `registry-up` cuando instalas/auditas |

### Comandos desde `C:\Users\eduar\Documents\GitHub\HACKATON_UC`
| Objetivo | Comando PowerShell |
|---|---|
| Levantar stack completo (PG + API + Frontend) | `.\frontend\scripts\dev.ps1 up` |
| Apagar stack (conserva datos y caché) | `.\frontend\scripts\dev.ps1 down` |
| Levantar / detener Verdaccio local | `.\frontend\scripts\dev.ps1 registry-up` / `registry-down` |
| Descargar dependencias vía Verdaccio (`--ignore-scripts`) | `.\frontend\scripts\dev.ps1 deps-fetch` |
| Compilar Frontend offline (`--network=none`) | `.\frontend\scripts\dev.ps1 build-offline` |
| Auditar árbol `vite`/`rolldown` + vulnerabilidades | `.\frontend\scripts\dev.ps1 audit-deps` |
| Reconstruir imagen estática del Frontend | `.\frontend\scripts\dev.ps1 build-prod` |
| **Auditoría completa Frontend (5/5)** | `.\frontend\scripts\dev.ps1 security-check` |
| Reconstruir API y PG / aplicar migraciones | `.\scripts\dev.ps1 up` · `.\scripts\dev.ps1 migrate` |
| Regenerar código Go `sqlc` | `.\scripts\dev.ps1 sqlc` |
| **Auditoría completa Backend + DB TLS PQC (4/4)** | `.\scripts\dev.ps1 security-check` |
| Ver estado de contenedores | `docker ps --filter "name=hackaton_uc"` |
| Ver logs en vivo | `docker logs -f hackaton_uc_frontend` / `hackaton_uc_api` / `hackaton_uc_postgres` |

---

## 6. Las 10 Reglas de Oro

1. **SÍ** usa Docker Desktop + `.\scripts\dev.ps1` y `.\frontend\scripts\dev.ps1` para todo.
2. **NUNCA** ejecutes `npm install`, `pnpm install` ni `npx` directamente en Windows.
3. **NUNCA** uses `vite --host` ni `0.0.0.0` (mitiga `CVE-2026-140097`).
4. **NUNCA** montes `~/.aws`, `~/.config/gcloud`, `~/.oci`, `~/.ssh` ni `.env` en contenedores de build.
5. **NUNCA** guardes tokens ni PII en `localStorage`, `sessionStorage` ni `IndexedDB`.
6. **NUNCA** instales SDKs de AWS, GCP, OCI o Azure dentro de `frontend/package.json`.
7. **SÍ** fija versiones exactas (sin `^` ni `~`) y pasa dependencias nuevas por el proxy privado con cuarentena.
8. **SÍ** guarda todo cambio estructural de BD como migración en `db/migrations/` (no dejes cambios hechos solo a mano en DBeaver).
9. **SÍ** actualiza `docs/openapi.yaml` primero y corre `sqlc` + `build-offline` para mantener sincronizados Go y React.
10. **NUNCA** subas `.env`, `certs/` ni `frontend/node_modules/` / `frontend/dist/` a Git (sí se commitea `frontend/pnpm-lock.yaml`).

---

## 7. De tu PC a AWS, GCP u OCI (sin Reescribir Código)

- **Artefactos inmutables:** los mismos binarios (`dist/` o `hackaton-uc-frontend:prod`, `hackaton-uc-api:prod` y `hackaton-uc-migrator:prod`) se promueven idénticos a las tres nubes.
- **AWS:** S3 privado + CloudFront (OAC + Response Headers Policy) + AWS WAF · **CodeArtifact** (cuarentena npm) · ECS/EKS → RDS Proxy PG 18 IAM (`sslmode=verify-full` + `global-bundle.pem`).
- **GCP:** Cloud Storage + External HTTPS LB/CDN + Cloud Armor · Nexus/Artifactory/Verdaccio (cuarentena npm) · Cloud Run/GKE → Private Service Connect → Cloud SQL PG 18 (`--auto-iam-authn`).
- **OCI:** Object Storage + Flexible LB + OCI WAF · OCIR (imágenes) + proxy npm propio · Container Instances/OKE → PG 18 privado (`sslmode=verify-full` + `SCRAM-SHA-256`) + OCI Vault.
- **Hito criptográfico común (antes del 15 de marzo de 2027):** certificados de borde emitidos desde CAs **ECDSA P-384** o **RSA-3072+** (fuera de CAs P-256) y **TLS 1.3 con `X25519MLKEM768`** donde el borde de la nube lo soporte.

---

## Documentos Complementarios del Proyecto
- **Conexión desde DBeaver / pgAdmin 4 y carga de scripts SQL:** `docs/GUIA_TRABAJO_LOCAL.md` (y su copia en tu Google Drive).
- **Checklist detallada de migración a AWS, GCP y OCI:** `docs/deploy-multicloud.md`.
- **Contrato API OpenAPI 3.1:** `docs/openapi.yaml`.
- **Guía rápida Frontend:** `frontend/README.md`.
- **Guía rápida Backend:** `README.md`.
