package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/massapi"
)

// maFake is Music Assistant's interface as the house's answered it on
// 2026-12-19 (docs/spec/music-players.md, rows A2 to A6 and C1).
type maFake struct {
	shows    []massapi.Podcast
	books    []maBook
	newest   []massapi.Episode
	byTitle  []massapi.Episode
	chapters map[string][]massapi.Chapter
	err      error
	servers  []string
}

func (f *maFake) Library(_ context.Context, server string) ([]massapi.Podcast, []maBook, error) {
	f.servers = append(f.servers, server)
	return f.shows, f.books, f.err
}

func (f *maFake) Episodes(_ context.Context, _, _, part string, _ int) (massapi.Podcast, []massapi.Episode, error) {
	if part == massapi.Newest {
		return massapi.Podcast{Name: "Show"}, f.newest, nil
	}
	return massapi.Podcast{Name: "Show"}, f.byTitle, nil
}

func (f *maFake) Chapters(_ context.Context, _, uri string) ([]massapi.Chapter, error) {
	return f.chapters[uri], nil
}

// maHouse is a snapshot with a device of a Music Assistant player, which
// names its server, and another device.
func maHouse() structure.Snapshot {
	return structure.Snapshot{Devices: map[string]haws.Device{"other": {ID: "other", ConfigurationURL: "http://router.test/"},
		"dev": {ID: "dev", ConfigurationURL: "http://ma.test:8095/#/settings/editplayer/x"}}}
}

// HC-13 Music Assistant's interface answers as the service relies on
func TestHC13_MusicAssistantsInterfaceAnswersAsTheServiceReliesOn(t *testing.T) {
	ep := massapi.Episode{Name: "#276", URI: "x://podcast_episode/1"}
	good := func() *maFake {
		return &maFake{shows: []massapi.Podcast{{Name: "Show"}}, books: []maBook{{Name: "Short", URI: "library://audiobook/1"}, {Name: "Long", URI: "library://audiobook/12"}},
			newest: []massapi.Episode{ep}, byTitle: []massapi.Episode{ep},
			chapters: map[string][]massapi.Chapter{"library://audiobook/12": {{Name: "Chapter 1", End: 20}, {Name: "Chapter 2", Start: 20, End: 30}}}}
	}
	f := good()
	if r := checkMusicAssistant(context.Background(), maHouse(), f, true); !r.ok || r.skipped || !strings.Contains(r.detail, `"Long": 2 chapters`) ||
		f.servers[0] != "ws://ma.test:8095/ws" {
		t.Errorf("good: %v %v", r, f.servers)
	}
	if r := checkMusicAssistant(context.Background(), maHouse(), good(), false); !r.ok || !r.skipped {
		t.Errorf("no token: %v", r)
	}
	if r := checkMusicAssistant(context.Background(), structure.Snapshot{}, good(), true); !r.ok || !r.skipped {
		t.Errorf("no player: %v", r)
	}
	for name, spoil := range map[string]func(*maFake){
		"refused":           func(f *maFake) { f.err = errors.New("Music Assistant at x refused the token") },
		"no episode":        func(f *maFake) { f.newest = nil },
		"not found again":   func(f *maFake) { f.byTitle = nil },
		"chapter no length": func(f *maFake) { f.chapters["library://audiobook/12"][0].End = 0 },
	} {
		f := good()
		spoil(f)
		if r := checkMusicAssistant(context.Background(), maHouse(), f, true); r.ok {
			t.Errorf("%s passed: %v", name, r)
		}
	}
}
