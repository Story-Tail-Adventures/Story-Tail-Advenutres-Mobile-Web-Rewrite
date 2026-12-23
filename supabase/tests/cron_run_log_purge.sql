-- cron's run log keeps 14 days (20261222175237).

\set ON_ERROR_STOP on

BEGIN;

CREATE OR REPLACE FUNCTION pg_temp.assert(condition boolean, description text)
RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    IF condition THEN
        RAISE NOTICE '  ok    %', description;
    ELSE
        RAISE EXCEPTION 'FAILED: %', description;
    END IF;
END;
$$;

SELECT pg_temp.assert(EXISTS (
    SELECT 1 FROM cron.job WHERE jobname = 'cron-run-log-purge' AND active
       AND command ~ 'cron_run_log_purge'),
    'the purge is scheduled');

INSERT INTO cron.job_run_details (jobid, runid, username, status, start_time, end_time) VALUES
    (900001, 900000001, current_user, 'succeeded', now() - interval '15 days', now() - interval '15 days'),
    (900001, 900000002, current_user, 'failed',    now() - interval '15 days', NULL),
    (900001, 900000003, current_user, 'succeeded', now() - interval '13 days', now() - interval '13 days');
SELECT pg_temp.assert((SELECT count(*) FROM cron.job_run_details WHERE jobid = 900001) = 3,
    'fixture: three runs are in the log');
SELECT pg_temp.assert(public.cron_run_log_purge() >= 2, 'the purge reports what it removed');
SELECT pg_temp.assert(
    (SELECT array_agg(runid) FROM cron.job_run_details WHERE jobid = 900001) = ARRAY[900000003::bigint],
    'runs older than 14 days are gone, the unfinished one included, and a newer one stays');
SELECT pg_temp.assert(NOT has_function_privilege(r, 'public.cron_run_log_purge()', 'EXECUTE'),
    r || ' cannot run the purge') FROM unnest(ARRAY['anon', 'authenticated', 'service_role']) r;

ROLLBACK;
