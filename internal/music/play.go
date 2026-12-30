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

// ToolPlay is the tool that plays an item by its name on a Music Assistant
// player (docs/spec/music-players.md, parts 9 and 10). It replaces Home
// Assistant's media_player__play_media and media_player__search_media while
// there is a Music Assistant player (decisions 59 and 64).
const ToolPlay = "music_play"

// HiddenMediaTools are Home Assistant's media tools that music_play replaces
// while there is a Music Assistant player: the part of their names after the
// last "__" (decisions 59 and 64).
var HiddenMediaTools = []string{"play_media", "search_media"}

type playTexts struct {
	desc, playerDesc                string
	target                          targetTexts
	readFailed, watchFailed         string
	playFailed, playing, notStarted string
}

var playCatalog = map[i18n.Lang]playTexts{
	i18n.DE: {
		desc: "Spielt Musik, ein Album, einen Künstler, eine Playlist oder einen Radiosender mit seinem Namen, in einem Aufruf " +
			"(„Spiel SWR3“, „Spiel Queen II“, „Spiel Bohemian Rhapsody von Queen“); Music Assistant findet es selbst, vorher wird nichts gesucht. " +
			"Ohne player spielt es auf dem Gerät, mit dem der Nutzer spricht, oder, hat es keinen eigenen Player, auf dem einzigen im Raum. „Hier“ und der Raum, in dem der Nutzer gerade spricht, sind dieses Gerät: " +
			"dafür lass player weg. Einen anderen Raum oder Player nennt der Nutzer mit seinem Namen („in der Küche“).",
		playerDesc: "Wo, nur wenn der Nutzer einen anderen Raum oder Player nennt: ein Raum oder der Name eines Music-Assistant-Players. " +
			"Weglassen für „hier“ und für den Raum, in dem der Nutzer gerade spricht.",
		target: targetTexts{
			noOwnPlayer: "Ergebnis: nichts gestartet. Das Gerät, mit dem der Nutzer spricht, hat keinen eigenen Music-Assistant-Player. " +
				"Frag, auf welchem Player es laufen soll: %s.",
			unknown: "Ergebnis: nichts gestartet. „%s“ ist weder ein Raum mit einem Music-Assistant-Player noch ein solcher Player. Die Player: %s.",
			severalTo: "Ergebnis: nichts gestartet. Im Raum %s gibt es mehrere Music-Assistant-Player: %s. Nimm einen davon mit " +
				"seinem Namen; frag nur, wenn nichts dafür spricht.",
			notThere:  "Ergebnis: nichts gestartet. %s ist gerade nicht erreichbar. Erreichbare Player hier: %s.",
			noneThere: "Ergebnis: nichts gestartet. Im Raum %s ist gerade kein Music-Assistant-Player erreichbar. Erreichbare Player hier: %s.",
		},
		readFailed:  "Ich kann gerade nicht lesen, welche Player erreichbar sind (%v).",
		watchFailed: "Ich kann nicht verfolgen, ob es auf %s anläuft (%v); nichts gestartet.",
		playFailed:  "Music Assistant hat es nicht gespielt: %v",
		playing:     "Ergebnis: Es läuft jetzt auf %s. Sag es kurz auf deine Weise.",
		notStarted:  "Ergebnis: Ich habe es auf %s gestartet, aber dort läuft nichts an. Sag das dem Nutzer kurz.",
	},
	i18n.EN: {
		desc: "Plays music, an album, an artist, a playlist or a radio station by its name, in one call " +
			"(\"Play SWR3\", \"Play Queen II\", \"Play Bohemian Rhapsody by Queen\"); Music Assistant finds it itself, nothing is searched first. " +
			"Without player it plays on the device the user speaks to or, when that has no player of its own, on the only one in the room. \"Here\" and the room the user speaks in are that device: " +
			"leave player out for them. Another room or player the user says by its name (\"in the kitchen\").",
		playerDesc: "Where, only when the user names another room or player: a room or the name of a Music Assistant player. " +
			"Leave it out for \"here\" and for the room the user speaks in.",
		target: targetTexts{
			noOwnPlayer: "Result: nothing started. The device the user speaks to has no Music Assistant player of its own. " +
				"Ask on which player it should play: %s.",
			unknown: "Result: nothing started. \"%s\" is neither a room with a Music Assistant player nor such a player. The players: %s.",
			severalTo: "Result: nothing started. The room %s has several Music Assistant players: %s. Take one of them by its " +
				"name; ask only when nothing points to one.",
			notThere:  "Result: nothing started. %s cannot be reached now. Players here that can: %s.",
			noneThere: "Result: nothing started. No Music Assistant player in the room %s can be reached now. Players here that can: %s.",
		},
		readFailed:  "I cannot read which players can be reached right now (%v).",
		watchFailed: "I cannot follow whether it starts on %s (%v); nothing started.",
		playFailed:  "Music Assistant did not play it: %v",
		playing:     "Result: It plays on %s now. Say it briefly in your words.",
		notStarted:  "Result: I started it on %s, but nothing plays there. Tell the user briefly.",
	},
	i18n.IT: {
		desc: "Riproduce musica, un album, un artista, una playlist o una stazione radio con il suo nome, in una sola chiamata " +
			"(\"Metti SWR3\", \"Metti Queen II\", \"Metti Bohemian Rhapsody dei Queen\"); Music Assistant lo trova da solo, prima non si cerca nulla. " +
			"Senza player suona sul dispositivo con cui parla l'utente o, se non ha un proprio player, sull'unico nella stanza. \"Qui\" e la stanza in cui l'utente sta parlando sono quel dispositivo: " +
			"per questi tralascia player. Un'altra stanza o un altro player l'utente lo dice con il suo nome (\"in cucina\").",
		playerDesc: "Dove, solo quando l'utente nomina un'altra stanza o un altro player: una stanza o il nome di un player di Music Assistant. " +
			"Tralascialo per \"qui\" e per la stanza in cui l'utente sta parlando.",
		target: targetTexts{
			noOwnPlayer: "Risultato: nulla avviato. Il dispositivo con cui parla l'utente non ha un proprio player di Music Assistant. " +
				"Chiedi su quale player deve suonare: %s.",
			unknown: "Risultato: nulla avviato. \"%s\" non è né una stanza con un player di Music Assistant né un player del genere. I player: %s.",
			severalTo: "Risultato: nulla avviato. Nella stanza %s ci sono più player di Music Assistant: %s. Prendine uno con il suo " +
				"nome; chiedi solo quando nulla fa propendere per uno.",
			notThere:  "Risultato: nulla avviato. %s al momento non è raggiungibile. Player raggiungibili qui: %s.",
			noneThere: "Risultato: nulla avviato. Nella stanza %s al momento nessun player di Music Assistant è raggiungibile. Player raggiungibili qui: %s.",
		},
		readFailed:  "Al momento non riesco a leggere quali player sono raggiungibili (%v).",
		watchFailed: "Non riesco a seguire se parte su %s (%v); nulla avviato.",
		playFailed:  "Music Assistant non l'ha riprodotto: %v",
		playing:     "Risultato: ora suona su %s. Dillo in breve a modo tuo.",
		notStarted:  "Risultato: l'ho avviato su %s, ma lì non suona niente. Dillo in breve all'utente.",
	},
}

// PlayTool is music_play, offered while there is a Music Assistant player.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func PlayTool(o Options) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(playCatalog, l).desc }
	schema := func(l i18n.Lang) string {
		props := itemProperties(l)
		props["player"] = map[string]any{"type": "string", "description": i18n.Pick(playCatalog, l).playerDesc}
		if o.Parts != nil {
			// A part only with Music Assistant's token (decision 74).
			pt := i18n.Pick(partCatalog, l)
			props["part"] = map[string]any{"type": "string", "description": pt.playDesc}
			props["media_type"].(map[string]any)["description"] = pt.typeDesc
		}
		b, _ := json.Marshal(map[string]any{"type": "object", "properties": props, "required": []string{"media"}})
		return string(b)
	}
	log := o.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return tools.InternalTool{
		Name: ToolPlay, Loads: tools.Loads{Arg: "media", Device: true}, Description: describe(o.Lang), Schema: schema(o.Lang), DescribeIn: describe, SchemaIn: schema,
		Enabled: func() bool { return len(o.Players()) > 0 },
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			t := i18n.PickIn(ctx, playCatalog, o.Lang)
			it, err := parseItem(ToolPlay, inv.Args, true)
			if err != nil {
				return "", err
			}
			var a struct {
				Player string `json:"player"`
				Part   string `json:"part"`
			}
			_ = json.Unmarshal(inv.Args, &a) // parseItem read it as an object already
			return play(ctx, o, t, i18n.PickIn(ctx, partCatalog, o.Lang), log, inv, it, a.Player, strings.TrimSpace(a.Part))
		},
	}
}

func play(ctx context.Context, o Options, t playTexts, pt partTexts, log *slog.Logger, inv tools.Invocation, it Item, player, part string) (string, error) {
	players := o.Players()
	targets, areaName, how, answer := targetFor(o, log, t.target, players, inv, player)
	if answer != "" {
		return answer, nil
	}
	near := inAreaID(players, inv.Area)
	states, err := o.States(ctx, entities(targets, near))
	if err != nil {
		log.Warn("music_play: could not read the players' states", "error", err)
		return "", fmt.Errorf(t.readFailed, err)
	}
	target, answer := thereTarget(log, ToolPlay, t.target, states, targets, near, areaName, how)
	if answer != "" {
		return answer, nil
	}
	// A part (docs/spec/music-players.md, part 12): an episode is found
	// before the play and plays by its URI; a chapter is jumped to once the
	// book plays. Without the interface the item plays as without part.
	var episode, chapter string
	switch {
	case part == "":
	case o.Parts == nil:
		log.Info("music_play: a part without Music Assistant's token; left aside", "part", part)
	case it.Type == "podcast":
		ep, answer, ok := findEpisode(ctx, o, pt, log, target, it, part)
		if answer != "" {
			return answer, nil
		}
		if ok {
			it, episode = Item{Media: ep.URI}, ep.Name
		}
	case it.Type == "audiobook":
		chapter = part
	default:
		log.Info("music_play: a part only for a podcast or an audiobook; left aside", "part", part, "media_type", it.Type)
	}
	// Decision 66: with a name Mira does not know the item's id. A target that
	// did not play: the first later playing; one that played already: the
	// call's success.
	res, stage, err := waitPlays(ctx, o, target.Entity,
		func(_, st State) bool { return st.State == "playing" },
		func(first State) bool { return first.State == "playing" },
		func(ctx context.Context) error { return o.Play(ctx, target.Entity, it) })
	switch stage {
	case stageWatch:
		log.Warn("music_play: could not watch the target; nothing is played", "target", target.Entity, "error", err)
		return "", fmt.Errorf(t.watchFailed, where(target), err)
	case stageCall:
		log.Warn("music_play: Music Assistant did not play it", "target", target.Entity, "media", it.Media, "media_type", it.Type,
			"error", err)
		return "", fmt.Errorf(t.playFailed, err)
	case stageCut:
		log.Info("music_play: the wait for the target to play was cut; the play stays asked for", "target", target.Entity,
			"error", err)
		return "", err
	}
	if res.plays {
		log.Info("music played", "target", target.Entity, "player_given", player, "found_by", how, "media", it.Media,
			"media_type", it.Type, "waited_ms", res.waited.Milliseconds())
		switch {
		case episode != "":
			return fmt.Sprintf(pt.playingEpisode, where(target), episode), nil
		case chapter != "":
			if answer := chapterAtStart(ctx, o, pt, log, target, chapter); answer != "" {
				return answer, nil
			}
		}
		return fmt.Sprintf(t.playing, where(target)), nil
	}
	log.Warn("music_play: the target did not start playing", "target", target.Entity, "player_given", player,
		"found_by", how, "media", it.Media, "media_type", it.Type, "state", res.state, "waited_ms", res.waited.Milliseconds())
	return fmt.Sprintf(t.notStarted, where(target)), nil
}
