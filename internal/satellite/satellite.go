// Package satellite is what Mira does at the satellite she is talking at
// besides speaking (docs/spec/satellite.md): sound_play plays one of her own
// sounds on its speaker, display_card puts a card on its screen,
// keep_listening has it listen again after the answer. Both go to
// the satellite of the turn only; where it cannot, nothing happens.
package satellite

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

const (
	ToolSound = "sound_play"
	ToolCard  = "display_card"
)

// SoundPath is where Home Assistant serves the sounds to satellites: the
// integration's open page path, which passes them through from Mira's
// /ui/sounds/.
const SoundPath = "/api/mira/panel/ui/sounds/"

// afterSound is how long the tool waits past a sound's end, so Mira's answer
// does not cut its last note.
const afterSound = 500 * time.Millisecond

// cardTag marks Mira's cards among the device's notifications.
const cardTag = "mira-card"

//go:embed sounds/*.mp3
var files embed.FS

// Sound is one of Mira's sounds, named by what it means.
type Sound struct {
	Name   string
	Length time.Duration
}

// Sounds are the sounds Mira brings; their sources are in sounds/SOURCES.md.
var Sounds = []Sound{
	{Name: "fanfare_big", Length: 4650 * time.Millisecond},
	{Name: "fanfare", Length: 1740 * time.Millisecond},
	{Name: "too_bad", Length: 1760 * time.Millisecond},
}

// WakeSounds are the alarm's wake sound (docs/spec/alarm.md, decision 4):
// served like the others, for Home Assistant's automations, but not offered to
// sound_play. sounds/render_wake.py makes them.
var WakeSounds = []Sound{
	{Name: "wake_rise", Length: 24030 * time.Millisecond},
	{Name: "wake_loop", Length: 10450 * time.Millisecond},
}

// File is a sound's MP3; false for a name that is no sound of Mira's.
func File(name string) ([]byte, bool) {
	_, ok := find(name)
	if !ok {
		_, ok = findIn(WakeSounds, name)
	}
	if !ok {
		return nil, false
	}
	data, err := files.ReadFile("sounds/" + name + ".mp3")
	return data, err == nil
}

func find(name string) (Sound, bool) { return findIn(Sounds, name) }

func findIn(sounds []Sound, name string) (Sound, bool) {
	for _, s := range sounds {
		if s.Name == name {
			return s, true
		}
	}
	return Sound{}, false
}

// Card is what display_card puts on a screen.
type Card struct {
	Title, Line, Picture string
	Seconds              int
}

type Options struct {
	Lang i18n.Lang
	// Speaker is the media player of a satellite's device; "" if none.
	Speaker func(ctx context.Context, deviceID string) string
	// Play plays an address on a media player, as an announcement or as
	// music.
	Play func(ctx context.Context, entity, url string, announce bool) error
	// Playing says whether media plays now on a satellite's device, not
	// counting Mira's own voice, and from which entity it read that
	// (docs/spec/satellite.md: a sound is music unless something plays).
	Playing func(ctx context.Context, deviceID, speaker string) (playing bool, from string, err error)
	// BaseURL is Home Assistant's address as satellites reach it.
	BaseURL func(ctx context.Context) string
	// CardAction is the card action of a satellite's device
	// ("esphome.show_notify_picture"); "" if it has none.
	CardAction func(ctx context.Context, deviceID string) string
	// Show calls a card action.
	Show func(ctx context.Context, action string, c Card) error
	// OnPage says whether a device shows the cooking page of Mira's add-on
	// (docs/spec/techo5-cooking.md, decision 5): no picture card covers it
	// there. Nil for none.
	OnPage func(ctx context.Context, deviceID string) bool
	// Wait waits for a sound to end; nil waits for real.
	Wait func(ctx context.Context, d time.Duration) error
}

type texts struct {
	soundDesc, nameDesc, sounds                     string
	cardDesc, titleDesc, lineDesc, picDesc, secDesc string
	noSatellite, noSpeaker, unknown, played         string
	noScreen, noPicture, shown, onPage              string
	listenDesc, listening                           string
	// stay_silent (docs/spec/streaming.md, Silence when asked for it).
	silentDesc, silent, silentNoSatellite string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		soundDesc:         "Spielt einen kurzen Klang von Mira auf dem Satelliten, an dem gerade gesprochen wird, und kommt erst zurück, wenn er zu Ende ist; sprich danach. Nur dort, wo ein Skill es sagt. Klänge: %s.",
		nameDesc:          "Name des Klangs.",
		sounds:            "fanfare_big (großer Erfolg, alles richtig), fanfare (Erfolg), too_bad (hat nicht geklappt)",
		cardDesc:          "Zeigt eine Karte auf dem Bildschirm des Satelliten, an dem gerade gesprochen wird: ein Bild über den ganzen Bildschirm, darüber ein Titel und eine Zeile. Zum Hinschauen, nie der einzige Ort einer Auskunft: Was darauf steht, sagst du auch. Eine neue Karte ersetzt die alte. Nur dort, wo ein Skill es sagt.",
		titleDesc:         "Titel, kurz (höchstens 40 Zeichen).",
		lineDesc:          "Eine Zeile, ein Stichwort statt eines Satzes (etwa 50 Zeichen; mehr wird abgeschnitten).",
		picDesc:           "Adresse des Bilds, https://…, JPEG oder PNG.",
		secDesc:           "Wie lange die Karte stehen bleibt, in Sekunden; 0 bis jemand sie antippt oder eine neue kommt.",
		noSatellite:       "Hier gibt es keinen Satelliten (kein Gespräch per Sprache). Mach ohne weiter und erwähne es nicht.",
		noSpeaker:         "Der Satellit hat keinen Lautsprecher, auf dem Mira Klänge spielen kann. Mach ohne weiter und erwähne es nicht.",
		unknown:           "Einen Klang „%s“ gibt es nicht. Klänge: %s.",
		played:            "Gespielt und zu Ende. Sprich jetzt.",
		noScreen:          "Dieser Satellit hat keinen Bildschirm für Karten. Mach ohne weiter und erwähne es nicht.",
		noPicture:         "Das Bild braucht eine Adresse mit https:// oder http://.",
		shown:             "Die Karte steht auf dem Bildschirm.",
		onPage:            "Keine Karte nötig: Dieses Gerät zeigt die Kochseite, und dort steht der Schritt schon, sobald der Plan stimmt. Mach weiter wie sonst.",
		listenDesc:        "Lässt den Satelliten nach deiner Antwort noch einmal zuhören, ohne Aufwachwort, wenn du gleich ein kurzes Wort erwartest, ohne zu fragen („weiter“ nach einem kurzen Handgriff). Nach einer Frage hört er ohnehin zu. Nur dort, wo ein Skill es sagt.",
		listening:         "Der Satellit hört nach deiner Antwort noch einmal zu. Frag deshalb nicht extra.",
		silentDesc:        "Beendet den Turn ohne ein einziges Wort, auch ohne „Okay“: wenn der Nutzer nur will, dass du still bist („Stopp“, „sei still“, „genug“, „lass gut sein“), vor allem gleich nachdem er eine Antwort von dir unterbrochen hat. Ruf es allein auf, ohne Text davor. Nie, wenn er etwas wissen oder getan haben will.",
		silent:            "Du schweigst; der Turn ist zu Ende.",
		silentNoSatellite: "Schweigen gibt es nur an einem Satelliten. Antworte wie sonst.",
	},
	i18n.EN: {
		soundDesc:         "Plays a short sound of Mira's on the satellite being spoken at and returns only when it is over; speak after it. Only where a skill says so. Sounds: %s.",
		nameDesc:          "The sound's name.",
		sounds:            "fanfare_big (a big success, all right), fanfare (a success), too_bad (it did not work out)",
		cardDesc:          "Shows a card on the screen of the satellite being spoken at: a picture over the whole screen, with a title and one line over it. Something to glance at, never the only place a thing is said: say what is on it as well. A new card replaces the one up. Only where a skill says so.",
		titleDesc:         "Title, short (at most 40 characters).",
		lineDesc:          "One line, a note rather than a sentence (about 50 characters; more is cut off).",
		picDesc:           "The picture's address, https://…, JPEG or PNG.",
		secDesc:           "How long the card stays, in seconds; 0 until somebody taps it or a new one comes.",
		noSatellite:       "There is no satellite here (no voice conversation). Go on without it and do not mention it.",
		noSpeaker:         "The satellite has no speaker Mira can play sounds on. Go on without it and do not mention it.",
		unknown:           "There is no sound \"%s\". Sounds: %s.",
		played:            "Played and over. Speak now.",
		noScreen:          "This satellite has no screen for cards. Go on without it and do not mention it.",
		noPicture:         "The picture needs an address with https:// or http://.",
		shown:             "The card is on the screen.",
		onPage:            "No card needed: this device shows the cooking page, which has the step as soon as the plan is right. Go on as usual.",
		listenDesc:        "Makes the satellite listen again after your answer, without the wake word, when you expect a quick word without asking (\"next\" after a short step). After a question it listens anyway. Only where a skill says so.",
		listening:         "The satellite listens again after your answer, so you need not ask.",
		silentDesc:        "Ends the turn without a single word, not even \"okay\": when the user only wants you to be quiet (\"stop\", \"be quiet\", \"enough\", \"leave it\"), above all right after they interrupted an answer of yours. Call it alone, without text before it. Never when they want something known or done.",
		silent:            "You stay silent; the turn is over.",
		silentNoSatellite: "Silence exists at a satellite only. Answer as usual.",
	},
	i18n.IT: {
		soundDesc:         "Riproduce un breve suono di Mira sul satellite a cui si sta parlando e torna solo quando è finito; parla dopo. Solo dove lo dice una skill. Suoni: %s.",
		nameDesc:          "Il nome del suono.",
		sounds:            "fanfare_big (un grande successo, tutto giusto), fanfare (un successo), too_bad (non è andata)",
		cardDesc:          "Mostra una scheda sullo schermo del satellite a cui si sta parlando: un'immagine su tutto lo schermo, con sopra un titolo e una riga. Qualcosa da guardare, mai l'unico posto in cui si dice una cosa: di' anche che cosa c'è sopra. Una nuova scheda sostituisce quella mostrata. Solo dove lo dice una skill.",
		titleDesc:         "Titolo, breve (al massimo 40 caratteri).",
		lineDesc:          "Una riga, una parola chiave anziché una frase (circa 50 caratteri; il resto viene tagliato).",
		picDesc:           "L'indirizzo dell'immagine, https://…, JPEG o PNG.",
		secDesc:           "Per quanto tempo resta la scheda, in secondi; 0 finché qualcuno la tocca o ne arriva una nuova.",
		noSatellite:       "Qui non c'è un satellite (nessuna conversazione vocale). Continua senza e non menzionarlo.",
		noSpeaker:         "Il satellite non ha un altoparlante su cui Mira possa riprodurre suoni. Continua senza e non menzionarlo.",
		unknown:           "Non esiste un suono \"%s\". Suoni: %s.",
		played:            "Riprodotto e finito. Ora parla.",
		noScreen:          "Questo satellite non ha uno schermo per le schede. Continua senza e non menzionarlo.",
		noPicture:         "L'immagine ha bisogno di un indirizzo con https:// o http://.",
		shown:             "La scheda è sullo schermo.",
		onPage:            "Nessuna scheda necessaria: questo dispositivo mostra la pagina di cucina, che ha il passo appena il piano è giusto. Continua come al solito.",
		listenDesc:        "Fa ascoltare di nuovo il satellite dopo la tua risposta, senza parola di attivazione, quando ti aspetti una parola veloce senza fare una domanda (\"avanti\" dopo un breve passaggio). Dopo una domanda ascolta comunque. Solo dove lo dice una skill.",
		listening:         "Il satellite ascolta di nuovo dopo la tua risposta, quindi non serve chiedere.",
		silentDesc:        "Conclude il turn senza una sola parola, nemmeno \"ok\": quando l'utente vuole solo che tu stia zitta (\"stop\", \"zitta\", \"basta\", \"lascia stare\"), soprattutto subito dopo che ha interrotto una tua risposta. Chiamalo da solo, senza testo prima. Mai quando vuole sapere o far fare qualcosa.",
		silent:            "Resti in silenzio; il turn è finito.",
		silentNoSatellite: "Il silenzio esiste solo a un satellite. Rispondi come al solito.",
	},
}

// Tools are sound_play and display_card.
// Their texts follow the turn's language (docs/spec/i18n.md, step 5).
func Tools(o Options) []tools.InternalTool {
	if o.Wait == nil {
		o.Wait = wait
	}
	return []tools.InternalTool{soundTool(o), cardTool(o), listenTool(o.Lang), silentTool(o.Lang)}
}

// listenTool is keep_listening; the conversation engine sees the call and
// keeps the satellite listening after the answer.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func listenTool(lang i18n.Lang) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(catalog, l).listenDesc }
	return tools.InternalTool{
		Name: tools.ToolKeepListening, Description: describe(lang), DescribeIn: describe, Schema: `{"type":"object","properties":{}}`,
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			t := i18n.PickIn(ctx, catalog, lang)
			if inv.DeviceID == "" {
				return t.noSatellite, nil
			}
			return t.listening, nil
		},
	}
}

// silentTool is stay_silent; the conversation engine sees the call at a
// satellite and ends the turn without an answer (docs/spec/streaming.md,
// Silence when asked for it).
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func silentTool(lang i18n.Lang) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(catalog, l).silentDesc }
	return tools.InternalTool{
		Name: tools.ToolStaySilent, Description: describe(lang), DescribeIn: describe, Schema: `{"type":"object","properties":{}}`,
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			t := i18n.PickIn(ctx, catalog, lang)
			if inv.DeviceID == "" {
				return t.silentNoSatellite, nil
			}
			return t.silent, nil
		},
	}
}

// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func soundTool(o Options) tools.InternalTool {
	describe := func(l i18n.Lang) string {
		t := i18n.Pick(catalog, l)
		return fmt.Sprintf(t.soundDesc, t.sounds)
	}
	schema := func(l i18n.Lang) string {
		return fmt.Sprintf(`{"type":"object","properties":{"name":{"type":"string","description":%q}},"required":["name"]}`, i18n.Pick(catalog, l).nameDesc)
	}
	return tools.InternalTool{
		Name: ToolSound, Description: describe(o.Lang), Schema: schema(o.Lang), DescribeIn: describe, SchemaIn: schema,
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			t := i18n.PickIn(ctx, catalog, o.Lang)
			var args struct{ Name string }
			if err := json.Unmarshal(inv.Args, &args); err != nil {
				return "", errors.New("name is required")
			}
			s, ok := find(strings.TrimSpace(args.Name))
			if !ok {
				return fmt.Sprintf(t.unknown, args.Name, t.sounds), nil
			}
			if inv.DeviceID == "" {
				return t.noSatellite, nil
			}
			speaker := o.Speaker(ctx, inv.DeviceID)
			if speaker == "" {
				return t.noSpeaker, nil
			}
			url := strings.TrimRight(o.BaseURL(ctx), "/") + SoundPath + s.Name + ".mp3"
			// As music it plays under Mira's voice; over the radio as an
			// announcement, which the radio survives (docs/spec/satellite.md).
			announce := true
			if o.Playing != nil {
				playing, from, err := o.Playing(ctx, inv.DeviceID, speaker)
				if err != nil {
					slog.Warn("could not read whether media plays; the sound plays as an announcement", "speaker", speaker, "from", from, "error", err)
				}
				announce = err != nil || playing
				slog.Info("sound played", "sound", s.Name, "speaker", speaker, "media_playing", playing, "read_from", from, "announce", announce)
			}
			if err := o.Play(ctx, speaker, url, announce); err != nil {
				return "", err
			}
			if err := o.Wait(ctx, s.Length+afterSound); err != nil {
				return "", err
			}
			return t.played, nil
		},
	}
}

// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func cardTool(o Options) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(catalog, l).cardDesc }
	schema := func(l i18n.Lang) string {
		t := i18n.Pick(catalog, l)
		return fmt.Sprintf(`{"type":"object","properties":{"title":{"type":"string","description":%q},"line":{"type":"string","description":%q},"picture":{"type":"string","description":%q},"seconds":{"type":"integer","description":%q}},"required":["title","line","picture"]}`,
			t.titleDesc, t.lineDesc, t.picDesc, t.secDesc)
	}
	return tools.InternalTool{
		Name: ToolCard, Loads: tools.Loads{Arg: "picture", Device: true}, Description: describe(o.Lang), Schema: schema(o.Lang), DescribeIn: describe, SchemaIn: schema,
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			t := i18n.PickIn(ctx, catalog, o.Lang)
			var c Card
			if err := json.Unmarshal(inv.Args, &c); err != nil {
				return "", errors.New("title, line and picture are required")
			}
			c.Picture = strings.TrimSpace(c.Picture)
			if !strings.HasPrefix(c.Picture, "https://") && !strings.HasPrefix(c.Picture, "http://") {
				return t.noPicture, nil
			}
			if inv.DeviceID == "" {
				return t.noSatellite, nil
			}
			if o.OnPage != nil && o.OnPage(ctx, inv.DeviceID) {
				return t.onPage, nil
			}
			action := o.CardAction(ctx, inv.DeviceID)
			if action == "" {
				return t.noScreen, nil
			}
			if err := o.Show(ctx, action, c); err != nil {
				return "", err
			}
			return t.shown, nil
		},
	}
}

// CardData is a card as the TECHO5 action takes it: every field, without a
// chime and not spoken, since Mira says it herself.
func CardData(c Card) map[string]any {
	return map[string]any{
		"title": c.Title, "message": c.Line, "picture": c.Picture,
		"chime": "off", "speak": "off", "sound": "", "tag": cardTag, "seconds": max(c.Seconds, 0),
	}
}

// wait is Options.Wait's default: d on the real clock, or until ctx ends.
func wait(ctx context.Context, d time.Duration) error {
	timer := clock.Real().NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C():
		return nil
	}
}
