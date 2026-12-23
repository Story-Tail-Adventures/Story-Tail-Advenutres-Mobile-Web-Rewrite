-- Keep 14 days of cron's own run log.
--
-- pg_cron writes a row to cron.job_run_details for every run and never removes one. With jobs
-- every minute that is about 3,600 rows a day. A daily job now removes what is older than 14 days.
--
-- cron.job_run_details belongs to the platform, so this uses only what pg_cron lets the job's own
-- role do: DELETE, limited by its row policy to rows of jobs that role runs. Every job here runs
-- as `postgres`, so that is all of them. No ownership of the table is needed.

BEGIN;

CREATE FUNCTION public.cron_run_log_purge()
RETURNS integer
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
DECLARE
    v_rows integer;
BEGIN
    -- A run cut off by a restart has no end_time, so fall back to when it started.
    DELETE FROM cron.job_run_details
     WHERE coalesce(end_time, start_time) < now() - interval '14 days';
    GET DIAGNOSTICS v_rows = ROW_COUNT;
    RETURN v_rows;
END;
$$;

COMMENT ON FUNCTION public.cron_run_log_purge() IS
    'Deletes cron run history older than 14 days and returns how many rows went. Daily cron job '
    'cron-run-log-purge.';

REVOKE ALL ON FUNCTION public.cron_run_log_purge() FROM public, anon, authenticated, service_role;

DO $$
BEGIN
    PERFORM cron.unschedule('cron-run-log-purge')
      WHERE EXISTS (SELECT 1 FROM cron.job WHERE jobname = 'cron-run-log-purge');

    PERFORM cron.schedule('cron-run-log-purge', '40 6 * * *', 'SELECT public.cron_run_log_purge();');
END $$;

COMMIT;
