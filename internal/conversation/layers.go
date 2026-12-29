package conversation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/ha/structure"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tools"
)

// Prefix assembles layers 1 to 5 for a channel. Every channel gets the same
// tools, so the start of the prompt is shared; that background jobs only
// read is enforced by the guard, not by hiding tools.
func (e *Engine) Prefix(ctx context.Context, ch config.Channel) (prompt.Prefix, error) {
	return e.prefix(ctx, ch, e.currentPersona(ctx), true)
}

// prefix assembles layers 1 to 5 with this persona: the house's, or a
// character's instead of it (docs/spec/characters.md, decision 6). Without
// house (a character without device control, decision 16) it has neither
// Home Assistant's tools nor its house nor the music section.
func (e *Engine) prefix(ctx context.Context, ch config.Channel, persona string, house bool) (prompt.Prefix, error) {
	// Skills' texts follow the turn's language (docs/spec/skill-languages.md).
	defs := e.tools.Defs(e.lang(ctx), false)
	if !house && e.haServer != "" {
		kept := defs[:0:0]
		for _, d := range defs {
			if d.Server != e.haServer {
				kept = append(kept, d)
			}
		}
		defs = kept
	}
	toolList, err := prompt.BuildTools(defs)
	if err != nil {
		return prompt.Prefix{}, err
	}
	profile, _, err := e.store.Profile(ctx, store.OwnerHouse)
	if err != nil {
		return prompt.Prefix{}, err
	}
	structure, music := "", ""
	if house {
		if structure = e.structureText(); structure == "" {
			return prompt.Prefix{}, ErrNoHousePrompt
		}
		music = e.musicText(e.lang(ctx))
	}
	return prompt.Prefix{
		Lang:      e.lang(ctx),
		Agent:     agentLayer(e.lang(ctx), persona, house),
		Style:     prompt.StyleFor(e.lang(ctx), ch),
		Tools:     toolList,
		Structure: structure,
		Music:     music,
		Profile:   clipProfile(profile, e.cfg.Memory.MaxProfileChars),
		Examples:  prompt.Examples(e.lang(ctx), toolList),
	}, nil
}

// currentPersona is the persona as the web UI last set it, else the
// config's.
func (e *Engine) currentPersona(ctx context.Context) string {
	persona := e.cfg.Prompt.Persona
	if e.persona != nil {
		persona = e.persona()
	}
	// Empty is the starting text: who the assistant is (decision 13).
	if strings.TrimSpace(persona) == "" {
		return prompt.StartPersona(e.lang(ctx))
	}
	return persona
}

// musicText is the section on the Music Assistant players; "" without.
func (e *Engine) musicText(l i18n.Lang) string {
	if e.music == nil {
		return ""
	}
	return e.music(l)
}

// ErrNoHousePrompt is a prompt asked for while Home Assistant's prompt is
// missing: nothing replaces it (docs/spec/context.md, 1.2).
var ErrNoHousePrompt = errors.New("no house structure: home assistant's prompt is missing")

// structureText is layer 4, Home Assistant's Assist prompt; "" while there
// is none.
func (e *Engine) structureText() string {
	if e.assist == nil {
		return ""
	}
	return e.assist()
}

// deviceReady are the lines of Home Assistant's Assist prompt that depend on
// the device asking, for the turn layer, once its own tools are listed too;
// an error when either cannot be had.
func (e *Engine) deviceReady(ctx context.Context, device string) (string, error) {
	if e.deviceTools != nil {
		if err := e.deviceTools(ctx, device); err != nil {
			return "", err
		}
	}
	if e.deviceHints == nil {
		return "", nil
	}
	return e.deviceHints(ctx, device)
}

func clipProfile(p string, max int) string {
	p = strings.TrimSpace(p)
	if max <= 0 || len([]rune(p)) <= max {
		return p
	}
	return string([]rune(p)[:max])
}

// channelContext is the layer 7 line that tells the model where the request
// came from and how to read room references.
func (e *Engine) channelContext(ctx context.Context, req Request, sess store.Session, snap structure.Snapshot) string {
	t := e.texts(ctx)
	switch req.Channel {
	case config.ChannelVoice:
		if sess.AreaID != "" {
			name := snap.AreaNames[sess.AreaID]
			if name == "" {
				name = sess.AreaID
			}
			return fmt.Sprintf(t.voiceInArea, name)
		}
		return t.voiceNoArea
	case config.ChannelTelegram:
		return t.telegram
	default:
		return t.background
	}
}

// memories fetches the facts relevant to this message. Short words and
// filler words are dropped before the full-text search: "steht" or "bitte"
// match nearly every fact, and an unrelated fact in layer 7 is worse than
// none — the model takes it as a hint and builds an answer on it.
func (e *Engine) memories(ctx context.Context, text, person string) []string {
	limit := e.cfg.Memory.MaxFactsInLayer
	if limit <= 0 {
		return nil
	}
	var words []string
	for _, w := range strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(w)) >= 4 && !stopwords[strings.ToLower(w)] {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		return nil
	}
	facts, err := e.store.SearchFacts(ctx, strings.Join(words, " "), store.Owners(person), limit)
	if err != nil {
		e.log.Warn("memory search failed", "error", err)
		return nil
	}
	out := make([]string, 0, len(facts))
	for _, f := range facts {
		if f.Presumed() {
			out = append(out, e.texts(ctx).presumed+f.Text)
			continue
		}
		out = append(out, f.Text)
	}
	return out
}

// talkingPoint is the line of the speaker's due talking point for a voice
// turn (docs/spec/getting-to-know.md, decisions 6, 9), noted on the turn so
// its answer can be heard afterwards; "" for none.
func (e *Engine) talkingPoint(ctx context.Context, ts *tools.TurnState, ch config.Channel, person string) string {
	if e.talk == nil || ch != config.ChannelVoice || person == "" {
		return ""
	}
	id, line, ok := e.talk.Due(ctx, person)
	if !ok {
		return ""
	}
	ts.TalkingPointID, ts.TalkingPointLine = id, line
	return line
}

// personProfile is the compacted personal memory of the speaker, if known.
func (e *Engine) personProfile(ctx context.Context, person string) string {
	if person == "" {
		return ""
	}
	p, _, err := e.store.Profile(ctx, person)
	if err != nil {
		e.log.Warn("could not read a personal profile", "person", person, "error", err)
		return ""
	}
	return clipProfile(p, e.cfg.Memory.MaxProfileChars)
}

// messageContext links a voice turn to messages announced on the same
// satellite moments ago, so "Was genau?" can be answered from the details.
// Into pre it writes their text, the ids of those still open, so the turn
// can acknowledge them once it is answered, the thread the announcement
// named itself, if any, whether third-party text came with them, and the
// threads it was about.
func (e *Engine) messageContext(ctx context.Context, deviceID string, pre *turnPre) {
	if deviceID == "" {
		return
	}
	a, err := e.store.RecentAnnouncement(ctx, deviceID, e.cfg.Notifier.FollowUpWindow.Duration())
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			// docs/spec/fallbacks.md, row 27.
			e.log.Warn("could not read what was just announced at the satellite; the turn does not know it", "device", deviceID, "error", err)
		}
		return
	}
	pre.announced = a.ThreadID
	if a.ThreadID != "" {
		pre.threads = append(pre.threads, a.ThreadID)
	}
	var b strings.Builder
	for _, id := range a.MessageIDs {
		n, err := e.store.GetMessage(ctx, id)
		if err != nil {
			// docs/spec/fallbacks.md, row 27; a message deleted since is
			// simply gone.
			if !errors.Is(err, store.ErrNotFound) {
				e.log.Warn("could not read an announced message; the turn does not know it", "message", id, "error", err)
			}
			continue
		}
		if n.State == store.MessageDelivered {
			pre.followedUp = append(pre.followedUp, n.ID)
		}
		pre.foreign = pre.foreign || n.Foreign
		if n.ThreadID != "" {
			pre.threads = append(pre.threads, n.ThreadID)
		}
		for _, entry := range n.Entries {
			if entry.ThreadID != "" {
				pre.threads = append(pre.threads, entry.ThreadID)
			}
		}
		b.WriteString("- [" + n.ID + "] " + n.Spoken)
		if n.Details != "" {
			b.WriteString(" Details: " + n.Details)
		}
		b.WriteByte('\n')
	}
	pre.messageText = strings.TrimRight(b.String(), "\n")
}

// history loads layer 6, and the rows it was made of. A thread's history is
// shared: it is woven for the speaker, its shared messages and those the
// speaker owns, in their order; an unknown speaker gets the shared ones. An
// own history is the owner's whole (docs/spec/context-history.md,
// decisions 8, 15).
func (e *Engine) history(ctx context.Context, key, speaker string) ([]llm.Message, []store.ChatMessage, error) {
	stored, err := e.store.ChatMessages(ctx, key)
	if err != nil {
		return nil, nil, err
	}
	if isThreadHistory(key) {
		stored = woven(stored, speaker)
	}
	out := make([]llm.Message, 0, len(stored))
	for _, m := range stored {
		msg := llm.Message{Role: m.Role, Content: m.Content, ToolCallID: m.ToolCallID, Name: m.Name}
		if len(m.ToolCalls) > 0 {
			if err := json.Unmarshal(m.ToolCalls, &msg.ToolCalls); err != nil {
				return nil, nil, fmt.Errorf("%q not understood: %w", excerpt.Bytes(m.ToolCalls), err)
			}
		}
		out = append(out, msg)
	}
	return out, stored, nil
}

// woven is a shared history as speaker sees it: the shared messages and the
// ones speaker owns.
func woven(stored []store.ChatMessage, speaker string) []store.ChatMessage {
	out := stored[:0:0]
	for _, m := range stored {
		if m.Owner == "" || m.Owner == speaker {
			out = append(out, m)
		}
	}
	return out
}

func toStore(msgs []llm.Message) []store.ChatMessage {
	out := make([]store.ChatMessage, 0, len(msgs))
	for _, m := range msgs {
		sm := store.ChatMessage{Role: m.Role, Content: m.Content, ToolCallID: m.ToolCallID, Name: m.Name}
		if len(m.ToolCalls) > 0 {
			sm.ToolCalls, _ = json.Marshal(m.ToolCalls)
		}
		out = append(out, sm)
	}
	return out
}

// stopwords are words of four letters or more that carry no topic.
var stopwords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`
		aber alle allem allen aller alles also auch bitte bist dann darf dass dein deine deinen deiner dem den denn der des dich diese diesem diesen dieser dieses doch dort durch eigentlich einem einen einer eines etwa etwas euch gerade gern gerne gibt geben haben habe hast hatte heute hier immer jetzt kann kannst können könntest machen mache mach mehr mein meine meinem meinen meiner merk merke merken mich mir mit nach nicht noch nochmal oder ohne schon sein seine sehr sind soll sollte steht stehen stand sagen sag schick schicke unser unsere unter viel vielleicht warum was weil weißt welche welcher welches wenn werden wieder wieso wird wissen wurde würde zeig zeige zeigen zwischen über
		about also does have just know please tell that there they this what when where which with would your`) {
		m[w] = true
	}
	return m
}()

// agentLayer is layer 1; a character without device control is told it
// controls nothing (docs/spec/characters.md, decision 16).
func agentLayer(l i18n.Lang, persona string, house bool) string {
	if house {
		return prompt.AgentLayer(l, persona)
	}
	return prompt.AgentLayerTalkOnly(l, persona)
}
