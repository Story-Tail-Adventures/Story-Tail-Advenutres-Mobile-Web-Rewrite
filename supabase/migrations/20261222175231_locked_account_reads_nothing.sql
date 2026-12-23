-- A locked account reads nothing, including with a token issued before the lock.
--
-- Source of truth: docs/Data-Model.md §5.1 (`account.locked_at`), Screen Inventory §3.9.5.
--
-- Locking deletes the login's sessions, so it cannot renew, but an access token already issued
-- stays valid until it runs out. The Go API checks `locked_at` on every call; row security did
-- not, and the pages and the phone app read tables through it. The check goes in the helper the
-- client policies already call through `(SELECT ... FROM current_platform_user())`, which runs
-- once per statement, so it costs one primary key lookup per statement and nothing per row.
--
-- current_client_mailing_address_id() and client_mark_conversation_read() go through the same
-- helper and close with it. client_advisor_card() looks the caller up itself, so it gets the
-- check here.
--
-- Left readable on purpose: account_self_select and platform_user_self_select, so an app can
-- still learn that the account is locked. current_agent_id() is not changed: the lock is a
-- client account control (account_admin_set_lock), and the Go API refuses a locked advisor.

BEGIN;

CREATE OR REPLACE FUNCTION public.current_platform_user()
RETURNS public.platform_user
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT pu.*
      FROM public.platform_user pu
     WHERE pu.account_id = auth.uid()
       AND NOT EXISTS (SELECT 1 FROM public.account a
                        WHERE a.id = pu.account_id AND a.locked_at IS NOT NULL)
     LIMIT 1;
$$;

COMMENT ON FUNCTION public.current_platform_user() IS
    'The calling user''s platform_user row, or nothing while the account is locked. SECURITY '
    'DEFINER to avoid recursive policy evaluation; see the rls-policy skill.';

-- As in 20261027120000, with the lock check added.
CREATE OR REPLACE FUNCTION public.client_advisor_card()
 RETURNS jsonb
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'public', 'pg_temp'
AS $function$
    SELECT jsonb_build_object(
        'displayName',       a.display_name,
        'firstName',         split_part(btrim(a.display_name), ' ', 1),
        'pronouns',          a.pronouns,
        'bio',               a.bio,
        'avatarPath',        a.avatar_url,
        'socialLinks',       a.social_links,
        'responseTimeHours', coalesce(av.response_time_hours, 24),
        'awayUntil',         (
            SELECT t.ends_on + 1
              FROM public.agent_time_off t
             WHERE t.agent_id = a.id
               AND public.agent_local_today(a.id) BETWEEN t.starts_on AND t.ends_on
             ORDER BY t.ends_on DESC
             LIMIT 1)
    )
      FROM public.platform_user pu
      JOIN public.client c ON c.id = pu.client_id AND c.status <> 'merged_into'
      JOIN public.agent a ON a.id = c.agent_id AND a.status <> 'archived'
      LEFT JOIN public.agent_availability av ON av.agent_id = a.id
     WHERE pu.account_id = auth.uid()
       AND pu.role = 'client'
       AND NOT EXISTS (SELECT 1 FROM public.account ac
                        WHERE ac.id = pu.account_id AND ac.locked_at IS NOT NULL);
$function$;

COMMIT;
