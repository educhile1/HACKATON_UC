-- Static schema declaration solely for sqlc code generation.
-- At runtime, schema 'app' is created by db/init/01_hardening.sh (owned by app_migrator).
CREATE SCHEMA IF NOT EXISTS app;
