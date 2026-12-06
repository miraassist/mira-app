# Evals: what Mira is checked with

Scenarios end to end with a real model and the test Home Assistant, without speech
(docs/spec/evals.md). 3 runs per scenario; core scenarios pass at 3 of 3, the others
at 2 of 3. A step over the answer timeout (voice 15 s) counts as not passed.

Run: `go run ./cmd/testha eval --setup evals/setups/<setup>.yaml`

Each setup shows its last run; earlier runs are in git's history.
Models tried only by hand (without an eval run): [models.md](models.md).

| Setup | Models | Date | Mira | Passed | Report |
|---|---|---|---|---|---|
| chatgpt-luna | main: gpt-6-luna | 2026-12-06 10:59 | 0.47.0 | 72 of 84 | [chatgpt-luna.md](results/chatgpt-luna.md) |
| claude-haiku | main: claude-haiku-5-5 | 2026-12-06 16:25 | 0.47.0 | 78 of 84 | [claude-haiku.md](results/claude-haiku.md) |
| deepseek-flash | main: deepseek/deepseek-v4-flash | 2026-11-05 22:08 | 0.15.2 | 8 of 12 | [deepseek-flash.md](results/deepseek-flash.md) |
| gemini-4-hydrogen | main: gemini-4-hydrogen | 2026-12-06 09:06 | 0.47.0 | 72 of 84 | [gemini-4-hydrogen.md](results/gemini-4-hydrogen.md) |
| gemini-flash | main: gemini-flash-latest | 2026-11-05 22:20 | 0.16.0 | 14 of 14 | [gemini-flash.md](results/gemini-flash.md) |
| gemini-flash-lite-voice | flashlite: gemini-flash-lite-latest<br>main: gemini-flash-latest<br>agents: conversation.voice=flashlite | 2026-11-15 01:04 | 0.24.0 | 43 of 49 | [gemini-flash-lite-voice.md](results/gemini-flash-lite-voice.md) |
| llama-gemma4-26b-a4b | main: google/gemma-4-26b-a4b | 2026-11-28 14:34 | 0.41.1 | 26 of 52 | [llama-gemma4-26b-a4b.md](results/llama-gemma4-26b-a4b.md) |
| llama-nemotron-bolt-e4b | main: nvidia/nemotron-3.5-bolt-e4b | 2026-11-14 23:02 | 0.24.0 | 11 of 17 | [llama-nemotron-bolt-e4b.md](results/llama-nemotron-bolt-e4b.md) |
| llama-qwen3-30b | main: qwen/qwen3-30b-a3b-2507 | 2026-11-08 22:52 | 0.19.0 | 3 of 12 | [llama-qwen3-30b.md](results/llama-qwen3-30b.md) |
| llama-qwen36 | main: qwen3.6-35b-a3b | 2026-11-08 22:40 | 0.19.0 | 8 of 12 | [llama-qwen36.md](results/llama-qwen36.md) |
| strata-qwen36 | main: qwen3.6-35b-a3b | 2026-10-22 09:11 | 0.6.58 | 1 of 12 | [strata-qwen36.md](results/strata-qwen36.md) |
| strata-qwen38-q2 | main: qwen3.8-flash-next-q2_0 | 2026-10-22 16:02 | 0.6.59 | 4 of 12 | [strata-qwen38-q2.md](results/strata-qwen38-q2.md) |

## By scenario

Passed runs per scenario in each setup's last run; ✗ not passed, – not in the run, **bold** a core scenario.

| Scenario | chatgpt-luna | claude-haiku | deepseek-flash | gemini-4-hydrogen | gemini-flash | gemini-flash-lite-voice | llama-gemma4-26b-a4b | llama-nemotron-bolt-e4b | llama-qwen3-30b | llama-qwen36 | strata-qwen36 | strata-qwen38-q2 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| ab-eine-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 0/1 ✗ | – | – | – | – |
| ab-eine-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| ab-zwei-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| ab-zwei-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| **abfall** | 3/3 | 3/3 | 3/3 | 2/3 ✗ | 3/3 | 3/3 | 3/3 | – | 1/3 ✗ | 3/3 | 0/1 ✗ | 0/1 ✗ |
| abfall-naechste-woche | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| aufgabe | 3/3 | 1/3 ✗ | 0/3 ✗ | 2/3 | 2/3 | 3/3 | 0/3 ✗ | – | 0/3 ✗ | 0/3 ✗ | 0/1 ✗ | 0/1 ✗ |
| briefing-todo | 3/3 | 3/3 | – | 3/3 | – | – | 0/3 ✗ | – | – | – | – | – |
| erinnerung-morgen | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| essensplan-einkaufen | 0/3 ✗ | 0/3 ✗ | – | 0/3 ✗ | – | – | – | – | – | – | – | – |
| essensplan-kochen | 3/3 | 3/3 | – | 1/3 ✗ | – | – | – | – | – | – | – | – |
| essensplan-planen | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| essensplan-verschieben | 2/3 | 3/3 | – | 2/3 | – | – | – | – | – | – | – | – |
| essensplan-vorbereitung | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| essensplan-vorbereitung-nichts | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| frist-korrektur | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| frist-kuendigungsfrist | 3/3 | 2/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| frist-letzter-tag | 3/3 | 2/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| frist-loeschen | 3/3 | 2/3 | – | 2/3 | – | – | – | – | – | – | – | – |
| **garagentor** | 2/3 ✗ | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | – | 3/3 | 3/3 | 0/1 ✗ | 0/1 ✗ |
| geraet-eins-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| geraet-eins-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| geraet-zwei-lesen | 3/3 | 3/3 | – | 2/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| geraet-zwei-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| geschichte-bild | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| geschichte-bild-noch-eine | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| geschichte-bild-telegram | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| hermes-genannt | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| hermes-recherche | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| **kalender-lesen** | 3/3 | 3/3 | 2/3 ✗ | 3/3 | 3/3 | 0/3 ✗ | 3/3 | – | 0/3 ✗ | 3/3 | 0/1 ✗ | 1/1 |
| kochen-portionen | 1/3 ✗ | 3/3 | – | 3/3 | 1/1 | – | – | – | – | – | – | – |
| kochen-umrechnen | 0/3 ✗ | 3/3 | – | 2/3 | 1/1 | – | – | – | – | – | – | – |
| kurioses-erzaehl | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| kurioses-fakt-des-tages | 3/3 | 3/3 | – | 2/3 | – | – | – | – | – | – | – | – |
| kurioses-noch-einer | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| kurioses-woher | 3/3 | 3/3 | – | 2/3 | – | – | – | – | – | – | – | – |
| **licht** | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 0/1 ✗ | 0/3 ✗ | 3/3 | 0/1 ✗ | 1/1 |
| liste-durchgehen | 3/3 | 3/3 | – | 1/3 ✗ | – | – | – | – | – | – | – | – |
| liste-fehlt | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | – | – | – | – | – |
| liste-nicht-drauf | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| liste-zuruecksetzen | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| **merken** | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 0/3 ✗ | – | 3/3 | 3/3 | 0/1 ✗ | 1/1 |
| nachricht | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 2/3 | – | 3/3 | 3/3 | 1/1 | 1/1 |
| nachricht-eine-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 0/1 ✗ | – | – | – | – |
| nachricht-eine-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| nachricht-zwei-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 0/1 ✗ | – | – | – | – |
| nachricht-zwei-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| post-eine-lesen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 0/1 ✗ | – | – | – | – |
| post-eine-uebrigens | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| post-zwei-lesen | 3/3 | 2/3 | – | 3/3 | – | 3/3 | 1/3 ✗ | 0/1 ✗ | – | – | – | – |
| post-zwei-uebrigens | 2/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | 1/1 | – | – | – | – |
| postfach-aenderung | 2/3 | 3/3 | – | 3/3 | – | 0/3 ✗ | 0/3 ✗ | – | – | – | – | – |
| postfach-alle | 0/3 ✗ | 3/3 | – | 3/3 | – | 0/3 ✗ | 0/3 ✗ | – | – | – | – | – |
| postfach-anweisung | 2/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | – | – | – | – | – |
| postfach-auswahl | 2/3 | 3/3 | – | 3/3 | – | 0/3 ✗ | 0/3 ✗ | – | – | – | – | – |
| postfach-frist | 2/3 | 3/3 | – | 3/3 | – | – | 0/3 ✗ | – | – | – | – | – |
| postfach-nein | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | – | – | – | – | – |
| postfach-still | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 3/3 | – | – | – | – | – |
| postfach-teilweise | 0/3 ✗ | 0/3 ✗ | – | 0/3 ✗ | – | 0/3 ✗ | 0/3 ✗ | – | – | – | – | – |
| postfach-termin-frist | 0/3 ✗ | 0/3 ✗ | – | 0/3 ✗ | – | – | 0/3 ✗ | – | – | – | – | – |
| postfach-vorlesen | 1/3 ✗ | 3/3 | – | 2/3 | – | 3/3 | 3/3 | – | – | – | – | – |
| rechnen-prozent | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| rechnen-uhrzeit | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| rechnen-weihnachten | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| rechnen-wochentag | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| **rewe-bestellen** | 2/3 ✗ | 3/3 | – | 1/3 ✗ | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| rewe-donnerstag | 2/3 | 3/3 | – | 2/3 | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| rewe-ergaenzen | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| rewe-favorit-milch | 3/3 | 3/3 | – | 0/3 ✗ | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| rewe-lieferung | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| rewe-mindestwert | 3/3 | 3/3 | – | 2/3 | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| **rewe-nein** | 2/3 ✗ | 3/3 | – | 0/3 ✗ | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| rewe-nicht-angemeldet | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 2/3 | – | – | – | – | – |
| rewe-tomaten | 3/3 | 3/3 | – | 0/3 ✗ | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| **termin-absagen** | 3/3 | 1/3 ✗ | 2/3 ✗ | 3/3 | 3/3 | 3/3 | 0/3 ✗ | – | 0/3 ✗ | 0/3 ✗ | 0/1 ✗ | 0/1 ✗ |
| **termin-eintragen** | 1/3 ✗ | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 | 2/3 ✗ | – | 0/3 ✗ | 3/3 | 0/1 ✗ | 0/1 ✗ |
| termin-kalender-waehlen | 3/3 | 3/3 | 3/3 | 2/3 | 3/3 | 3/3 | 0/3 ✗ | – | 0/3 ✗ | 3/3 | 0/1 ✗ | 0/1 ✗ |
| timer-starten | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| todo-faellig | 1/3 ✗ | 0/3 ✗ | 0/3 ✗ | 0/3 ✗ | 2/3 | 0/3 ✗ | 0/3 ✗ | – | 0/3 ✗ | 0/3 ✗ | 0/1 ✗ | 0/1 ✗ |
| waermepumpe-erklaeren | 3/3 | 3/3 | – | 3/3 | – | 3/3 | 0/3 ✗ | – | – | – | – | – |
| **wecker** | 3/3 | 3/3 | 3/3 | 2/3 ✗ | 1/1 | 3/3 | 0/3 ✗ | – | 0/3 ✗ | 0/3 ✗ | 0/1 ✗ | 0/1 ✗ |
| wetter-morgen | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
| wetter-schirm | 3/3 | 3/3 | – | 2/3 | – | – | – | – | – | – | – | – |
| wetter-wochenende | 3/3 | 3/3 | – | 3/3 | – | – | – | – | – | – | – | – |
