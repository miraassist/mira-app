package agent

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/llm"
)

// TU-06 A decision model's answer is counted with its tokens under its
// entry's name; one without usage as such; the page's trial not at all.
func TestTU06_ADecisionModelsAnswerIsCountedWithItsTokens(t *testing.T) {
	e := setup(t)
	noUsage := tried[:strings.Index(tried, `,"usage"`)] + "}"
	srv := newSysOne(t, func(n int32, w http.ResponseWriter, r *http.Request) {
		if n == 2 {
			answerWith(200, noUsage)(n, w, r)
			return
		}
		answerWith(200, tried)(n, w, r)
	})
	type counted struct {
		entry string
		u     llm.CallUsage
	}
	var got []counted
	e.opts.Used = func(_ context.Context, entry string, u llm.CallUsage) { got = append(got, counted{entry, u}) }
	withJev(t, e, srv, clock.Real(), nil)
	for _, ctx := range []context.Context{context.Background(), context.Background(), llm.Uncounted(context.Background())} {
		if _, err := e.rt.DecideOn(ctx, "jev", threeQuestions(), CallContext{}); err != nil {
			t.Fatal(err)
		}
	}
	if len(got) != 2 || got[0] != (counted{"jev", llm.CallUsage{Model: "typesafe/jev-1.14", Prompt: 431, Completion: 72}}) ||
		got[1] != (counted{"jev", llm.CallUsage{Model: "typesafe/jev-1.14", NoUsage: true}}) {
		t.Errorf("counted %+v", got)
	}
}
