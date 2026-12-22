-- +goose Up
-- +goose StatementBegin
-- =============================================================================
-- Migration 00001: Base hardened application schema (NO domain ER tables yet)
-- =============================================================================
-- Reusable helper functions for future Row Level Security (RLS) policies.
-- MANDATORY RULE FOR PHASE 2 (ER MODEL):
--   Every multi-tenant or user-scoped table MUST enable RLS and define BOTH
--   USING (...) and explicit WITH CHECK (...) clauses on UPDATE policies so
--   callers can never mutate tenant_id, owner_id, or role for privilege escalation.
--
-- Example template for future migrations:
--   ALTER TABLE app.<entity> ENABLE ROW LEVEL SECURITY;
--   CREATE POLICY <entity>_tenant_select ON app.<entity>
--     FOR SELECT USING (tenant_id = app.current_tenant_id());
--   CREATE POLICY <entity>_tenant_update ON app.<entity>
--     FOR UPDATE
--     USING (tenant_id = app.current_tenant_id() AND owner_id = app.current_user_id())
--     WITH CHECK (tenant_id = app.current_tenant_id() AND owner_id = app.current_user_id());
-- =============================================================================

-- Schema 'app' is pre-created and owned by app_migrator via db/init/01_hardening.sh
-- (app_migrator intentionally lacks CREATE on the database for least privilege).

CREATE OR REPLACE FUNCTION app.current_tenant_id()
RETURNS text
LANGUAGE sql
STABLE
SECURITY INVOKER
AS $$
  SELECT NULLIF(current_setting('app.tenant_id', true), '');
$$;

CREATE OR REPLACE FUNCTION app.current_user_id()
RETURNS text
LANGUAGE sql
STABLE
SECURITY INVOKER
AS $$
  SELECT NULLIF(current_setting('app.user_id', true), '');
$$;

REVOKE ALL ON FUNCTION app.current_tenant_id() FROM PUBLIC;
REVOKE ALL ON FUNCTION app.current_user_id() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION app.current_tenant_id() TO app_runtime;
GRANT EXECUTE ON FUNCTION app.current_user_id() TO app_runtime;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS app.current_user_id();
DROP FUNCTION IF EXISTS app.current_tenant_id();
-- +goose StatementEnd
