package tools

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
)

// Listing is what the asker of a turn may see of the messages or the
// reminders (docs/spec/messages.md, Sender and receiver): those to them as
// receiver, the persons something else waits for, named for a recognised
// speaker (docs/spec/whats-new-speaker.md, decision 4), and what they sent
// to others.
type Listing struct {
	Messages []store.Message
	Others   []string
	Sent     []Sent
}

// Sent is a message the asker sent, with whom it is for as the model reads
// it (a person's name, a room, the house).
type Sent struct {
	Message store.Message
	To      string
}

// ids are every message and entry id the listing shows: what the asker may
// change (decision 3, seeing is changing).
func (l Listing) ids() []string {
	var out []string
	add := func(m store.Message) {
		out = append(out, m.ID)
		for _, e := range m.Entries {
			out = append(out, e.ID)
		}
	}
	for _, m := range l.Messages {
		add(m)
	}
	for _, s := range l.Sent {
		add(s.Message)
	}
	return out
}

// MessageLister returns what the asker of inv may see of the open messages
// (docs/spec/messages.md, Who sees which open messages; Sender and
// receiver).
type MessageLister func(ctx context.Context, inv Invocation) (Listing, error)

// MessagesList is the tool for "Welche Nachrichten sind offen?": what the
// asker may hear, with ids for message_ack.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func MessagesList(l i18n.Lang, list MessageLister) InternalTool {
	return PerLang(l, func(l i18n.Lang) []InternalTool { return []InternalTool{messagesList(l, list)} })[0]
}

func messagesList(l i18n.Lang, list MessageLister) InternalTool {
	t := textsFor(l)
	return InternalTool{
		Name:        ToolMessagesList,
		Personal:    true,
		Description: t.messagesListDesc,
		Schema:      `{"type":"object","properties":{}}`,
		ReadOnly:    true,
		Run: func(ctx context.Context, inv Invocation) (string, error) {
			got, err := list(ctx, inv)
			if err != nil {
				return "", err
			}
			named := ""
			if len(got.Others) > 0 {
				named = fmt.Sprintf(t.messagesOthers, strings.Join(got.Others, ", "))
			}
			if len(got.Messages) == 0 && len(got.Sent) == 0 {
				return t.noMessages + named, nil
			}
			// One line per entry, with the entry's id: message_ack takes
			// one entry out (docs/spec/messages.md, decision 18).
			var b strings.Builder
			line := func(n store.Message, to string) {
				if len(n.Entries) == 0 {
					n.Entries = []store.Entry{{ID: n.ID, Importance: n.Importance, Text: n.Spoken, Details: n.Details}}
				}
				if n.Foreign {
					TurnOf(ctx).MarkForeign()
				}
				for _, e := range n.Entries {
					fmt.Fprintf(&b, t.messageLine, e.ID, e.Importance, n.State, e.Text)
					if to != "" {
						fmt.Fprintf(&b, t.sentTo, to)
					}
					if e.Details != "" {
						fmt.Fprintf(&b, t.messageDetails, e.Details)
					}
					b.WriteByte('\n')
				}
			}
			for _, n := range got.Messages {
				line(n, "")
			}
			for _, s := range got.Sent {
				line(s.Message, s.To)
			}
			return strings.TrimRight(b.String(), "\n") + named, nil
		},
	}
}

// MessageAck is the tool that marks a message or an entry done: only one
// messages_list shows the asker in this turn; any other id is answered as
// an unknown one (docs/spec/messages.md, Sender and receiver, step 4).
func MessageAck(l i18n.Lang, list MessageLister, st *store.Store) InternalTool {
	return PerLang(l, func(l i18n.Lang) []InternalTool { return []InternalTool{messageAck(l, list, st)} })[0]
}

func messageAck(l i18n.Lang, list MessageLister, st *store.Store) InternalTool {
	t := textsFor(l)
	return InternalTool{
		Name:        ToolMessageAck,
		Description: t.messageAckDesc,
		Schema:      `{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`,
		Run: func(ctx context.Context, inv Invocation) (string, error) {
			var a struct {
				ID string `json:"id"`
			}
			if err := decodeArgs(t, inv.Args, &a); err != nil {
				return "", err
			}
			got, err := list(ctx, inv)
			if err != nil {
				return "", err
			}
			if !slices.Contains(got.ids(), a.ID) {
				return "", errors.New(t.noSuchMessage)
			}
			if err := st.AckEntry(ctx, a.ID); errors.Is(err, store.ErrNotFound) {
				return "", errors.New(t.noSuchMessage)
			} else if err != nil {
				return "", err
			}
			return t.messageAcked, nil
		},
	}
}
