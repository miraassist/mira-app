// Package radio is radio_play: Mira finds a station in Home Assistant's Radio
// Browser and starts it on the room's speaker (docs/spec/radio.md). The
// Assist tools of Home Assistant offer no search for players like the
// TECHO5, so Mira searches the media source herself and plays the result
// with media_player.play_media.
package radio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"unicode"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

const ToolPlay = "radio_play"

// Station is one search hit.
type Station struct {
	Title, ContentID, ContentType string
}

// Player is a media player Mira may use in a room.
type Player struct {
	Entity string
	// Name is what Home Assistant calls it, for the user ("Show Bad
	// Speaker"); empty means the entity id.
	Name string
	// Names are the lower-cased names the model might use for it.
	Names []string
	// Device is its device id in Home Assistant, if it has one.
	Device string
}

type Options struct {
	Lang i18n.Lang
	// Search looks stations up by name, most popular first.
	Search func(ctx context.Context, query string) ([]Station, error)
	// Play starts a station on a player.
	Play func(ctx context.Context, entity string, st Station) error
	// Name tells the player's device the station that plays next, for its
	// screen (a TECHO5 device's media_station); nil or a device without it
	// does nothing. A failure does not stop the station.
	Name func(ctx context.Context, p Player, st Station) error
	// Players are the exposed media players in an area id.
	Players func(area string) []Player
	// Area resolves what the model says ("Küche") to an area id; "" if unknown.
	Area func(name string) string
	// AreaName is the display name of an area id.
	AreaName func(area string) string
}

type texts struct {
	desc, stationDesc, roomDesc, playerDesc string
	noRoom, noPlayer, severalPlayers        string
	noStation, severalStations, unavailable string
	playing, playingHere                    string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		desc:            "Startet einen Radiosender auf dem Lautsprecher eines Raums (ohne Raumangabe: der Raum, in dem der Nutzer spricht). Nur für echte Radiosender: „Spiel SWR3“, „Mach das Radio an“, „Ich will Radio hören“. Naturgeräusche, Musik und Abläufe wie „Einschlafen mit Regen“ sind keine Sender; passt dazu ein Skript oder eine Szene des Nutzers, nimm diese. Beenden, leiser, lauter geht mit den normalen Medienwerkzeugen.",
		stationDesc:     "Name des Senders, so wie der Nutzer ihn sagt, etwa „SWR3“ oder „Deutschlandfunk“.",
		roomDesc:        "Raum, in dem das Radio laufen soll; weglassen für den Raum des Nutzers.",
		playerDesc:      "Name des Lautsprechers, nur nötig, wenn der Raum mehrere hat.",
		noRoom:          "Ich weiß nicht, in welchem Raum das Radio laufen soll. Frag den Nutzer danach.",
		noPlayer:        "Ergebnis: nichts gestartet. Grund: Im Raum %s ist kein Lautsprecher für Mira freigegeben.",
		severalPlayers:  "Im Raum %s gibt es mehrere Lautsprecher: %s. Frag den Nutzer mit diesen Namen, welcher es sein soll, und ruf dann radio_play mit player (der Entität) auf.",
		noStation:       "Ergebnis: nichts gestartet. Gesucht: „%s“. Kein Sender gefunden.",
		severalStations: "Zu „%s“ gibt es mehrere Sender: %s. Frag den Nutzer, welcher es sein soll.",
		unavailable:     "Ergebnis: nichts gestartet. Grund: Die Radiosuche ist gerade nicht möglich (ist die Integration „Radio Browser“ in Home Assistant eingerichtet?).",
		playing:         "Ergebnis: Jetzt läuft %s, im Raum %s. Sag es auf deine Weise und erwähne dabei den Raum; das Gerät nicht.",
		playingHere:     "Ergebnis: Jetzt läuft %s, hier, wo der Nutzer spricht. Sag es auf deine Weise, kurz.",
	},
	i18n.EN: {
		desc:            "Starts a radio station on a room's speaker (without a room: the room the user is speaking in). Only for real radio stations: \"play SWR3\", \"turn on the radio\", \"I want to listen to the radio\". Nature sounds, music and routines such as \"sleep with rain\" are not stations; if one of the user's scripts or scenes fits, use that. Stopping, quieter, louder work with the normal media tools.",
		stationDesc:     "The station's name as the user says it, such as \"SWR3\" or \"BBC Radio 4\".",
		roomDesc:        "The room the radio should play in; leave out for the user's room.",
		playerDesc:      "Name of the speaker, only needed if the room has several.",
		noRoom:          "I do not know which room the radio should play in. Ask the user.",
		noPlayer:        "Result: nothing started. Reason: no speaker in %s is released for Mira.",
		severalPlayers:  "%s has several speakers: %s. Ask the user which one, by these names, then call radio_play with player (the entity).",
		noStation:       "Result: nothing started. Looked for: \"%s\". No station found.",
		severalStations: "There are several stations for \"%s\": %s. Ask the user which one.",
		unavailable:     "Result: nothing started. Reason: searching for radio stations is not possible right now (is the \"Radio Browser\" integration set up in Home Assistant?).",
		playing:         "Result: %s is playing now, in %s. Say it your way and mention the room; not the device.",
		playingHere:     "Result: %s is playing now, here where the user speaks. Say it your way, briefly.",
	},
	i18n.IT: {
		desc:            "Avvia una stazione radio sull'altoparlante di una stanza (senza stanza: la stanza in cui parla l'utente). Solo per vere stazioni radio: \"metti RTL 102.5\", \"accendi la radio\", \"voglio ascoltare la radio\". Suoni della natura, musica e routine come \"dormire con la pioggia\" non sono stazioni; se va bene uno script o una scena dell'utente, usa quello. Fermare, abbassare, alzare il volume si fa con i normali strumenti multimediali.",
		stationDesc:     "Il nome della stazione come lo dice l'utente, ad esempio \"Radio Deejay\" o \"Rai Radio 1\".",
		roomDesc:        "La stanza in cui deve suonare la radio; da omettere per la stanza dell'utente.",
		playerDesc:      "Nome dell'altoparlante, necessario solo se la stanza ne ha più di uno.",
		noRoom:          "Non so in quale stanza deve suonare la radio. Chiedilo all'utente.",
		noPlayer:        "Risultato: non è stato avviato nulla. Motivo: in %s nessun altoparlante è abilitato per Mira.",
		severalPlayers:  "%s ha più altoparlanti: %s. Chiedi all'utente quale, con questi nomi, poi chiama radio_play con player (l'entità).",
		noStation:       "Risultato: non è stato avviato nulla. Cercato: \"%s\". Nessuna stazione trovata.",
		severalStations: "Per \"%s\" ci sono più stazioni: %s. Chiedi all'utente quale.",
		unavailable:     "Risultato: non è stato avviato nulla. Motivo: al momento non è possibile cercare stazioni radio (l'integrazione \"Radio Browser\" è configurata in Home Assistant?).",
		playing:         "Risultato: ora suona %s, in %s. Dillo a modo tuo e menziona la stanza; non il dispositivo.",
		playingHere:     "Risultato: ora suona %s, qui dove parla l'utente. Dillo a modo tuo, in breve.",
	},
}

// Tool is radio_play.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func Tool(o Options) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(catalog, l).desc }
	schema := func(l i18n.Lang) string {
		t := i18n.Pick(catalog, l)
		return fmt.Sprintf(`{"type":"object","properties":{"station":{"type":"string","description":%q},"room":{"type":"string","description":%q},"player":{"type":"string","description":%q}},"required":["station"]}`,
			t.stationDesc, t.roomDesc, t.playerDesc)
	}
	return tools.InternalTool{
		Name: ToolPlay, Description: describe(o.Lang), Schema: schema(o.Lang), DescribeIn: describe, SchemaIn: schema,
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			t := i18n.PickIn(ctx, catalog, o.Lang)
			var args struct{ Station, Room, Player string }
			if err := json.Unmarshal(inv.Args, &args); err != nil || strings.TrimSpace(args.Station) == "" {
				return "", errors.New("station is required")
			}
			area := inv.Area
			if r := strings.TrimSpace(args.Room); r != "" {
				if area = o.Area(strings.ToLower(r)); area == "" {
					return t.noRoom, nil
				}
			}
			if area == "" {
				return t.noRoom, nil
			}
			room := o.AreaName(area)
			players := o.Players(area)
			if p := strings.ToLower(strings.TrimSpace(args.Player)); p != "" {
				players = slices.DeleteFunc(slices.Clone(players), func(pl Player) bool {
					return !slices.Contains(pl.Names, p) && strings.ToLower(pl.Entity) != p
				})
			}
			// Several speakers and none named: in the satellite's own room the
			// satellite's speaker plays (docs/spec/radio.md).
			if len(players) > 1 && args.Player == "" && area == inv.Area && inv.DeviceID != "" {
				own := slices.DeleteFunc(slices.Clone(players), func(pl Player) bool { return pl.Device != inv.DeviceID })
				if len(own) == 1 {
					players = own
				}
			}
			switch {
			case len(players) == 0:
				return fmt.Sprintf(t.noPlayer, room), nil
			case len(players) > 1:
				var ids []string
				for _, p := range players {
					ids = append(ids, p.label())
				}
				return fmt.Sprintf(t.severalPlayers, room, strings.Join(ids, ", ")), nil
			}
			stations, err := o.Search(ctx, args.Station)
			// Radio Browser finds nothing for "SWR 3": a name with a space is
			// searched once more without it (docs/spec/radio.md).
			if joined := strings.Join(strings.Fields(args.Station), ""); err == nil && len(stations) == 0 && joined != strings.TrimSpace(args.Station) {
				stations, err = o.Search(ctx, joined)
			}
			if err != nil {
				return "", tools.Say(t.unavailable, err)
			}
			st, titles := pick(stations, args.Station)
			switch {
			case len(stations) == 0:
				return fmt.Sprintf(t.noStation, args.Station), nil
			case st == nil:
				return fmt.Sprintf(t.severalStations, args.Station, strings.Join(titles, "; ")), nil
			}
			if o.Name != nil {
				if err := o.Name(ctx, players[0], *st); err != nil {
					slog.Warn("radio: could not name the station on the device", "player", players[0].Entity, "error", err)
				}
			}
			if err := o.Play(ctx, players[0].Entity, *st); err != nil {
				return "", err
			}
			// On the satellite's own speaker nothing needs naming; anywhere
			// else Mira says the room (docs/spec/radio.md).
			if inv.DeviceID != "" && players[0].Device == inv.DeviceID {
				return fmt.Sprintf(t.playingHere, st.Title), nil
			}
			return fmt.Sprintf(t.playing, st.Title, room), nil
		},
	}
}

// Pick is pick for the alarm's station (docs/spec/alarm.md).
func Pick(stations []Station, query string) (*Station, []string) { return pick(stations, query) }

// pick chooses the station that was meant: the one whose name equals the
// query (spaces, case and punctuation aside), the most popular first; a
// single hit is taken as it is. With several different ones it returns nil
// and their names, so the user is asked.
func pick(stations []Station, query string) (*Station, []string) {
	if len(stations) == 1 {
		return &stations[0], nil
	}
	want := norm(query)
	for i := range stations {
		if norm(stations[i].Title) == want {
			return &stations[i], nil
		}
	}
	var titles []string
	for _, s := range stations {
		if !slices.Contains(titles, s.Title) && len(titles) < 5 {
			titles = append(titles, s.Title)
		}
	}
	return nil, titles
}

func norm(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// label is a player for a question back: its name and, to call it, its
// entity.
func (p Player) label() string {
	if p.Name == "" || p.Name == p.Entity {
		return p.Entity
	}
	return fmt.Sprintf("%s (%s)", p.Name, p.Entity)
}
