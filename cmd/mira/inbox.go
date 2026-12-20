package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/inbox"
	"github.com/miraassist/mira-app/internal/retry"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/threads"
)

// Mira's inbox (docs/spec/inbox.md): Paperless's webhook brings a document
// with the tag "Mira"; Mira reads it through the skill paperless's MCP
// server, asks its owner, and marks it read with "Mira gelesen".

// inboxSkill is the skill whose MCP server and inbox_token the inbox uses.
const inboxSkill = "paperless"

// inboxToken is the skill paperless's old inbox_token, no longer read but
// named in a repair (docs/spec/permissions.md, decision 12).
func inboxToken(cfg config.Config) string {
	v, _ := cfg.Skills.Enabled[inboxSkill]["inbox_token"].(string)
	return strings.TrimSpace(v)
}

// newInbox makes the inbox when the skill postfach is loaded (it is always
// on); nil otherwise, with a log line. Its Paperless part needs the skill
// paperless with its server and inbox_token; its mail part only the IMAP
// device "Postfach …" in Home Assistant.
func (a *app) newInbox(cfg config.Config, loaded []skills.Skill) *inbox.Service {
	var postfach, paperless *skills.Skill
	for i := range loaded {
		switch loaded[i].Name {
		case inbox.Skill:
			postfach = &loaded[i]
		case inboxSkill:
			paperless = &loaded[i]
		}
	}
	if postfach == nil || postfach.Inbox == nil {
		a.log.Warn("the inbox is off: the skill postfach is not loaded")
		return nil
	}
	o := inbox.Options{Model: a.inboxRead(),
		Extract: postfach.Inbox.Extract, Person: a.inboxPerson,
		Kinds: a.inboxKinds, KindExtracts: a.inboxKindExtracts, Ask: a.inboxAsk, Drop: a.inboxDrop, Tell: a.inboxTell, House: store.ReceiverHouse.String(),
		Learn: a.inboxLearn, Owner: a.inboxOwner,
		Open: func(ctx context.Context, key string) bool {
			return a.threads != nil && a.threads.OpenFrom(ctx, key)
		},
		Known: a.inboxKnown, Keep: a.inboxKeep,
		Lang: a.lang, Logger: a.log,
	}
	// The old inbox_token is no longer read: a token with the role inbox
	// takes its place (docs/spec/permissions.md, decision 12); its repair
	// says what to do, and the inbox is off until a token is made.
	a.inboxOldToken = inboxToken(cfg) != ""
	if a.inboxOldToken {
		a.log.Warn("the skill paperless still has inbox_token, which is no longer read: make a token for Paperless " +
			"in Mira's access tokens and enter it in Paperless's workflow")
	}
	switch {
	case paperless == nil || paperless.MCP == nil:
		a.log.Warn("the inbox has no Paperless part: the skill paperless with its server is not loaded")
	default:
		o.Paperless = paperlessMCP{a: a, server: paperless.MCP.Name}
		a.log.Info("the inbox takes Paperless's webhooks from a token with the role inbox", "path", inbox.Path)
	}
	a.log.Info("the inbox is on", "mail_device", "Postfach <login>")
	return inbox.New(o)
}

// mailsKept: the inbox keeps the hashes of the mails it read, the last
// mailsKept per IMAP entry (docs/spec/inbox.md, decision 24; the table
// inbox_read).
const mailsKept = 100

func (a *app) inboxKnown(ctx context.Context, entry, hash string) (bool, error) {
	return a.store.InboxRead(ctx, entry, hash)
}

func (a *app) inboxKeep(ctx context.Context, entry, hash string) error {
	return a.store.KeepInboxRead(ctx, entry, hash, mailsKept)
}

func (a *app) inboxRead() isolatedAgent {
	return isolatedAgent{a: a, name: "inbox.read", origin: agent.FromCode, limits: mailLimits}
}

// inboxPerson maps a Paperless user name to a person: the login of their
// Home Assistant user, their name, or their key, case aside (the convention
// of docs/spec/calendar.md).
func (a *app) inboxPerson(owner string) (string, bool) {
	return personByOwner(owner, a.persons(), a.logins(context.Background()))
}

// personByOwner is the person whose login (logins: person entity to login),
// name or key is owner, case aside.
func personByOwner(owner string, persons map[string]config.Person, logins map[string]string) (string, bool) {
	norm := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	want := norm(owner)
	if want == "" {
		return "", false
	}
	for key, p := range persons {
		if norm(logins[p.Entity]) == want || norm(p.Name) == want || norm(key) == want {
			return key, true
		}
	}
	return "", false
}

// calendarOwner is the person whose calendar this name is by convention
// (docs/spec/calendar.md, Personal calendars): named like their login or
// their person, case and spaces aside; "" for none.
func (a *app) calendarOwner(ctx context.Context, name string) string {
	key, _ := personByOwner(name, a.persons(), a.logins(ctx))
	return key
}

// inboxKinds are the kinds the inbox's reading may give: those a
// switched-on skill takes whose target has fields (a plan target is not
// started from an item), each with its fields (docs/spec/inbox.md,
// decision 32).
func (a *app) inboxKinds() map[string][]inbox.KindField {
	out := map[string][]inbox.KindField{}
	if a.threads == nil {
		return out
	}
	for _, kind := range store.KindsWithSkill() {
		sk, ok := a.threads.TargetOf(store.KindSkill(kind))
		if !ok || sk.Target == nil || sk.Target.Plan {
			continue
		}
		if sk.Inbox == nil {
			continue // a skill without the reading's fields does not load (decision 46)
		}
		// The fields the reading fills, with the reading's descriptions; the
		// target gives the data's form (docs/spec/inbox.md, decision 46).
		var fields []inbox.KindField
		for _, f := range sk.Target.Fields {
			desc, ok := sk.Inbox.Fields[f.Name]
			if !ok {
				continue
			}
			fields = append(fields, inbox.KindField{Name: f.Name, Description: desc, Enum: f.Enum,
				List: f.List, ReadingRequired: f.ReadingRequired})
		}
		out[kind] = fields
	}
	return out
}

// inboxKindExtracts are the reading instructions the taking skills bring
// for their kinds (docs/spec/inbox.md, section 9, decision 38); postfach's own
// frame is Options.Extract.
func (a *app) inboxKindExtracts() map[string]string {
	out := map[string]string{}
	if a.threads == nil {
		return out
	}
	for _, kind := range store.KindsWithSkill() {
		sk, ok := a.threads.TargetOf(store.KindSkill(kind))
		if !ok || sk.Name == inbox.Skill || sk.Inbox == nil {
			continue
		}
		out[kind] = sk.Inbox.Extract
	}
	return out
}

// inboxAsk starts the thread of one item in the skill that takes its kind,
// with the item's fields and the document as its source, and leaves its line
// as an entry of the person's message of that kind (docs/spec/inbox.md,
// section 8): delivered by the person's settings, gone when the thread ends.
func (a *app) inboxAsk(ctx context.Context, q inbox.Question) error {
	if a.threads == nil {
		return errors.New("no threads")
	}
	skill := store.KindSkill(q.Kind)
	if skill == "" {
		return fmt.Errorf("no skill takes the kind %q", q.Kind)
	}
	th, err := a.threads.StartAt(ctx, threads.Begin{Target: skill, Person: q.Person, Request: q.Line,
		Fields: q.Fields, Deadline: q.Deadline, Source: q.Doc.Key})
	if err != nil {
		return err
	}
	// A target that asks privately: the private message is the question, no
	// entry is announced (docs/spec/inbox.md, decision 43).
	if a.threads.AskFinding(ctx, th) {
		return nil
	}
	_, _, err = a.store.PutMessage(ctx, store.Message{ID: ulid.Make().String(), Kind: q.Kind, Source: store.SourceTask,
		DedupeKey: "inbox:" + th.ID, Importance: 1, Receiver: store.Receiver(q.Person), Spoken: q.Line, ThreadID: th.ID,
		ExpiresAt: th.ExpiresAt})
	return err
}

// inboxDrop cancels the open threads of a document whose items could not
// all be asked; it is read again at the next start.
func (a *app) inboxDrop(ctx context.Context, key string) {
	if a.threads != nil {
		a.threads.CancelFrom(ctx, key)
	}
}

// inboxTell leaves a message of the inbox for a person or the house.
func (a *app) inboxTell(ctx context.Context, receiver, text string) error {
	_, _, err := a.store.PutMessage(ctx, store.Message{ID: ulid.Make().String(), Kind: store.KindSimple, Source: store.SourceTask,
		DedupeKey: "inbox:" + ulid.Make().String(), Importance: 1, Receiver: store.Receiver(receiver), Spoken: text,
		ExpiresAt: a.store.Now().Add(72 * time.Hour)})
	return err
}

// paperlessMCP is Paperless through the skill paperless's MCP server, called
// by Mira's code (mcp.Host.CallServer).
type paperlessMCP struct {
	a      *app
	server string
}

func (p paperlessMCP) call(ctx context.Context, tool string, args any, into any) error {
	raw, _ := json.Marshal(args)
	res, err := p.a.mcp.CallServer(ctx, p.server, tool, raw)
	if err != nil {
		return err // a lost connection or no server: retryable
	}
	if res.IsError {
		return toolError(tool, res.Text)
	}
	if into == nil {
		return nil
	}
	if err := json.Unmarshal([]byte(res.Text), into); err != nil {
		return retry.Fatal(fmt.Errorf("%s: unreadable answer %q: %w", tool, excerpt.Of(res.Text), err))
	}
	return nil
}

// toolError classifies the MCP server's error answer by the HTTP status it
// names: 404 is a document gone, another 4xx a refusal (fatal), the rest
// (5xx, none) retryable.
func toolError(tool, text string) error {
	var e struct {
		Error  string `json:"error"`
		Status int    `json:"status"`
	}
	// A tool's error is often plain text, no JSON: then it is named as it is
	// in err below, with nothing more to read.
	_ = json.Unmarshal([]byte(text), &e)
	err := fmt.Errorf("%s: %s", tool, excerpt.Of(text))
	switch {
	case e.Status == 404:
		return &inbox.Gone{Err: err}
	case e.Status == 429:
		return retry.Transient(err)
	case e.Status >= 400 && e.Status < 500:
		return retry.Fatal(err)
	}
	return retry.Transient(err)
}

func (p paperlessMCP) Doc(ctx context.Context, id int) (inbox.Doc, error) {
	var d struct {
		Title   string `json:"title"`
		Created string `json:"created"`
		Owner   int    `json:"owner"`
	}
	if err := p.call(ctx, "get_document", map[string]any{"id": id}, &d); err != nil {
		return inbox.Doc{}, err
	}
	created, _ := time.ParseInLocation("2006-01-02", strings.TrimSpace(d.Created), time.Local)
	return inbox.Doc{ID: id, Title: d.Title, Created: created, Owner: d.Owner}, nil
}

func (p paperlessMCP) Text(ctx context.Context, id int) (string, error) {
	var d struct {
		Content string `json:"content"`
	}
	err := p.call(ctx, "get_document_content", map[string]any{"id": id}, &d)
	return d.Content, err
}

func (p paperlessMCP) Tag(ctx context.Context, name string) (int, bool, error) {
	var d struct {
		Results []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"results"`
	}
	if err := p.call(ctx, "list_tags", map[string]any{"name__iexact": name}, &d); err != nil {
		return 0, false, err
	}
	for _, t := range d.Results {
		if strings.EqualFold(t.Name, name) {
			return t.ID, true, nil
		}
	}
	return 0, false, nil
}

func (p paperlessMCP) AddTag(ctx context.Context, doc, tag int) error {
	return p.call(ctx, "bulk_edit_documents", map[string]any{"documents": []int{doc}, "method": "add_tag", "tag": tag}, nil)
}

// Unread pages through query_documents: the documents with the tag inbox and
// without the tag read, 25 per page.
func (p paperlessMCP) Unread(ctx context.Context, tagInbox, tagRead int) ([]int, error) {
	var out []int
	for page := 1; ; page++ {
		var d struct {
			Next    *string `json:"next"`
			Results []struct {
				ID int `json:"id"`
			} `json:"results"`
		}
		args := map[string]any{"page": page, "page_size": 25, "paperless_filters": map[string]any{
			"tags__id__all": strconv.Itoa(tagInbox), "tags__id__none": strconv.Itoa(tagRead)}}
		if err := p.call(ctx, "query_documents", args, &d); err != nil {
			return nil, err
		}
		for _, r := range d.Results {
			out = append(out, r.ID)
		}
		if d.Next == nil || len(d.Results) == 0 || page >= 40 {
			return out, nil
		}
	}
}

// The owners learned from the webhooks: Paperless's owner number to user
// name (docs/spec/inbox.md, decision 18; the table inbox_owners).

func (a *app) inboxLearn(ctx context.Context, owner int, name string) error {
	key := strconv.Itoa(owner)
	if cur, ok, err := a.store.InboxOwner(ctx, key); err != nil {
		return err
	} else if ok && cur == name {
		return nil
	}
	return a.store.SetInboxOwner(ctx, key, name)
}

func (a *app) inboxOwner(ctx context.Context, owner int) (string, bool, error) {
	return a.store.InboxOwner(ctx, strconv.Itoa(owner))
}

// inboxCatchUp catches the inbox up once its MCP server is connected: at
// once when it is, else when the MCP host's tools change (a server came).
// The inbox catches up once per start.
func (a *app) inboxCatchUp(ctx context.Context) error {
	if !a.inbox.PaperlessOn() {
		return nil
	}
	for {
		for _, st := range a.mcp.Status() {
			if st.Name == inboxSkill && st.Connected {
				a.inbox.CatchUp(ctx)
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-a.toolsChanged:
		}
	}
}
