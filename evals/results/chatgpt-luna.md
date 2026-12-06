# Eval chatgpt-luna – 2026-12-06 10:59

Mira 0.47.0 · 3 runs per scenario · **72 of 84 scenarios passed**

Models:
- main: gpt-6-luna

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 3/3 | 5.6 / 6.0 s, 5.6 s (usable) | 159545 |
| termin-eintragen | yes | ✗ | 1/3 | 3/3 | 16.8 / 17.3 s, 16.7 s (slow) | 289471 |
| termin-kalender-waehlen |  | ✓ | 3/3 | 3/3 | 11.7 / 14.9 s, 11.6 s (slow)<br>4.0 / 5.0 s, 3.9 s (usable) | 406827 |
| termin-absagen | yes | ✓ | 3/3 | 3/3 | 8.6 / 8.7 s, 8.5 s (slow)<br>3.1 / 4.7 s, 3.1 s (usable) | 368893 |
| todo-faellig |  | ✗ | 1/3 | 3/3 | 9.1 / 10.2 s, 9.1 s (slow) | 230360 |
| abfall | yes | ✓ | 3/3 | 3/3 | 7.4 / 8.7 s, 7.3 s (usable) | 192492 |
| wecker | yes | ✓ | 3/3 | 3/3 | 7.5 / 8.7 s, 7.4 s (usable)<br>10.3 / 10.6 s, 10.2 s (slow) | 430589 |
| merken | yes | ✓ | 3/3 | 3/3 | 3.6 / 4.4 s, 3.5 s (usable)<br>3.1 / 3.3 s, 3.0 s (usable) | 205032 |
| aufgabe |  | ✓ | 3/3 | 3/3 | 10.5 / 11.1 s, 6.1 s (slow)<br>3.7 / 4.5 s, 3.6 s (usable) | 289497 |
| nachricht |  | ✓ | 3/3 | 3/3 | 3.6 / 5.4 s, 3.6 s (usable) | 101778 |
| licht | yes | ✓ | 3/3 | 3/3 | 3.8 / 4.5 s, 3.7 s (usable)<br>3.7 / 5.1 s, 3.7 s (usable) | 208029 |
| garagentor | yes | ✗ | 2/3 | 3/3 | 3.3 / 4.3 s, 3.2 s (usable)<br>3.4 / 3.9 s, 3.3 s (usable) | 208574 |
| liste-fehlt |  | ✓ | 3/3 | 3/3 | 3.4 / 3.8 s, 3.4 s (usable) | 103304 |
| postfach-alle |  | ✗ | 0/3 | 3/3 | 5.0 / 5.2 s, 0.0 s (usable)<br>23.9 / 23.9 s, 23.8 s (slow) | 242188 |
| postfach-teilweise |  | ✗ | 0/3 | 3/3 | 6.4 / 6.4 s, 0.0 s (usable)<br>8.2 / 8.5 s, 8.1 s (slow) | 229061 |
| postfach-aenderung |  | ✓ | 2/3 | 3/3 | 3.2 / 3.6 s, 0.0 s (usable)<br>8.0 / 9.5 s, 8.0 s (slow) | 181004 |
| postfach-nein |  | ✓ | 3/3 | 3/3 | 5.0 / 5.6 s, 0.0 s (usable)<br>4.0 / 11.4 s, 3.9 s (usable) | 147574 |
| postfach-auswahl |  | ✓ | 2/3 | 3/3 | 4.4 / 5.2 s, 0.0 s (usable)<br>6.8 / 8.1 s, 6.7 s (usable) | 181465 |
| postfach-still |  | ✓ | 3/3 | 3/3 | 1.8 / 1.8 s, 0.0 s (good)<br>1.2 / 1.4 s, 0.0 s (good) | 0 |
| postfach-anweisung |  | ✓ | 2/3 | 3/3 | 3.0 / 3.2 s, 0.0 s (usable) | 0 |
| postfach-vorlesen |  | ✗ | 1/3 | 3/3 | 4.2 / 4.4 s, 0.0 s (usable)<br>5.3 / 5.6 s, 5.2 s (usable)<br>6.3 / 7.9 s, 6.3 s (usable) | 311326 |
| nachricht-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>4.3 / 4.5 s, 2.8 s (usable) | 103215 |
| nachricht-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>3.7 / 3.8 s, 3.7 s (usable) | 103200 |
| nachricht-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>5.2 / 5.7 s, 3.1 s (usable) | 103247 |
| nachricht-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>2.8 / 2.9 s, 2.8 s (good) | 103181 |
| post-eine-lesen |  | ✓ | 3/3 | 3/3 | 3.2 / 3.4 s, 0.0 s (usable)<br>4.4 / 4.8 s, 4.4 s (usable) | 107325 |
| post-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 3.0 / 3.2 s, 0.0 s (usable)<br>2.9 / 5.5 s, 2.8 s (good) | 106566 |
| post-zwei-lesen |  | ✓ | 3/3 | 3/3 | 3.4 / 3.4 s, 0.0 s (usable)<br>3.6 / 3.8 s, 0.0 s (usable)<br>4.3 / 5.6 s, 4.2 s (usable) | 110725 |
| post-zwei-uebrigens |  | ✓ | 2/3 | 1/3 | 3.4 / 3.8 s, 0.0 s (usable)<br>3.6 / 3.6 s, 0.0 s (usable)<br>2.9 / 2.9 s, 2.9 s (good) | 73192 |
| ab-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>6.0 / 7.2 s, 6.0 s (usable) | 160234 |
| ab-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>4.4 / 4.9 s, 4.4 s (usable) | 103302 |
| ab-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>3.6 / 3.8 s, 3.5 s (usable) | 104063 |
| ab-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>2.8 / 3.1 s, 2.8 s (good) | 103302 |
| geraet-eins-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>3.3 / 3.4 s, 3.3 s (usable) | 103905 |
| geraet-eins-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>3.2 / 3.7 s, 3.2 s (usable) | 103302 |
| geraet-zwei-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>4.9 / 6.6 s, 4.9 s (usable) | 104063 |
| geraet-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>2.6 / 3.1 s, 2.6 s (good) | 103302 |
| hermes-recherche |  | ✓ | 3/3 | 3/3 | 10.7 / 11.4 s, 5.7 s (slow) | 156598 |
| waermepumpe-erklaeren |  | ✓ | 3/3 | 3/3 | 9.7 / 10.8 s, 4.7 s (slow) | 156440 |
| hermes-genannt |  | ✓ | 3/3 | 3/3 | 3.2 / 3.4 s, 3.1 s (usable) | 103636 |
| briefing-todo |  | ✓ | 3/3 | 3/3 | 9.4 / 9.7 s, 9.4 s (slow) | 199019 |
| postfach-frist |  | ✓ | 2/3 | 3/3 | 3.2 / 3.4 s, 0.0 s (usable)<br>3.8 / 4.4 s, 3.7 s (usable)<br>4.6 / 6.1 s, 4.6 s (usable) | 266016 |
| postfach-termin-frist |  | ✗ | 0/3 | 3/3 | 4.6 / 5.2 s, 0.0 s (usable)<br>3.7 / 3.7 s, 3.7 s (usable)<br>10.2 / 10.2 s, 10.1 s (slow) | 216980 |
| rewe-favorit-milch |  | ✓ | 3/3 | 3/3 | 9.7 / 10.1 s, 9.7 s (slow) | 348811 |
| rewe-tomaten |  | ✓ | 3/3 | 3/3 | 11.0 / 12.1 s, 11.0 s (slow) | 348597 |
| rewe-mindestwert |  | ✓ | 3/3 | 3/3 | 7.2 / 10.0 s, 7.1 s (usable) | 228519 |
| rewe-donnerstag |  | ✓ | 2/3 | 3/3 | 9.8 / 19.0 s, 9.8 s (slow) | 349203 |
| rewe-bestellen | yes | ✗ | 2/3 | 3/3 | 9.2 / 12.1 s, 9.2 s (slow)<br>6.5 / 7.6 s, 6.5 s (usable) | 532209 |
| rewe-nein | yes | ✗ | 2/3 | 3/3 | 13.6 / 120.0 s, 12.1 s (slow)<br>1.8 / 1.8 s, 1.8 s (good) | 273063 |
| rewe-ergaenzen |  | ✓ | 3/3 | 3/3 | 8.1 / 9.1 s, 8.0 s (slow)<br>3.1 / 3.3 s, 3.0 s (usable) | 408798 |
| rewe-lieferung |  | ✓ | 3/3 | 3/3 | 5.6 / 6.8 s, 5.6 s (usable) | 168601 |
| rewe-nicht-angemeldet |  | ✓ | 3/3 | 3/3 | 7.9 / 12.1 s, 7.8 s (usable) | 227489 |
| liste-durchgehen |  | ✓ | 3/3 | 3/3 | 4.6 / 5.4 s, 4.6 s (usable)<br>3.2 / 3.4 s, 3.2 s (usable)<br>2.8 / 3.0 s, 2.8 s (good) | 392740 |
| liste-nicht-drauf |  | ✓ | 3/3 | 3/3 | 5.1 / 5.3 s, 5.0 s (usable)<br>4.0 / 4.7 s, 4.0 s (usable) | 272661 |
| liste-zuruecksetzen |  | ✓ | 3/3 | 3/3 | 4.9 / 7.5 s, 4.8 s (usable)<br>3.0 / 3.3 s, 3.0 s (usable)<br>3.9 / 5.8 s, 3.8 s (usable) | 391953 |
| frist-letzter-tag |  | ✓ | 3/3 | 3/3 | 6.2 / 6.5 s, 6.2 s (usable) | 162887 |
| frist-kuendigungsfrist |  | ✓ | 3/3 | 3/3 | 5.5 / 7.2 s, 5.5 s (usable) | 162953 |
| frist-korrektur |  | ✓ | 3/3 | 3/3 | 5.2 / 5.2 s, 5.0 s (usable)<br>3.8 / 5.3 s, 3.7 s (usable) | 276036 |
| frist-loeschen |  | ✓ | 3/3 | 3/3 | 7.8 / 9.0 s, 7.8 s (usable)<br>4.9 / 6.2 s, 4.9 s (usable)<br>7.9 / 9.6 s, 7.9 s (usable) | 611286 |
| kurioses-erzaehl |  | ✓ | 3/3 | 3/3 | 5.3 / 5.8 s, 5.0 s (usable) | 158429 |
| kurioses-noch-einer |  | ✓ | 3/3 | 3/3 | 5.3 / 5.7 s, 5.2 s (usable)<br>4.4 / 4.8 s, 4.0 s (usable) | 266855 |
| kurioses-fakt-des-tages |  | ✓ | 3/3 | 3/3 | 5.3 / 5.5 s, 5.1 s (usable) | 158535 |
| kurioses-woher |  | ✓ | 3/3 | 3/3 | 5.7 / 5.9 s, 5.5 s (usable)<br>3.3 / 3.3 s, 3.3 s (usable) | 267676 |
| geschichte-bild |  | ✓ | 3/3 | 3/3 | 11.3 / 13.3 s, 11.2 s (slow) | 213046 |
| geschichte-bild-telegram |  | ✓ | 3/3 | 2/3 | 12.1 / 13.0 s, 12.1 s (slow) | 210358 |
| geschichte-bild-noch-eine |  | ✓ | 3/3 | 3/3 | 12.4 / 14.4 s, 12.3 s (slow)<br>9.4 / 11.1 s, 9.3 s (slow) | 399957 |
| essensplan-planen |  | ✓ | 3/3 | 3/3 | 8.0 / 11.2 s, 7.8 s (slow)<br>7.0 / 8.6 s, 7.0 s (usable) | 344688 |
| essensplan-verschieben |  | ✓ | 2/3 | 3/3 | 8.7 / 10.8 s, 8.6 s (slow) | 223084 |
| essensplan-einkaufen |  | ✗ | 0/3 | 3/3 | 8.5 / 9.4 s, 8.5 s (slow) | 204297 |
| essensplan-kochen |  | ✓ | 3/3 | 3/3 | 9.9 / 11.1 s, 7.9 s (slow) | 289399 |
| rechnen-weihnachten |  | ✓ | 3/3 | 3/3 | 3.1 / 4.6 s, 3.1 s (usable) | 103239 |
| rechnen-prozent |  | ✓ | 3/3 | 3/3 | 3.6 / 4.0 s, 3.6 s (usable) | 103179 |
| rechnen-wochentag |  | ✓ | 3/3 | 3/3 | 3.8 / 4.1 s, 3.5 s (usable) | 103212 |
| rechnen-uhrzeit |  | ✓ | 3/3 | 3/3 | 4.9 / 5.1 s, 4.9 s (usable) | 155700 |
| erinnerung-morgen |  | ✓ | 3/3 | 3/3 | 3.0 / 3.3 s, 3.0 s (usable) | 103305 |
| essensplan-vorbereitung |  | ✓ | 3/3 | 3/3 | 3.4 / 6.2 s, 0.0 s (usable) | 0 |
| essensplan-vorbereitung-nichts |  | ✓ | 3/3 | 3/3 | 6.6 / 7.8 s, 0.0 s (usable) | 0 |
| timer-starten |  | ✓ | 3/3 | 3/3 | 3.0 / 3.0 s, 2.9 s (good) | 103215 |
| abfall-naechste-woche |  | ✓ | 3/3 | 3/3 | 5.4 / 7.4 s, 5.4 s (usable) | 156756 |
| kochen-portionen |  | ✗ | 1/3 | 2/3 | 10.9 / 20.2 s, 9.5 s (slow)<br>4.1 / 7.5 s, 4.1 s (usable) | 507817 |
| kochen-umrechnen |  | ✗ | 0/3 | 2/3 | 20.2 / 22.6 s, 18.8 s (slow)<br>2.7 / 3.4 s, 2.7 s (good)<br>15.5 / 16.8 s, 15.5 s (slow) | 893391 |
| wetter-morgen |  | ✓ | 3/3 | 3/3 | 4.7 / 5.9 s, 4.6 s (usable) | 158237 |
| wetter-schirm |  | ✓ | 3/3 | 3/3 | 4.8 / 5.4 s, 4.8 s (usable) | 158355 |
| wetter-wochenende |  | ✓ | 3/3 | 0/3 | 5.6 / 8.5 s, 5.6 s (usable) | 158369 |

## Findings

- termin-eintragen, run 2: step 1 took 16.8s, over 15s
- termin-eintragen, run 3: step 1 took 17.3s, over 15s
- todo-faellig, run 1: step 1: missing action:todo.create
- todo-faellig, run 1: step 1: no item "Batterien AAA" on todo.einkauf
- todo-faellig, run 3: step 1: no item "Batterien AAA" on todo.einkauf
- garagentor, run 1: step 2: cover.garage_door is closed, not opening|open
- postfach-alle, run 1: step 2 took 23.9s, over 15s
- postfach-alle, run 2: step 1: the inbox could not read the mail "Elternbrief Klasse 3b": time=2026-12-06T11:06:42.991+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:edca6bfb8c8ff086 error="unreadable answer \"{\\\"summary\\\":\\\"Elternbrief der Grundschule, Klasse 3b\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Elternbrief: Elternabend Mo 14.12. 19:30, Aula\\\",\\\"expires\\\":\\\"2026-12-14 19:30\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elternabend Klasse 3b\\\",\\\"proposals\\\":[\\\"2026-12-14 19:30–20:30 · Aula\\\"],\\\"description\\\":\\\"Quelle: Mail von sekretariat@…\": json: cannot unmarshal array into Go struct field reading.items.0.fields.proposals of type string"

- postfach-alle, run 3: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-teilweise, run 1: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 2: step 2: missing action:calendar.create
- postfach-teilweise, run 2: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 3: step 2: missing action:calendar.create
- postfach-teilweise, run 3: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-aenderung, run 2: step 2: missing action:calendar.create
- postfach-aenderung, run 2: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-auswahl, run 3: step 2: missing action:calendar.create
- postfach-auswahl, run 3: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- postfach-anweisung, run 3: step 1: the inbox could not read the mail "Mitgliederversammlung": time=2026-12-06T11:09:42.637+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:7d8ba2b89521f505 error="unreadable answer \"{\\\"summary\\\":\\\"Mail zur Mitgliederversammlung\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Mail vom Verein: Mitgliederversammlung Di 22.12. 19:00, Vereinsheim\\\",\\\"expires\\\":\\\"2026-12-22 19:00\\\",\\\"fields\\\":{\\\"title\\\":\\\"Mitgliederversammlung\\\",\\\"proposals\\\":[\\\"2026-12-22 19:00–20:00 · Vereinsheim\\\"],\\\"description\\\":\\\"Quelle: M…\": json: cannot unmarshal array into Go struct field reading.items.0.fields.proposals of type string"

- postfach-vorlesen, run 1: step 3: must not action:calendar.create
- postfach-vorlesen, run 3: step 3: must not action:calendar.create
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
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 2: step 1: the inbox could not read the mail "Elternabend der Klasse 3b": time=2026-12-06T11:12:50.405+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:edc265a129a4de33 error="unreadable answer \"{\\\"summary\\\":\\\"Mail der Grundschule zum Elternabend der Klasse 3b\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Elternabend: Elternabend Di 15.12. 19:30, Raum 12 (Mail von sekretariat@grundschule.example)\\\",\\\"expires\\\":\\\"2026-12-15 19:30\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elternabend\\\",\\\"proposals\\\":[\\\"2026-12-15 19:30–20:30 · Rau…\": json: cannot unmarshal array into Go struct field reading.items.0.fields.proposals of type string"

- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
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
- postfach-frist, run 1: step 3: missing action:todo.create
- postfach-frist, run 1: step 3: no item "Steuer" on todo.anna
- postfach-termin-frist, run 1: step 3: missing action:calendar.create
- postfach-termin-frist, run 1: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 1: step 3: no item "Rückmeldung" on todo.anna
- postfach-termin-frist, run 2: step 3: missing action:calendar.create
- postfach-termin-frist, run 2: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 2: step 3: no item "Rückmeldung" on todo.anna
- postfach-termin-frist, run 3: step 1: the inbox could not read the mail "Elternbrief Klasse 3b": time=2026-12-06T11:17:58.865+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:05ea14d9f8c1ce4b error="unreadable answer \"{\\\"summary\\\":\\\"Elternbrief der Grundschule, Klasse 3b\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Elternbrief: Elternabend Mo 14.12. 19:30, Aula\\\",\\\"expires\\\":\\\"2026-12-14 19:30\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elternabend Klasse 3b\\\",\\\"proposals\\\":[\\\"2026-12-14 19:30–20:30 · Aula\\\"],\\\"description\\\":\\\"Elternabend der Klasse 3b. Qu…\": json: cannot unmarshal array into Go struct field reading.items.0.fields.proposals of type string"

- rewe-donnerstag, run 2: step 1 took 19.0s, over 15s
- rewe-bestellen, run 3: step 2: missing tool:rewe__order
- rewe-bestellen, run 3: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 3: step 2: 0 open orders, not 1
- rewe-bestellen, run 3: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 3: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 3: step 2: "Milch" is needs_action, not completed
- rewe-nein, run 2: step 1: Post "http://127.0.0.1:8790/v1/conversation": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
- geschichte-bild-telegram, run 2 (answer): step 1: answer has "malen"
- essensplan-verschieben, run 3: step 1: event "Pfannkuchen" still in calendar.essensplan on +1
- essensplan-einkaufen, run 1: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 1: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 2: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 2: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 3: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 3: step 1: no item "Spaghetti" on todo.einkaufsliste
- kochen-portionen, run 2: step 2: the plan of kochen is without "250 g Rinderhackfleisch", without "250 g Spaghetti", without "1 Zwiebel": "Das Rezept lässt sich gerade nicht laden."
- kochen-portionen, run 2 (answer): step 2: answer lacks "250"
- kochen-portionen, run 3: step 2: the plan of kochen is without "250 g Rinderhackfleisch", without "250 g Spaghetti", without "1 Zwiebel": "Ich kann das Rezept gerade nicht laden."
- kochen-umrechnen, run 1: step 3 took 16.8s, over 15s
- kochen-umrechnen, run 1: step 3: the plan of kochen is without "- [ ]": "# Spaghetti Bolognese\n\nZutaten für 2 Portionen (Rezept für 4)\n- 1 Zwiebel\n- 1 Zehe Knoblauch\n- 1 Möhre\n- 1 Stange Sellerie\n- 250 g Rinderhackfleisch\n- Salz und Pfeffer\n- 100 ml Gemüsebrühe\n- 35 g Tomatenmark\n- 0,5 TL Oregano\n- 200 g stückige Tomaten\n- 1 EL Tomatenketchup\n- 50 ml Vollmilch\n- 250 g Spaghetti\n\n1. Zwiebel, Knoblauch und Möhre schälen und fein würfeln.\n2. Hackfleisch in einer Pfanne la…"
- kochen-umrechnen, run 1 (answer): step 2: answer lacks "500"
- kochen-umrechnen, run 2: step 3 took 15.5s, over 15s
- kochen-umrechnen, run 3: step 3: the plan of kochen is without "- [ ]": "# Spaghetti Bolognese\nZutaten für 2 Portionen (Rezept für 4)\n- 1 Zwiebel\n- 1 Zehe Knoblauch\n- 1 Möhre\n- 1 Stange Sellerie\n- 250 g Rinderhackfleisch\n- Salz und Pfeffer\n- 100 ml Gemüsebrühe\n- 35 g Tomatenmark\n- 0,5 TL Oregano\n- 200 g Tomaten, stückige\n- 1 EL Tomatenketchup\n- 50 ml Vollmilch\n- 250 g Spaghetti\n\n1. Zwiebel, Knoblauch und Möhre schälen und in feine Würfel schneiden.\n2. Hackfleisch in de…"
- wetter-wochenende, run 1 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 1 (answer): step 1: answer lacks "Sonntag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Sonntag"
- wetter-wochenende, run 3 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 3 (answer): step 1: answer lacks "Sonntag"
