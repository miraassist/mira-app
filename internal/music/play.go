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

// ToolPlay is the tool that plays a search result on a Music Assistant player
// (docs/spec/music-players.md, part 9). It replaces Home Assistant's
// media_player__play_media while there is a Music Assistant player
// (decision 59).
const ToolPlay = "music_play"

// HiddenPlayTool is Home Assistant's tool that music_play replaces: the part
// of its name after the last "__" (decision 59).
const HiddenPlayTool = "play_media"

type playTexts struct {
	desc, idDesc, typeDesc, playerDesc string
	target                             targetTexts
	badArgs, readFailed, watchFailed   string
	playFailed, playing, notStarted    string
}

var playCatalog = map[i18n.Lang]playTexts{
	i18n.DE: {
		desc: "Spielt ein Ergebnis von media_player__search_media (oder eine URL) auf einem Music-Assistant-Player: Musik, " +
			"Alben, Playlists, Radiosender („Spiel SWR3“, „Spiel Queen II“). Ohne player spielt es auf dem Gerät, mit dem der " +
			"Nutzer spricht. „Hier“ und der Raum, in dem der Nutzer gerade spricht, sind dieses Gerät: dafür lass player weg. " +
			"Einen anderen Raum oder Player nennt der Nutzer mit seinem Namen („in der Küche“).",
		idDesc:   "Die media_content_id des Suchergebnisses, oder eine URL.",
		typeDesc: "Der media_content_type des Suchergebnisses; music für eine Audio-URL.",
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
		badArgs:     "Die Argumente von music_play brauchen media_content_id und media_content_type: %.200s",
		readFailed:  "Ich kann gerade nicht lesen, welche Player erreichbar sind (%v).",
		watchFailed: "Ich kann nicht verfolgen, ob es auf %s anläuft (%v); nichts gestartet.",
		playFailed:  "Home Assistant hat das Abspielen abgelehnt: %v",
		playing:     "Ergebnis: Es läuft jetzt auf %s. Sag es kurz auf deine Weise.",
		notStarted:  "Ergebnis: Ich habe es auf %s gestartet, aber dort läuft nichts an. Sag das dem Nutzer kurz.",
	},
	i18n.EN: {
		desc: "Plays a result of media_player__search_media (or a URL) on a Music Assistant player: music, albums, playlists, " +
			"radio stations (\"Play SWR3\", \"Play Queen II\"). Without player it plays on the device the user speaks to. " +
			"\"Here\" and the room the user speaks in are that device: leave player out for them. Another room or player the user " +
			"says by its name (\"in the kitchen\").",
		idDesc:   "The media_content_id of the search result, or a URL.",
		typeDesc: "The media_content_type of the search result; music for an audio URL.",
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
		badArgs:     "The arguments of music_play need media_content_id and media_content_type: %.200s",
		readFailed:  "I cannot read which players can be reached right now (%v).",
		watchFailed: "I cannot follow whether it starts on %s (%v); nothing started.",
		playFailed:  "Home Assistant refused to play it: %v",
		playing:     "Result: It plays on %s now. Say it briefly in your words.",
		notStarted:  "Result: I started it on %s, but nothing plays there. Tell the user briefly.",
	},
}

// PlayTool is music_play, offered while there is a Music Assistant player.
func PlayTool(o Options) tools.InternalTool {
	t := i18n.Pick(playCatalog, o.Lang)
	schema, _ := json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"media_content_id":   map[string]any{"type": "string", "description": t.idDesc},
			"media_content_type": map[string]any{"type": "string", "description": t.typeDesc},
			"player":             map[string]any{"type": "string", "description": t.playerDesc},
		},
		"required": []string{"media_content_id", "media_content_type"},
	})
	log := o.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return tools.InternalTool{
		Name: ToolPlay, Description: t.desc, Schema: string(schema),
		Enabled: func() bool { return len(o.Players()) > 0 },
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			var a struct {
				ID     string `json:"media_content_id"`
				Type   string `json:"media_content_type"`
				Player string `json:"player"`
			}
			if err := json.Unmarshal(inv.Args, &a); err != nil || strings.TrimSpace(a.ID) == "" || strings.TrimSpace(a.Type) == "" {
				return "", fmt.Errorf(t.badArgs, string(inv.Args))
			}
			return play(ctx, o, t, log, inv, a.ID, a.Type, a.Player)
		},
	}
}

func play(ctx context.Context, o Options, t playTexts, log *slog.Logger, inv tools.Invocation, id, mediaType, player string) (string, error) {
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
	// Decision 61: playing with the media asked for, or with another than the
	// target had (an album plays its first track, row P3).
	res, stage, err := waitPlays(ctx, o, target.Entity, func(first, st State) bool {
		return st.State == "playing" && (st.Content == id || st.Content != first.Content)
	}, func(ctx context.Context) error { return o.Play(ctx, target.Entity, id, mediaType) })
	switch stage {
	case stageWatch:
		log.Warn("music_play: could not watch the target; nothing is played", "target", target.Entity, "error", err)
		return "", fmt.Errorf(t.watchFailed, where(target), err)
	case stageCall:
		log.Warn("music_play: Home Assistant refused the play", "target", target.Entity, "media", id, "error", err)
		return "", fmt.Errorf(t.playFailed, err)
	case stageCut:
		log.Info("music_play: the wait for the target to play was cut; the play stays asked for", "target", target.Entity,
			"error", err)
		return "", err
	}
	if res.plays {
		log.Info("music played", "target", target.Entity, "player_given", player, "found_by", how, "media", id,
			"waited_ms", res.waited.Milliseconds())
		return fmt.Sprintf(t.playing, where(target)), nil
	}
	log.Warn("music_play: the target did not start playing", "target", target.Entity, "player_given", player,
		"found_by", how, "media", id, "state", res.state, "waited_ms", res.waited.Milliseconds())
	return fmt.Sprintf(t.notStarted, where(target)), nil
}
