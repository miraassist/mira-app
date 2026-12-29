# Memory – Spec

Status 2026-12-12: describes the building block as built (since 0.5.7, [Users](users.md)); no new function. Written
so that a new feature finds it as one block ([Building blocks](building-blocks.md)).

## Goal

Mira remembers what the house and each person tell her ("Der Schlüssel für den Keller hängt im Flur", "Ich mag keine
Pilze") and uses it in every turn and wherever a model judges for someone. A feature that keeps something a person
said, or needs what Mira knows of someone, uses this block instead of a store of its own.

## The building blocks it hangs on

- **The store** ([Database](../database.md)): the tables `memory_facts` (with its full-text index) and
  `memory_profiles`.
- **The prompt's layers** ([Context](context.md)): the house's profile in the cached prefix, the speaker's profile and
  the matching facts in the turn.
- **A scheduled job of Mira's own** ([Schedules](schedules.md)): the nightly compaction.
- **Persons** ([Users](users.md)): whose memory a turn sees is whose the turn is.

## What it is

| Part | What | Where |
|---|---|---|
| **Fact** | One thing in a memory: its text, tags, its **owner** (`house` or a person's key), its **author** (who said it: a person, `area:<id>` for someone unknown at a satellite, `mira` for what Mira concluded herself), its **certainty** (`certain`, or `presumed` for one of Mira's presumptions, marked "(Vermutung)" wherever a model reads it: [Getting to know](getting-to-know.md)) and its channel | table `memory_facts`, `store.Fact` |
| **Memory** | All facts of one owner: the house's, and one per person | `store.SaveFact`, `SearchFacts`, `AllFacts`, `DeleteFact` |
| **Memory profile** | The nightly summary of one memory, written by a model from its facts | table `memory_profiles`, `internal/profile` (agent `profile.compact`) |

## The rules

1. **Nobody writes into someone else's memory** ([Users](users.md)): `memory_save` writes into the speaker's memory,
   or the house's (`house: true`, or when the speaker is not known). "Merk dir für Ben …" becomes a message to Ben.
2. **A turn reads the house's memory and the speaker's** (`store.Owners`): an unknown speaker only the house's.
   `memory_forget` takes back only what the turn may read.
3. **What the model sees of it** ([Context](context.md)):
   - the **house's profile** in the cached prefix (layer 1), the same for every turn;
   - the **speaker's profile** in the turn, cut to `memory.max_profile_chars` (2,000);
   - up to `memory.max_facts_in_layer` (8) **facts** that match the turn's words (full-text search over words of four
     letters or more, filler words left out: an unrelated fact is worse than none).
4. **The profiles change at most once a night**: the job (`memory.profile_schedule`, 03:30) compacts each memory that
   has facts; a profile is replaced only when the text differs, so the cached prefix breaks at most once. The page can
   start it now (`POST /v1/ui/memory/compact`).
5. **After third-party text, keeping asks first**: `memory_save` is a tool that keeps what the model says
   (`AskAfterWeb`), so with a web page or a mail in the turn or its history the guard asks before it saves; so do
   `memory_forget` and the thread `merken` ([The third-party mark](third-party-mark.md), decisions 9 and 10).

## How a feature uses it

| To … | Use |
|---|---|
| keep what a person says, in a turn | the tool `memory_save` (the model calls it) |
| keep it at the end of a thread that collected it | the finisher `memory.save` (the target's field `fact`; the skill `merken`) |
| find what Mira knows on a matter, in a turn | the tool `memory_search` (up to 10 facts of the owners the turn may read) |
| judge for a person in the background (a task's assessment, a job) | the owner's profile and `SearchFacts` with the owner only, as `tasks.assess` does |
| show, change or forget facts | Mira's page, tab Gedächtnis (`/v1/ui/memory`) |
| move the memory as a file | [Memory as a file](memory-file.md) (`internal/memfile`) |
| start an eval with facts | the eval reset's `facts` ([Evals](evals.md)) |

Not for: a skill's own state (a list, a plan): that is the skill's thread, Home Assistant's to-do list or calendar.

## When something fails

| Fails | Who learns of it |
|---|---|
| `memory_save` or `memory_forget` cannot write | The tool's error to the model, which says so |
| The search of a turn's facts fails | A warning; the turn goes on without facts |
| A person's profile cannot be read | A warning naming the person; the turn goes on without it |
| The nightly compaction fails for an owner | The job's error naming the owner; the old profile stays; the others are compacted |

## Steps

1. **As built** (described 2026-12-12). No scenarios of its own: the rules are tested where they were built
   ([Users](users.md), [Context](context.md), [Memory as a file](memory-file.md)).
