package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// A content that is a list, and an answer that cannot be read
// (docs/spec/models.md, decisions 14 and 15). The answers in testdata/mistral
// are recorded from Mistral's own server on 2026-12-07 (the long stream cut to
// its first thinking events, the transition and the answer).

// rawServer answers every request with body and counts the requests; the
// request's body is kept.
type rawServer struct {
	srv   *httptest.Server
	calls atomic.Int32
	last  atomic.Value // []byte
}

func newRawServer(t *testing.T, status int, body string) *rawServer {
	t.Helper()
	s := &rawServer{}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.calls.Add(1)
		var b []byte
		b, _ = readAll(r)
		s.last.Store(b)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.srv.Close)
	return s
}

func readAll(r *http.Request) ([]byte, error) {
	var sb strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := r.Body.Read(buf)
		sb.Write(buf[:n])
		if err != nil {
			return []byte(sb.String()), nil
		}
	}
}

func recorded(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/mistral/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// mistralClient talks to s as if it were api.mistral.ai.
func mistralClient(t *testing.T, s *rawServer, opts llm.Options) *llm.Client {
	t.Helper()
	base, _ := url.Parse(s.srv.URL)
	opts.BaseURL = "https://api.mistral.ai/v1"
	if opts.Model == "" {
		opts.Model = "mistral-large-latest"
	}
	opts.HTTPClient = &http.Client{Transport: toServer{base}}
	return llm.New(opts)
}

var question = []llm.Message{{Role: llm.RoleUser, Content: "Wie spät ist es in Berlin, wenn es in New York 9 Uhr ist? Ein Satz."}}

// MO-73 A streamed content that is a list gives the text parts as the answer
func TestMO73_AStreamedContentThatIsAListGivesTheTextPartsAsTheAnswer(t *testing.T) {
	s := newRawServer(t, 200, recorded(t, "stream-small-high.txt"))
	var passed []string
	resp, err := mistralClient(t, s, llm.Options{Model: "mistral-small-latest"}).ChatStream(context.Background(),
		llm.ChatRequest{Messages: question}, func(text string) { passed = append(passed, text) })
	if err != nil {
		t.Fatal(err)
	}
	want := "In Berlin ist es dann 15 Uhr (wenn New York in der Sommerzeit ist) oder 14 Uhr (wenn New York in der Standardzeit ist)."
	if got := resp.Choices[0].Message.Content; got != want {
		t.Errorf("answer %q", got)
	}
	if strings.Join(passed, "") != want || len(passed) < 2 {
		t.Errorf("passed on %q", passed)
	}
	// A tool call after the thinking, with no content at all.
	s = newRawServer(t, 200, recorded(t, "stream-large-low-tool.txt"))
	resp, err = mistralClient(t, s, llm.Options{}).ChatStream(context.Background(), llm.ChatRequest{Messages: question}, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	m := resp.Choices[0].Message
	if m.Content != "" || len(m.ToolCalls) != 1 || m.ToolCalls[0].Function.Name != "licht_schalten" ||
		m.ToolCalls[0].Function.Arguments != `{"raum": "Küche", "an": true}` || resp.Choices[0].FinishReason != "tool_calls" {
		t.Errorf("tool call: %+v, finish %q", m, resp.Choices[0].FinishReason)
	}
}

// MO-74 A content that is a list without a stream gives the text parts as the answer
func TestMO74_AContentThatIsAListWithoutAStreamGivesTheTextPartsAsTheAnswer(t *testing.T) {
	for _, c := range []struct{ file, want string }{
		{"nostream-small-high.json", "In Berlin ist es dann 15 Uhr."},
		{"nostream-large-low.json", "Wenn es in New York 9 Uhr ist, ist es in Berlin 15 Uhr (3 Uhr nachmittags)."},
	} {
		s := newRawServer(t, 200, recorded(t, c.file))
		resp, err := mistralClient(t, s, llm.Options{}).Chat(context.Background(), llm.ChatRequest{Messages: question})
		if err != nil {
			t.Fatalf("%s: %v", c.file, err)
		}
		m := resp.Choices[0].Message
		if m.Content != c.want {
			t.Errorf("%s: answer %q", c.file, m.Content)
		}
		// The history keeps only the text: a message sent back has a string.
		raw, _ := json.Marshal(m)
		if strings.Contains(string(raw), "thinking") || !strings.Contains(string(raw), `"content":"`) {
			t.Errorf("%s: sent back as %s", c.file, raw)
		}
	}
}

// MO-75 A part of an unknown type is left out with a log line
func TestMO75_APartOfAnUnknownTypeIsLeftOutWithALogLine(t *testing.T) {
	body := `{"id":"x","model":"m","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":[
{"type":"thinking","thinking":[{"type":"text","text":"hm"}]},{"type":"image_url","image_url":"https://example.org/a.png"},{"type":"text","text":"Es ist zehn Uhr."}]}}]}`
	s := newRawServer(t, 200, body)
	log, lines := logcap.Logger()
	resp, err := mistralClient(t, s, llm.Options{Log: log}).Chat(context.Background(), llm.ChatRequest{Messages: question})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Choices[0].Message.Content != "Es ist zehn Uhr." {
		t.Errorf("answer %q", resp.Choices[0].Message.Content)
	}
	if out := lines.String(); strings.Count(out, "left out") != 1 || !strings.Contains(out, "types=image_url") {
		t.Errorf("log:\n%s", out)
	}
	// The same in a stream.
	stream := `data: {"id":"x","model":"m","choices":[{"index":0,"delta":{"content":[{"type":"audio","data":"…"},{"type":"text","text":"Zehn."}]}}]}

data: {"id":"x","model":"m","choices":[{"index":0,"delta":{"content":""},"finish_reason":"stop"}]}

data: [DONE]
`
	s = newRawServer(t, 200, stream)
	log, lines = logcap.Logger()
	resp, err = mistralClient(t, s, llm.Options{Log: log}).ChatStream(context.Background(), llm.ChatRequest{Messages: question}, func(string) {})
	if err != nil || resp.Choices[0].Message.Content != "Zehn." || !strings.Contains(lines.String(), "types=audio") {
		t.Errorf("stream: %v %+v\n%s", err, resp, lines.String())
	}
}

// MO-76 An answer that cannot be read is not tried again
func TestMO76_AnAnswerThatCannotBeReadIsNotTriedAgain(t *testing.T) {
	for _, c := range []struct {
		name, body string
		stream     bool
		input      string
	}{
		{"a stream event", "data: {\"choices\":[{\"delta\":{\"content\":{\"type\":\"text\"}}}]}\n\n", true, `event: {"choices"`},
		{"a part that is no object", "data: {\"choices\":[{\"delta\":{\"content\":[\"Hallo\"]}}]}\n\n", true, `event: {"choices"`},
		{"a body", `{"choices":[{"message":{"role":"assistant","content":42}}]}`, false, `body: {"choices"`},
		{"no choices", `{"id":"x","choices":[]}`, false, `body: {"id":"x"`},
	} {
		s := newRawServer(t, 200, c.body)
		cl := mistralClient(t, s, llm.Options{MaxRetries: 2, Clock: clock.NewFake(time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC))})
		var err error
		if c.stream {
			_, err = cl.ChatStream(context.Background(), llm.ChatRequest{Messages: question}, func(string) {})
		} else {
			_, err = cl.Chat(context.Background(), llm.ChatRequest{Messages: question})
		}
		var unreadable *llm.UnreadableError
		if !errors.As(err, &unreadable) || !strings.Contains(err.Error(), c.input) || llm.Cause(err) != llm.CauseUnreadable {
			t.Errorf("%s: err %v", c.name, err)
		}
		if n := s.calls.Load(); n != 1 {
			t.Errorf("%s: asked %d times", c.name, n)
		}
	}
}

// MO-78 reasoning_effort goes to Mistral as the model's setting says
func TestMO78_ReasoningEffortGoesToMistralAsTheModelsSettingSays(t *testing.T) {
	for _, effort := range []string{"low", ""} {
		s := newRawServer(t, 200, recorded(t, "nostream-large-low.json"))
		if _, err := mistralClient(t, s, llm.Options{}).Chat(context.Background(),
			llm.ChatRequest{Messages: question, ReasoningEffort: effort}); err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		json.Unmarshal(s.last.Load().([]byte), &body)
		if effort == "low" && body["reasoning_effort"] != "low" || effort == "" && body["reasoning_effort"] != nil {
			t.Errorf("%q: sent %v", effort, body["reasoning_effort"])
		}
		if body["thinking"] != nil {
			t.Errorf("%q: thinking sent to Mistral: %v", effort, body["thinking"])
		}
	}
	// Mistral Large refuses none with a 400 that names it (recorded): the
	// request's error, as any other refused request, with the server's words.
	s := newRawServer(t, 400, recorded(t, "large-none.json"))
	_, err := mistralClient(t, s, llm.Options{}).Chat(context.Background(), llm.ChatRequest{Messages: question, ReasoningEffort: "none"})
	if err == nil || !strings.Contains(err.Error(), "reasoning_effort none is not supported for this model") || s.calls.Load() != 1 {
		t.Errorf("none at Large: %v, asked %d times", err, s.calls.Load())
	}
}
