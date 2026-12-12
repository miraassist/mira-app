# Meal plan for the week – spec

Status 2026-12-01: decisions 1 to 3 by the maintainer; 4 to 16 taken while writing, confirmed. Steps 1 to 5 built (reading, entering, searching
recipes, the shopping list, the job the day before, the hand-over to `kochen`, the evals); step 6 (the guide) written 2026-12-02.
Scenarios: [meal-plan.feature](meal-plan.feature) (`EP-…`). Terms: [Glossary](../glossary.md), Calendars and lists
(meal plan, meal plan calendar, staple).

## Goal

"Lass uns das Essen für die Woche planen." Mira proposes a dish for each day, with the household's likes and the
dishes it has had before, puts the plan into Home Assistant's calendar, puts what the recipes need onto the shopping
list, and on the day hands the dish to the skill `kochen`. The skills that exist do the rest: `rewe` orders the list,
`kochen` reads the recipe out step by step.

## Example dialogues

The playbook of 2026-12-01, as the maintainer approved it; the eval scenarios (step 6) play it through. A dialogue
changed while writing says so in *What happens*.

**1. Planning the week (the start)**

> „Mira, lass uns das Essen für die Woche planen.“
> – „Gern. Für welche Tage, und für wie viele? Ich hab mir gemerkt: Ben isst keine Pilze, und unter der Woche soll es
> schnell gehen.“
> „Montag bis Freitag, abends, wir sind vier.“
> – „Mein Vorschlag: Montag Spaghetti Bolognese, Dienstag Gemüsecurry mit Reis, Mittwoch Pfannkuchen, Donnerstag
> Ofengemüse mit Feta, Freitag Pizza selbst gemacht. Passt das?“

*What happens:* the model reads the meal plan with `essensplan` (the days asked for, and the dishes of the last 12
weeks with how often and when last). It proposes dishes the household has had first (decision 2), new ones after
them, none twice in the plan and none of the last 7 days; the likes come from the memory, as in every turn. For the
new ones it finds a recipe with `rezepte_suchen` (one call for all of them); a known dish keeps its recipe. The draft
lives in the conversation until it is entered (decision 8).

**2. Changing it before it is fixed**

> „Statt Curry lieber was mit Fisch. Und Freitag sind wir bei Oma.“
> – „Dienstag Lachs mit Kartoffeln und Spinat, Freitag fällt weg. Sonst bleibt alles.“
> „Gut so.“
> – „Steht im Kalender. Soll ich die Zutaten auf die Einkaufsliste setzen?“

*What happens:* only the days named change (a new recipe for Tuesday with `rezepte_suchen`). "Gut so" calls
`essensplan_eintragen`: one all-day entry per day in the meal plan calendar, with its recipe and portions. Entering
starts reading the recipes' ingredients in the background (decision 11), so the next answer rarely waits.

**3. The shopping list**

> „Ja.“
> – „Ich habe 17 Zutaten auf die Einkaufsliste gesetzt, zusammengefasst über die Woche: 500 g Hackfleisch, 4
> Lachsfilets, 1 kg Kartoffeln … Gewürze, Öl und Mehl habe ich weggelassen, das habt ihr meistens. Fehlt davon
> etwas?“
> „Mehl ist alle.“
> – „Mehl steht drauf.“

*What happens:* `essensplan_einkauf` for the plan's days. An agent has read each recipe for its portions; the code adds
up equal ingredients over the week, leaves out the staples and what is already open on the list, and adds the rest
(decisions 12, 13). "Mehl ist alle" is Home Assistant's `HassListAddItem`.

**4. Ordering (only with `rewe`)**

> „Bestell das bei REWE.“
> – „Der Korb hat 19 Artikel für 62,40 €. Lieferung geht Dienstag zwischen 18 und 20 Uhr. Soll ich bestellen?“
> „Ja.“
> – „Bestellt, kommt Dienstag 18 bis 20 Uhr.“

*What happens:* the skill `rewe` as it is, with its confirmation. Nothing of this spec.

**5. On the day**

> Monday, 17:30, in the kitchen: „Was gibt's heute?“
> – „Spaghetti Bolognese. Sollen wir loslegen?“
> „Ja.“
> – `kochen` starts with exactly this recipe, for four, without searching again.

*What happens:* `essensplan` for today gives the dish, its recipe address and its portions; the model starts
`kochen` with them (`kochen` needs no choice when the address is given, skill `kochen`, point 1).

**The day before** (decision 3):

> Monday, 18:00, in the kitchen: „Für den Lachs morgen: den Fisch heute Abend aus dem Gefrierfach in den Kühlschrank
> legen.“

*What happens:* the job `vorbereitung` of the skill (daily, 18:00) reads tomorrow's entry and its recipe; only when
the recipe needs something done the day before does it say so (decision 14).

**6. A change during the week**

> Wednesday: „Wir essen heute auswärts, schieb die Pfannkuchen auf Donnerstag.“
> – „Pfannkuchen sind jetzt Donnerstag. Das Ofengemüse stand da, soll es auf Freitag oder ausfallen?“
> „Ausfallen.“
> – „Gestrichen.“

*What happens:* `essensplan` for the days, then `essensplan_eintragen` with the days that change (Wednesday empty,
Thursday the pancakes). Changed while writing: the playbook's line on leftovers ("Feta und Zucchini liegen dann
übrig") is left out: Mira does not know what was bought and what is still there.

**7. Asking, and the next week**

> „Was essen wir diese Woche?“ – „Heute nichts, morgen Pfannkuchen, Freitag seid ihr bei Oma.“
> „Plan schon mal nächste Woche, so ähnlich wie diese.“ – Mira starts at dialogue 1, with this week among the known
> dishes, but with other dishes than this week's.

*What happens:* `essensplan`. Changed while writing: there is no thread to end; the calendar is the plan (decision
8). "Freitag seid ihr bei Oma" is the model's memory of the conversation, not the calendar's; a free day is a day
without an entry.

## The building blocks it hangs on

- **Tools of a skill** ([Threads](threads.md), Tools and context; `fristen`, `boerse`): the skill `essensplan` brings
  `essensplan` (reading), `essensplan_eintragen` (entering), `essensplan_einkauf` (the shopping list) in Go, and
  `rezepte_suchen` in Starlark ([API tools in Starlark](api-tools.md)).
- **Home Assistant's calendar** ([Calendars and to-do lists](calendar.md)): the meal plan is a calendar of its own.
  Entering uses the building block `calendar.create`; taking an entry off uses `calendar.delete` (by title and start,
  as the correction of an appointment).
- **Home Assistant's to-do list** is the shopping list; adding an item is `todo.add_item`.
- **A background agent of a skill** ([Agents](agents.md), as `kochen.rezept`): `essensplan.zutaten` reads a recipe page of another site than
  chefkoch.de and writes its ingredients. A chefkoch recipe is read by the code from chefkoch's JSON (decision 11).
- **A job template of a skill** ([Scheduled jobs](scheduled-jobs.md)): `vorbereitung`, the reminder the day before;
  its run may end with "nothing to report" ([Schedules](schedules.md)).
- **The memory** ([Memory](memory.md)): likes and dislikes, how many live in the house; as in every turn.

Departures, with the reason:

- **Departure: no thread** ([Threads](threads.md); decision 8). A thread with a plan carries something across turns and places; here the draft lives a
  few minutes in one conversation, and once entered, the calendar is the plan: it survives a restart, the household
  sees it in Home Assistant, and a change made there counts.
- **New: a cache of ingredients in the service** (decision 11): the only state of the skill outside Home Assistant, and it
  is lost on a restart without harm (the shopping run reads the recipes again).

## Decided

### By the maintainer (2026-12-01)

| # | Question | Decision |
|---|---|---|
| 1 | Where the plan lies | A calendar in Home Assistant (1A). Not chosen: a to-do list with due dates (B), only in Mira (C) |
| 2 | Where the dishes come from | First from dishes the household has had, then new ones (2B). Not chosen: the model proposes and every dish gets a chefkoch recipe (A) |
| 3 | Speaking up by itself | The day before, when a recipe needs something done ahead: thawing, soaking, marinating (3B). Not chosen: never (A); also a line on the day ("Heute gibt's …", C) |

### Taken while writing (2026-12-01, confirmed the same day)

| # | Question | Decision | Reason |
|---|---|---|---|
| 4 | Which calendar | The writable calendar exposed to Assist whose name is "Essensplan" (letter case does not matter; in English "Meal plan"). No setting. None: the tools say how to make one (Settings → Devices & services → Add integration → Local Calendar, name "Essensplan", then expose it to Assist) | Convention over configuration; Mira does not create integrations |
| 5 | An entry | All-day on its day; the title is the dish ("Spaghetti Bolognese"); the description has Mira's lines `Rezept: <address>` and `Portionen: <n>` (in an English house `Recipe:` and `Portions:`; both are read). An entry somebody made by hand without these lines is a dish without a recipe | One entry per dish, readable in any calendar card; the address is what `kochen` needs |
| 6 | One dish a day | `essensplan_eintragen` replaces what the meal plan calendar has on a day it is given: every entry of that day is taken off, then the new one is entered. A day given without a dish is cleared | "Schieb die Pfannkuchen auf Donnerstag" and "Freitag fällt weg" are the same call; the calendar is the plan's own |
| 7 | Known dishes | `essensplan` reads the last 12 weeks of the calendar; the code counts per title (letter case and spaces do not matter) how often and when last, with the recipe of the newest entry. The model proposes from them first; a dish that was on the plan in the 7 days before the first day planned is marked by the code not to be proposed (added 2026-12-01 after the run on the test HA: the model alone proposed it) | 2B; counting is code |
| 8 | The draft | In the conversation, not stored; the model calls `essensplan_eintragen` with the whole plan when the person agrees | See Departures. The cost: a draft is lost when the conversation ends before "gut so"; the person plans again. The run on the test HA (2026-12-01): the model may take a change ("statt Pizza lieber Fisch") as the yes and enter at once; accepted by the maintainer, a change afterwards is one call |
| 9 | A recipe for a new dish | `rezepte_suchen` with the names of the dishes; per dish one search on chefkoch.de (as `kochen`), the hit with the best rating among the first five that have at least 20 votes (none has: among all five), with its address, rating and time | One tool call instead of one model round per dish |
| 10 | How many | Portions per day, given by the model; the skill tells it to ask once when the memory does not know how many live in the house. At most 14 days per call | A larger plan is a mishearing more often than a wish |
| 11 | When the ingredients are read | `essensplan_eintragen` starts reading the recipes of the entered days in the background (one read per recipe and portions, at most 4 at once: a recipe on chefkoch.de from its JSON, `api.chefkoch.de/v2/recipes/<id>`, by the code, scaled from its `servings` to the portions; any other address by the agent `essensplan.zutaten`; changed 2026-12-01 by the maintainer after the run on the test HA, where the agent reading the page wrote wrong names and amounts); the results are kept in the service for an hour (key: address and portions). `essensplan_einkauf` waits for the reads still running and starts the missing ones | The person rarely waits: the reading starts while Mira asks about the shopping list |
| 12 | Adding up | chefkoch's JSON, or the agent, gives per ingredient its name, amount, unit and whether it is a staple; chefkoch's "Zwiebel(n)" and "Zehe/n" become the plural, and the singular for an amount of 1; an amount of a counted thing (no unit, Zehen, Bund, Pck. …) is rounded up to whole. The code adds amounts of the same name and unit; the same name with another unit stays a second item ("Zwiebeln" 2 and "Zwiebeln" 100 g). An item reads "500 g Hackfleisch" | Arithmetic is code; the agent only reads |
| 13 | What is left out | Staples (salt, pepper, oil, flour, sugar, spices, water: for chefkoch the code by chefkoch's product group "Gewürze" or "Salz und Zucker", a name ending in -öl or -essig, flour, water, pepper, baking powder, and a herb by the teaspoon; else the agent marks them; one marked in one recipe is a staple in all, since the agent judges each recipe alone) and ingredients already open on the list (the open items' names, without a leading amount and unit, compared ignoring letter case). The answer names what was left out | The playbook's "das habt ihr meistens"; a doubled item helps nobody. The person says what is missing ("Mehl ist alle") |
| 14 | The day before | The job template `vorbereitung`, one first job daily at 18:00 for the house: it reads tomorrow's entry; with a recipe, it reads the recipe and says in one sentence what must be done today (thaw, soak, marinate, a dough overnight), else nothing to report | Reads the calendar as it is at 18:00, so a dish moved by voice or in Home Assistant counts; no messages to move. 18:00: the evening before, before dinner |
| 15 | Which shopping list | The list of the skill `rewe`'s setting `liste`, else the list named "Einkaufsliste" (in English "Shopping list") | One place for the setting; the list `rewe` orders is the list the plan fills |
| 16 | Always on or switched on | Switched on on the page, as `fristen` | Not every household plans its meals |

## What it does

### Reading: `essensplan`

Parameters: `from`, `to` (day expressions, [Days and calculating](calculating.md); default today to 6 days later), `known` (also the known dishes; default no),
`schritte` (for a chefkoch recipe also its resting time and steps, from its JSON: 1 GET per recipe, the steps cut at
3000 characters; a GET that fails is named in the entry's line and logged; for the job `vorbereitung`).

Step by step:
1. Find the meal plan calendar (decision 4): Mira's list of exposed calendars, already in memory; no call.
2. Read its entries from `from` to `to` (one call `calendar.get_events`); with `known`, from 12 weeks before `from`
   to the day before it (a second call).
3. Per day one line: weekday, date, the dish, its portions, "mit Rezept" or "ohne Rezept", the recipe's address. A
   day without an entry is not listed. With `known`: per known dish one line: title, how often, when last, its
   address.

**What it costs:** 1 or 2 calls to Home Assistant; the answer grows with the days (at most 14 lines) and the known
dishes (at most 40 lines, the most frequent first).

**Errors:**

| What fails | What happens | Who learns of it |
|---|---|---|
| No meal plan calendar | nothing is read | the tool's answer: how to make one (decision 4) |
| Two calendars named "Essensplan" | nothing is read | the tool's answer names both; a log line |
| Home Assistant refuses or cannot be reached | not retried (a turn waits) | the tool's error with the calendar and Home Assistant's answer; a log line |
| An entry's description has a line `Rezept:` that is no `http(s)` address | the entry counts as without a recipe | a log line with the calendar, the day and the line's start |

### Searching recipes: `rezepte_suchen`

Starlark, in the skill. Parameter: `gerichte`, a list of dish names (at most 14). Per name one `GET
https://api.chefkoch.de/v2/recipes?query=<name>&limit=5` (as `kochen`); of the hits with at least 20 `numVotes` (none
has: of all) the best by `rating` (ties: more `numVotes`); per name one line: name, the recipe's title, stars, minutes, `siteUrl`. A name without a hit: one line
saying so.

**What it costs:** one GET per dish, one after the other (a Starlark tool runs its calls in turn); the turn waits for
all of them.

**Errors:** a GET that answers an HTTP error or no JSON: that dish's line says so (with the HTTP status or the
start of the answer), the other dishes go on. A timeout or a lost connection ends the whole tool with its error (Starlark
has no `try`, [API tools](api-tools.md)); the model then has no recipes and plans the new dishes without. Every
request leaves a log line, as every Starlark request does.

### Entering: `essensplan_eintragen`

Parameter: `tage`, a list of `{datum, gericht, rezept, portionen}`; `gericht` empty clears the day (decision 6).

Step by step:
1. Check: days as day expressions ([Days and calculating](calculating.md)), at most 14 days, none twice, none before today; a dish at most 80 characters;
   `rezept` empty or an `http(s)` address; `portionen` 1 to 20. Anything wrong: nothing is entered, the tool's error
   names the day and the field.
2. Per day: read the day's entries (taken from one `calendar.get_events` over the whole range), take each off
   (`calendar.delete`), enter the new one (`calendar.create`).
3. Start reading the recipes of the entered days in the background (decision 11); the tool does not wait for it.
4. Answer: per day what is entered now.

**What it costs:** 1 call to read, per day 1 call to enter and 1 per entry taken off; the turn waits for these. The
background reading: per chefkoch recipe 1 GET of its JSON (20 s bound, not retried: the shopping list reads it again);
per recipe of another site 1 page read and 1 model call of the agent `essensplan.zutaten` (as `kochen.rezept`, on
`main` unless `mira.yaml` names a model for it under `agents`).

**Errors:**

| What fails | What happens | Who learns of it |
|---|---|---|
| A field is wrong | nothing is entered | the tool's error: the day and the field |
| Home Assistant refuses taking off or entering on a day | that day stays as it was or is left empty; the other days go on. Not retried | the answer names the day and what Home Assistant said; a log line |
| Reading a recipe in the background fails | not kept; `essensplan_einkauf` reads it again | a log line with the address and the error |

### The shopping list: `essensplan_einkauf`

Parameters: `from`, `to` (the days whose recipes count).

Step by step:
1. Read the days' entries (as `essensplan`); entries without a recipe count as nothing to buy.
2. Wait for the reads of these recipes still running; start the missing ones (at most 4 at once). Bound: 90 s for
   all (`// real time:` an agent that hangs must not hold the turn; the agent signals its end otherwise).
3. Add up (decision 12), leave out staples and what is open on the list (decision 13; one call `todo.get_items`).
4. Add each item (`todo.add_item`, one call each).
5. Answer: what was added, what was left out as staple, what was on the list already, and per recipe that could not
   be read its dish.

**What it costs:** 1 call to read the calendar, 1 to read the list, 1 per item added (a week: about 15 to 25); per
recipe not yet read 1 GET (chefkoch) or 1 page read and 1 model call (another site). The turn waits for all of it.

**Errors:**

| What fails | What happens | Who learns of it |
|---|---|---|
| A recipe cannot be read (the page, the agent, the 90 s) | its dish's ingredients are missing; the others are added | the answer names the dish; a log line with the address and the error |
| The agent's answer does not parse | as above | a log line with the address and the start of the answer |
| No shopping list (decision 15) | nothing is added | the tool's answer: which list was looked for |
| Home Assistant refuses an item | the other items go on; not retried | the answer names the items not added; a log line |

### The day before: job template `vorbereitung`

Its task: read tomorrow's entry with `essensplan` and `schritte`; without one or without a recipe: nothing to report.
A recipe on chefkoch.de comes with its resting time and steps from chefkoch's JSON, read by the code (added 2026-12-01
by the maintainer, as the ingredients); another site's recipe is read with `web_page`; when it needs something done today (frozen to thaw, soaking or marinating overnight, a dough
resting overnight), say it in one sentence with the dish's name; else nothing to report. The first job: daily 18:00,
to the house (a job's message has no room of its own; the kitchen's area named first in the spec is not built:
the message goes where house messages go). `essensplan` is a tool its run gets (`Background`), the other tools of the
skill are not.

**What it costs:** a day without a dish planned for tomorrow: 1 model call (the run) and 1 call to Home Assistant. A
day with one: also 1 page read; one message when there is something to do.

**Errors:** as every job ([Schedules](schedules.md)): a run that fails is shown on the page with its error and logged;
the next run is the next day.

### The skill `essensplan`

German, category "Essen und Einkaufen". Its frontmatter: the tools, the agent `essensplan.zutaten`, the job template
`vorbereitung` with its first job. Its prose:
how to plan (ask the days and how many when not known; `essensplan` with `known`; known dishes first, nothing of the
last 7 days, no dish twice; `rezepte_suchen` for the new ones; name the plan in one sentence and ask whether it fits);
change only the days named; enter on agreement and then offer the shopping list; on the day, start `kochen` with the
entry's recipe and portions without a choice; a change during the week is `essensplan_eintragen` with the days that
change.

What the code models, the model is told: the entry's lines (recipe, portions) and "ohne Rezept" by the tool
descriptions of `essensplan`; the known dishes and their counts by `essensplan`'s description; what was left out and
why by `essensplan_einkauf`'s answer.

### Deliberately not

- **What is in the house** (a pantry): Mira does not know it; the person says what is missing.
- **Leftovers** when a dish is dropped after shopping.
- **Lunch and breakfast as their own slots**: one dish a day; "mittags" is a dish like any other.
- **A setting**: none (decisions 4, 15).

## Steps

1. **Reading and entering** (built 2026-12-01): `essensplan`, `essensplan_eintragen` (`internal/mealplan`), the meal plan calendar in
   the test HA's seed (`cmd/testha`). EP-01 to EP-08.
2. **Searching recipes** (built 2026-12-01): the skill `essensplan` with `rezepte_suchen` in Starlark. EP-09, EP-10.
3. **The shopping list** (built 2026-12-01): the agent `essensplan.zutaten`, the background reading and its cache, `essensplan_einkauf`.
   EP-11 to EP-17.
4. **The skill's prose and the job template `vorbereitung`** (built 2026-12-01). EP-18, EP-19.
5. **Evals** (written 2026-12-01): what the model decides, as eval scenarios: planning (dialogue 1,
   `essensplan-planen`), moving a dish (dialogue 2, `essensplan-verschieben`), the shopping list (dialogue 3,
   `essensplan-einkaufen`), cooking today's dish (dialogue 5, `essensplan-kochen`). The rest is the unit tests' (EP-01 to
   EP-22). The job `vorbereitung` (added 2026-12-02, a step `job:` of the eval runner, [Evals](evals.md), Scheduled
   jobs): a dish that needs soaking (`essensplan-vorbereitung`) and one that needs nothing
   (`essensplan-vorbereitung-nichts`). Not an eval: the house without the meal plan calendar (the tool's answer is
   EP-02).
6. **The guide** (written 2026-12-02): "Essen für die Woche planen" / "Planning the week's meals", beside "Kochen und
   Backen".

## Later

- **Dishes cooked without a plan** (`kochen` alone) as known dishes.
- **A line on the day** ("Heute gibt's …", decision 3, not chosen now).
