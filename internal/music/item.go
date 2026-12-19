package music

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
)

// Item is what music_play, music_queue and music_more play, by its name
// (docs/spec/music-players.md, decisions 63 and 65): Media is the name or a
// URI; Type, Artist and Album narrow a name and are "" when not given. Music
// Assistant's music_assistant.play_media finds the item itself.
type Item struct {
	Media, Type, Artist, Album string
}

// MediaTypes are Music Assistant's types of an item (its action
// music_assistant.play_media).
var MediaTypes = []string{"artist", "album", "track", "playlist", "radio", "audiobook", "podcast"}

type itemTexts struct {
	mediaDesc, typeDesc, artistDesc, albumDesc string
}

var itemCatalog = map[i18n.Lang]itemTexts{
	i18n.DE: {
		mediaDesc:  "Was, mit seinem Namen, wie der Nutzer es sagt („SWR3“, „Queen II“, „Bohemian Rhapsody“), oder eine URL. Music Assistant findet es selbst; vorher wird nichts gesucht.",
		typeDesc:   "Die Art, nur wenn der Nutzer sie sagt oder sie klar ist (ein Radiosender ist radio). Ein Podcast ist immer podcast, ein Hörbuch immer audiobook; media ist dann der Name der Sendung oder des Hörbuchs ohne Folge oder Gast („Lanz und Precht“): Music Assistant findet eine Folge nicht über ihren Namen. Sonst weglassen: Music Assistant erkennt sie selbst.",
		artistDesc: "Der Künstler, nur wenn der Nutzer ihn nennt („Bohemian Rhapsody von Queen“).",
		albumDesc:  "Das Album, nur wenn der Nutzer es nennt.",
	},
	i18n.EN: {
		mediaDesc:  "What, by its name as the user says it (\"SWR3\", \"Queen II\", \"Bohemian Rhapsody\"), or a URL. Music Assistant finds it itself; nothing is searched first.",
		typeDesc:   "The kind, only when the user says it or it is plain (a radio station is radio). A podcast is always podcast, an audiobook always audiobook; media is then the name of the show or the audiobook without episode or guest (\"Lanz und Precht\"): Music Assistant does not find an episode by its name. Otherwise leave it out: Music Assistant tells it itself.",
		artistDesc: "The artist, only when the user names one (\"Bohemian Rhapsody by Queen\").",
		albumDesc:  "The album, only when the user names one.",
	},
	i18n.IT: {
		mediaDesc:  "Cosa, con il suo nome come lo dice l'utente (\"SWR3\", \"Queen II\", \"Bohemian Rhapsody\"), oppure un URL. Music Assistant lo trova da solo; prima non si cerca nulla.",
		typeDesc:   "Il tipo, solo quando l'utente lo dice o è evidente (una stazione radio è radio). Un podcast è sempre podcast, un audiolibro sempre audiobook; media è allora il nome del programma o dell'audiolibro senza episodio né ospite (\"Lanz und Precht\"): Music Assistant non trova un episodio dal suo nome. Altrimenti tralascialo: Music Assistant lo riconosce da solo.",
		artistDesc: "L'artista, solo quando l'utente ne nomina uno (\"Bohemian Rhapsody dei Queen\").",
		albumDesc:  "L'album, solo quando l'utente ne nomina uno.",
	},
}

// itemProperties are the schema's properties of an item.
func itemProperties(l i18n.Lang) map[string]any {
	t := i18n.Pick(itemCatalog, l)
	return map[string]any{
		"media":      map[string]any{"type": "string", "description": t.mediaDesc},
		"media_type": map[string]any{"type": "string", "enum": MediaTypes, "description": t.typeDesc},
		"artist":     map[string]any{"type": "string", "description": t.artistDesc},
		"album":      map[string]any{"type": "string", "description": t.albumDesc},
	}
}

// parseItem reads an item from a tool's arguments. need says whether media
// must be there; an error names the tool and the arguments.
func parseItem(tool string, args json.RawMessage, need bool) (Item, error) {
	var a struct {
		Media  string `json:"media"`
		Type   string `json:"media_type"`
		Artist string `json:"artist"`
		Album  string `json:"album"`
	}
	if len(strings.TrimSpace(string(args))) > 0 {
		if err := json.Unmarshal(args, &a); err != nil {
			return Item{}, fmt.Errorf("the arguments of %s are no JSON object: %.200q", tool, string(args))
		}
	}
	it := Item{Media: strings.TrimSpace(a.Media), Type: strings.ToLower(strings.TrimSpace(a.Type)),
		Artist: strings.TrimSpace(a.Artist), Album: strings.TrimSpace(a.Album)}
	if need && it.Media == "" {
		return Item{}, fmt.Errorf("the arguments of %s have no media: %.200q", tool, string(args))
	}
	if it.Type != "" && !slices.Contains(MediaTypes, it.Type) {
		return Item{}, fmt.Errorf("media_type of %s is %q, not one of %s", tool, it.Type, strings.Join(MediaTypes, ", "))
	}
	return it, nil
}
