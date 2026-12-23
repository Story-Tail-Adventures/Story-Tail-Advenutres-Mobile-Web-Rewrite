-- A password never outlives a change in which mailbox the login has proven.
--
-- Source of truth: docs/Data-Model.md §5.1.1.
--
--   1. The first time a login's email is proven, by any route, its password is cleared. The
--      person is signed in by that link and chooses a password then (Screen 2.1.5).
--   2. When a login's email changes to another address, its password is cleared, its sessions
--      end, and every sign-in identity other than 'email' is removed. MFA factors stay.
--   3. When a login whose email is not proven yet is pointed at another client record, the same
--      happens right then. One trigger on platform_user covers every place that does it: the
--      match at confirmation, a merge, and an invite code.
--   4. Every client login that had a password before today has it cleared once.
--
-- The match at confirmation also ignores letter case now.

BEGIN;

-- These functions write `auth` as their owner. If this role could not, the first traveler to
-- confirm would find out, so find out here instead: the grants, and row level security, which
-- hides rows without an error. Any gap stops the migration before it changes anything.

-- The same rule Postgres applies: security off, or a role with BYPASSRLS, or a superuser, or the
-- table's owner (a member of the owning role counts) when security is not forced on owners.
CREATE FUNCTION public.role_sees_every_row(p_role name, p_table regclass)
RETURNS boolean
LANGUAGE sql
STABLE
SET search_path = pg_catalog, pg_temp
AS $$
    SELECT NOT c.relrowsecurity
        OR r.rolsuper
        OR r.rolbypassrls
        OR (NOT c.relforcerowsecurity AND pg_has_role(r.oid, c.relowner, 'USAGE'))
      FROM pg_class c, pg_roles r
     WHERE c.oid = p_table AND r.rolname = p_role;
$$;

COMMENT ON FUNCTION public.role_sees_every_row(name, regclass) IS
    'Whether row level security hides nothing in this table from this role. The preflight of '
    '20261222175244 asks it about the role that owns the functions. Data-Model §5.1.1.';

DO $$
DECLARE
    v_missing text;
    v_owner   name;
BEGIN
    -- Replacing a function keeps its owner, so the one that already exists must be this role's.
    SELECT pg_get_userbyid(proowner) INTO v_owner
      FROM pg_proc WHERE oid = 'public.handle_user_email_confirmed()'::regprocedure;
    IF v_owner IS DISTINCT FROM current_user THEN
        RAISE EXCEPTION 'handle_user_email_confirmed() belongs to %, not to %, which runs this migration',
            v_owner, current_user;
    END IF;

    SELECT string_agg(t || ' ' || p, ', ') INTO v_missing
      FROM (VALUES ('auth.users', 'SELECT'), ('auth.users', 'UPDATE'), ('auth.users', 'TRIGGER'),
                   ('auth.sessions', 'SELECT'), ('auth.sessions', 'DELETE'),
                   ('auth.identities', 'SELECT'), ('auth.identities', 'DELETE'),
                   ('auth.mfa_factors', 'SELECT')) AS need(t, p)
     WHERE NOT has_table_privilege(current_user, t, p);
    IF v_missing IS NOT NULL THEN
        RAISE EXCEPTION '% is missing a privilege this migration needs: %', current_user, v_missing;
    END IF;

    SELECT string_agg(t, ', ') INTO v_missing
      FROM unnest(ARRAY['auth.users', 'auth.sessions', 'auth.identities', 'auth.mfa_factors']) AS t
     WHERE public.role_sees_every_row(current_user, t::regclass) IS NOT TRUE;
    IF v_missing IS NOT NULL THEN
        RAISE EXCEPTION 'row level security hides rows from % in: %. It needs BYPASSRLS; nothing was changed',
            current_user, v_missing;
    END IF;
END $$;

-- ─────────────────────────────────────────────────────────────────────────────
-- 1. The shared helpers
-- ─────────────────────────────────────────────────────────────────────────────

-- '' is what GoTrue itself stores for a login without a password. Raises rather than returning
-- quietly when there is no such login, so whatever called it does not go on.
CREATE FUNCTION public.clear_login_password(p_account_id uuid)
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
BEGIN
    UPDATE auth.users SET encrypted_password = '' WHERE id = p_account_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'clear_login_password: no login %', p_account_id;
    END IF;
    DELETE FROM auth.sessions WHERE user_id = p_account_id;
END;
$$;

COMMENT ON FUNCTION public.clear_login_password(uuid) IS
    'Clears a login''s password and ends its sessions. Data-Model §5.1.1.';

-- The row is locked first, so a confirmation under way finishes before this looks.
CREATE FUNCTION public.clear_unproven_login_password(p_account_id uuid)
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
BEGIN
    PERFORM 1 FROM auth.users
      WHERE id = p_account_id AND email_confirmed_at IS NULL
        FOR NO KEY UPDATE;
    IF FOUND THEN
        PERFORM public.clear_login_password(p_account_id);
    END IF;
END;
$$;

COMMENT ON FUNCTION public.clear_unproven_login_password(uuid) IS
    'clear_login_password() for a login whose email is not proven yet; nothing for any other. '
    'Data-Model §5.1.1.';

-- ─────────────────────────────────────────────────────────────────────────────
-- 2. Pointing a login at a client record
-- ─────────────────────────────────────────────────────────────────────────────

CREATE FUNCTION public.handle_login_linked_to_client()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
BEGIN
    PERFORM public.clear_unproven_login_password(NEW.account_id);
    RETURN NULL;
END;
$$;

COMMENT ON FUNCTION public.handle_login_linked_to_client() IS
    'AFTER UPDATE OF client_id ON platform_user: a login whose email is not proven yet loses its '
    'password when it is linked to a client record, whichever code links it. Data-Model §5.1.1.';

CREATE TRIGGER platform_user_client_linked
    AFTER UPDATE OF client_id ON public.platform_user
    FOR EACH ROW
    WHEN (NEW.client_id IS NOT NULL AND NEW.client_id IS DISTINCT FROM OLD.client_id)
    EXECUTE FUNCTION public.handle_login_linked_to_client();

-- ─────────────────────────────────────────────────────────────────────────────
-- 3. The first proof
-- ─────────────────────────────────────────────────────────────────────────────

-- As in 20261022120000, with the password cleared first and the match made without regard to
-- letter case. The trigger that calls it (20260903190707) is unchanged.
CREATE OR REPLACE FUNCTION public.handle_user_email_confirmed()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, extensions, pg_temp
AS $$
DECLARE
    v_user        public.platform_user;
    v_claim_id    uuid;
    v_match_count integer;
    v_throwaway   uuid;
BEGIN
    -- First, and for every login: the link in the mail is what proves the mailbox, so only a
    -- password set after it counts. This does not fire the trigger again (it watches
    -- email_confirmed_at), and the session the link opens is made after this returns.
    PERFORM public.clear_login_password(NEW.id);

    SELECT * INTO v_user FROM public.platform_user WHERE account_id = NEW.id;

    -- Agents and admins are provisioned deliberately, not by self-registration, and have
    -- no client row to adopt.
    IF NOT FOUND OR v_user.role <> 'client' OR v_user.client_id IS NULL THEN
        RETURN NEW;
    END IF;

    -- An advisor's invite (§3.9) was bound to its client when it was made. Re-adopting by email
    -- here could move the traveler onto a same-email record made since, and archive the real one.
    IF NEW.raw_app_meta_data ? 'invited_client_id' THEN
        RETURN NEW;
    END IF;

    -- The row this signup created is excluded from its own candidate search: it shares the
    -- email and is, briefly, unclaimed-looking from the wrong angle.
    --
    -- The cast is what makes this ignore letter case: GoTrue's column is varchar, and
    -- citext = varchar compares as text.
    WITH unclaimed AS (
        SELECT c.id
          FROM public.client c
         WHERE c.email = NEW.email::citext
           AND c.id <> v_user.client_id
           AND c.status = 'active'
           AND c.archived_at IS NULL
           AND NOT EXISTS (
                 SELECT 1 FROM public.platform_user pu WHERE pu.client_id = c.id
               )
         -- Two is all the information needed: one is a match, more than one is ambiguous.
         LIMIT 2
    )
    SELECT count(*)::integer, (SELECT id FROM unclaimed LIMIT 1)
      INTO v_match_count, v_claim_id
      FROM unclaimed;

    IF v_match_count <> 1 THEN
        RETURN NEW;
    END IF;

    v_throwaway := v_user.client_id;

    -- The agent's spelling wins for the display name too.
    UPDATE public.platform_user pu
       SET client_id = v_claim_id,
           display_name = (
               SELECT trim(c.first_name || ' ' || c.last_name)
               FROM public.client c WHERE c.id = v_claim_id
           ),
           updated_at = now()
     WHERE pu.id = v_user.id;

    -- Dispose of the blank row the signup made; archive instead if anything points at it, so a
    -- confirmation can never fail on cleanup.
    BEGIN
        DELETE FROM public.client WHERE id = v_throwaway;
    EXCEPTION
        WHEN foreign_key_violation THEN
            UPDATE public.client
               SET status = 'archived', archived_at = now(), updated_at = now()
             WHERE id = v_throwaway;
    END;

    RETURN NEW;
END;
$$;

COMMENT ON FUNCTION public.handle_user_email_confirmed() IS
    'On first email confirmation, clears any password set before it, then links a self sign-up to '
    'the one unclaimed client record with that email. Data-Model §5.1.1.';

-- ─────────────────────────────────────────────────────────────────────────────
-- 4. A changed email
-- ─────────────────────────────────────────────────────────────────────────────

CREATE FUNCTION public.handle_user_email_changed()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
BEGIN
    PERFORM public.clear_login_password(NEW.id);
    -- Sign-ins linked from another provider before the change are a way in too. MFA factors are a
    -- second step and stay.
    DELETE FROM auth.identities WHERE user_id = NEW.id AND provider <> 'email';
    RETURN NULL;
END;
$$;

COMMENT ON FUNCTION public.handle_user_email_changed() IS
    'AFTER UPDATE OF email ON auth.users: another address means another mailbox, so the password '
    'is cleared, the sessions end and identities other than email are removed. MFA factors stay. The link that finished the change opens a new one. '
    'Data-Model §5.1.1.';

CREATE TRIGGER on_auth_user_email_changed
    AFTER UPDATE OF email ON auth.users
    FOR EACH ROW
    WHEN (lower(NEW.email) IS DISTINCT FROM lower(OLD.email))
    EXECUTE FUNCTION public.handle_user_email_changed();

-- ─────────────────────────────────────────────────────────────────────────────
-- 5. "Does my login still need a password?"
-- ─────────────────────────────────────────────────────────────────────────────

CREATE FUNCTION public.my_login_needs_password()
RETURNS boolean
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT EXISTS (
        SELECT 1 FROM auth.users u
         WHERE u.id = auth.uid()
           AND coalesce(u.encrypted_password, '') = ''
           -- With no identity left at all, a mail link is the only way in, so it counts as email.
           AND (EXISTS (SELECT 1 FROM auth.identities i
                         WHERE i.user_id = u.id AND i.provider = 'email')
                OR NOT EXISTS (SELECT 1 FROM auth.identities i WHERE i.user_id = u.id))
    );
$$;

COMMENT ON FUNCTION public.my_login_needs_password() IS
    'True when the caller''s own login signs in by email and has no password. Takes no argument, '
    'so it answers about nobody else. False for a Google or Apple only login. Screen 2.1.5.';

-- ─────────────────────────────────────────────────────────────────────────────
-- 6. The logins that already exist, once
-- ─────────────────────────────────────────────────────────────────────────────

CREATE FUNCTION public.clear_existing_client_passwords(
    OUT cleared integer, OUT with_other_identity integer, OUT with_mfa integer)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    v_id uuid;
BEGIN
    cleared := 0;
    FOR v_id IN
        SELECT u.id
          FROM auth.users u
         WHERE coalesce(u.encrypted_password, '') <> ''
           AND EXISTS (SELECT 1 FROM public.platform_user pu
                        WHERE pu.account_id = u.id AND pu.role = 'client')
         ORDER BY u.id
    LOOP
        PERFORM public.clear_login_password(v_id);
        cleared := cleared + 1;
    END LOOP;

    -- Counted for whoever runs this. Nothing is removed.
    SELECT count(*) FILTER (WHERE EXISTS (SELECT 1 FROM auth.identities i
                                           WHERE i.user_id = pu.account_id AND i.provider <> 'email')),
           count(*) FILTER (WHERE EXISTS (SELECT 1 FROM auth.mfa_factors f
                                           WHERE f.user_id = pu.account_id))
      INTO with_other_identity, with_mfa
      FROM public.platform_user pu
     WHERE pu.role = 'client';
END;
$$;

COMMENT ON FUNCTION public.clear_existing_client_passwords() IS
    'Run once by 20261222175244: clears the password and ends the sessions of every client login '
    'that has one. Advisor and admin logins are not touched. Returns how many, '
    'and how many client logins have an identity other than email, or an MFA factor.';

-- ─────────────────────────────────────────────────────────────────────────────
-- 7. Who may call what
-- ─────────────────────────────────────────────────────────────────────────────

-- Internal: only the owner, through the triggers above and this migration.
REVOKE ALL ON FUNCTION public.role_sees_every_row(name, regclass) FROM public, anon, authenticated, service_role;
REVOKE ALL ON FUNCTION public.clear_login_password(uuid)          FROM public, anon, authenticated, service_role;
REVOKE ALL ON FUNCTION public.clear_unproven_login_password(uuid) FROM public, anon, authenticated, service_role;
REVOKE ALL ON FUNCTION public.clear_existing_client_passwords()   FROM public, anon, authenticated, service_role;
REVOKE ALL ON FUNCTION public.handle_login_linked_to_client()     FROM public, anon, authenticated, service_role;
REVOKE ALL ON FUNCTION public.handle_user_email_changed()         FROM public, anon, authenticated, service_role;

REVOKE ALL ON FUNCTION public.my_login_needs_password() FROM public, anon;
GRANT EXECUTE ON FUNCTION public.my_login_needs_password() TO authenticated;

DO $$
DECLARE
    v record;
BEGIN
    SELECT * INTO v FROM public.clear_existing_client_passwords();
    RAISE NOTICE 'client logins that will choose a new password: %', v.cleared;
    RAISE NOTICE 'client logins with an identity other than email (kept): %', v.with_other_identity;
    RAISE NOTICE 'client logins with an MFA factor (kept): %', v.with_mfa;
END $$;

COMMIT;
