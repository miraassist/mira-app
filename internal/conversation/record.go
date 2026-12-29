package conversation

import (
	"encoding/json"
	"strings"

	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/store"
)

// recorded is what a history keeps of an exchange
// (docs/spec/context-history.md, steps 2 and 3): the request in its recorded
// form with its speaker, then the model's messages, where a personal tool's
// call and result are the speaker's. A model answer that calls personal and
// other tools at once is split into two, the shared calls first, each
// followed by its results (decision 17). An unknown speaker owns nothing:
// the tools gave them only the house's. foreign: third-party text came into
// the turn, so every message of it is marked (docs/spec/third-party-mark.md).
func (e *Engine) recorded(turn prompt.Turn, added []llm.Message, foreign bool) []store.ChatMessage {
	rows := toStore(added)
	for i := range rows {
		rows[i].Foreign = foreign
	}
	if len(rows) == 0 {
		return rows
	}
	rows[0].Content = turn.Recorded()
	rows[0].Speaker = turn.Person
	if turn.Person == "" {
		return rows
	}
	out := make([]store.ChatMessage, 0, len(rows)+1)
	out = append(out, rows[0])
	for i := 1; i < len(added); i++ {
		m := added[i]
		if m.Role != llm.RoleAssistant || len(m.ToolCalls) == 0 {
			out = append(out, rows[i])
			continue
		}
		// The answer's results follow it.
		j := i + 1
		for j < len(added) && added[j].Role == llm.RoleTool {
			j++
		}
		var shared, personal []llm.ToolCall
		for _, c := range m.ToolCalls {
			if e.personalTool(c.Function.Name) {
				personal = append(personal, c)
			} else {
				shared = append(shared, c)
			}
		}
		isPersonal := map[string]bool{}
		for _, c := range personal {
			isPersonal[c.ID] = true
		}
		results := func(own bool) []store.ChatMessage {
			var rs []store.ChatMessage
			for k := i + 1; k < j; k++ {
				if isPersonal[added[k].ToolCallID] == own {
					r := rows[k]
					if own {
						r.Owner = turn.Person
					}
					rs = append(rs, r)
				}
			}
			return rs
		}
		switch {
		case len(personal) == 0:
			out = append(out, rows[i:j]...)
		case len(shared) == 0:
			r := rows[i]
			r.Owner = turn.Person
			out = append(out, r)
			out = append(out, results(true)...)
		default:
			a := rows[i]
			a.ToolCalls, _ = json.Marshal(shared)
			out = append(out, a)
			out = append(out, results(false)...)
			b := store.ChatMessage{Role: llm.RoleAssistant, Owner: turn.Person, Foreign: foreign}
			b.ToolCalls, _ = json.Marshal(personal)
			out = append(out, b)
			out = append(out, results(true)...)
		}
		i = j - 1
	}
	return out
}

// personalTool says whether the tool the model called is a personal one.
func (e *Engine) personalTool(name string) bool {
	if e.tools == nil {
		return false
	}
	spec, ok := e.tools.Lookup(name)
	return ok && spec.Personal
}

// kept says whether a history already holds an announcement's text.
func kept(stored []store.ChatMessage, text string) bool {
	text = strings.TrimSpace(text)
	for _, m := range stored {
		if m.Role == llm.RoleUser && strings.Contains(m.Content, text) {
			return true
		}
	}
	return false
}
