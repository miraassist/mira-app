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

// ToolMore is the tool that appends music like what plays, or like a search
// hit, after the current item (docs/spec/music-players.md, part 6).
const ToolMore = "music_more"

type moreTexts struct {
	desc, playerDesc                              string
	unknown, nonePlays, nonePlaysHit, severalFrom string
	station, noContent                            string
	likeCurrent, likeHit, afterStation            string
	readFailed, moreFailed                        string
}

var moreCatalog = map[i18n.Lang]moreTexts{
	i18n.DE: {
		desc: "Spielt nach dem laufenden Stück mehr Musik in der Art: Music Assistant hängt ähnliche Titel an die Warteschlange, " +
			"das laufende Stück spielt zu Ende („Spiel mehr davon“, „Mehr in der Art“, „Spiel Ähnliches“). Ohne media ist es " +
			"Musik wie das, was gerade läuft. Nennt der Nutzer, wie es sein soll („Spiel was wie Queen“), gib das mit seinem Namen als media an; " +
			"vorher wird nichts gesucht. Nur für Musik aus Music Assistant.",
		playerDesc: "Wo, nur wenn der Nutzer es sagt: ein Raum oder der Name eines Music-Assistant-Players. Sonst findet das Werkzeug selbst, wo Musik läuft.",
		unknown:    "Ergebnis: nichts angehängt. „%s“ ist weder ein Raum mit einem Music-Assistant-Player noch ein solcher Player. Die Player: %s.",
		nonePlays:  "Ergebnis: nichts angehängt. Gerade läuft dort keine Musik, also gibt es nichts, wovon mehr kommen könnte.",
		nonePlaysHit: "Ergebnis: nichts angehängt. Gerade läuft dort keine Musik, also gibt es keine Warteschlange. " +
			"Spiel es stattdessen mit music_play.",
		severalFrom: "Ergebnis: nichts angehängt. Musik läuft an mehreren Orten: %s. Frag den Nutzer, wo er mehr davon hören will, " +
			"und ruf music_more dann mit player auf.",
		station: "Ergebnis: nichts angehängt. Auf %s läuft ein Radiosender; „mehr davon“ geht mit Titeln, nicht mit einem Sender. " +
			"Sag das dem Nutzer; nennt er einen Titel oder Künstler, ruf music_more mit ihm als media auf.",
		noContent: "Ergebnis: nichts angehängt. %s sagt nicht, was gerade läuft. Frag den Nutzer, wie die Musik sein soll, " +
			"und ruf music_more damit als media auf.",
		likeCurrent:  "Ergebnis: Auf %s folgt nach dem laufenden Stück ähnliche Musik.",
		likeHit:      "Ergebnis: Auf %s folgt nach dem laufenden Stück Musik in dieser Art.",
		afterStation: " Gerade läuft dort ein Radiosender, der nicht von selbst endet: die Musik kommt erst, wenn der Nutzer „weiter“ sagt. Sag ihm das.",
		readFailed:   "Ich kann gerade nicht lesen, wo Musik läuft (%v).",
		moreFailed:   "Home Assistant hat das Anhängen ähnlicher Musik abgelehnt: %v",
	},
	i18n.EN: {
		desc: "Plays more music of the kind after the current song: Music Assistant appends similar songs to the queue, " +
			"the current song plays to its end (\"Play more of this\", \"More like this\", \"Play something similar\"). Without " +
			"media it is music like what plays now. When the user names what it should be like (\"Play something like Queen\"), " +
			"give that by its name as media; nothing is searched first. Only for music from Music Assistant.",
		playerDesc: "Where, only when the user says so: a room or the name of a Music Assistant player. Otherwise the tool finds where music plays.",
		unknown:    "Result: nothing appended. \"%s\" is neither a room with a Music Assistant player nor such a player. The players: %s.",
		nonePlays:  "Result: nothing appended. No music plays there now, so there is nothing to play more of.",
		nonePlaysHit: "Result: nothing appended. No music plays there now, so there is no queue. " +
			"Play it with music_play instead.",
		severalFrom: "Result: nothing appended. Music plays in several places: %s. Ask the user where they want more of it, " +
			"then call music_more with player.",
		station: "Result: nothing appended. A radio station plays on %s; \"more of this\" works with songs, not with a station. " +
			"Tell the user; when they name a song or an artist, call music_more with it as media.",
		noContent: "Result: nothing appended. %s does not say what plays. Ask the user what the music should be like, " +
			"and call music_more with it as media.",
		likeCurrent:  "Result: On %s, similar music follows after the current song.",
		likeHit:      "Result: On %s, music of that kind follows after the current song.",
		afterStation: " A radio station plays there, which does not end by itself: the music comes only when the user says \"next\". Tell them.",
		readFailed:   "I cannot read where music plays right now (%v).",
		moreFailed:   "Home Assistant refused to append similar music: %v",
	},
	i18n.IT: {
		desc: "Dopo il brano in corso riproduce altra musica di quel genere: Music Assistant aggiunge brani simili alla coda, " +
			"il brano in corso suona fino alla fine (\"Metti altra musica così\", \"Altro di questo genere\", \"Metti qualcosa di simile\"). Senza " +
			"media è musica come quella che suona adesso. Quando l'utente dice come deve essere (\"Metti qualcosa tipo Queen\"), " +
			"indicalo con il suo nome come media; prima non si cerca nulla. Solo per la musica di Music Assistant.",
		playerDesc: "Dove, solo quando l'utente lo dice: una stanza o il nome di un player di Music Assistant. Altrimenti lo strumento trova da solo dove suona la musica.",
		unknown:    "Risultato: nulla aggiunto. \"%s\" non è né una stanza con un player di Music Assistant né un player del genere. I player: %s.",
		nonePlays:  "Risultato: nulla aggiunto. Lì al momento non suona musica, quindi non c'è niente di cui riprodurre altro.",
		nonePlaysHit: "Risultato: nulla aggiunto. Lì al momento non suona musica, quindi non c'è nessuna coda. " +
			"Riproducilo invece con music_play.",
		severalFrom: "Risultato: nulla aggiunto. La musica suona in più posti: %s. Chiedi all'utente dove ne vuole altra, " +
			"poi chiama music_more con player.",
		station: "Risultato: nulla aggiunto. Su %s suona una stazione radio; \"altro di questo\" funziona con i brani, non con una stazione. " +
			"Dillo all'utente; se nomina un brano o un artista, chiama music_more con quello come media.",
		noContent: "Risultato: nulla aggiunto. %s non dice cosa sta suonando. Chiedi all'utente come deve essere la musica " +
			"e chiama music_more con quello come media.",
		likeCurrent:  "Risultato: su %s, dopo il brano in corso segue musica simile.",
		likeHit:      "Risultato: su %s, dopo il brano in corso segue musica di quel genere.",
		afterStation: " Lì suona una stazione radio, che non finisce da sola: la musica arriva solo quando l'utente dice \"avanti\". Diglielo.",
		readFailed:   "Al momento non riesco a leggere dove suona la musica (%v).",
		moreFailed:   "Home Assistant ha rifiutato di aggiungere musica simile: %v",
	},
}

// MoreTool is music_more, offered while there is a Music Assistant player.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func MoreTool(o Options) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(moreCatalog, l).desc }
	schema := func(l i18n.Lang) string {
		props := itemProperties(l)
		props["player"] = map[string]any{"type": "string", "description": i18n.Pick(moreCatalog, l).playerDesc}
		b, _ := json.Marshal(map[string]any{"type": "object", "properties": props})
		return string(b)
	}
	log := o.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return tools.InternalTool{
		Name: ToolMore, Loads: tools.Loads{Arg: "media", Device: true}, Description: describe(o.Lang), Schema: schema(o.Lang), DescribeIn: describe, SchemaIn: schema,
		Enabled: func() bool { return len(o.Players()) > 0 },
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			m := i18n.PickIn(ctx, moreCatalog, o.Lang)
			hit, err := parseItem(ToolMore, inv.Args, false)
			if err != nil {
				return "", err
			}
			var a struct {
				Player string `json:"player"`
			}
			if len(strings.TrimSpace(string(inv.Args))) > 0 {
				_ = json.Unmarshal(inv.Args, &a) // parseItem read it as an object already
			}
			return more(ctx, o, m, log, inv.Area, hit, a.Player)
		},
	}
}

func more(ctx context.Context, o Options, m moreTexts, log *slog.Logger, turnArea string, hit Item, player string) (string, error) {
	players := o.Players()
	candidates := players
	if strings.TrimSpace(player) != "" {
		var ok bool
		if candidates, ok = findSource(o, players, player); !ok {
			return fmt.Sprintf(m.unknown, player, list(players)), nil
		}
	}
	ids := make([]string, len(candidates))
	for i, p := range candidates {
		ids[i] = p.Entity
	}
	states, err := o.States(ctx, ids)
	if err != nil {
		log.Warn("music_more: could not read the players' states", "error", err)
		return "", fmt.Errorf(m.readFailed, err)
	}
	target, several := source(states, candidates, turnArea)
	switch {
	case target.Entity != "":
	case len(several) > 0:
		return fmt.Sprintf(m.severalFrom, list(several)), nil
	case hit.Media != "":
		return m.nonePlaysHit, nil
	default:
		return m.nonePlays, nil
	}
	content := states[target.Entity].Content
	radio := station(content)
	seed := hit
	if seed.Media == "" {
		switch {
		case radio:
			return fmt.Sprintf(m.station, where(target)), nil
		case content == "":
			log.Warn("music_more: the player that plays has no media_content_id; nothing appended", "player", target.Entity)
			return fmt.Sprintf(m.noContent, where(target)), nil
		}
		seed = Item{Media: content}
	}
	if err := o.More(ctx, target.Entity, seed); err != nil {
		log.Warn("music_more: Home Assistant refused similar music", "player", target.Entity, "seed", seed.Media, "error", err)
		return "", fmt.Errorf(m.moreFailed, err)
	}
	log.Info("similar music appended", "player", target.Entity, "seed", seed.Media, "from_hit", hit.Media != "", "after_station", radio)
	answer := fmt.Sprintf(m.likeCurrent, where(target))
	if hit.Media != "" {
		answer = fmt.Sprintf(m.likeHit, where(target))
	}
	if radio {
		answer += m.afterStation
	}
	return answer + " " + i18n.PickIn(ctx, groupCatalog, o.Lang).header, nil
}
