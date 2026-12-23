-- The client read policies return exactly the caller's rows, in the index-friendly shape
-- (20261222175239). The expected rows are worked out here as the owner with plain joins, not with
-- the policy's own expression.

\set ON_ERROR_STOP on

BEGIN;

\set jordan '''0195a2c0-1a00-7000-8000-000000000011'''
\set sam    '''0195a2c0-1a00-7000-8000-000000000012'''
\set gyasi  '''0195a2c0-1a00-7000-8000-000000000010'''
\set agent  '''0195a2c0-1a00-7000-8000-000000000001'''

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

-- Row ids a signed-in account sees in each client-readable table, collected as that account.
CREATE TEMP TABLE seen (who text, tbl text, id uuid) ON COMMIT DROP;
GRANT ALL ON seen TO authenticated;
CREATE TEMP TABLE tables (tbl text) ON COMMIT DROP;
GRANT SELECT ON tables TO authenticated;
INSERT INTO tables SELECT unnest(ARRAY[
    'address', 'client', 'companion', 'conversation', 'document', 'itinerary', 'itinerary_activity',
    'itinerary_day', 'message', 'message_attachment', 'payment_milestone', 'proposal', 'testimonial',
    'travel_document', 'travel_preference', 'trip', 'trip_component', 'account', 'platform_user']);

CREATE OR REPLACE FUNCTION pg_temp.look(who text, account uuid) RETURNS void LANGUAGE plpgsql AS $$
DECLARE t text;
BEGIN
    PERFORM set_config('request.jwt.claims', json_build_object(
        'sub', account, 'role', 'authenticated', 'aal', 'aal2')::text, true);
    SET LOCAL ROLE authenticated;
    FOR t IN SELECT tbl FROM tables LOOP
        EXECUTE format('INSERT INTO seen SELECT %L, %L, id FROM public.%I', who, t, t);
    END LOOP;
    RESET ROLE;
END;
$$;

-- Jordan holds the seed's trips. Sam takes over the finished one, with its published day by day
-- plan, and gets a payment and a thread. Jordan gets the rows the seed has none of. So no check
-- below runs over an empty set.
SELECT client_id AS jordan_client FROM public.platform_user WHERE account_id = :jordan \gset
SELECT client_id AS sam_client FROM public.platform_user WHERE account_id = :sam \gset
UPDATE public.trip SET client_id = :'sam_client'
 WHERE id = '0195a2c0-1a00-7000-8000-000000000044';
UPDATE public.itinerary SET published_at = coalesce(published_at, now())
 WHERE trip_id IN (SELECT id FROM public.trip WHERE client_id = :'sam_client');
INSERT INTO public.payment_milestone (id, trip_id, kind, label, amount_cents, currency, due_date)
SELECT public.uuid_v7(), t.id, 'deposit', 'Test deposit', 5000, 'USD', current_date + 30
  FROM public.trip t WHERE t.client_id = :'sam_client';
INSERT INTO public.conversation (id, client_id, agent_id, subject)
VALUES ('0c0a0000-0000-7000-8000-0000000000c1', :'sam_client', :agent, 'Sam thread');
INSERT INTO public.message (id, conversation_id, sender_user_id, sender_role, body, is_internal_note)
SELECT public.uuid_v7(), '0c0a0000-0000-7000-8000-0000000000c1',
       (SELECT id FROM public.platform_user WHERE account_id = :gyasi), 'agent', b, b = 'internal'
  FROM unnest(ARRAY['hello', 'internal']) b;
INSERT INTO public.companion (id, client_id, first_name, last_name, relationship)
VALUES (public.uuid_v7(), :'jordan_client', 'Alex', 'Hayes', 'Spouse');
INSERT INTO public.travel_preference (id, client_id) VALUES (public.uuid_v7(), :'jordan_client');
INSERT INTO public.travel_document (id, client_id, kind, issuing_country)
VALUES (public.uuid_v7(), :'jordan_client', 'passport', 'US');

CREATE TEMP TABLE expected ON COMMIT DROP AS
WITH who(who, account, client_id) AS (VALUES
    ('jordan', :jordan::uuid, :'jordan_client'::uuid), ('sam', :sam::uuid, :'sam_client'::uuid),
    ('advisor', :gyasi::uuid, NULL::uuid)),
trips AS (SELECT w.who, t.id FROM who w JOIN public.trip t USING (client_id)),
msgs AS (SELECT w.who, m.id FROM who w JOIN public.conversation c USING (client_id)
           JOIN public.message m ON m.conversation_id = c.id
          WHERE NOT m.is_internal_note AND m.archived_at IS NULL),
itins AS (SELECT t.who, i.id FROM trips t JOIN public.itinerary i ON i.trip_id = t.id WHERE i.published_at IS NOT NULL),
days AS (SELECT i.who, d.id FROM itins i JOIN public.itinerary_day d ON d.itinerary_id = i.id)
SELECT who, 'account' AS tbl, account AS id FROM who
UNION ALL SELECT w.who, 'platform_user', pu.id FROM who w JOIN public.platform_user pu ON pu.account_id = w.account
UNION ALL SELECT who, 'message', id FROM msgs
UNION ALL SELECT m.who, 'message_attachment', a.id FROM msgs m JOIN public.message_attachment a ON a.message_id = m.id
UNION ALL SELECT t.who, 'payment_milestone', p.id FROM trips t JOIN public.payment_milestone p ON p.trip_id = t.id
UNION ALL SELECT t.who, 'trip_component', c.id FROM trips t JOIN public.trip_component c ON c.trip_id = t.id WHERE c.archived_at IS NULL
UNION ALL SELECT t.who, 'proposal', p.id FROM trips t JOIN public.proposal p ON p.trip_id = t.id WHERE p.sent_at IS NOT NULL
UNION ALL SELECT who, 'itinerary', id FROM itins
UNION ALL SELECT who, 'itinerary_day', id FROM days
UNION ALL SELECT d.who, 'itinerary_activity', a.id FROM days d JOIN public.itinerary_activity a ON a.itinerary_day_id = d.id
UNION ALL SELECT DISTINCT w.who, 'document', d.id FROM who w JOIN public.document d
       ON d.client_id = w.client_id OR EXISTS (SELECT 1 FROM trips t WHERE t.who = w.who AND t.id = d.trip_id)
    WHERE d.archived_at IS NULL
      AND d.kind::text IN ('passport', 'visa', 'insurance_cert', 'supplier_confirmation', 'photo', 'pdf_itinerary');

SELECT pg_temp.look('jordan', :jordan);
SELECT pg_temp.look('sam', :sam);
SELECT pg_temp.look('advisor', :gyasi);

SELECT pg_temp.assert((SELECT count(DISTINCT tbl) FROM expected WHERE who = 'jordan') = 11,
    'fixture: Jordan has rows in all 11 tables whose policy changed');
SELECT pg_temp.assert((SELECT count(DISTINCT tbl) FROM expected WHERE who = 'sam') >= 7,
    'fixture: Sam has rows of his own in most of them');
SELECT pg_temp.assert(NOT EXISTS (
    (SELECT id FROM expected WHERE who = w AND tbl = t EXCEPT SELECT id FROM seen WHERE who = w AND tbl = t)
    UNION ALL
    (SELECT id FROM seen WHERE who = w AND tbl = t EXCEPT SELECT id FROM expected WHERE who = w AND tbl = t)),
    w || ' reads exactly the expected rows of ' || t)
  FROM unnest(ARRAY['jordan', 'sam', 'advisor']) w,
       (SELECT DISTINCT tbl AS t FROM expected) x
 ORDER BY t, w;

-- The shape. A list looked up inside IN (SELECT ...) is a filter on every row; an unwrapped
-- auth.uid() is a call on every row.
SELECT pg_temp.assert(NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'public' AND qual ~ 'IN \( SELECT'),
    'no policy filters with IN (SELECT ...)');
SELECT pg_temp.assert(NOT EXISTS (
    SELECT 1 FROM pg_policies WHERE schemaname = 'public'
       AND regexp_replace(qual, 'SELECT auth\.uid\(\)', '', 'g') ~ 'auth\.uid\(\)'),
    'every policy wraps auth.uid() in a sub-select');

ROLLBACK;
