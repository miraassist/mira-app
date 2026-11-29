package picture

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/satellite"
	"github.com/miraassist/mira-app/internal/tools"
)

const answer = `{"conversation_id":"x","mime_type":"image/png","width":512,"height":512,"model":"sd-cpp-local","media_source_id":"media-source://ai_task/image/2026-11-29_181412_mira.png","url":"/ai_task/image/2026-11-29_181412_mira.png?authSig=abc"}`

// draw is one call of Draw as the test sees it: the description, and where
// the test sends the answer.
type draw struct {
	description string
	reply       chan drawReply
}

type drawReply struct {
	raw json.RawMessage
	err error
}

type shown struct {
	action string
	card   satellite.Card
}

type sent struct{ chat, url, caption string }

type env struct {
	d        *Drawer
	tool     tools.InternalTool
	draws    chan draw
	shown    chan shown
	sent     chan sent
	cleared  chan int
	clearErr error
	showErr  error
	sendErr  error
	jobs     sync.WaitGroup
	starts   atomic.Int32
	ctx      context.Context
	cancel   context.CancelFunc
	logs     *bytes.Buffer
	logMu    sync.Mutex
	clock    *clock.Fake
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{draws: make(chan draw), shown: make(chan shown, 4), sent: make(chan sent, 4), cleared: make(chan int, 4),
		logs: &bytes.Buffer{}, clock: clock.NewFake(time.Date(2026, 11, 29, 19, 0, 0, 0, time.UTC))}
	e.ctx, e.cancel = context.WithCancel(context.Background())
	t.Cleanup(func() { e.cancel(); e.jobs.Wait() })
	e.d = New(Options{
		Lang: i18n.DE,
		CardAction: func(_ context.Context, device string) string {
			return map[string]string{"show": "esphome.show_notify_picture"}[device]
		},
		BaseURL: func(context.Context) string { return "http://ha.local:8123/" },
		Draw: func(ctx context.Context, description string) (json.RawMessage, error) {
			dr := draw{description: description, reply: make(chan drawReply, 1)}
			select {
			case e.draws <- dr:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			select {
			case r := <-dr.reply:
				return r.raw, r.err
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
		Show: func(_ context.Context, action string, c satellite.Card) error {
			e.shown <- shown{action, c}
			return e.showErr
		},
		SendPhoto: func(_ context.Context, chat, url, caption string) error {
			e.sent <- sent{chat, url, caption}
			return e.sendErr
		},
		Clear: func(_ context.Context, days int) error {
			e.cleared <- days
			return e.clearErr
		},
		Start: func(job func(ctx context.Context)) {
			e.starts.Add(1)
			e.jobs.Add(1)
			go func() { defer e.jobs.Done(); job(e.ctx) }()
		},
		Clock:  e.clock,
		Logger: slog.New(slog.NewTextHandler(lockedWriter{e}, nil)),
	})
	e.tool = e.d.Tool()
	return e
}

type lockedWriter struct{ e *env }

func (w lockedWriter) Write(p []byte) (int, error) {
	w.e.logMu.Lock()
	defer w.e.logMu.Unlock()
	return w.e.logs.Write(p)
}

func (e *env) log() string {
	e.logMu.Lock()
	defer e.logMu.Unlock()
	return e.logs.String()
}

func (e *env) call(t *testing.T, inv tools.Invocation) string {
	t.Helper()
	if inv.Args == nil {
		inv.Args = json.RawMessage(`{"description":"a hedgehog with a lantern, storybook illustration","title":"Der Igel","line":"Eine Laterne im Wald"}`)
	}
	out, err := e.tool.Run(context.Background(), inv)
	if err != nil {
		t.Fatalf("draw_picture: %v", err)
	}
	return out
}

var atShow = tools.Invocation{Channel: config.ChannelVoice, DeviceID: "show", SessionKey: "voice:x"}

func TestTextsComplete(t *testing.T) {
	if missing := i18n.Missing(catalog); len(missing) > 0 {
		t.Errorf("texts missing: %v", missing)
	}
}

func TestDP01_TheModelIsToldWhatDrawPictureDoes(t *testing.T) {
	for _, lang := range []i18n.Lang{i18n.DE, i18n.EN} {
		tool := New(Options{Lang: lang}).Tool()
		if tool.Name != "draw_picture" {
			t.Fatalf("name %q", tool.Name)
		}
		var schema struct {
			Properties map[string]any `json:"properties"`
			Required   []string       `json:"required"`
		}
		if err := json.Unmarshal([]byte(tool.Schema), &schema); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{"description", "title", "line"} {
			if schema.Properties[p] == nil {
				t.Errorf("%s: no %s", lang, p)
			}
		}
		want := map[i18n.Lang][]string{
			i18n.DE: {"Bildschirm des Satelliten", "Telegram-Chat", "halbe Minute", "von selbst", "Nur dort, wo ein Skill es sagt"},
			i18n.EN: {"screen of the satellite", "Telegram chat", "half a minute", "by itself", "Only where a skill says so"},
		}[lang]
		for _, w := range want {
			if !strings.Contains(tool.Description, w) {
				t.Errorf("%s: description lacks %q", lang, w)
			}
		}
		english := map[i18n.Lang]string{i18n.DE: "auf Englisch", i18n.EN: "in English"}[lang]
		if !strings.Contains(schema.Properties["description"].(map[string]any)["description"].(string), english) {
			t.Errorf("%s: the description's field does not ask for English", lang)
		}
	}
}

func TestDP02_TheTurnDoesNotWaitForThePicture(t *testing.T) {
	e := newEnv(t)
	// The tool answers while nobody has taken the drawing yet: Draw blocks
	// until the test takes it below.
	if out := e.call(t, atShow); !strings.Contains(out, "von selbst") {
		t.Fatalf("answer %q", out)
	}
	dr := <-e.draws
	if dr.description != "a hedgehog with a lantern, storybook illustration" {
		t.Errorf("description %q", dr.description)
	}
	dr.reply <- drawReply{raw: json.RawMessage(answer)}
	got := <-e.shown
	if got.action != "esphome.show_notify_picture" {
		t.Errorf("action %q", got.action)
	}
	want := satellite.Card{Title: "Der Igel", Line: "Eine Laterne im Wald",
		Picture: "http://ha.local:8123/ai_task/image/2026-11-29_181412_mira.png?authSig=abc"}
	if got.card != want {
		t.Errorf("card %+v", got.card)
	}
}

func TestDP03_NoPlaceForAPicture(t *testing.T) {
	e := newEnv(t)
	for _, inv := range []tools.Invocation{
		{Channel: config.ChannelVoice, DeviceID: "dot", SessionKey: "voice:x"}, // a satellite without a screen
		{Channel: config.ChannelVoice, SessionKey: "voice:x"},                  // Home Assistant's chat
	} {
		if out := e.call(t, inv); !strings.Contains(out, "keinen Ort für ein Bild") {
			t.Errorf("%+v: answer %q", inv, out)
		}
	}
	if n := e.starts.Load(); n != 0 {
		t.Errorf("%d drawings started", n)
	}
}

func TestDP04_ThePreferredImageEntityIsUsed(t *testing.T) {
	// The call to Home Assistant is the app's (app.go, drawPicture): task
	// name Mira, the description, no entity_id.
	data := DrawData("a lighthouse")
	if data["task_name"] != "Mira" || data["instructions"] != "a lighthouse" {
		t.Errorf("data %v", data)
	}
	if _, ok := data["entity_id"]; ok {
		t.Errorf("entity_id given: %v", data)
	}
}

func TestDP05_NoImageGeneratorMakesARepair(t *testing.T) {
	e := newEnv(t)
	e.call(t, atShow)
	dr := <-e.draws
	dr.reply <- drawReply{err: &haws.Error{Command: "call_service", Code: "service_validation_error",
		Message: "No entity_id provided and no preferred entity set"}}
	e.jobs.Wait()
	if p := e.d.Problem(); !strings.Contains(p, "no preferred entity set") {
		t.Errorf("problem %q", p)
	}
	if !strings.Contains(e.log(), "no image generator") {
		t.Errorf("log %s", e.log())
	}
	if len(e.shown) > 0 {
		t.Error("a card was shown")
	}
	select {
	case dr := <-e.draws:
		t.Errorf("tried again: %q", dr.description)
	default:
	}
}

func TestDP05_ARepairGoesWhenAPictureIsDrawn(t *testing.T) {
	e := newEnv(t)
	e.d.setProblem("Home Assistant hat kein Bild gemalt: x")
	e.call(t, atShow)
	(<-e.draws).reply <- drawReply{raw: json.RawMessage(answer)}
	<-e.shown
	if p := e.d.Problem(); p != "" {
		t.Errorf("problem %q", p)
	}
}

func TestDP06_AFailedDrawingLeavesATraceAndIsNotRepeated(t *testing.T) {
	e := newEnv(t)
	e.call(t, atShow)
	(<-e.draws).reply <- drawReply{err: &haws.Error{Command: "call_service", Code: "home_assistant_error",
		Message: "Error talking to API"}}
	e.jobs.Wait()
	log := e.log()
	if !strings.Contains(log, "drawing failed") || !strings.Contains(log, "a hedgehog with a lantern") || !strings.Contains(log, "Error talking to API") {
		t.Errorf("log %s", log)
	}
	if e.d.Problem() != "" {
		t.Errorf("a provider's failure made a repair: %q", e.d.Problem())
	}
	select {
	case dr := <-e.draws:
		t.Errorf("tried again: %q", dr.description)
	default:
	}
}

func TestDP06_AnAnswerWithoutAnAddressLeavesATrace(t *testing.T) {
	e := newEnv(t)
	e.call(t, atShow)
	(<-e.draws).reply <- drawReply{raw: json.RawMessage(`{"model":"x"}`)}
	e.jobs.Wait()
	if !strings.Contains(e.log(), "no picture address") || !strings.Contains(e.log(), `{\"model\":\"x\"}`) {
		t.Errorf("log %s", e.log())
	}
}

func TestDP07_AnOlderPictureDoesNotReplaceANewerCard(t *testing.T) {
	e := newEnv(t)
	e.call(t, atShow)
	first := <-e.draws
	e.call(t, atShow)
	second := <-e.draws
	// The second is drawn and shown before the first.
	second.reply <- drawReply{raw: json.RawMessage(answer)}
	<-e.shown
	first.reply <- drawReply{raw: json.RawMessage(answer)}
	e.jobs.Wait()
	if len(e.shown) > 0 {
		t.Errorf("the older picture replaced the newer card: %+v", <-e.shown)
	}
	if !strings.Contains(e.log(), "this one is dropped") {
		t.Errorf("log %s", e.log())
	}
}

func TestDP07_OnTelegramBothPicturesAreSent(t *testing.T) {
	e := newEnv(t)
	inv := tools.Invocation{Channel: config.ChannelTelegram, SessionKey: "telegram:notify.telegram_anna"}
	e.call(t, inv)
	first := <-e.draws
	e.call(t, inv)
	second := <-e.draws
	second.reply <- drawReply{raw: json.RawMessage(answer)}
	<-e.sent
	first.reply <- drawReply{raw: json.RawMessage(answer)}
	<-e.sent
}

func TestDP08_APictureGoesIntoTheTelegramChat(t *testing.T) {
	e := newEnv(t)
	e.call(t, tools.Invocation{Channel: config.ChannelTelegram, SessionKey: "telegram:notify.telegram_anna", Person: "anna"})
	(<-e.draws).reply <- drawReply{raw: json.RawMessage(answer)}
	got := <-e.sent
	want := sent{chat: "notify.telegram_anna", url: "http://ha.local:8123/ai_task/image/2026-11-29_181412_mira.png?authSig=abc",
		caption: "Der Igel\nEine Laterne im Wald"}
	if got != want {
		t.Errorf("sent %+v", got)
	}
	// Plain text: the app's call (app.go) sets parse_mode.
	if data := PhotoData("notify.telegram_anna", "u", "a_b"); data["parse_mode"] != "plain_text" || data["caption"] != "a_b" {
		t.Errorf("photo data %v", data)
	}
}

func TestDP09_ARefusedPhotoLeavesATrace(t *testing.T) {
	e := newEnv(t)
	e.sendErr = errors.New("chat not found")
	e.call(t, tools.Invocation{Channel: config.ChannelTelegram, SessionKey: "telegram:notify.telegram_anna"})
	(<-e.draws).reply <- drawReply{raw: json.RawMessage(answer)}
	<-e.sent
	e.jobs.Wait()
	log := e.log()
	if !strings.Contains(log, "telegram refused the picture") || !strings.Contains(log, "notify.telegram_anna") ||
		!strings.Contains(log, "telegram_bot.send_photo") || !strings.Contains(log, "chat not found") {
		t.Errorf("log %s", log)
	}
	select {
	case s := <-e.sent:
		t.Errorf("tried again: %+v", s)
	default:
	}
}

func TestDP10_OldPicturesAreDeleted(t *testing.T) {
	e := newEnv(t)
	e.clearErr = errors.New("home assistant rejected call_service: boom (unknown_error)")
	done := make(chan error, 1)
	go func() { done <- e.d.Clean(e.ctx) }()
	if days := <-e.cleared; days != 1 {
		t.Errorf("days %d", days)
	}
	<-e.clock.AwaitWaiters(1)
	if !strings.Contains(e.log(), "could not delete old pictures") {
		t.Errorf("log %s", e.log())
	}
	e.clearErr = nil
	e.clock.Advance(CleanEvery)
	if days := <-e.cleared; days != 1 {
		t.Errorf("days %d", days)
	}
	<-e.clock.AwaitWaiters(1)
	e.cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("Clean ended with %v", err)
	}
}

// The service stopping while a picture is drawn ends the job with a trace.
func TestAStoppingServiceDropsThePicture(t *testing.T) {
	e := newEnv(t)
	e.call(t, atShow)
	<-e.draws
	e.cancel()
	e.jobs.Wait()
	if !strings.Contains(e.log(), "the service stops") {
		t.Errorf("log %s", e.log())
	}
}
