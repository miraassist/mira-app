package deadline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/todo"
	"github.com/miraassist/mira-app/internal/tools"
)

// Skill is the skill whose target is the deadline thread.
const Skill = "fristen"

// The skill's tools.
const (
	ToolSetUp = "frist_anlegen"
	ToolList  = "fristen"
)

// The deadline thread's fields, for the code (docs/spec/deadlines.md,
// Setting up, step 5).
const (
	fieldWhat      = "what"
	fieldLastDay   = "last_day"
	fieldList      = "list"
	fieldListName  = "list_name"
	fieldItem      = "item"
	fieldReminders = "reminders"
)

// reminderLayout is how the thread keeps its reminder times.
const reminderLayout = "2006-01-02 15:04"

// Threads is what the deadlines need of the threads' manager.
type Threads interface {
	StartHere(ctx context.Context, inv tools.Invocation, b threads.Begin) (store.Thread, error)
	StartPlace(ctx context.Context, inv tools.Invocation, target string) string
	TurnPlaces(ctx context.Context, inv tools.Invocation) []string
	CancelThread(ctx context.Context, id string) error
}

// Options is what the deadlines need of the service.
type Options struct {
	Lang     i18n.Lang
	Location *time.Location
	Clock    clock.Clock
	Logger   *slog.Logger
	Store    *store.Store
	Threads  Threads
	// Create puts a to-do on a list: the building block todo.create.
	Create func(ctx context.Context, n todo.NewItem) (todo.List, error)
	// Act calls a Home Assistant action: todo.update_item, todo.remove_item.
	Act func(ctx context.Context, domain, service string, data map[string]any) error
	// Schedule keeps a deadline reminder; nil is the store's
	// ScheduleMessage.
	Schedule func(ctx context.Context, m store.Message) (store.Message, error)
}

// Deadlines are the skill fristen's tools and the end of its threads.
type Deadlines struct {
	opts Options
	log  *slog.Logger
}

func New(opts Options) *Deadlines {
	if opts.Location == nil {
		opts.Location = time.Local
	}
	opts.Clock = clock.Or(opts.Clock)
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.Schedule == nil && opts.Store != nil {
		opts.Schedule = opts.Store.ScheduleMessage
	}
	return &Deadlines{opts: opts, log: opts.Logger}
}

func (d *Deadlines) lang(ctx context.Context) i18n.Lang {
	if l, ok := i18n.FromContext(ctx); ok {
		return l
	}
	return d.opts.Lang
}

func (d *Deadlines) texts(ctx context.Context) texts { return textsFor(d.lang(ctx)) }

// Tools are frist_anlegen and fristen, of the skill fristen.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (d *Deadlines) Tools() []tools.InternalTool {
	setUpDesc := func(l i18n.Lang) string { return textsFor(l).setUpDesc }
	setUpSchema := func(l i18n.Lang) string {
		tx := textsFor(l)
		return fmt.Sprintf(`{"type":"object","properties":{"what":{"type":"string","description":%q},"end":{"type":"string","description":%q},"notice":{"type":"string","description":%q},"month_end":{"type":"boolean","description":%q},"last_day":{"type":"string","description":%q},"lead":{"type":"string","description":%q},"list":{"type":"string","description":%q}},"required":["what"]}`,
			tx.pWhat, tx.pEnd, tx.pNotice, tx.pMonthEnd, tx.pLastDay, tx.pLead, tx.pList)
	}
	listDesc := func(l i18n.Lang) string { return textsFor(l).listDesc }
	l := d.opts.Lang
	return []tools.InternalTool{
		{
			Name: ToolSetUp, Description: setUpDesc(l), Skill: Skill,
			Schema: setUpSchema(l), DescribeIn: setUpDesc, SchemaIn: setUpSchema,
			Run: d.setUp,
		},
		{
			Name: ToolList, Description: listDesc(l), Skill: Skill, ReadOnly: true,
			Schema: `{"type":"object","properties":{}}`, DescribeIn: listDesc,
			Run: d.list,
		},
	}
}

// setUp is frist_anlegen (docs/spec/deadlines.md, Setting up).
func (d *Deadlines) setUp(ctx context.Context, inv tools.Invocation) (string, error) {
	tx := d.texts(ctx)
	var in Input
	if err := json.Unmarshal(inv.Args, &in); err != nil {
		return "", fmt.Errorf(tx.badArgs, ToolSetUp, err)
	}
	now := d.opts.Clock.Now()
	dl, err := Compute(in, now, d.opts.Location, tx)
	if err != nil {
		d.log.Info("frist_anlegen refused", "what", in.What, "person", inv.Person, "why", err.Error())
		return "", err
	}
	place := d.opts.Threads.StartPlace(ctx, inv, Skill)
	if place == "" {
		d.log.Info("frist_anlegen refused: the turn has no owner", "what", dl.What, "session", inv.SessionKey)
		return "", errors.New(tx.noOwner)
	}
	// The same thing again replaces it (decision 14).
	open, err := d.opts.Store.OpenThreads(ctx, place)
	if err != nil {
		d.log.Warn("could not read the open deadlines; nothing is set up", "place", place, "error", err)
		return "", fmt.Errorf(tx.unreadable, err)
	}
	replaced := false
	for _, th := range open {
		if th.Target == Skill && sameWhat(th.Fields[fieldWhat], dl.What) {
			if err := d.opts.Threads.CancelThread(ctx, th.ID); err != nil {
				d.log.Warn("could not cancel the deadline it replaces; nothing is set up", "thread", th.ID, "error", err)
				return "", fmt.Errorf(tx.unreadable, err)
			}
			d.log.Info("deadline replaced", "thread", th.ID, "what", dl.What)
			replaced = true
		}
	}
	l := d.lang(ctx)
	list, err := d.opts.Create(ctx, todo.NewItem{Item: dl.What, Due: dl.LastDay, Description: description(tx, l, dl),
		List: in.List, Person: inv.Person})
	if err != nil {
		return "", err // todo.create logs and words its refusals
	}
	out := ""
	if replaced {
		out = tx.replaced + " "
	}
	if len(dl.Reminders) == 0 {
		d.log.Info("deadline is today; no reminder left", "what", dl.What, "list", list.Entity)
		return out + fmt.Sprintf(tx.lastDayToday, dl.What, list.Name), nil
	}
	receiver := store.ReceiverHouse
	if inv.Person != "" {
		receiver = store.PersonReceiver(inv.Person)
	}
	var times []string
	for _, r := range dl.Reminders {
		times = append(times, r.In(d.opts.Location).Format(reminderLayout))
	}
	th, err := d.opts.Threads.StartHere(ctx, inv, threads.Begin{Target: Skill,
		Request: fmt.Sprintf(tx.request, dl.What, formatDay(tx, dl.LastDay)), Plan: plan(tx, dl, list.Name, d.opts.Location),
		Fields: map[string]string{fieldWhat: dl.What, fieldLastDay: dl.LastDay.Format(time.DateOnly),
			fieldList: list.Entity, fieldListName: list.Name, fieldItem: dl.What, fieldReminders: strings.Join(times, ",")},
		Deadline: dl.LastDay.AddDate(0, 0, 1), RestsUntil: dl.Reminders[0]})
	if err != nil {
		d.log.Error("could not start the deadline thread; the to-do stays, there is no reminder", "what", dl.What, "list", list.Entity, "error", err)
		return "", fmt.Errorf(tx.noThread, dl.What, list.Name, err)
	}
	var area, device string
	if inv.Channel == config.ChannelVoice {
		if sess, err := d.opts.Store.GetSession(ctx, inv.SessionKey); err == nil {
			// Spoken in the room it was set up in, at that satellite
			// (decision 18).
			area, device = sess.AreaID, sess.DeviceID
		}
	}
	for i, at := range dl.Reminders {
		m := store.Message{ID: ulid.Make().String(), Kind: store.KindDeadline, Source: store.SourceDeadline, Importance: 2,
			Receiver: receiver, Spoken: reminderText(tx, dl, i, now, d.opts.Location), Details: description(tx, l, dl),
			DeliverAt: at, AreaID: area, OriginDevice: device, SessionKey: inv.SessionKey, ThreadID: th.ID, Foreign: inv.Foreign}
		if _, err := d.opts.Schedule(ctx, m); err != nil {
			d.log.Error("could not keep a deadline reminder; the deadline is taken back", "thread", th.ID, "at", at, "error", err)
			if cerr := d.opts.Threads.CancelThread(ctx, th.ID); cerr != nil {
				d.log.Error("could not take the deadline back", "thread", th.ID, "error", cerr)
			}
			return "", fmt.Errorf(tx.noReminder, err)
		}
	}
	d.log.Info("deadline set up", "thread", th.ID, "what", dl.What, "last_day", dl.LastDay.Format(time.DateOnly),
		"reminders", strings.Join(times, ","), "list", list.Entity, "place", th.Place)
	return out + fmt.Sprintf(tx.setUp, dl.What, formatDay(tx, dl.LastDay), list.Name, joinTimes(tx, dl.Reminders, d.opts.Location)), nil
}

// sameWhat: the same thing, whatever the letter case and the spaces.
func sameWhat(a, b string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " "))
}

// list is fristen (docs/spec/deadlines.md, Listing).
func (d *Deadlines) list(ctx context.Context, inv tools.Invocation) (string, error) {
	tx := d.texts(ctx)
	now := d.opts.Clock.Now()
	var b strings.Builder
	for _, place := range d.opts.Threads.TurnPlaces(ctx, inv) {
		if place == "" {
			continue
		}
		open, err := d.opts.Store.OpenThreads(ctx, place)
		if err != nil {
			d.log.Warn("could not read the open deadlines", "place", place, "error", err)
			return "", fmt.Errorf(tx.unreadable, err)
		}
		for _, th := range open {
			if th.Target != Skill {
				continue
			}
			last := th.Fields[fieldLastDay]
			if day, err := time.ParseInLocation(time.DateOnly, last, d.opts.Location); err == nil {
				last = formatDay(tx, day)
			}
			next := tx.noMoreReminder
			if t, ok := nextReminder(th.Fields[fieldReminders], now, d.opts.Location); ok {
				next = fmt.Sprintf(tx.nextReminder, formatAt(tx, t, d.opts.Location))
			}
			fmt.Fprintf(&b, tx.listLine, th.ID, th.Fields[fieldWhat], last, next)
		}
	}
	if b.Len() == 0 {
		return tx.noneOpen, nil
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// nextReminder is the first of a thread's reminder times after now.
func nextReminder(field string, now time.Time, loc *time.Location) (time.Time, bool) {
	for _, s := range strings.Split(field, ",") {
		t, err := time.ParseInLocation(reminderLayout, strings.TrimSpace(s), loc)
		if err == nil && t.After(now) {
			return t, true
		}
	}
	return time.Time{}, false
}

// Ended keeps the to-do in step with how a deadline thread ended
// (docs/spec/deadlines.md, Following up, step 4): done ticks it, cancelled
// takes it off, expired leaves it. A failure is logged and told to the
// owner as a message.
func (d *Deadlines) Ended(ctx context.Context, th store.Thread) {
	if th.Target != Skill {
		return
	}
	list, item := th.Fields[fieldList], th.Fields[fieldItem]
	var service string
	data := map[string]any{"entity_id": list, "item": item}
	switch th.State {
	case store.ThreadDone:
		service, data["status"] = "update_item", "completed"
	case store.ThreadCancelled:
		service = "remove_item"
	default:
		d.log.Info("deadline thread ended without a yes; its to-do stays", "thread", th.ID, "state", th.State, "list", list, "item", item)
		return
	}
	if list == "" || item == "" {
		d.log.Warn("a deadline thread without its to-do; nothing is done with it", "thread", th.ID, "state", th.State)
		return
	}
	err := d.opts.Act(ctx, "todo", service, data)
	if err == nil {
		d.log.Info("deadline's to-do kept in step", "thread", th.ID, "state", th.State, "action", "todo."+service, "list", list, "item", item)
		return
	}
	d.log.Warn("Home Assistant did not change the deadline's to-do; the owner is told", "thread", th.ID,
		"action", "todo."+service, "list", list, "item", item, "error", err)
	tx := d.texts(ctx)
	say := tx.couldNotTick
	if th.State == store.ThreadCancelled {
		say = tx.couldNotRemove
	}
	receiver := store.ReceiverHouse
	if th.Person != "" {
		receiver = store.PersonReceiver(th.Person)
	}
	name := th.Fields[fieldListName]
	if name == "" {
		name = list
	}
	m := store.Message{ID: ulid.Make().String(), Kind: store.KindSimple, Source: store.SourceDeadline, Importance: 1,
		Receiver: receiver, Spoken: fmt.Sprintf(say, item, name), ExpiresAt: d.opts.Clock.Now().Add(7 * 24 * time.Hour)}
	if _, _, perr := d.opts.Store.PutMessage(ctx, m); perr != nil {
		d.log.Error("could not tell the owner that the deadline's to-do was not changed", "thread", th.ID, "error", perr)
	}
}
