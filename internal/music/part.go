package music

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/massapi"
)

// A part of an item: a podcast's episode or an audiobook's chapter, found
// through Music Assistant's own interface (docs/spec/music-players.md,
// part 12, decisions 69 to 76).

// Parts is what Mira asks Music Assistant's interface for.
type Parts interface {
	// Episodes finds the show by its name and its episodes for part.
	Episodes(ctx context.Context, server, show, part string, limit int) (massapi.Podcast, []massapi.Episode, error)
	// Chapters are the chapters of the audiobook uri.
	Chapters(ctx context.Context, server, uri string) ([]massapi.Chapter, error)
}

// The parts music_seek takes besides a chapter's number (decision 76).
const (
	partNext     = "next"
	partPrevious = "previous"
	partRestart  = "restart"
)

type partTexts struct {
	playDesc, typeDesc, seekDesc, seekPartDesc string
	// music_play
	playingEpisode, noShow, noEpisode, severalEpisodes string
	playingChapter, chapterMissing, noChapterInBook    string
	// music_seek
	notBook, unreadable, noChapters, noSuchChapter, lastChapter, chapterSought string
}

var partCatalog = map[i18n.Lang]partTexts{
	i18n.DE: {
		playDesc: "Ein bestimmter Teil, nur wenn der Nutzer einen will: bei einem Podcast (media_type podcast) die Folge mit ihrer " +
			"Nummer („276“), mit Wörtern aus ihrem Titel („Harald Lesch“) oder newest für die neueste; bei einem Hörbuch " +
			"(media_type audiobook) das Kapitel mit seiner Nummer („12“). media ist dann die Sendung oder das Hörbuch.",
		typeDesc: "Die Art, nur wenn der Nutzer sie sagt oder sie klar ist (ein Radiosender ist radio). Ein Podcast ist immer podcast, " +
			"ein Hörbuch immer audiobook; media ist dann der Name der Sendung oder des Hörbuchs ohne Folge oder Gast („Lanz und Precht“), " +
			"eine bestimmte Folge oder ein Kapitel gibst du als part an. Sonst weglassen: Music Assistant erkennt sie selbst.",
		seekDesc: " Bei einem Hörbuch auch zu einem Kapitel mit part („Nächstes Kapitel“, „Spring zu Kapitel 12“, „Das Kapitel noch mal von vorn“).",
		seekPartDesc: "Ein Kapitel des Hörbuchs, das gerade läuft: seine Nummer („12“), next für das nächste, previous für das vorige, " +
			"restart für den Anfang des jetzigen. Statt seconds oder position.",
		playingEpisode:  "Ergebnis: Auf %s läuft jetzt die Folge „%s“. Sag es kurz auf deine Weise.",
		noShow:          "Ergebnis: nichts gespielt. Music Assistant kennt keinen Podcast „%s“.",
		noEpisode:       "Ergebnis: nichts gespielt. Im Podcast „%s“ gibt es keine Folge zu „%s“.",
		severalEpisodes: "Ergebnis: nichts gespielt. Im Podcast „%s“ passen mehrere Folgen: %s. Frag den Nutzer, welche er hören will, und ruf music_play dann mit ihrer Nummer oder ihrem Titel als part auf.",
		playingChapter:  "Ergebnis: Auf %s läuft jetzt Kapitel %d von %d. Sag es kurz auf deine Weise.",
		chapterMissing:  "Ergebnis: Das Hörbuch läuft auf %s, aber ein Kapitel %s gibt es nicht; es hat %d Kapitel. Es läuft dort weiter, wo es stand. Sag das dem Nutzer kurz.",
		noChapterInBook: "Ergebnis: Das Hörbuch läuft auf %s, aber es hat keine Kapitel. Es läuft dort weiter, wo es stand. Sag das dem Nutzer kurz.",
		notBook:         "Ergebnis: nichts gespult. Auf %s läuft kein Hörbuch; Kapitel gibt es nur bei Hörbüchern.",
		unreadable:      "Ergebnis: nichts gespult. Die Kapitel des Hörbuchs auf %s lassen sich gerade nicht lesen. Sag das dem Nutzer kurz.",
		noChapters:      "Ergebnis: nichts gespult. Das Hörbuch auf %s hat keine Kapitel.",
		noSuchChapter:   "Ergebnis: nichts gespult. Das Hörbuch auf %s hat nur %d Kapitel.",
		lastChapter:     "Ergebnis: nichts gespult. Auf %s läuft schon das letzte Kapitel (%d von %d).",
		chapterSought:   "Ergebnis: Auf %s läuft jetzt Kapitel %d von %d.",
	},
	i18n.EN: {
		playDesc: "A particular part, only when the user wants one: for a podcast (media_type podcast) the episode by its number " +
			"(\"276\"), by words of its title (\"Harald Lesch\") or newest for the newest; for an audiobook (media_type audiobook) " +
			"the chapter by its number (\"12\"). media is then the show or the audiobook.",
		typeDesc: "The kind, only when the user says it or it is plain (a radio station is radio). A podcast is always podcast, an " +
			"audiobook always audiobook; media is then the name of the show or the audiobook without episode or guest (\"Lanz und " +
			"Precht\"), and a particular episode or chapter goes into part. Otherwise leave it out: Music Assistant tells it itself.",
		seekDesc: " For an audiobook also to a chapter with part (\"Next chapter\", \"Go to chapter 12\", \"This chapter again from the start\").",
		seekPartDesc: "A chapter of the audiobook that plays: its number (\"12\"), next for the next one, previous for the one before, " +
			"restart for the start of the current one. Instead of seconds or position.",
		playingEpisode:  "Result: The episode \"%[2]s\" plays on %[1]s now. Say it briefly in your words.",
		noShow:          "Result: nothing played. Music Assistant knows no podcast \"%s\".",
		noEpisode:       "Result: nothing played. The podcast \"%s\" has no episode for \"%s\".",
		severalEpisodes: "Result: nothing played. Several episodes of the podcast \"%s\" fit: %s. Ask the user which to play, then call music_play with its number or title as part.",
		playingChapter:  "Result: Chapter %[2]d of %[3]d plays on %[1]s now. Say it briefly in your words.",
		chapterMissing:  "Result: The audiobook plays on %s, but there is no chapter %s; it has %d chapters. It goes on where it stood. Tell the user briefly.",
		noChapterInBook: "Result: The audiobook plays on %s, but it has no chapters. It goes on where it stood. Tell the user briefly.",
		notBook:         "Result: nothing wound. No audiobook plays on %s; only audiobooks have chapters.",
		unreadable:      "Result: nothing wound. The chapters of the audiobook on %s cannot be read now. Tell the user briefly.",
		noChapters:      "Result: nothing wound. The audiobook on %s has no chapters.",
		noSuchChapter:   "Result: nothing wound. The audiobook on %s has only %d chapters.",
		lastChapter:     "Result: nothing wound. The last chapter plays on %s already (%d of %d).",
		chapterSought:   "Result: Chapter %[2]d of %[3]d plays on %[1]s now.",
	},
	i18n.IT: {
		playDesc: "Una parte precisa, solo quando l'utente ne vuole una: per un podcast (media_type podcast) l'episodio con il suo " +
			"numero (\"276\"), con parole del titolo (\"Harald Lesch\") o newest per il più recente; per un audiolibro (media_type " +
			"audiobook) il capitolo con il suo numero (\"12\"). media è allora il programma o l'audiolibro.",
		typeDesc: "Il tipo, solo quando l'utente lo dice o è evidente (una stazione radio è radio). Un podcast è sempre podcast, un " +
			"audiolibro sempre audiobook; media è allora il nome del programma o dell'audiolibro senza episodio né ospite (\"Lanz und " +
			"Precht\"), e un episodio o un capitolo preciso va in part. Altrimenti tralascialo: Music Assistant lo riconosce da solo.",
		seekDesc: " Per un audiolibro anche a un capitolo con part (\"Capitolo successivo\", \"Vai al capitolo 12\", \"Questo capitolo di nuovo dall'inizio\").",
		seekPartDesc: "Un capitolo dell'audiolibro in riproduzione: il suo numero (\"12\"), next per il successivo, previous per il " +
			"precedente, restart per l'inizio di quello attuale. Al posto di seconds o position.",
		playingEpisode:  "Risultato: su %s ora c'è l'episodio \"%s\". Dillo in breve a modo tuo.",
		noShow:          "Risultato: nulla riprodotto. Music Assistant non conosce un podcast \"%s\".",
		noEpisode:       "Risultato: nulla riprodotto. Il podcast \"%s\" non ha un episodio per \"%s\".",
		severalEpisodes: "Risultato: nulla riprodotto. Più episodi del podcast \"%s\" corrispondono: %s. Chiedi all'utente quale vuole, poi chiama music_play con il suo numero o titolo come part.",
		playingChapter:  "Risultato: su %s ora c'è il capitolo %d di %d. Dillo in breve a modo tuo.",
		chapterMissing:  "Risultato: l'audiolibro suona su %s, ma il capitolo %s non c'è; ne ha %d. Continua da dove era. Dillo in breve all'utente.",
		noChapterInBook: "Risultato: l'audiolibro suona su %s, ma non ha capitoli. Continua da dove era. Dillo in breve all'utente.",
		notBook:         "Risultato: nessuno spostamento. Su %s non c'è un audiolibro; i capitoli ci sono solo negli audiolibri.",
		unreadable:      "Risultato: nessuno spostamento. Al momento non riesco a leggere i capitoli dell'audiolibro su %s. Dillo in breve all'utente.",
		noChapters:      "Risultato: nessuno spostamento. L'audiolibro su %s non ha capitoli.",
		noSuchChapter:   "Risultato: nessuno spostamento. L'audiolibro su %s ha solo %d capitoli.",
		lastChapter:     "Risultato: nessuno spostamento. Su %s c'è già l'ultimo capitolo (%d di %d).",
		chapterSought:   "Risultato: su %s ora c'è il capitolo %d di %d.",
	},
}

// serverOf is the address of Music Assistant's interface for the player,
// from its device's configuration_url (decision 69).
func serverOf(o Options, p Player) (string, bool) {
	if o.Device == nil || p.Device == "" {
		return "", false
	}
	d, ok := o.Device(p.Device)
	if !ok {
		return "", false
	}
	return massapi.ServerURL(d.ConfigurationURL)
}

// findEpisode is the episode of the show it.Media for part on the target
// (part 12, What changes, 2). answer is the sentence for the model when
// nothing plays (no show, no episode, several); ok false means the
// interface could not be asked, and the show plays by its name as without
// part (decision 74), with a log line.
func findEpisode(ctx context.Context, o Options, t partTexts, log *slog.Logger, target Player, it Item, part string) (ep massapi.Episode, answer string, ok bool) {
	server, found := serverOf(o, target)
	if !found {
		log.Warn("music_play: the player's device names no Music Assistant address; the show plays by its name, without the part",
			"player", target.Entity, "show", it.Media, "part", part)
		return massapi.Episode{}, "", false
	}
	pod, eps, err := o.Parts.Episodes(ctx, server, it.Media, part, 5)
	if err != nil {
		log.Warn("music_play: Music Assistant's interface failed; the show plays by its name, without the part",
			"server", server, "show", it.Media, "part", part, "error", err)
		return massapi.Episode{}, "", false
	}
	switch {
	case pod.Name == "" && pod.URI == "":
		return massapi.Episode{}, fmt.Sprintf(t.noShow, it.Media), false
	case len(eps) == 0:
		return massapi.Episode{}, fmt.Sprintf(t.noEpisode, pod.Name, part), false
	case len(eps) > 1:
		names := make([]string, len(eps))
		for i, e := range eps {
			names[i] = "„" + e.Name + "“"
		}
		return massapi.Episode{}, fmt.Sprintf(t.severalEpisodes, pod.Name, strings.Join(names, ", ")), false
	}
	return eps[0], "", true
}

// chapterNumber is part as a chapter's number, 1 for the first.
func chapterNumber(part string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(part))
	return n, err == nil && n > 0
}

// currentChapter is the index of the chapter that holds the place at
// seconds: the last one that starts at or before it (decision 76).
func currentChapter(chapters []massapi.Chapter, at float64) int {
	cur := 0
	for i, c := range chapters {
		if c.Start <= at+0.5 {
			cur = i
		}
	}
	return cur
}

// chapterStart is where a chapter starts, in whole seconds as music_seek
// winds, rounded down so that its first words are not cut.
func chapterStart(c massapi.Chapter) float64 { return math.Floor(c.Start) }

// chapterAtStart jumps, once the audiobook plays on target, to the chapter
// part (part 12, What changes, 3). The answer is "" when the interface
// cannot be asked: the book then plays as without part, with a log line.
func chapterAtStart(ctx context.Context, o Options, t partTexts, log *slog.Logger, target Player, part string) string {
	server, found := serverOf(o, target)
	if !found {
		log.Warn("music_play: the player's device names no Music Assistant address; the audiobook plays without the chapter",
			"player", target.Entity, "part", part)
		return ""
	}
	states, err := o.States(ctx, []string{target.Entity})
	if err != nil {
		log.Warn("music_play: could not read what plays; the audiobook plays without the chapter", "player", target.Entity, "error", err)
		return ""
	}
	uri := states[target.Entity].Content
	chapters, err := o.Parts.Chapters(ctx, server, uri)
	if err != nil {
		log.Warn("music_play: Music Assistant's interface failed; the audiobook plays without the chapter",
			"server", server, "item", uri, "part", part, "error", err)
		return ""
	}
	if len(chapters) == 0 {
		return fmt.Sprintf(t.noChapterInBook, where(target))
	}
	n, ok := chapterNumber(part)
	if !ok || n > len(chapters) {
		return fmt.Sprintf(t.chapterMissing, where(target), part, len(chapters))
	}
	to := chapterStart(chapters[n-1])
	if err := o.Seek(ctx, target.Entity, to); err != nil {
		log.Warn("music_play: Home Assistant refused the jump to the chapter; the audiobook plays where it stood",
			"player", target.Entity, "chapter", n, "position", to, "error", err)
		return ""
	}
	log.Info("music chapter", "player", target.Entity, "item", uri, "chapter", n, "of", len(chapters), "position", to)
	return fmt.Sprintf(t.playingChapter, where(target), n, len(chapters))
}

// seekChapter winds the audiobook that plays on target to the chapter part:
// a number, next, previous or restart (part 12, What changes, 6; decision
// 76).
func seekChapter(ctx context.Context, o Options, t partTexts, s seekTexts, log *slog.Logger, target Player, st State, part string) (string, error) {
	if !strings.Contains(st.Content, "://audiobook/") {
		return fmt.Sprintf(t.notBook, where(target)), nil
	}
	server, found := serverOf(o, target)
	if !found {
		log.Warn("music_seek: the player's device names no Music Assistant address; no chapter", "player", target.Entity)
		return fmt.Sprintf(t.unreadable, where(target)), nil
	}
	chapters, err := o.Parts.Chapters(ctx, server, st.Content)
	if err != nil {
		log.Warn("music_seek: Music Assistant's interface failed; no chapter", "server", server, "item", st.Content, "error", err)
		return fmt.Sprintf(t.unreadable, where(target)), nil
	}
	if len(chapters) == 0 {
		return fmt.Sprintf(t.noChapters, where(target)), nil
	}
	var to int
	if n, ok := chapterNumber(part); ok {
		if n > len(chapters) {
			return fmt.Sprintf(t.noSuchChapter, where(target), len(chapters)), nil
		}
		to = n - 1
	} else {
		if !st.PositionKnown {
			return fmt.Sprintf(s.noPosition, where(target)), nil
		}
		cur := currentChapter(chapters, current(o, st))
		switch part {
		case partNext:
			if cur == len(chapters)-1 {
				return fmt.Sprintf(t.lastChapter, where(target), cur+1, len(chapters)), nil
			}
			to = cur + 1
		case partPrevious:
			to = max(cur-1, 0)
		default: // partRestart, checked by the caller
			to = cur
		}
	}
	position := chapterStart(chapters[to])
	if err := o.Seek(ctx, target.Entity, position); err != nil {
		log.Warn("music_seek: Home Assistant refused the seek", "player", target.Entity, "position", position, "error", err)
		return "", fmt.Errorf(s.seekFailed, err)
	}
	log.Info("music wound to a chapter", "player", target.Entity, "item", st.Content, "part", part, "chapter", to+1,
		"of", len(chapters), "position", position)
	return fmt.Sprintf(t.chapterSought, where(target), to+1, len(chapters)), nil
}

// validSeekPart says whether part is one music_seek takes.
func validSeekPart(part string) bool {
	if _, ok := chapterNumber(part); ok {
		return true
	}
	switch part {
	case partNext, partPrevious, partRestart:
		return true
	}
	return false
}
