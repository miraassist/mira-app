package music

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

// ToolQueue is the tool that puts an item into the queue of the player that
// plays (docs/spec/music-players.md, part 5).
const ToolQueue = "music_queue"

// Music Assistant's enqueue modes for music_queue's when.
const (
	EnqueueNext = "next"
	EnqueueAdd  = "add"
)

type queueTexts struct {
	desc, whenDesc, playerDesc      string
	badWhen                         string
	unknown, nonePlays, severalFrom string
	next, end, afterStation         string
	readFailed, queueFailed         string
}

var queueCatalog = map[i18n.Lang]queueTexts{
	i18n.DE: {
		desc: "Reiht einen Titel, ein Album, einen Künstler oder eine Playlist in die Warteschlange der Musik ein, die gerade läuft, ohne sie zu unterbrechen. " +
			"Als Nächstes nach dem laufenden Stück („Spiel danach Bohemian Rhapsody“, „Als Nächstes bitte was von Queen“) oder hinten an („Setz das auf die Liste“, " +
			"„Häng Thriller hinten an“, „Reih noch was von Adele ein“). Gib das Stück mit seinem Namen an; vorher wird nichts gesucht. " +
			"music_play ersetzt dagegen, was läuft. Nur für Musik aus Music Assistant.",
		whenDesc:   "„next“: gleich nach dem laufenden Stück; „end“: ans Ende der Warteschlange (Standard).",
		playerDesc: "Wo, nur wenn der Nutzer es sagt: ein Raum oder der Name eines Music-Assistant-Players. Sonst findet das Werkzeug selbst, wo Musik läuft.",
		badWhen:    "when of %s is %q, not \"next\" or \"end\"",
		unknown:    "Ergebnis: nichts eingereiht. „%s“ ist weder ein Raum mit einem Music-Assistant-Player noch ein solcher Player. Die Player: %s.",
		nonePlays:  "Ergebnis: nichts eingereiht. Gerade läuft dort keine Musik, also gibt es keine Warteschlange. Spiel es stattdessen mit music_play.",
		severalFrom: "Ergebnis: nichts eingereiht. Musik läuft an mehreren Orten: %s. Frag den Nutzer, wo er es einreihen will, " +
			"und ruf music_queue dann mit player auf.",
		next:         "Ergebnis: eingereiht auf %s, als Nächstes nach dem laufenden Stück.",
		end:          "Ergebnis: eingereiht auf %s, ans Ende der Warteschlange.",
		afterStation: " Gerade läuft dort ein Radiosender, der nicht von selbst endet: das Eingereihte kommt erst, wenn der Nutzer „weiter“ sagt. Sag ihm das.",
		readFailed:   "Ich kann gerade nicht lesen, wo Musik läuft (%v).",
		queueFailed:  "Home Assistant hat das Einreihen abgelehnt: %v",
	},
	i18n.EN: {
		desc: "Puts a song, an album, an artist or a playlist into the queue of the music that plays, without interrupting it. " +
			"Next after the current song (\"Play Bohemian Rhapsody after this\", \"Next, something by Queen\") or at the end (\"Put this on the list\", " +
			"\"Add Thriller at the end\", \"Queue something by Adele\"). Give the item by its name; nothing is searched first. " +
			"music_play, by contrast, replaces what plays. Only for music from Music Assistant.",
		whenDesc:   "\"next\": right after the current song; \"end\": at the end of the queue (the default).",
		playerDesc: "Where, only when the user says so: a room or the name of a Music Assistant player. Otherwise the tool finds where music plays.",
		badWhen:    "when of %s is %q, not \"next\" or \"end\"",
		unknown:    "Result: nothing queued. \"%s\" is neither a room with a Music Assistant player nor such a player. The players: %s.",
		nonePlays:  "Result: nothing queued. No music plays there now, so there is no queue. Play it with music_play instead.",
		severalFrom: "Result: nothing queued. Music plays in several places: %s. Ask the user where to queue it, " +
			"then call music_queue with player.",
		next:         "Result: queued on %s, next after the current song.",
		end:          "Result: queued on %s, at the end of the queue.",
		afterStation: " A radio station plays there, which does not end by itself: the queued item comes only when the user says \"next\". Tell them.",
		readFailed:   "I cannot read where music plays right now (%v).",
		queueFailed:  "Home Assistant refused to queue it: %v",
	},
	i18n.IT: {
		desc: "Mette un brano, un album, un artista o una playlist nella coda della musica in riproduzione, senza interromperla. " +
			"Subito dopo il brano in corso (\"Dopo questa metti Bohemian Rhapsody\", \"Come prossimo qualcosa dei Queen\") o in fondo (\"Mettilo in lista\", " +
			"\"Aggiungi Thriller in fondo\", \"Metti in coda qualcosa di Adele\"). Indica il brano con il suo nome; prima non si cerca nulla. " +
			"music_play invece sostituisce ciò che suona. Solo per la musica di Music Assistant.",
		whenDesc:   "\"next\": subito dopo il brano in corso; \"end\": in fondo alla coda (predefinito).",
		playerDesc: "Dove, solo quando l'utente lo dice: una stanza o il nome di un player di Music Assistant. Altrimenti lo strumento trova da solo dove suona la musica.",
		badWhen:    "when of %s is %q, not \"next\" or \"end\"",
		unknown:    "Risultato: nulla messo in coda. \"%s\" non è né una stanza con un player di Music Assistant né un player del genere. I player: %s.",
		nonePlays:  "Risultato: nulla messo in coda. Lì al momento non suona musica, quindi non c'è nessuna coda. Riproducilo invece con music_play.",
		severalFrom: "Risultato: nulla messo in coda. La musica suona in più posti: %s. Chiedi all'utente dove metterlo in coda, " +
			"poi chiama music_queue con player.",
		next:         "Risultato: messo in coda su %s, subito dopo il brano in corso.",
		end:          "Risultato: messo in coda su %s, in fondo alla coda.",
		afterStation: " Lì suona una stazione radio, che non finisce da sola: ciò che è in coda arriva solo quando l'utente dice \"avanti\". Diglielo.",
		readFailed:   "Al momento non riesco a leggere dove suona la musica (%v).",
		queueFailed:  "Home Assistant ha rifiutato di metterlo in coda: %v",
	},
}

// QueueTool is music_queue, offered while there is a Music Assistant player.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func QueueTool(o Options) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(queueCatalog, l).desc }
	schema := func(l i18n.Lang) string {
		q := i18n.Pick(queueCatalog, l)
		props := itemProperties(l)
		props["when"] = map[string]any{"type": "string", "enum": []string{"next", "end"}, "description": q.whenDesc}
		props["player"] = map[string]any{"type": "string", "description": q.playerDesc}
		b, _ := json.Marshal(map[string]any{"type": "object", "properties": props, "required": []string{"media"}})
		return string(b)
	}
	log := o.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return tools.InternalTool{
		Name: ToolQueue, Loads: tools.Loads{Arg: "media", Device: true}, Description: describe(o.Lang), Schema: schema(o.Lang), DescribeIn: describe, SchemaIn: schema,
		Enabled: func() bool { return len(o.Players()) > 0 },
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			q := i18n.PickIn(ctx, queueCatalog, o.Lang)
			it, err := parseItem(ToolQueue, inv.Args, true)
			if err != nil {
				return "", err
			}
			var a struct {
				When   string `json:"when"`
				Player string `json:"player"`
			}
			_ = json.Unmarshal(inv.Args, &a) // parseItem read it as an object already
			enqueue := EnqueueAdd
			switch strings.TrimSpace(a.When) {
			case "", "end":
			case "next":
				enqueue = EnqueueNext
			default:
				return "", fmt.Errorf(q.badWhen, ToolQueue, a.When)
			}
			return queue(ctx, o, q, log, inv.Area, it, enqueue, a.Player)
		},
	}
}

// station tells whether what a player plays is a radio station: Music
// Assistant's URI of it has "://radio/" ("library://radio/1",
// "radiobrowser://radio/…").
func station(contentID string) bool { return strings.Contains(contentID, "://radio/") }

func queue(ctx context.Context, o Options, q queueTexts, log *slog.Logger, turnArea string, it Item, enqueue, player string) (string, error) {
	players := o.Players()
	candidates := players
	if strings.TrimSpace(player) != "" {
		var ok bool
		if candidates, ok = findSource(o, players, player); !ok {
			return fmt.Sprintf(q.unknown, player, list(players)), nil
		}
	}
	ids := make([]string, len(candidates))
	for i, p := range candidates {
		ids[i] = p.Entity
	}
	states, err := o.States(ctx, ids)
	if err != nil {
		log.Warn("music_queue: could not read the players' states", "error", err)
		return "", fmt.Errorf(q.readFailed, err)
	}
	target, several := source(states, candidates, turnArea)
	switch {
	case target.Entity != "":
	case len(several) == 0:
		return q.nonePlays, nil
	default:
		return fmt.Sprintf(q.severalFrom, list(several)), nil
	}
	if err := o.Queue(ctx, target.Entity, it, enqueue); err != nil {
		log.Warn("music_queue: Home Assistant refused to queue", "player", target.Entity, "media", it.Media, "media_type", it.Type,
			"enqueue", enqueue, "error", err)
		return "", fmt.Errorf(q.queueFailed, err)
	}
	radio := station(states[target.Entity].Content)
	log.Info("music queued", "player", target.Entity, "media", it.Media, "media_type", it.Type, "enqueue", enqueue, "after_station", radio)
	answer := fmt.Sprintf(q.end, where(target))
	if enqueue == EnqueueNext {
		answer = fmt.Sprintf(q.next, where(target))
	}
	if radio {
		answer += q.afterStation
	}
	return answer + " " + i18n.PickIn(ctx, groupCatalog, o.Lang).header, nil
}
