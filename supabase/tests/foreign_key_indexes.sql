-- Foreign keys on tables that grow have an index that starts with the key
-- (20261222175240). A partial index counts only when its condition is "key IS NOT NULL".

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

CREATE TEMP TABLE wanted (tbl text, col text) ON COMMIT DROP;
INSERT INTO wanted VALUES
    ('client_note', 'client_id'),
    ('itinerary_activity', 'itinerary_day_id'),
    ('itinerary_activity', 'component_id'),
    ('message', 'sender_user_id'),
    ('trip_component', 'supplier_id'),
    ('commission', 'component_id'),
    ('commission', 'import_id'),
    ('document', 'owner_user_id'),
    ('travel_document', 'companion_id'),
    ('travel_document', 'document_id'),
    ('testimonial', 'trip_id'),
    ('push_outbox', 'conversation_id'),
    ('push_outbox', 'latest_message_id'),
    ('push_outbox', 'lead_id'),
    ('push_outbox', 'trip_id'),
    ('email_outbox', 'client_user_id'),
    ('email_outbox', 'conversation_id'),
    ('email_outbox', 'latest_message_id'),
    ('email_token', 'client_user_id'),
    ('email_token', 'conversation_id'),
    ('agent_alert_email', 'conversation_id'),
    ('agent_alert_email', 'lead_id'),
    ('agent_alert_email', 'trip_id'),
    ('agent_auto_reply', 'conversation_id'),
    ('agent_auto_reply', 'message_id'),
    ('inbound_email', 'message_id');

SELECT pg_temp.assert(NOT EXISTS (
    SELECT 1 FROM wanted w
     WHERE NOT EXISTS (
        SELECT 1 FROM pg_constraint k
          JOIN pg_attribute a ON a.attrelid = k.conrelid AND k.conkey = ARRAY[a.attnum]
         WHERE k.contype = 'f' AND k.conrelid = ('public.' || w.tbl)::regclass AND a.attname = w.col)),
    'every column listed here really is a foreign key');

SELECT pg_temp.assert(missing IS NULL, 'no listed foreign key lacks an index: ' || coalesce(missing, 'none'))
  FROM (
    SELECT string_agg(w.tbl || '.' || w.col, ', ') AS missing FROM wanted w
     WHERE NOT EXISTS (
        SELECT 1 FROM pg_index i
          JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = i.indkey[0]
         WHERE i.indrelid = ('public.' || w.tbl)::regclass AND i.indisvalid AND a.attname = w.col
           AND (i.indpred IS NULL
                OR pg_get_expr(i.indpred, i.indrelid) = '(' || w.col || ' IS NOT NULL)'))) m;

ROLLBACK;
