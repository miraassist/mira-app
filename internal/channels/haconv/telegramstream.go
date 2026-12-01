package haconv

import (
	"strings"
	"unicode"

	"github.com/miraassist/mira-app/internal/channels/telegram"
	"github.com/miraassist/mira-app/internal/conversation"
)

// telegramStream turns the pieces of a Telegram turn into the lines the
// integration sends while the answer is written
// (docs/spec/telegram-streaming.md, decisions 2 to 4): {"draft": html} at
// the end of each sentence or paragraph, with the part being written as
// Telegram's HTML; {"part": html} for a part of a long answer that is
// complete. A tool call starts the text anew: the model's sentence before
// its tools is replaced by the answer after them (example dialogue 2).
type telegramStream struct {
	lines *lineWriter
	text  strings.Builder
	// parts is how many complete parts of the text went out; draft the
	// part and the length of the last draft.
	parts      int
	draftPart  int
	draftUpTo  int
	draftSince bool
}

func (s *telegramStream) piece(p conversation.Piece) {
	if p.Tool != nil {
		if !p.Tool.Done {
			s.text.Reset()
			s.parts, s.draftPart, s.draftUpTo, s.draftSince = 0, 0, 0, false
		}
		return
	}
	s.text.WriteString(p.Text)
	parts := telegram.Split(s.text.String(), telegram.MaxMessageLen)
	// Every part but the last is complete: its cut no longer moves.
	for ; s.parts < len(parts)-1; s.parts++ {
		s.lines.write(map[string]string{"part": telegram.ToHTML(parts[s.parts])})
	}
	current := parts[len(parts)-1]
	end := sentenceEnd(current)
	if end == 0 {
		return
	}
	if s.draftSince && s.draftPart == len(parts)-1 && end <= s.draftUpTo {
		return
	}
	s.draftPart, s.draftUpTo, s.draftSince = len(parts)-1, end, true
	s.lines.write(map[string]string{"draft": telegram.ToHTML(strings.TrimSpace(current[:end]))})
}

// sentenceEnd is the length of text up to its last complete sentence or
// line: after ".", "!", "?" or "…" followed by a space or a line break, or
// after a line break; 0 when there is none yet.
func sentenceEnd(text string) int {
	runes := []rune(text)
	for i := len(runes) - 1; i >= 0; i-- {
		switch r := runes[i]; {
		case r == '\n':
			return len(string(runes[:i+1]))
		case unicode.IsSpace(r) && i > 0 && strings.ContainsRune(".!?…", runes[i-1]):
			return len(string(runes[:i]))
		}
	}
	return 0
}
