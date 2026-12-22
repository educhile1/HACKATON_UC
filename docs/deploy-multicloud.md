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
