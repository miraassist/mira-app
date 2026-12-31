package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/miraassist/mira-app/internal/channels/haconv"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/ui"
	"github.com/miraassist/mira-app/internal/websearch"
)

// An own SearXNG server as the first source of the web search
// (docs/spec/web-search.md, An own SearXNG server).

// webSearch is Mira's own web search. The switch is the integration's and
// holds at once; the address holds from the start.
func (a *app) webSearch() *websearch.Search {
	addr, err := websearch.SearXNGAddress(a.cfg.SearXNG.URL)
	if err != nil {
		a.log.Warn("web search: searxng.url in mira.yaml cannot be used, searching without SearXNG",
			"url", shownSearXNG(a.cfg.SearXNG.URL), "error", err)
	}
	return websearch.New(websearch.Options{Lang: a.lang, Logger: a.log, SearXNG: addr,
		Enabled: func() bool { return a.liveConfig().WebSearch.Enabled }})
}

// shownSearXNG is an address of mira.yaml as the page and the log may show
// it: one that holds a login is left out.
func shownSearXNG(raw string) string {
	if _, err := websearch.SearXNGAddress(raw); errors.Is(err, websearch.ErrLogin) {
		return ""
	}
	return strings.TrimSpace(raw)
}

type searxngTexts struct {
	noAddress, login, unreachable, noJSON, limited, other, noHits, engines, notSaved, problem string
}

var searxngText = map[i18n.Lang]searxngTexts{
	i18n.DE: {
		noAddress:   "Das ist keine Adresse. Sie beginnt mit http:// oder https://.",
		login:       "Eine Adresse mit Benutzername oder Passwort geht hier nicht.",
		unreachable: "Unter %s antwortet nichts (%v).",
		noJSON:      "SearXNG gibt seine Treffer nicht an Programme heraus. Trag in seiner settings.yml unter search → formats zusätzlich json ein und starte SearXNG neu.",
		limited:     "SearXNG bremst Mira aus. Schalte in seiner settings.yml unter server den limiter aus.",
		other:       "Unter %s antwortet kein SearXNG (HTTP %d).",
		noHits:      "SearXNG hat nichts gefunden.",
		engines:     "Diese Suchmaschinen antworten ihm nicht: %s.",
		notSaved:    "Die Adresse ist nicht gespeichert.",
		problem:     "Die Adresse unter searxng in der mira.yaml ist nicht brauchbar, Mira sucht deshalb ohne SearXNG. %s Trag sie auf Miras Seite unter Einrichtung → Verbindungen → Websuche neu ein.",
	},
	i18n.EN: {
		noAddress:   "That is not an address. It starts with http:// or https://.",
		login:       "An address with a user name or password does not work here.",
		unreachable: "Nothing answers at %s (%v).",
		noJSON:      "SearXNG does not give its hits to programs. In its settings.yml, add json under search → formats and restart SearXNG.",
		limited:     "SearXNG is slowing Mira down. In its settings.yml, switch off the limiter under server.",
		other:       "What answers at %s is not SearXNG (HTTP %d).",
		noHits:      "SearXNG found nothing.",
		engines:     "These search engines do not answer it: %s.",
		notSaved:    "The address is not saved.",
		problem:     "The address under searxng in mira.yaml cannot be used, so Mira searches without SearXNG. %s Enter it again on Mira's page under Setup → Connections → Web search.",
	},
	i18n.IT: {
		noAddress:   "Questo non è un indirizzo. Inizia con http:// o https://.",
		login:       "Un indirizzo con nome utente o password qui non funziona.",
		unreachable: "All'indirizzo %s non risponde nulla (%v).",
		noJSON:      "SearXNG non fornisce i suoi risultati ai programmi. Nel suo settings.yml aggiungi json sotto search → formats e riavvia SearXNG.",
		limited:     "SearXNG sta limitando Mira. Nel suo settings.yml disattiva il limiter sotto server.",
		other:       "All'indirizzo %s non risponde SearXNG (HTTP %d).",
		noHits:      "SearXNG non ha trovato nulla.",
		engines:     "Questi motori di ricerca non gli rispondono: %s.",
		notSaved:    "L'indirizzo non è stato salvato.",
		problem:     "L'indirizzo sotto searxng in mira.yaml non è utilizzabile, quindi Mira cerca senza SearXNG. %s Inseriscilo di nuovo nella pagina di Mira, in Configurazione → Connessioni → Ricerca web.",
	},
}

// why says in plain words what is wrong with an address or what its try
// found.
func (t searxngTexts) why(addr string, err error) string {
	var se *websearch.SearXNGError
	switch {
	case errors.Is(err, websearch.ErrLogin):
		return t.login
	case errors.Is(err, websearch.ErrNoAddress):
		return t.noAddress
	case !errors.As(err, &se):
		return fmt.Sprintf(t.unreachable, addr, err)
	case se.Status == http.StatusForbidden:
		return t.noJSON
	case se.Status == http.StatusTooManyRequests:
		return t.limited
	case se.Status != 0:
		return fmt.Sprintf(t.other, addr, se.Status)
	case se.Body != "":
		return fmt.Sprintf(t.other, addr, http.StatusOK)
	case len(se.Engines) > 0:
		return t.noHits + " " + fmt.Sprintf(t.engines, strings.Join(se.Engines, ", "))
	}
	return t.noHits
}

// searxngProblem names an address in mira.yaml that cannot be used.
func (a *app) searxngProblem() (haconv.Problem, bool) {
	_, err := websearch.SearXNGAddress(a.cfg.SearXNG.URL)
	if err == nil {
		return haconv.Problem{}, false
	}
	t := i18n.Pick(searxngText, a.haLang())
	return haconv.Problem{Source: "web_search", Name: "SearXNG", Text: fmt.Sprintf(t.problem, t.why("", err))}, true
}

// SaveSearXNG writes the address of an own SearXNG server into mira.yaml
// once a search there brought a hit, or takes it away; it holds after a
// restart.
func (e *editor) SaveSearXNG(ctx context.Context, s ui.SearXNGEdit) error {
	if s.Remove {
		return e.change(nil, func(top *yaml.Node) error {
			config.MapDelete(top, "searxng")
			return nil
		})
	}
	t := i18n.PickIn(ctx, searxngText, e.a.lang)
	addr, err := websearch.SearXNGAddress(s.URL)
	if err == nil && addr == "" {
		err = websearch.ErrNoAddress
	}
	if err == nil {
		err = websearch.TrySearXNG(ctx, addr, i18n.In(ctx, e.a.lang))
	}
	if err != nil {
		e.a.log.Warn("the address of SearXNG entered on the page does not work; not saved", "address", shownSearXNG(s.URL), "error", err)
		return errors.New(t.why(addr, err) + " " + t.notSaved)
	}
	return e.change(nil, func(top *yaml.Node) error {
		config.MapSet(config.MapChild(top, "searxng"), "url", config.Scalar(addr))
		return nil
	})
}
