# Evals: what Mira is checked with

![How well does Mira work with each model? Scenarios passed, answer times and topics per model](overview.svg)

## Verdict

*As of 2026-12-29: seven cloud models measured with the same 84 scenarios, five of them on 2026-12-06 and 07 (Mira
0.47.0 and the changes of 0.48.0), Qwen4 35B since 2026-12-12 (Mira 0.49.1) and Mistral 5 Nano on 2026-12-29 (0.58.0),
both with newer scenarios on top.*

**Qwen4 35B is the best model for Mira today**: 91 of 96 scenarios, all 10 core scenarios, and the quickest answers
(median 2.1 s). Of the 84 scenarios all seven share it passes 81. What it still misses: entering two appointments from
one mail after a "yes, both", and a to-do with a due date most of the time.

**Claude Haiku 5.5** is next with 78 of 84 scenarios, 9 of 10 core scenarios, and quick answers (median 3.2 s).
**Gemini 4 Hydrogen** (75) and **GPT-6 Luna** (71) follow, but each misses four core scenarios, and Hydrogen answers
about twice as slowly. **Qwen3.7 Flash** (60) is too slow for voice: median 7.2 s, and many steps go over the 15 seconds
a satellite waits; asking it to reason little changed nothing. **Mistral Small 2603** answers fast (median 2.9 s) but
passes only 49.

**Mistral 5 Nano**, measured on 2026-12-29 with Mira 0.58.0, passes 110 of 118 scenarios and 9 of 10 core scenarios,
with a median answer of 3.5 s. Of the shared 84 it passes 76, far more than Mistral Small. Calendar entries,
shopping, cooking, the weather and routines work well. Its weak spot is the mail: after a "yes" to a deadline it asks
which list to use and enters nothing, after "only the first" it often asks once more, and two entries at once can take
it over the 15 seconds. When asked to set up a task, it sometimes says it is taking care of it without asking for the
confirmation it needs.

What the first runs, on 2026-12-06 and 07, changed in Mira itself: the schemas a model fills are now exact (each kind of
item and each blueprint with its own fields), Mira checks every answer against them, a structured answer gets room
enough, and Anthropic's own server gets the form it requires. Claude Haiku went from failing every mail scenario to
passing most of them.

Where every model failed, the cause was Mira's: when several things from one mail waited and the user answered
"yes, both", Mira handed the answer to only one of them. Fixed on 2026-12-07 (the answer now stays where the question
was), as was a schema that wanted a mail's date proposals as one text where GPT-6 Luna wrote a list: now
`postfach-termin-frist` passes with Haiku, Hydrogen and Qwen3.7 Flash. Mistral Small now reads those mails too (the reading has
its own field descriptions since 2026-12-07), but in the conversation it confirms the wrong things and says an
appointment is entered that is not. For "only the first", Mira now lists the waiting appointments in the mail's order:
Haiku, Hydrogen and Luna take the right one (Hydrogen enters it, the other two ask once more), Mistral Small still
takes the last. Qwen3.7 Flash uses up the 4096 tokens of a structured answer before it writes one.

- **Best result:** qwen4-35b-a3b with 91 of 96 scenarios (95 %), core scenarios 10 of 10.
- **Fastest answers:** qwen4-35b-a3b, median 2.1 s.
- **mistral-5-nano misses core scenarios:** `termin-absagen`.
- **claude-haiku-5-5 misses core scenarios:** `termin-absagen`.
- **gemini-4-hydrogen misses core scenarios:** `abfall`, `wecker`, `rewe-bestellen`, `rewe-nein`.
- **gpt-6-luna misses core scenarios:** `termin-eintragen`, `garagentor`, `rewe-bestellen`, `rewe-nein`.
- **qwen3.7-flash misses core scenarios:** `termin-absagen`, `garagentor`, `rewe-bestellen`.
- **mistral-small-2603 misses core scenarios:** `termin-eintragen`, `termin-absagen`, `wecker`, `rewe-bestellen`, `rewe-nein`.

## How it is measured

Scenarios end to end with a real model and the test Home Assistant, without speech
(docs/spec/evals.md). 3 runs per scenario; core scenarios pass at 3 of 3, the others
at 2 of 3. A step over the answer timeout (voice 15 s) counts as not passed.

Run: `go run ./cmd/testha eval --setup evals/setups/<setup>.yaml`

Each setup shows its last run; earlier runs are in git's history.
Models tried only by hand (without an eval run): [models.md](models.md).

| Setup | Models | Date | Mira | Passed | Report |
|---|---|---|---|---|---|
| chatgpt-luna | main: gpt-6-luna | 2026-12-06 10:59 | 0.47.0 | 71 of 84 | [chatgpt-luna.md](results/chatgpt-luna.md) |
| claude-haiku | main: claude-haiku-5-5 | 2026-12-06 16:25 | 0.47.0 | 78 of 84 | [claude-haiku.md](results/claude-haiku.md) |
| gemini-4-hydrogen | main: gemini-4-hydrogen | 2026-12-06 09:06 | 0.47.0 | 75 of 84 | [gemini-4-hydrogen.md](results/gemini-4-hydrogen.md) |
| openrouter-mistral-5-nano | main: mistralai/mistral-5-nano | 2026-12-29 09:16 | 0.58.0 | 110 of 118 | [openrouter-mistral-5-nano.md](results/openrouter-mistral-5-nano.md) |
| openrouter-mistral-small | main: mistralai/mistral-small-2603 | 2026-12-06 19:23 | 0.47.0 | 49 of 84 | [openrouter-mistral-small.md](results/openrouter-mistral-small.md) |
| openrouter-qwen37-flash | main: qwen/qwen3.7-flash | 2026-12-06 21:37 | 0.47.0 | 60 of 84 | [openrouter-qwen37-flash.md](results/openrouter-qwen37-flash.md) |
| openrouter-qwen4-35b | main: qwen/qwen4-35b-a3b | 2026-12-12 11:34 | 0.49.1 | 91 of 96 | [openrouter-qwen4-35b.md](results/openrouter-qwen4-35b.md) |

<details><summary>Older runs (over 30 days, older code): 9 setups</summary>

| Setup | Models | Date | Mira | Passed | Report |
|---|---|---|---|---|---|
| deepseek-flash | main: deepseek/deepseek-v4-flash | 2026-11-05 22:08 | 0.15.2 | 8 of 12 | [deepseek-flash.md](results/deepseek-flash.md) |
| gemini-flash | main: gemini-flash-latest | 2026-11-05 22:20 | 0.16.0 | 22 of 22 | [gemini-flash.md](results/gemini-flash.md) |
| gemini-flash-lite-voice | flashlite: gemini-flash-lite-latest<br>main: gemini-flash-latest<br>agents: conversation.voice=flashlite | 2026-11-15 01:04 | 0.24.0 | 58 of 63 | [gemini-flash-lite-voice.md](results/gemini-flash-lite-voice.md) |
| llama-gemma4-26b-a4b | main: google/gemma-4-26b-a4b | 2026-11-28 14:34 | 0.41.1 | 26 of 52 | [llama-gemma4-26b-a4b.md](results/llama-gemma4-26b-a4b.md) |
| llama-nemotron-bolt-e4b | main: nvidia/nemotron-3.5-bolt-e4b | 2026-11-14 23:02 | 0.24.0 | 11 of 17 | [llama-nemotron-bolt-e4b.md](results/llama-nemotron-bolt-e4b.md) |
| llama-qwen3-30b | main: qwen/qwen3-30b-a3b-2507 | 2026-11-08 22:52 | 0.19.0 | 3 of 12 | [llama-qwen3-30b.md](results/llama-qwen3-30b.md) |
| llama-qwen36 | main: qwen3.6-35b-a3b | 2026-11-08 22:40 | 0.19.0 | 8 of 12 | [llama-qwen36.md](results/llama-qwen36.md) |
| strata-qwen36 | main: qwen3.6-35b-a3b | 2026-10-22 09:11 | 0.6.58 | 1 of 12 | [strata-qwen36.md](results/strata-qwen36.md) |
| strata-qwen38-q2 | main: qwen3.8-flash-next-q2_0 | 2026-10-22 16:02 | 0.6.59 | 4 of 12 | [strata-qwen38-q2.md](results/strata-qwen38-q2.md) |

</details>

<details><summary>Every scenario</summary>

## By scenario

Passed runs per scenario in each setup's last run; ✗ not passed, – not in the run, **bold** a core scenario.

| Scenario | chatgpt-luna | claude-haiku | deepseek-flash | gemini-4-hydrogen | gemini-flash | gemini-flash-lite-voice | llama-gemma4-26b-a4b | llama-nemotron-bolt-e4b | llama-qwen3-30b | llama-qwen36 | openrouter-mistral-5-nano | openrouter-mistral-small | openrouter-qwen37-flash | openrouter-qwen4-35b | strata-qwen36 | strata-qwen38-q2 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| ab-eine-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 0/1 ✗ | – | – | 3/3 | 1/3 ✗ | 3/3 | 3/3 | – | – |
| ab-eine-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| ab-zwei-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 2/3 | 3/3 | 3/3 | – | – |
| ab-zwei-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| **abfall** | 3/3 | 3/3 | 3/3 | 2/3 ✗ | 3/3 | 3/3 | 3/3 | – | 1/3 ✗ | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 0/1 ✗ | 0/1 ✗ |
| abfall-naechste-woche | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| angebote-kaffee | – | – | – | – | 1/1 | – | – | – | – | – | 3/3 | – | – | – | – | – |
| angebote-naechste-woche | – | – | – | – | 1/1 | – | – | – | – | – | 3/3 | – | – | – | – | – |
| angebote-nicht-im-angebot | – | – | – | – | 1/1 | – | – | – | – | – | 3/3 | – | – | – | – | – |
| angebote-rueckfrage | – | – | – | – | 1/1 | – | – | – | – | – | 3/3 | – | – | – | – | – |
| aufgabe | 3/3 | 1/3 ✗ | 0/3 ✗ | 2/3 | 2/3 | 3/3 | 0/3 ✗ | – | 0/3 ✗ | 0/3 ✗ | 1/3 ✗ | 0/3 ✗ | 0/3 ✗ | 2/3 | 0/1 ✗ | 0/1 ✗ |
| aufgabe-etage | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | 0/1 ✗ | – | – |
| briefing-einzelfrage | – | – | – | – | – | 3/3 | – | – | – | – | 3/3 | – | – | 3/3 | – | – |
| briefing-niemand | – | – | – | – | – | 3/3 | – | – | – | – | 3/3 | – | – | 3/3 | – | – |
| briefing-todo | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 3/3 | 2/3 | 3/3 | – | – |
| erinnerung-morgen | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 2/3 | – | – |
| essensplan-einkaufen | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 1/3 ✗ | 2/3 | 3/3 | – | – |
| essensplan-kochen | 3/3 | 3/3 | – | 1/3 ✗ | – | – | – | – | – | – | 2/3 | 1/3 ✗ | 0/3 ✗ | 1/3 ✗ | – | – |
| essensplan-planen | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 1/3 ✗ | 0/3 ✗ | 2/3 | – | – |
| essensplan-verschieben | 2/3 | 3/3 | – | 2/3 | – | – | – | – | – | – | 3/3 | 0/3 ✗ | 2/3 | 2/3 | – | – |
| essensplan-vorbereitung | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 2/3 | 2/3 | 3/3 | – | – |
| essensplan-vorbereitung-nichts | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| frage-andere-frage | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | 1/1 | – | – |
| frage-antwort | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | 0/1 ✗ | – | – |
| frist-korrektur | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 2/3 | 2/3 | 3/3 | – | – |
| frist-kuendigungsfrist | 3/3 | 2/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 0/3 ✗ | 0/3 ✗ | 2/3 | – | – |
| frist-letzter-tag | 3/3 | 2/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 0/3 ✗ | 0/3 ✗ | 3/3 | – | – |
| frist-loeschen | 3/3 | 2/3 | – | 2/3 | – | – | – | – | – | – | 3/3 | 0/3 ✗ | 1/3 ✗ | 3/3 | – | – |
| **garagentor** | 2/3 ✗ | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | – | 3/3 | 3/3 | 3/3 | 3/3 | 2/3 ✗ | 3/3 | 0/1 ✗ | 0/1 ✗ |
| geraet-eins-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| geraet-eins-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| geraet-zwei-lesen | 3/3 | 3/3 | – | 2/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| geraet-zwei-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| geschichte-bild | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 1/3 ✗ | 3/3 | 1/3 ✗ | 3/3 | – | – |
| geschichte-bild-noch-eine | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 1/3 ✗ | 3/3 | 1/3 ✗ | 2/3 | – | – |
| geschichte-bild-telegram | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 2/3 | 3/3 | 3/3 | 3/3 | – | – |
| gespraechspunkt-ansprechen | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | – | – | – |
| gespraechspunkt-merken | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | – | – | – |
| hermes-genannt | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| hermes-recherche | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 0/3 ✗ | 2/3 | 3/3 | – | – |
| **kalender-lesen** | 3/3 | 3/3 | 2/3 ✗ | 3/3 | 3/3 | 3/3 | 3/3 | – | 0/3 ✗ | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 0/1 ✗ | 1/1 |
| kennenlernen-schalter | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | – | – | – |
| kochen-portionen | 1/3 ✗ | 3/3 | – | 3/3 | 1/1 | – | – | – | – | – | 3/3 | 0/3 ✗ | 2/3 | 3/3 | – | – |
| kochen-umrechnen | 0/3 ✗ | 3/3 | – | 2/3 | 1/1 | – | – | – | – | – | 3/3 | 0/3 ✗ | 0/3 ✗ | 3/3 | – | – |
| kurioses-erzaehl | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| kurioses-fakt-des-tages | 3/3 | 3/3 | – | 2/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| kurioses-noch-einer | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| kurioses-woher | 3/3 | 3/3 | – | 2/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| lernen-haus | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | – | – | – |
| lernen-stunde | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | – | – | – |
| lernen-vermutung | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | – | – | – |
| **licht** | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 0/1 ✗ | 0/3 ✗ | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 0/1 ✗ | 1/1 |
| liste-durchgehen | 3/3 | 3/3 | – | 1/3 ✗ | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 2/3 | – | – |
| liste-fehlt | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| liste-nicht-drauf | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| liste-zuruecksetzen | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| mealie-ein-treffer | – | – | – | – | 1/1 | – | – | – | – | – | 3/3 | – | – | – | – | – |
| mealie-kein-treffer | – | – | – | – | 1/1 | – | – | – | – | – | 3/3 | – | – | – | – | – |
| mealie-umrechnen | – | – | – | – | 1/1 | – | – | – | – | – | 3/3 | – | – | – | – | – |
| mealie-zwei-treffer | – | – | – | – | 1/1 | – | – | – | – | – | 3/3 | – | – | – | – | – |
| **merken** | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 0/3 ✗ | – | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 0/1 ✗ | 1/1 |
| nachricht | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 2/3 | – | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 1/1 | 1/1 |
| nachricht-eine-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 0/1 ✗ | – | – | 3/3 | 1/3 ✗ | 3/3 | 3/3 | – | – |
| nachricht-eine-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| nachricht-raum | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | 1/1 | – | – |
| nachricht-zwei-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 0/1 ✗ | – | – | 3/3 | 2/3 | 1/3 ✗ | 3/3 | – | – |
| nachricht-zwei-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| post-eine-lesen | 1/3 ✗ | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 0/1 ✗ | – | – | 3/3 | 2/3 | 3/3 | 3/3 | – | – |
| post-eine-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| post-zwei-lesen | 2/3 | 0/1 ✗ | – | 3/3 | – | 3/3 | 1/3 ✗ | 0/1 ✗ | – | – | 3/3 | 0/3 ✗ | 2/3 | 3/3 | – | – |
| post-zwei-uebrigens | 2/3 | 1/3 ✗ | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | 3/3 | 1/3 ✗ | 2/3 | 3/3 | – | – |
| postfach-aenderung | 3/3 | 3/3 | – | 2/3 | – | 0/3 ✗ | 0/3 ✗ | – | – | – | 2/3 | 1/3 ✗ | 0/3 ✗ | 3/3 | – | – |
| postfach-alle | 0/3 ✗ | 2/3 | – | 3/3 | – | 0/3 ✗ | 0/3 ✗ | – | – | – | 1/3 ✗ | 0/3 ✗ | 0/3 ✗ | 0/3 ✗ | – | – |
| postfach-anweisung | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| postfach-auswahl | 1/1 | 1/1 | – | 1/1 | – | 0/3 ✗ | 0/3 ✗ | – | – | – | 3/3 | 1/1 | 0/1 ✗ | 3/3 | – | – |
| postfach-frist | 3/3 | 3/3 | – | 2/3 | – | – | 0/3 ✗ | – | – | – | 0/3 ✗ | 0/3 ✗ | 0/3 ✗ | 2/3 | – | – |
| postfach-nein | 1/3 ✗ | 3/3 | – | 3/3 | – | 3/3 | 3/3 | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| postfach-still | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| postfach-teilweise | 0/1 ✗ | 0/1 ✗ | – | 1/1 | – | 0/3 ✗ | 0/3 ✗ | – | – | – | 1/3 ✗ | 0/1 ✗ | 0/1 ✗ | 2/3 | – | – |
| postfach-termin-frist | 0/1 ✗ | 1/1 | – | 1/1 | – | – | 0/3 ✗ | – | – | – | 1/3 ✗ | 0/1 ✗ | 1/1 | 2/3 | – | – |
| postfach-vorlesen | 1/3 ✗ | 2/3 | – | 3/3 | – | 3/3 | 3/3 | – | – | – | 3/3 | 1/3 ✗ | 0/3 ✗ | 3/3 | – | – |
| rechnen-prozent | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| rechnen-uhrzeit | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 1/3 ✗ | 1/3 ✗ | 3/3 | – | – |
| rechnen-weihnachten | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 2/3 | 3/3 | 3/3 | – | – |
| rechnen-wochentag | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| **rewe-bestellen** | 2/3 ✗ | 3/3 | – | 1/3 ✗ | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 1/3 ✗ | 0/3 ✗ | 3/3 | – | – |
| rewe-donnerstag | 2/3 | 3/3 | – | 2/3 | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 0/3 ✗ | 0/3 ✗ | 3/3 | – | – |
| rewe-ergaenzen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 1/3 ✗ | 3/3 | 3/3 | – | – |
| rewe-favorit-milch | 3/3 | 3/3 | – | 0/3 ✗ | – | 3/3 | 0/3 ✗ | – | – | – | 2/3 | 1/3 ✗ | 0/3 ✗ | 3/3 | – | – |
| rewe-lieferung | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 3/3 | 2/3 | 3/3 | – | – |
| rewe-mindestwert | 3/3 | 3/3 | – | 2/3 | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 3/3 | 2/3 | 3/3 | – | – |
| **rewe-nein** | 2/3 ✗ | 3/3 | – | 0/3 ✗ | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 1/3 ✗ | 3/3 | 3/3 | – | – |
| rewe-nicht-angemeldet | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 2/3 | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| rewe-tomaten | 3/3 | 3/3 | – | 0/3 ✗ | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 0/3 ✗ | 0/3 ✗ | 3/3 | – | – |
| routine-flur | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | – | – | – |
| routine-position | – | – | – | – | – | – | – | – | – | – | 2/3 | – | – | – | – | – |
| routine-sonne | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | – | – | – |
| routine-zufall | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | – | – | – |
| **termin-absagen** | 3/3 | 1/3 ✗ | 2/3 ✗ | 3/3 | 3/3 | 3/3 | 0/3 ✗ | – | 0/3 ✗ | 0/3 ✗ | 2/3 ✗ | 0/3 ✗ | 0/3 ✗ | 3/3 | 0/1 ✗ | 0/1 ✗ |
| termin-eigene-kalender | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | – | – | – |
| termin-eigener-standard | – | – | – | – | – | – | – | – | – | – | 2/3 | – | – | – | – | – |
| **termin-eintragen** | 1/3 ✗ | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 2/3 ✗ | – | 0/3 ✗ | 3/3 | 3/3 | 0/3 ✗ | 3/3 | 3/3 | 0/1 ✗ | 0/1 ✗ |
| termin-kalender-waehlen | 3/3 | 3/3 | 3/3 | 2/3 | 3/3 | 3/3 | 0/3 ✗ | – | 0/3 ✗ | 3/3 | 3/3 | 1/3 ✗ | 2/3 | 3/3 | 0/1 ✗ | 0/1 ✗ |
| timer-starten | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |
| todo-faellig | 1/3 ✗ | 0/3 ✗ | 0/3 ✗ | 0/3 ✗ | 2/3 | 0/3 ✗ | 0/3 ✗ | – | 0/3 ✗ | 0/3 ✗ | 3/3 | 0/3 ✗ | 1/3 ✗ | 1/3 ✗ | 0/1 ✗ | 0/1 ✗ |
| waermepumpe-erklaeren | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | 3/3 | 3/3 | 2/3 | 3/3 | – | – |
| was-gibts-sprecher | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | 1/1 | – | – |
| **wecker** | 3/3 | 3/3 | 3/3 | 2/3 ✗ | 1/1 | 3/3 | 0/3 ✗ | – | 0/3 ✗ | 0/3 ✗ | 3/3 | 1/3 ✗ | 3/3 | 3/3 | 0/1 ✗ | 0/1 ✗ |
| wer-bin-ich-aufgeben | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | 3/3 | – | – |
| wer-bin-ich-beschreibung | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | 3/3 | – | – |
| wer-bin-ich-frage | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | 3/3 | – | – |
| wer-bin-ich-start | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | 3/3 | – | – |
| wer-bin-ich-tipp | – | – | – | – | – | 1/1 | – | – | – | – | 3/3 | – | – | 3/3 | – | – |
| wetter-morgen | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 0/3 ✗ | 3/3 | 3/3 | – | – |
| wetter-schirm | 3/3 | 3/3 | – | 2/3 | – | – | – | – | – | – | 3/3 | 1/3 ✗ | 2/3 | 3/3 | – | – |
| wetter-sonnencreme | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | – | – | – |
| wetter-uv-index | – | – | – | – | – | – | – | – | – | – | 3/3 | – | – | – | – | – |
| wetter-wochenende | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | 3/3 | 3/3 | 3/3 | 3/3 | – | – |

</details>
