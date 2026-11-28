# HomeBox – spec

Status 2026-11-28: decisions made (the maintainer); steps 1 to 4 built. Run on the test HA against the maintainer's
HomeBox 0.27.1, reading only: `suchen` and `inhalt` through "Ausprobieren" and two voice turns through the
conversation API. Entering and moving only against the fake HomeBox; at a real one by voice, by the maintainer. Scenarios: [homebox.feature](homebox.feature).

## Goal

[HomeBox](https://homebox.software) (the continuation at sysadminsmedia/homebox) keeps a household's inventory:
things, the places they are in (a room, a shelf, a box), their quantity, description and tags. The user asks Mira
where something is and tells her what goes where: "Wo ist der Akkuschrauber?", "Was liegt in der Kiste im Keller?",
"Trag ein: Bohrmaschine, Keller, Regal 2", "Die Leiter ist jetzt in der Garage".

The concept it hangs on: a **skill with its tools in Starlark** ([API tools in Starlark](api-tools.md)) against
HomeBox's web API, **without a login** (its decision 8): the address and an API key are the skill's settings, the
key goes to HomeBox as a bearer token (its decision 20, built for this skill). No MCP server, no code of Mira's own
for HomeBox.

## Decided (2026-11-28, the maintainer)

1. **HomeBox's web API through Mira's own `api` section** (1A), not one of the community MCP servers (each is one
   more service to run) and not the HACS integration (it has counts and links of devices, no search).
2. **Search, list a place, enter, move** (2A, B, C). Not: warranty and maintenance (D).
3. **Public skill**, `skills/homebox`, in German (3A).
4. **The key from a setting** (1A of the second round): `token: "{{ token }}"` in the `api` section; Mira sends it
   as `Authorization: Bearer`, the Starlark file never sees it ([API tools in Starlark](api-tools.md), decision 20).
5. **http as https** (the maintainer): HomeBox in the home network mostly speaks `http`; whoever enters it knows what
   he does ([API tools in Starlark](api-tools.md), decision 21).
6. **Writing is tested against a fake HomeBox** in Go tests (2A); writing at a real HomeBox is tried by the
   maintainer by voice. The HomeBox at hand is only read.
7. **Entering and moving without asking first** (3A): Mira does it and says afterwards what she entered or moved.
   The rule of [API tools in Starlark](api-tools.md), decision 15, still holds: after third-party text in the same
   turn (a search's answer) a writing tool asks for a yes. So "Die Leiter ist jetzt in der Garage" moves at once;
   "Wo ist die Leiter? … Leg sie in die Garage" asks.
8. **Creating a place** (2026-11-28, the maintainer, 1C, after a first try: "Regal 2" was not in the Keller): on
   request ("Leg im Keller ein Regal 2 an"), and when entering or moving names a place HomeBox does not have: then
   Mira asks whether to create it, and on the yes creates it and enters the thing. A tool `ort_anlegen`, under
   `writes`. Only the innermost place is created (2A): when the place it goes in is missing too, nothing is created
   and Mira says so and asks.

## HomeBox's API as used (version 0.27.1, read 2026-11-28)

Since 0.27 things and places are one kind, **entities**; an entity's type says whether it is a place
(`entityType.isLocation`). An entity has a `parent` (a place or another thing), so places nest (Keller › Regal 2 ›
Kiste). Read from the instance's `/swagger/doc.json` and HomeBox's source (`backend/internal/data/repo/repo_entities.go`):

| Call | What it gives |
|---|---|
| `GET /api/v1/entities?q=…&pageSize=n` | `total` and `items`, each with `id`, `assetId`, `name`, `description`, `quantity`, `parent` and `entityType`. `q` matches name, description, serial and model numbers, manufacturer, notes, tags and custom fields, without regard to case; `#000-019` finds by asset id. Archived ones are left out. **Only things**: places only with `isLocation=true`, and then only places (seen 2026-11-28: `q=attic` finds nothing, `q=attic&isLocation=true` the place Attic) |
| `GET /api/v1/entities?parentIds=<id>&pageSize=n` | what is directly in an entity |
| `GET /api/v1/entities/<id>/path` | the way from the top place down to the entity itself, each step with `name` and `type` |
| `POST /api/v1/entities` | creates; only `name` is required. Without `entityTypeId` HomeBox takes the group's default type "Item" (`resolveDefaultEntityType`); `parentId` is where it goes, `quantity`, `description` |
| `PATCH /api/v1/entities/<id>` | `{"id": …, "parentId": …}` moves it |
| `GET /api/v1/entity-types` | the types, each with `id`, `name` and `isLocation`; a place is created with the id of a type with `isLocation` (without one HomeBox would make it a thing) |

The key: in HomeBox, profile, "API-Keys", "API-Key erstellen"; it has the rights of the account.

## In the skill

```yaml
metadata:
  mira:
    settings:
      url: { required: true }                  # e.g. http://homebox.local:7745
      token: { required: true, secret: true }
    api:
      - url: "{{ url }}/api/v1/"
        methods: [GET, POST, PATCH]
        token: "{{ token }}"
    tools:
      writes: [eintragen, umlagern]
```

The tools in `tools.star`; each turns HomeBox's answer into what the answer needs, places as a path
("Keller › Regal 2"). Finding one entity by a name (`_finde`, for a place and for the thing to move): a search with
the name, 10 hits, for a place among the places and, when none fits, among the things (a thing may hold others, a
box); one whose name is the name (without regard to case) is it; else a single hit is it; else the tool answers with a `hinweis` and the candidates, each with its place and its asset id
(`#000-019`), which the model passes back once the user has chosen. The model never reads the asset id aloud.

| Tool | Steps and costs |
|---|---|
| `suchen(begriff)` | 1 search among the things (5 hits), and when none fits 1 among the places, + 1 path per hit: at most 7 requests. Answer: `treffer` (total), per thing name, quantity, place, the start of its description; `weitere` when there are more than 5 |
| `inhalt(ort)` | `_finde` (1 or 2) + the path (1) + 1 list of what is in it (50): 3 requests. Answer: the place's path, per thing name and quantity; `weitere` beyond 50 |
| `eintragen(name, ort, beschreibung = "", anzahl = 1)` | `_finde` for the place (1 or 2) + its path (1) + 1 `POST`: at most 4 requests. Answer: what was entered and where |
| `umlagern(ding, ort)` | `_finde` for the thing (1) + its path (1) + `_finde` for the place (1 or 2) + its path (1) + 1 `PATCH`: at most 6 requests. Answer: what, from where, to where |
| `ort_anlegen(name, in_ort = "")` | `_finde` for `in_ort` (1 or 2) + its path (1), or nothing for a place at the top; 1 search whether a place of that name is already there; the types (1); 1 `POST` with the type of a place (the one named "Location" when there are several, else the first) and `in_ort` as `parentId`: at most 6 requests. Answer: the new place's path |

When `eintragen` or `umlagern` finds no place of the name, its hint says that the place does not exist and that the
model asks whether to create it (and in which place it lies, if the user has not said); on the yes `ort_anlegen`,
then the tool again.

Nothing grows with the size of the inventory but the bounded lists. The turn waits for the tool; each request at most
20 s, the tool at most 60 s.

**The language of the entries.** HomeBox's search matches the text as written; entries may be in another language than
the user speaks (the test instance's are English: "Basement", "Attic"). The skill tells the model: search with the
word as said; finding nothing, try it once in the language the entries are in, and with a shorter word.

## Errors and who learns of them

| What fails | The user hears | The log gets |
|---|---|---|
| Nothing found | that nothing called so is in HomeBox (the tool's `hinweis`); for a place to enter or move into, the question whether to create it | the request line |
| `ort_anlegen`: the place it goes in is missing | that it is missing; nothing is created (decision 8) | the request lines |
| `ort_anlegen`: a place of that name is already there | that it is there; nothing is created | the request lines |
| `ort_anlegen`: HomeBox has no type of a place | the tool's error "HomeBox hat keinen Typ für Orte" | the request lines |
| More than one fits (`_finde`) | the candidates with their places, and the question which one | the request lines |
| HomeBox refuses the key (401, 403) | "HomeBox lehnt den Schlüssel ab": the tool's error | the request line with the status |
| HomeBox answers another error (4xx, 5xx) | "HomeBox antwortet mit Fehler <status>" and the start of its answer | the request line |
| HomeBox cannot be reached (address wrong, down, timeout) | the tool's error with the address: Mira says HomeBox cannot be reached | one line per failed request ([API tools in Starlark](api-tools.md), Calling) |
| `url` or `token` not set | the skill does not start: a problem of the skill naming the setting (required settings) | the problem |
| `url` with a trailing `/` | every request lies outside the prefix (`…//api/v1/`): the tool's error naming the address | one line per refused request |

No error is retried by the tool: the user hears it and can ask again.

## Steps

1. **Mira: a key from a setting, and http** ([API tools in Starlark](api-tools.md), step 8). Scenarios SL-23 to
   SL-25.
2. **The skill** `skills/homebox`: SKILL.md, `tools.star`, tested against a fake HomeBox. Scenarios HB-01 to HB-07.
   Then the maintainer tries it by voice against his HomeBox.
3. **Creating a place** (decision 8): `ort_anlegen`, the hint of `eintragen` and `umlagern`. Scenarios HB-08 to
   HB-10.
4. **The guide**: a section in both languages (what to ask, how to make the key), and the key from a setting in
   the Starlark section. Written 2026-11-28.
