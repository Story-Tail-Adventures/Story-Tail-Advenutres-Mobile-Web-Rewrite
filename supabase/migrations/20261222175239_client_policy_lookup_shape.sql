-- Client read policies: look the caller up once per statement, then use the index.
--
-- Same rows, different shape. `x IN (SELECT ...)` in a policy is planned as a filter checked on
-- every row of the table, so a client's read grew with the whole business. `x = ANY (ARRAY(SELECT
-- ...))` works the list out once and hands it to the index on x. account and platform_user get
-- `(SELECT auth.uid())` for the same reason (hosted advisor `auth_rls_initplan`).
--
-- Only USING changes. Role, command and column grants stay as they are.
-- supabase/tests/rls_client_policy_lookup.sql checks the rows and the shape.

BEGIN;

ALTER POLICY account_self_select ON public.account USING (
    id = (SELECT auth.uid())
);

ALTER POLICY platform_user_self_select ON public.platform_user USING (
    account_id = (SELECT auth.uid())
);

ALTER POLICY message_self_select ON public.message USING (
    is_internal_note = false
    AND archived_at IS NULL
    AND conversation_id = ANY (ARRAY(
            SELECT c.id FROM public.conversation c
             WHERE c.client_id = (SELECT client_id FROM public.current_platform_user())))
);

-- The inner read of message is itself filtered by message_self_select.
ALTER POLICY message_attachment_self_select ON public.message_attachment USING (
    message_id = ANY (ARRAY(SELECT m.id FROM public.message m))
);

ALTER POLICY payment_milestone_self_select ON public.payment_milestone USING (
    trip_id = ANY (ARRAY(
            SELECT t.id FROM public.trip t
             WHERE t.client_id = (SELECT client_id FROM public.current_platform_user())))
);

ALTER POLICY trip_component_self_select ON public.trip_component USING (
    archived_at IS NULL
    AND trip_id = ANY (ARRAY(
            SELECT t.id FROM public.trip t
             WHERE t.client_id = (SELECT client_id FROM public.current_platform_user())))
);

ALTER POLICY document_self_select ON public.document USING (
    archived_at IS NULL
    AND kind IN ('passport', 'visa', 'insurance_cert', 'supplier_confirmation', 'photo', 'pdf_itinerary')
    AND (
        client_id = (SELECT client_id FROM public.current_platform_user())
        OR trip_id = ANY (ARRAY(
            SELECT t.id FROM public.trip t
             WHERE t.client_id = (SELECT client_id FROM public.current_platform_user())))
    )
);

ALTER POLICY itinerary_self_select ON public.itinerary USING (
    published_at IS NOT NULL
    AND trip_id = ANY (ARRAY(
            SELECT t.id FROM public.trip t
             WHERE t.client_id = (SELECT client_id FROM public.current_platform_user())))
);

ALTER POLICY itinerary_day_self_select ON public.itinerary_day USING (
    itinerary_id = ANY (ARRAY(
            SELECT i.id FROM public.itinerary i
              JOIN public.trip t ON t.id = i.trip_id
             WHERE t.client_id = (SELECT client_id FROM public.current_platform_user())
               AND i.published_at IS NOT NULL))
);

ALTER POLICY itinerary_activity_self_select ON public.itinerary_activity USING (
    itinerary_day_id = ANY (ARRAY(
            SELECT d.id FROM public.itinerary_day d
              JOIN public.itinerary i ON i.id = d.itinerary_id
              JOIN public.trip t ON t.id = i.trip_id
             WHERE t.client_id = (SELECT client_id FROM public.current_platform_user())
               AND i.published_at IS NOT NULL))
);

ALTER POLICY proposal_self_select ON public.proposal USING (
    sent_at IS NOT NULL
    AND trip_id = ANY (ARRAY(
            SELECT t.id FROM public.trip t
             WHERE t.client_id = (SELECT client_id FROM public.current_platform_user())))
);

COMMIT;
