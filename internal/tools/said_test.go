package tools

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// FB-32 A tool that could not do it is an error for the model, with its
// cause in the log; any other error is "Fehler: …".
func TestFB32_a_tool_that_could_not_do_it_is_an_error_for_the_model(t *testing.T) {
	lines := logcap.Default(t)
	reg := NewRegistry(nil,
		InternalTool{Name: "said", Run: func(context.Context, Invocation) (string, error) {
			return "", Say("Die Radiosuche ist gerade nicht möglich.", errors.New("connection refused"))
		}},
		InternalTool{Name: "plain", Run: func(context.Context, Invocation) (string, error) {
			return "", errors.New("kaputt")
		}},
		InternalTool{Name: "nocause", Run: func(context.Context, Invocation) (string, error) {
			return "", Say("Die Regel lädt nicht: call.nope", nil)
		}})
	ctx := context.Background()
	out, isErr, err := reg.Execute(ctx, Invocation{Name: "said"})
	if err != nil || !isErr || out != "Die Radiosuche ist gerade nicht möglich." {
		t.Errorf("said: %q %v %v", out, isErr, err)
	}
	<-lines.Await("level=WARN", "tool=said", "connection refused")
	if out, isErr, err := reg.Execute(ctx, Invocation{Name: "plain"}); err != nil || !isErr || out != "Fehler: kaputt" {
		t.Errorf("plain: %q %v %v", out, isErr, err)
	}
	if out, isErr, err := reg.Execute(ctx, Invocation{Name: "nocause"}); err != nil || !isErr || out != "Die Regel lädt nicht: call.nope" ||
		lines.Line("tool=nocause") != "" {
		t.Errorf("nocause: %q %v %v, log:\n%s", out, isErr, err, lines)
	}
	if text, isErr := ToModel("gut", nil); text != "gut" || isErr {
		t.Errorf("ToModel without an error: %q %v", text, isErr)
	}
}

// ParseArgs names the tool and the start of arguments that do not parse
// (docs/spec/fallbacks.md, decision 5).
func TestParseArgsNamesToolAndArguments(t *testing.T) {
	var a struct {
		Step int `json:"step"`
	}
	err := ParseArgs(Invocation{Name: "volume", Args: []byte(`{"step":"lauter"}`)}, &a)
	if err == nil || !strings.Contains(err.Error(), "volume") || !strings.Contains(err.Error(), `lauter`) {
		t.Errorf("err = %v", err)
	}
	if err := ParseArgs(Invocation{Name: "volume", Args: []byte(`{"step":2}`)}, &a); err != nil || a.Step != 2 {
		t.Errorf("good arguments: %v %+v", err, a)
	}
}
