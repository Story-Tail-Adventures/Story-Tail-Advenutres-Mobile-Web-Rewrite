-- Cron sends its secret only to an https:// address.
--
-- cron_bearer_for() is the one place all four ticks (push, email, inbox, cruise) and the cruise
-- watchdog get the secret from, so the check is here: an address that is not https:// raises
-- before any secret is read. The tick then fails, queues nothing and does not answer
-- 'dispatched', and the run shows as failed in cron.job_run_details.
--
-- The one exception is http://kong:8000/, the local gateway, exactly as supabase/README.md
-- writes it. No vault value is read, changed or checked by this migration.

BEGIN;

-- As in 20261106120000, with the address check added at the top.
CREATE OR REPLACE FUNCTION public.cron_bearer_for(p_url text, p_job text)
RETURNS text
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    secret text;
BEGIN
    -- Raised, not returned as NULL: NULL means "not set up yet" and stays quiet, while this is a
    -- wrong value somebody has to fix. The message never repeats the address.
    IF lower(p_url) !~ '^https://[^/]' AND p_url !~ '^http://kong:8000/' THEN
        RAISE EXCEPTION
            '%: the function URL in the vault is not an https:// address (% chars), so nothing '
            'was sent. Use https://, or http://kong:8000/functions/v1/... on a local stack. '
            'See supabase/README.md.', p_job, length(p_url);
    END IF;

    IF public.cron_url_is_edge_function(p_url) THEN
        -- Unchanged behaviour: may be NULL, which the caller treats as unprovisioned (quiet).
        SELECT decrypted_secret INTO secret
          FROM vault.decrypted_secrets WHERE name = 'cruise_sync_service_role_key';
        RETURN secret;
    END IF;

    SELECT decrypted_secret INTO secret
      FROM vault.decrypted_secrets WHERE name = 'sta_cron_secret';
    IF secret IS NULL OR length(secret) < 32 THEN
        -- Loud, never quiet: the URL says someone moved this job to Go, so a missing or
        -- placeholder secret is a half-done switch, and every tick would 401 with nobody told.
        RAISE EXCEPTION
            '%: the function URL points at the Go service, but vault secret sta_cron_secret '
            'is % (it must be at least 32 characters and equal the Go service''s '
            'STA_CRON_SECRET). Fix: SELECT vault.create_secret(''<value>'', ''sta_cron_secret''); '
            'or vault.update_secret. See supabase/migrations/20261106120000.',
            p_job, CASE WHEN secret IS NULL THEN 'missing' ELSE 'too short (' || length(secret) || ' chars)' END;
    END IF;
    RETURN secret;
END $$;

COMMIT;
