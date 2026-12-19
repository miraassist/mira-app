package music_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/massapi"
	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/music-players.md, part 12: a part of an item (a podcast's
// episode, an audiobook's chapter) through Music Assistant's interface.

// fakeParts is Music Assistant's interface as rows A2 to A6 and C1 saw it.
type fakeParts struct {
	show     massapi.Podcast
	episodes []massapi.Episode
	chapters []massapi.Chapter
	err      error
	calls    []string // "server what"
}

func (f *fakeParts) Episodes(_ context.Context, server, show, part string, limit int) (massapi.Podcast, []massapi.Episode, error) {
	f.calls = append(f.calls, server+" episodes "+show+" / "+part)
	return f.show, f.episodes, f.err
}

func (f *fakeParts) Chapters(_ context.Context, server, uri string) ([]massapi.Chapter, error) {
	f.calls = append(f.calls, server+" chapters "+uri)
	return f.chapters, f.err
}

var (
	lanzShow = massapi.Podcast{ItemID: "2", Provider: "library", Name: "Lanz + Precht", URI: "library://podcast/2"}
	ep276    = massapi.Episode{Name: "2026-12-18 - #276 (Wintergespräch mit Harald Lesch)", URI: "deezer--x://podcast_episode/980301982"}
	// The chapters of a book: 0–20, 20–227, 227–477, 477–600.
	fourChapters = []massapi.Chapter{{Position: 0, Name: "Chapter 1", End: 20.178}, {Position: 1, Name: "Chapter 2", Start: 20.178, End: 227.277},
		{Position: 2, Name: "Chapter 3", Start: 227.277, End: 477.913}, {Position: 3, Name: "Chapter 4", Start: 477.913, End: 600}}
)

const maServer = "ws://ma.local:8095/ws"

// partOptions are the options of the living room with Music Assistant's
// interface; every player's device names the server, but the Onkyo's.
func partOptions(ha *fakeHA, parts *fakeParts, logs *bytes.Buffer) music.Options {
	o := options(ha, livingRoom(), logs)
	o.Device = func(id string) (music.Device, bool) {
		if id == "ma-onkyo" {
			return music.Device{Name: "Onkyo"}, true
		}
		return music.Device{Name: id, ConfigurationURL: "http://ma.local:8095/#/settings/editplayer/" + id}, true
	}
	if parts != nil {
		o.Parts = parts
	}
	return o
}

func runPart(t *testing.T, tl tools.InternalTool, args map[string]any) (string, error) {
	t.Helper()
	b, _ := json.Marshal(args)
	return tl.Run(context.Background(), tools.Invocation{Name: tl.Name, Args: b})
}

// MU-84 part is offered only with Music Assistant's token
func TestMU84_PartIsOfferedOnlyWithMusicAssistantsToken(t *testing.T) {
	var logs bytes.Buffer
	without := partOptions(&fakeHA{}, nil, &logs)
	with := partOptions(&fakeHA{}, &fakeParts{}, &logs)
	for _, l := range []i18n.Lang{i18n.DE, i18n.EN, i18n.IT} {
		for _, tl := range []func(music.Options) tools.InternalTool{music.PlayTool, music.SeekTool} {
			if s := tl(without).SchemaIn(l); strings.Contains(s, `"part"`) {
				t.Errorf("%s without the token: %s", l, s)
			}
			if s := tl(with).SchemaIn(l); !strings.Contains(s, `"part"`) {
				t.Errorf("%s with the token: %s", l, s)
			}
		}
		if d := music.SeekTool(without).DescribeIn(l); strings.Contains(d, "part") {
			t.Errorf("%s seek without the token: %s", l, d)
		}
	}
}

// MU-85 A podcast's episode by its number
func TestMU85_APodcastsEpisodeByItsNumber(t *testing.T) {
	var logs bytes.Buffer
	ha := &fakeHA{}
	parts := &fakeParts{show: lanzShow, episodes: []massapi.Episode{ep276}}
	out, err := runPart(t, music.PlayTool(partOptions(ha, parts, &logs)), map[string]any{"media": "Lanz und Precht",
		"media_type": "podcast", "part": "276", "player": "Show Bad"})
	if err != nil || !slices.Equal(ha.plays, []string{"media_player.show_bad <- deezer--x://podcast_episode/980301982"}) {
		t.Fatalf("%q %v %v", out, err, ha.plays)
	}
	if !slices.Equal(parts.calls, []string{maServer + " episodes Lanz und Precht / 276"}) ||
		!strings.Contains(out, "läuft jetzt die Folge „2026-12-18 - #276 (Wintergespräch mit Harald Lesch)“") {
		t.Errorf("%q %v", out, parts.calls)
	}
}

// MU-86 Several episodes, none, the newest
func TestMU86_SeveralEpisodesNoneTheNewest(t *testing.T) {
	var logs bytes.Buffer
	ha := &fakeHA{}
	parts := &fakeParts{show: lanzShow, episodes: []massapi.Episode{ep276,
		{Name: "2026-01-02 - AUSGABE 226 (Wintergespräch mit Florence Gaub)"}, {Name: "2025-12-26 - AUSGABE 225 (Wintergespräch mit Leon Windscheid)"}}}
	tl := music.PlayTool(partOptions(ha, parts, &logs))
	args := map[string]any{"media": "Lanz und Precht", "media_type": "podcast", "part": "Wintergespräch", "player": "Show Bad"}
	out, err := runPart(t, tl, args)
	if err != nil || len(ha.plays) != 0 || !strings.Contains(out, "mehrere Folgen") || !strings.Contains(out, "AUSGABE 226") {
		t.Errorf("several: %q %v %v", out, err, ha.plays)
	}
	parts.episodes = nil
	if out, _ := runPart(t, tl, args); len(ha.plays) != 0 || !strings.Contains(out, "Im Podcast „Lanz + Precht“ gibt es keine Folge zu „Wintergespräch“") {
		t.Errorf("none: %q", out)
	}
	parts.show = massapi.Podcast{}
	if out, _ := runPart(t, tl, args); len(ha.plays) != 0 || !strings.Contains(out, "keinen Podcast „Lanz und Precht“") {
		t.Errorf("no show: %q", out)
	}
	parts.show, parts.episodes = lanzShow, []massapi.Episode{ep276}
	args["part"] = "newest"
	if _, err := runPart(t, tl, args); err != nil || !strings.HasSuffix(parts.calls[len(parts.calls)-1], "/ newest") || len(ha.plays) != 1 {
		t.Errorf("newest: %v %v %v", err, parts.calls, ha.plays)
	}
}

// MU-87 An audiobook's chapter at the start
func TestMU87_AnAudiobooksChapterAtTheStart(t *testing.T) {
	var logs bytes.Buffer
	ha := &fakeHA{contents: map[string]string{"media_player.show_bad": "library://audiobook/12"}}
	parts := &fakeParts{chapters: fourChapters}
	tl := music.PlayTool(partOptions(ha, parts, &logs))
	out, err := runPart(t, tl, map[string]any{"media": "Blutmond", "media_type": "audiobook", "part": "3", "player": "Show Bad"})
	if err != nil || len(ha.plays) != 1 || !slices.Equal(ha.seeks, []string{"media_player.show_bad -> 227"}) ||
		!strings.Contains(out, "läuft jetzt Kapitel 3 von 4") {
		t.Fatalf("%q %v %v %v", out, err, ha.plays, ha.seeks)
	}
	// The play comes before the jump.
	if i, j := slices.Index(ha.events, "play"), len(ha.events); i < 0 || j == 0 {
		t.Errorf("events %v", ha.events)
	}
	if parts.calls[0] != maServer+" chapters library://audiobook/12" {
		t.Errorf("calls %v", parts.calls)
	}
	// A chapter beyond the last: the book plays where it stood.
	ha.seeks = nil
	out, err = runPart(t, tl, map[string]any{"media": "Blutmond", "media_type": "audiobook", "part": "9", "player": "Show Bad"})
	if err != nil || len(ha.seeks) != 0 || !strings.Contains(out, "ein Kapitel 9 gibt es nicht; es hat 4 Kapitel") {
		t.Errorf("beyond: %q %v %v", out, err, ha.seeks)
	}
	parts.chapters = nil
	if out, _ := runPart(t, tl, map[string]any{"media": "Das Fohlen", "media_type": "audiobook", "part": "1", "player": "Show Bad"}); len(ha.seeks) != 0 ||
		!strings.Contains(out, "es hat keine Kapitel") {
		t.Errorf("none: %q", out)
	}
}

// bookPlays is the Show Bad playing an audiobook at 100 s, in chapter 2.
func bookPlays() *fakeHA {
	return &fakeHA{states: map[string]string{"media_player.show_bad": "playing"},
		contents: map[string]string{"media_player.show_bad": "library://audiobook/12"},
		places:   map[string]music.State{"media_player.show_bad": {Position: 100, PositionKnown: true, PositionAt: testNow, Duration: 600}}}
}

// MU-88 The next, previous, current or a numbered chapter
func TestMU88_TheNextPreviousCurrentOrANumberedChapter(t *testing.T) {
	for part, want := range map[string]string{"next": "227", "previous": "0", "restart": "20", "4": "477", "Next": "227"} {
		var logs bytes.Buffer
		ha := bookPlays()
		out, err := runPart(t, music.SeekTool(partOptions(ha, &fakeParts{chapters: fourChapters}, &logs)), map[string]any{"part": part})
		if err != nil || !slices.Equal(ha.seeks, []string{"media_player.show_bad -> " + want}) || !strings.Contains(out, "läuft jetzt Kapitel") {
			t.Errorf("%s: %q %v %v", part, out, err, ha.seeks)
		}
	}
	var logs bytes.Buffer
	ha := bookPlays()
	ha.places["media_player.show_bad"] = music.State{Position: 500, PositionKnown: true, PositionAt: testNow}
	tl := music.SeekTool(partOptions(ha, &fakeParts{chapters: fourChapters}, &logs))
	if out, _ := runPart(t, tl, map[string]any{"part": "next"}); len(ha.seeks) != 0 || !strings.Contains(out, "schon das letzte Kapitel (4 von 4)") {
		t.Errorf("last: %q", out)
	}
	if out, _ := runPart(t, tl, map[string]any{"part": "7"}); len(ha.seeks) != 0 || !strings.Contains(out, "hat nur 4 Kapitel") {
		t.Errorf("beyond: %q", out)
	}
	if _, err := runPart(t, tl, map[string]any{"part": "weiter"}); err == nil || !strings.Contains(err.Error(), `part of music_seek is "weiter"`) {
		t.Errorf("unknown part: %v", err)
	}
	if _, err := runPart(t, tl, map[string]any{"part": "next", "seconds": 30}); err == nil || !strings.Contains(err.Error(), "give one") {
		t.Errorf("both: %v", err)
	}
}

// MU-89 Not an audiobook, or no chapters
func TestMU89_NotAnAudiobookOrNoChapters(t *testing.T) {
	var logs bytes.Buffer
	ha := bookPlays()
	ha.contents["media_player.show_bad"] = "library://track/1"
	parts := &fakeParts{chapters: fourChapters}
	if out, _ := runPart(t, music.SeekTool(partOptions(ha, parts, &logs)), map[string]any{"part": "next"}); len(ha.seeks) != 0 ||
		len(parts.calls) != 0 || !strings.Contains(out, "läuft kein Hörbuch") {
		t.Errorf("song: %q %v", out, parts.calls)
	}
	ha = bookPlays()
	if out, _ := runPart(t, music.SeekTool(partOptions(ha, &fakeParts{}, &logs)), map[string]any{"part": "next"}); len(ha.seeks) != 0 ||
		!strings.Contains(out, "hat keine Kapitel") {
		t.Errorf("no chapters: %q", out)
	}
	ha = bookPlays()
	if out, _ := runPart(t, music.SeekTool(partOptions(ha, &fakeParts{err: errors.New("connection refused")}, &logs)), map[string]any{"part": "next"}); len(ha.seeks) != 0 ||
		!strings.Contains(out, "lassen sich gerade nicht lesen") || !strings.Contains(logs.String(), "connection refused") {
		t.Errorf("unreadable: %q\n%s", out, logs.String())
	}
}

// MU-90 The interface fails: as today
func TestMU90_TheInterfaceFailsAsToday(t *testing.T) {
	asToday := func(t *testing.T, o music.Options, player string, ha *fakeHA, logs *bytes.Buffer, logLine string) {
		t.Helper()
		out, err := runPart(t, music.PlayTool(o), map[string]any{"media": "Lanz und Precht", "media_type": "podcast", "part": "276", "player": player})
		if err != nil || len(ha.plays) != 1 || !strings.HasSuffix(ha.plays[0], "<- Lanz und Precht podcast") ||
			!strings.HasPrefix(out, "Ergebnis: Es läuft jetzt auf") || !strings.Contains(logs.String(), logLine) {
			t.Errorf("%q %v %v\n%s", out, err, ha.plays, logs.String())
		}
	}
	var logs bytes.Buffer
	ha := &fakeHA{}
	asToday(t, partOptions(ha, &fakeParts{err: errors.New("Music Assistant at ws://ma.local:8095/ws refused the token: Authentication failed")}, &logs),
		"Show Bad", ha, &logs, "Music Assistant's interface failed; the show plays by its name")
	logs.Reset()
	ha = &fakeHA{}
	asToday(t, partOptions(ha, &fakeParts{show: lanzShow, episodes: []massapi.Episode{ep276}}, &logs), "Onkyo", ha, &logs,
		"the player's device names no Music Assistant address")
	// An audiobook whose chapters cannot be read plays as without part.
	logs.Reset()
	ha = &fakeHA{contents: map[string]string{"media_player.show_bad": "library://audiobook/12"}}
	out, err := runPart(t, music.PlayTool(partOptions(ha, &fakeParts{err: errors.New("connection refused")}, &logs)),
		map[string]any{"media": "Blutmond", "media_type": "audiobook", "part": "3", "player": "Show Bad"})
	if err != nil || len(ha.seeks) != 0 || !strings.HasPrefix(out, "Ergebnis: Es läuft jetzt auf") ||
		!strings.Contains(logs.String(), "the audiobook plays without the chapter") {
		t.Errorf("book: %q %v\n%s", out, err, logs.String())
	}
}

// MU-94 The model is told
func TestMU94_TheModelIsTold(t *testing.T) {
	var logs bytes.Buffer
	o := partOptions(&fakeHA{}, &fakeParts{}, &logs)
	for _, c := range []struct {
		lang                              i18n.Lang
		episode, chapter, newest, seekCue string
	}{
		{i18n.DE, "die Folge mit ihrer Nummer", "das Kapitel mit seiner Nummer", "newest", "Nächstes Kapitel"},
		{i18n.EN, "the episode by its number", "the chapter by its number", "newest", "Next chapter"},
		{i18n.IT, "l'episodio con il suo numero", "il capitolo con il suo numero", "newest", "Capitolo successivo"},
	} {
		play := music.PlayTool(o).SchemaIn(c.lang)
		if !strings.Contains(play, c.episode) || !strings.Contains(play, c.chapter) || !strings.Contains(play, c.newest) {
			t.Errorf("%s play: %s", c.lang, play)
		}
		seek := music.SeekTool(o)
		if s := seek.SchemaIn(c.lang); !strings.Contains(s, "next") || !strings.Contains(s, "previous") || !strings.Contains(s, "restart") ||
			!strings.Contains(seek.DescribeIn(c.lang), c.seekCue) {
			t.Errorf("%s seek: %s\n%s", c.lang, s, seek.DescribeIn(c.lang))
		}
	}
}
