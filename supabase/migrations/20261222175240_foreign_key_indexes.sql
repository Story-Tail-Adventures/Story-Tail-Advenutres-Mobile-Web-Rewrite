-- Indexes for foreign keys on tables that grow.
--
-- Postgres indexes the parent side of a foreign key, not the child. Without one, deleting or
-- merging a parent row, a cascade, or a read by that key scans the whole child table. A column
-- that may be NULL gets a partial index: a lookup by key never matches NULL, so it still applies.
--
-- Left without one on purpose, because the table is tiny, the parent row is never deleted, or
-- every row holds the same value: agent_id on trip_template, message_template, push_outbox and
-- agent_alert_email (one advisor); who-did-it columns (author, approver, issuer, importer,
-- changed_by, flagged_by); client.mailing_address_id, client.merged_into_client_id,
-- companion.linked_client_id, trip.template_id, client_invite, cruise_line.supplier_id,
-- cruise_sailing.cruise_line_id, commission_import.document_id, and the three suggestion columns
-- on commission_import_row.

BEGIN;

CREATE INDEX client_note_client_id_fk ON public.client_note (client_id);
CREATE INDEX itinerary_activity_itinerary_day_id_fk ON public.itinerary_activity (itinerary_day_id);
CREATE INDEX itinerary_activity_component_id_fk ON public.itinerary_activity (component_id) WHERE component_id IS NOT NULL;
CREATE INDEX message_sender_user_id_fk ON public.message (sender_user_id);
CREATE INDEX trip_component_supplier_id_fk ON public.trip_component (supplier_id) WHERE supplier_id IS NOT NULL;
CREATE INDEX commission_component_id_fk ON public.commission (component_id) WHERE component_id IS NOT NULL;
CREATE INDEX commission_import_id_fk ON public.commission (import_id) WHERE import_id IS NOT NULL;
CREATE INDEX document_owner_user_id_fk ON public.document (owner_user_id);
CREATE INDEX travel_document_companion_id_fk ON public.travel_document (companion_id) WHERE companion_id IS NOT NULL;
CREATE INDEX travel_document_document_id_fk ON public.travel_document (document_id) WHERE document_id IS NOT NULL;
CREATE INDEX testimonial_trip_id_fk ON public.testimonial (trip_id) WHERE trip_id IS NOT NULL;
CREATE INDEX push_outbox_conversation_id_fk ON public.push_outbox (conversation_id) WHERE conversation_id IS NOT NULL;
CREATE INDEX push_outbox_latest_message_id_fk ON public.push_outbox (latest_message_id) WHERE latest_message_id IS NOT NULL;
CREATE INDEX push_outbox_lead_id_fk ON public.push_outbox (lead_id) WHERE lead_id IS NOT NULL;
CREATE INDEX push_outbox_trip_id_fk ON public.push_outbox (trip_id) WHERE trip_id IS NOT NULL;
CREATE INDEX email_outbox_client_user_id_fk ON public.email_outbox (client_user_id);
CREATE INDEX email_outbox_conversation_id_fk ON public.email_outbox (conversation_id);
CREATE INDEX email_outbox_latest_message_id_fk ON public.email_outbox (latest_message_id);
CREATE INDEX email_token_client_user_id_fk ON public.email_token (client_user_id);
CREATE INDEX email_token_conversation_id_fk ON public.email_token (conversation_id);
CREATE INDEX agent_alert_email_conversation_id_fk ON public.agent_alert_email (conversation_id) WHERE conversation_id IS NOT NULL;
CREATE INDEX agent_alert_email_lead_id_fk ON public.agent_alert_email (lead_id) WHERE lead_id IS NOT NULL;
CREATE INDEX agent_alert_email_trip_id_fk ON public.agent_alert_email (trip_id) WHERE trip_id IS NOT NULL;
CREATE INDEX agent_auto_reply_conversation_id_fk ON public.agent_auto_reply (conversation_id);
CREATE INDEX agent_auto_reply_message_id_fk ON public.agent_auto_reply (message_id);
CREATE INDEX inbound_email_message_id_fk ON public.inbound_email (message_id) WHERE message_id IS NOT NULL;

COMMIT;
