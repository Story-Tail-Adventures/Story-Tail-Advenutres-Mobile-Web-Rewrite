-- A locked account reads nothing, even with a token issued before the lock (20261222175231).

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

SELECT pg_temp.look('before', :jordan);
SELECT pg_temp.assert(NOT EXISTS (
    SELECT 1 FROM tables t WHERE NOT EXISTS (SELECT 1 FROM seen s WHERE s.who = 'before' AND s.tbl = t.tbl)),
    'fixture: before the lock Jordan sees rows in all 19 tables');

SELECT pg_temp.assert(public.account_admin_set_lock(
    p_agent_id => :agent, p_actor_user_id => (SELECT id FROM public.platform_user WHERE account_id = :gyasi),
    p_audit_id => public.uuid_v7(), p_client_id => :'jordan_client', p_lock => true,
    p_reason => 'test lock') IS NOT NULL, 'fixture: the lock call went through');
SELECT pg_temp.assert((SELECT locked_at IS NOT NULL FROM public.account WHERE id = :jordan),
    'fixture: the account is locked');

SELECT pg_temp.look('locked', :jordan);
SELECT pg_temp.assert(tbls IS NULL, 'a locked account reads no rows of its own: ' || coalesce(tbls, 'none'))
  FROM (SELECT string_agg(DISTINCT tbl, ', ') AS tbls FROM seen
         WHERE who = 'locked' AND tbl NOT IN ('account', 'platform_user')) x;
SELECT pg_temp.assert((SELECT count(*) FROM seen WHERE who = 'locked') = 2,
    'its own account and user rows stay readable, so an app can tell it is locked');

-- The two functions a client may call.
CREATE TEMP TABLE called (card jsonb, marked boolean) ON COMMIT DROP;
GRANT ALL ON called TO authenticated;
UPDATE public.conversation SET client_unread_count = 1 WHERE client_id = :'jordan_client';
SELECT id AS thread FROM public.conversation WHERE client_id = :'jordan_client' LIMIT 1 \gset
SET LOCAL ROLE authenticated;
INSERT INTO called SELECT public.client_advisor_card(),
                          public.client_mark_conversation_read(:'thread', now() + interval '1 day');
RESET ROLE;
SELECT pg_temp.assert((SELECT card IS NULL AND NOT marked FROM called),
    'a locked account gets no advisor card and cannot mark a thread read');

SELECT pg_temp.look('other', :sam);
SELECT pg_temp.assert((SELECT count(*) FROM seen WHERE who = 'other' AND tbl IN ('client', 'trip', 'message')) >= 3,
    'another client is not affected');

UPDATE public.account SET locked_at = NULL, locked_reason = NULL WHERE id = :jordan;
SELECT pg_temp.look('unlocked', :jordan);
SELECT pg_temp.assert(NOT EXISTS (
    (SELECT tbl, id FROM seen WHERE who = 'before' EXCEPT SELECT tbl, id FROM seen WHERE who = 'unlocked')
    UNION ALL
    (SELECT tbl, id FROM seen WHERE who = 'unlocked' EXCEPT SELECT tbl, id FROM seen WHERE who = 'before')),
    'unlocking gives back exactly the same rows');

-- Once per statement, never once per row: no policy calls the helper outside a sub-select.
SELECT pg_temp.assert(NOT EXISTS (
    SELECT 1 FROM pg_policies WHERE schemaname = 'public'
       AND regexp_replace(qual, 'FROM current_platform_user\(\)', '', 'g') ~ 'current_platform_user\('
       AND regexp_replace(regexp_replace(qual, 'FROM current_platform_user\(\)', '', 'g'),
                          'current_platform_user\(id, ', '', 'g') ~ 'current_platform_user\('),
    'every policy reads current_platform_user() from a sub-select');

ROLLBACK;
