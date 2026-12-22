# Guía de Trabajo Local y Administración de Base de Datos — HACKATON_UC

**Proyecto:** `hackaton-uc-api`  
**Stack:** Go `1.27.5` (`distroless:nonroot`) + PostgreSQL `18.7-trixie` (TLS 1.3 PQC `X25519MLKEM768` + `scram-sha-256`) + `pgx/v5 v5.13.0` + `sqlc v1.31.1` + `goose v3.30.2`  
**Fecha de referencia:** Diciembre 2026  
**Propósito:** Enseñarte a operar, conectar herramientas visuales, cargar scripts SQL y desarrollar sobre esta arquitectura endurecida en tu PC Windows, manteniéndola lista para producción en **GCP** y **AWS**.

> **Advertencia de seguridad:** Esta guía **NO contiene contraseñas reales**. Tus secretos locales viven únicamente en el archivo `.env` (ignorado por Git). Nunca pegues el contenido de `.env` ni `certs/ca.key` en repositorios, capturas, correos o chats.

---

## 1. Visión General de la Arquitectura Local

Todo el proyecto corre dentro de contenedores Docker aislados en una red privada llamada `hackaton_uc_backend_net`. Tu PC solo se conecta por la dirección local `127.0.0.1` (loopback): ningún otro equipo en tu red Wi-Fi/LAN puede ver tus puertos.

| Contenedor / Servicio | Imagen | Función | Puerto interno (Docker) | Puerto en tu PC (`127.0.0.1`) | Ciclo de vida |
|---|---|---|---|---|---|
| `hackaton_uc_postgres` | `postgres:18.7-trixie` | Base de datos endurecida con TLS 1.3 PQC y roles separados | `5432` | `5433` (`DB_HOST_PORT` en tu `.env`) | Siempre encendido mientras desarrollas |
| `hackaton_uc_api` | `distroless/static-debian13:nonroot` (Go `1.27.5`) | API REST (`/healthz`, `/readyz`, `/api/v1/*`) en modo solo lectura | `8080` | `8081` (`API_HOST_PORT` en tu `.env`) | Siempre encendido mientras desarrollas |
| `migrator` | `distroless/static-debian13:nonroot` (`goose v3`) | Aplica migraciones SQL con el rol `app_migrator` | N/A | Ninguno | **One-shot**: se levanta, migra y se apaga |

### ¿Por qué los puertos son `5433` y `8081` en mi PC?
En tu Windows ya había otros servicios usando `5432` (`cursos_postgres_db`) y `8080` (una app Next.js local). Para no interferir con ellos, tu `.env` local define:
- `DB_HOST_PORT=5433` (afuera en tu PC) → apunta al puerto `5432` dentro del contenedor PostgreSQL.
- `API_HOST_PORT=8081` (afuera en tu PC) → apunta al puerto `8080` dentro del contenedor API.

Dentro de la red Docker, la API sigue hablando con `postgres:5432` (`DB_HOST=postgres`, `DB_PORT=5432`).

### Flujo de comunicación
1. **Tu navegador / app / Bruno / Postman** → `http://127.0.0.1:8081/api/v1/...` → contenedor `hackaton_uc_api`.
2. **Tu administrador de BD (DBeaver / pgAdmin 4)** → `127.0.0.1:5433` con **TLS 1.3 (`sslmode=verify-full`)** + certificado `certs/ca.crt` → contenedor `hackaton_uc_postgres`.
3. **La API (`app_runtime`)** → `postgres:5432` por TLS 1.3 PQC usando solo permisos mínimos (`SELECT`, `INSERT`, `UPDATE`, `DELETE` en esquema `app`).
4. **El migrador (`app_migrator`)** → `postgres:5432` por TLS 1.3 PQC ejecutando DDL (crear/alterar tablas, índices, funciones, políticas RLS) exclusivamente en esquema `app`.

---

## 2. Programas Recomendados para tu PC (Windows)

**Importante:** **NO necesitas instalar Go, `sqlc`, `goose`, `openssl` ni `make` en Windows.** Todas esas herramientas se ejecutan dentro de contenedores reproducibles mediante `.\scripts\dev.ps1`.

| Herramienta | ¿Obligatoria? | Para qué sirve en este proyecto |
|---|---|---|
| **Docker Desktop** (con WSL2) | **Sí (obligatoria)** | Ejecuta PostgreSQL `18.7`, la API Go, el migrador, `sqlc`, `openssl` y los tests. |
| **DBeaver Community** (Gratis) | **Recomendada #1** | Administrador visual de BD para explorar el esquema `app`, ejecutar scripts SQL y exportar datos. Soporta SSL `verify-full` fácilmente. |
| **pgAdmin 4 Desktop** (Gratis) | Alternativa #2 | Administrador oficial de PostgreSQL si ya estás acostumbrado a su interfaz. |
| **Visual Studio Code** | Recomendada | Editor principal. Extensiones útiles: *Go*, *PostgreSQL* (o *SQLTools*), *YAML*, *OpenAPI (Swagger) Editor*, *Docker*. |
| **Bruno** (o Postman / Insomnia) | Recomendada | Cliente HTTP para probar los endpoints `/api/v1/*` importando directamente `docs/openapi.yaml`. |
| **Git for Windows** | Ya instalado | Control de versiones. Respeta `.gitattributes` (fines de línea LF en scripts `.sh`, `.sql`, `.conf`). |

### Antes de empezar cada día
1. Abre **Docker Desktop** desde el menú Inicio y espera a que el icono indique *Engine running*.
2. Abre PowerShell en `C:\Users\eduar\Documents\GitHub\HACKATON_UC`.
3. Ejecuta:
   ```powershell
   .\scripts\dev.ps1 up
   ```

---

## 3. Cómo Conectarte desde un Administrador de Base de Datos y Cargar Scripts

### 3.1 Parámetros Exactos de Conexión

| Campo | Valor para tu PC local | Notas importantes |
|---|---|---|
| **Host / Servidor** | `127.0.0.1` | Usar `127.0.0.1` (no `postgres`, porque ese nombre solo existe dentro de Docker). |
| **Puerto** | `5433` | Definido por `DB_HOST_PORT` en tu `.env` local (si lo cambias, usa el nuevo). |
| **Base de datos** | `hackaton_uc` | Valor de `POSTGRES_DB`. |
| **Esquema principal** | `app` | **No uses `public`** (los permisos en `public` fueron revocados por seguridad). |
| **SSL Mode** | `verify-full` | **Obligatorio.** `pg_hba.conf` rechaza toda conexión sin TLS (`hostnossl ... reject`). |
| **Certificado CA raíz (`sslrootcert`)** | `C:\Users\eduar\Documents\GitHub\HACKATON_UC\certs\ca.crt` | Solo el archivo `ca.crt`. **Nunca** selecciones `ca.key` ni `server.key`. |
| **Usuario para crear/modificar tablas (DDL)** | `app_migrator` | Contraseña en la variable `DB_MIGRATOR_PASSWORD` de tu `.env`. |
| **Usuario para probar como la API (DML)** | `app_runtime` | Contraseña en la variable `DB_RUNTIME_PASSWORD` de tu `.env`. |

### 3.2 Los 3 Roles de la Base de Datos (Seguridad por Diseño)

| Rol | Conexión TCP (DBeaver/pgAdmin) | Permisos | ¿Cuándo usarlo? |
|---|---|---|---|
| `app_migrator` | **Permitida** (TLS + SCRAM) | Propietario del esquema `app`. Puede crear/alterar/borrar tablas, funciones, índices y políticas RLS dentro de `app`. Límite: `5` conexiones. | Para administrar el esquema, crear tablas y ejecutar scripts DDL / migraciones. |
| `app_runtime` | **Permitida** (TLS + SCRAM) | **Solo `SELECT`, `INSERT`, `UPDATE`, `DELETE`** en tablas de `app` (y `USAGE, SELECT` en secuencias). **NO puede hacer `CREATE TABLE`, `DROP` ni `ALTER`.** Límite: `50` conexiones, `statement_timeout = 10s`. | El que usa la API Go. Úsalo en DBeaver para comprobar qué puede (y qué NO puede) hacer la aplicación. |
| `postgres` (superusuario) | **BLOQUEADA por TCP** | Superusuario total. | **Solo para emergencias**, entrando localmente al contenedor por socket Unix (ver sección 3.5). |

### 3.3 Cómo Ver tus Contraseñas Locales de Forma Segura
Las contraseñas aleatorias se generaron en tu archivo local `.env` (ignorado por Git). Para consultarlas en tu PC sin abrir todo el archivo en pantalla compartida:

```powershell
# Ver solo la contraseña de app_migrator
(Get-Content .env | Select-String '^DB_MIGRATOR_PASSWORD=').ToString().Split('=',2)[1]

# Ver solo la contraseña de app_runtime
(Get-Content .env | Select-String '^DB_RUNTIME_PASSWORD=').ToString().Split('=',2)[1]

# Copiar DB_MIGRATOR_PASSWORD directamente al portapapeles (sin imprimirla en pantalla)
(Get-Content .env | Select-String '^DB_MIGRATOR_PASSWORD=').ToString().Split('=',2)[1] | Set-Clipboard
```

> **Tip:** Usar `| Set-Clipboard` evita que la contraseña quede visible en la terminal si compartes pantalla o grabas demos.

### 3.4 Paso a Paso en DBeaver Community (Recomendado #1)

Crea **dos conexiones distintas** para no confundir nunca el rol de administración con el de la aplicación:
1. **`HACKATON_UC [MIGRATOR]`** (márcala en **color rojo/naranja** → cuidado, puede cambiar estructura).
2. **`HACKATON_UC [RUNTIME]`** (márcala en **color verde** → solo lectura/escritura de datos).

**Configuración en DBeaver:**
1. Menú **Database → New Database Connection → PostgreSQL → Next**.
2. En la pestaña **Main**:
   - **Host:** `127.0.0.1`
   - **Port:** `5433`
   - **Database:** `hackaton_uc`
   - **Authentication:** `Database Native`
   - **Username:** `app_migrator` (o `app_runtime` para la segunda conexión)
   - **Password:** pega el valor de `DB_MIGRATOR_PASSWORD` (o `DB_RUNTIME_PASSWORD`)
   - Marca *Save password locally* si estás en tu PC personal.
3. En la pestaña **SSL**:
   - Marca **Use SSL**.
   - **Root certificate:** `C:\Users\eduar\Documents\GitHub\HACKATON_UC\certs\ca.crt`
   - **SSL mode:** `verify-full`
   - Deja vacíos *Client certificate* y *Client private key* (no usamos mTLS cliente en local).
   - **SSL Factory:** dejar el predeterminado (`DefaultJavaSSLFactory` o vacío).
4. *(Opcional)* En la pestaña **General**, cambia **Connection name** a `HACKATON_UC [MIGRATOR]` y asigna **Connection type** `Production` (borde rojo) para que DBeaver te pida confirmación antes de ejecutar cambios.
5. Haz clic en **Test Connection...**. Si te pide descargar el driver JDBC de PostgreSQL, acepta (una sola vez). Debe responder **Connected**.
6. Al desplegar en el navegador izquierdo, abre: `hackaton_uc → Schemas → app → Tables` (y `Functions`).

> **Nota técnica sobre TLS 1.3 y PQC (`X25519MLKEM768`) en clientes Java/JDBC (DBeaver):**  
> PostgreSQL `18.7-trixie` está configurado con `ssl_min_protocol_version = 'TLSv1.3'` y `ssl_groups = 'X25519MLKEM768:secp384r1'`. Si el cliente soporta PQC (OpenSSL 3.5+, Go 1.27+, libpq moderno), negocia `X25519MLKEM768`. Si tu versión de Java/DBeaver aún no lo soporta, **negocia automáticamente el fallback seguro `secp384r1` sobre TLS 1.3** sin perder cifrado fuerte.  
> Si DBeaver aun así muestra un error de verificación de nombre de certificado (`SAN mismatch`), revisa que el **Host** sea exactamente `127.0.0.1` o `localhost` (ambos están incluidos en el SAN de `certs/server.crt`: `DNS:postgres,DNS:localhost,IP:127.0.0.1`).

### 3.5 Paso a Paso en pgAdmin 4 Desktop (Alternativa #2)
1. Abre **pgAdmin 4** → clic derecho en **Servers → Register → Server...**.
2. Pestaña **General**:
   - **Name:** `HACKATON_UC [MIGRATOR]`
3. Pestaña **Connection**:
   - **Host name/address:** `127.0.0.1`
   - **Port:** `5433`
   - **Maintenance database:** `hackaton_uc`
   - **Username:** `app_migrator`
   - **Password:** pega `DB_MIGRATOR_PASSWORD`
4. Pestaña **Parameters** (en pgAdmin 4 moderno la pestaña SSL fue reemplazada por Parameters):
   - Agrega parámetro `sslmode` = `verify-full`
   - Agrega parámetro `sslrootcert` = `C:\Users\eduar\Documents\GitHub\HACKATON_UC\certs\ca.crt`
5. Haz clic en **Save**. Navega a `Databases → hackaton_uc → Schemas → app`.

**¿Cómo entrar como superusuario `postgres` solo en emergencias?**
Como `pg_hba.conf` bloquea `postgres` por TCP, solo se entra vía socket Unix dentro del contenedor:
```powershell
docker exec -it -u postgres hackaton_uc_postgres psql -d hackaton_uc
```
*(Salir con `\q`.)*

### 3.6 Las 3 Formas de Cargar y Ejecutar Scripts SQL

#### Opción A — Visual desde DBeaver (rápida para explorar y probar)
1. Selecciona la conexión **`HACKATON_UC [MIGRATOR]`**.
2. Menú **SQL Editor → Open SQL Script** (o `Ctrl + ]` y abre tu archivo `.sql` desde el PC).
3. Verifica arriba a la derecha que la base activa sea `hackaton_uc` y el esquema activo sea `app`.
4. Ejecuta el script completo con `Alt + X` (o una sentencia con `Ctrl + Enter`).
5. **Importante si usas `goose`:** los archivos en `db/migrations/*.sql` tienen marcas `-- +goose Up` y `-- +goose Down`. Si corres uno manualmente en DBeaver, **selecciona solo el bloque entre `-- +goose Up` y `-- +goose Down`**, o terminarás deshaciendo los cambios al ejecutar la sección `Down`.

#### Opción B — Desde PowerShell con `psql` dentro del contenedor (sin instalar PostgreSQL en Windows)
Sirve para cargar un archivo SQL grande o un seed de datos desde `scripts\` o `db\`:
```powershell
# Carga un script SQL usando app_migrator sobre TLS 1.3 verify-full
$pass = (Get-Content .env | Select-String '^DB_MIGRATOR_PASSWORD=').ToString().Split('=',2)[1]
Get-Content -Raw ".\ruta\a\tu_script.sql" | docker exec -i `
  -e "PGPASSWORD=$pass" `
  -e "PGSSLMODE=verify-full" `
  -e "PGSSLROOTCERT=/run/postgresql/certs/ca.crt" `
  hackaton_uc_postgres psql -h postgres -U app_migrator -d hackaton_uc -v ON_ERROR_STOP=1
```

#### Opción C — Flujo Profesional Versionado con `goose` (EL RECOMENDADO para producción GCP/AWS)
1. Crea un archivo nuevo numerado en `db/migrations/`, por ejemplo `db/migrations/00002_create_entities.sql`.
2. Escribe `-- +goose Up` (cambios a aplicar) y `-- +goose Down` (cómo revertirlos).
3. Reconstruye el contenedor `migrator` (incluye `COPY db/migrations /migrations`) y ejecútalo:
   ```powershell
   docker compose --profile migrate build migrator
   .\scripts\dev.ps1 migrate
   .\scripts\dev.ps1 migrate-status
   ```

> **Regla de oro contra *schema drift*:** Puedes *probar* ideas en DBeaver, pero **todo cambio real de estructura (tablas, columnas, índices, RLS) debe terminar guardado como migración en `db/migrations/` y aplicado con `goose`**. De lo contrario, cuando despliegues en GCP o AWS la base de producción no tendrá los cambios que hiciste a mano en tu PC.

---

## 4. Estructura Completa del Proyecto (Mapa de Carpetas)

```text
HACKATON_UC/
├── .env                         # [NO SE SUBE A GIT] Tus secretos y puertos locales (8081, 5433)
├── .env.example                 # Plantilla documentada sin contraseñas reales
├── .gitignore                   # Protege .env, certs/, binarios, SBOM
├── .gitattributes               # Fuerza fin de línea LF en .sh, .sql, .conf, .go, .yaml
├── .dockerignore                # Excluye archivos innecesarios/secretos del build Docker
├── .github/workflows/ci.yml     # Pipeline CI/CD (tests -race, go version -m, govulncheck, gitleaks, trivy, SBOM)
├── Dockerfile                   # Multi-stage golang:1.27.5-trixie -> distroless:nonroot (targets: api, migrator)
├── docker-compose.yml           # Stack local endurecido (postgres, migrator, api)
├── Makefile                     # Atajos para Linux/macOS/WSL (equivalente a scripts/dev.ps1)
├── sqlc.yaml                    # Configuración de sqlc v2 -> internal/db/sqlc
├── go.mod / go.sum              # Dependencias mínimas verificadas de la API
├── README.md                    # Resumen técnico, integración Frontend y checklist GCP/AWS
│
├── certs/                       # [NO SE SUBE A GIT] CA local P-384 y certificado TLS de PostgreSQL
│   ├── ca.crt                   # Certificado raíz público -> el único que cargas en DBeaver/pgAdmin
│   ├── ca.key                   # Llave privada de la CA -> NO compartir jamás
│   ├── server.crt               # Certificado del servidor PostgreSQL (SAN: postgres, localhost, 127.0.0.1)
│   └── server.key               # Llave privada del servidor PostgreSQL
│
├── cmd/
│   └── api/
│       └── main.go              # Arranque del servidor HTTP (timeouts anti-Slowloris, graceful shutdown)
│
├── internal/
│   ├── api/
│   │   ├── router.go            # Rutas /healthz, /readyz, /api/v1/me, /api/v1/security/validate y DTOs
│   │   └── security_test.go     # Suite de pruebas negativas (Anti-BOLA, Anti-BOPLA, 413, CORS, CSRF, redacción)
│   ├── auth/
│   │   ├── identity.go          # Identity en contexto + helpers Anti-BOLA (RequireTenantScope, CheckOwnership)
│   │   ├── oidc.go              # Validador JWT OIDC/JWKS (Cookie BFF + Bearer + hook DPoP RFC 9449)
│   │   └── devmock.go           # Modo local AUTH_MODE=dev_mock (BLOQUEADO si APP_ENV=production)
│   ├── config/
│   │   └── config.go            # Carga fail-fast de env + interfaz DBCredentialProvider (GCP/AWS IAM Auth)
│   ├── db/
│   │   ├── pool.go              # pgxpool v5.13.0 en protocolo extendido obligatorio
│   │   └── sqlc/                # [AUTOGENERADO - NO EDITAR A MANO] Código Go tipado creado por sqlc
│   ├── httpx/
│   │   ├── json.go              # DecodeStrictJSON (máx 1 MiB, DisallowUnknownFields, 1 solo JSON)
│   │   └── problem.go           # Errores estándar RFC 9457 (application/problem+json)
│   ├── middleware/
│   │   ├── auth.go              # Exige autenticación en /api/v1/*
│   │   ├── cors.go              # Allowlist estricta desde ALLOWED_ORIGINS (nunca '*' ni 'null')
│   │   ├── csrf.go              # Protección CSRF para Web SPA (BFF Cookie + Sec-Fetch-Site / double-submit)
│   │   ├── logging.go           # Access log JSON con request_id (sin PII ni secretos)
│   │   ├── ratelimit.go         # Rate limit por identidad+ruta e IP en rutas públicas
│   │   ├── recover.go           # Atrapa panics -> 500 RFC 9457 sin stack trace
│   │   ├── request_id.go        # Genera/valida X-Request-ID (UUID)
│   │   └── security_headers.go  # nosniff, DENY, no-referrer, CSP none, HSTS, no-store
│   └── observability/
│       └── logger.go            # slog JSON con redacción automática de secretos/tokens/PII
│
├── db/
│   ├── entrypoint-tls.sh        # Copia certs al contenedor con permisos 0600/0644 (fix Windows)
│   ├── config/
│   │   ├── postgresql.conf      # TLS 1.3, X25519MLKEM768:secp384r1, scram-sha-256, auditoría
│   │   └── pg_hba.conf          # Solo hostssl + scram-sha-256 para app_migrator y app_runtime
│   ├── init/
│   │   └── 01_hardening.sh      # Crea esquema app, roles mínimos y revoca public/TEMP (solo en initdb)
│   ├── migrations/
│   │   └── 00001_init_schema.sql # Migración base técnica (funciones RLS, sin tablas ER todavía)
│   └── queries/
│       └── health.sql           # Consultas SQL fuente que lee sqlc
│
├── tools/
│   └── migrator/                # Módulo Go separado para goose v3 (no entra al binario de la API)
│       ├── go.mod / go.sum
│       └── main.go
│
├── docs/
│   ├── openapi.yaml             # Contrato oficial OpenAPI 3.1.0 para Frontends (Web SPA, Mobile, M2M)
│   └── GUIA_TRABAJO_LOCAL.md    # Esta misma guía en Markdown
│
└── scripts/
    ├── dev.ps1                  # Orquestador diario para Windows PowerShell
    ├── gen-dev-certs.ps1 / .sh  # Generador de CA y cert servidor ECDSA P-384
    └── verify-security.ps1 / .sh # Verificación completa (tests -race, TLS PQC, DDL denegado, HTTP en vivo)
```

### Resumen rápido: ¿Qué se toca y qué NO?
- **Editas frecuentemente:** `db/migrations/`, `db/queries/`, `internal/api/`, `internal/api/security_test.go`, `docs/openapi.yaml`.
- **Autogenerado (no editar a mano):** `internal/db/sqlc/` (se regenera con `.\scripts\dev.ps1 sqlc`).
- **Configuración sensible (solo cambiar a conciencia):** `db/config/`, `db/init/`, `internal/middleware/`, `internal/auth/`.
- **Nunca subir a Git:** `.env` y `certs/`.

---

## 5. Rutina Diaria y Chuleta de Comandos (Windows PowerShell)

Ejecuta todo desde `C:\Users\eduar\Documents\GitHub\HACKATON_UC`:

| Tarea | Comando en PowerShell |
|---|---|
| Generar certificados TLS locales (si no existen) | `.\scripts\dev.ps1 certs` |
| Regenerar certificados (forzar) | `.\scripts\gen-dev-certs.ps1 -Force` |
| Levantar PostgreSQL + API (recompila si cambiaste Go) | `.\scripts\dev.ps1 up` |
| Ver estado de contenedores | `docker ps --filter "name=hackaton_uc"` |
| Ver logs en vivo de la API | `docker logs -f hackaton_uc_api` |
| Ver logs en vivo de PostgreSQL | `docker logs -f hackaton_uc_postgres` |
| Reconstruir imagen del migrador tras editar `db/migrations/` | `docker compose --profile migrate build migrator` |
| Ejecutar migraciones pendientes (`goose up`) | `.\scripts\dev.ps1 migrate` |
| Ver historial de migraciones aplicadas | `.\scripts\dev.ps1 migrate-status` |
| Regenerar código SQL tipado (`sqlc`) | `.\scripts\dev.ps1 sqlc` |
| Actualizar y verificar `go.mod` / `go.sum` | `.\scripts\dev.ps1 tidy` |
| Ejecutar suite de tests Go con `-race` | `.\scripts\dev.ps1 test` |
| Construir imágenes de producción distroless | `.\scripts\dev.ps1 build-prod` |
| Verificar metadatos del binario (`go version -m`) | `.\scripts\dev.ps1 verify-binary` |
| **Auditoría de seguridad completa local** | `.\scripts\dev.ps1 security-check` |
| Apagar contenedores (**conserva datos en volumen**) | `.\scripts\dev.ps1 down` |
| Reset total de la BD (**BORRA todos los datos locales**) | `docker compose down -v` |

### Probar la API desde PowerShell (sin instalar Postman)

```powershell
# 1. Liveness (público)
Invoke-RestMethod http://127.0.0.1:8081/healthz

# 2. Readiness (prueba ping real a PostgreSQL sobre TLS 1.3 PQC)
Invoke-RestMethod http://127.0.0.1:8081/readyz

# 3. Ver identidad mock (solo funciona en APP_ENV=development y AUTH_MODE=dev_mock)
Invoke-RestMethod http://127.0.0.1:8081/api/v1/me `
  -Headers @{ "X-Dev-Tenant-ID" = "org-1"; "X-Dev-User-ID" = "user-1"; "X-Dev-Roles" = "user" }

# 4. Validación JSON estricta (OK -> 200)
Invoke-RestMethod -Method Post http://127.0.0.1:8081/api/v1/security/validate `
  -ContentType "application/json" `
  -Headers @{ "X-Dev-Tenant-ID" = "org-1"; "X-Dev-User-ID" = "user-1" } `
  -Body '{"label":"hola mundo"}'

# 5. Prueba negativa Anti-BOPLA (campo no permitido -> debe dar 400 RFC 9457)
Invoke-WebRequest -Method Post http://127.0.0.1:8081/api/v1/security/validate `
  -ContentType "application/json" `
  -Headers @{ "X-Dev-Tenant-ID" = "org-1"; "X-Dev-User-ID" = "user-1" } `
  -Body '{"label":"ok","role":"admin"}'
```

---

## 6. Flujo de Trabajo para la Fase 2 (Modelo ER y Nuevos Endpoints)

Cuando definamos las entidades del negocio, este es el orden profesional para cada cambio:

1. **Crear migración versionada** en `db/migrations/00002_<nombre>.sql`:
   ```sql
   -- +goose Up
   -- +goose StatementBegin
   CREATE TABLE app.ejemplo_recurso (
     id         uuid PRIMARY KEY DEFAULT uuidv7(),
     tenant_id  text NOT NULL,
     owner_id   text NOT NULL,
     titulo     text NOT NULL,
     created_at timestamptz NOT NULL DEFAULT now()
   );

   -- Regla obligatoria RLS: SIEMPRE incluir USING y WITH CHECK en UPDATE
   ALTER TABLE app.ejemplo_recurso ENABLE ROW LEVEL SECURITY;

   CREATE POLICY ejemplo_recurso_select ON app.ejemplo_recurso
     FOR SELECT USING (tenant_id = app.current_tenant_id());

   CREATE POLICY ejemplo_recurso_insert ON app.ejemplo_recurso
     FOR INSERT WITH CHECK (
       tenant_id = app.current_tenant_id()
       AND owner_id = app.current_user_id()
     );

   CREATE POLICY ejemplo_recurso_update ON app.ejemplo_recurso
     FOR UPDATE
     USING (
       tenant_id = app.current_tenant_id()
       AND owner_id = app.current_user_id()
     )
     WITH CHECK (
       tenant_id = app.current_tenant_id()
       AND owner_id = app.current_user_id()
     );
   -- +goose StatementEnd

   -- +goose Down
   -- +goose StatementBegin
   DROP TABLE IF EXISTS app.ejemplo_recurso;
   -- +goose StatementEnd
   ```
   *(Nota: PostgreSQL 18 incluye `uuidv7()` nativo. Como `01_hardening.sh` ya configuró `ALTER DEFAULT PRIVILEGES`, `app_runtime` recibe automáticamente `SELECT, INSERT, UPDATE, DELETE` sin otorgarle DDL.)*
2. **Reconstruir y aplicar migración:**
   ```powershell
   docker compose --profile migrate build migrator
   .\scripts\dev.ps1 migrate
   ```
3. **Escribir queries seguras (Anti-BOLA)** en `db/queries/<entidad>.sql` filtrando siempre por `tenant_id` y `owner_id` obtenidos del contexto autenticado (`auth.RequireTenantScope(r.Context())`), jamás solo por `id` de la URL.
4. **Regenerar código Go tipado:**
   ```powershell
   .\scripts\dev.ps1 sqlc
   ```
5. **Crear handler con DTOs explícitos** en `internal/api/`, decodificando con `httpx.DecodeStrictJSON` y respondiendo errores con `httpx.WriteProblem`.
6. **Actualizar el contrato `docs/openapi.yaml`** para que los equipos Frontend puedan regenerar sus clientes tipados (TypeScript / Flutter).
7. **Agregar pruebas negativas** en `internal/api/security_test.go` y ejecutar `.\scripts\dev.ps1 security-check`.

---

## 7. Reglas de Ciberseguridad Activas (Qué NO Romper) y Camino a GCP/AWS

### Guardrails que siempre debes mantener
- No cambiar `ssl_min_protocol_version = 'TLSv1.3'` ni habilitar `trust` o `md5` en `pg_hba.conf`.
- No conectar la API con `app_migrator` ni con `postgres` (siempre `app_runtime`).
- No usar `Access-Control-Allow-Origin: *` con credenciales ni reflejar `Origin` dinámicamente.
- No exponer modelos de BD ni errores crudos de PostgreSQL al cliente (usar DTOs y RFC 9457).
- No desactivar `DisallowUnknownFields()` ni el límite de `1 MiB` (`http.MaxBytesReader`).
- No subir `.env`, `certs/*.key` ni dumps SQL con datos personales reales a Git.
- Al subir `AUTH_MODE=dev_mock` a producción (`APP_ENV=production`), la API se niega a arrancar intencionalmente (*fail-fast*).

### Qué cambia cuando despliegues en GCP o AWS (el código de negocio queda igual)

| Componente | Local (Docker Compose) | Producción GCP | Producción AWS |
|---|---|---|---|
| **Cómputo API** | Contenedor `api` (`distroless:nonroot`) | Cloud Run / GKE Autopilot | ECS Fargate / EKS |
| **PostgreSQL 18** | Contenedor `postgres:18.7-trixie` | Cloud SQL PG 18 (IP privada) | RDS PG 18 (subred privada) |
| **Autenticación a BD** | `DB_AUTH_PROVIDER=env` (`.env`) | `gcp_cloudsql_iam` + Secret Manager | `aws_rds_iam` + Secrets Manager |
| **Certificados TLS** | CA local `certs/ca.crt` (P-384) | Google Certificate Manager / Cloud SQL CA | AWS ACM / Private CA |
| **Perímetro / WAF** | Loopback `127.0.0.1` | External HTTPS LB + Cloud Armor | API Gateway / ALB + AWS WAF |
| **IdP (Identidad)** | `AUTH_MODE=dev_mock` | `AUTH_MODE=oidc` (Identity Platform / Keycloak `>=26.8.3`) | `AUTH_MODE=oidc` (Cognito / Keycloak `>=26.8.3`) |
| **Migraciones** | `.\scripts\dev.ps1 migrate` | Cloud Run Job / K8s Job previo al rollout | ECS Task / K8s Job previo al rollout |

---

## 8. Solución de Problemas Frecuentes en Windows

| Síntoma / Error | Causa | Solución |
|---|---|---|
| `failed to connect to npipe:////./pipe/dockerDesktopLinuxEngine` | Docker Desktop está apagado o terminando de iniciar. | Abre **Docker Desktop** desde el menú Inicio, espera *Engine running* y reintenta `.\scripts\dev.ps1 up`. |
| `Bind for 0.0.0.0:5432 failed` o puerto `8080` ocupado | Otro proyecto local usa ese puerto. | Cambia `DB_HOST_PORT` (ej. `5434`) o `API_HOST_PORT` (ej. `8082`) en tu `.env` y ejecuta `docker compose up -d`. |
| `no pg_hba.conf entry ... no encryption` | Tu cliente SQL intentó conectarse sin TLS. | Activa SSL en DBeaver/pgAdmin con `sslmode=verify-full` y selecciona `certs\ca.crt`. |
| `no pg_hba.conf entry for user "postgres"` | El superusuario `postgres` está bloqueado por TCP. | Conéctate con `app_migrator` en DBeaver/pgAdmin. Para emergencias usa `docker exec -it -u postgres hackaton_uc_postgres psql -d hackaton_uc`. |
| `ERROR: permission denied for schema app` | Intentaste crear/alterar tablas con `app_runtime`. | Cambia a la conexión **`HACKATON_UC [MIGRATOR]`** (`app_migrator`). |
| `missing required TLS file: /certs-src/ca.crt` | Aún no se generan los certificados locales. | Ejecuta `.\scripts\dev.ps1 certs`. |
| `docker exec` con `\r: command not found` | Un script `.sh` se guardó con CRLF en Windows. | En VS Code cambia CRLF → **LF** abajo a la derecha (`.gitattributes` ya los protege al clonar). |
| Cambiaste `01_hardening.sh` o contraseñas de `.env` y no aplican | El script en `db/init/` solo corre la primera vez que se crea el volumen. | Si no tienes datos que conservar: `docker compose down -v` y luego `.\scripts\dev.ps1 up` + `.\scripts\dev.ps1 migrate`. |
| `migrator` no ve una nueva migración `00002_*.sql` | La imagen `migrator` empaqueta `db/migrations` al hacer build. | Ejecuta `docker compose --profile migrate build migrator` antes de `.\scripts\dev.ps1 migrate`. |
| `Invoke-RestMethod` en `/api/v1/*` devuelve `401` | Faltan headers de autenticación dev. | Incluye `X-Dev-Tenant-ID` y `X-Dev-User-ID` (o usa `Authorization: Bearer dev:<tenant>:<user>:user`). |

---

## Checklist Rápida de Primer Contacto (10 minutos)
- [ ] Abrir **Docker Desktop** y comprobar *Engine running*.
- [ ] Ejecutar `.\scripts\dev.ps1 up` y confirmar `hackaton_uc_postgres` `(healthy)` y `hackaton_uc_api` activos.
- [ ] Probar `http://127.0.0.1:8081/readyz` en el navegador (`{"status":"ready"}`).
- [ ] Instalar **DBeaver Community** y crear la conexión **`HACKATON_UC [MIGRATOR]`** (`127.0.0.1:5433`, `hackaton_uc`, `app_migrator`, SSL `verify-full` + `certs\ca.crt`).
- [ ] Crear la conexión **`HACKATON_UC [RUNTIME]`** (`app_runtime`) y comprobar que `CREATE TABLE app.test (id int);` es **denegado**.
- [ ] Ejecutar `.\scripts\dev.ps1 security-check` y confirmar `ALL SECURITY CHECKS PASSED`.
- [ ] Importar `docs/openapi.yaml` en Bruno o Postman para explorar los endpoints.
