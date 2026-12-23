-- New functions, tables and sequences in `public` start closed to the API roles.
--
-- Every migration so far closed what it made by hand. Until now a new function was executable
-- by `authenticated` (and by `anon`, through PUBLIC) and a new table was readable and writable by
-- both until its own REVOKE ran. After this a migration has to open what it wants open.
--
-- THIS CORRECTS A COMMENT IN 20260919120000_agent_domain_lockdown.sql. It says the built-in
-- grant of EXECUTE to PUBLIC "CANNOT be closed at all". That is true of the form it measured,
-- `ALTER DEFAULT PRIVILEGES IN SCHEMA public ... FROM PUBLIC`: a per-schema default can only add
-- to the built-in one. The GLOBAL form, with no IN SCHEMA, replaces the built-in default and does
-- close it. That is the last statement below.
--
-- What still needs care:
--   * These are the defaults of `postgres`, the role migrations run as. `supabase_admin` has its
--     own open defaults over `public`, which `postgres` may not change. Nothing in this repo is
--     created by that role; anything made in `public` by the platform itself would start open.
--   * There is no default for row security. A new table still needs ENABLE ROW LEVEL SECURITY.
--   * The global form covers every schema `postgres` makes functions in, pg_temp included. The
--     suites in supabase/tests/ call pg_temp helpers as `authenticated`, so each puts the
--     built-in default back inside its own rolled-back transaction.
-- supabase/tests/public_schema_closed_by_default.sql holds all of this, with the full list of
-- functions `authenticated` may run.
--
-- Existing objects are not touched: defaults apply only at CREATE. `service_role` keeps its
-- access. CREATE OR REPLACE on an existing function keeps the grants it has.

BEGIN;

ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public REVOKE EXECUTE ON FUNCTIONS FROM anon, authenticated;
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public REVOKE ALL ON TABLES FROM anon, authenticated;
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public REVOKE ALL ON SEQUENCES FROM anon, authenticated;
ALTER DEFAULT PRIVILEGES FOR ROLE postgres REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;

COMMIT;
