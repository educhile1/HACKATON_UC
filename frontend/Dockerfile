# syntax=docker/dockerfile:1

# ==============================================================================
# Shared static runtime base (portable AWS/GCP/OCI, NO Node.js, NO node_modules)
# In production CI, pin base images by immutable digest (@sha256:...).
# ==============================================================================
FROM nginxinc/nginx-unprivileged:1.31.7-alpine3.24 AS runtime-base
USER 0
RUN apk upgrade --no-cache
COPY nginx/nginx.conf /etc/nginx/nginx.conf
COPY nginx/security-headers.conf /etc/nginx/security-headers.conf
COPY nginx/default.conf.template /etc/nginx/templates/default.conf.template
USER 101
EXPOSE 8080

# ==============================================================================
# Target: runtime-local (for local Docker Compose)
# Copies the dist/ artifact already compiled offline (--network=none) by dev.ps1/Makefile.
# Requires ZERO network access during `docker compose build`.
# ==============================================================================
FROM runtime-base AS runtime-local
COPY --from=dist / /usr/share/nginx/html

# ==============================================================================
# Stage 1: Isolated dependency installation via private proxy (CI / Cloud)
# ==============================================================================
FROM node:26.15.1-alpine AS deps
ARG NPM_REGISTRY_URL=http://verdaccio:4873/

# Install pnpm strictly from the configured private proxy with lifecycle scripts disabled
RUN npm install -g pnpm@12.30.1 --registry="${NPM_REGISTRY_URL}" --ignore-scripts

WORKDIR /app
RUN chown node:node /app
USER node

COPY --chown=node:node .npmrc package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile --ignore-scripts --registry="${NPM_REGISTRY_URL}"

# ==============================================================================
# Stage 2: Strictly OFFLINE build (--network=none) -> static dist/ (no sourcemaps)
# ==============================================================================
FROM deps AS builder
COPY --chown=node:node tsconfig.json vite.config.ts eslint.config.js index.html ./
COPY --chown=node:node public ./public
COPY --chown=node:node src ./src
COPY --from=docs --chown=node:node openapi.yaml /tmp/openapi.yaml

RUN --network=none sh -eu -c '\
  pnpm exec openapi-typescript /tmp/openapi.yaml -o src/api/schema.d.ts && \
  pnpm run typecheck && \
  pnpm run lint && \
  pnpm run test && \
  pnpm run build && \
  test -z "$(find dist -name "*.map")" \
'

# ==============================================================================
# Target: runtime (CI / Cloud full multi-stage portable image)
# ==============================================================================
FROM runtime-base AS runtime
COPY --from=builder /app/dist /usr/share/nginx/html
