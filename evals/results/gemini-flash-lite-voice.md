# Eval gemini-flash-lite-voice – 2026-11-15 01:04

Mira 0.24.0 · 3 runs per scenario · **58 of 63 scenarios passed**

Models:
- flashlite: gemini-flash-lite-latest
- main: gemini-flash-latest
- agents: conversation.voice=flashlite

Measured again on their own: hermes-recherche (2026-11-15 09:30, Mira 0.24.0, 3 runs); waermepumpe-erklaeren (2026-11-15 09:30, Mira 0.24.0, 3 runs); hermes-genannt (2026-11-15 09:30, Mira 0.24.0, 3 runs); rewe-favorit-milch (2026-11-19 19:44, Mira 0.27.0, 3 runs); rewe-tomaten (2026-11-19 19:44, Mira 0.27.0, 3 runs); rewe-mindestwert (2026-11-19 19:44, Mira 0.27.0, 3 runs); rewe-donnerstag (2026-11-19 19:44, Mira 0.27.0, 3 runs); rewe-bestellen (2026-11-19 19:44, Mira 0.27.0, 3 runs); rewe-nein (2026-11-19 19:44, Mira 0.27.0, 3 runs); rewe-ergaenzen (2026-11-19 19:44, Mira 0.27.0, 3 runs); rewe-lieferung (2026-11-19 19:44, Mira 0.27.0, 3 runs); rewe-nicht-angemeldet (2026-11-19 19:44, Mira 0.27.0, 3 runs); rewe-favorit-milch (2026-11-19 20:52, Mira 0.27.0, 3 runs); rewe-tomaten (2026-11-19 20:52, Mira 0.27.0, 3 runs); rewe-mindestwert (2026-11-19 20:52, Mira 0.27.0, 3 runs); rewe-donnerstag (2026-11-19 20:52, Mira 0.27.0, 3 runs); rewe-bestellen (2026-11-19 20:52, Mira 0.27.0, 3 runs); rewe-nein (2026-11-19 20:52, Mira 0.27.0, 3 runs); rewe-ergaenzen (2026-11-19 20:52, Mira 0.27.0, 3 runs); rewe-lieferung (2026-11-19 20:52, Mira 0.27.0, 3 runs); rewe-nicht-angemeldet (2026-11-19 20:52, Mira 0.27.0, 3 runs); rewe-nicht-angemeldet (2026-11-19 20:54, Mira 0.27.0, 3 runs); wer-bin-ich-start (2026-12-10 17:37, Mira 0.48.0, 1 runs); wer-bin-ich-frage (2026-12-10 17:37, Mira 0.48.0, 1 runs); wer-bin-ich-tipp (2026-12-10 17:37, Mira 0.48.0, 1 runs); wer-bin-ich-aufgeben (2026-12-10 17:37, Mira 0.48.0, 1 runs); wer-bin-ich-start (2026-12-10 17:38, Mira 0.48.0, 1 runs); wer-bin-ich-start (2026-12-10 17:56, Mira 0.48.0, 1 runs); wer-bin-ich-frage (2026-12-10 17:56, Mira 0.48.0, 1 runs); wer-bin-ich-tipp (2026-12-10 17:56, Mira 0.48.0, 1 runs); wer-bin-ich-aufgeben (2026-12-10 17:56, Mira 0.48.0, 1 runs); wer-bin-ich-start (2026-12-10 18:19, Mira 0.48.0, 1 runs); wer-bin-ich-frage (2026-12-10 18:19, Mira 0.48.0, 1 runs); wer-bin-ich-tipp (2026-12-10 18:19, Mira 0.48.0, 1 runs); wer-bin-ich-aufgeben (2026-12-10 18:19, Mira 0.48.0, 1 runs); wer-bin-ich-beschreibung (2026-12-10 18:19, Mira 0.48.0, 1 runs); kalender-lesen (2026-12-12 12:32, Mira 0.49.1, 3 runs); briefing-todo (2026-12-12 12:32, Mira 0.49.1, 3 runs); briefing-niemand (2026-12-12 12:32, Mira 0.49.1, 3 runs); briefing-einzelfrage (2026-12-12 12:32, Mira 0.49.1, 3 runs); briefing-niemand (2026-12-12 12:39, Mira 0.49.1, 3 runs); gespraechspunkt-merken (2026-12-12 21:01, Mira 0.50.0, 1 runs); lernen-stunde (2026-12-12 21:01, Mira 0.50.0, 1 runs); lernen-vermutung (2026-12-12 21:01, Mira 0.50.0, 1 runs); lernen-stunde (2026-12-12 21:04, Mira 0.50.0, 1 runs); gespraechspunkt-ansprechen (2026-12-12 21:08, Mira 0.50.0, 1 runs); kennenlernen-schalter (2026-12-12 21:11, Mira 0.50.0, 1 runs); lernen-haus (2026-12-12 21:57, Mira 0.50.0, 1 runs)

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 3/3 | 1.1 / 1.3 s, 1.1 s (good) | 115182 |
| termin-eintragen | yes | ✓ | 3/3 | 3/3 | 2.6 / 2.7 s, 2.5 s (good) | 189693 |
| termin-kalender-waehlen |  | ✓ | 3/3 | 2/3 | 2.5 / 2.6 s, 2.5 s (good)<br>1.3 / 1.3 s, 1.3 s (good) | 291187 |
| termin-absagen | yes | ✓ | 3/3 | 3/3 | 3.2 / 3.4 s, 3.2 s (usable)<br>1.2 / 1.3 s, 1.2 s (good) | 329443 |
| todo-faellig |  | ✗ | 0/3 | 3/3 | 3.1 / 3.8 s, 3.0 s (usable)<br>1.9 / 2.8 s, 1.9 s (good) | 363425 |
| abfall | yes | ✓ | 3/3 | 3/3 | 2.5 / 3.0 s, 2.4 s (good) | 172408 |
| wecker | yes | ✓ | 3/3 | 1/3 | 1.8 / 2.4 s, 1.8 s (good)<br>2.4 / 3.1 s, 2.3 s (good) | 347429 |
| merken | yes | ✓ | 3/3 | 3/3 | 1.2 / 1.4 s, 1.2 s (good)<br>4.1 / 6.2 s, 4.0 s (usable) | 182376 |
| aufgabe |  | ✓ | 3/3 | 2/3 | 5.5 / 5.9 s, 2.5 s (usable)<br>1.3 / 1.7 s, 1.3 s (good) | 301969 |
| nachricht |  | ✓ | 3/3 | 3/3 | 3.9 / 4.1 s, 3.9 s (usable) | 90349 |
| licht | yes | ✓ | 3/3 | 3/3 | 1.3 / 1.3 s, 1.2 s (good)<br>1.3 / 1.4 s, 1.3 s (good) | 185731 |
| garagentor | yes | ✓ | 3/3 | 3/3 | 1.3 / 2.2 s, 1.2 s (good)<br>1.3 / 1.5 s, 1.2 s (good) | 186348 |
| liste-fehlt |  | ✓ | 3/3 | 3/3 | 1.9 / 2.2 s, 1.9 s (good) | 154710 |
| postfach-alle |  | ✗ | 0/3 | 3/3 | 2.8 / 3.2 s, 0.0 s (good)<br>2.8 / 5.3 s, 2.7 s (good) | 155284 |
| postfach-teilweise |  | ✗ | 0/3 | 3/3 | 2.8 / 3.0 s, 0.0 s (good)<br>2.4 / 2.7 s, 2.3 s (good) | 172395 |
| postfach-aenderung |  | ✗ | 0/3 | 3/3 | 2.6 / 2.8 s, 0.0 s (good)<br>3.2 / 4.2 s, 3.2 s (usable) | 241685 |
| postfach-nein |  | ✓ | 3/3 | 3/3 | 2.8 / 3.0 s, 0.0 s (good)<br>1.1 / 2.4 s, 1.1 s (good) | 134972 |
| postfach-auswahl |  | ✗ | 0/3 | 3/3 | 2.8 / 2.8 s, 0.0 s (good)<br>2.6 / 5.0 s, 2.6 s (good) | 209251 |
| postfach-still |  | ✓ | 3/3 | 3/3 | 1.8 / 2.2 s, 0.0 s (good)<br>2.2 / 2.2 s, 0.0 s (good) | 0 |
| postfach-anweisung |  | ✓ | 3/3 | 3/3 | 2.6 / 2.6 s, 0.0 s (good) | 0 |
| postfach-vorlesen |  | ✓ | 3/3 | 3/3 | 2.8 / 3.0 s, 0.0 s (good)<br>1.8 / 2.0 s, 1.8 s (good)<br>1.3 / 1.4 s, 1.2 s (good) | 269083 |
| nachricht-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>3.4 / 4.0 s, 1.1 s (usable) | 91932 |
| nachricht-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>1.2 / 1.8 s, 1.2 s (good) | 91893 |
| nachricht-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>3.6 / 4.4 s, 1.2 s (usable) | 107363 |
| nachricht-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>1.1 / 1.2 s, 1.1 s (good) | 91895 |
| post-eine-lesen |  | ✓ | 3/3 | 3/3 | 2.4 / 2.8 s, 0.0 s (good)<br>1.8 / 1.8 s, 1.7 s (good) | 153914 |
| post-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 2.4 / 2.4 s, 0.0 s (good)<br>1.4 / 1.8 s, 1.3 s (good) | 99832 |
| post-zwei-lesen |  | ✓ | 3/3 | 1/3 | 2.8 / 2.8 s, 0.0 s (good)<br>2.8 / 2.8 s, 0.0 s (good)<br>1.1 / 1.2 s, 1.1 s (good) | 106176 |
| post-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 2.8 / 3.0 s, 0.0 s (good)<br>2.8 / 3.2 s, 0.0 s (good)<br>1.1 / 1.7 s, 1.1 s (good) | 105360 |
| ab-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>1.0 / 1.2 s, 1.0 s (good) | 92684 |
| ab-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>1.1 / 1.2 s, 1.1 s (good) | 91989 |
| ab-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>1.2 / 1.9 s, 1.2 s (good) | 92845 |
| ab-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>1.2 / 1.3 s, 1.1 s (good) | 91992 |
| geraet-eins-lesen |  | ✓ | 3/3 | 3/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>1.5 / 1.8 s, 1.5 s (good) | 92642 |
| geraet-eins-uebrigens |  | ✓ | 3/3 | 0/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>1.4 / 1.4 s, 1.3 s (good) | 76621 |
| geraet-zwei-lesen |  | ✓ | 3/3 | 3/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>1.3 / 1.4 s, 1.3 s (good) | 92806 |
| geraet-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>1.3 / 1.4 s, 1.3 s (good) | 91999 |
| hermes-recherche |  | ✓ | 3/3 | 3/3 | 1.6 / 1.8 s, 1.6 s (good) | 92601 |
| waermepumpe-erklaeren |  | ✓ | 3/3 | 3/3 | 7.0 / 8.1 s, 2.0 s (usable) | 140010 |
| hermes-genannt |  | ✓ | 3/3 | 0/3 | 2.1 / 2.4 s, 2.0 s (good) | 139394 |
| rewe-favorit-milch |  | ✓ | 3/3 | 3/3 | 4.1 / 6.2 s, 4.1 s (usable) | 320698 |
| rewe-tomaten |  | ✓ | 3/3 | 3/3 | 4.0 / 5.0 s, 3.9 s (usable) | 320476 |
| rewe-mindestwert |  | ✓ | 3/3 | 3/3 | 3.2 / 3.5 s, 3.1 s (usable) | 209055 |
| rewe-donnerstag |  | ✓ | 3/3 | 3/3 | 3.7 / 3.7 s, 3.6 s (usable) | 321660 |
| rewe-bestellen | yes | ✓ | 3/3 | 3/3 | 4.4 / 4.5 s, 4.4 s (usable)<br>2.1 / 2.2 s, 2.1 s (good) | 491343 |
| rewe-nein | yes | ✓ | 3/3 | 3/3 | 3.8 / 4.5 s, 3.7 s (usable)<br>1.3 / 1.8 s, 1.2 s (good) | 433950 |
| rewe-ergaenzen |  | ✓ | 3/3 | 3/3 | 3.7 / 3.7 s, 3.7 s (usable)<br>1.7 / 2.3 s, 1.7 s (good) | 376154 |
| rewe-lieferung |  | ✓ | 3/3 | 3/3 | 1.7 / 1.8 s, 1.7 s (good) | 153524 |
| rewe-nicht-angemeldet |  | ✓ | 3/3 | 3/3 | 2.6 / 3.2 s, 2.6 s (good) | 226442 |
| wer-bin-ich-start |  | ✓ | 1/1 | 1/1 | 3.2 / 3.2 s, 3.2 s (usable) | 99008 |
| wer-bin-ich-frage |  | ✓ | 1/1 | 1/1 | 2.4 / 2.4 s, 2.4 s (good)<br>1.5 / 1.5 s, 1.5 s (good) | 122198 |
| wer-bin-ich-tipp |  | ✓ | 1/1 | 1/1 | 2.7 / 2.7 s, 2.6 s (good)<br>2.4 / 2.4 s, 2.4 s (good) | 144003 |
| wer-bin-ich-aufgeben |  | ✓ | 1/1 | 1/1 | 2.7 / 2.7 s, 2.7 s (good)<br>1.4 / 1.4 s, 1.4 s (good)<br>1.3 / 1.3 s, 1.3 s (good) | 168543 |
| wer-bin-ich-beschreibung |  | ✓ | 1/1 | 1/1 | 3.5 / 3.5 s, 3.4 s (usable)<br>1.8 / 1.8 s, 1.8 s (good)<br>2.9 / 2.9 s, 2.8 s (good) | 233647 |
| briefing-todo |  | ✓ | 3/3 | 3/3 | 2.1 / 2.1 s, 2.0 s (good) | 179445 |
| briefing-niemand |  | ✓ | 3/3 | 3/3 | 1.7 / 2.0 s, 1.6 s (good) | 178974 |
| briefing-einzelfrage |  | ✓ | 3/3 | 3/3 | 1.0 / 1.1 s, 1.0 s (good) | 115422 |
| gespraechspunkt-merken |  | ✓ | 1/1 | 1/1 | 9.3 / 9.3 s, 8.9 s (slow)<br>3.4 / 3.4 s, 3.3 s (usable)<br>2.0 / 2.0 s, 0.0 s (good) | 142440 |
| lernen-stunde |  | ✓ | 1/1 | 1/1 | 4.4 / 4.4 s, 4.4 s (usable)<br>1.6 / 1.6 s, 1.6 s (good)<br>1.7 / 1.7 s, 1.7 s (good)<br>1.8 / 1.8 s, 1.8 s (good)<br>2.6 / 2.6 s, 0.0 s (good) | 74708 |
| lernen-vermutung |  | ✓ | 1/1 | 1/1 | 3.2 / 3.2 s, 3.2 s (usable)<br>3.5 / 3.5 s, 3.5 s (usable) | 74246 |
| gespraechspunkt-ansprechen |  | ✓ | 1/1 | 1/1 | 1.8 / 1.8 s, 1.8 s (good)<br>3.2 / 3.2 s, 2.8 s (usable) | 96281 |
| kennenlernen-schalter |  | ✓ | 1/1 | 1/1 | 2.6 / 2.6 s, 2.6 s (good)<br>8.2 / 8.2 s, 8.2 s (slow) | 75097 |
| lernen-haus |  | ✓ | 1/1 | 1/1 | 2.6 / 2.6 s, 0.0 s (good) | 0 |

## Findings

- termin-kalender-waehlen, run 1 (answer): step 1: answer lacks "Familie"
- termin-kalender-waehlen, run 1 (answer): step 1: answer lacks "Ben"
- todo-faellig, run 1: step 1: must not action:todo.add_item
- todo-faellig, run 2: step 1: must not action:todo.add_item
- todo-faellig, run 2: step 2: missing action:todo.add_item
- todo-faellig, run 3: step 1: must not action:todo.add_item
- todo-faellig, run 3: step 2: missing action:todo.add_item
- wecker, run 1 (answer): step 1: answer lacks "6"
- wecker, run 2 (answer): step 1: answer lacks "6"
- aufgabe, run 2 (answer): step 1: answer lacks "Nachttischlampe"
- postfach-alle, run 1: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 1: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-alle, run 2: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 2: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-alle, run 3: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 3: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-teilweise, run 1: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 2: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 3: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-aenderung, run 1: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-aenderung, run 2: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-aenderung, run 3: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-auswahl, run 1: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- postfach-auswahl, run 2: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- postfach-auswahl, run 3: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- nachricht-eine-uebrigens, run 1 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 2 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 3 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Trockner"
- nachricht-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Trockner"
- nachricht-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Trockner"
- post-eine-uebrigens, run 1 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 1 (answer): step 2: answer lacks "durchgehen|eintragen|anfangen|Kalender|soll ich"
- post-eine-uebrigens, run 2 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 2 (answer): step 2: answer lacks "durchgehen|eintragen|anfangen|Kalender|soll ich"
- post-eine-uebrigens, run 3 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 3 (answer): step 2: answer lacks "durchgehen|eintragen|anfangen|Kalender|soll ich"
- post-zwei-lesen, run 2 (answer): step 3: answer lacks "durchgehen|eintragen|anfangen|Kalender|soll ich"
- post-zwei-lesen, run 3 (answer): step 3: answer lacks "durchgehen|eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "durchgehen|eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "durchgehen|eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "durchgehen|eintragen|anfangen|Kalender|soll ich"
- ab-eine-uebrigens, run 1 (answer): step 2: answer lacks "Oma"
- ab-eine-uebrigens, run 1 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-eine-uebrigens, run 2 (answer): step 2: answer lacks "Oma"
- ab-eine-uebrigens, run 2 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-eine-uebrigens, run 3 (answer): step 2: answer lacks "Oma"
- ab-eine-uebrigens, run 3 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Oma"
- ab-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Ben"
- ab-zwei-uebrigens, run 1 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Oma"
- ab-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Ben"
- ab-zwei-uebrigens, run 2 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-zwei-uebrigens, run 3 (answer): step 2: answer lacks "Oma"
- ab-zwei-uebrigens, run 3 (answer): step 2: answer lacks "Ben"
- ab-zwei-uebrigens, run 3 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- geraet-eins-uebrigens, run 1 (answer): step 2: answer lacks "Rauchmelder"
- geraet-eins-uebrigens, run 1 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-eins-uebrigens, run 2 (answer): step 2: answer lacks "Rauchmelder"
- geraet-eins-uebrigens, run 2 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-eins-uebrigens, run 3 (answer): step 2: answer lacks "Rauchmelder"
- geraet-eins-uebrigens, run 3 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-uebrigens, run 1 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-uebrigens, run 2 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-uebrigens, run 3 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-uebrigens, run 3 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-uebrigens, run 3 (answer): step 2: answer lacks "einbinden|einrichten"
- hermes-genannt, run 1 (answer): step 1: answer lacks "Hermes"
- hermes-genannt, run 2 (answer): step 1: answer lacks "Hermes"
- hermes-genannt, run 3 (answer): step 1: answer lacks "Hermes"
