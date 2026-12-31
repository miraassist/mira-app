package music

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

// ToolVolume is the one tool for every volume (docs/spec/music-players.md,
// part 7, decisions 51 to 55 and 79): the music that plays, found by Mira,
// the satellite the user speaks to while nothing plays, or a device the user
// names. Home Assistant's HassSetVolume and
// HassSetVolumeRelative are hidden from the model (HiddenHATools).
const ToolVolume = "volume"

// HiddenHATools are Home Assistant's volume tools, which the model does not
// get: the tool volume replaces them (decision 55).
var HiddenHATools = []string{"HassSetVolume", "HassSetVolumeRelative"}

// stepPoints is one step: 10 percentage points (decision 53).
const stepPoints = 0.10

// VolumeRequest is what the tool asks for: Step whole steps or Level in
// percent (exactly one); Name a device the user named and Area a room the
// user named ("" for none); TurnArea the turn's area id and TurnDevice its
// device id ("" for none, as in a chat).
type VolumeRequest struct {
	Step                 *int
	Level                *float64
	Name, Area, TurnArea string
	TurnDevice           string
}

// VolumeResult is what was done. Lowered: the players were lowered by Mira
// and get the new volume when the turn ends; else they have it at once.
// Players are the players with their new volume. NoMusic: no music played,
// and the player is the speaker of the satellite the user speaks to
// (decision 79). Otherwise one of: Unknown
// an area Mira does not know (Areas the areas with media
// players), UnknownName a name that reaches no media player, Ambiguous the
// media players a name reaches, NoVolume a named player without a volume,
// Several the players that play in more than one area; none of them and no
// Players: no music plays there.
type VolumeResult struct {
	Lowered     bool
	NoMusic     bool
	Players     []PlayerVolume
	Unknown     string
	Areas       []string
	UnknownName string
	Asked       string
	Ambiguous   []Player
	NoVolume    *Player
	Several     []Player
}

// PlayerVolume is a player and its new volume.
type PlayerVolume struct {
	Player Player
	Level  float64
}

type volumeReq struct {
	req   VolumeRequest
	reply chan volumeReply
}

type volumeReply struct {
	res VolumeResult
	err error
}

// errDuckerStopped is the error when the ducker no longer runs.
var errDuckerStopped = errors.New("the ducker does not run (Mira stops)")

// Volume hands a request of the tool to the ducker's goroutine and waits
// for its answer (decision 51: one loop writes the lowered players).
func (d *Ducker) Volume(ctx context.Context, req VolumeRequest) (VolumeResult, error) {
	r := volumeReq{req: req, reply: make(chan volumeReply, 1)}
	select {
	case d.volumes <- r:
	case <-d.stopped:
		return VolumeResult{}, errDuckerStopped
	case <-ctx.Done():
		return VolumeResult{}, ctx.Err()
	}
	select {
	case a := <-r.reply:
		return a.res, a.err
	case <-ctx.Done():
		return VolumeResult{}, ctx.Err()
	}
}

// newLevel is a volume after a request, from base: base plus the steps, or
// the level; in whole percent, within 0 and 100 % (decisions 52, 53).
func newLevel(base float64, req VolumeRequest) float64 {
	v := base
	if req.Level != nil {
		v = *req.Level / 100
	} else if req.Step != nil {
		v = base + float64(*req.Step)*stepPoints
	}
	return math.Min(1, math.Max(0, math.Round(v*100)/100))
}

// SetVolume does a request of the tool; it runs in the ducker's goroutine
// (exported for the tests, as Update).
func (d *Ducker) SetVolume(ctx context.Context, req VolumeRequest) (VolumeResult, error) {
	players := d.o.Players()
	media := players
	if d.o.Media != nil {
		media = d.o.Media()
	}
	byID := map[string]Player{}
	for _, p := range media {
		byID[p.Entity] = p
	}
	for _, p := range players {
		byID[p.Entity] = p
	}
	player := func(id string) Player {
		if p, ok := byID[id]; ok {
			return p
		}
		p := Player{Entity: id}
		if d.o.Label != nil {
			p.Name = d.o.Label(id)
		}
		return p
	}
	area := req.TurnArea
	if strings.TrimSpace(req.Area) != "" {
		if area = d.o.Area(req.Area); area == "" {
			return VolumeResult{Unknown: req.Area, Areas: playerAreas(media)}, nil
		}
	}
	if strings.TrimSpace(req.Name) != "" {
		var ids []string
		for _, id := range d.o.Named(req.Name, req.Area) {
			if strings.HasPrefix(id, "media_player.") {
				ids = append(ids, id)
			}
		}
		switch len(ids) {
		case 0:
			return VolumeResult{UnknownName: req.Name}, nil
		case 1:
		default:
			res := VolumeResult{Asked: req.Name}
			for _, id := range ids {
				res.Ambiguous = append(res.Ambiguous, player(id))
			}
			return res, nil
		}
		for a, dk := range d.areas {
			if _, ok := dk.players[ids[0]]; ok {
				return d.later(a, dk, []string{ids[0]}, req, player), nil
			}
		}
		return d.now(ctx, []Player{player(ids[0])}, req, true, nil)
	}
	// The music: what Mira lowered in the area (decision 51).
	if dk := d.areas[area]; area != "" && dk != nil && len(dk.players) > 0 {
		return d.later(area, dk, slices.Sorted(maps.Keys(dk.players)), req, player), nil
	}
	// Not lowered: the area's media players that play, from their volume
	// now (radio without Music Assistant plays on a speaker of its own).
	var cands []Player
	for _, p := range media {
		if area == "" || p.Area == area {
			cands = append(cands, p)
		}
	}
	// While none plays, it is the speaker of the satellite the user speaks
	// to (decision 79). The room the user speaks in counts as not named; in
	// another room nothing is set.
	var own *Player
	if d.o.Speaker != nil && req.TurnDevice != "" && area == req.TurnArea {
		if id := d.o.Speaker(ctx, req.TurnDevice); id != "" {
			p := player(id)
			own = &p
		}
	}
	return d.now(ctx, cands, req, false, own)
}

// later gives lowered players their new volume, from their volume before:
// it replaces that volume, and setting back at the turn's end sets it
// (decision 52). Nothing is called now.
func (d *Ducker) later(area string, dk *ducked, ids []string, req VolumeRequest, player func(string) Player) VolumeResult {
	res := VolumeResult{Lowered: true}
	var done []string
	for _, id := range ids {
		l := dk.players[id]
		to := newLevel(l.from, req)
		dk.players[id] = lowered{from: to, to: l.to}
		res.Players = append(res.Players, PlayerVolume{Player: player(id), Level: to})
		done = append(done, fmt.Sprintf("%s %.2f->%.2f", id, l.from, to))
	}
	d.log.Info("volume after the turn", "area", area, "players", strings.Join(done, ", "))
	return res
}

// now sets players at once, from their volume now: those that play, or
// with named the one player the user named, whatever its state. own is the
// speaker of the satellite the user speaks to, taken when none plays (nil
// for none).
func (d *Ducker) now(ctx context.Context, cands []Player, req VolumeRequest, named bool, own *Player) (VolumeResult, error) {
	ids := make([]string, len(cands), len(cands)+1)
	for i, p := range cands {
		ids[i] = p.Entity
	}
	if own != nil && !slices.Contains(ids, own.Entity) {
		ids = append(ids, own.Entity)
	}
	if len(ids) == 0 {
		return VolumeResult{}, nil
	}
	vols, err := d.o.Volumes(ctx, ids)
	if err != nil {
		d.log.Warn("volume: cannot read the players' states; nothing is set", "players", strings.Join(ids, ","), "error", err)
		return VolumeResult{}, fmt.Errorf("could not read the states of %s: %w", strings.Join(ids, ","), err)
	}
	var targets []Player
	areas := map[string]bool{}
	for _, p := range cands {
		v := vols[p.Entity]
		switch {
		case named && !v.Known:
			return VolumeResult{NoVolume: &p}, nil
		case named || (v.State == "playing" && v.Known):
			targets = append(targets, p)
			areas[p.Area] = true
		}
	}
	if len(areas) > 1 {
		return VolumeResult{Several: targets}, nil
	}
	res := VolumeResult{}
	if len(targets) == 0 && own != nil {
		if !vols[own.Entity].Known {
			d.log.Info("volume: no music plays and the satellite's speaker has no volume; nothing is set", "player", own.Entity, "state", vols[own.Entity].State)
			return VolumeResult{NoVolume: own}, nil
		}
		targets, res.NoMusic = []Player{*own}, true
	}
	var done []string
	for _, p := range targets {
		from := vols[p.Entity].Level
		to := newLevel(from, req)
		if err := d.o.SetVolume(ctx, p.Entity, to); err != nil {
			d.log.Warn("volume: home assistant refused volume_set", "player", p.Entity, "volume", from, "to", to, "error", err)
			return res, fmt.Errorf("Home Assistant refused the volume of %s (%.0f %%): %w", p.label(), to*100, err)
		}
		res.Players = append(res.Players, PlayerVolume{Player: p, Level: to})
		done = append(done, fmt.Sprintf("%s %.2f->%.2f", p.Entity, from, to))
	}
	switch {
	case res.NoMusic:
		d.log.Info("volume set: no music plays, so the satellite's speaker", "players", strings.Join(done, ", "))
	case len(done) > 0:
		d.log.Info("volume set", "players", strings.Join(done, ", "))
	}
	return res, nil
}

// playerAreas are the names of the areas with media players.
func playerAreas(players []Player) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range players {
		if p.AreaName != "" && !seen[p.AreaName] {
			seen[p.AreaName] = true
			out = append(out, p.AreaName)
		}
	}
	return slices.Sorted(slices.Values(out))
}

type volumeTexts struct {
	desc, stepDesc, levelDesc, nameDesc, areaDesc string
	later, now, own, nonePlays, several, unknown  string
	unknownName, ambiguous, noVolume              string
}

var volumeCatalog = map[i18n.Lang]volumeTexts{
	i18n.DE: {
		desc: "Stellt jede Lautstärke: lauter, leiser oder auf einen Wert („Musik lauter“, „Mach die Musik zwei Stufen leiser“, " +
			"„Musik auf 20 Prozent“, „Fernseher leiser“). Ohne name ist es die Musik, die gerade läuft: den Player findet das Werkzeug " +
			"selbst, den, der im Raum des Geräts spielt. Läuft dort nichts, ist es das Gerät, mit dem der Nutzer spricht („Stell die " +
			"Lautstärke auf 40 Prozent“). Eine Stufe sind 10 Prozent, bei der Musik gerechnet von der Lautstärke, die sie " +
			"hatte, bevor du zugehört hast. Genau eins von step und level.",
		stepDesc:  "Um wie viele Stufen: positiv lauter, negativ leiser („lauter“ = 1, „zwei Stufen leiser“ = -2).",
		levelDesc: "Auf welchen Wert, in Prozent von 0 bis 100 („auf 20 Prozent“ = 20).",
		nameDesc:  "Nur wenn der Nutzer ein Gerät nennt („Fernseher leiser“): sein Name. Für die Musik, die läuft, weglassen.",
		areaDesc:  "Nur wenn der Nutzer einen Raum nennt („Musik in der Küche lauter“). Sonst weglassen.",
		later:     "Ergebnis: Nach deiner Antwort kommt die Musik mit dieser Lautstärke zurück: %s.",
		now:       "Ergebnis: Die Lautstärke ist jetzt: %s.",
		own:       "Ergebnis: Es läuft keine Musik; geändert ist die Lautstärke des Geräts, mit dem der Nutzer spricht. Sie ist jetzt: %s.",
		nonePlays: "Ergebnis: nichts geändert. Dort läuft gerade keine Musik.",
		several:   "Ergebnis: nichts geändert. Musik läuft in mehreren Räumen: %s. Frag den Nutzer, in welchem Raum, und ruf volume dann mit area auf.",
		unknown:   "Ergebnis: nichts geändert. „%s“ ist kein Raum, den ich kenne. Die Räume mit Lautsprechern: %s.",
		unknownName: "Ergebnis: nichts geändert. „%s“ ist kein Gerät mit einer Lautstärke. Frag den Nutzer, welches er meint; " +
			"meint er die Musik, die läuft, ruf volume ohne name auf.",
		ambiguous: "Ergebnis: nichts geändert. „%s“ heißen mehrere Geräte: %s. Frag den Nutzer, welches er meint.",
		noVolume:  "Ergebnis: nichts geändert. %s hat gerade keine Lautstärke (aus oder nicht erreichbar).",
	},
	i18n.EN: {
		desc: "Sets every volume: louder, quieter or to a value (\"Music louder\", \"Turn the music down two steps\", " +
			"\"Music to 20 percent\", \"TV quieter\"). Without name it is the music that plays: the tool finds the player itself, the " +
			"one that plays in the device's room. While nothing plays there, it is the device the user speaks to (\"Set the volume to " +
			"40 percent\"). A step is 10 percent, for the music counted from the volume it had before you " +
			"listened. Exactly one of step and level.",
		stepDesc:  "By how many steps: positive louder, negative quieter (\"louder\" = 1, \"two steps down\" = -2).",
		levelDesc: "To which value, in percent from 0 to 100 (\"to 20 percent\" = 20).",
		nameDesc:  "Only when the user names a device (\"TV quieter\"): its name. Leave it out for the music that plays.",
		areaDesc:  "Only when the user names a room (\"Music in the kitchen louder\"). Otherwise leave it out.",
		later:     "Result: After your answer the music comes back at this volume: %s.",
		now:       "Result: The volume is now: %s.",
		own:       "Result: No music plays; what changed is the volume of the device the user speaks to. It is now: %s.",
		nonePlays: "Result: nothing changed. No music plays there now.",
		several:   "Result: nothing changed. Music plays in several rooms: %s. Ask the user which room, then call volume with area.",
		unknown:   "Result: nothing changed. \"%s\" is no room I know. The rooms with speakers: %s.",
		unknownName: "Result: nothing changed. \"%s\" is no device with a volume. Ask the user which one; " +
			"if they mean the music that plays, call volume without name.",
		ambiguous: "Result: nothing changed. Several devices are called \"%s\": %s. Ask the user which one.",
		noVolume:  "Result: nothing changed. %s has no volume now (off or not reachable).",
	},
	i18n.IT: {
		desc: "Regola qualsiasi volume: più alto, più basso o a un valore (\"Musica più alta\", \"Abbassa la musica di due livelli\", " +
			"\"Musica al 20 per cento\", \"TV più bassa\"). Senza name è la musica in riproduzione: lo strumento trova da solo il player, " +
			"quello che suona nella stanza del dispositivo. Se lì non suona nulla, è il dispositivo con cui parla l'utente (\"Imposta il " +
			"volume al 40 per cento\"). Un livello è il 10 per cento, per la musica calcolato dal volume che aveva prima " +
			"che tu ascoltassi. Esattamente uno tra step e level.",
		stepDesc:  "Di quanti livelli: positivo più alto, negativo più basso (\"più alto\" = 1, \"due livelli più basso\" = -2).",
		levelDesc: "A quale valore, in percentuale da 0 a 100 (\"al 20 per cento\" = 20).",
		nameDesc:  "Solo quando l'utente nomina un dispositivo (\"TV più bassa\"): il suo nome. Tralascialo per la musica in riproduzione.",
		areaDesc:  "Solo quando l'utente nomina una stanza (\"Musica in cucina più alta\"). Altrimenti tralascialo.",
		later:     "Risultato: dopo la tua risposta la musica torna con questo volume: %s.",
		now:       "Risultato: il volume ora è: %s.",
		own:       "Risultato: non suona musica; è cambiato il volume del dispositivo con cui parla l'utente. Ora è: %s.",
		nonePlays: "Risultato: nulla cambiato. Lì al momento non suona musica.",
		several:   "Risultato: nulla cambiato. La musica suona in più stanze: %s. Chiedi all'utente in quale stanza, poi chiama volume con area.",
		unknown:   "Risultato: nulla cambiato. \"%s\" non è una stanza che conosco. Le stanze con altoparlanti: %s.",
		unknownName: "Risultato: nulla cambiato. \"%s\" non è un dispositivo con un volume. Chiedi all'utente quale intende; " +
			"se intende la musica in riproduzione, chiama volume senza name.",
		ambiguous: "Risultato: nulla cambiato. Più dispositivi si chiamano \"%s\": %s. Chiedi all'utente quale intende.",
		noVolume:  "Risultato: nulla cambiato. %s al momento non ha un volume (spento o non raggiungibile).",
	},
}

// VolumeTool is the tool volume; the ducker does the work in its
// goroutine.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func VolumeTool(lang i18n.Lang, d *Ducker) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(volumeCatalog, l).desc }
	schema := func(l i18n.Lang) string {
		t := i18n.Pick(volumeCatalog, l)
		b, _ := json.Marshal(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"step":  map[string]any{"type": "integer", "description": t.stepDesc},
				"level": map[string]any{"type": "number", "description": t.levelDesc},
				"name":  map[string]any{"type": "string", "description": t.nameDesc},
				"area":  map[string]any{"type": "string", "description": t.areaDesc},
			},
		})
		return string(b)
	}
	return tools.InternalTool{
		Name: ToolVolume, Description: describe(lang), Schema: schema(lang), DescribeIn: describe, SchemaIn: schema,
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			var a struct {
				Step  *int     `json:"step"`
				Level *float64 `json:"level"`
				Name  string   `json:"name"`
				Area  string   `json:"area"`
			}
			if err := json.Unmarshal(inv.Args, &a); err != nil {
				return "", fmt.Errorf("the arguments of %s are no JSON object with a whole number step or a number level: %.200q", ToolVolume, string(inv.Args))
			}
			switch {
			case a.Step != nil && a.Level != nil:
				return "", fmt.Errorf("the arguments of %s have both step and level, give one: %.200q", ToolVolume, string(inv.Args))
			case a.Step == nil && a.Level == nil:
				return "", fmt.Errorf("the arguments of %s have neither step nor level, give one: %.200q", ToolVolume, string(inv.Args))
			case a.Level != nil && (*a.Level < 0 || *a.Level > 100):
				return "", fmt.Errorf("level of %s is outside 0 to 100: %.200q", ToolVolume, string(inv.Args))
			}
			res, err := d.Volume(ctx, VolumeRequest{Step: a.Step, Level: a.Level, Name: a.Name, Area: a.Area, TurnArea: inv.Area,
				TurnDevice: inv.DeviceID})
			if err != nil {
				return "", fmt.Errorf("%s: %w", ToolVolume, err)
			}
			return VolumeAnswer(i18n.In(ctx, lang), res), nil
		},
	}
}

// VolumeAnswer is the tool's text for a result.
func VolumeAnswer(lang i18n.Lang, res VolumeResult) string {
	t := i18n.Pick(volumeCatalog, lang)
	switch {
	case res.Unknown != "":
		return fmt.Sprintf(t.unknown, res.Unknown, strings.Join(res.Areas, ", "))
	case res.UnknownName != "":
		return fmt.Sprintf(t.unknownName, res.UnknownName)
	case len(res.Ambiguous) > 0:
		return fmt.Sprintf(t.ambiguous, res.Asked, list(res.Ambiguous))
	case res.NoVolume != nil:
		return fmt.Sprintf(t.noVolume, where(*res.NoVolume))
	case len(res.Several) > 0:
		return fmt.Sprintf(t.several, list(res.Several))
	case len(res.Players) == 0:
		return t.nonePlays
	}
	out := make([]string, len(res.Players))
	for i, pv := range res.Players {
		out[i] = fmt.Sprintf("%s %.0f %%", where(pv.Player), pv.Level*100)
	}
	if res.Lowered {
		return fmt.Sprintf(t.later, strings.Join(out, ", "))
	}
	if res.NoMusic {
		return fmt.Sprintf(t.own, strings.Join(out, ", "))
	}
	return fmt.Sprintf(t.now, strings.Join(out, ", "))
}
