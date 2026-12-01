package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
)

// Said is a tool's answer when it could not do what was asked, for a reason
// the model must hear and pass on: a wrong argument, a service that is down,
// a rule that does not run (docs/spec/fallbacks.md, decision 6). The model
// gets Text as the tool's result, marked as an error; Err, when set, is the
// cause, which the registry logs with the tool. A tool returns it as its
// error, so an error never turns into a quiet "nil" in the tool's code.
type Said struct {
	Text string
	Err  error
}

// Say is a Said with its text and cause (nil when there is none).
func Say(text string, cause error) error { return &Said{Text: text, Err: cause} }

func (s *Said) Error() string {
	if s.Err == nil {
		return s.Text
	}
	return s.Text + ": " + s.Err.Error()
}

func (s *Said) Unwrap() error { return s.Err }

// failed is what the model gets for a tool's error: a Said's text, any
// other error as "Fehler: …"; both marked as an error. A Said with a cause
// leaves a log line naming the tool and the cause.
func failed(inv Invocation, err error) (string, bool, error) {
	if s, ok := errors.AsType[*Said](err); ok {
		if s.Err != nil {
			slog.Warn("a tool could not do it; the model is told", "tool", inv.Name, "said", s.Text, "error", s.Err)
		}
		return s.Text, true, nil
	}
	return "Fehler: " + err.Error(), true, nil
}

// ToModel is what the model gets from an internal tool's return: its text,
// or for an error a Said's text or "Fehler: …", and whether it is an error.
func ToModel(out string, err error) (string, bool) {
	if err == nil {
		return out, false
	}
	text, isErr, _ := failed(Invocation{}, err)
	return text, isErr
}

// ParseArgs reads a call's arguments into v; arguments that are no JSON
// object as the tool's schema asks are an error naming the tool and their
// start (docs/spec/fallbacks.md, decision 5), which the model gets.
func ParseArgs(inv Invocation, v any) error {
	if err := json.Unmarshal(inv.Args, v); err != nil {
		return fmt.Errorf("the arguments of %s are not as its schema asks: %w (%.200q)", inv.Name, err, string(inv.Args))
	}
	return nil
}
