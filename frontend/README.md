# HACKATON_UC — Frontend Estático Endurecido (React 19.3.1 + Vite 8.4.4 + TS)

Frontend estático construido con **aislamiento estricto de cadena de suministro** (cero `npm`/`pnpm`/`npx` en tu host, proxy privado **Verdaccio**, compilación `--network=none` y contenedor final **`nginx-unprivileged` sin Node.js**).

Totalmente agnóstico de proveedor cloud: el **mismo artefacto `dist/`** (rutas relativas `/api/v1/*`, `/auth/*` y `/config.json` en runtime) se ejecuta hoy en local con Docker Compose y se promueve sin rebuild a **AWS**, **GCP** u **OCI**.

> **Advertencias operativas importantes:**
> - **NO** ejecutes `npm install`, `pnpm install` ni `npx` directamente en tu PC host.
> - **NO** uses `vite --host` ni `0.0.0.0` (mitiga `CVE-2026-140097`).
> - **NO** montes `~/.aws`, `~/.config/gcloud`, `~/.oci` ni `~/.ssh` dentro de contenedores de build.
> - **NO** guardes tokens ni PII en `localStorage`, `sessionStorage` ni `IndexedDB`.

---

## Arranque 100% Local (Windows PowerShell)

```powershell
# 1. Levantar el proxy privado Verdaccio (perfil 'registry')
.\frontend\scripts\dev.ps1 registry-up

# 2. Descargar dependencias en contenedor aislado (sin secretos del host, --ignore-scripts)
.\frontend\scripts\dev.ps1 deps-fetch

# 3. Generar tipos desde docs/openapi.yaml, typecheck, eslint, vitest y build OFFLINE (--network=none)
.\frontend\scripts\dev.ps1 build-offline

# 4. Auditar versiones transitivas de vite/rolldown y vulnerabilidades
.\frontend\scripts\dev.ps1 audit-deps

# 5. Construir imagen final portable (sin Node.js, sin npm/pnpm, sin node_modules)
.\frontend\scripts\dev.ps1 build-prod

# 6. Levantar stack completo (PostgreSQL 18.7 + API Go 1.27.5 + Frontend Nginx)
.\frontend\scripts\dev.ps1 up

# 7. Ejecutar todas las verificaciones de seguridad
.\frontend\scripts\dev.ps1 security-check
```

### Equivalente Linux / macOS / WSL (`Makefile`)

```bash
make -C frontend registry-up
make -C frontend deps-fetch
make -C frontend build-offline
make -C frontend audit-deps
make -C frontend build-prod
make -C frontend up
make -C frontend security-check
```

---

## Regenerar Cliente Tipado desde `docs/openapi.yaml`

Cuando actualices el contrato en `../docs/openapi.yaml`, regenera `src/api/schema.d.ts` **sin conexión a internet**:

```powershell
.\frontend\scripts\dev.ps1 build-offline
```

El paso ejecuta `./node_modules/.bin/openapi-typescript /docs/openapi.yaml -o src/api/schema.d.ts` dentro de un contenedor con `--network=none`.

---

## Trusted Types y CSP

- `Content-Security-Policy` está **enforced** sin `'unsafe-inline'` ni `'unsafe-eval'`, con `frame-ancestors 'none'`, `object-src 'none'` y `base-uri 'self'`.
- `require-trusted-types-for 'script'; trusted-types app-default` inicia en `Content-Security-Policy-Report-Only` (en [nginx/security-headers.conf](nginx/security-headers.conf)). Tras validar cero violaciones en todos los navegadores objetivo, promuévelo al encabezado `Content-Security-Policy` en producción.
- HSTS está comentado para HTTP local; actívalo en el borde HTTPS de AWS/GCP/OCI.

Para migrar a la nube, revisa [../docs/deploy-multicloud.md](../docs/deploy-multicloud.md).
