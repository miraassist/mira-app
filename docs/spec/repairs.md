# Problems and repairs – Spec

Status 2026-12-12: describes the building block as built; the source `routines` added to the integration the same day.
Written so that a new feature finds it as one block ([Building blocks](building-blocks.md)).

## Goal

When something keeps an important function from working (a skill that did not start, a model refused, a recorder
that keeps too little), the user learns of it where Home Assistant users look: under Settings → Repairs, in words
they understand, with the next click. A feature that needs to say "this does not work, and here is what to do" adds a
**problem** to this block instead of a way of its own.

## The building blocks it hangs on

- **Home Assistant's repairs** (`homeassistant.helpers.issue_registry`): the integration raises and takes back
  issues.
- **Mira's status** ([HACS default](hacs-default.md)): `GET /v1/status`, which the integration reads every minute.
- **The integration's texts** (`strings.json` and its translations): the repair's title and description in the
  user's language.

## How it works

1. **The service gathers its problems** (`app.allProblems` in `cmd/mira`): each a `haconv.Problem` with a `source`
   (what kind), a `name` (which one: a skill, a model, a file) and a `text` in Mira's language, saying what is wrong
   and what to do. Optional both ways: `kind` and `args` for an integration that writes the case in the user's
   language itself (urgent calls).
2. **They go out in `/v1/status`** (`problems`), as they are now: a problem that is solved is simply no longer in the
   list.
3. **The integration makes a repair of each** (`MiraCoordinator._show_problems`, every minute): the issue's id is
   `<source>_<name>`; its text is the integration's translation for that source (`_PROBLEM_KEYS`) with Mira's text in
   it. A source the integration does not know becomes `problem_<source>_<name>` with a general text ("Mira reports a
   problem: …") and a warning in Home Assistant's log, once.
4. **A problem that is gone is taken back** at the next poll: the integration deletes its issues with a known prefix
   that are no longer in the list.

The sources today:

| Source | What | Raised by |
|---|---|---|
| `skill` | A skill that did not start, lacks its program, its blueprint, its connection, its partner (Mira FRITZ!Box) or its section of a kind | the skills, `programs`, `skillha`, `oauth`, `voicemail`, `phone` |
| `agent` | An agent described in `mira.yaml` that does not fit | `cmd/mira/agents.go` |
| `hook` | A hook file that does not load | `internal/hooks` |
| `ha` | Home Assistant's Assist prompt missing (Mira does not answer) | `cmd/mira/app.go` |
| `model` | A model refused for its key or address | [Models](models.md) |
| `model_file` | The setup's model of before, not moved into `mira.yaml` | [Main in the file](main-in-file.md) |
| `registry` | Entries of Home Assistant's registries Mira cannot read | [Reading what comes in](parsing.md) |
| `config` | `mira.yaml` that cannot be read | `cmd/mira/limited.go` |
| `picture` | Home Assistant cannot draw pictures | [Pictures](pictures.md) |
| `urgent_call` | A person Mira cannot phone for an urgent message (`kind`, `args`) | [Urgent calls](urgent-calls.md) |
| `routines` | The recorder is set to keep less than 3 weeks | [Routines](routines.md) |

Besides these, the integration raises repairs of its own (versions too old, the access, a restore, a calendar),
with their own fix flows (`repairs.py`).

## How a feature adds a problem

1. Keep the problem's state where the feature lives, and say "solved" by no longer returning it.
2. Return it from `allProblems` as a `haconv.Problem`: a known `source`, a `name` that tells which, a `text` for a
   non-technical user: what is wrong and the next click ([CLAUDE.md](../../CLAUDE.md): user-facing texts).
3. A new `source` needs the integration too: its key in `_PROBLEM_KEYS` and its texts in `strings.json` and the
   translations, else it shows with the general text. As every change of the interface, optional both ways: an older
   integration shows the general text.

## When something fails

| Fails | Who learns of it |
|---|---|
| `/v1/status` cannot be read | The integration's coordinator fails its poll (Home Assistant's log); the repairs stay as they were |
| A problem of an unknown source | Shown with the general text; a warning in Home Assistant's log |

## Open

- Nothing. (2026-12-12: the source `routines` was unknown to the integration and showed with the general text; the
  integration learned it, `routines_problem`.)

## Steps

1. **As built** (described 2026-12-12). No scenarios of its own: each problem is tested where it is raised, the
   integration's side in its pytest (`tests/ha`).
