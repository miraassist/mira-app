# Skills in several languages

Status 2026-12-14: built, and carried on by [Languages and countries](i18n.md), which decides what this spec left
open: a translation carries every text of a skill (its decisions 6 to 11, steps 1 to 4), the skills view shows them
in the page's language (step 3), and a skill bound to a country says `countries`, not `languages` (decisions 16, 17;
step 8). First step built 2026-10-26: a translation's description and guide, in `skill_open`, `thread_start` and a
thread's context; question 1 decided (A); later the chapter and the random axes ([Random pick](random-pick.md)).
Every bundled skill has a complete English translation (`SKILL.en.md`, from issue #14). Where this spec and i18n.md
differ, i18n.md holds. See also [Language](language.md) (which language Mira speaks when)
and the guide, "Eigenen Skill erstellen"; every place where Mira depends on the language: [Language](language.md),
Where Mira depends on the language.

## Goal

Mira speaks the language that is spoken (language.md), but every skill is written in German. An English-speaking
household gets German skill descriptions in the prompt, in the skills view and in Home Assistant's repairs, and the
model has to translate the guide while it works. A skill should be able to bring its texts in further languages,
without copying the whole skill.

## Two kinds of content

A skill has parts that are the same in every language, and texts:

| Same in every language (the skill's **metadata**) | Depends on the language (its **texts**) |
|---|---|
| name, settings' names, `required`, `secret`, `chapter` (the key of the guide's chapter about the skill, linked on Mira's page; [i18n](i18n.md), decision 23) | description |
| schedules: `cron`, `per_person` | the guide (the Markdown body) |
| target: fields' names, `check`, `enum`, `optional`, `agent`, `input`; finish and undo with their data; `confirm`, `timeout`, `plan` | settings' and fields' descriptions |
| mail, MCP server, privacy | schedules' `task` texts |
| agents: name, model, context, tools, rights, `conversation`, `max_rounds`, schemas | agents' `description` and `instructions` |

Copying a skill per language (`skills/de/…`, `skills/en/…`) would copy the metadata too; the copies drift apart as
soon as one changes a time or an action in one of them. One file with both languages mixed was rejected as hard to
read.

## A translation file next to the skill

- `skills/termin/SKILL.md` stays the whole skill: metadata and texts in its **own language** (`metadata.mira.language`,
  German if not said).
- `skills/termin/SKILL.en.md` holds **only texts**: frontmatter with the translated texts by key, and the translated
  guide as its body.

  ```markdown
  ---
  description: Add an event to a calendar ("Put the dentist in for Friday at 3 pm", …).
  settings:
    calendar: { description: The calendar … }
  target:
    fields:
      title: { label: Title, description: The event's title, short, e.g. Dentist }
      start: { description: … }
  schedules:
    - task: >-
        …
  agents:
    kochen.rezept: { description: …, instructions: … }
  ---
  # Adding an event
  …
  ```

- **Keys** are those of `SKILL.md`: settings and fields by name, agents by name, schedules by their order.
- **Placeholders** (`{{ calendar }}`, `{{ person }}`) work in the translation as in the skill.
- **What a translation may not do:** change metadata. A key that is not a text (`cron`, `action`, `tools`, …), or a
  setting, field, agent or schedule that `SKILL.md` does not have, is a problem of the skill, shown under Repairs; the
  skill starts with its own language for that language.

## Which text when

- The skill's texts follow the **language of the turn** (language.md): a conversation in English gets the English
  description in the prefix and the English guide on `skill_open`; a schedule runs in the language last spoken in
  the house (or per person, for `per_person`), as Mira's own texts do.
- **Without a translation** for that language the skill's own texts apply. A skill without any translation works as
  today.
- **Mixed is fine:** a key the translation leaves out keeps the skill's own text; a translation may cover the
  description and the guide only.
- The skills view on Mira's page shows the texts in the page's language.

## Skills that belong to a country

Some skills depend not on text but on a country: `ferien` (German states, German school holidays), `warnungen` (NINA,
German district keys), `nachrichten` (tagesschau.de), `fussball` (mostly German leagues). A translation does not
make them fit elsewhere; their settings and interfaces would be different.

- Replaced 2026-12-14 by `metadata.mira.countries: [DE]` ([Languages and countries](i18n.md), decision 16): the bond is
  a country, not a language; in a house of another country the skills view shows the skill as "only for Germany",
  and it can still be switched on.
- A counterpart with other sources is a **skill of its own** (news from the BBC), with its own metadata and
  `countries` (decision 17 there).

**The rule:** only the text differs, even if it names another source (a recipe site in English for `kochen`) → a
translation. Settings, schedules, actions or interfaces differ → a skill of its own.

## Built (first step, 2026-10-26)

- **The skill's own language** is `metadata.mira.language` (decided: A), German if not said; a language Mira does
  not speak is a problem of the skill. A skill written only in English says `language: en`; a German translation of
  it would be `SKILL.de.md`.
- A translation `SKILL.<lang>.md` carries for now its `description` and the guide (its body); other keys are not read
  yet. Placeholders are filled as in the skill. A translation that cannot be read is a problem of the skill (stricter
  than "starts with its own language" above, for now).
- The texts follow the turn's language where the model meets them: the skill list in `skill_open`, the target list
  in `thread_start` (both built per turn's language now, not once at the start; the prefix differs per language
  anyway), the guide on `skill_open`, at a thread's start and in every later turn of a plan's thread.
- Not yet: schedules (they run with the skill's own texts), the skills view, `languages`.

## Open questions

1. ~~**The skill's own language**~~: decided A, see above.
2. ~~**Schedules by order**~~: settled by [Languages and countries](i18n.md), decision 9: a translation names a job
   template by its name; the old `schedules` list is not translated.
3. ~~**Which skills first:** the ones that fit everywhere (termin, termin-absagen, wecker, todo, merken, aufgabe,
   kochen, geschichte, quiz, vokabeln, briefing, abfall, paperless).~~ All of them, 2026-12-14.
4. ~~**`languages` on the built-in skills**~~: settled by [Languages and countries](i18n.md), decision 16 and step 8:
   `countries: [DE]` on the bundled skills bound to Germany.
