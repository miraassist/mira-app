# Fact of the day (skill `kurioses`) – Spec

Status 2026-11-29: steps 1 to 4 built on the branch `kurioses`, step 5 written (the eval scenarios and the guide), not
yet run on the test HA. Decisions 1 to 9 taken while writing, decision 10 by the maintainer. Scenarios:
[kurioses.feature](kurioses.feature) (KU-01 to KU-14).

## Goal

Once a day Mira has a short, surprising, true fact ("Schon gewusst? Die Straßenbahn Mörchingen gab es nur sieben
Jahre lang."): in the morning briefing as its last sentence, or on request ("Erzähl mir was Kurioses", "Was ist der
Fakt des Tages?", "Noch einer!"). Short and speakable: one or two sentences. **No repeat that one remembers**: not
within a week, a month or a year; after many months it may come again.

## The building blocks it hangs on

- **A skill with a Starlark tool** ([API tools in Starlark](api-tools.md)) without a login, as `boerse`: its `api`
  section under `metadata.mira`, one `GET` per call, `User-Agent: Mira/<version> (<project>)`.
- **A job template** ([Scheduled jobs](scheduled-jobs.md)) for a fact as a message of its own.
- **The briefing's job `morgen`** ([Day overview](day-overview.md), `skills/briefing`) for the fact in the briefing (decision 10).
- Not chosen: [Random pick](random-pick.md). It draws axes for a model that writes the content; here the content
  comes from a source and must not be made up by the model.

## Decisions

### Taken while writing (2026-11-29)

| # | Question | Decision |
|---|---|---|
| 1 | The source | The archive of German Wikipedia's "Schon gewusst?" (`Wikipedia:Hauptseite/Schon_gewusst/Archiv/<YYYY>/<MM>`), read as wikitext over the MediaWiki API. Each entry is one teaser sentence of an article, checked by Wikipedia's editors, with its date. Not chosen: `uselessfacts.jsph.pl` (random, no way to avoid a repeat without state, German texts machine-translated, sources unchecked); collections such as unnuetzes.com or faktastisch.de (no interface, terms of use unclear); Reddit (unchecked, not speakable); the model's own knowledge (it makes facts up and comes back to the same favourites, as seen for the quiz in [Random pick](random-pick.md)) |
| 2 | No repeat without stored state | **The date decides, not a memory.** A Starlark tool stores nothing, and none is needed: the fact of a calendar day is taken from the same day (month and day) of one archive year, and every calendar year uses another archive year (below, Which entry). So within a year no two days share a fact, and the same fact comes back after 17 years at the earliest. Not chosen: a list of facts already told in Mira's database or in the skill's folder (a new building block for a Starlark tool, and a list that grows) |
| 3 | The years used | 2009 to 2025: 17 full years with two entries nearly every day (Checks before building, 1). 2008 has a day without entries in most months (a fall-through to the next year there, which is a year-old fact), earlier years more, and they write the teaser as a question ("… dass X Y ist?"). The list is fixed in `tools.star`; it is not extended, since a new year would shift the rotation |
| 4 | The fact of the day and more | `nummer` 1 is the fact of the day: the same for everyone on that day, in the briefing and on the question "Was ist der Fakt des Tages?". A request without that ("Erzähl mir was Kurioses") starts at `nummer` 2, so whoever heard the briefing does not hear its fact again; "noch einer" in the same conversation takes the next number. At most `nummer` 6 a day |
| 5 | Who cleans the text | Code: the tool turns the wikitext into plain text (links to their shown text, no templates, no soft hyphens, no references). The model only turns that text into speech (decision 6). Deterministic is code |
| 6 | What the model does | It says the fact in at most two short sentences, in its own words, without adding anything that is not in the text; it may start with "Schon gewusst?" or "Wusstest du …" and varies that. On "Woher weißt du das?" it names the Wikipedia article. It does not explain the fact further unless asked, and then only from the article (`web_page` on the article's address) |
| 7 | Sayings ("Kalenderspruch") | Not part of it: there is no free, checked source of sayings, and a model-made saying repeats (decision 1). The skill is facts only |
| 8 | Settings | None. The fact in the briefing comes when the skill is switched on (decision 10); a fact as a message of its own is a scheduled job the user makes on the skill's entry |
| 9 | Which day counts | The calendar day in Mira's time zone, from `time.now()` of the Starlark tool (Checks, 4: Mira's zone is the process's local zone, and so is `time.now()`) |

### By the maintainer (2026-11-29)

| # | Question | Decision |
|---|---|---|
| 10 | How the fact gets into the briefing. The briefing's job ran with the tools of the skill `briefing` only (`internal/conversation/background.go`, `cc.Skill`) and could not call `kurioses__fakt` | **A**: a job template may name other skills under `uses: [kurioses]`; its run gets their tools while they are switched on (a skill switched off is left out, and the job runs as before). The briefing's `morgen` names `kurioses`, and its text says: if the tool is there, the fact is the last sentence. A name under `uses` that cannot be a skill's (not lower case letters, digits and `-`) is a problem of the skill. The page shows "nutzt: kurioses" on a job of such a template. Not chosen: B, the skill's own job at 5:31 as a message of its own |

## Which entry: the rotation

For a calendar day *D* (year *y*, month *m*, day *d*) and `nummer` *n*:

1. **The source year** of *y*: `2025 − ((y − 2026) mod 17)`. 2026 reads 2025, 2027 reads 2024, …, 2042 reads 2009,
   2043 reads 2025 again.
2. **The day's list**: the entries dated day *d* of month *m* in the source year, in the archive's order; then those
   of the same day in the source year **+ 1** (the year read a calendar year ago), then **+ 2**; a year beyond 2025
   wraps to 2009. A day the source year does not have (29 February) or without entries simply contributes nothing,
   and the list goes on with the next year.
3. **The entry** is the *n*-th of that list. The tool reads a year's month page only when the list needs it: `nummer`
   1 and 2 mostly need one page (two entries a day since about 2009), up to three pages for 6.

So the fact of the day (`nummer` 1) is new every day of a year and every year. `nummer` 2 to 6 come from the same
day a year and two years earlier: at most a year apart from when they could have been heard.

**A repeat that remains** (named on purpose): someone who asks "Erzähl mir was Kurioses" in two separate
conversations on the same day hears the same fact twice (`nummer` 2 both times; the second conversation does not know
the first). The simple variant; a list of what each person heard is not worth it (decision 2).

## The tool `kurioses__fakt(nummer = 1, datum = "")`

| Argument | |
|---|---|
| `nummer` | 1 to 6: 1 the fact of the day, higher for more (decision 4) |
| `datum` | optional `YYYY-MM-DD`, for "Was war gestern der Fakt?"; empty is today (decision 9) |

What it does, step by step:

1. Checks `nummer` and `datum`; computes the source year and the order of years (rotation).
2. Per year needed: one `GET https://de.wikipedia.org/w/api.php?action=parse&page=Wikipedia:Hauptseite/Schon_gewusst/Archiv/<YYYY>/<MM>&prop=wikitext&format=json&formatversion=2`
   (about 15 to 20 KB). Reads the boxes `{{Hauptseite Schon-gewusst-Archivbox … }}` with their `Datum` and `Text`
   (`Datum` as "29. November 2024", also with spaces around `=`).
3. Takes the entry by the rotation and cleans its text (decision 5): `[[A|b]]` → b, `[[A]]` → A, `''`/`'''` removed,
   `&shy;` and the invisible `&#65279;` and `&#8203;` removed, `&nbsp;` → space, `{{…}}` and `<ref>…</ref>` removed, spaces collapsed.
4. Returns `{"fakt": text, "artikel": [titles of the linked articles, first the bold or first link],
   "quelle": "https://de.wikipedia.org/wiki/<first article>", "nummer": n, "archiv": "29. November 2025"}`.

**What it costs:** one HTTPS request for `nummer` 1 and mostly 2, at most three for 6; each at most 20 s, about a
quarter of a second seen (2026-11-29). The turn waits for it. No key, no model, nothing stored. In the briefing: one
tool round more in a background run. Nothing grows with use.

**What the model is told** (decision 6, the skill's text and the tool's docstring): what `nummer` means, that the
text is to be said in its own words without additions, and where the source is.

### When a step fails

The tool's error reaches the model as its result; the engine logs it (`tool done` with `error=true`) and the tool
leaves one log line per failed request ([API tools](api-tools.md), Calling). No retry inside the tool
([Retries](retry.md)): a voice turn does not wait for one, and Wikipedia asks clients to back off on 429; the next
call (the next day's briefing, the next question) is the retry.

| Fails | The tool's error (to the model) | What the user hears / gets |
|---|---|---|
| `nummer` outside 1 to 6 | "nummer must be between 1 and 6." | for 7 and more: "Für heute habe ich genug Kurioses erzählt, morgen gibt es Neues." |
| `datum` not `YYYY-MM-DD` | "datum must be YYYY-MM-DD, got „…“." | the model calls again without it |
| Wikipedia answers 429 (seen 2026-11-29 after seven quick requests without Mira's name) or 5xx, or no answer within 20 s | "Wikipedia antwortet nicht (Status …, Adresse …): <start of the answer>." | in a conversation: "Ich komme gerade nicht an mein Kuriositäten-Archiv, frag mich später noch mal."; in the briefing: the fact is left out, the briefing is not held up (the log has the tool's line) |
| The page has no `parse.wikitext` (renamed, removed) | "Das Archiv <page> hat keinen Text: <start of the answer>." | as above; the log line names the page, so the skill can be fixed |
| A box without `Datum` or `Text`, or a date that does not parse | not an error: the box is left out and the tool `print`s the box's start (log). The rest of the page still tells the truth | nothing |
| No entry left after three years for that day | "Für den <datum> finde ich im Archiv nichts." | as for 429 |

## The skill's text

In `skills/kurioses/SKILL.md` (German): when to take which `nummer`, how to say the fact (decision 6), "Woher weißt
du das?", and the one sentence on an error. Its `api` section allows `GET` below `https://de.wikipedia.org/w/api.php`
only. Its job template `taeglich` ("Fakt des Tages als eigene Nachricht") has no `first` job: the user makes one on
the skill's entry if wanted (decision 8). Its run reports importance 1 (a run's message of importance 0 is not
kept, `internal/skills/runner.go`); on the tool's error importance 0, so nothing comes.

**In the briefing** (decision 10 A), `skills/briefing`, job `morgen`: `uses: [kurioses]` and one sentence in its task:
"Gibt es das Werkzeug kurioses__fakt, hol den Fakt des Tages (nummer 1) und sag ihn als letzten Satz, mit „Übrigens:“
oder „Schon gewusst?“; kommt ein Fehler, lass ihn weg." The briefing's "höchstens vier kurze Sätze" become five when the
fact is there. The on-request briefing ("Was steht heute an?") does not add it: in a conversation the skill
`kurioses` is opened by its own description.

## Example dialogues

| Kind | User | What happens |
|---|---|---|
| Starting, on request | "Erzähl mir was Kurioses." | `skill_open kurioses`, `kurioses__fakt(nummer 2)`; Mira: "Wusstest du, dass Carl Hagenbeck vom Erfolg seiner Völkerschau 1875 in Hamburg völlig überrascht war?" |
| The usual step | "Noch einer!" | `kurioses__fakt(nummer 3)`: an entry of the same day a year earlier; Mira says it in one or two sentences |
| The fact of the day | "Was ist heute der Fakt des Tages?" | `kurioses__fakt(nummer 1)`: the same as in the morning's briefing |
| Asking back | "Woher weißt du das?" | no tool call: "Aus der Wikipedia, aus dem Artikel über die Straßenbahn Mörchingen." |
| More about it | "Erzähl mehr darüber." | `web_page` on the source; two or three sentences from the article |
| In the briefing | (5:30, job `morgen`) | the run calls `kurioses__fakt(nummer 1)`; the briefing ends "… Schon gewusst? Die Straßenbahn Mörchingen gab es nur sieben Jahre lang." |
| Interruption | "Stopp." while it speaks | as every answer: speech stops, nothing else is open (no thread) |
| Too many | the seventh "Noch einer" | no call (or the tool's error for 7): "Für heute habe ich genug Kurioses erzählt, morgen gibt es Neues." |
| Error | "Erzähl mir was Kurioses." while Wikipedia answers 429 | the tool's error; Mira: "Ich komme gerade nicht an mein Kuriositäten-Archiv, frag mich später noch mal." |

No thread: every request is one turn; "noch einer" relies on the conversation's history, which holds the last
`nummer` in the tool call.

## Checks before building

1. **Every day 2008 to 2025 has an entry**: one script, one request per month page, slowly (one a second, with Mira's
   name), 216 pages. Done 2026-11-29: 2008 has 421 entries with gaps in 8 months, hence the years 2009 to 2025
   (decision 3); each of these has 720 to 789 entries, two a day, 12,494 in all. 14 of their months miss a day or
   two; such a day takes the next year's entries (Which entry, 2).
2. **The form of the text**: statements, no "… dass …?" (2026-11-29, all 216 pages). 9 of the 12,494 entries
   from 2009 are a question as a teaser ("Care-Arbeit, who cares?", "Ist das Fat House Kunst oder kann das weg?"):
   the tool passes them on as they are (the maintainer, 2026-11-29: they stay; about one day in two years).
3. **Mira's name is enough for Wikipedia**: `User-Agent: Mira/<version>` was answered with 200 (2026-11-29) right
   after the rate limit hit the script. The scan of check 1 with Mira's name, one page a second, still met 429 now
   and then and went on after a wait: Wikipedia limits by address, not only by name. One request a day per house is
   far below that. Wikimedia's policy asks for a contact in the name: since 2026-11-29 Mira's name carries the
   project's address ([API tools](api-tools.md), decision 16).
4. **The time zone of `time.now()`** (checked in the code 2026-11-29): Mira's own time zone is the process's local
   one (`conversation.Engine` takes `time.Local` without a location, `skills.Set` too, and `cmd/mira` sets none), and
   a Starlark tool's `time.now()` without `Env.Now` is the real time in the local zone. The same day as the rest of
   Mira; nothing to change.

## Steps

1. **The checks** above, written into this spec. Done 2026-11-29.
2. **The skill `kurioses`**: `skills/kurioses` with `SKILL.md` and `tools.star` (`fakt`), the rotation, the cleaning,
   the errors; Go tests against a fake Wikipedia server with a fixed date. KU-01 to KU-09.
   Built 2026-11-29. Starlark has no regular expressions: the boxes are cut at `{{Hauptseite Schon-gewusst-Archivbox`,
   the date is read from the box's start first and only the day's boxes are read field by field, which keeps a call
   far below the step limit (a whole month read field by field would not be). Run against the real archive pages of
   check 1 (2026-11-29), as a sample, one month of each year 2009 to 2025, numbers 1 and 2 for every day (1,032
   calls): no error, one day taking the next year (2 April from 2014 instead of 2012), no wiki markup left in a text
   (the six marked ones are a real "&" or ">" in a name and two teaser questions of check 2), 23 to 260 bytes; one
   print, a box with an empty text (2011/03), left out as specified.
3. **The job template `taeglich`** (no first job). KU-10. Built 2026-11-29.
4. **The briefing** (decision 10 A): `uses` in job templates (`internal/skills`: read and checked, passed to the run
   only for switched-on skills; `agent.CallContext.Uses`; `background.go` offers their tools and the agent runtime runs them, a
   sub-agent of the run inherits them with the skill; the page shows "nutzt"), the briefing's `morgen` with the
   sentence above. KU-11 to KU-13. Built 2026-11-29; KU-13 checks the briefing's file. On the test HA (2026-11-29)
   the first run offered `kurioses__fakt` but the runtime refused its call as unknown (it knew only the job's own
   skill), and the model left the fact out as told; fixed, KU-11 now calls the tool. Then two runs of `morgen` ended
   with the fact of the day ("Übrigens: …", "Schon gewusst? …"), the same one the fake Show gave for "Was ist der Fakt
   des Tages?", with its source in the details.
5. **The eval and the guide**: `evals/scenarios` 60 to 63 (on request, "noch einer", the fact of the day, "Woher
   weißt du das?"; Wikipedia failing cannot be forced there and is KU-08); the guide (de and en): "Kurioses" /
   "Curious facts" after the share prices, and one line in "Briefing". Written 2026-11-29; the eval is not run yet
   (no test HA for now).

## Not part of it

- An English version (`SKILL.en.md` with the English Wikipedia's "Did you know?" archive): a step of its own once
  the German one has run a while; its archive has another form.
- Sayings and quotes (decision 7).
- Facts by topic ("Was Kurioses über Tiere"): the archive has no topics; a model sorting them would undo decision 2.
- A memory of what each person heard (decision 2, "A repeat that remains").
