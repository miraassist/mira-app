# Cooking with Mealie (skill `kochen-mealie`) – Spec

Status 2026-12-16: decided (decisions 1 to 6 by the maintainer, 7 to 18 taken while writing, 19 and 20 found by the
evals); steps 1 to 8 built; the add-on's step 4 is in miraassist/mira-techo5, released as
[v0.4.0](https://github.com/miraassist/mira-techo5/releases/tag/v0.4.0).
Scenarios: [mealie-cooking.feature](mealie-cooking.feature) (ML-01 to ML-18).

## Goal

Cooking step by step as the skill `kochen` does ([Cooking](cooking.md)), with the recipes from the household's own
[Mealie](https://mealie.io), a recipe manager most people host themselves. "Lass uns Omas Gulasch kochen" finds the
recipe in Mealie, and Mira goes through it step by step, with the cooking page on a TECHO5 device in the room
([The cooking page on a TECHO5 screen](techo5-cooking.md)). The skill is an alternative to `kochen`: only one of the
two is on at a time.

## The building blocks it hangs on

- **A thread with a plan**, exactly as `kochen` has one ([Threads](threads.md), Plans): `target` with `plan: true`,
  bound to the room, the plan written in the background by the skill's agent and gone through with `thread_plan`.
  The skill's text is `kochen`'s, with Mealie's search instead of chefkoch's.
- **Tools in Starlark** ([API tools](api-tools.md)): `tools.star` with an `api` section for Mealie's address and a
  token from the skill's settings, as [HomeBox](homebox.md) has. Two tools: `suchen` and `rezept`.
- **The cooking page** of Mira's add-on, which shows the plan of a running cooking. It now shows the plans of both
  skills (decision 14).
- **Departure 1, Mealie's API instead of Home Assistant's Mealie integration** (decision 1): the integration has the
  actions `mealie.get_recipes` and `mealie.get_recipe`, but not the address of Mealie, which the cooking page needs
  for the picture. With the address as a setting anyway, Mira reads Mealie directly; reading part over Home Assistant
  and part directly makes no sense (the maintainer).
- **Departure 2, a new key in SKILL.md, `excludes`** (decision 2): nothing so far says that two skills may not be on
  together.
- **Departure 3, a new function for Starlark tools, `mira.keep_recipe`** (decision 12): `kochen`'s tool `rezept` is Go
  code and keeps the recipe's title and picture on the plan itself (`threads.SetRecipe`); a Starlark tool has no way
  to do that so far.

## What Mealie gives (tried 2026-12-16 with Mealie 3.33.0 in a container, three recipes put in by its API)

| Call | What comes back |
|---|---|
| `GET /api/recipes?search=<words>&perPage=<n>` with `Authorization: Bearer <token>` | `total`, `items`: per recipe `id`, `name`, `slug`, `image` (a short key, or `null` without a picture), `rating` (or `null`), `totalTime` (text, "30 Minuten", or `null`), `recipeServings`. The search matches parts of words and several words ("Pfannk" → Pfannkuchen, "suppe kartoffel" → Kartoffelsuppe) |
| The same without a token | 401 |
| `GET /api/recipes/<slug>` | the above, and `recipeIngredient` and `recipeInstructions`. An ingredient: `quantity` (number; `0` when Mealie did not split it), `unit` (`{name, abbreviation, …}` or `null`), `food` (`{name, …}` or `null`), `note`, `display` (Mealie's own line: "250 g Mehl", "¹/₂ l Milch", "3 Eier Größe M"), `originalText`, `title` (a group heading, or `null`). An ingredient Mealie did not split has `quantity` 0, no unit and no food, and its words in `note` and `display` ("1 Prise Salz"). A step: `title` (or empty), `text` |
| `GET /api/media/recipes/<id>/images/min-original.webp` (also `original.webp`, `tiny-original.webp`) | the picture as WebP, **without a token** (200) |

Mealie's own documentation names `queryFilter` for searching; `search` is what Home Assistant's integration sends and
what the trial used. The fuzzy search is Mealie's only with PostgreSQL; with SQLite it matches the words as written
(Home Assistant's documentation of `mealie.get_recipes`).

## Decisions

### By the maintainer (2026-12-16)

| # | Decision | What it means |
|---|---|---|
| 1 | Mealie's API, not Home Assistant's integration | The skill's settings are Mealie's address and an API token; the integration is not needed. `ha.action` ([API tools](api-tools.md), decision 18) stays unbuilt. Chosen after "1A": the picture needs the address anyway |
| 2 | Only one of `kochen` and `kochen-mealie` | A new key `excludes` in SKILL.md (decision 15) |
| 3 | The plan is written by the skill's agent | As in `kochen`: the agent reads the recipe with `rezept` and writes the plan in the same form; long steps are split. Code scales the amounts |
| 4 | The cooking page with Mealie's picture | The picture's address is Mealie's (decision 11). Mira's add-on loads `http://` addresses too ("A"), as a household's Mealie mostly runs at one; a change of the add-on (step 4) |
| 5 | Ingredients Mealie did not split | For another number of portions `rezept` scales only the split ones and marks the others "nicht umgerechnet"; the agent keeps the mark, and Mira says it when asked about such an amount |
| 6 | A real Mealie in the test environment | A Mealie container beside the test HA, with seeded recipes (step 5) |

### Taken while writing (2026-12-16)

| # | Decision | What it means |
|---|---|---|
| 7 | The name | Skill `kochen-mealie`, label "Kochen mit Mealie" (English "Cooking with Mealie", Italian "Cucinare con Mealie"), category "Essen und Einkaufen" |
| 8 | The settings | `url` (required: the address as opened in the browser, no `/` at the end) and `token` (required, secret: an API token, made in Mealie under the profile, "API Tokens"). The `api` section allows `GET` below `{{ url }}/api/` with the token; nothing else. The skill writes nothing to Mealie |
| 9 | The search | `suchen(gericht)`: one `GET /api/recipes?search=<gericht>&perPage=5`. The answer: `gefunden` (Mealie's `total`) and up to 5 `treffer` with `name`, `kennung` (the slug), `bewertung` (when set), `dauer` (when set), `bild` (the picture's address by decision 11, when it has one: the skill has Mira put it in `request` for the picture card, as `kochen` does). The skill has Mira name two and start at once when exactly one matches. No hit: the skill has Mira try once with another word (a shorter one, a sort), then say so |
| 10 | The recipe and its amounts | `rezept(kennung, portionen = 0)`: one `GET /api/recipes/<kennung>`. Code scales `quantity` by `portionen / recipeServings`; what is counted (no unit, or a unit among chefkoch's counted ones: Stück, Zehen, Scheiben, Prise, Bund, Dose, …) is rounded up to whole ones, as `kochen` does (`internal/mealplan`, `counted`); other amounts to at most two significant decimals. A split ingredient's line is written anew from the scaled amount, the unit, the food and the note; an unsplit one keeps Mealie's `display`, with "(nicht umgerechnet)" when `portionen` differs from the recipe's. Without `recipeServings` (0 or none) nothing can be scaled: the answer says so and gives the recipe as it is. Portions 1 to 20 |
| 11 | The picture | `<url>/api/media/recipes/<id>/images/min-original.webp` when the recipe has an `image`; none otherwise. Step 5 checks that Mealie's `min-original` of a large picture stays within the device's 256 KB and 1280 × 800; if not, this decision is asked again |
| 12 | Keeping title and picture | A new function `mira.keep_recipe(title, picture)` for Starlark tools ([API tools](api-tools.md), new decision 25, step 2): it keeps both on the plan of the open thread of the tool's skill that the call belongs to, as `threads.SetRecipe` does for `kochen`. Only for a skill with a `target` and `plan: true`; no open thread of the skill is one log line, and the call still ends well (as for `kochen`). `rezept` calls it after a good read |
| 13 | Third-party text | `rezept`'s answer is third-party text, as `kochen`'s is (a Mealie recipe is often imported from a web page); a tool with an `api` section answers so already ([API tools](api-tools.md), decision 17). `suchen` too |
| 14 | The cooking page | It shows the plan of a running thread of `kochen` or of `kochen-mealie` ([The cooking page](techo5-cooking.md), decision 8 widened). The two are the page's targets, named once in the wiring; the page reads the plan the same way, as the plans have the same form |
| 15 | `excludes` | `metadata.mira.excludes: [kochen]` in `kochen-mealie`'s SKILL.md. It holds both ways. On the skills page, switching on one while the other is on asks first ("Kochen ist an. Ausschalten und Kochen mit Mealie einschalten?", the page's `ask()`), and on yes switches the other off and this one on, in one write of `mira.yaml`. Both on in `mira.yaml` (written by hand): the skill that names `excludes` is not loaded, with a problem on the skills page ("Kochen mit Mealie ist aus, weil Kochen an ist: schalte eins von beiden aus") and a log line |
| 16 | No retry | As in `kochen` (decision 6 there): the search runs in the turn, the recipe in the background while the user waits; a failure is said at once. The `api` module's own handling (a refused token is not renewed: there is no login) holds |
| 17 | The model is told | The skill's text says where the recipes come from and how to search; `rezept`'s description says that the amounts are scaled and what "(nicht umgerechnet)" means; the agent's instructions say to keep that mark in the plan |
| 18 | Mealie's version | Written against Mealie 3 (tried with 3.33.0). No check of the version: an older Mealie that answers differently fails as a recipe that does not read (below) |

### Found by the evals (2026-12-16)

| # | Decision | What it means |
|---|---|---|
| 19 | `skill_open` before the thread | The model must open the skill before a thread to see `suchen` (its tools come with `skill_open`). A skill with a target could be opened only when it had Go tools of its own ([Cooking](cooking.md), decision 5): Mira counted its own tools before it made the Starlark tools. Now a skill's tools in `tools.star` count too (ML-18). Seen in the eval: `skill_open` answered "öffnest du nicht", and the model started a thread only to be able to search. The skill's description says to open it first |
| 20 | The agent's right `web` | `rezept` returns third-party text (decision 13), which an agent may use only with the right `web`, as `kochen.rezept` has it. Seen in the eval: "tool refused … needs=web" |

## What it does, step by step

1. **Search, in the turn.** The user: "Lass uns Pfannkuchen machen." The model calls `kochen-mealie__suchen(gericht:
   "Pfannkuchen")`: one `GET` to Mealie (milliseconds in the LAN). It names two hits ("Ich habe Pfannkuchen, 30
   Minuten, und Kaiserschmarrn. Welches?"), or starts at once on exactly one.
2. **Start.** On the choice the model starts the thread with `thread_start`, the name and the `kennung` in `request`
   ("Pfannkuchen, kennung pfannkuchen, für 2 Portionen"), as `kochen` writes name and address.
3. **The plan, in the background.** The agent `kochen-mealie.rezept` calls `rezept(kennung, portionen)`: one `GET` of
   the recipe, the amounts scaled in code, title and picture kept on the plan (`mira.keep_recipe`). It writes the plan
   in `kochen`'s form (heading, "Zutaten für N Portionen (Rezept für M)", the ingredients, the steps as checkboxes).
   One model call of the agent, as in `kochen`.
4. **Cooking.** As in `kochen`: one step at a time, "weiter", "nochmal", "zurück", a timer on a waiting time, other
   portions by a new `rezept` and the plan written anew with its ticks kept. The cooking page shows title, picture,
   step, servings and ingredients on a TECHO5 device with Mira's add-on in the room; without one, the picture card
   with Mealie's picture.
5. **End.** As in `kochen`.

### When it fails

| What fails | What happens | Who learns of it |
|---|---|---|
| The settings are missing | The skill is not loaded; the skills page shows what is missing (as for every skill with required settings) | the owner, on the page |
| Mealie cannot be reached (no connection, a timeout, a 5xx) | `suchen` or `rezept` fails with the address and the error | the `api` module's log line; Mira says "Mealie ist gerade nicht erreichbar" (the skill's text, the agent's one sentence) |
| The token is refused (401, 403) | the tool fails: "Mealie lehnt den API-Token ab" | log line; Mira says the token must be renewed in the skill's settings |
| No hit | `gefunden: 0`; one more search with another word, then Mira says that Mealie has no such recipe | the user |
| The `kennung` is not found (404) | `rezept` fails naming the `kennung` | log line; the agent's one sentence "Das Rezept gibt es in Mealie nicht mehr." |
| The recipe does not read (not JSON, no ingredients, no steps) | `rezept` fails with what is missing and the start of the answer | log line; the agent's one sentence |
| No `recipeServings` | the recipe as it is, with the note that it names no portions and is not scaled | the agent writes "Zutaten (das Rezept nennt keine Portionen)"; Mira says it when asked for other portions |
| `mira.keep_recipe` finds no open thread | nothing kept; the page shows the plan's heading and no picture | an Info line, as for `kochen` |
| The picture does not load or is too large for the device | the page goes without it (the add-on's handling as now) | the add-on's log line |
| Both skills on in `mira.yaml` | `kochen-mealie` not loaded | a problem on the skills page, a log line (decision 15) |

## What it costs

- `suchen`: one `GET` to Mealie per search, at most two per question (decision 9), an answer of a few KB; the turn
  waits for it.
- `rezept`: one `GET` per recipe (about 5 to 50 KB), in the background, and one model call of the agent, as in
  `kochen`. Another number of portions: one more of each.
- The picture: one download by Mira's add-on per recipe and device, after the page is drawn.
- Nothing grows with the size of the collection: Mealie searches, Mira reads at most 5 hits.

## Example dialogues

1. **Start, two hits.** "Lass uns Pfannkuchen machen." → `suchen("Pfannkuchen")` → "In Mealie habe ich Pfannkuchen,
   30 Minuten, und Apfelpfannkuchen. Welches?" → "Die ersten." → thread started → "Rezept geladen: Pfannkuchen. Für
   wie viele?" → "Für zwei." → the plan written for 2 → the first step.
2. **Start, one hit.** "Ich will Omas Gulasch kochen." → `suchen("Omas Gulasch")`, one hit → started at once →
   "Rezept geladen: Omas Gulasch, zwei Stunden. Für wie viele?"
3. **No hit.** "Lass uns Crêpes backen." → `suchen("Crêpes")`: none; `suchen("Crepe")`: none → "In Mealie gibt es
   kein Rezept für Crêpes. Soll ich ein anderes suchen?"
4. **The usual steps.** "weiter", "nochmal", "zurück", "Wie viel Mehl?" → as in `kochen`, from the plan.
5. **Other portions, an unsplit amount.** "Wir sind doch zu sechst." → `rezept(pfannkuchen, 6)`, the plan written
   anew → "Wie viel Salz?" → "Eine Prise; die Menge steht in Mealie nur als Text und ist nicht umgerechnet."
6. **Mealie not reachable.** "Lass uns Lasagne kochen." → `suchen` fails → "Ich komme gerade nicht an Mealie heran."
7. **End.** The last step ticked → "Guten Appetit!", the page says so and goes away, as in `kochen`.

## Tests

- **Unit (Go):** `excludes` when loading and on the skills page; `mira.keep_recipe`; the cooking page for both
  skills; the tools `suchen` and `rezept` with a reader that answers like Mealie (scaling, rounding, the unsplit mark,
  no portions, every failure above), on Mealie's answers of the trial.
- **The add-on** (its own repository): a test that an `http://` address loads.
- **The test environment:** a Mealie container (`testenv/compose.yaml`, `mira-test-mealie`, port 9925), seeded by
  `testha up` through Mealie's API (`cmd/testha/mealie.go`; the token goes into `testenv/.env` as `MEALIE_TOKEN`,
  the address as `MEALIE_URL`) with three recipes: Pfannkuchen (split ingredients, an unsplit "1 Prise Salz", a
  picture of 1600 × 1000 as uploaded), Omas Gulasch (one hit for "Gulasch"), Apfelpfannkuchen (the second hit for
  "Pfannkuchen"). `testha compat` checks the seed (ML-07) and the size of `min-original.webp` (ML-08): 1024 × 640,
  105 KB of an original of 469 KB (2026-12-16). For a real device `MEALIE_URL` must be this machine's LAN address.
- **Evals** (`evals/scenarios`): a start with two hits and a choice; a start with one hit and portions; no hit; other
  portions in the middle. The eval runner switches `kochen` off for them (step 7).
- **For the maintainer:** cooking by voice with the page on a real Show, the picture from a Mealie in the LAN.

## Steps

1. **`excludes`** in SKILL.md: loading (both on → the excluding one not loaded, a problem), the skills page (asks,
   switches in one write). Scenarios ML-01 to ML-03. Built 2026-12-16.
2. **`mira.keep_recipe`** for Starlark tools: [API tools](api-tools.md) gets decision 25 and its step. Scenarios
   ML-04, ML-05. Built 2026-12-16.
3. **The cooking page for both skills** ([The cooking page](techo5-cooking.md), decision 8 widened). Scenario ML-06.
   Built 2026-12-16; the page takes an http picture too (it took https only).
4. **Mira's add-on loads `http://`** (miraassist/mira-techo5, a new version; [The cooking page](techo5-cooking.md)
   decision 7 says so). Its own test there. Built and released 2026-12-16 (v0.4.0).
5. **Mealie in the test environment**: the container, the seed in `testha up`, the checks in `testha compat`
   (ML-07, ML-08). Built 2026-12-16.
6. **The skill `kochen-mealie`**: `skills/kochen-mealie` with `SKILL.md` (German, English, Italian; settings, `api`,
   `excludes`, `target`, the agent `kochen-mealie.rezept` with `rezept`) and `tools.star` with `suchen` and
   `rezept`. Scenarios ML-09 to ML-16, and ML-18 (decision 19). Built 2026-12-16.
7. **The eval runner and exclusive skills**: a scenario that names `kochen-mealie` under `skills` runs with
   `kochen` off; scenarios that need both run in two services one after the other. Scenario ML-17. Built
   2026-12-16 (a scenario naming `kochen` runs with `kochen-mealie` off the same way).
8. **The evals** above, one run each: `mealie-zwei-treffer`, `mealie-ein-treffer`, `mealie-kein-treffer`,
   `mealie-umrechnen` (`evals/scenarios` 106 to 109), all passed on Gemini Flash 2026-12-16, after decisions 19 and
   20 and with the plan of `mealie-ein-treffer` checked in its second step (the plan is written in the background).
