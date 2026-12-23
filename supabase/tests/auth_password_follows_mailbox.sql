-- A password never outlives a change in which mailbox the login has proven (Data-Model §5.1.1,
-- 20261222175244): the first proof, an email change, a link to another client record before the
-- proof, and the one-time clean-up of the client logins that already existed.
--
-- Run against a freshly reset local database, the way CI does:
--     psql "$(supabase status -o json | jq -r .DB_URL)" -v ON_ERROR_STOP=1 \
--          -f supabase/tests/auth_password_follows_mailbox.sql
--
-- Every row is made here and rolled back at the end.

\set ON_ERROR_STOP on

BEGIN;

\set agent '''0195a2c0-1a00-7000-8000-000000000001'''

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

-- Each password is made when the suite runs; the label only says which one is meant.
CREATE TEMP TABLE pw_salt AS SELECT gen_random_uuid()::text AS salt;
GRANT SELECT ON pw_salt TO PUBLIC;
CREATE OR REPLACE FUNCTION pg_temp.pw(p_label text) RETURNS text LANGUAGE sql STABLE AS $$
    SELECT md5(salt || p_label) FROM pw_salt
$$;

-- What GoTrue writes at sign-up: an unconfirmed user. `p_password` NULL stores a NULL hash and
-- '' an empty one; both mean "no password" to GoTrue.
CREATE OR REPLACE FUNCTION pg_temp.signup(p_id uuid, p_email text, p_password text,
                                          p_provider text DEFAULT 'email')
RETURNS void LANGUAGE sql AS $$
    INSERT INTO auth.users (
        id, instance_id, aud, role, email, encrypted_password, email_confirmed_at,
        raw_app_meta_data, raw_user_meta_data, created_at, updated_at,
        confirmation_token, recovery_token, email_change_token_new, email_change
    ) VALUES (
        p_id, '00000000-0000-0000-0000-000000000000', 'authenticated', 'authenticated', p_email,
        CASE WHEN coalesce(p_password, '') = '' THEN p_password
             ELSE extensions.crypt(p_password, extensions.gen_salt('bf', 4)) END,
        NULL,
        jsonb_build_object('provider', p_provider, 'providers', jsonb_build_array(p_provider)),
        '{}'::jsonb, now(), now(), '', '', '', ''
    );
$$;

CREATE OR REPLACE FUNCTION pg_temp.confirm(p_id uuid) RETURNS void LANGUAGE sql AS $$
    UPDATE auth.users SET email_confirmed_at = now() WHERE id = p_id;
$$;

-- crypt() raises on an empty hash, so "no password" is answered before it is asked.
CREATE OR REPLACE FUNCTION pg_temp.password_works(p_id uuid, p_password text)
RETURNS boolean LANGUAGE sql AS $$
    SELECT CASE WHEN coalesce(u.encrypted_password, '') = '' THEN false
                ELSE u.encrypted_password = extensions.crypt(p_password, u.encrypted_password) END
      FROM auth.users u WHERE u.id = p_id;
$$;

-- A signed-in session, and how many a login has.
CREATE OR REPLACE FUNCTION pg_temp.open_session(p_id uuid) RETURNS void LANGUAGE sql AS $$
    INSERT INTO auth.sessions (id, user_id, created_at, updated_at) VALUES (gen_random_uuid(), p_id, now(), now());
$$;
CREATE OR REPLACE FUNCTION pg_temp.sessions(p_id uuid) RETURNS bigint LANGUAGE sql AS $$
    SELECT count(*) FROM auth.sessions WHERE user_id = p_id;
$$;
CREATE OR REPLACE FUNCTION pg_temp.set_password(p_id uuid, p_password text) RETURNS void LANGUAGE sql AS $$
    UPDATE auth.users SET encrypted_password = extensions.crypt(p_password, extensions.gen_salt('bf', 4))
     WHERE id = p_id;
$$;

CREATE OR REPLACE FUNCTION pg_temp.client_of(p_id uuid) RETURNS uuid LANGUAGE sql AS $$
    SELECT client_id FROM public.platform_user WHERE account_id = p_id;
$$;

INSERT INTO public.client (id, agent_id, first_name, last_name, email) VALUES
    ('0c01a000-0000-7000-8000-0000000000a1', :agent, 'Ines',  'Okoro',   'one.match@example.com'),
    ('0c01a000-0000-7000-8000-0000000000a2', :agent, 'Dana',  'Reyes',   'two.match@example.com'),
    ('0c01a000-0000-7000-8000-0000000000a3', :agent, 'Dana',  'Reyes-B', 'two.match@example.com'),
    ('0c01a000-0000-7000-8000-0000000000a4', :agent, 'Tariq', 'Bell',    'social.null@example.com'),
    ('0c01a000-0000-7000-8000-0000000000a5', :agent, 'Lena',  'Voss',    'social.empty@example.com'),
    ('0c01a000-0000-7000-8000-0000000000a6', :agent, 'Omar',  'Quist',   'invited@example.com');

-- ── One match: linked, and the earlier password is gone ──────────────────────────

SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000b1', 'one.match@example.com', pg_temp.pw('before-confirm-11'));
SELECT pg_temp.assert(pg_temp.password_works('0c01a000-0000-7000-8000-0000000000b1', pg_temp.pw('before-confirm-11')),
    'fixture: the sign-up starts with a password that matches');
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000b1');
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b1') = '0c01a000-0000-7000-8000-0000000000a1',
    'a confirmed sign-up is still linked to the one record with its email');
SELECT pg_temp.assert(
    NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000b1', pg_temp.pw('before-confirm-11')),
    'a password set before the email was confirmed stops working once the login is linked');
SELECT pg_temp.assert(
    (SELECT encrypted_password = '' AND email_confirmed_at IS NOT NULL FROM auth.users
      WHERE id = '0c01a000-0000-7000-8000-0000000000b1'),
    'the login is confirmed and simply has no password');

-- A password chosen afterwards is the traveler's own and stays.
UPDATE auth.users SET encrypted_password = extensions.crypt(pg_temp.pw('after-confirm-22'), extensions.gen_salt('bf', 4))
 WHERE id = '0c01a000-0000-7000-8000-0000000000b1';
UPDATE auth.users SET last_sign_in_at = now(), email_confirmed_at = now()
 WHERE id = '0c01a000-0000-7000-8000-0000000000b1';
SELECT pg_temp.assert(pg_temp.password_works('0c01a000-0000-7000-8000-0000000000b1', pg_temp.pw('after-confirm-22')),
    'a password set after the confirmation is kept, later sign-ins included');

-- ── No match, and two: nothing is linked, and the password goes all the same ─────

SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000b2', 'no.match@example.com', pg_temp.pw('own-choice-33'));
SELECT pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b2') AS own_client \gset
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000b2');
SELECT pg_temp.assert(NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000b2', pg_temp.pw('own-choice-33')),
    'R1: the first proof clears the password with no record to link');
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b2') = :'own_client'::uuid,
    'a sign-up that matches no record keeps its own');

SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000b3', 'two.match@example.com', pg_temp.pw('own-choice-44'));
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000b3');
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b3') NOT IN
        ('0c01a000-0000-7000-8000-0000000000a2', '0c01a000-0000-7000-8000-0000000000a3')
    AND NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000b3', pg_temp.pw('own-choice-44')),
    'R1: two matching records: linked to neither, password cleared');

-- ── The only match is already claimed: not linked, and its owner is untouched ─────

UPDATE public.client SET email = 'claimed@example.com' WHERE id = '0c01a000-0000-7000-8000-0000000000a1';
SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000b4', 'claimed@example.com', pg_temp.pw('own-choice-55'));
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000b4');
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b4') <> '0c01a000-0000-7000-8000-0000000000a1'
    AND NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000b4', pg_temp.pw('own-choice-55')),
    'a claimed record is not linked again, and the new sign-up''s password is cleared');
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b1') = '0c01a000-0000-7000-8000-0000000000a1'
    AND pg_temp.password_works('0c01a000-0000-7000-8000-0000000000b1', pg_temp.pw('after-confirm-22')),
    'the login that already holds the record is untouched');

-- ── Social sign-ins have no password: linking works with NULL and with '' ────────

SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000b5', 'social.null@example.com', NULL, 'google');
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000b5');
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b5') = '0c01a000-0000-7000-8000-0000000000a4'
    AND (SELECT coalesce(encrypted_password, '') = '' FROM auth.users
          WHERE id = '0c01a000-0000-7000-8000-0000000000b5'),
    'a Google sign-in with a NULL password is linked');
SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000b6', 'social.empty@example.com', '', 'google');
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000b6');
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b6') = '0c01a000-0000-7000-8000-0000000000a5'
    AND (SELECT encrypted_password = '' FROM auth.users
          WHERE id = '0c01a000-0000-7000-8000-0000000000b6'),
    'a Google sign-in with an empty password is linked');

-- ── An advisor's invite: bound, accepted, and the password set on acceptance stays ─

SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000b7', 'invited@example.com', '');
UPDATE auth.users SET invited_at = now() WHERE id = '0c01a000-0000-7000-8000-0000000000b7';
SELECT pg_temp.assert(public.account_admin_bind_invite(
    :agent, (SELECT id FROM public.platform_user WHERE agent_id = :agent LIMIT 1), public.uuid_v7(),
    '0c01a000-0000-7000-8000-0000000000a6', '0c01a000-0000-7000-8000-0000000000b7') = 'bound',
    'an advisor invite still binds');
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000b7');
UPDATE auth.users SET encrypted_password = extensions.crypt(pg_temp.pw('invited-own-66'), extensions.gen_salt('bf', 4))
 WHERE id = '0c01a000-0000-7000-8000-0000000000b7';
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b7') = '0c01a000-0000-7000-8000-0000000000a6'
    AND pg_temp.password_works('0c01a000-0000-7000-8000-0000000000b7', pg_temp.pw('invited-own-66')),
    'an accepted invite keeps its record and the password set on acceptance');

-- The first proof clears an invited login's password as well. Set after the binding, so that only
-- the proof itself can clear it.
INSERT INTO public.client (id, agent_id, first_name, last_name, email) VALUES
    ('0c01a000-0000-7000-8000-0000000000a8', :agent, 'Ravi', 'Stone', 'invited.two@example.com');
SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000b9', 'invited.two@example.com', '');
UPDATE auth.users SET invited_at = now() WHERE id = '0c01a000-0000-7000-8000-0000000000b9';
SELECT pg_temp.assert(public.account_admin_bind_invite(
    :agent, (SELECT id FROM public.platform_user WHERE agent_id = :agent LIMIT 1), public.uuid_v7(),
    '0c01a000-0000-7000-8000-0000000000a8', '0c01a000-0000-7000-8000-0000000000b9') = 'bound',
    'fixture: a second invite binds');
SELECT pg_temp.set_password('0c01a000-0000-7000-8000-0000000000b9', pg_temp.pw('before-accept'));
SELECT pg_temp.open_session('0c01a000-0000-7000-8000-0000000000b9');
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000b9');
SELECT pg_temp.assert(
    NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000b9', pg_temp.pw('before-accept'))
    AND pg_temp.sessions('0c01a000-0000-7000-8000-0000000000b9') = 0
    AND pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b9') = '0c01a000-0000-7000-8000-0000000000a8',
    'R1: the first proof of an invited login clears its password and keeps its record');

-- ── R1 for advisors and admins ───────────────────────────────────────────────────

CREATE OR REPLACE FUNCTION pg_temp.first_proof_clears(p_account uuid, p_role public.user_role)
RETURNS boolean LANGUAGE plpgsql AS $$
BEGIN
    UPDATE public.platform_user SET role = p_role WHERE account_id = p_account;
    UPDATE auth.users SET email_confirmed_at = NULL WHERE id = p_account;
    PERFORM pg_temp.set_password(p_account, pg_temp.pw(p_role::text));
    PERFORM pg_temp.confirm(p_account);
    RETURN (SELECT role FROM public.platform_user WHERE account_id = p_account) = p_role
       AND NOT pg_temp.password_works(p_account, pg_temp.pw(p_role::text));
END;
$$;
SELECT account_id AS staff FROM public.platform_user WHERE agent_id = :agent LIMIT 1 \gset
SELECT pg_temp.assert(pg_temp.first_proof_clears(:'staff', 'admin'), 'R1: the first proof clears an admin''s password');
SELECT pg_temp.assert(pg_temp.first_proof_clears(:'staff', 'agent'), 'R1: the first proof clears an advisor''s password');

-- ── A login that does not exist is an error, never a quiet yes ───────────────────

CREATE OR REPLACE FUNCTION pg_temp.refuses_unknown() RETURNS boolean LANGUAGE plpgsql AS $$
BEGIN
    PERFORM public.clear_login_password(gen_random_uuid());
    RETURN false;
EXCEPTION WHEN raise_exception THEN
    RETURN SQLERRM LIKE 'clear_login_password: no login %';
END;
$$;
SELECT pg_temp.assert(pg_temp.refuses_unknown(), 'clearing a login that does not exist raises');

-- ── The role that owns the functions sees every row ──────────────────────────────

CREATE ROLE zz_rls_member NOLOGIN;
CREATE ROLE zz_rls_bypass NOLOGIN BYPASSRLS;
CREATE TABLE pg_temp.rls_off (id int);
CREATE TABLE pg_temp.rls_on (id int);
ALTER TABLE pg_temp.rls_on ENABLE ROW LEVEL SECURITY;
CREATE TABLE pg_temp.rls_forced (id int);
ALTER TABLE pg_temp.rls_forced ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
SELECT pg_temp.assert(NOT public.role_sees_every_row('zz_rls_member', t::regclass), 'a role that cannot bypass is refused on ' || t)
  FROM unnest(ARRAY['auth.users', 'auth.sessions', 'auth.identities', 'auth.mfa_factors', 'pg_temp.rls_on', 'pg_temp.rls_forced']) t;
SELECT pg_temp.assert(public.role_sees_every_row('zz_rls_bypass', t::regclass), 'a role that bypasses is accepted on ' || t)
  FROM unnest(ARRAY['auth.users', 'pg_temp.rls_on', 'pg_temp.rls_forced']) t;
SELECT pg_temp.assert(public.role_sees_every_row('zz_rls_member', 'pg_temp.rls_off'), 'with row level security off, any role is accepted');
SELECT pg_temp.assert(public.role_sees_every_row('supabase_auth_admin', 'auth.users'), 'the table''s owner is accepted when it is not forced');
GRANT CREATE ON SCHEMA public TO zz_rls_member;
GRANT zz_rls_member TO CURRENT_USER;
CREATE TABLE public.zz_rls_owned (id int);
ALTER TABLE public.zz_rls_owned ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE public.zz_rls_owned OWNER TO zz_rls_member;
SELECT pg_temp.assert(NOT public.role_sees_every_row('zz_rls_member', 'public.zz_rls_owned'), 'the owner is refused when it is forced');
SELECT pg_temp.assert(public.role_sees_every_row(pg_get_userbyid(p.proowner), t::regclass),
           p.proname || ' sees every row of ' || t)
  FROM pg_proc p, unnest(ARRAY['auth.users', 'auth.sessions', 'auth.identities', 'auth.mfa_factors']) t
 WHERE p.pronamespace = 'public'::regnamespace
   AND p.proname IN ('clear_login_password', 'clear_unproven_login_password', 'handle_user_email_confirmed',
                     'handle_login_linked_to_client', 'handle_user_email_changed',
                     'my_login_needs_password', 'clear_existing_client_passwords');

-- ── R5: a record typed in another letter case is the same email ──────────────────

INSERT INTO public.client (id, agent_id, first_name, last_name, email) VALUES
    ('0c01a000-0000-7000-8000-0000000000a7', :agent, 'Priya', 'Nair', 'Letter.Case@Example.com');
SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000b8', 'letter.case@example.com', pg_temp.pw('before-confirm-77'));
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000b8');
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000b8') = '0c01a000-0000-7000-8000-0000000000a7'
    AND NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000b8', pg_temp.pw('before-confirm-77')),
    'R5: the record is linked whatever its letter case, password cleared');

-- ── R4: linked by a merge or an invite code, before the proof and after it ───────

INSERT INTO public.client (id, agent_id, first_name, last_name, email) VALUES
    ('0c01a000-0000-7000-8000-0000000000c1', :agent, 'Noor', 'Haddad', 'merge.before@example.com'),
    ('0c01a000-0000-7000-8000-0000000000c2', :agent, 'Sam',  'Ito',    'merge.after.old@example.com'),
    ('0c01a000-0000-7000-8000-0000000000c3', :agent, 'Rosa', 'Lind',   'code.old@example.com');

CREATE OR REPLACE FUNCTION pg_temp.merge_into(p_keep uuid, p_account uuid) RETURNS text LANGUAGE sql AS $$
    SELECT public.account_admin_merge_clients(k.agent_id,
               (SELECT id FROM public.platform_user WHERE agent_id = k.agent_id LIMIT 1), public.uuid_v7(),
               k.id, r.id, k.version, r.version, '{}'::jsonb, NULL) ->> 'outcome'
      FROM public.client k, public.client r
     WHERE k.id = p_keep AND r.id = pg_temp.client_of(p_account);
$$;

SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000d1', 'merge.before@example.com', pg_temp.pw('before-merge-88'));
SELECT pg_temp.open_session('0c01a000-0000-7000-8000-0000000000d1');
SELECT pg_temp.assert(pg_temp.merge_into('0c01a000-0000-7000-8000-0000000000c1',
    '0c01a000-0000-7000-8000-0000000000d1') = 'merged', 'fixture: a merge moves an unproven login');
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000d1') = '0c01a000-0000-7000-8000-0000000000c1'
    AND NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000d1', pg_temp.pw('before-merge-88'))
    AND pg_temp.sessions('0c01a000-0000-7000-8000-0000000000d1') = 0,
    'R4: a merge that moves an unproven login clears its password and ends its sessions');

SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000d2', 'merge.after@example.com', pg_temp.pw('before-proof-89'));
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000d2');
SELECT pg_temp.set_password('0c01a000-0000-7000-8000-0000000000d2', pg_temp.pw('after-proof-90'));
SELECT pg_temp.open_session('0c01a000-0000-7000-8000-0000000000d2');
SELECT pg_temp.assert(pg_temp.merge_into('0c01a000-0000-7000-8000-0000000000c2',
    '0c01a000-0000-7000-8000-0000000000d2') = 'merged', 'fixture: a merge moves a proven login');
SELECT pg_temp.assert(
    NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000d2', pg_temp.pw('before-proof-89'))
    AND pg_temp.password_works('0c01a000-0000-7000-8000-0000000000d2', pg_temp.pw('after-proof-90'))
    AND pg_temp.sessions('0c01a000-0000-7000-8000-0000000000d2') = 1,
    'a merge after the proof leaves the password the person chose, and their session');

-- onboarding-connect redeems a code with this one update, as the service role.
SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000d3', 'code.new@example.com', pg_temp.pw('before-code-91'));
SELECT pg_temp.open_session('0c01a000-0000-7000-8000-0000000000d3');
SET LOCAL ROLE service_role;
UPDATE public.platform_user SET client_id = '0c01a000-0000-7000-8000-0000000000c3'
 WHERE account_id = '0c01a000-0000-7000-8000-0000000000d3';
RESET ROLE;
SELECT pg_temp.assert(
    pg_temp.client_of('0c01a000-0000-7000-8000-0000000000d3') = '0c01a000-0000-7000-8000-0000000000c3'
    AND NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000d3', pg_temp.pw('before-code-91'))
    AND pg_temp.sessions('0c01a000-0000-7000-8000-0000000000d3') = 0,
    'R4: an invite code that links an unproven login clears its password and ends its sessions');

-- ── R2: another email, another mailbox ───────────────────────────────────────────

SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000d4', 'first.home@example.com', NULL);
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000d4');
SELECT pg_temp.set_password('0c01a000-0000-7000-8000-0000000000d4', pg_temp.pw('first-home-92'));
SELECT pg_temp.open_session('0c01a000-0000-7000-8000-0000000000d4');
INSERT INTO auth.identities (id, provider_id, user_id, identity_data, provider, created_at, updated_at) VALUES
    (gen_random_uuid(), 'd4', '0c01a000-0000-7000-8000-0000000000d4', '{}', 'email', now(), now()),
    (gen_random_uuid(), 'd4-g', '0c01a000-0000-7000-8000-0000000000d4', '{}', 'google', now(), now()),
    (gen_random_uuid(), 'd4-o', '0c01a000-0000-7000-8000-0000000000d4', '{}', 'other', now(), now()),
    (gen_random_uuid(), 'd2-g', '0c01a000-0000-7000-8000-0000000000d2', '{}', 'google', now(), now());
INSERT INTO auth.mfa_factors (id, user_id, factor_type, status, created_at, updated_at) VALUES
    (gen_random_uuid(), '0c01a000-0000-7000-8000-0000000000d4', 'totp', 'verified', now(), now());
CREATE OR REPLACE FUNCTION pg_temp.ways_in(p_id uuid) RETURNS text LANGUAGE sql AS $$
    SELECT coalesce(string_agg(provider, ',' ORDER BY provider), '') FROM auth.identities WHERE user_id = p_id;
$$;
UPDATE auth.users SET email = 'First.Home@example.com' WHERE id = '0c01a000-0000-7000-8000-0000000000d4';
SELECT pg_temp.assert(
    pg_temp.password_works('0c01a000-0000-7000-8000-0000000000d4', pg_temp.pw('first-home-92'))
    AND pg_temp.sessions('0c01a000-0000-7000-8000-0000000000d4') = 1
    AND pg_temp.ways_in('0c01a000-0000-7000-8000-0000000000d4') = 'email,google,other',
    'the same address in another letter case changes nothing');
UPDATE auth.users SET email = 'second.home@example.com' WHERE id = '0c01a000-0000-7000-8000-0000000000d4';
SELECT pg_temp.assert(
    NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000d4', pg_temp.pw('first-home-92'))
    AND pg_temp.sessions('0c01a000-0000-7000-8000-0000000000d4') = 0,
    'R2: a changed email clears the password and ends the sessions');
SELECT pg_temp.assert(pg_temp.ways_in('0c01a000-0000-7000-8000-0000000000d4') = 'email',
    'R2: a changed email removes the identities other than email');
SELECT pg_temp.assert((SELECT count(*) FROM auth.mfa_factors WHERE user_id = '0c01a000-0000-7000-8000-0000000000d4') = 1,
    'R2: a changed email keeps the MFA factor');
SELECT pg_temp.assert(pg_temp.ways_in('0c01a000-0000-7000-8000-0000000000d2') = 'google',
    'R2: another login''s identities are untouched');

-- ── Does my login need a password? ───────────────────────────────────────────────

-- New functions start closed to authenticated (20261222175234), this suite's own included.
ALTER DEFAULT PRIVILEGES GRANT EXECUTE ON FUNCTIONS TO authenticated;
CREATE OR REPLACE FUNCTION pg_temp.asks(p_id uuid) RETURNS boolean LANGUAGE plpgsql AS $$
DECLARE v boolean;
BEGIN
    PERFORM set_config('request.jwt.claims', json_build_object('sub', p_id, 'role', 'authenticated')::text, true);
    SET LOCAL ROLE authenticated;
    v := public.my_login_needs_password();
    RESET ROLE;
    RETURN v;
END;
$$;
INSERT INTO auth.identities (id, provider_id, user_id, identity_data, provider, created_at, updated_at) VALUES
    (gen_random_uuid(), 'd2', '0c01a000-0000-7000-8000-0000000000d2', '{}', 'email', now(), now()),
    (gen_random_uuid(), 'b5', '0c01a000-0000-7000-8000-0000000000b5', '{}', 'google', now(), now());
SELECT pg_temp.assert(pg_temp.asks('0c01a000-0000-7000-8000-0000000000d4'), 'an email login with no password needs one');
SELECT pg_temp.assert(NOT pg_temp.asks('0c01a000-0000-7000-8000-0000000000d2'), 'one that has a password does not');
SELECT pg_temp.assert(NOT pg_temp.asks('0c01a000-0000-7000-8000-0000000000b5'), 'a Google only login does not');
SELECT pg_temp.assert(pg_temp.asks('0c01a000-0000-7000-8000-0000000000d1'), 'a login with no identity and no password needs one');
SELECT pg_temp.assert(NOT pg_temp.asks(gen_random_uuid()), 'an unknown caller gets no');
SELECT pg_temp.assert(NOT has_function_privilege(r, f, 'EXECUTE'), f || ' is closed to ' || r)
  FROM unnest(ARRAY['anon', 'authenticated', 'service_role']) r,
       unnest(ARRAY['public.clear_login_password(uuid)', 'public.clear_unproven_login_password(uuid)',
                    'public.clear_existing_client_passwords()', 'public.role_sees_every_row(name, regclass)']) f;

-- ── R3: the clean-up of the logins that already existed ──────────────────────────

SELECT pg_temp.signup('0c01a000-0000-7000-8000-0000000000e1', 'old.client@example.com', NULL);
SELECT pg_temp.confirm('0c01a000-0000-7000-8000-0000000000e1');
SELECT pg_temp.set_password('0c01a000-0000-7000-8000-0000000000e1', pg_temp.pw('old-client-93'));
SELECT pg_temp.open_session('0c01a000-0000-7000-8000-0000000000e1');
SELECT account_id AS advisor FROM public.platform_user WHERE agent_id = :agent LIMIT 1 \gset
SELECT pg_temp.set_password(:'advisor', pg_temp.pw('advisor-own-94'));
SELECT pg_temp.open_session(:'advisor');
SELECT pg_temp.sessions(:'advisor') AS advisor_sessions \gset
SELECT count(*) AS identities_before FROM auth.identities \gset
SELECT count(*) AS factors_before FROM auth.mfa_factors \gset
SELECT * FROM public.clear_existing_client_passwords() \gset
SELECT pg_temp.assert(:cleared >= 1, 'R3: the clean-up reports the logins it cleared');
SELECT pg_temp.assert(:with_other_identity = (SELECT count(DISTINCT pu.id) FROM public.platform_user pu
    JOIN auth.identities i ON i.user_id = pu.account_id WHERE pu.role = 'client' AND i.provider <> 'email')
    AND :with_other_identity >= 2, 'R3: it counts client logins with another identity');
SELECT pg_temp.assert(:with_mfa = (SELECT count(DISTINCT pu.id) FROM public.platform_user pu
    JOIN auth.mfa_factors f ON f.user_id = pu.account_id WHERE pu.role = 'client')
    AND :with_mfa >= 1, 'R3: it counts client logins with an MFA factor');
SELECT pg_temp.assert((SELECT count(*) FROM auth.identities) = :identities_before
    AND (SELECT count(*) FROM auth.mfa_factors) = :factors_before, 'R3: it removes no identity and no factor');
SELECT pg_temp.assert(
    NOT pg_temp.password_works('0c01a000-0000-7000-8000-0000000000e1', pg_temp.pw('old-client-93'))
    AND pg_temp.sessions('0c01a000-0000-7000-8000-0000000000e1') = 0,
    'R3: a client''s password is cleared and their sessions are over');
SELECT pg_temp.assert(
    pg_temp.password_works(:'advisor', pg_temp.pw('advisor-own-94')) AND pg_temp.sessions(:'advisor') = :advisor_sessions,
    'R3: an advisor''s password and sessions are not touched');
SELECT pg_temp.assert(NOT EXISTS (
    SELECT 1 FROM auth.users u JOIN public.platform_user pu ON pu.account_id = u.id
     WHERE pu.role = 'client' AND coalesce(u.encrypted_password, '') <> ''), 'R3: no client login is left with one');
SELECT pg_temp.assert((SELECT cleared FROM public.clear_existing_client_passwords()) = 0, 'R3: a second run finds nothing');

ROLLBACK;
