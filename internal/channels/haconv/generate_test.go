package haconv

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/llm"
)

// The cause comes first only where it is one (docs/spec/generation-tasks.md,
// The service, 2): "cannot reach" only for a failed connection, not for a
// run's own errors.
func TestModelCauseSaysUnreachableOnlyForAConnection(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{
		{&llm.Error{StatusCode: 401}, "the model refuses Mira's key: "},
		{&llm.UnreadableError{What: "llm response", Err: errors.New("x")}, "the model answers in a form Mira cannot read: "},
		{fmt.Errorf("run: %w", agent.ErrOutput), "the answer does not follow the structure: "},
		{fmt.Errorf("call llm: %w", &url.Error{Op: "Post", URL: "http://m/v1", Err: errors.New("connection refused")}), "Mira cannot reach the model: "},
		{context.DeadlineExceeded, "Mira cannot reach the model: "},
		{agent.ErrNoAnswer, ""},
		{fmt.Errorf("x %w", agent.ErrPrivacy), ""},
		{errors.New("no model \"x\""), ""},
	} {
		if got := modelCause(c.err, "model"); got != c.want {
			t.Errorf("%v: %q, want %q", c.err, got, c.want)
		}
	}
}
