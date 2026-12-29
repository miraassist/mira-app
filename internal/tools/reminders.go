package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/places"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/when"
)

const (
	ToolMessageSend    = "message_send"
	ToolReminderSet    = "reminder_set"
	ToolReminderList   = "reminder_list"
	ToolReminderCancel = "reminder_cancel"
)

type ReminderOptions struct {
	Lang     i18n.Lang
	Store    *store.Store
	Clock    func() time.Time
	Location *time.Location
	// Persons are the configured persons; the web UI can change them.
	Persons func() map[string]config.Person
	// AreaName names an area, for the sender "someone in the kitchen".
	AreaName func(id string) string
	// Places are the parts of the house a message can go to: rooms, floors
	// and labels (docs/spec/room-receiver.md, step 2). Nil: none.
	Places func() places.Places
	// Choice is what the asker may see of the scheduled reminders
	// (docs/spec/messages.md, Sender and receiver, step 3): reminder_list
	// lists it, reminder_cancel cancels only within it. Required.
	Choice MessageLister
}

// Reminders returns the reminder tools. They are always there, not part of
// a skill: "remind me tomorrow at seven" is said often, and loading a skill
// first would cost the voice channel a whole model round.
//
// The model gives either a local time or minutes from now; it is bad at
// adding minutes to a clock time, so a timer is "in_minutes". A reminder
// asked for by voice is spoken in that room; one asked for on Telegram goes
// to that person.
// Their texts follow the turn's language (docs/spec/i18n.md, step 5).
func Reminders(o ReminderOptions) []InternalTool {
	return PerLang(o.Lang, func(l i18n.Lang) []InternalTool {
		o := o
		o.Lang = l
		return reminders(o)
	})
}

func reminders(o ReminderOptions) []InternalTool {
	if o.Clock == nil {
		o.Clock = time.Now
	}
	if o.Location == nil {
		o.Location = time.Local
	}
	if o.Persons == nil {
		o.Persons = func() map[string]config.Person { return nil }
	}
	if o.AreaName == nil {
		o.AreaName = func(id string) string { return id }
	}
	if o.Places == nil {
		o.Places = func() places.Places { return places.Places{} }
	}
	t := textsFor(o.Lang)
	decode := func(raw json.RawMessage, v any) error { return decodeArgs(t, raw, v) }
	receiverCalled := func(to string) string {
		persons := o.Persons()
		switch r := resolveReceiver(to, persons); {
		case r == "":
			pl := o.Places()
			if found, ok := pl.Find(to); ok {
				return pl.Name(found)
			}
			return ""
		case r.IsHouse():
			return "house"
		default:
			return receiverName(persons, r.String())
		}
	}
	return []InternalTool{
		{
			Name:        ToolMessageSend,
			AskAfterWeb: true,
			Question:    passOnQuestion(o.Lang, receiverCalled),
			Description: t.messageSendDesc,
			Schema: schema(`{"type":"object","properties":{"to":{"type":"string","description":%q},"text":{"type":"string","description":%q},"at":{"type":"string","description":%q},"in_minutes":{"type":"integer","description":%q}},"required":["to","text"]}`,
				t.messageTo, t.messageSendText, t.reminderAt, t.reminderInMinutes),
			Run: func(ctx context.Context, inv Invocation) (string, error) {
				var a struct {
					To        string `json:"to"`
					Text      string `json:"text"`
					At        string `json:"at"`
					InMinutes int    `json:"in_minutes"`
				}
				if err := decode(inv.Args, &a); err != nil {
					return "", err
				}
				text := strings.TrimRight(strings.TrimSpace(a.Text), ".")
				if text == "" {
					return "", errors.New(t.textMissing)
				}
				persons := o.Persons()
				pl := o.Places()
				receiver := resolveReceiver(a.To, persons)
				if receiver == "" {
					// A person first, then a room, a floor, a label
					// (docs/spec/room-receiver.md, step 4 of Sending).
					found, ok := pl.Find(a.To)
					if !ok {
						return "", fmt.Errorf(t.unknownReceiver, a.To)
					}
					var bad *places.Error
					if err := pl.Check(found); errors.As(err, &bad) {
						if bad.Unknown {
							return "", fmt.Errorf(t.placeUnknown, a.To)
						}
						return "", fmt.Errorf(t.placeNoRoom, bad.Name)
					}
					receiver = found
				}
				if err := accepts(t, persons, receiver, inv); err != nil {
					return "", err
				}
				from := senderName(t, persons, o.AreaName, inv)
				format := t.fromPerson
				switch {
				case !receiver.IsHouse() && !receiver.IsPlace():
					// a person: as below
					if strings.HasPrefix(senderOf(inv), "area:") || senderOf(inv) == "" {
						format = t.fromArea
					}
				case senderOf(inv) != "" && !strings.HasPrefix(senderOf(inv), "area:"):
					format = t.fromPersonHouse
				default:
					format = t.fromAreaHouse
				}
				spoken := fmt.Sprintf(format, from, text) + "."
				if receiver.Person() != "" && receiver.Person() == inv.Person {
					// "Send that to my phone": no "you ask me to tell you".
					spoken = text + "."
				}
				m := store.Message{ID: ulid.Make().String(), Kind: store.KindSimple, Source: store.SourcePerson, Sender: senderOf(inv),
					Importance: 1, Receiver: receiver, Spoken: spoken, SessionKey: inv.SessionKey,
					OriginArea: inv.Area, OriginDevice: inv.DeviceID, Foreign: inv.Foreign, ExpiresAt: o.Clock().Add(7 * 24 * time.Hour)}
				if a.At != "" || a.InMinutes != 0 {
					now := o.Clock().In(o.Location)
					due, err := dueTime(now, a.At, a.InMinutes, o.Location, o.Lang)
					if err != nil {
						return "", fmt.Errorf(t.reminderBadTime, err)
					}
					if due.Before(now.Add(-time.Minute)) {
						return "", errors.New(t.reminderPast)
					}
					m.Kind, m.DeliverAt, m.Importance, m.ExpiresAt = store.KindReminder, due, 2, time.Time{}
					if _, err := o.Store.ScheduleMessage(ctx, m); err != nil {
						return "", err
					}
				} else if _, _, err := o.Store.PutMessage(ctx, m); err != nil {
					return "", err
				}
				name := receiverName(persons, receiver.String())
				if receiver.IsPlace() {
					name = pl.Name(receiver)
				}
				return fmt.Sprintf(t.messageSent, name), nil
			},
		},
		{
			Name: ToolReminderSet,
			// For the speaker it only reminds them; for anyone else it passes
			// something on (docs/spec/third-party-mark.md, decision 8).
			AskAfterWebIf: func(inv Invocation) bool {
				var a struct {
					For string `json:"for"`
				}
				_ = json.Unmarshal(inv.Args, &a) // what does not parse is refused when it runs
				to := ReceiverFor("", inv, o.Persons())
				if strings.TrimSpace(a.For) != "" {
					to = resolveReceiver(a.For, o.Persons())
				}
				return to != "" && (to.IsHouse() || to.Person() != inv.Person)
			},
			Question:    remindQuestion(o.Lang, receiverCalled),
			Description: t.reminderSetDesc,
			Schema: schema(`{"type":"object","properties":{"text":{"type":"string","description":%q},"at":{"type":"string","description":%q},"in_minutes":{"type":"integer","description":%q},"for":{"type":"string","description":%q}},"required":["text"]}`,
				t.reminderText, t.reminderAt, t.reminderInMinutes, t.reminderFor),
			Run: func(ctx context.Context, inv Invocation) (string, error) {
				var a struct {
					Text      string `json:"text"`
					At        string `json:"at"`
					InMinutes int    `json:"in_minutes"`
					For       string `json:"for"`
				}
				if err := decode(inv.Args, &a); err != nil {
					return "", err
				}
				if strings.TrimSpace(a.Text) == "" {
					return "", errors.New(t.textMissing)
				}
				now := o.Clock().In(o.Location)
				due, err := dueTime(now, a.At, a.InMinutes, o.Location, o.Lang)
				if err != nil {
					return "", fmt.Errorf(t.reminderBadTime, err)
				}
				if due.Before(now.Add(-time.Minute)) {
					return "", errors.New(t.reminderPast)
				}
				if due.After(now.AddDate(1, 1, 0)) {
					return "", errors.New(t.reminderTooFar)
				}
				// A reminder is a message with a delivery time
				// (docs/spec/messages.md). One for a person named who
				// is not known is refused, as for message_send: it must
				// not go to the asker or the whole house instead.
				receiver := ReceiverFor("", inv, o.Persons())
				if strings.TrimSpace(a.For) != "" {
					if receiver = resolveReceiver(a.For, o.Persons()); receiver == "" {
						return "", fmt.Errorf(t.unknownReceiver, a.For)
					}
				}
				m := store.Message{ID: ulid.Make().String(), Kind: store.KindReminder, Source: store.SourceReminder, Importance: 2,
					Spoken: strings.TrimSpace(a.Text), DeliverAt: due, SessionKey: inv.SessionKey,
					Receiver: receiver, Foreign: inv.Foreign}
				if !m.Receiver.IsHouse() && m.Receiver.Person() != inv.Person {
					// A reminder for someone else is a message from the
					// speaker: their settings decide, and it says who.
					persons := o.Persons()
					if err := accepts(t, persons, m.Receiver, inv); err != nil {
						return "", err
					}
					m.Source, m.Sender = store.SourcePerson, senderOf(inv)
					m.Spoken = fmt.Sprintf(t.remindFrom, senderName(t, persons, o.AreaName, inv), m.Spoken)
				}
				if inv.Channel == config.ChannelVoice && o.Store != nil {
					if sess, err := o.Store.GetSession(ctx, inv.SessionKey); err == nil {
						// Spoken in the room it was asked in, at the satellite
						// asked (docs/spec/satellites-rooms.md).
						m.AreaID, m.OriginDevice = sess.AreaID, sess.DeviceID
					}
				}
				if _, err := o.Store.ScheduleMessage(ctx, m); err != nil {
					return "", err
				}
				return fmt.Sprintf(t.reminderSaved, i18n.FormatTime(o.Lang, due), m.ID), nil
			},
		},
		{
			Name:        ToolReminderList,
			Personal:    true,
			Description: t.reminderListDesc,
			Schema:      `{"type":"object","properties":{}}`,
			ReadOnly:    true,
			Run: func(ctx context.Context, inv Invocation) (string, error) {
				got, err := o.choice(ctx, inv)
				if err != nil {
					return "", err
				}
				named := ""
				if len(got.Others) > 0 {
					named = fmt.Sprintf(t.messagesOthers, strings.Join(got.Others, ", "))
				}
				if len(got.Messages) == 0 && len(got.Sent) == 0 {
					return t.noReminders + named, nil
				}
				persons := o.Persons()
				var b strings.Builder
				line := func(r store.Message, to string) {
					if r.Foreign {
						TurnOf(ctx).MarkForeign()
					}
					fmt.Fprintf(&b, "- [%s] %s: %s", r.ID, i18n.FormatTime(o.Lang, r.DeliverAt.In(o.Location)), r.Spoken)
					switch {
					case to != "":
						fmt.Fprintf(&b, t.sentTo, to)
					case r.Receiver != store.ReceiverHouse:
						fmt.Fprintf(&b, " (%s)", receiverName(persons, r.Receiver.String()))
					}
					b.WriteByte('\n')
				}
				for _, r := range got.Messages {
					line(r, "")
				}
				for _, s := range got.Sent {
					line(s.Message, s.To)
				}
				return strings.TrimRight(b.String(), "\n") + named, nil
			},
		},
		{
			Name:        ToolReminderCancel,
			AskAfterWeb: true,
			Question: func(ctx context.Context, inv Invocation) Question {
				got, err := o.choice(ctx, inv)
				if err != nil {
					return Question{} // the general wording, with the id
				}
				id := idOf(inv)
				all := slices.Clone(got.Messages)
				for _, s := range got.Sent {
					all = append(all, s.Message)
				}
				for _, m := range all {
					if m.ID == id {
						return Question{What: fmt.Sprintf(questionsFor(i18n.In(ctx, o.Lang)).cancel, sentence(m.Spoken))}
					}
				}
				return Question{Err: errors.New(textsFor(i18n.In(ctx, o.Lang)).noSuchReminder)}
			},
			Description: t.reminderCancelDesc,
			Schema:      `{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`,
			Run: func(ctx context.Context, inv Invocation) (string, error) {
				var a struct {
					ID string `json:"id"`
				}
				if err := decode(inv.Args, &a); err != nil {
					return "", err
				}
				got, err := o.choice(ctx, inv)
				if err != nil {
					return "", err
				}
				if !slices.Contains(got.ids(), a.ID) {
					return "", errors.New(t.noSuchReminder)
				}
				if err := o.Store.CancelScheduled(ctx, a.ID); errors.Is(err, store.ErrNotFound) {
					return "", errors.New(t.noSuchReminder)
				} else if err != nil {
					return "", err
				}
				return t.reminderCancelled, nil
			},
		},
	}
}

// choice is what the asker may see of the reminders; without a Choice the
// tools refuse, they never list everything.
func (o ReminderOptions) choice(ctx context.Context, inv Invocation) (Listing, error) {
	if o.Choice == nil {
		return Listing{}, errors.New("reminders: no choice of what the asker may see")
	}
	return o.Choice(ctx, inv)
}

// dueTime reads "at" as a local date and time, or adds in_minutes to now.
// dueTime is when a reminder or a message is due: at as a time expression
// (docs/spec/calculating.md; also YYYY-MM-DDTHH:MM and with seconds, as
// before), or in_minutes from now. A time today that has passed stays today;
// the caller refuses it as past.
func dueTime(now time.Time, at string, inMinutes int, loc *time.Location, l i18n.Lang) (time.Time, error) {
	at = strings.TrimSpace(at)
	switch {
	case at != "" && inMinutes != 0:
		return time.Time{}, errors.New("give either at or in_minutes")
	case inMinutes > 0:
		return now.Add(time.Duration(inMinutes) * time.Minute), nil
	case at == "":
		return time.Time{}, errors.New("at or in_minutes is needed")
	}
	at = strings.Replace(at, "T", " ", 1)
	for _, layout := range []string{"2006-01-02 15:04", "2006-01-02 15:04:05"} {
		if t, err := time.ParseInLocation(layout, at, loc); err == nil {
			return t, nil
		}
	}
	t, err := when.Moment(at, now, loc)
	var e *when.Error
	if errors.As(err, &e) {
		return t, errors.New(e.Message(l))
	}
	return t, err
}

// ReceiverFor is the person a request is for: the one named, else the
// one who asked, else the house. A name the caller got from a user goes
// through resolveReceiver instead, which refuses one it does not know.
func ReceiverFor(named string, inv Invocation, persons map[string]config.Person) store.Receiver {
	if _, ok := persons[named]; ok {
		return store.PersonReceiver(named)
	}
	if _, ok := persons[inv.Person]; ok {
		return store.PersonReceiver(inv.Person)
	}
	return store.ReceiverHouse
}

// senderOf is who sends from this turn: the person speaking, else the
// satellite's area, else nobody known (empty).
func senderOf(inv Invocation) string {
	switch {
	case inv.Person != "":
		return "person:" + inv.Person
	case inv.Area != "":
		return "area:" + inv.Area
	}
	return ""
}

// senderName is how the receiver hears the sender.
func senderName(t texts, persons map[string]config.Person, areaName func(string) string, inv Invocation) string {
	if inv.Person != "" {
		return receiverName(persons, inv.Person)
	}
	if inv.Area != "" {
		return areaName(inv.Area)
	}
	return "?"
}

func receiverName(persons map[string]config.Person, key string) string {
	if p, ok := persons[key]; ok && p.Name != "" {
		return p.Name
	}
	return key
}

// resolveReceiver reads the model's "to": the house as the identifier
// "house" (or empty; no word of a language: docs/spec/i18n.md, decision 18),
// a person key or a person's name; "" when nobody fits.
func resolveReceiver(to string, persons map[string]config.Person) store.Receiver {
	to = strings.TrimSpace(to)
	switch strings.ToLower(to) {
	case "", "house":
		return store.ReceiverHouse
	}
	if _, ok := persons[to]; ok {
		return store.PersonReceiver(to)
	}
	for key, p := range persons {
		if strings.EqualFold(p.Name, to) || strings.EqualFold(key, to) {
			return store.PersonReceiver(key)
		}
	}
	return ""
}

// accepts checks the receiver's setting for messages from people
// (docs/spec/messages.md): the house takes everything; a person takes
// all, only messages from persons Mira recognised, or none. A message to
// oneself is always fine.
func accepts(t texts, persons map[string]config.Person, to store.Receiver, inv Invocation) error {
	receiver := to.Person()
	if receiver == "" || receiver == inv.Person {
		// The house and a part of it take everything.
		return nil
	}
	p := persons[receiver]
	switch p.AcceptFrom {
	case config.AcceptNone:
		return fmt.Errorf(t.refusedNone, receiverName(persons, receiver))
	case config.AcceptPersons:
		if inv.Person == "" {
			return fmt.Errorf(t.refusedPersons, receiverName(persons, receiver))
		}
	}
	return nil
}
