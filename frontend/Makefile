SHELL := /bin/sh
.PHONY: help registry-up registry-down deps-fetch build-offline audit-deps build-prod up down security-check

NODE_IMAGE := node:26.15.1-alpine
NET_NAME := hackaton_uc_backend_net
NPM_REGISTRY_URL ?= http://verdaccio:4873/
PNPM_VERSION := 12.30.1
DEPS_VOL := hackaton_uc_frontend_node_modules
PNPM_STORE_VOL := hackaton_uc_frontend_pnpm_store
ROOT_DIR := $(abspath ..)
FRONTEND_DIR := $(abspath .)

help:
	@echo "Targets: registry-up | registry-down | deps-fetch | build-offline | audit-deps | build-prod | up | down | security-check"

registry-up:
	docker compose -f $(ROOT_DIR)/docker-compose.yml --profile registry up -d verdaccio

registry-down:
	docker compose -f $(ROOT_DIR)/docker-compose.yml --profile registry stop verdaccio

# Phase 1: Isolated dependency download via Verdaccio (NO host secrets/cloud dirs mounted)
deps-fetch:
	docker volume create $(DEPS_VOL) >/dev/null
	docker volume create $(PNPM_STORE_VOL) >/dev/null
	docker run --rm \
		--network $(NET_NAME) \
		--cap-drop=ALL \
		--security-opt=no-new-privileges \
		-e NPM_REGISTRY_URL=$(NPM_REGISTRY_URL) \
		-e HOME=/tmp \
		-e npm_config_cache=/tmp/.npm \
		-e PNPM_HOME=/tmp/.pnpm \
		-v $(FRONTEND_DIR):/app \
		-v $(DEPS_VOL):/app/node_modules \
		-v $(PNPM_STORE_VOL):/tmp/pnpm-store \
		-w /app \
		$(NODE_IMAGE) sh -eu -c '\
			npm install --prefix /tmp/.pnpm-cli pnpm@$(PNPM_VERSION) --registry="$$NPM_REGISTRY_URL" --ignore-scripts && \
			export PATH="/tmp/.pnpm-cli/node_modules/.bin:$$PATH" && \
			if [ -f pnpm-lock.yaml ]; then \
				pnpm install --frozen-lockfile --ignore-scripts --registry="$$NPM_REGISTRY_URL" --store-dir /tmp/pnpm-store; \
			else \
				pnpm install --ignore-scripts --registry="$$NPM_REGISTRY_URL" --store-dir /tmp/pnpm-store; \
			fi'

# Phase 2: Strictly OFFLINE build (--network=none) -> dist/ without sourcemaps
build-offline:
	docker run --rm \
		--network=none \
		--cap-drop=ALL \
		--security-opt=no-new-privileges \
		-e HOME=/tmp \
		-v $(FRONTEND_DIR):/app \
		-v $(DEPS_VOL):/app/node_modules \
		-v $(ROOT_DIR)/docs:/docs:ro \
		-w /app \
		$(NODE_IMAGE) sh -eu -c '\
			./node_modules/.bin/openapi-typescript /docs/openapi.yaml -o src/api/schema.d.ts && \
			./node_modules/.bin/tsc --noEmit && \
			./node_modules/.bin/eslint . && \
			./node_modules/.bin/vitest run && \
			./node_modules/.bin/vite build && \
			test -z "$$(find dist -name "*.map")"'

audit-deps:
	docker run --rm \
		--network $(NET_NAME) \
		--cap-drop=ALL \
		--security-opt=no-new-privileges \
		-e NPM_REGISTRY_URL=$(NPM_REGISTRY_URL) \
		-e HOME=/tmp \
		-v $(FRONTEND_DIR):/app:ro \
		-v $(DEPS_VOL):/app/node_modules:ro \
		-w /app \
		$(NODE_IMAGE) sh -eu -c '\
			npm install --prefix /tmp/.pnpm-cli pnpm@$(PNPM_VERSION) --registry="$$NPM_REGISTRY_URL" --ignore-scripts >/dev/null && \
			/tmp/.pnpm-cli/node_modules/.bin/pnpm list --depth=Infinity --json > /tmp/tree.json && \
			node -e "const fs=require(\"fs\"); const d=JSON.parse(fs.readFileSync(\"/tmp/tree.json\",\"utf8\")); const found={vite:new Set(),rolldown:new Set()}; const walk=(n)=>{if(!n||typeof n!==\"object\")return; for(const k of [\"dependencies\",\"devDependencies\",\"optionalDependencies\"]){const m=n[k]; if(m&&typeof m===\"object\"){for(const [name,v] of Object.entries(m)){if(name===\"vite\"||name===\"rolldown\")found[name].add(v.version); walk(v);}}}}; (Array.isArray(d)?d:[d]).forEach(walk); console.log(\"vite versions:\",[...found.vite]); console.log(\"rolldown versions:\",[...found.rolldown]); if(found.vite.size===0||found.rolldown.size===0) process.exit(1);" && \
			/tmp/.pnpm-cli/node_modules/.bin/pnpm audit --prod || true'

build-prod:
	docker compose -f $(ROOT_DIR)/docker-compose.yml build frontend-prod
	docker tag hackaton_uc-frontend-prod:latest hackaton-uc-frontend:prod
	docker run --rm --entrypoint /bin/sh hackaton-uc-frontend:prod -c '\
		! command -v node && ! command -v npm && ! command -v pnpm && test ! -d /usr/share/nginx/html/node_modules && echo "PASS: clean static runtime image"'

up:
	docker compose -f $(ROOT_DIR)/docker-compose.yml up -d postgres api frontend-prod

down:
	docker compose -f $(ROOT_DIR)/docker-compose.yml down

security-check:
	./scripts/verify-frontend.sh
