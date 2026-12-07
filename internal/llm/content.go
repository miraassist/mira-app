package llm

import (
	"encoding/json"
	"fmt"
	"strings"
)

// A message's content as a server sends it: a string, or a list of parts
// (docs/spec/models.md, decision 14). Mistral's own server sends a thinking
// model's content as a list: `thinking` parts, then `text` parts; in a stream
// first lists, then strings. The text parts are the answer; the thinking is
// left out, also from the history; a part of another type is left out and
// named, so the client logs it.

// UnreadableError is an answer with status 2xx that does not read as a chat
// answer (decision 15): not a lost connection, so it is not tried again.
type UnreadableError struct {
	// What is the part that did not read: "llm stream", "llm response".
	What string
	// Input is the event or body's start.
	Input string
	Err   error
}

func (e *UnreadableError) Error() string {
	if e.Input == "" {
		return fmt.Sprintf("decode %s: %v", e.What, e.Err)
	}
	return fmt.Sprintf("decode %s: %v (%s)", e.What, e.Err, e.Input)
}

func (e *UnreadableError) Unwrap() error { return e.Err }

// contentPart is one part of a content list.
type contentPart struct {
	Type string          `json:"type"`
	Text json.RawMessage `json:"text"`
}

// readContent is the answer's text of a content and the types of the parts
// left out that Mira does not know. A missing or null content is no text.
func readContent(raw json.RawMessage) (string, []string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil, nil
	}
	var s string
	if raw[0] == '"' {
		if err := json.Unmarshal(raw, &s); err != nil {
			return "", nil, fmt.Errorf("content is no string: %w (%.200q)", err, raw)
		}
		return s, nil, nil
	}
	var parts []json.RawMessage
	if err := json.Unmarshal(raw, &parts); err != nil {
		return "", nil, fmt.Errorf("content is neither a string nor a list: %w", err)
	}
	var text strings.Builder
	var unknown []string
	for _, p := range parts {
		var part contentPart
		if err := json.Unmarshal(p, &part); err != nil {
			return "", nil, fmt.Errorf("a part of the content is no object: %w", err)
		}
		switch part.Type {
		case "text":
			var t string
			if err := json.Unmarshal(part.Text, &t); err != nil {
				return "", nil, fmt.Errorf("a text part's text is no string: %w", err)
			}
			text.WriteString(t)
		case "thinking":
		default:
			unknown = append(unknown, part.Type)
		}
	}
	return text.String(), unknown, nil
}

// UnmarshalJSON reads a message whose content is a string or a list of
// parts; the parts of an unknown type are kept for the client's log line.
func (m *Message) UnmarshalJSON(data []byte) error {
	type plain Message
	var raw struct {
		plain
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("a message does not read: %w (%.200q)", err, data)
	}
	text, unknown, err := readContent(raw.Content)
	if err != nil {
		return err
	}
	*m = Message(raw.plain)
	m.Content = text
	m.unknownParts = strings.Join(unknown, ", ")
	return nil
}
