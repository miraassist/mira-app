// Package music is Mira's part in music with Music Assistant
// (docs/spec/music-players.md): which players play its music, for the
// prompt's prefix, music_move, which takes what plays along to another room
// with Music Assistant's transfer_queue, music_group, music_queue,
// music_more and music_seek.
package music

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	iclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

// ToolMove is the tool that takes the music along.
const ToolMove = "music_move"

// PlayBound is how long music_move waits for the target to play after the
// move (docs/spec/music-players.md, decision 58): a safety net, as nothing
// reports that a player will never start; on live it played within the
// second of the call.
const PlayBound = 10 * time.Second

// Player is an exposed media player of Music Assistant.
type Player struct {
	Entity string
	// Name is what Home Assistant calls it ("Onkyo").
	Name string
	// Names are the lower-cased names the model might use for it.
	Names []string
	// Area is its area id, "" for none; AreaName its display name.
	Area, AreaName string
	// Device is its device id, "" for none.
	Device string
	// Manufacturer is its device's manufacturer in Home Assistant's device
	// registry ("TECHO5"), "" for none.
	Manufacturer string
	// DeviceName is its device's name as the integration gave it (not the
	// name a user gave it) and Model its model, for finding the player of
	// the device a turn comes from (docs/spec/music-players.md, decision 50).
	DeviceName, Model string
}

// Device is a device of Home Assistant's device registry: its name as the
// integration gave it, its manufacturer and its model.
type Device struct {
	Name, Manufacturer, Model string
	// ConfigurationURL is the device's configuration_url: a Music Assistant
	// player's names its server (docs/spec/music-players.md, decision 69).
	ConfigurationURL string
}

func (p Player) label() string {
	if p.Name != "" {
		return p.Name
	}
	return p.Entity
}

type texts struct {
	header, rule, noArea                                     string
	desc, toDesc, fromDesc                                   string
	unknown, severalTo, nonePlays, severalFrom, alreadyThere string
	severalStopped, movedStopped                             string
	noOwnPlayer, notThere, noneThere, notStarted             string
	readFailed, moveFailed, watchFailed, moved               string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		header: "## Musik (Music Assistant)",
		rule: "Musik und Radiosender spielst du mit music_play nur auf diesen Playern, mit ihrem " +
			"Namen; music_play findet das Stück selbst. Andere Lautsprecher können keine Musik aus Music Assistant spielen.",
		noArea:   "ohne Bereich",
		desc:     "Nimmt die Musik, die gerade läuft, mit in einen anderen Raum oder auf einen anderen Player: Titel, Warteschlange und Stelle im Stück wandern mit, am alten Ort hört sie auf („Nimm die Musik mit in die Küche“, „Mach die Musik im Bad weiter“, „Hol die Musik her“, „Verschieb die Musik hierher“). Auch „Lass die Musik hier weiterlaufen“, wenn sie gerade in einem anderen Raum läuft. Auch Musik, die anderswo angehalten wurde, holt es und spielt sie an der Stelle weiter, an der sie aufgehört hat („Ich habe vorhin im Bad den Podcast gehört, spiel ihn hier weiter“: from ist dann das Bad). „Hier“, „hierher“ und „auf diesem Gerät“ sind das Gerät, mit dem der Nutzer spricht, nicht der Raum: dafür lass to weg. Hat das Gerät keinen eigenen Player, nimmt das Werkzeug den einzigen im Raum. Einen Raum nennt der Nutzer mit seinem Namen („im Wohnzimmer“). Nur für Musik aus Music Assistant.",
		toDesc:   "Wohin: ein Raum oder der Name eines Music-Assistant-Players. Weglassen für „hier“: dann ist es der Player des Geräts, mit dem der Nutzer spricht, oder, hat es keinen, der einzige in seinem Raum. Der Raum, in dem der Nutzer gerade spricht, steht ebenfalls für dieses Gerät.",
		fromDesc: "Woher, nur wenn der Nutzer es sagt: ein Raum oder der Name eines Players. Sonst findet das Werkzeug selbst, wo Musik läuft.",
		unknown:  "Ergebnis: nichts mitgenommen. „%s“ ist weder ein Raum mit einem Music-Assistant-Player noch ein solcher Player. Die Player: %s.",
		severalTo: "Ergebnis: nichts mitgenommen. Im Raum %s gibt es mehrere Music-Assistant-Player: %s. Nimm einen davon mit " +
			"seinem Namen; frag nur, wenn nichts dafür spricht.",
		nonePlays:      "Ergebnis: nichts mitgenommen. Gerade läuft auf keinem Music-Assistant-Player Musik, und keiner hat angehaltene Musik.",
		severalStopped: "Ergebnis: nichts mitgenommen. Gerade läuft nichts; angehaltene Musik gibt es an mehreren Orten: %s. Frag den Nutzer, welche er weiterhören will, und ruf music_move dann mit from (dem Player) auf.",
		movedStopped:   "Ergebnis: Die Musik, die auf %[2]s angehalten war, läuft jetzt auf %[1]s weiter, an der Stelle, an der sie aufgehört hat. Sag es kurz auf deine Weise, mit den Räumen.",
		severalFrom:    "Ergebnis: nichts mitgenommen. Musik läuft an mehreren Orten: %s. Frag den Nutzer, welche er mitnehmen will, und ruf music_move dann mit from auf.",
		alreadyThere:   "Ergebnis: nichts zu tun. Die Musik läuft schon auf %s.",
		noOwnPlayer: "Ergebnis: nichts mitgenommen. Das Gerät, mit dem der Nutzer spricht, hat keinen eigenen Music-Assistant-Player. " +
			"Frag, auf welchem Player die Musik weiterlaufen soll: %s.",
		notThere:  "Ergebnis: nichts mitgenommen. %s ist gerade nicht erreichbar. Erreichbare Player hier: %s.",
		noneThere: "Ergebnis: nichts mitgenommen. Im Raum %s ist gerade kein Music-Assistant-Player erreichbar. Erreichbare Player hier: %s.",
		notStarted: "Ergebnis: Ich habe die Musik an %s übergeben, aber dort läuft sie nicht an; auf %s hat sie womöglich schon aufgehört. " +
			"Sag das dem Nutzer kurz.",
		readFailed:  "Ich kann gerade nicht lesen, wo Musik läuft (%v).",
		moveFailed:  "Home Assistant hat das Mitnehmen abgelehnt: %v",
		watchFailed: "Ich kann nicht verfolgen, ob die Musik auf %s ankommt (%v); nichts mitgenommen.",
		moved:       "Ergebnis: Die Musik läuft jetzt auf %s weiter, an derselben Stelle; auf %s hat sie aufgehört. Sag es kurz auf deine Weise, mit den Räumen.",
	},
	i18n.EN: {
		header: "## Music (Music Assistant)",
		rule: "Play music and radio stations with music_play only on these players, by their " +
			"name; music_play finds the item itself. Other speakers cannot play music from Music Assistant.",
		noArea:   "no area",
		desc:     "Takes the music that plays along to another room or player: the title, the queue and the place in the song move along, and it stops where it was (\"Take the music to the kitchen\", \"Continue the music in the bathroom\", \"Bring the music here\", \"Move the music over here\"). Also \"Let the music go on here\" when it plays in another room. Music stopped elsewhere it fetches too and plays on from where it stopped (\"I listened to the podcast in the bathroom earlier, play it on here\": from is then the bathroom). \"Here\" and \"on this device\" are the device the user speaks to, not the room: leave to out for them. When the device has no player of its own, the tool takes the only one in the room. A room the user says by its name (\"in the living room\"). Only for music from Music Assistant.",
		toDesc:   "Where to: a room or the name of a Music Assistant player. Leave it out for \"here\": then it is the player of the device the user speaks to or, when it has none, the only one in its room. The room the user speaks in stands for that device as well.",
		fromDesc: "Where from, only when the user says so: a room or a player's name. Otherwise the tool finds where music plays.",
		unknown:  "Result: nothing moved. \"%s\" is neither a room with a Music Assistant player nor such a player. The players: %s.",
		severalTo: "Result: nothing moved. The room %s has several Music Assistant players: %s. Take one of them by its " +
			"name; ask only when nothing points to one.",
		nonePlays:      "Result: nothing moved. No Music Assistant player plays music now, and none holds stopped music.",
		severalStopped: "Result: nothing moved. Nothing plays now; stopped music is in several places: %s. Ask the user which to go on with, then call music_move with from (the player).",
		movedStopped:   "Result: The music that was stopped on %[2]s goes on on %[1]s, at the place where it stopped. Say it briefly in your words, with the rooms.",
		severalFrom:    "Result: nothing moved. Music plays in several places: %s. Ask the user which to take along, then call music_move with from.",
		alreadyThere:   "Result: nothing to do. The music plays on %s already.",
		noOwnPlayer: "Result: nothing moved. The device the user speaks to has no Music Assistant player of its own. " +
			"Ask on which player the music should go on: %s.",
		notThere:  "Result: nothing moved. %s cannot be reached now. Players here that can: %s.",
		noneThere: "Result: nothing moved. No Music Assistant player in the room %s can be reached now. Players here that can: %s.",
		notStarted: "Result: I handed the music to %s, but it does not start there; on %s it may have stopped already. " +
			"Tell the user briefly.",
		readFailed:  "I cannot read where music plays right now (%v).",
		moveFailed:  "Home Assistant refused to move the music: %v",
		watchFailed: "I cannot follow whether the music arrives on %s (%v); nothing moved.",
		moved:       "Result: The music goes on on %s, at the same place; on %s it stopped. Say it briefly in your words, with the rooms.",
	},
	i18n.IT: {
		header: "## Musica (Music Assistant)",
		rule: "Riproduci musica e stazioni radio con music_play solo su questi player, con il loro " +
			"nome; music_play trova il brano da solo. Gli altri altoparlanti non possono riprodurre musica di Music Assistant.",
		noArea:   "senza area",
		desc:     "Porta la musica in riproduzione in un'altra stanza o su un altro player: il titolo, la coda e il punto del brano si spostano con lei, e dove era si ferma (\"Porta la musica in cucina\", \"Continua la musica in bagno\", \"Porta qui la musica\", \"Sposta la musica qui\"). Anche \"Fai continuare la musica qui\" quando suona in un'altra stanza. Anche la musica fermata altrove la prende e la fa continuare dal punto in cui si era fermata (\"Prima ho ascoltato il podcast in bagno, fallo continuare qui\": from è allora il bagno). \"Qui\" e \"su questo dispositivo\" sono il dispositivo con cui parla l'utente, non la stanza: per questi tralascia to. Se il dispositivo non ha un proprio player, lo strumento prende l'unico nella stanza. Una stanza l'utente la dice con il suo nome (\"in soggiorno\"). Solo per la musica di Music Assistant.",
		toDesc:   "Dove: una stanza o il nome di un player di Music Assistant. Tralascialo per \"qui\": allora è il player del dispositivo con cui parla l'utente o, se non ne ha, l'unico nella sua stanza. Anche la stanza in cui l'utente sta parlando vale per quel dispositivo.",
		fromDesc: "Da dove, solo quando l'utente lo dice: una stanza o il nome di un player. Altrimenti lo strumento trova da solo dove suona la musica.",
		unknown:  "Risultato: nulla spostato. \"%s\" non è né una stanza con un player di Music Assistant né un player del genere. I player: %s.",
		severalTo: "Risultato: nulla spostato. Nella stanza %s ci sono più player di Music Assistant: %s. Prendine uno con il suo " +
			"nome; chiedi solo quando nulla fa propendere per uno.",
		nonePlays:      "Risultato: nulla spostato. Al momento nessun player di Music Assistant riproduce musica, e nessuno ha musica fermata.",
		severalStopped: "Risultato: nulla spostato. Al momento non suona nulla; c'è musica fermata in più posti: %s. Chiedi all'utente con quale continuare, poi chiama music_move con from (il player).",
		movedStopped:   "Risultato: La musica che era fermata su %[2]s continua su %[1]s, dal punto in cui si era fermata. Dillo in breve a modo tuo, con le stanze.",
		severalFrom:    "Risultato: nulla spostato. La musica suona in più posti: %s. Chiedi all'utente quale spostare, poi chiama music_move con from.",
		alreadyThere:   "Risultato: niente da fare. La musica suona già su %s.",
		noOwnPlayer: "Risultato: nulla spostato. Il dispositivo con cui parla l'utente non ha un proprio player di Music Assistant. " +
			"Chiedi su quale player deve continuare la musica: %s.",
		notThere:  "Risultato: nulla spostato. %s al momento non è raggiungibile. Player raggiungibili qui: %s.",
		noneThere: "Risultato: nulla spostato. Nella stanza %s al momento nessun player di Music Assistant è raggiungibile. Player raggiungibili qui: %s.",
		notStarted: "Risultato: ho passato la musica a %s, ma lì non parte; su %s potrebbe essersi già fermata. " +
			"Dillo in breve all'utente.",
		readFailed:  "Al momento non riesco a leggere dove suona la musica (%v).",
		moveFailed:  "Home Assistant ha rifiutato di spostare la musica: %v",
		watchFailed: "Non riesco a seguire se la musica arriva su %s (%v); nulla spostato.",
		moved:       "Risultato: la musica continua su %s, dallo stesso punto; su %s si è fermata. Dillo in breve a modo tuo, con le stanze.",
	},
}

// Section is the prefix's section on the Music Assistant players, per area
// (docs/spec/music-players.md, part 1); "" without any.
func Section(l i18n.Lang, players []Player) string {
	if len(players) == 0 {
		return ""
	}
	t := i18n.Pick(catalog, l)
	byArea := map[string][]string{}
	for _, p := range players {
		area := p.AreaName
		if p.Area == "" {
			area = ""
		} else if area == "" {
			area = p.Area
		}
		byArea[area] = append(byArea[area], p.label())
	}
	areas := make([]string, 0, len(byArea))
	for a := range byArea {
		if a != "" {
			areas = append(areas, a)
		}
	}
	sort.Strings(areas)
	if _, ok := byArea[""]; ok {
		areas = append(areas, "")
	}
	var b strings.Builder
	b.WriteString(t.header + "\n" + t.rule)
	for _, a := range areas {
		names := byArea[a]
		sort.Strings(names)
		label := a
		if a == "" {
			label = t.noArea
		}
		fmt.Fprintf(&b, "\n- %s: %s", label, strings.Join(names, ", "))
	}
	return b.String()
}

// Options are what music_move needs from the app.
type Options struct {
	Lang i18n.Lang
	// Players are the exposed Music Assistant players now.
	Players func() []Player
	// Area resolves what the model says ("Küche") to an area id; "" if unknown.
	Area func(name string) string
	// Device is a device of the registry by its id; false when there is none
	// (music_move without to, decision 50).
	Device func(id string) (Device, bool)
	// States reads the states of these players (one filtered read): the
	// state and the group each is in.
	States func(ctx context.Context, entities []string) (map[string]State, error)
	// Transfer is music_assistant.transfer_queue from source to target;
	// autoPlay sets auto_play, for a source that was stopped (decision 67,
	// row I2).
	Transfer func(ctx context.Context, target, source string, autoPlay bool) error
	// Play is music_assistant.play_media on the player with the item, by
	// its name (music_play, decision 63).
	Play func(ctx context.Context, player string, item Item) error
	// Watch subscribes to one player's state (subscribe_entities filtered to
	// it): fn gets the state Home Assistant reports, first the one the player
	// has, then each change; a player Home Assistant does not know has State
	// "". fn runs on the connection's read loop and must not block. stop ends
	// the subscription (music_move, decision 58).
	Watch func(ctx context.Context, entity string, fn func(State)) (stop func(), err error)
	// Clock bounds music_move's wait for the target to play; nil is the real
	// clock.
	Clock iclock.Clock
	// Join is media_player.join on the leader with these members; Unjoin
	// media_player.unjoin on a player (music_group).
	Join   func(ctx context.Context, leader string, members []string) error
	Unjoin func(ctx context.Context, player string) error
	// Queue is music_assistant.play_media on the player with the item and
	// enqueue (EnqueueNext, EnqueueAdd) (music_queue).
	Queue func(ctx context.Context, player string, item Item, enqueue string) error
	// More is music_assistant.play_media on the player with the seed,
	// enqueue "add" and radio_mode on: similar music after the current
	// item (music_more).
	More func(ctx context.Context, player string, seed Item) error
	// Seek is media_player.media_seek on the player to the position in
	// seconds (music_seek).
	Seek func(ctx context.Context, player string, position float64) error
	// Parts is Music Assistant's own interface for a part of an item (a
	// podcast's episode, an audiobook's chapter; part 12); nil without its
	// token, and then no tool offers part (decision 74).
	Parts Parts
	// Now is the clock for the current place in the song (music_seek);
	// nil is time.Now.
	Now    func() time.Time
	Logger *slog.Logger
}

// State is a player's state and the players of its group (group_members,
// the player itself among them; empty when it is in none); Content is its
// media_content_id, Music Assistant's URI of what it plays.
type State struct {
	State   string
	Members []string
	Content string
	// Position is media_position in seconds, PositionKnown whether the
	// player has it; PositionAt is media_position_updated_at, zero when
	// missing. Duration is media_duration in seconds, 0 when missing
	// (music_seek).
	Position      float64
	PositionKnown bool
	PositionAt    time.Time
	Duration      float64
}

// Tool is music_move, offered while there is a Music Assistant player.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func Tool(o Options) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(catalog, l).desc }
	schema := func(l i18n.Lang) string {
		t := i18n.Pick(catalog, l)
		b, _ := json.Marshal(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"to":   map[string]any{"type": "string", "description": t.toDesc},
				"from": map[string]any{"type": "string", "description": t.fromDesc},
			},
		})
		return string(b)
	}
	log := o.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return tools.InternalTool{
		Name: ToolMove, Description: describe(o.Lang), Schema: schema(o.Lang), DescribeIn: describe, SchemaIn: schema,
		Enabled: func() bool { return len(o.Players()) > 0 },
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			t := i18n.PickIn(ctx, catalog, o.Lang)
			var a struct{ To, From string }
			if err := json.Unmarshal(inv.Args, &a); err != nil {
				return "", fmt.Errorf("the arguments of %s are no JSON object: %.200q", ToolMove, string(inv.Args))
			}
			return move(ctx, o, t, log, inv, a.To, a.From)
		},
	}
}

// find is the players a room or a name stands for where music goes (the
// target of music_move, the players music_group adds or takes out): the player of that
// name, else the players of that area; a name wins over an area. area is
// the area's display name when the players are an area's. ok is false when
// it is neither.
func find(o Options, players []Player, what string) ([]Player, string, bool) {
	if p, ok := named(players, what); ok {
		return []Player{p}, "", true
	}
	return inArea(o, players, what)
}

// findSource is the players a room or a name stands for where a tool looks
// for the player that plays (music_move's from, the player of music_queue,
// music_more and music_seek; docs/spec/music-players.md, decision 49): a
// word that is both a player's name and an area's is both, the named player
// and the players of that area, for source to take the one that plays. ok is
// false when it is neither.
func findSource(o Options, players []Player, what string) ([]Player, bool) {
	var out []Player
	p, isName := named(players, what)
	if isName {
		out = append(out, p)
	}
	area, _, _ := inArea(o, players, what)
	for _, q := range area {
		if !isName || q.Entity != p.Entity {
			out = append(out, q)
		}
	}
	return out, len(out) > 0
}

// named is the player one of whose names is what.
func named(players []Player, what string) (Player, bool) {
	key := strings.ToLower(strings.TrimSpace(what))
	for _, p := range players {
		for _, n := range p.Names {
			if n == key {
				return p, true
			}
		}
	}
	return Player{}, false
}

// inArea is the players of the area what names, with the area's display
// name; ok is false when it is no area or has none.
func inArea(o Options, players []Player, what string) ([]Player, string, bool) {
	area := o.Area(strings.ToLower(strings.TrimSpace(what)))
	if area == "" {
		return nil, "", false
	}
	var out []Player
	areaName := area
	for _, p := range players {
		if p.Area == area {
			out = append(out, p)
			if p.AreaName != "" {
				areaName = p.AreaName
			}
		}
	}
	return out, areaName, len(out) > 0
}

// own is the Music Assistant player of the device a turn comes from
// (docs/spec/music-players.md, decision 50): the one on that device, else the
// one whose device has the same name as the integration gave it, the same
// manufacturer and the same model. ok is false without exactly one; two that
// match leave a log line.
func own(o Options, log *slog.Logger, players []Player, deviceID string) (Player, bool) {
	if deviceID == "" {
		return Player{}, false
	}
	for _, p := range players {
		if p.Device == deviceID {
			return p, true
		}
	}
	if o.Device == nil {
		return Player{}, false
	}
	dev, ok := o.Device(deviceID)
	name := strings.ToLower(strings.TrimSpace(dev.Name))
	if !ok || name == "" {
		return Player{}, false
	}
	var found []Player
	for _, p := range players {
		if strings.ToLower(strings.TrimSpace(p.DeviceName)) == name && p.Manufacturer == dev.Manufacturer && p.Model == dev.Model {
			found = append(found, p)
		}
	}
	if len(found) > 1 {
		log.Info("music_move: several Music Assistant players match the device the user speaks to; none is taken",
			"device", deviceID, "name", dev.Name, "players", list(found))
	}
	if len(found) != 1 {
		return Player{}, false
	}
	return found[0], true
}

// inAreaID is the players of the area with this id; all players when it is
// "" or has none.
func inAreaID(players []Player, area string) []Player {
	var out []Player
	for _, p := range players {
		if area != "" && p.Area == area {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return players
	}
	return out
}

func where(p Player) string {
	if p.AreaName == "" {
		return p.label()
	}
	return p.label() + " (" + p.AreaName + ")"
}

func list(players []Player) string {
	out := make([]string, len(players))
	for i, p := range players {
		out[i] = where(p)
	}
	return strings.Join(out, ", ")
}

// How music_move found its target, for the log line of the move.
const (
	byDevice = "the device's own player"
	byName   = "a name"
	byArea   = "an area"
	byRoom   = "the room the user speaks in"
	byOnly   = "the only player there in the area of the turn"
)

func move(ctx context.Context, o Options, t texts, log *slog.Logger, inv tools.Invocation, to, from string) (string, error) {
	players := o.Players()
	targets, areaName, how, answer := targetFor(o, log, t.target(), players, inv, to)
	if answer != "" {
		return answer, nil
	}
	var sources []Player
	if strings.TrimSpace(from) != "" {
		var ok bool
		if sources, ok = findSource(o, players, from); !ok {
			return fmt.Sprintf(t.unknown, from, list(players)), nil
		}
	} else {
		sources = players
	}
	near := inAreaID(players, inv.Area)
	states, err := o.States(ctx, entities(sources, targets, near))
	if err != nil {
		log.Warn("music_move: could not read the players' states", "error", err)
		return "", fmt.Errorf(t.readFailed, err)
	}
	target, answer := thereTarget(log, ToolMove, t.target(), states, targets, near, areaName, how)
	if answer != "" {
		return answer, nil
	}
	source, stopped, answer := moveSource(t, states, sources, inv.Area, target)
	if answer != "" {
		return answer, nil
	}
	if source.Entity == target.Entity {
		return fmt.Sprintf(t.alreadyThere, where(target)), nil
	}
	// Decision 58: the first later state with playing and the source's
	// media_content_id; a source without one: playing alone.
	content := states[source.Entity].Content
	res, stage, err := waitPlays(ctx, o, target.Entity, func(_, st State) bool {
		return st.State == "playing" && (content == "" || st.Content == content)
	}, nil, func(ctx context.Context) error { return o.Transfer(ctx, target.Entity, source.Entity, stopped) })
	switch stage {
	case stageWatch:
		log.Warn("music_move: could not watch the target; nothing moves", "target", target.Entity, "error", err)
		return "", fmt.Errorf(t.watchFailed, where(target), err)
	case stageCall:
		log.Warn("music_move: Home Assistant refused the move", "from", source.Entity, "to", target.Entity, "error", err)
		return "", fmt.Errorf(t.moveFailed, err)
	case stageCut:
		log.Info("music_move: the wait for the target to play was cut; the move stays asked for", "target", target.Entity,
			"error", err)
		return "", err
	}
	if res.plays {
		log.Info("music moved", "from", source.Entity, "to", target.Entity, "to_given", to, "found_by", how,
			"stopped", stopped, "waited_ms", res.waited.Milliseconds())
		if stopped {
			return fmt.Sprintf(t.movedStopped, where(target), where(source)), nil
		}
		return fmt.Sprintf(t.moved, where(target), where(source)), nil
	}
	log.Warn("music_move: the target did not start playing", "from", source.Entity, "to", target.Entity, "to_given", to,
		"found_by", how, "stopped", stopped, "state", res.state, "waited_ms", res.waited.Milliseconds())
	return fmt.Sprintf(t.notStarted, where(target), where(source)), nil
}

// targetTexts are the answers about a target, of music_move and music_play.
type targetTexts struct {
	noOwnPlayer, unknown, severalTo, notThere, noneThere string
}

func (t texts) target() targetTexts {
	return targetTexts{noOwnPlayer: t.noOwnPlayer, unknown: t.unknown, severalTo: t.severalTo, notThere: t.notThere, noneThere: t.noneThere}
}

// targetFor is the candidates for where music goes (music_move's to,
// music_play's player), before their states are read: without to the
// device's own player (decision 50), or, when it has none, the players of
// the turn's area, of which thereTarget takes the only one that is there
// (decision 78); the room the user speaks in, or a
// player named like it, the device's own player when it has one (decision
// 56); else the player of that name or the players of that area. how says
// which; answer is the sentence for the model when there is none.
func targetFor(o Options, log *slog.Logger, tt targetTexts, players []Player, inv tools.Invocation, to string) (targets []Player, areaName, how, answer string) {
	if strings.TrimSpace(to) == "" {
		p, ok := own(o, log, players, inv.DeviceID)
		if ok {
			return []Player{p}, "", byDevice, ""
		}
		// inAreaID gives every player for an area without one: those are not here.
		if near := inAreaID(players, inv.Area); inv.Area != "" && near[0].Area == inv.Area {
			return near, "", byOnly, ""
		}
		return nil, "", "", fmt.Sprintf(tt.noOwnPlayer, list(players))
	}
	if p, ok := roomOfTurn(o, log, players, inv, to); ok {
		return []Player{p}, "", byRoom, ""
	}
	targets, areaName, ok := find(o, players, to)
	if !ok {
		return nil, "", "", fmt.Sprintf(tt.unknown, to, list(players))
	}
	if areaName != "" {
		return targets, areaName, byArea, ""
	}
	return targets, "", byName, ""
}

// thereTarget is the one target among the candidates that is there
// (decision 57): a player not there is left out; none, or several in an
// area, is the sentence for the model, near the players of the turn's area.
// For a device without a player of its own (decision 78) that sentence is the
// question which player to take: those that are there, all when none is.
func thereTarget(log *slog.Logger, tool string, tt targetTexts, states map[string]State, targets, near []Player, areaName, how string) (Player, string) {
	there := reachable(states, targets)
	switch {
	case how == byOnly && len(there) != 1:
		log.Info(tool+": the device has no player of its own, and its area not exactly one that is there; nothing is called",
			"players", list(targets), "there", len(there))
		if len(there) == 0 {
			there = targets
		}
		return Player{}, fmt.Sprintf(tt.noOwnPlayer, list(there))
	case len(there) == 0 && how == byArea:
		log.Info(tool+": no player of the area can be reached; nothing is called", "area", areaName, "players", list(targets))
		return Player{}, fmt.Sprintf(tt.noneThere, areaName, list(reachable(states, near)))
	case len(there) == 0:
		log.Info(tool+": the target cannot be reached; nothing is called", "target", targets[0].Entity,
			"state", states[targets[0].Entity].State)
		return Player{}, fmt.Sprintf(tt.notThere, where(targets[0]), list(reachable(states, near)))
	case len(there) > 1:
		return Player{}, fmt.Sprintf(tt.severalTo, areaName, list(there))
	}
	return there[0], ""
}

// Where waitPlays ended other than with its result.
const (
	stageDone  = ""
	stageWatch = "watch" // the subscription could not be opened; nothing was called
	stageCall  = "call"  // Home Assistant refused the call
	stageCut   = "cut"   // the turn ended while it waited
)

// waitResult is how waitPlays ended: whether the target plays, its last
// state and the time waited from the call.
type waitResult struct {
	plays  bool
	state  string
	waited time.Duration
}

// waitPlays calls call and waits for the target to play (decisions 58 and
// 61): the subscription to the target is opened before the call; its first
// state (the one the target had) does not count, and the first later one
// that counts accepts ends the wait, also when it comes before the call's
// answer (rows T2, P2, P3). atOnce, when given, ends the wait as soon as the
// call succeeded when it accepts the first state (decision 66: a target that
// played already). Without it within PlayBound, or when the target turns
// unavailable, plays is false. The subscription is closed when it returns.
//
// The first state is in before the call's answer: Home Assistant sends it on
// the same connection right after the subscription's result, and the call is
// sent after that.
func waitPlays(ctx context.Context, o Options, target string, counts func(first, st State) bool, atOnce func(first State) bool,
	call func(context.Context) error) (waitResult, string, error) {
	var mu sync.Mutex
	var first State
	seen, last := false, ""
	plays, gone := make(chan struct{}), make(chan struct{})
	var playsOnce, goneOnce sync.Once
	stop, err := o.Watch(ctx, target, func(st State) {
		mu.Lock()
		initial := !seen
		if initial {
			first = st
		}
		seen, last = true, st.State
		before := first
		mu.Unlock()
		switch {
		case initial:
		case counts(before, st):
			playsOnce.Do(func() { close(plays) })
		case st.State == "unavailable" || st.State == "":
			goneOnce.Do(func() { close(gone) })
		}
	})
	if err != nil {
		return waitResult{}, stageWatch, err
	}
	defer stop()
	clk := iclock.Or(o.Clock)
	began := clk.Now()
	if err := call(ctx); err != nil {
		return waitResult{}, stageCall, err
	}
	res := waitResult{}
	mu.Lock()
	already := seen && atOnce != nil && atOnce(first)
	mu.Unlock()
	if already {
		mu.Lock()
		res.plays, res.state = true, last
		mu.Unlock()
		res.waited = clk.Since(began)
		return res, stageDone, nil
	}
	timer := clk.NewTimer(PlayBound)
	defer timer.Stop()
	select {
	case <-plays:
		res.plays = true
	case <-gone:
	case <-timer.C():
	case <-ctx.Done():
		return waitResult{}, stageCut, ctx.Err()
	}
	mu.Lock()
	res.state = last
	mu.Unlock()
	res.waited = clk.Since(began)
	return res, stageDone, nil
}

// roomOfTurn is the device's own player when to is the area of the turn, or
// a player named like it, and the device has one (decision 56).
func roomOfTurn(o Options, log *slog.Logger, players []Player, inv tools.Invocation, to string) (Player, bool) {
	if inv.Area == "" || o.Area(strings.ToLower(strings.TrimSpace(to))) != inv.Area {
		return Player{}, false
	}
	return own(o, log, players, inv.DeviceID)
}

// reachable are the players whose state is there: neither unavailable nor
// unknown to Home Assistant (decision 57).
func reachable(states map[string]State, players []Player) []Player {
	var out []Player
	for _, p := range players {
		if st := states[p.Entity].State; st != "" && st != "unavailable" {
			out = append(out, p)
		}
	}
	return out
}

// entities are the ids of these players, each once.
func entities(groups ...[]Player) []string {
	var out []string
	seen := map[string]bool{}
	for _, g := range groups {
		for _, p := range g {
			if !seen[p.Entity] {
				seen[p.Entity] = true
				out = append(out, p.Entity)
			}
		}
	}
	return out
}

// moveSource is music_move's source among candidates: the one that plays
// or is paused (source); when none does, a player stopped with an item
// still in its state (idle with a media_content_id, decision 67), never the
// target itself. Several stopped are named for the model to ask, without
// preferring the turn's area: there other players often hold an old item.
// stopped says the source was stopped, to move it with auto_play.
func moveSource(t texts, states map[string]State, candidates []Player, turnArea string, target Player) (p Player, stopped bool, answer string) {
	if p, several := source(states, candidates, turnArea); p.Entity != "" {
		return p, false, ""
	} else if len(several) > 0 {
		return Player{}, false, fmt.Sprintf(t.severalFrom, list(several))
	}
	var held []Player
	for _, c := range candidates {
		if st := states[c.Entity]; c.Entity != target.Entity && st.State == "idle" && st.Content != "" {
			held = append(held, c)
		}
	}
	switch len(held) {
	case 0:
		return Player{}, false, t.nonePlays
	case 1:
		return held[0], true, ""
	}
	return Player{}, false, fmt.Sprintf(t.severalStopped, list(held))
}

// source picks the player that plays among candidates from their states.
// Without one, several are the players that play (or are paused) when there
// are more than one and none is in the turn's area; empty when none plays.
func source(states map[string]State, candidates []Player, turnArea string) (Player, []Player) {
	pick := func(state string) []Player {
		var out []Player
		for _, p := range candidates {
			if states[p.Entity].State == state {
				out = append(out, p)
			}
		}
		return out
	}
	found := pick("playing")
	if len(found) == 0 {
		found = pick("paused")
	}
	switch len(found) {
	case 0:
		return Player{}, nil
	case 1:
		return found[0], nil
	}
	var here []Player
	for _, p := range found {
		if turnArea != "" && p.Area == turnArea {
			here = append(here, p)
		}
	}
	if len(here) == 1 {
		return here[0], nil
	}
	return Player{}, found
}

// OnlyWithout offers tool (radio_play) only while there is no Music Assistant
// player: radio then plays through them as music (docs/spec/music-players.md,
// part 4).
func OnlyWithout(tool tools.InternalTool, players func() []Player) tools.InternalTool {
	before := tool.Enabled
	tool.Enabled = func() bool { return len(players()) == 0 && (before == nil || before()) }
	return tool
}
