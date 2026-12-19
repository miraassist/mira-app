package main

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/miraassist/mira-app/internal/ha/structure"
	"github.com/miraassist/mira-app/internal/massapi"
)

// maReader is what HC-13 asks Music Assistant's interface: the service's
// client (internal/massapi) and the library's first items.
type maReader interface {
	Library(ctx context.Context, server string) (shows []massapi.Podcast, books []maBook, err error)
	Episodes(ctx context.Context, server, show, part string, limit int) (massapi.Podcast, []massapi.Episode, error)
	Chapters(ctx context.Context, server, uri string) ([]massapi.Chapter, error)
}

// maBook is an audiobook of the library.
type maBook struct {
	Name string `json:"name"`
	URI  string `json:"uri"`
}

// maClient is the service's client with the library's first show and
// audiobooks, read in one connection.
type maClient struct{ *massapi.Client }

func (c maClient) Library(ctx context.Context, server string) (shows []massapi.Podcast, books []maBook, err error) {
	err = c.Do(ctx, server, func(ctx context.Context, s *massapi.Session) error {
		if err := s.Call(ctx, "music/podcasts/library_items", map[string]any{"limit": 1}, &shows); err != nil {
			return err
		}
		return s.Call(ctx, "music/audiobooks/library_items", map[string]any{"limit": maBooks}, &books)
	})
	return shows, books, err
}

// maBooks is how many audiobooks of the library HC-13 looks through for one
// with chapters.
const maBooks = 25

// maServer is the address of Music Assistant's interface from the first
// device of a Music Assistant player (decision 69): its configuration_url is
// "{server_url}/#/settings/editplayer/{id}" (the integration's entity.py).
// Any such device counts, exposed or not: the check needs the server only.
func maServer(snap structure.Snapshot) (string, bool) {
	ids := make([]string, 0, len(snap.Devices))
	for id, d := range snap.Devices {
		if strings.Contains(d.ConfigurationURL, "/#/settings/editplayer/") {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, id := range ids {
		if u, ok := massapi.ServerURL(snap.Devices[id].ConfigurationURL); ok {
			return u, true
		}
	}
	return "", false
}

// checkMusicAssistant: HC-13. Music Assistant's interface answers the
// service's client as part 12 of docs/spec/music-players.md relies on: the
// newest episode of the library's first show, that episode found again by
// its title, and the chapters of the first audiobook that has some. Only
// reads; nothing plays.
func checkMusicAssistant(ctx context.Context, snap structure.Snapshot, c maReader, haveToken bool) check {
	r := check{id: "HC-13", what: "Music Assistant's interface: a podcast's episode, an audiobook's chapters"}
	if !haveToken {
		r.ok, r.skipped, r.detail = true, true, "no MA_TOKEN in testenv/.env"
		return r
	}
	server, ok := maServer(snap)
	if !ok {
		r.ok, r.skipped, r.detail = true, true, "no Music Assistant player whose device names its server"
		return r
	}
	shows, books, err := c.Library(ctx, server)
	if err != nil {
		r.detail = fmt.Sprintf("%s: %v", server, err)
		return r
	}
	var found []string
	if len(shows) == 0 {
		found = append(found, "no podcast in the library")
	} else {
		show := shows[0].Name
		_, newest, err := c.Episodes(ctx, server, show, massapi.Newest, 5)
		switch {
		case err != nil:
			r.detail = fmt.Sprintf("newest episode of %q: %v", show, err)
			return r
		case len(newest) != 1 || !strings.Contains(newest[0].URI, "://podcast_episode/"):
			r.detail = fmt.Sprintf("newest episode of %q: %d episodes, %+v", show, len(newest), newest)
			return r
		}
		_, again, err := c.Episodes(ctx, server, show, newest[0].Name, 5)
		if err != nil || !slices.ContainsFunc(again, func(e massapi.Episode) bool { return e.URI == newest[0].URI }) {
			r.detail = fmt.Sprintf("searching %q for %q did not find it again: %v %+v", show, newest[0].Name, err, again)
			return r
		}
		found = append(found, fmt.Sprintf("%q: newest episode %q found again by its title", show, newest[0].Name))
	}
	chapters := ""
	for _, b := range books {
		ch, err := c.Chapters(ctx, server, b.URI)
		if err != nil {
			r.detail = fmt.Sprintf("chapters of %q: %v", b.Name, err)
			return r
		}
		if len(ch) > 0 {
			if ch[0].End <= ch[0].Start {
				r.detail = fmt.Sprintf("chapters of %q: the first has no length: %+v", b.Name, ch[0])
				return r
			}
			chapters = fmt.Sprintf("%q: %d chapters", b.Name, len(ch))
			break
		}
	}
	if chapters == "" {
		chapters = fmt.Sprintf("no audiobook with chapters among the library's first %d", maBooks)
	}
	r.ok, r.detail = true, strings.Join(append(found, chapters), "; ")
	return r
}
