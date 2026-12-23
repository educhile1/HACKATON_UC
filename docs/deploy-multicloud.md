# Guía de Promoción Multi-Cloud del Frontend y Stack (AWS / GCP / OCI)

El frontend genera un **único artefacto estático inmutable** (`dist/` o la imagen `hackaton-uc-frontend:prod` basada en `nginxinc/nginx-unprivileged:1.31.7-alpine3.24`). No contiene URLs fijas de nube, SDKs cloud ni binarios de Node.js. Todo cambio de entorno se hace con `/config.json` y el borde/proxy de cada nube.

---

## Matriz de Migración sin Rebuild

| Capa | Local (Actual) | **AWS** | **GCP** | **OCI** |
|---|---|---|---|---|
| **Hosting estático** | `nginx-unprivileged` en Docker Compose (`127.0.0.1:3000`) | **Opción A:** S3 privado + CloudFront (OAC) + Response Headers Policy.<br>**Opción B:** Contenedor en ECS Fargate / EKS. | **Opción A:** Cloud Storage + External HTTPS LB + Cloud CDN.<br>**Opción B:** Contenedor en Cloud Run / GKE. | **Opción A:** OCI Object Storage + Load Balancer.<br>**Opción B:** Contenedor en Container Instances / OKE. |
| **WAF / Borde** | Proxy Nginx local (`BACKEND_ORIGIN=api:8080`) | AWS WAF + CloudFront / API Gateway o ALB (rutea `/api/*` y `/auth/*` al backend Go sin fallback HTML). | Cloud Armor + External HTTPS Load Balancer (path matcher `/api/*`, `/auth/*` → backend Go). | OCI WAF + Flexible Load Balancer (route policy `/api/*`, `/auth/*` → backend Go). |
| **Registro de imágenes** | Docker local | Amazon ECR (inmutable tags + scan on push) | Artifact Registry (Docker repo + Vulnerability Scanning) | OCIR (immutable tags + Vulnerability Scanning) |
| **Proxy privado npm con cuarentena (48h–7d)** | Verdaccio `6.11.5` (`--profile registry`) | **AWS CodeArtifact** (upstream npmjs + política de cuarentena/revisión antes de promover). | **Proxy propio** (Sonatype Nexus, JFrog Artifactory o Verdaccio endurecido en VPC privada; Artifact Registry por sí solo requiere política adicional de cuarentena de edad). | **Proxy propio** (Verdaccio, Sonatype Nexus o JFrog Artifactory en VCN privada; OCIR almacena imágenes, no feed npm con cuarentena). |
| **Backend Go + BD PostgreSQL 18** | Compose (`api` + `postgres:18.7-trixie`, TLS 1.3 PQC `verify-full`) | API Gateway/ALB → ECS/EKS → **RDS Proxy / RDS PG 18** con **IAM Auth**, `sslmode=verify-full` + `global-bundle.pem`, secretos en AWS Secrets Manager. | Cloud Run/GKE → **Private Service Connect** → **Cloud SQL PG 18** con **Cloud SQL Auth Proxy (`--auto-iam-authn`)**, secretos en Secret Manager. | Container Instances/OKE → subred privada → **PostgreSQL 18** con `sslmode=verify-full` + `SCRAM-SHA-256`, secretos en **OCI Vault**. |

---

## Checklist por Nube

### AWS
- [ ] Subir `dist/` a bucket S3 **privado** (Block Public Access ON) servido por CloudFront con **OAC** — o desplegar `hackaton-uc-frontend:prod` en ECS Fargate (`readOnlyRootFilesystem: true`, usuario `101`).
- [ ] Configurar **Response Headers Policy** en CloudFront replicando `CSP`, `CSP-Report-Only` (Trusted Types → promover a *enforce*), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer` y `Strict-Transport-Security: max-age=63072000; includeSubDomains; preload`.
- [ ] Configurar behaviors separados: `/api/*` y `/auth/*` → origen API/ALB (sin custom error page `403/404 → /index.html`).
- [ ] Cambiar `NPM_REGISTRY_URL` en CI hacia **AWS CodeArtifact** con cuarentena 48h–7d.
- [ ] Backend conectado a RDS PostgreSQL 18 vía **RDS Proxy + IAM Auth** con `sslmode=verify-full` y bundle `global-bundle.pem`.

### GCP
- [ ] Subir `dist/` a Cloud Storage con External HTTPS LB + Cloud CDN — o desplegar `hackaton-uc-frontend:prod` en Cloud Run (ingress interno/LB, contenedor no-root UID `101`).
- [ ] Activar **Cloud Armor** y reglas de path routing en URL Map: `/api/*` y `/auth/*` → Serverless NEG / backend Go; `/*` → frontend estático.
- [ ] Emitir las cabeceras de seguridad (y `Cache-Control: no-store` en `index.html` y `/config.json`; `immutable` en `/assets/*`).
- [ ] Desplegar proxy npm con cuarentena (Nexus / Artifactory / Verdaccio endurecido) y actualizar `NPM_REGISTRY_URL` en CI.
- [ ] Backend conectado a Cloud SQL PG 18 vía **Private Service Connect** + **Cloud SQL Auth Proxy (`--auto-iam-authn`)**.

### OCI
- [ ] Subir `dist/` a OCI Object Storage servido detrás de Flexible Load Balancer + **OCI WAF** — o desplegar `hackaton-uc-frontend:prod` en OCI Container Instances / OKE.
- [ ] Separar reglas de enrutamiento en el Load Balancer para que `/api/*` y `/auth/*` lleguen al backend Go sin caer en fallback SPA.
- [ ] Almacenar imágenes en **OCIR** con inmutabilidad y escaneo; mantener proxy npm propio (Verdaccio / Nexus / Artifactory) en VCN privada para cuarentena de dependencias.
- [ ] Secretos en **OCI Vault**; PostgreSQL 18 en subred privada exigiendo `sslmode=verify-full` y `SCRAM-SHA-256`.

---

## Checklist Criptográfico Común (Previo al 15 de marzo de 2027)

- [ ] **Certificados de borde TLS (CloudFront / Cloud LB / OCI LB):** Emitir certificados desde CAs intermedias/raíz **ECDSA P-384** o **RSA-3072+** (migrar fuera de CAs **P-256** antes del 15 de marzo de 2027).
- [ ] **TLS 1.3 Híbrido Post-Cuántico:** Habilitar **TLS 1.3** con negociación **`X25519MLKEM768`** en todos los bordes y proxies donde el proveedor cloud ya lo soporte (y mantener fallback `secp384r1`).
- [ ] **HSTS:** Activar `Strict-Transport-Security: max-age=63072000; includeSubDomains; preload` exclusivamente cuando todo el dominio sirva HTTPS.
- [ ] **Trusted Types:** Promover `require-trusted-types-for 'script'; trusted-types app-default` de `Report-Only` a *enforce* en `Content-Security-Policy` tras validar cero violaciones.
- [ ] **Firma y SBOM:** Fijar todas las GitHub Actions por SHA completo de commit, adjuntar SBOM CycloneDX y habilitar firma **Cosign** antes de promover imágenes a producción.

---

## Despliegue Activo en GCP (Referencia Operativa)

La aplicación está desplegada en modo **Demo / bajo costo** en **Google Cloud Platform** (`southamerica-west1` — Santiago de Chile) usando **Cloud Build**, **Artifact Registry**, **Secret Manager**, **Cloud SQL PostgreSQL 18** y **Cloud Run** (sin requerir Docker Desktop local).

| Recurso | Detalle |
|---|---|
| **Frontend (`aurora-frontend`)** | https://aurora-frontend-131876034273.southamerica-west1.run.app (`nginx-unprivileged` UID `101`, `apk upgrade --no-cache`, proxy HTTPS `/api/*`, `/auth/*` y `/readyz`) |
| **Backend API (`aurora-api`)** | https://aurora-api-131876034273.southamerica-west1.run.app (Go `1.27.5` Distroless + sidecar `cloud-sql-proxy` en `127.0.0.1:5432`, health-check `/readiness:9090`, `scale-to-zero`) |
| **Migrador (`aurora-migrator`)** | Cloud Run Job one-shot (`goose up`, **v20**) con sidecar `cloud-sql-proxy` |
| **Base de Datos (`aurora-pg18`)** | Cloud SQL **PostgreSQL 18** (`db-f1-micro`, 10 GB SSD, `America/Santiago`, BD `hackaton_uc`, roles `app_migrator` y `app_runtime`, extensión `btree_gist`) |
| **Artifact Registry** | Repositorio Docker `aurora` en `southamerica-west1` (`api`, `migrator`, `frontend`) |
| **Secret Manager** | `aurora-db-admin-pass`, `aurora-db-migrator-pass`, `aurora-db-runtime-pass` |

### Manifiestos de despliegue GCP en el repositorio
- [`cloudbuild.gcp.yaml`](../cloudbuild.gcp.yaml): compila y sube las 3 imágenes (`api`, `migrator`, `frontend`) a Artifact Registry.
- [`cloudbuild.dbinit.yaml`](../cloudbuild.dbinit.yaml): endurecimiento inicial de `aurora-pg18` (`schema app`, `btree_gist`, `timezone=America/Santiago`, `DateStyle=SQL, DMY`, permisos mínimos).
- [`cloudrun-migrator.yaml`](../cloudrun-migrator.yaml): Cloud Run Job `aurora-migrator` + sidecar `cloud-sql-proxy`.
- [`cloudrun-api.yaml`](../cloudrun-api.yaml): Cloud Run Service `aurora-api` + sidecar `cloud-sql-proxy`.
- [`.gcloudignore`](../.gcloudignore): excluye secretos/cachés y permite subir `frontend/dist/` a Cloud Build.

### Notas técnicas del despliegue en Cloud Run
- **Proxy HTTPS en Nginx:** [`frontend/nginx/default.conf.template`](../frontend/nginx/default.conf.template) usa `proxy_pass ${BACKEND_ORIGIN};`, `proxy_ssl_server_name on;` y `Host $proxy_host;` para funcionar tanto en local (`http://api:8080` en [`docker-compose.yml`](../docker-compose.yml)) como contra Cloud Run (`https://aurora-api-...run.app`).
- **Sonda de salud en barra superior:** Google Cloud Run reserva `/healthz` en su borde con `404`; por eso [`frontend/src/App.tsx`](../frontend/src/App.tsx) valida `API OK` y `BD OK` primero con `/readyz` y usa `/healthz` solo como fallback.
- **Variables obligatorias en producción (sin modo demo):**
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

### Dar de baja la demo en GCP (volver a costo \$0)
```powershell
$REGION = "southamerica-west1"
$PROJECT_ID = "<TU_PROJECT_ID>"
gcloud run services delete aurora-frontend aurora-api --region $REGION --project $PROJECT_ID --quiet
gcloud run jobs delete aurora-migrator --region $REGION --project $PROJECT_ID --quiet
gcloud sql instances delete aurora-pg18 --project $PROJECT_ID --quiet
```
