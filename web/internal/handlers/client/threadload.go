package client

import (
	"context"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
)

// Reading a thread, the port of loadTripThread and loadThreadMessages in
// web/lib/trips/queries.ts.
//
// is_internal_note is NOT filtered here, and that is not an omission: it is outside the
// client column grant, so naming it would raise 42501. The filtering happens in
// message_self_select, which carries is_internal_note = false as a ROW predicate — the
// internal notes are invisible rather than redacted. The seed keeps a deliberate internal
// note on Jordan's thread and supabase/tests/rls_trip_graph.sql asserts it never comes back.

// TripThreadView is 2.2.7's whole screen.
type TripThreadView struct {
	TripID    string
	TripTitle string
	// ConversationID is empty on a trip whose thread does not exist yet. That is a real
	// state, not an error: the row is created by trip-message on the first send.
	ConversationID string
	UnreadCount    int
	// TimeZone is the traveler's own IANA zone, for grouping and formatting the timestamps.
	TimeZone string
	Messages []ThreadMessage
	// Advisor is who they are talking to, or nil for the fixed words.
	Advisor *AdvisorCard
}

type messageRow struct {
	ID          string `json:"id"`
	SenderRole  string `json:"sender_role"`
	Body        string `json:"body"`
	CreatedAt   string `json:"created_at"`
	IsAutoReply *bool  `json:"is_auto_reply"`
}

// attachmentRow is the join message_attachment → document.
//
// The embedded document is NULLABLE on purpose, so this is not an inner join: document's own
// policy still applies to the embedded side, and an attachment pointing at something the
// client may not read (a receipt) comes back with a null document. Dropping it is the
// behaviour we want.
type attachmentRow struct {
	MessageID string       `json:"message_id"`
	Document  *documentRow `json:"document"`
}

const attachmentColumns = "message_id,document:document_id(id,owner_user_id,trip_id,kind," +
	"filename,mime_type,size_bytes,created_at),message!inner(conversation_id)"

const attachmentThreadColumn = "message.conversation_id"

// loadThreadMessages reads every readable message on one conversation, with its attachments.
//
// It takes a CONVERSATION id rather than a trip, because §2.6.2 addresses threads that may
// have no trip at all and duplicating this read for them would mean two places to forget the
// attachment behaviour above.
//
// The attachments are found by the conversation, through the message each hangs off, so the
// two reads go together. message_attachment's own policy still decides which come back.
func (a *area) loadThreadMessages(ctx context.Context, v visitor, conversationID string) ([]ThreadMessage, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		rows           []messageRow
		err            error
		attachments    []attachmentRow
		attachmentsErr error
	)
	together(
		func() {
			rows, err = supa.Select[messageRow](ctx, a.Supa, v.AccessToken, "message",
				supa.Q().Select("id,sender_role,body,created_at,is_auto_reply").
					Eq("conversation_id", conversationID).Order("created_at", true))
			if err != nil {
				cancel() // no bubbles to hang a chip on
			}
		},
		func() {
			attachments, attachmentsErr = supa.Select[attachmentRow](ctx, a.Supa, v.AccessToken, "message_attachment",
				supa.Q().Select(attachmentColumns).Eq(attachmentThreadColumn, conversationID))
		},
	)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}

	byMessage := map[string][]Document{}
	if attachmentsErr != nil {
		// The bubbles are worth more than the chips under them, and this read failing is not
		// a reason to show the traveler an error page instead of their conversation.
		a.Log.Warn("client: thread attachments read failed", "err", attachmentsErr)
	} else {
		for _, row := range attachments {
			if row.Document == nil {
				continue
			}
			byMessage[row.MessageID] = append(byMessage[row.MessageID], row.Document.view(v.userID))
		}
	}

	out := make([]ThreadMessage, 0, len(rows))
	for _, r := range rows {
		out = append(out, ThreadMessage{
			ID: r.ID, Sender: r.SenderRole, Body: r.Body, CreatedAt: r.CreatedAt,
			Attachments: byMessage[r.ID], AutoReply: r.IsAutoReply != nil && *r.IsAutoReply,
		})
	}
	return out, nil
}

// loadTripThread reads 2.2.7. A missing trip is reported as not found; everything else that
// fails is reported as an error, so a failed read never renders as an empty conversation.
//
// The trip comes first, because it decides whether there is a thread to show at all.
func (a *area) loadTripThread(ctx context.Context, v visitor, tripID string) (*TripThreadView, bool, error) {
	token := v.AccessToken
	trip, found, err := supa.MaybeOne[tripTitleRow](ctx, a.Supa, token, "trip",
		supa.Q().Select("id,title").Eq("id", tripID))
	if err != nil {
		return nil, false, err
	}
	if !found {
		return nil, false, nil
	}

	view := &TripThreadView{TripID: trip.ID, TripTitle: trip.Title, TimeZone: v.zone}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	together(
		func() { view.Advisor = a.loadAdvisorCard(ctx, token) },
		func() {
			if err = a.loadTripMessages(ctx, v, view); err != nil {
				cancel() // no thread to put an advisor on
			}
		},
	)
	if err != nil {
		return nil, false, err
	}
	return view, true, nil
}

// loadTripMessages finds the trip's conversation and reads its messages into view.
func (a *area) loadTripMessages(ctx context.Context, v visitor, view *TripThreadView) error {
	conversations, err := supa.Select[conversationRow](ctx, a.Supa, v.AccessToken, "conversation",
		supa.Q().Select("id,client_unread_count").Eq("trip_id", view.TripID).Limit(1))
	if err != nil {
		return err
	}
	if len(conversations) == 0 {
		// No conversation yet: the empty thread, not an error.
		return nil
	}
	view.ConversationID = conversations[0].ID
	if n := conversations[0].ClientUnreadCount; n != nil {
		view.UnreadCount = *n
	}
	view.Messages, err = a.loadThreadMessages(ctx, v, view.ConversationID)
	return err
}

// tripTitleRow is the trip, named.
type tripTitleRow struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}
