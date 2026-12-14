// Package picture is draw_picture (docs/spec/pictures.md): Mira draws a
// picture with Home Assistant's AI task and shows it where the turn is, as a
// card on the asking satellite's screen or as a photo in the Telegram chat.
// The turn does not wait for it: the tool starts the drawing and answers at
// once; the picture comes when Home Assistant's action returns.
package picture

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/satellite"
	"github.com/miraassist/mira-app/internal/tools"
)

const (
	// Tool is the tool's name.
	Tool = "draw_picture"
	// TaskName is the AI task's name; Home Assistant puts it into the
	// picture's file name.
	TaskName = "Mira"
	// DrawBound bounds one drawing: a local model took 22 to 26 s on the test
	// HA (pictures.md, What Home Assistant gives).
	DrawBound = 3 * time.Minute
	// CleanEvery is how often old pictures are deleted, KeepDays how old they
	// may get (pictures.md, decision 8).
	CleanEvery = 24 * time.Hour
	KeepDays   = 1
)

// Options are what draw_picture needs from Home Assistant.
type Options struct {
	Lang i18n.Lang
	// CardAction is the card action of a satellite's device; "" if it has
	// none (as for display_card).
	CardAction func(ctx context.Context, deviceID string) string
	// BaseURL is Home Assistant's address as satellites and Home Assistant
	// itself reach it.
	BaseURL func(ctx context.Context) string
	// Draw calls ai_task.generate_image with the description and returns its
	// answer.
	Draw func(ctx context.Context, description string) (json.RawMessage, error)
	// Show calls a card action.
	Show func(ctx context.Context, action string, c satellite.Card) error
	// SendPhoto sends a picture by its address to a Telegram chat's notify
	// entity, with a caption as plain text.
	SendPhoto func(ctx context.Context, chat, url, caption string) error
	// Clear calls ai_task.clear_images.
	Clear func(ctx context.Context, days int) error
	// Start runs a job bound to the service, not to the turn: its context ends
	// when the service stops.
	Start  func(job func(ctx context.Context))
	Clock  clock.Clock
	Logger *slog.Logger
}

// Drawer is draw_picture and the deletion of old pictures.
type Drawer struct {
	o Options
	t texts

	mu sync.Mutex
	// calls counts the calls per satellite device; shown is the number of the
	// call whose card is up there (pictures.md, Two pictures for one
	// satellite).
	calls, shown map[string]int
	// problem is why Home Assistant cannot draw (no image generator); "" when
	// it drew last time or never failed so.
	problem string
}

// New makes the drawer.
func New(o Options) *Drawer {
	o.Clock = clock.Or(o.Clock)
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Drawer{o: o, t: i18n.Pick(catalog, o.Lang), calls: map[string]int{}, shown: map[string]int{}}
}

type texts struct {
	desc, descDesc, titleDesc, lineDesc string
	started, noPlace, problem           string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		desc:      "Malt ein Bild zu deiner Antwort und zeigt es dort, wo gerade gesprochen wird: als Karte auf dem Bildschirm des Satelliten (das Bild über den ganzen Bildschirm, darüber Titel und Zeile) oder als Foto im Telegram-Chat (Titel und Zeile darunter). Das Malen dauert etwa eine halbe Minute; das Bild kommt von selbst, also mach gleich weiter und warte nicht darauf. Was darauf zu sehen ist, sagst du auch. Nur dort, wo ein Skill es sagt.",
		descDesc:  "Was das Bild zeigen soll, auf Englisch, als kurze Bildbeschreibung: Motiv, Ort, Stimmung, Stil (etwa „a small hedgehog with a glowing lantern in a forest at night, storybook illustration“).",
		titleDesc: "Titel, kurz (höchstens 40 Zeichen).",
		lineDesc:  "Eine Zeile, ein Stichwort statt eines Satzes (etwa 50 Zeichen; mehr wird auf dem Bildschirm abgeschnitten).",
		started:   "Das Bild wird gemalt und kommt in etwa einer halben Minute von selbst. Mach gleich weiter und erwähne die Wartezeit nicht.",
		noPlace:   "Hier gibt es keinen Ort für ein Bild (keinen Bildschirm, keinen Telegram-Chat). Mach ohne weiter und erwähne es nicht.",
		problem:   "Home Assistant hat kein Bild gemalt: %v",
	},
	i18n.EN: {
		desc:      "Draws a picture to go with your answer and shows it where the conversation is: as a card on the screen of the satellite being spoken at (the picture over the whole screen, with the title and the line over it) or as a photo in the Telegram chat (with the title and the line below). Drawing takes about half a minute; the picture comes by itself, so go on at once and do not wait for it. Say what is on it as well. Only where a skill says so.",
		descDesc:  "What the picture shows, in English, as a short image description: subject, place, mood, style (such as \"a small hedgehog with a glowing lantern in a forest at night, storybook illustration\").",
		titleDesc: "Title, short (at most 40 characters).",
		lineDesc:  "One line, a note rather than a sentence (about 50 characters; more is cut off on a screen).",
		started:   "The picture is being drawn and comes by itself in about half a minute. Go on at once and do not mention the wait.",
		noPlace:   "There is no place for a picture here (no screen, no Telegram chat). Go on without it and do not mention it.",
		problem:   "Home Assistant drew no picture: %v",
	},
	i18n.IT: {
		desc:      "Disegna un'immagine per accompagnare la tua risposta e la mostra dove si svolge la conversazione: come scheda sullo schermo del satellite a cui si sta parlando (l'immagine su tutto lo schermo, con sopra il titolo e la riga) oppure come foto nella chat di Telegram (con il titolo e la riga sotto). Il disegno richiede circa mezzo minuto; l'immagine arriva da sola, quindi continua subito e non aspettarla. Di' anche che cosa c'è sopra. Solo dove lo dice una skill.",
		descDesc:  "Che cosa mostra l'immagine, in inglese, come breve descrizione: soggetto, luogo, atmosfera, stile (ad esempio \"a small hedgehog with a glowing lantern in a forest at night, storybook illustration\").",
		titleDesc: "Titolo, breve (al massimo 40 caratteri).",
		lineDesc:  "Una riga, una parola chiave anziché una frase (circa 50 caratteri; il resto viene tagliato su uno schermo).",
		started:   "L'immagine viene disegnata e arriva da sola tra circa mezzo minuto. Continua subito e non menzionare l'attesa.",
		noPlace:   "Qui non c'è un posto per un'immagine (nessuno schermo, nessuna chat di Telegram). Continua senza e non menzionarlo.",
		problem:   "Home Assistant non ha disegnato nessuna immagine: %v",
	},
}

type args struct {
	Description string `json:"description"`
	Title       string `json:"title"`
	Line        string `json:"line"`
}

// place is where a picture goes: a satellite's card action or a Telegram
// chat.
type place struct {
	device, action string // a satellite
	chat           string // a Telegram chat's notify entity
	call           int    // the call's number at the satellite
}

func (p place) String() string {
	if p.chat != "" {
		return p.chat
	}
	return p.action
}

// Tool is draw_picture.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (d *Drawer) Tool() tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(catalog, l).desc }
	schema := func(l i18n.Lang) string {
		t := i18n.Pick(catalog, l)
		return fmt.Sprintf(`{"type":"object","properties":{"description":{"type":"string","description":%q},"title":{"type":"string","description":%q},"line":{"type":"string","description":%q}},"required":["description","title","line"]}`,
			t.descDesc, t.titleDesc, t.lineDesc)
	}
	return tools.InternalTool{
		Name: Tool, Description: describe(d.o.Lang), Schema: schema(d.o.Lang), DescribeIn: describe, SchemaIn: schema,
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			t := i18n.PickIn(ctx, catalog, d.o.Lang)
			var a args
			if err := json.Unmarshal(inv.Args, &a); err != nil || strings.TrimSpace(a.Description) == "" {
				return "", errors.New("description, title and line are required")
			}
			p, ok := d.placeOf(ctx, inv)
			if !ok {
				return t.noPlace, nil
			}
			d.o.Start(func(ctx context.Context) { d.draw(ctx, p, a) })
			return t.started, nil
		},
	}
}

// placeOf is where the turn is (pictures.md, step 1): its Telegram chat, else
// the asking satellite's screen.
func (d *Drawer) placeOf(ctx context.Context, inv tools.Invocation) (place, bool) {
	if inv.Channel == config.ChannelTelegram {
		// The chat's history is keyed by its notify entity
		// (telegram-history.md, decision 4).
		chat, ok := strings.CutPrefix(inv.SessionKey, string(config.ChannelTelegram)+":")
		if !ok || !strings.HasPrefix(chat, "notify.") {
			d.o.Logger.Warn("a telegram turn names no chat's notify entity; no picture", "session", inv.SessionKey)
			return place{}, false
		}
		return place{chat: chat}, true
	}
	if inv.DeviceID == "" {
		return place{}, false
	}
	action := d.o.CardAction(ctx, inv.DeviceID)
	if action == "" {
		return place{}, false
	}
	d.mu.Lock()
	d.calls[inv.DeviceID]++
	n := d.calls[inv.DeviceID]
	d.mu.Unlock()
	return place{device: inv.DeviceID, action: action, call: n}, true
}

// draw is the job after the turn (pictures.md, steps 3 to 5).
func (d *Drawer) draw(ctx context.Context, p place, a args) {
	log := d.o.Logger.With("component", "picture", "place", p.String())
	start := d.o.Clock.Now()
	raw, err := d.o.Draw(ctx, a.Description)
	if err != nil {
		var he *haws.Error
		switch {
		case ctx.Err() != nil && errors.Is(err, ctx.Err()):
			log.Info("the service stops; the picture is dropped", "error", err)
		case errors.As(err, &he) && he.Code == "service_validation_error":
			// No preferred image entity, or one that cannot draw: the setup,
			// not this picture (pictures.md, Errors).
			d.setProblem(fmt.Sprintf(d.t.problem, he.Message))
			log.Warn("home assistant has no image generator; no picture, a repair is open", "error", err)
		default:
			log.Warn("drawing failed; not tried again, nothing is shown", "description", cut(a.Description, 80), "error", err)
		}
		return
	}
	var answer struct {
		URL   string `json:"url"`
		Model string `json:"model"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil || answer.URL == "" {
		log.Warn("home assistant's answer has no picture address; nothing is shown", "answer", cut(string(raw), 200), "error", err)
		return
	}
	d.setProblem("")
	url := answer.URL
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = strings.TrimRight(d.o.BaseURL(ctx), "/") + url
	}
	took := d.o.Clock.Since(start)
	if p.chat != "" {
		caption := strings.TrimSpace(strings.TrimSpace(a.Title) + "\n" + strings.TrimSpace(a.Line))
		if err := d.o.SendPhoto(ctx, p.chat, url, caption); err != nil {
			log.Warn("telegram refused the picture; not tried again", "action", "telegram_bot.send_photo", "error", err)
			return
		}
		log.Info("picture sent", "ms", took.Milliseconds(), "model", answer.Model)
		return
	}
	d.mu.Lock()
	if p.call < d.shown[p.device] {
		d.mu.Unlock()
		log.Info("a later picture is up already; this one is dropped", "call", p.call)
		return
	}
	d.shown[p.device] = p.call
	d.mu.Unlock()
	card := satellite.Card{Title: strings.TrimSpace(a.Title), Line: strings.TrimSpace(a.Line), Picture: url}
	if err := d.o.Show(ctx, p.action, card); err != nil {
		log.Warn("the satellite refused the card; not tried again", "action", p.action, "error", err)
		return
	}
	log.Info("picture shown", "ms", took.Milliseconds(), "model", answer.Model)
}

func (d *Drawer) setProblem(text string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.problem = text
}

// Problem is why Home Assistant cannot draw, for a repair; "" when there is
// none.
func (d *Drawer) Problem() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.problem
}

// Clean deletes Home Assistant's AI pictures older than KeepDays, at once and
// then every CleanEvery, until ctx ends (pictures.md, decision 8). A time,
// since nothing in Home Assistant signals that a picture grew old.
func (d *Drawer) Clean(ctx context.Context) error {
	log := d.o.Logger.With("component", "picture")
	for {
		switch err := d.o.Clear(ctx, KeepDays); {
		case err == nil:
			log.Info("old pictures deleted", "older_than_days", KeepDays)
		case ctx.Err() != nil:
			return ctx.Err()
		case errors.Is(err, haws.ErrNotFound):
			log.Info("home assistant has no AI task; no pictures to delete", "error", err)
		default:
			log.Warn("could not delete old pictures; tried again in a day", "action", "ai_task.clear_images", "error", err)
		}
		timer := d.o.Clock.NewTimer(CleanEvery)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C():
		}
	}
}

// DrawData is ai_task.generate_image's data: no entity_id, so Home Assistant
// takes its preferred image entity (pictures.md, decision 2).
func DrawData(description string) map[string]any {
	return map[string]any{"task_name": TaskName, "instructions": description}
}

// PhotoData is telegram_bot.send_photo's data: the picture by its address,
// which Home Assistant loads from itself, and the caption as plain text
// (Markdown broke on an underscore, pictures.md, decision 7).
func PhotoData(chat, url, caption string) map[string]any {
	return map[string]any{"entity_id": []string{chat}, "url": url, "caption": caption, "parse_mode": "plain_text"}
}

// cut is s's start, for a log line.
func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && s[n]&0xC0 == 0x80 {
		n--
	}
	return s[:n] + "…"
}
