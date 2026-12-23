-- `public` is closed unless a migration opens it (20261222175234).
--
-- IF THIS FAILS ON A FUNCTION YOU JUST ADDED: a migration made it callable by a browser or phone
-- session. If that is what you meant, and its body checks the caller, add its signature to the
-- list below in the same pull request. If not, take the grant away. Nothing belongs on a list for
-- `anon`: that role runs no function of ours.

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

-- ── A brand-new object, made the way a migration makes one ───────────────────────

CREATE FUNCTION public.zz_closed_probe() RETURNS int LANGUAGE sql AS 'SELECT 1';
CREATE TABLE public.zz_closed_probe_tbl (id int);
CREATE SEQUENCE public.zz_closed_probe_seq;

SELECT pg_temp.assert(NOT has_function_privilege(r, 'public.zz_closed_probe()', 'EXECUTE'),
    'a new function starts closed to ' || r) FROM unnest(ARRAY['anon', 'authenticated']) r;
SELECT pg_temp.assert(NOT has_table_privilege(r, 'public.zz_closed_probe_tbl',
    'SELECT, INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER'),
    'a new table starts closed to ' || r) FROM unnest(ARRAY['anon', 'authenticated']) r;
SELECT pg_temp.assert(NOT has_sequence_privilege(r, 'public.zz_closed_probe_seq', 'USAGE, SELECT, UPDATE'),
    'a new sequence starts closed to ' || r) FROM unnest(ARRAY['anon', 'authenticated']) r;
SELECT pg_temp.assert(
    has_function_privilege('service_role', 'public.zz_closed_probe()', 'EXECUTE')
    AND has_table_privilege('service_role', 'public.zz_closed_probe_tbl', 'INSERT'),
    'the service role still reaches new objects');

DROP FUNCTION public.zz_closed_probe();
DROP TABLE public.zz_closed_probe_tbl;
DROP SEQUENCE public.zz_closed_probe_seq;

-- ── Every function that exists (extension functions aside) ───────────────────────

CREATE TEMP TABLE allowed (sig text PRIMARY KEY) ON COMMIT DROP;
INSERT INTO allowed VALUES
    ('agent_availability_self()'),
    ('agent_client_account_admin(uuid)'),
    ('agent_client_activity(uuid,integer)'),
    ('agent_client_companions(uuid)'),
    ('agent_client_conversations(uuid)'),
    ('agent_client_documents(uuid)'),
    ('agent_client_lead_origin(uuid)'),
    ('agent_client_merge_view(uuid,uuid,text)'),
    ('agent_client_notes(uuid)'),
    ('agent_client_overview(uuid)'),
    ('agent_client_roster_summary()'),
    ('agent_client_roster(client_status[],text[],text,integer,integer)'),
    ('agent_client_trips(uuid)'),
    ('agent_commission_cash_in()'),
    ('agent_commission_dashboard()'),
    ('agent_commission_forecast()'),
    ('agent_commission_import_candidates(uuid,uuid)'),
    ('agent_commission_import_rows(uuid)'),
    ('agent_commission_import(uuid)'),
    ('agent_commission_imports()'),
    ('agent_commission_ledger_summary()'),
    ('agent_commission_ledger_suppliers()'),
    ('agent_commission_ledger(commission_status[],uuid,uuid,date,date,integer,integer)'),
    ('agent_commission_line(uuid)'),
    ('agent_commission_monthly()'),
    ('agent_conversation_messages(uuid)'),
    ('agent_conversation(uuid)'),
    ('agent_export_history(integer)'),
    ('agent_inbox(integer)'),
    ('agent_kpis()'),
    ('agent_lead_messages(uuid)'),
    ('agent_lead(uuid)'),
    ('agent_leads()'),
    ('agent_message_merge_context(uuid,uuid,uuid)'),
    ('agent_message_summary()'),
    ('agent_message_target(uuid,uuid)'),
    ('agent_message_template(uuid)'),
    ('agent_message_templates(boolean)'),
    ('agent_message_threads(boolean,boolean,boolean,uuid,uuid,text,integer,integer)'),
    ('agent_payments_due(integer)'),
    ('agent_report_client_lifetime_value()'),
    ('agent_report_commission_by_supplier(text)'),
    ('agent_report_conversion_funnel(text)'),
    ('agent_report_lead_campaigns(text)'),
    ('agent_report_lead_sources(text)'),
    ('agent_report_period(text)'),
    ('agent_report_pipeline_months()'),
    ('agent_report_pipeline_stages()'),
    ('agent_report_revenue_by_month(text,text)'),
    ('agent_report_top_destinations(text)'),
    ('agent_settings_self()'),
    ('agent_suppliers()'),
    ('agent_template(uuid)'),
    ('agent_templates()'),
    ('agent_trip_activity(uuid)'),
    ('agent_trip_board(trip_status[],integer,integer)'),
    ('agent_trip_components(uuid)'),
    ('agent_trip_documents(uuid)'),
    ('agent_trip_itinerary_days(uuid)'),
    ('agent_trip_itinerary_meta(uuid)'),
    ('agent_trip_messages(uuid)'),
    ('agent_trip_open_commission(uuid)'),
    ('agent_trip_overview(uuid)'),
    ('agent_trip_payment_history(uuid)'),
    ('agent_trip_payments(uuid)'),
    ('agent_trip_roster_summary()'),
    ('agent_trip_roster(trip_status[],uuid,text,integer,integer)'),
    ('client_advisor_card()'),
    ('client_mark_conversation_read(uuid,timestamp with time zone)'),
    ('commission_ref_key(text)'),
    ('current_agent_id()'),
    ('current_client_mailing_address_id()'),
    ('current_platform_user()'),
    ('my_login_needs_password()');

CREATE TEMP TABLE ours ON COMMIT DROP AS
SELECT p.oid, p.oid::regprocedure::text AS sig
  FROM pg_proc p
 WHERE p.pronamespace = 'public'::regnamespace
   AND NOT EXISTS (SELECT 1 FROM pg_depend d
                    WHERE d.classid = 'pg_proc'::regclass AND d.objid = p.oid AND d.deptype = 'e');

SELECT pg_temp.assert(found IS NULL, 'no function is executable by anon: ' || coalesce(found, 'none'))
  FROM (SELECT string_agg(sig, ', ') AS found FROM ours
         WHERE has_function_privilege('anon', oid, 'EXECUTE')) x;
SELECT pg_temp.assert(found IS NULL,
    'no function outside the list is executable by authenticated: ' || coalesce(found, 'none'))
  FROM (SELECT string_agg(sig, ', ') AS found FROM ours
         WHERE has_function_privilege('authenticated', oid, 'EXECUTE')
           AND sig NOT IN (SELECT sig FROM allowed)) x;
-- The other direction keeps the list honest: a dropped or closed function comes off it.
SELECT pg_temp.assert(found IS NULL,
    'every function on the list exists and is executable by authenticated: ' || coalesce(found, 'none'))
  FROM (SELECT string_agg(a.sig, ', ') AS found FROM allowed a
         WHERE NOT EXISTS (SELECT 1 FROM ours o
                            WHERE o.sig = a.sig AND has_function_privilege('authenticated', o.oid, 'EXECUTE'))) x;

-- ── Every table ──────────────────────────────────────────────────────────────────

SELECT pg_temp.assert(found IS NULL, 'every public table has row security on: ' || coalesce(found, 'none'))
  FROM (SELECT string_agg(c.relname, ', ') AS found FROM pg_class c
         WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p')
           AND NOT c.relrowsecurity) x;

ROLLBACK;
