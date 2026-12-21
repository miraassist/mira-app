package conversation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tools"
)

// What the log says about the context (docs/system.md): every call to the
// model with the size of the request, and every turn with what went into it
// that changes from turn to turn. The long, stable start (rules, tools,
// house) shows only when it changes, with its parts' sizes, since a changed
// start is also a broken cache.

// messagesSize is the characters in messages: texts, names and the arguments
// of tool calls.
func messagesSize(msgs []llm.Message) int {
	n := 0
	for _, m := range msgs {
		n += len(m.Content) + len(m.Name)
		for _, c := range m.ToolCalls {
			n += len(c.Function.Name) + len(c.Function.Arguments)
		}
	}
	return n
}

// toolsSize is the number of tool definitions and the characters they take
// as they are sent.
func toolsSize(defs []llm.Tool) (count, chars int) {
	raw, _ := json.Marshal(defs)
	return len(defs), len(raw)
}

// turnsIn counts the turns in a history: each starts with a user message.
func turnsIn(msgs []llm.Message) int {
	n := 0
	for _, m := range msgs {
		if m.Role == llm.RoleUser {
			n++
		}
	}
	return n
}

// logContext says what this turn's request is made of, apart from the stable
// start: how much history, how large the part for this turn, and which of its
// optional pieces are there. When the start differs from the channel's last
// turn, it says that and what it consists of.
func (e *Engine) logContext(ctx context.Context, key string, ch config.Channel, prefix prompt.Prefix, built prompt.Request, history []llm.Message, turn prompt.Turn, layer7 string) {
	attrs := []any{
		"session", key, "channel", string(ch),
		"history_turns", turnsIn(history), "history_messages", len(history), "history_chars", messagesSize(history),
		"turn_chars", len(layer7),
	}
	for _, p := range []struct {
		name string
		n    int
	}{
		{"memories", len(turn.Memories)},
		{"person_profile_chars", len(turn.PersonProfile)},
		{"message_context_chars", len(turn.MessageContext)},
		{"thread_chars", len(turn.Thread)},
		{"extra_chars", len(turn.Extra)},
	} {
		if p.n > 0 {
			attrs = append(attrs, p.name, p.n)
		}
	}
	e.ctxMu.Lock()
	last, seen := e.lastPrefix[ch]
	changed := !seen || last != built.PrefixHash
	e.lastPrefix[ch] = built.PrefixHash
	e.ctxMu.Unlock()
	if changed {
		tools, toolChars := toolsSize(built.Tools)
		attrs = append(attrs, "prefix_changed", true, "prefix_hash", built.PrefixHash, "prefix_was", last,
			"system_chars", len(prefix.SystemText()), "style_chars", len(prefix.Style),
			"examples_messages", len(prefix.Examples), "tools", tools, "tools_chars", toolChars)
	}
	e.log.Info("context built", attrs...)
}

// logSemantic writes the semantic context log (docs/spec/context-history.md,
// step 1): at debug level, layer by layer, with where each part comes from and
// whom it is bound to. The stable start is one line per part; the changing
// parts of layer 7 come with their full text. One record per line of the
// block, all named "context" with the session: Mira's text log would write a
// block of many lines as one line with its line breaks escaped.
func (e *Engine) logSemantic(ctx context.Context, ts *tools.TurnState, sess store.Session, prefix prompt.Prefix, stored []store.ChatMessage, turn prompt.Turn) {
	if !e.log.Enabled(ctx, slog.LevelDebug) {
		return
	}
	for _, line := range strings.Split(semanticBlock(ts, sess, prefix, stored, turn), "\n") {
		e.log.Debug("context", "session", ts.SessionKey, "line", line)
	}
}

// semanticBlock is the text of the semantic context log.
func semanticBlock(ts *tools.TurnState, sess store.Session, prefix prompt.Prefix, stored []store.ChatMessage, turn prompt.Turn) string {
	var b strings.Builder
	fmt.Fprintf(&b, "context session=%s", ts.SessionKey)
	if sess.ThreadID != "" {
		fmt.Fprintf(&b, " (thread %s)", sess.ThreadID)
	}
	fmt.Fprintf(&b, " exchange %d\n", exchanges(stored)+1)

	// The speaker: the decision, its indicators, the previous exchange's.
	now := speakerName(ts.Person)
	if ts.PersonBy != "" {
		now += " (" + ts.PersonBy + ")"
	}
	if ts.Indicators != "" {
		now += " [" + ts.Indicators + "]"
	}
	fmt.Fprintf(&b, "speaker: %s", now)
	if prev, ok := previousSpeaker(stored); ok {
		fmt.Fprintf(&b, " — previous: %s", speakerName(prev))
		if prev != ts.Person {
			b.WriteString(" — speaker change")
		}
	}
	b.WriteString("\n")

	// The prefix: one line per part, never its text.
	toolCount, toolChars := toolsSize(prefix.Tools)
	fmt.Fprintf(&b, "prefix: rules %s · house structure %s · music %s · house profile %s · tools %d (%d chars) · examples %d · style %s\n",
		sized(prefix.Agent), sized(prefix.Structure), sized(prefix.Music), sized(prefix.Profile), toolCount, toolChars,
		len(prefix.Examples), sized(prefix.Style))

	// The history: one line per exchange.
	owned := 0
	for _, m := range stored {
		if m.Owner != "" {
			owned++
		}
	}
	fmt.Fprintf(&b, "history: %d messages, %d exchanges", len(stored), exchanges(stored))
	if owned > 0 {
		fmt.Fprintf(&b, " (%d woven for %s)", owned, speakerName(ts.Person))
	}
	b.WriteString("\n")
	for _, line := range historyLines(stored) {
		b.WriteString("  " + line + "\n")
	}

	// Layer 7, part by part.
	b.WriteString("layer 7:\n")
	part := func(name, from, text string) {
		if strings.TrimSpace(text) == "" {
			return
		}
		fmt.Fprintf(&b, "  %s (%s):\n    %s\n", name, from, strings.ReplaceAll(strings.TrimSpace(text), "\n", "\n    "))
	}
	part("time", "request", prompt.FormatTime(turn.Lang, turn.Now))
	part("channel", "the request's channel and room", turn.ChannelContext)
	part("device lines", "Home Assistant, the asking device", turn.DeviceHints)
	part("memory profile", "person "+speakerName(turn.Person), turn.PersonProfile)
	if len(turn.Memories) > 0 {
		part("memory hits", "person "+speakerName(turn.Person)+" and the house", "- "+strings.Join(turn.Memories, "\n- "))
	}
	part("talking point", "person "+speakerName(turn.Person), turn.TalkingPoint)
	part("message context", "the satellite, announced moments ago", turn.MessageContext)
	part("thread", "the thread", turn.Thread)
	part("open confirmation", "the conversation", turn.PendingConfirmation)
	if turn.Interrupted {
		part("cut-off answer", "the conversation", "heard up to: "+turn.HeardUpTo)
	}
	part("extra", "Home Assistant's extra_system_prompt", turn.Extra)
	part("text", "the speaker", turn.Text)
	return strings.TrimRight(b.String(), "\n")
}

// sized is a stable part as its size and a short hash.
func sized(s string) string {
	if s == "" {
		return "-"
	}
	sum := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%d chars #%s", len(s), hex.EncodeToString(sum[:3]))
}

func speakerName(person string) string {
	if person == "" {
		return "unknown"
	}
	return person
}

// exchanges counts the exchanges in stored rows: each starts with a user
// message.
func exchanges(stored []store.ChatMessage) int {
	n := 0
	for _, m := range stored {
		if m.Role == llm.RoleUser {
			n++
		}
	}
	return n
}

// previousSpeaker is the speaker of the last stored user message.
func previousSpeaker(stored []store.ChatMessage) (string, bool) {
	for i := len(stored) - 1; i >= 0; i-- {
		if stored[i].Role == llm.RoleUser {
			return stored[i].Speaker, true
		}
	}
	return "", false
}

// historyLines are the history's exchanges: time, speaker, the start of what
// was said (after the recorded form's header), and the tools called, a woven
// one with its owner.
func historyLines(stored []store.ChatMessage) []string {
	var out []string
	var cur *strings.Builder
	flush := func() {
		if cur != nil {
			out = append(out, cur.String())
		}
	}
	for _, m := range stored {
		switch {
		case m.Role == llm.RoleUser:
			flush()
			cur = &strings.Builder{}
			fmt.Fprintf(cur, "%s %s: %s", m.CreatedAt.Format("15:04"), speakerName(m.Speaker), saidIn(m.Content))
		case m.Role == llm.RoleAssistant && len(m.ToolCalls) > 0 && cur != nil:
			var calls []llm.ToolCall
			_ = json.Unmarshal(m.ToolCalls, &calls) // the history itself was read already
			for _, c := range calls {
				cur.WriteString(" → " + c.Function.Name)
				if m.Owner != "" {
					cur.WriteString(" [" + m.Owner + "]")
				}
			}
		}
	}
	flush()
	return out
}

// saidIn is the start of what was said in a stored user message: the text
// after its last header line, cut at 60 characters.
func saidIn(content string) string {
	if i := strings.LastIndex(content, "\n## "); i >= 0 {
		if j := strings.Index(content[i+1:], "\n"); j >= 0 {
			content = content[i+1+j+1:]
		}
	}
	content = strings.Join(strings.Fields(content), " ")
	if r := []rune(content); len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return content
}
