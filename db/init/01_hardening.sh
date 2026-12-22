#!/usr/bin/env bash
set -euo pipefail

# Validate required role passwords (fail-fast, no hardcoded defaults)
: "${POSTGRES_DB:?POSTGRES_DB is required}"
: "${POSTGRES_USER:?POSTGRES_USER is required}"
: "${DB_MIGRATOR_PASSWORD:?DB_MIGRATOR_PASSWORD is required}"
: "${DB_RUNTIME_PASSWORD:?DB_RUNTIME_PASSWORD is required}"

DB_MIGRATOR_USER="${DB_MIGRATOR_USER:-app_migrator}"
DB_RUNTIME_USER="${DB_RUNTIME_USER:-app_runtime}"

echo "[hardening] Initializing least-privilege roles and hardened schema defaults..."

psql -v ON_ERROR_STOP=1 \
  --username "${POSTGRES_USER}" \
  --dbname "${POSTGRES_DB}" \
  --set=db_name="${POSTGRES_DB}" \
  --set=migrator_user="${DB_MIGRATOR_USER}" \
  --set=migrator_pass="${DB_MIGRATOR_PASSWORD}" \
  --set=runtime_user="${DB_RUNTIME_USER}" \
  --set=runtime_pass="${DB_RUNTIME_PASSWORD}" <<'EOSQL'
SET password_encryption = 'scram-sha-256';

-- Create separated roles using format(%I/%L) to prevent any SQL injection from env values
SELECT format(
  'CREATE ROLE %I WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION CONNECTION LIMIT 5 PASSWORD %L',
  :'migrator_user', :'migrator_pass'
)
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'migrator_user')
\gexec

SELECT format(
  'CREATE ROLE %I WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION CONNECTION LIMIT 50 PASSWORD %L',
  :'runtime_user', :'runtime_pass'
)
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'runtime_user')
\gexec

-- Revoke default PUBLIC attack surface
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
REVOKE ALL ON SCHEMA public FROM PUBLIC;

SELECT format('REVOKE TEMP ON DATABASE %I FROM PUBLIC', :'db_name') \gexec
SELECT format('REVOKE CONNECT ON DATABASE %I FROM PUBLIC', :'db_name') \gexec

-- Grant explicit minimal database CONNECT privileges
SELECT format('GRANT CONNECT ON DATABASE %I TO %I, %I', :'db_name', :'migrator_user', :'runtime_user') \gexec

-- Create dedicated application schema owned exclusively by app_migrator
SELECT format('CREATE SCHEMA IF NOT EXISTS app AUTHORIZATION %I', :'migrator_user') \gexec
SELECT format('GRANT USAGE ON SCHEMA app TO %I', :'runtime_user') \gexec

-- Default DML-only privileges for future tables created by app_migrator
SELECT format(
  'ALTER DEFAULT PRIVILEGES FOR ROLE %I IN SCHEMA app GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I',
  :'migrator_user', :'runtime_user'
) \gexec

SELECT format(
  'ALTER DEFAULT PRIVILEGES FOR ROLE %I IN SCHEMA app GRANT USAGE, SELECT ON SEQUENCES TO %I',
  :'migrator_user', :'runtime_user'
) \gexec

-- Configure official Chile continental timezone & SQL, DMY date style without ALTER SYSTEM (cloud-portable)
SELECT format('ALTER DATABASE %I SET timezone TO %L', :'db_name', 'America/Santiago') \gexec
SELECT format('ALTER DATABASE %I SET DateStyle TO %L', :'db_name', 'SQL, DMY') \gexec

-- Restrict search_path, timezone, DateStyle, and enforce runtime timeouts
SELECT format('ALTER ROLE %I SET search_path = app', :'migrator_user') \gexec
SELECT format('ALTER ROLE %I SET search_path = app', :'runtime_user') \gexec
SELECT format('ALTER ROLE %I SET timezone TO %L', :'migrator_user', 'America/Santiago') \gexec
SELECT format('ALTER ROLE %I SET timezone TO %L', :'runtime_user', 'America/Santiago') \gexec
SELECT format('ALTER ROLE %I SET DateStyle TO %L', :'migrator_user', 'SQL, DMY') \gexec
SELECT format('ALTER ROLE %I SET DateStyle TO %L', :'runtime_user', 'SQL, DMY') \gexec
SELECT format('ALTER ROLE %I SET statement_timeout = %L', :'runtime_user', '10s') \gexec
SELECT format('ALTER ROLE %I SET idle_in_transaction_session_timeout = %L', :'runtime_user', '15s') \gexec
SELECT format('ALTER ROLE %I SET lock_timeout = %L', :'runtime_user', '5s') \gexec
EOSQL

echo "[hardening] Roles '${DB_MIGRATOR_USER}' (DDL) and '${DB_RUNTIME_USER}' (DML-only) configured."
