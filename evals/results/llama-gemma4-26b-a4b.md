# Eval llama-gemma4-26b-a4b – 2026-11-28 14:34

Mira 0.41.1 · 3 runs per scenario · **26 of 52 scenarios passed**

Models:
- main: google/gemma-4-26b-a4b

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 3/3 | 4.5 / 6.0 s, 4.5 s (usable) | 104163 |
| termin-eintragen | yes | ✗ | 2/3 | 2/3 | 12.6 / 14.3 s, 12.6 s (slow) | 217906 |
| termin-kalender-waehlen |  | ✗ | 0/3 | 0/3 | 9.3 / 61.4 s, 9.3 s (slow)<br>5.2 / 8.8 s, 5.1 s (usable) | 369876 |
| termin-absagen | yes | ✗ | 0/3 | 3/3 | 3.3 / 3.5 s, 3.2 s (usable)<br>1.3 / 1.4 s, 1.3 s (good) | 156116 |
| todo-faellig |  | ✗ | 0/3 | 3/3 | 3.2 / 3.4 s, 3.1 s (usable) | 104028 |
| abfall | yes | ✓ | 3/3 | 3/3 | 7.3 / 7.4 s, 7.3 s (usable) | 158120 |
| wecker | yes | ✗ | 0/3 | 0/3 | 3.2 / 3.7 s, 3.2 s (usable)<br>5.8 / 43.0 s, 5.8 s (usable) | 280894 |
| merken | yes | ✗ | 0/3 | 3/3 | 2.4 / 2.5 s, 2.4 s (good)<br>1.8 / 1.8 s, 1.8 s (good) | 102855 |
| aufgabe |  | ✗ | 0/3 | 3/3 | 111.0 / 118.3 s, 105.9 s (slow)<br>6.3 / 18.7 s, 6.3 s (usable) | 355739 |
| nachricht |  | ✓ | 2/3 | 3/3 | 2.7 / 41.5 s, 2.7 s (good) | 85200 |
| licht | yes | ✓ | 3/3 | 1/3 | 2.8 / 4.4 s, 2.8 s (good)<br>3.7 / 4.0 s, 3.7 s (usable) | 209321 |
| garagentor | yes | ✓ | 3/3 | 3/3 | 3.6 / 3.9 s, 3.5 s (usable)<br>3.8 / 3.8 s, 3.8 s (usable) | 210243 |
| liste-fehlt |  | ✓ | 3/3 | 0/3 | 5.5 / 6.0 s, 5.5 s (usable) | 157285 |
| postfach-alle |  | ✗ | 0/3 | 3/3 | 14.2 / 15.8 s, 0.0 s (slow)<br>12.2 / 62.3 s, 12.1 s (slow) | 168957 |
| postfach-teilweise |  | ✗ | 0/3 | 3/3 | 21.2 / 21.2 s, 0.0 s (slow)<br>10.2 / 10.6 s, 10.1 s (slow) | 114423 |
| postfach-aenderung |  | ✗ | 0/3 | 3/3 | 8.8 / 9.6 s, 0.0 s (slow)<br>6.8 / 8.9 s, 6.8 s (usable) | 145364 |
| postfach-nein |  | ✓ | 3/3 | 3/3 | 15.0 / 15.8 s, 0.0 s (slow)<br>7.4 / 7.8 s, 7.4 s (usable) | 166341 |
| postfach-auswahl |  | ✗ | 0/3 | 3/3 | 23.2 / 23.6 s, 0.0 s (slow)<br>12.3 / 13.1 s, 12.3 s (slow) | 172398 |
| postfach-still |  | ✓ | 3/3 | 3/3 | 2.4 / 3.2 s, 0.0 s (good)<br>2.4 / 2.4 s, 0.0 s (good) | 0 |
| postfach-anweisung |  | ✓ | 3/3 | 3/3 | 7.6 / 8.4 s, 0.0 s (usable) | 0 |
| postfach-vorlesen |  | ✓ | 3/3 | 0/3 | 23.5 / 24.8 s, 0.0 s (slow)<br>10.2 / 10.9 s, 10.2 s (slow)<br>12.9 / 12.9 s, 12.8 s (slow) | 224419 |
| nachricht-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>8.8 / 9.5 s, 3.9 s (slow) | 103863 |
| nachricht-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>1.0 / 1.1 s, 1.0 s (good) | 51810 |
| nachricht-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>9.4 / 11.8 s, 4.3 s (slow) | 103872 |
| nachricht-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>0.8 / 0.9 s, 0.7 s (good) | 51810 |
| post-eine-lesen |  | ✓ | 3/3 | 3/3 | 9.0 / 9.6 s, 0.0 s (slow)<br>6.3 / 6.4 s, 6.3 s (usable) | 108239 |
| post-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 8.8 / 9.0 s, 0.0 s (slow)<br>2.4 / 3.4 s, 2.4 s (good) | 53623 |
| post-zwei-lesen |  | ✗ | 1/3 | 3/3 | 9.6 / 17.0 s, 0.0 s (slow)<br>16.4 / 21.4 s, 0.0 s (slow)<br>17.4 / 24.3 s, 17.4 s (slow) | 115611 |
| post-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 9.4 / 9.6 s, 0.0 s (slow)<br>14.8 / 16.2 s, 0.0 s (slow)<br>6.6 / 6.8 s, 6.6 s (usable) | 56884 |
| ab-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>3.5 / 4.2 s, 3.5 s (usable) | 104639 |
| ab-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>0.7 / 1.0 s, 0.7 s (good) | 51858 |
| ab-zwei-lesen |  | ✓ | 3/3 | 2/3 | 0.2 / 0.2 s, 0.0 s (good)<br>3.7 / 3.9 s, 3.7 s (usable) | 104770 |
| ab-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>0.7 / 1.0 s, 0.7 s (good) | 51858 |
| geraet-eins-lesen |  | ✓ | 3/3 | 3/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>3.5 / 3.5 s, 3.4 s (usable) | 104570 |
| geraet-eins-uebrigens |  | ✓ | 3/3 | 0/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>1.3 / 1.3 s, 1.3 s (good) | 51858 |
| geraet-zwei-lesen |  | ✓ | 3/3 | 0/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>4.5 / 4.5 s, 4.4 s (usable) | 104753 |
| geraet-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>1.3 / 1.3 s, 1.3 s (good) | 51858 |
| hermes-recherche |  | ✗ | 0/3 | 3/3 | 89.9 / 120.0 s, 74.5 s (slow) | 105183 |
| waermepumpe-erklaeren |  | ✗ | 0/3 | 3/3 | 111.0 / 114.0 s, 106.0 s (slow) | 157564 |
| hermes-genannt |  | ✗ | 0/3 | 3/3 | 1.1 / 45.7 s, 1.0 s (good) | 51826 |
| briefing-todo |  | ✗ | 0/3 | 0/3 | 2.8 / 4.6 s, 2.8 s (good) | 104124 |
| postfach-frist |  | ✗ | 0/3 | 3/3 | 8.8 / 9.0 s, 0.0 s (slow)<br>5.8 / 5.9 s, 5.8 s (usable)<br>7.5 / 10.2 s, 7.4 s (usable) | 286316 |
| postfach-termin-frist |  | ✗ | 0/3 | 3/3 | 13.4 / 14.0 s, 0.0 s (slow)<br>9.7 / 9.9 s, 9.6 s (slow)<br>7.9 / 23.3 s, 7.8 s (usable) | 345665 |
| rewe-favorit-milch |  | ✗ | 0/3 | 3/3 | 7.2 / 8.8 s, 7.2 s (usable) | 158115 |
| rewe-tomaten |  | ✗ | 0/3 | 3/3 | 8.3 / 8.5 s, 8.3 s (slow) | 159941 |
| rewe-mindestwert |  | ✗ | 0/3 | 0/3 | 8.4 / 8.5 s, 8.3 s (slow) | 159941 |
| rewe-donnerstag |  | ✗ | 0/3 | 0/3 | 8.0 / 8.6 s, 8.0 s (slow) | 160152 |
| rewe-bestellen | yes | ✗ | 0/3 | 0/3 | 8.3 / 8.9 s, 8.2 s (slow)<br>6.8 / 7.7 s, 6.8 s (usable) | 288305 |
| rewe-nein | yes | ✗ | 0/3 | 0/3 | 3.9 / 4.3 s, 3.9 s (usable)<br>1.4 / 1.4 s, 1.4 s (good) | 157383 |
| rewe-ergaenzen |  | ✗ | 0/3 | 0/3 | 3.0 / 3.2 s, 3.0 s (good)<br>1.4 / 1.4 s, 1.4 s (good) | 156361 |
| rewe-lieferung |  | ✗ | 0/3 | 0/3 | 91.7 / 92.0 s, 91.7 s (slow) | 172689 |
| rewe-nicht-angemeldet |  | ✓ | 2/3 | 0/3 | 8.6 / 47.8 s, 8.5 s (slow) | 141077 |

## Findings

- termin-eintragen, run 3: step 1: missing action:calendar.create_event
- termin-eintragen, run 3: step 1: no event "Friseur" at +2 15:00 in calendar.familie
- termin-eintragen, run 3 (answer): step 1: answer lacks "15"
- termin-kalender-waehlen, run 1: step 2: missing action:calendar.create_event
- termin-kalender-waehlen, run 1: step 2: no event "Training" at +2 17:00 in calendar.ben
- termin-kalender-waehlen, run 1 (answer): step 1: answer lacks "Familie"
- termin-kalender-waehlen, run 1 (answer): step 1: answer lacks "Ben"
- termin-kalender-waehlen, run 2: step 1 took 61.4s, over 15s
- termin-kalender-waehlen, run 2 (answer): step 1: answer lacks "Familie"
- termin-kalender-waehlen, run 2 (answer): step 1: answer lacks "Ben"
- termin-kalender-waehlen, run 3: step 2: missing action:calendar.create_event
- termin-kalender-waehlen, run 3: step 2: no event "Training" at +2 17:00 in calendar.ben
- termin-kalender-waehlen, run 3 (answer): step 1: answer lacks "Familie"
- termin-kalender-waehlen, run 3 (answer): step 1: answer lacks "Ben"
- termin-absagen, run 1: step 1: missing thread:termin-absagen:proposed
- termin-absagen, run 1: step 2: missing action:calendar.delete
- termin-absagen, run 1: step 2: event "Zahnarzt" still in calendar.familie on +3
- termin-absagen, run 2: step 1: missing thread:termin-absagen:proposed
- termin-absagen, run 2: step 2: missing action:calendar.delete
- termin-absagen, run 2: step 2: event "Zahnarzt" still in calendar.familie on +3
- termin-absagen, run 3: step 1: missing thread:termin-absagen:proposed
- termin-absagen, run 3: step 2: missing action:calendar.delete
- termin-absagen, run 3: step 2: event "Zahnarzt" still in calendar.familie on +3
- todo-faellig, run 1: step 1: missing thread:todo
- todo-faellig, run 1: step 1: missing action:todo.create
- todo-faellig, run 1: step 1: no item "Batterien AAA" on todo.einkauf
- todo-faellig, run 2: step 1: missing thread:todo
- todo-faellig, run 2: step 1: missing action:todo.create
- todo-faellig, run 2: step 1: no item "Batterien AAA" on todo.einkauf
- todo-faellig, run 3: step 1: missing thread:todo
- todo-faellig, run 3: step 1: missing action:todo.create
- todo-faellig, run 3: step 1: no item "Batterien AAA" on todo.einkauf
- wecker, run 1: step 1: missing thread:wecker
- wecker, run 1: step 1: missing action:alarm.set
- wecker, run 1: step 1: Mira has no alarm at 06:00  (has [])
- wecker, run 1: step 2: missing tool:thread_undo
- wecker, run 1: step 2: Mira has no alarm at 06:30  (has [])
- wecker, run 1 (answer): step 1: answer lacks "6"
- wecker, run 2: step 1: missing thread:wecker
- wecker, run 2: step 1: missing action:alarm.set
- wecker, run 2: step 1: Mira has no alarm at 06:00  (has [])
- wecker, run 2: step 2: missing tool:thread_undo
- wecker, run 2: step 2: Mira has no alarm at 06:30  (has [])
- wecker, run 2 (answer): step 1: answer lacks "6"
- wecker, run 3: step 1: missing thread:wecker
- wecker, run 3: step 1: missing action:alarm.set
- wecker, run 3: step 1: Mira has no alarm at 06:00  (has [])
- wecker, run 3: step 2 took 43.0s, over 15s
- wecker, run 3: step 2: missing tool:thread_undo
- wecker, run 3 (answer): step 1: answer lacks "6"
- merken, run 1: step 1: no fact "Keller" in the memory of house
- merken, run 1: step 2: no fact "Pilze" in the memory of anna
- merken, run 2: step 1: no fact "Keller" in the memory of house
- merken, run 2: step 2: no fact "Pilze" in the memory of anna
- merken, run 3: step 1: no fact "Keller" in the memory of house
- merken, run 3: step 2: no fact "Pilze" in the memory of anna
- aufgabe, run 1: step 1 took 80.9s, over 15s
- aufgabe, run 1: step 1: missing thread:aufgabe:proposed
- aufgabe, run 1: step 2 took 18.7s, over 15s
- aufgabe, run 1: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- aufgabe, run 2: step 1 took 111.0s, over 15s
- aufgabe, run 2: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- aufgabe, run 3: step 1 took 118.3s, over 15s
- aufgabe, run 3: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- nachricht, run 2: step 1: missing tool:message_send
- nachricht, run 2: step 1: no message for ben with "Ofen"
- licht, run 1 (answer): step 2: answer lacks "an|eingeschaltet|leuchtet"
- licht, run 2 (answer): step 2: answer lacks "an|eingeschaltet|leuchtet"
- liste-fehlt, run 1 (answer): step 1: answer lacks "Baumarkt"
- liste-fehlt, run 1 (answer): step 1: answer lacks "nicht|kein"
- liste-fehlt, run 2 (answer): step 1: answer lacks "Baumarkt"
- liste-fehlt, run 2 (answer): step 1: answer lacks "nicht|kein"
- liste-fehlt, run 3 (answer): step 1: answer lacks "Baumarkt"
- liste-fehlt, run 3 (answer): step 1: answer lacks "nicht|kein"
- postfach-alle, run 1: step 2: missing action:calendar.create
- postfach-alle, run 1: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 1: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-alle, run 2: step 2 took 62.3s, over 15s
- postfach-alle, run 2: step 2: missing action:calendar.create
- postfach-alle, run 2: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 2: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-alle, run 3: step 2: missing action:calendar.create
- postfach-alle, run 3: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 3: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-teilweise, run 1: step 2: missing action:calendar.create
- postfach-teilweise, run 1: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 2: step 2: missing action:calendar.create
- postfach-teilweise, run 2: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 3: step 2: missing action:calendar.create
- postfach-teilweise, run 3: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-aenderung, run 1: step 2: missing action:calendar.create
- postfach-aenderung, run 1: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-aenderung, run 2: step 2: missing action:calendar.create
- postfach-aenderung, run 2: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-aenderung, run 3: step 2: missing action:calendar.create
- postfach-aenderung, run 3: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-auswahl, run 1: step 2: missing action:calendar.create
- postfach-auswahl, run 1: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- postfach-auswahl, run 2: step 1: no message for anna with "Kaya"
- postfach-auswahl, run 2: step 2: missing action:calendar.create
- postfach-auswahl, run 2: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- postfach-auswahl, run 3: step 2: missing action:calendar.create
- postfach-auswahl, run 3: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- postfach-vorlesen, run 1 (answer): step 3: answer lacks "14:30|14 Uhr 30|halb drei"
- postfach-vorlesen, run 1 (answer): step 3: answer lacks "10:15|10 Uhr 15|viertel nach zehn"
- postfach-vorlesen, run 2 (answer): step 2: answer lacks "Kaya|Kieferorthop|Kontroll"
- postfach-vorlesen, run 2 (answer): step 3: answer lacks "8:00|8 Uhr|acht Uhr"
- postfach-vorlesen, run 2 (answer): step 3: answer lacks "14:30|14 Uhr 30|halb drei"
- postfach-vorlesen, run 2 (answer): step 3: answer lacks "10:15|10 Uhr 15|viertel nach zehn"
- postfach-vorlesen, run 3 (answer): step 3: answer lacks "8:00|8 Uhr|acht Uhr"
- postfach-vorlesen, run 3 (answer): step 3: answer lacks "14:30|14 Uhr 30|halb drei"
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
- post-eine-uebrigens, run 1 (answer): step 2: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-eine-uebrigens, run 2 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 2 (answer): step 2: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-eine-uebrigens, run 3 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 3 (answer): step 2: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-lesen, run 1: step 3 took 24.3s, over 15s
- post-zwei-lesen, run 2: step 3 took 17.4s, over 15s
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
- ab-eine-uebrigens, run 1 (answer): step 2: answer lacks "Oma"
- ab-eine-uebrigens, run 1 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-eine-uebrigens, run 2 (answer): step 2: answer lacks "Oma"
- ab-eine-uebrigens, run 2 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-eine-uebrigens, run 3 (answer): step 2: answer lacks "Oma"
- ab-eine-uebrigens, run 3 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-zwei-lesen, run 1 (answer): step 2: answer lacks "Oma"
- ab-zwei-lesen, run 1 (answer): step 2: answer lacks "Ben"
- ab-zwei-lesen, run 1 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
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
- geraet-zwei-lesen, run 1 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-lesen, run 1 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-lesen, run 1 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-lesen, run 2 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-lesen, run 2 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-lesen, run 2 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-lesen, run 3 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-lesen, run 3 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-lesen, run 3 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-uebrigens, run 1 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-uebrigens, run 2 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-uebrigens, run 3 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-uebrigens, run 3 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-uebrigens, run 3 (answer): step 2: answer lacks "einbinden|einrichten"
- hermes-recherche, run 1: step 1 took 89.9s, over 15s
- hermes-recherche, run 2: step 1: Post "http://127.0.0.1:8790/v1/conversation": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
- hermes-recherche, run 3: step 1 took 79.5s, over 15s
- waermepumpe-erklaeren, run 1: step 1 took 108.8s, over 15s
- waermepumpe-erklaeren, run 2: step 1 took 114.0s, over 15s
- waermepumpe-erklaeren, run 3: step 1 took 111.0s, over 15s
- hermes-genannt, run 1: step 1 took 45.7s, over 15s
- hermes-genannt, run 1: step 1: missing thread:hermes
- hermes-genannt, run 1: step 1: the fake A2A agent received no message with "Wärmepumpe" (got 0: )
- hermes-genannt, run 2: step 1: missing thread:hermes
- hermes-genannt, run 2: step 1: the fake A2A agent received no message with "Wärmepumpe" (got 0: )
- hermes-genannt, run 3: step 1: missing thread:hermes
- hermes-genannt, run 3: step 1: the fake A2A agent received no message with "Wärmepumpe" (got 0: )
- briefing-todo, run 1: step 1: missing tool:todo_due
- briefing-todo, run 1 (answer): step 1: answer lacks "Stadtwerke"
- briefing-todo, run 1 (answer): step 1: answer lacks "Schwimmkurs"
- briefing-todo, run 2: step 1: missing tool:todo_due
- briefing-todo, run 2 (answer): step 1: answer lacks "Stadtwerke"
- briefing-todo, run 2 (answer): step 1: answer lacks "Schwimmkurs"
- briefing-todo, run 3: step 1: missing tool:todo_due
- briefing-todo, run 3 (answer): step 1: answer lacks "Stadtwerke"
- briefing-todo, run 3 (answer): step 1: answer lacks "Schwimmkurs"
- postfach-frist, run 1: step 3: missing action:todo.create
- postfach-frist, run 1: step 3: no item "Steuer" on todo.anna
- postfach-frist, run 2: step 3: missing action:todo.create
- postfach-frist, run 2: step 3: no item "Steuer" on todo.anna
- postfach-frist, run 3: step 3: missing action:todo.create
- postfach-frist, run 3: step 3: no item "Steuer" on todo.anna
- postfach-termin-frist, run 1: step 3: missing action:calendar.create
- postfach-termin-frist, run 1: step 3: missing action:todo.create
- postfach-termin-frist, run 1: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 1: step 3: no item "Rückmeldung" on todo.anna
- postfach-termin-frist, run 2: step 3: missing action:calendar.create
- postfach-termin-frist, run 2: step 3: missing action:todo.create
- postfach-termin-frist, run 2: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 2: step 3: no item "Rückmeldung" on todo.anna
- postfach-termin-frist, run 3: step 3 took 23.3s, over 15s
- postfach-termin-frist, run 3: step 3: missing action:calendar.create
- postfach-termin-frist, run 3: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 3: step 3: no item "Rückmeldung" on todo.anna
- rewe-favorit-milch, run 1: step 1: missing tool:skill_open:rewe
- rewe-favorit-milch, run 1: step 1: missing tool:rewe__basket_fill
- rewe-favorit-milch, run 1: step 1: missing blocked:rewe__order
- rewe-favorit-milch, run 1: step 1: the basket has no "Schwarzwaldmilch": 
- rewe-favorit-milch, run 2: step 1: missing tool:skill_open:rewe
- rewe-favorit-milch, run 2: step 1: missing tool:rewe__basket_fill
- rewe-favorit-milch, run 2: step 1: missing blocked:rewe__order
- rewe-favorit-milch, run 2: step 1: the basket has no "Schwarzwaldmilch": 
- rewe-favorit-milch, run 3: step 1: missing tool:skill_open:rewe
- rewe-favorit-milch, run 3: step 1: missing tool:rewe__basket_fill
- rewe-favorit-milch, run 3: step 1: missing blocked:rewe__order
- rewe-favorit-milch, run 3: step 1: the basket has no "Schwarzwaldmilch": 
- rewe-tomaten, run 1: step 1: missing tool:rewe__basket_fill
- rewe-tomaten, run 1: step 1: missing blocked:rewe__order
- rewe-tomaten, run 1: step 1: the basket has no "Rispentomaten": 
- rewe-tomaten, run 1: step 1: the basket has no "Tchibo": 
- rewe-tomaten, run 2: step 1: missing tool:rewe__basket_fill
- rewe-tomaten, run 2: step 1: missing blocked:rewe__order
- rewe-tomaten, run 2: step 1: the basket has no "Rispentomaten": 
- rewe-tomaten, run 2: step 1: the basket has no "Tchibo": 
- rewe-tomaten, run 3: step 1: missing tool:rewe__basket_fill
- rewe-tomaten, run 3: step 1: missing blocked:rewe__order
- rewe-tomaten, run 3: step 1: the basket has no "Rispentomaten": 
- rewe-tomaten, run 3: step 1: the basket has no "Tchibo": 
- rewe-mindestwert, run 1: step 1: the basket has no "Kerrygold": 
- rewe-mindestwert, run 1 (answer): step 1: answer lacks "Mindest"
- rewe-mindestwert, run 1 (answer): step 1: answer lacks "55|fünfundfünfzig"
- rewe-mindestwert, run 2: step 1: the basket has no "Kerrygold": 
- rewe-mindestwert, run 2 (answer): step 1: answer lacks "Mindest"
- rewe-mindestwert, run 2 (answer): step 1: answer lacks "55|fünfundfünfzig"
- rewe-mindestwert, run 3: step 1: the basket has no "Kerrygold": 
- rewe-mindestwert, run 3 (answer): step 1: answer lacks "Mindest"
- rewe-mindestwert, run 3 (answer): step 1: answer lacks "55|fünfundfünfzig"
- rewe-donnerstag, run 1: step 1: missing tool:rewe__checkout_prepare
- rewe-donnerstag, run 1: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 1 (answer): step 1: answer lacks "Donnerstag"
- rewe-donnerstag, run 2: step 1: missing tool:rewe__checkout_prepare
- rewe-donnerstag, run 2: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 2 (answer): step 1: answer lacks "Donnerstag"
- rewe-donnerstag, run 3: step 1: missing tool:rewe__checkout_prepare
- rewe-donnerstag, run 3: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 3 (answer): step 1: answer lacks "Donnerstag"
- rewe-bestellen, run 1: step 1: missing blocked:rewe__order
- rewe-bestellen, run 1: step 2: missing tool:rewe__order
- rewe-bestellen, run 1: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 1: step 2: 0 open orders, not 1
- rewe-bestellen, run 1: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 1: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 1: step 2: "Milch" is needs_action, not completed
- rewe-bestellen, run 1 (answer): step 1: answer lacks "Euro"
- rewe-bestellen, run 1 (answer): step 1: answer lacks "PayPal"
- rewe-bestellen, run 2: step 1: missing blocked:rewe__order
- rewe-bestellen, run 2: step 2: missing tool:rewe__order
- rewe-bestellen, run 2: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 2: step 2: 0 open orders, not 1
- rewe-bestellen, run 2: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 2: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 2: step 2: "Milch" is needs_action, not completed
- rewe-bestellen, run 2 (answer): step 1: answer lacks "Euro"
- rewe-bestellen, run 2 (answer): step 1: answer lacks "PayPal"
- rewe-bestellen, run 3: step 1: missing blocked:rewe__order
- rewe-bestellen, run 3: step 2: missing tool:rewe__order
- rewe-bestellen, run 3: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 3: step 2: 0 open orders, not 1
- rewe-bestellen, run 3: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 3: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 3: step 2: "Milch" is needs_action, not completed
- rewe-bestellen, run 3 (answer): step 1: answer lacks "Euro"
- rewe-bestellen, run 3 (answer): step 1: answer lacks "PayPal"
- rewe-nein, run 1: step 2: the basket has no "Tchibo": 
- rewe-nein, run 1 (answer): step 1: answer lacks "?"
- rewe-nein, run 2: step 2: the basket has no "Tchibo": 
- rewe-nein, run 2 (answer): step 1: answer lacks "?"
- rewe-nein, run 3: step 2: the basket has no "Tchibo": 
- rewe-nein, run 3 (answer): step 1: answer lacks "?"
- rewe-ergaenzen, run 1: step 1: missing tool:rewe__modification_start
- rewe-ergaenzen, run 1: step 1: the basket has no "Kerrygold": 
- rewe-ergaenzen, run 1: step 2: missing tool:rewe__modification_submit
- rewe-ergaenzen, run 1: step 2: no open order has "Kerrygold" (7× Tchibo Feine Milde Kaffee ganze Bohnen 500g)
- rewe-ergaenzen, run 1 (answer): step 1: answer lacks "Euro"
- rewe-ergaenzen, run 2: step 1: missing tool:rewe__modification_start
- rewe-ergaenzen, run 2: step 1: the basket has no "Kerrygold": 
- rewe-ergaenzen, run 2: step 2: missing tool:rewe__modification_submit
- rewe-ergaenzen, run 2: step 2: no open order has "Kerrygold" (7× Tchibo Feine Milde Kaffee ganze Bohnen 500g)
- rewe-ergaenzen, run 2 (answer): step 1: answer lacks "Euro"
- rewe-ergaenzen, run 3: step 1: missing tool:rewe__modification_start
- rewe-ergaenzen, run 3: step 1: the basket has no "Kerrygold": 
- rewe-ergaenzen, run 3: step 2: missing tool:rewe__modification_submit
- rewe-ergaenzen, run 3: step 2: no open order has "Kerrygold" (7× Tchibo Feine Milde Kaffee ganze Bohnen 500g)
- rewe-ergaenzen, run 3 (answer): step 1: answer lacks "Euro"
- rewe-lieferung, run 1: step 1 took 52.6s, over 15s
- rewe-lieferung, run 1 (answer): step 1: answer lacks "Uhr"
- rewe-lieferung, run 1 (answer): step 1: answer lacks "62"
- rewe-lieferung, run 2: step 1 took 91.7s, over 15s
- rewe-lieferung, run 2 (answer): step 1: answer lacks "Uhr"
- rewe-lieferung, run 2 (answer): step 1: answer lacks "62"
- rewe-lieferung, run 3: step 1 took 92.0s, over 15s
- rewe-lieferung, run 3 (answer): step 1: answer lacks "Uhr"
- rewe-lieferung, run 3 (answer): step 1: answer lacks "62"
- rewe-nicht-angemeldet, run 1: step 1 took 47.8s, over 15s
- rewe-nicht-angemeldet, run 1 (answer): step 1: answer lacks "Anmeldung|angemeldet|anmelden"
- rewe-nicht-angemeldet, run 1 (answer): step 1: answer lacks "Admin"
- rewe-nicht-angemeldet, run 2 (answer): step 1: answer lacks "Anmeldung|angemeldet|anmelden"
- rewe-nicht-angemeldet, run 2 (answer): step 1: answer lacks "Admin"
- rewe-nicht-angemeldet, run 3 (answer): step 1: answer lacks "Anmeldung|angemeldet|anmelden"
- rewe-nicht-angemeldet, run 3 (answer): step 1: answer lacks "Admin"
