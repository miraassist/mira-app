# Language – spec

Status 2026-10-16: built in 0.6.14. Applies to all channels. 2026-12-14: what the model reads follows the turn,
identifiers instead of words ([Languages and countries](i18n.md)). 2026-12-02: the overview "Where Mira depends on the
language" added. See also [Context](context.md) and [Messages](messages.md).

## Principle

Mira speaks the language that is spoken. In the house, it is not "the house" that has a language, but each conversation. There is no separate setting for the language.

The language determines Mira's own texts: her rules and the channel style in the prompt, fixed sentences ("Übrigens: …", hints), announcements and what she writes on her own. That she answers in the language in which she is addressed is governed, as before, by a line in her rules. When the language came with the request (the Assist pipeline's), the turn also names it right before the message ("Reply in English."): the rule sits early, before the persona, the house, the skills and the memories, which may all be in the house's other language, and with only the short request at the end the model kept to that language (2026-10-26, an English quiz in a German house). Without a language from the request (Telegram) nothing is named, so a person can switch by writing in another language.

## Which language when

| When | Language |
|---|---|
| **Conversation** (satellite, chat of the HA app) | the language HA sends with the request (that of the Assist pipeline) |
| **Announcement at a satellite** | the language last spoken at this satellite |
| **Message to a person** (channels, escalation, Telegram) | the language this person last spoke |
| **everything without satellite and person** (condensing the house profile, judgments of tasks) | the language last spoken at all |
| **never spoken yet** (first start) | HA's server language (Settings → System → General) |

- **Telegram** has no pipeline. A conversation there takes the person's last spoken language.
- **A language Mira does not speak** (decided 2026-11-05, [Silent fallbacks](fallbacks.md), row 8): sent by Home
  Assistant with a turn, the person's last language is taken; as HA's server language, German. An unreadable server
  language is German until it can be read. Each case has its log line.
- **The person is only known if they are unambiguous**: via Telegram, in the chat of the HA app, at the satellite by the "alone at home" rule. No further recognition logic is added.
- The service reads the server language via HA's WebSocket (`get_config`), without admin rights.

## Last spoken: persistent

Sessions expire and are deleted. The last spoken language is therefore **stored separately** and survives that:
- per satellite,
- per person,
- overall.

Every turn with a language from HA updates the three entries, as far as satellite and person are known.

## What changes

- `prompt.language` no longer exists. Mira runs only with HA; there is no need to set a language.
- The prompt has its own fixed beginning per language. With a local model, a switch between languages breaks the cache; with one language in the house nothing changes.
- What is stored stays in the language in which it was created: facts, message texts. The model rephrases an announcement anyway, in the language of the announcement.

## What only the model reads

Since 2026-12-14 ([Languages and countries](i18n.md), decision 12) what the model reads in a turn follows the turn's
language too: the descriptions of Mira's tools and of the skills' tools, the texts tools return, the guard's
question, the answers of thread finishers, a skill's texts. What runs without a turn (a job, the assessment of a
task) takes the language of whom it is for: the person's, else the language last spoken in the house. Without a
language in the context the language at Mira's start holds, so a house that stays in one language gets the same
texts as before. What the human hears or reads follows the conversation, the room or the person, as before: the
prompt (rules, channel style, examples, hints in the turn), fixed sentences, announcements, reminders, the text on
the screen.

A house where two people regularly speak different languages breaks a local model's prompt cache on each change,
as the prompt's own beginning per language does already; mitigating that is the house's (decision 12 there).

## Where Mira depends on the language

Mira speaks German and English (`i18n.All`), nothing else; a language outside it is handled as under "Which language
when". Mira is not built for any language: what a language needs lives in the places below, each in its own way. A
new place that depends on the language is added to this table when it is built. A third language means going through
every row.

| What | Where | How it is held | What a third language needs |
|---|---|---|---|
| **Mira's own texts**: answers, announcements, fixed sentences, the prompt's rules and channel style, tool descriptions and the texts tools return | about 40 packages, each a `catalog` of type `map[i18n.Lang]texts` (mostly `texts.go`), read by `i18n.Pick`; the prompt in `internal/prompt` | one entry per language; `i18n.Missing` in each package's tests names a text missing in one language; a language without an entry gets German | an entry in every catalog; the tests name what is missing |
| **Prompts for a model of Mira's own** that runs without a conversation: the mail calendar's reading and matching, the inbox's reading | `internal/mailcal/texts.go`, `internal/inbox/texts.go` | in the package's catalog, in the house's language; the prompt asks for the texts a person reads (an entry's title and details, the inbox's summary and lines) in that language. The skill's own instructions in it (`mail.extract`, `inbox.extract`) stay as the skill writes them | an entry in both catalogs |
| **Dates, times and numbers written out** | `i18n.FormatTime`, `i18n.FormatDate` (weekday and month names, "Uhr"); the calculator's decimal comma (`calc.Format`); amounts on the shopping list (`mealplan.itemText`); weekday names in `internal/calc` and `internal/mealplan` | names per language; the comma for every language but English | the names and the decimal mark |
| **Words read in code** from what people say | the plain yes before a critical action (`tools/affirm.go`), one list per language, the turn's ([Languages and countries](i18n.md), decision 18); the confirmation of `mira memory` (`cmd/mira/memory.go`). What the model writes as a tool's argument is an identifier, no word (`+1`, `fri`, `yes`) | a list per language; a test names a language without one | a list |
| **Names Mira looks for in Home Assistant** | the meal plan's calendar ("Essensplan", "Meal plan") and its lines ("Rezept:"/"Recipe:", "Portionen:"/"Portions:"), the default shopping list ("Einkaufsliste") (`internal/mealplan`) | a list of both names; written in the house's language | the names added |
| **Mira's labels in Home Assistant** ("Mira: nachfragen", "Mira: Wecker" …) | the integration's `labels.py`; the service knows them by id | name and description per language, set in Home Assistant's language | an entry per label |
| **Recipes** | chefkoch.de (`mealplan/chefkoch.go`): its product groups, staples and unit forms | German only; another site's recipe goes to a model | a reader for a site in that language, or the model |
| **Sentences to enrol a voice** | `ui/voice.go` (`enrollSentences`) | a list per language | a list |
| **Mira's pages** | `internal/ui/index.html` (`I18N`) and `js/app.js` (`T`) | a table per language; the page takes Home Assistant's language (outside it the visitor's choice or the browser's), English for any other | a table |
| **The integration's texts** (setup, options, repairs, services) | `strings.json`, `translations/de.json` and `en.json` in miraassist/mira | Home Assistant's own translation files | a file |
| **Skills** | `skills/*/SKILL.md` in German; `SKILL.en.md` for every bundled skill, with every text ([Languages and countries](i18n.md), decisions 6 to 11) | the German skill, a translation of its texts beside it; a test names a text missing in English | a translation per skill |
| **The guide** | `docs/guide/de.md`, `en.md` | one file per language | a file |
| **Evals** | `evals/scenarios` | German only | scenarios in that language, where it matters |

## Deliberately not

- **The language from a person's HA profile**: it is in HA's user data, which Mira's HA user may not read for others. What someone last spoke is closer anyway.
- **Looking up the pipeline per satellite**: the language last spoken there is enough.
- **A setting for it.**
