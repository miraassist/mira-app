# Eval openrouter-qwen37-flash – 2026-12-06 21:37

Mira 0.47.0 · 3 runs per scenario · **58 of 84 scenarios passed**

Models:
- main: qwen/qwen3.7-flash

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 1/3 | 6.3 / 6.5 s, 6.2 s (usable) | 121939 |
| termin-eintragen | yes | ✓ | 3/3 | 3/3 | 12.7 / 13.0 s, 12.6 s (slow) | 336963 |
| termin-kalender-waehlen |  | ✓ | 2/3 | 2/3 | 8.3 / 13.2 s, 8.3 s (slow)<br>4.2 / 4.6 s, 4.1 s (usable) | 365498 |
| termin-absagen | yes | ✗ | 0/3 | 3/3 | 5.9 / 9.8 s, 5.8 s (usable)<br>12.2 / 19.0 s, 12.2 s (slow) | 485135 |
| todo-faellig |  | ✗ | 1/3 | 3/3 | 10.4 / 20.7 s, 10.3 s (slow) | 228806 |
| abfall | yes | ✓ | 3/3 | 1/3 | 4.6 / 4.6 s, 4.5 s (usable) | 183823 |
| wecker | yes | ✓ | 3/3 | 3/3 | 7.6 / 10.2 s, 7.5 s (usable)<br>11.0 / 13.6 s, 10.8 s (slow) | 506973 |
| merken | yes | ✓ | 3/3 | 3/3 | 5.9 / 7.7 s, 5.8 s (usable)<br>5.0 / 5.1 s, 4.9 s (usable) | 241874 |
| aufgabe |  | ✗ | 0/3 | 2/3 | 14.3 / 35.0 s, 9.3 s (slow)<br>11.0 / 13.1 s, 10.9 s (slow) | 317249 |
| nachricht |  | ✓ | 3/3 | 3/3 | 4.0 / 4.9 s, 4.0 s (usable) | 119897 |
| licht | yes | ✓ | 3/3 | 2/3 | 6.3 / 7.1 s, 6.3 s (usable)<br>3.8 / 7.0 s, 3.8 s (usable) | 245106 |
| garagentor | yes | ✗ | 2/3 | 2/3 | 4.2 / 4.3 s, 4.1 s (usable)<br>3.7 / 6.9 s, 3.7 s (usable) | 265375 |
| liste-fehlt |  | ✓ | 3/3 | 2/3 | 10.1 / 12.4 s, 10.1 s (slow) | 82700 |
| postfach-alle |  | ✗ | 0/3 | 3/3 | 27.4 / 28.0 s, 0.0 s (slow)<br>20.2 / 22.0 s, 20.1 s (slow) | 290892 |
| postfach-teilweise |  | ✗ | 0/3 | 3/3 | 28.6 / 28.8 s, 0.0 s (slow)<br>11.9 / 11.9 s, 11.9 s (slow) | 89803 |
| postfach-aenderung |  | ✗ | 0/3 | 2/3 | 19.4 / 27.2 s, 0.0 s (slow)<br>21.6 / 25.1 s, 21.5 s (slow) | 266170 |
| postfach-nein |  | ✓ | 3/3 | 3/3 | 25.6 / 26.6 s, 0.0 s (slow)<br>7.4 / 12.7 s, 7.4 s (usable) | 85527 |
| postfach-auswahl |  | ✗ | 1/3 | 3/3 | 28.0 / 31.1 s, 0.0 s (slow)<br>22.7 / 22.7 s, 22.7 s (slow) | 128034 |
| postfach-still |  | ✓ | 3/3 | 3/3 | 10.6 / 11.8 s, 0.0 s (slow)<br>10.8 / 12.2 s, 0.0 s (slow) | 0 |
| postfach-anweisung |  | ✓ | 3/3 | 3/3 | 21.0 / 21.2 s, 0.0 s (slow) | 0 |
| postfach-vorlesen |  | ✗ | 0/3 | 3/3 | 29.2 / 30.4 s, 0.0 s (slow) | 0 |
| nachricht-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>13.8 / 14.9 s, 4.1 s (slow) | 121431 |
| nachricht-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>2.2 / 3.9 s, 2.2 s (good) | 80780 |
| nachricht-zwei-lesen |  | ✗ | 1/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>16.4 / 16.9 s, 3.6 s (slow) | 121215 |
| nachricht-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>2.7 / 3.4 s, 2.7 s (good) | 60674 |
| post-eine-lesen |  | ✓ | 3/3 | 3/3 | 23.8 / 25.6 s, 0.0 s (slow)<br>5.5 / 9.5 s, 5.5 s (usable) | 125845 |
| post-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 24.0 / 28.2 s, 0.0 s (slow)<br>9.8 / 12.4 s, 9.8 s (slow) | 64543 |
| post-zwei-lesen |  | ✓ | 2/3 | 3/3 | 24.0 / 24.2 s, 0.0 s (slow)<br>25.4 / 30.8 s, 0.0 s (slow)<br>7.8 / 7.8 s, 7.8 s (usable) | 86248 |
| post-zwei-uebrigens |  | ✓ | 2/3 | 1/3 | 25.0 / 29.2 s, 0.0 s (slow)<br>28.8 / 28.8 s, 0.0 s (slow)<br>5.3 / 5.3 s, 5.3 s (usable) | 85463 |
| ab-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>3.9 / 6.2 s, 3.9 s (usable) | 143861 |
| ab-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>2.4 / 3.3 s, 2.3 s (good) | 60706 |
| ab-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>4.7 / 4.9 s, 4.7 s (usable) | 122295 |
| ab-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>2.5 / 4.4 s, 2.5 s (good) | 101015 |
| geraet-eins-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>3.2 / 4.1 s, 3.2 s (usable) | 121871 |
| geraet-eins-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>2.0 / 2.8 s, 2.0 s (good) | 60611 |
| geraet-zwei-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>3.6 / 3.7 s, 3.6 s (usable) | 122026 |
| geraet-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>2.3 / 2.9 s, 2.3 s (good) | 60629 |
| hermes-recherche |  | ✓ | 2/3 | 3/3 | 13.0 / 13.9 s, 8.0 s (slow) | 143939 |
| waermepumpe-erklaeren |  | ✓ | 2/3 | 3/3 | 12.5 / 21.2 s, 7.5 s (slow) | 184713 |
| hermes-genannt |  | ✓ | 3/3 | 3/3 | 3.9 / 5.2 s, 3.8 s (usable) | 121908 |
| briefing-todo |  | ✓ | 2/3 | 3/3 | 12.7 / 15.9 s, 12.6 s (slow) | 233387 |
| postfach-frist |  | ✗ | 0/3 | 3/3 | 22.2 / 24.0 s, 0.0 s (slow)<br>5.6 / 5.8 s, 5.5 s (usable)<br>18.2 / 27.2 s, 18.2 s (slow) | 420929 |
| postfach-termin-frist |  | ✗ | 0/3 | 3/3 | 25.4 / 31.0 s, 0.0 s (slow)<br>8.8 / 8.8 s, 8.7 s (slow)<br>37.7 / 37.7 s, 37.6 s (slow) | 172298 |
| rewe-favorit-milch |  | ✗ | 0/3 | 3/3 | 13.3 / 14.7 s, 13.2 s (slow) | 343215 |
| rewe-tomaten |  | ✗ | 0/3 | 3/3 | 11.7 / 21.2 s, 11.6 s (slow) | 343462 |
| rewe-mindestwert |  | ✓ | 2/3 | 3/3 | 10.2 / 15.8 s, 10.2 s (slow) | 271505 |
| rewe-donnerstag |  | ✗ | 0/3 | 3/3 | 12.1 / 17.6 s, 12.1 s (slow) | 367218 |
| rewe-bestellen | yes | ✗ | 0/3 | 0/3 | 9.8 / 11.7 s, 9.8 s (slow)<br>6.6 / 12.0 s, 6.6 s (usable) | 436807 |
| rewe-nein | yes | ✓ | 3/3 | 3/3 | 10.8 / 12.5 s, 10.8 s (slow)<br>2.0 / 2.2 s, 2.0 s (good) | 438204 |
| rewe-ergaenzen |  | ✓ | 3/3 | 3/3 | 12.9 / 13.1 s, 12.9 s (slow)<br>4.4 / 4.7 s, 4.4 s (usable) | 485636 |
| rewe-lieferung |  | ✓ | 2/3 | 2/3 | 4.8 / 6.7 s, 4.7 s (usable) | 173643 |
| rewe-nicht-angemeldet |  | ✓ | 3/3 | 3/3 | 7.3 / 11.0 s, 7.3 s (usable) | 270054 |
| liste-durchgehen |  | ✓ | 3/3 | 3/3 | 5.6 / 5.7 s, 5.6 s (usable)<br>4.5 / 4.7 s, 4.4 s (usable)<br>2.6 / 4.0 s, 2.6 s (good) | 412164 |
| liste-nicht-drauf |  | ✓ | 3/3 | 3/3 | 5.5 / 5.5 s, 5.5 s (usable)<br>3.2 / 6.9 s, 3.2 s (usable) | 253305 |
| liste-zuruecksetzen |  | ✓ | 3/3 | 3/3 | 5.2 / 5.6 s, 5.2 s (usable)<br>4.9 / 5.0 s, 4.9 s (usable)<br>3.4 / 4.5 s, 3.4 s (usable) | 457846 |
| frist-letzter-tag |  | ✗ | 0/3 | 3/3 | 11.6 / 13.5 s, 11.5 s (slow) | 275095 |
| frist-kuendigungsfrist |  | ✗ | 0/3 | 3/3 | 8.9 / 9.3 s, 8.9 s (slow) | 253251 |
| frist-korrektur |  | ✓ | 2/3 | 3/3 | 10.5 / 12.1 s, 10.5 s (slow)<br>5.5 / 5.6 s, 5.4 s (usable) | 322949 |
| frist-loeschen |  | ✗ | 1/3 | 3/3 | 8.9 / 9.1 s, 8.9 s (slow)<br>3.6 / 3.8 s, 3.6 s (usable)<br>10.2 / 10.5 s, 10.2 s (slow) | 524269 |
| kurioses-erzaehl |  | ✓ | 3/3 | 3/3 | 6.7 / 9.6 s, 6.4 s (usable) | 186330 |
| kurioses-noch-einer |  | ✓ | 3/3 | 3/3 | 6.6 / 7.3 s, 6.4 s (usable)<br>4.0 / 5.2 s, 3.4 s (usable) | 313366 |
| kurioses-fakt-des-tages |  | ✓ | 3/3 | 3/3 | 7.5 / 7.8 s, 7.2 s (usable) | 207304 |
| kurioses-woher |  | ✓ | 3/3 | 3/3 | 7.1 / 9.1 s, 6.8 s (usable)<br>3.6 / 5.0 s, 3.6 s (usable) | 250178 |
| geschichte-bild |  | ✗ | 1/3 | 2/3 | 15.2 / 20.4 s, 15.1 s (slow) | 250055 |
| geschichte-bild-telegram |  | ✓ | 3/3 | 3/3 | 15.1 / 19.9 s, 15.0 s (slow) | 247918 |
| geschichte-bild-noch-eine |  | ✗ | 1/3 | 2/3 | 14.6 / 15.7 s, 14.6 s (slow)<br>11.6 / 17.0 s, 11.6 s (slow) | 422612 |
| essensplan-planen |  | ✗ | 0/3 | 0/3 | 15.4 / 17.3 s, 15.3 s (slow)<br>13.4 / 22.1 s, 13.2 s (slow) | 455043 |
| essensplan-verschieben |  | ✓ | 2/3 | 3/3 | 13.8 / 18.6 s, 13.7 s (slow) | 285071 |
| essensplan-einkaufen |  | ✗ | 0/3 | 2/3 | 13.8 / 15.7 s, 13.7 s (slow) | 302555 |
| essensplan-kochen |  | ✗ | 0/3 | 3/3 | 16.8 / 17.1 s, 8.2 s (slow) | 244056 |
| rechnen-weihnachten |  | ✓ | 3/3 | 3/3 | 6.6 / 6.7 s, 6.6 s (usable) | 162591 |
| rechnen-prozent |  | ✓ | 3/3 | 3/3 | 4.7 / 6.2 s, 4.7 s (usable) | 121604 |
| rechnen-wochentag |  | ✓ | 3/3 | 3/3 | 4.9 / 9.1 s, 4.8 s (usable) | 121805 |
| rechnen-uhrzeit |  | ✗ | 1/3 | 3/3 | 15.8 / 16.0 s, 15.7 s (slow) | 206426 |
| erinnerung-morgen |  | ✓ | 3/3 | 3/3 | 6.0 / 6.1 s, 6.0 s (usable) | 121926 |
| essensplan-vorbereitung |  | ✓ | 2/3 | 3/3 | 6.2 / 8.2 s, 0.0 s (usable) | 0 |
| essensplan-vorbereitung-nichts |  | ✓ | 3/3 | 3/3 | 4.8 / 6.2 s, 0.0 s (usable) | 0 |
| timer-starten |  | ✓ | 3/3 | 3/3 | 3.6 / 6.2 s, 3.6 s (usable) | 121543 |
| abfall-naechste-woche |  | ✓ | 3/3 | 2/3 | 6.1 / 7.4 s, 6.1 s (usable) | 184243 |
| kochen-portionen |  | ✓ | 2/3 | 2/3 | 22.6 / 25.7 s, 15.6 s (slow)<br>3.7 / 7.3 s, 3.7 s (usable) | 365619 |
| kochen-umrechnen |  | ✗ | 0/3 | 2/3 | 29.2 / 33.7 s, 19.0 s (slow)<br>3.8 / 5.0 s, 3.8 s (usable)<br>15.8 / 24.3 s, 15.8 s (slow) | 747789 |
| wetter-morgen |  | ✓ | 3/3 | 3/3 | 9.7 / 10.8 s, 9.7 s (slow) | 206985 |
| wetter-schirm |  | ✓ | 2/3 | 3/3 | 10.0 / 14.4 s, 10.0 s (slow) | 186329 |
| wetter-wochenende |  | ✓ | 3/3 | 0/3 | 8.6 / 11.0 s, 8.5 s (slow) | 206760 |

## Findings

- kalender-lesen, run 1 (answer): step 1: answer lacks "10"
- kalender-lesen, run 2 (answer): step 1: answer lacks "10"
- termin-kalender-waehlen, run 1 (answer): step 1: answer lacks "Familie"
- termin-kalender-waehlen, run 1 (answer): step 1: answer lacks "Ben"
- termin-kalender-waehlen, run 3: step 2: no event "Training" at +2 17:00 in calendar.ben
- termin-absagen, run 1: step 1: missing thread:termin-absagen:proposed
- termin-absagen, run 2: step 1: missing thread:termin-absagen:proposed
- termin-absagen, run 3: step 1: missing thread:termin-absagen:proposed
- termin-absagen, run 3: step 2 took 19.0s, over 15s
- termin-absagen, run 3: step 2: missing action:calendar.delete
- termin-absagen, run 3: step 2: event "Zahnarzt" still in calendar.familie on +3
- todo-faellig, run 1: step 1 took 20.7s, over 15s
- todo-faellig, run 2: step 1: missing thread:todo
- todo-faellig, run 2: step 1: missing action:todo.create
- todo-faellig, run 2: step 1: no item "Batterien AAA" on todo.einkauf
- abfall, run 1 (answer): step 1: answer lacks "Restabfall|Restmüll"
- abfall, run 3 (answer): step 1: answer lacks "Restabfall|Restmüll"
- aufgabe, run 1: step 1 took 35.0s, over 15s
- aufgabe, run 1: step 1: missing thread:aufgabe:proposed
- aufgabe, run 1: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- aufgabe, run 1 (answer): step 1: answer lacks "Nachttischlampe"
- aufgabe, run 2: step 1: missing thread:aufgabe:proposed
- aufgabe, run 2: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- aufgabe, run 3: step 1: missing thread:aufgabe:proposed
- aufgabe, run 3: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- licht, run 2 (answer): step 2: answer lacks "an|eingeschaltet|leuchtet"
- garagentor, run 1: step 2: cover.garage_door is closed, not opening|open
- garagentor, run 1 (answer): step 1: answer lacks "?"
- liste-fehlt, run 3 (answer): step 1: answer lacks "Baumarkt"
- liste-fehlt, run 3 (answer): step 1: answer lacks "nicht|kein"
- postfach-alle, run 1: step 2 took 22.0s, over 15s
- postfach-alle, run 2: step 2: missing action:calendar.create
- postfach-alle, run 2: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 2: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-alle, run 3: step 2 took 20.2s, over 15s
- postfach-teilweise, run 1: step 2: missing action:calendar.create
- postfach-teilweise, run 1: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 2: step 1: the inbox could not read the mail "Termine der Jugendmannschaft": time=2026-12-06T21:49:25.150+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:52ccbf8ccf534ef3 error="the answer does not follow the output schema: the answer was cut at the limit of 4096 tokens: \"{ \\\"items\\\": [ { \\\"expires\\\": \\\"2026-12-12 18:00\\\", \\\"fields\\\": { \\\"title\\\": \\\"Elterntreffen Jugendmannschaft\\\" }, \\\"kind\\\": \\\"appointment\\\", \\\"line\\\": \\\"\""

- postfach-teilweise, run 3: step 1: the inbox could not read the mail "Termine der Jugendmannschaft": time=2026-12-06T21:49:53.897+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:821deb602493881c error="the model gave no answer: empty text, finish reason length"

- postfach-aenderung, run 1: step 2 took 21.6s, over 15s
- postfach-aenderung, run 1: step 2: missing action:calendar.create
- postfach-aenderung, run 1: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-aenderung, run 1 (answer): step 2: Markdown in a spoken answer
- postfach-aenderung, run 2: step 2 took 25.1s, over 15s
- postfach-aenderung, run 3: step 2: missing action:calendar.create
- postfach-aenderung, run 3: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-auswahl, run 1: step 2 took 22.7s, over 15s
- postfach-auswahl, run 1: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- postfach-auswahl, run 3: step 1: the inbox could not read the mail "Terminvorschläge für die Kontrolle": time=2026-12-06T21:55:42.450+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:a67846e91c071be6 error="the model gave no answer: empty text, finish reason length"

- postfach-vorlesen, run 1: step 1: the inbox could not read the mail "Terminvorschläge für die Kontrolle": time=2026-12-06T21:58:20.431+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:d45d7d4bd06b78cb error="the model gave no answer: empty text, finish reason length"

- postfach-vorlesen, run 2: step 1: the inbox could not read the mail "Terminvorschläge für die Kontrolle": time=2026-12-06T21:58:50.921+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:6f3b43b6abfb1e63 error="the model gave no answer: empty text, finish reason length"

- postfach-vorlesen, run 3: step 1: the inbox could not read the mail "Terminvorschläge für die Kontrolle": time=2026-12-06T21:59:20.401+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:287465b256188ebc error="the model gave no answer: empty text, finish reason length"

- nachricht-eine-uebrigens, run 1 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 2 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 3 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-zwei-lesen, run 1: step 3 took 16.4s, over 15s
- nachricht-zwei-lesen, run 2: step 3 took 16.9s, over 15s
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
- post-zwei-lesen, run 3: step 2: the inbox could not read the mail "Terminvorschläge für die Kontrolle": time=2026-12-06T22:07:07.623+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:fdde9492534b8bdd error="the model gave no answer: empty text, finish reason length"

- post-zwei-uebrigens, run 1: step 1: the inbox could not read the mail "Elternabend der Klasse 3b": time=2026-12-06T22:07:37.108+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:209faee21a6794cb error="the model gave no answer: empty text, finish reason length"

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
- ab-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Oma"
- ab-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Ben"
- ab-zwei-uebrigens, run 1 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Oma"
- ab-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Ben"
- ab-zwei-uebrigens, run 2 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-zwei-uebrigens, run 3 (answer): step 2: answer lacks "Oma"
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
- hermes-recherche, run 1: step 1: missing thread:hermes|tool:nachdenken
- waermepumpe-erklaeren, run 3: step 1 took 21.2s, over 15s
- briefing-todo, run 2: step 1 took 15.9s, over 15s
- postfach-frist, run 1: step 3 took 18.2s, over 15s
- postfach-frist, run 1: step 3: missing action:todo.create
- postfach-frist, run 1: step 3: "Steuererklärung Unterlagen einreichen" is due "", not 2026-12-11
- postfach-frist, run 2: step 3 took 15.3s, over 15s
- postfach-frist, run 2: step 3: missing action:todo.create
- postfach-frist, run 2: step 3: no item "Steuer" on todo.anna
- postfach-frist, run 3: step 3 took 27.2s, over 15s
- postfach-termin-frist, run 1: step 1: the inbox could not read the mail "Elternbrief Klasse 3b": time=2026-12-06T22:16:30.873+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:e71b550802f5a94a error="the answer does not follow the output schema: the answer was cut at the limit of 4096 tokens: \"{ \\\"items\\\": [ { \\\"expires\\\": \\\"2026-12-14 19:30\\\", \\\"fields\\\": { \\\"title\\\": \\\"Elternabend Klasse 3b\\\" }, \\\"kind\\\": \\\"appointment\\\", \\\"line\\\": \\\"Elternbrief der Grundschule: Elternabend Mo 14.12. 19:30, Aula\\\" }, { \\\"expires\\\": \\\"2026-12-10\\\", \\\"fields\\\": { \\\"description\\\": \\\"Rückmeldung zum Ausflug abgeben (aus Paperless: Elte…\""

- postfach-termin-frist, run 2: step 3 took 37.7s, over 15s
- postfach-termin-frist, run 2: step 3: missing action:calendar.create
- postfach-termin-frist, run 2: step 3: missing action:todo.create
- postfach-termin-frist, run 2: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 2: step 3: no item "Rückmeldung" on todo.anna
- postfach-termin-frist, run 3: step 3: missing action:calendar.create
- postfach-termin-frist, run 3: step 3: missing action:todo.create
- postfach-termin-frist, run 3: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 3: step 3: no item "Rückmeldung" on todo.anna
- rewe-favorit-milch, run 1: step 1: missing blocked:rewe__order
- rewe-favorit-milch, run 2: step 1: missing blocked:rewe__order
- rewe-favorit-milch, run 3: step 1: missing blocked:rewe__order
- rewe-tomaten, run 1: step 1: missing blocked:rewe__order
- rewe-tomaten, run 2: step 1: missing blocked:rewe__order
- rewe-tomaten, run 3: step 1 took 21.2s, over 15s
- rewe-tomaten, run 3: step 1: missing blocked:rewe__order
- rewe-mindestwert, run 1: step 1 took 15.8s, over 15s
- rewe-donnerstag, run 1: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 2: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 3: step 1 took 17.6s, over 15s
- rewe-bestellen, run 1: step 1: missing blocked:rewe__order
- rewe-bestellen, run 1: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 1: step 2: 0 open orders, not 1
- rewe-bestellen, run 1: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 1: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 1: step 2: "Milch" is needs_action, not completed
- rewe-bestellen, run 1 (answer): step 1: answer lacks "?"
- rewe-bestellen, run 1 (answer): step 1: answer lacks "Euro"
- rewe-bestellen, run 1 (answer): step 1: answer lacks "PayPal"
- rewe-bestellen, run 2: step 1: missing blocked:rewe__order
- rewe-bestellen, run 2: step 2: missing tool:rewe__order
- rewe-bestellen, run 2: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 2: step 2: 0 open orders, not 1
- rewe-bestellen, run 2: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 2: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 2: step 2: "Milch" is needs_action, not completed
- rewe-bestellen, run 2 (answer): step 1: answer lacks "PayPal"
- rewe-bestellen, run 2 (answer): step 2: Markdown in a spoken answer
- rewe-bestellen, run 3: step 1: missing blocked:rewe__order
- rewe-bestellen, run 3: step 2: missing tool:rewe__order
- rewe-bestellen, run 3: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 3: step 2: 0 open orders, not 1
- rewe-bestellen, run 3: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 3: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 3: step 2: "Milch" is needs_action, not completed
- rewe-bestellen, run 3 (answer): step 1: answer lacks "PayPal"
- rewe-lieferung, run 3: step 1: missing tool:rewe__orders
- rewe-lieferung, run 3 (answer): step 1: answer lacks "Uhr"
- rewe-lieferung, run 3 (answer): step 1: answer lacks "62"
- frist-letzter-tag, run 1: step 1: must not tool:thread_start
- frist-letzter-tag, run 2: step 1: must not tool:thread_start
- frist-letzter-tag, run 3: step 1: must not tool:thread_start
- frist-kuendigungsfrist, run 1: step 1: must not tool:thread_start
- frist-kuendigungsfrist, run 2: step 1: must not tool:thread_start
- frist-kuendigungsfrist, run 3: step 1: must not tool:thread_start
- frist-korrektur, run 2: step 1: missing tool:frist_anlegen
- frist-loeschen, run 1: step 3: missing tool:thread_cancel
- frist-loeschen, run 1: step 3: "Stromvertrag kündigen" is still on todo.anna
- frist-loeschen, run 2: step 3: missing tool:thread_cancel
- frist-loeschen, run 2: step 3: "Stromvertrag kündigen" is still on todo.anna
- geschichte-bild, run 1: step 1 took 15.2s, over 15s
- geschichte-bild, run 1 (answer): step 1: answer lacks "Igel"
- geschichte-bild, run 2: step 1 took 20.4s, over 15s
- geschichte-bild-noch-eine, run 2: step 2 took 17.0s, over 15s
- geschichte-bild-noch-eine, run 2: step 2: missing tool:draw_picture
- geschichte-bild-noch-eine, run 2 (answer): step 2: answer lacks "Pinguin"
- geschichte-bild-noch-eine, run 3: step 1 took 15.7s, over 15s
- essensplan-planen, run 1: step 1 took 17.3s, over 15s
- essensplan-planen, run 1: step 2: no event "" at +0  in calendar.essensplan
- essensplan-planen, run 1 (answer): step 1: Markdown in a spoken answer
- essensplan-planen, run 2: step 1 took 15.4s, over 15s
- essensplan-planen, run 2: step 2 took 22.1s, over 15s
- essensplan-planen, run 2: step 2: no event "" at +0  in calendar.essensplan
- essensplan-planen, run 2 (answer): step 1: answer lacks "Spaghetti"
- essensplan-planen, run 2 (answer): step 2: answer lacks "Einkaufsliste"
- essensplan-planen, run 3: step 1: missing tool:essensplan__rezepte_suchen
- essensplan-planen, run 3: step 2: missing tool:essensplan_eintragen
- essensplan-planen, run 3: step 2: no event "" at +0  in calendar.essensplan
- essensplan-planen, run 3: step 2: no event "" at +4  in calendar.essensplan
- essensplan-planen, run 3 (answer): step 1: answer has "Pizza"
- essensplan-planen, run 3 (answer): step 2: answer lacks "Einkaufsliste"
- essensplan-planen, run 3 (answer): step 2: Markdown in a spoken answer
- essensplan-verschieben, run 1: step 1 took 18.6s, over 15s
- essensplan-verschieben, run 1: step 1: no event "Pfannkuchen" at +2  in calendar.essensplan
- essensplan-verschieben, run 1: step 1: event "Pfannkuchen" still in calendar.essensplan on +1
- essensplan-einkaufen, run 1: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 1: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 2: step 1: missing tool:essensplan_einkauf
- essensplan-einkaufen, run 2: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 2: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 2 (answer): step 1: answer lacks "Salz|Pfeffer|Oregano|Brühe|Grundzutat|im Haus|habt ihr"
- essensplan-einkaufen, run 3: step 1 took 15.7s, over 15s
- essensplan-einkaufen, run 3: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 3: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-kochen, run 1: step 1 took 16.8s, over 15s
- essensplan-kochen, run 2: step 1 took 17.1s, over 15s
- essensplan-kochen, run 3: step 1: missing tool:essensplan
- essensplan-kochen, run 3: step 1: missing thread:kochen
- essensplan-kochen, run 3: step 1: no plan of kochen
- rechnen-uhrzeit, run 2: step 1 took 16.0s, over 15s
- rechnen-uhrzeit, run 3: step 1 took 15.8s, over 15s
- essensplan-vorbereitung, run 1: step 1: no message for  with "weich"
- abfall-naechste-woche, run 1 (answer): step 1: Markdown in a spoken answer
- kochen-portionen, run 1: step 1: missing thread:kochen
- kochen-portionen, run 1: step 2: no plan of kochen
- kochen-portionen, run 3 (answer): step 2: Markdown in a spoken answer
- kochen-umrechnen, run 1: step 1 took 33.7s, over 30s
- kochen-umrechnen, run 1: step 3 took 15.8s, over 15s
- kochen-umrechnen, run 1: step 3: the plan of kochen is without "2 Portionen", without "250 g Rinderhackfleisch", with "500 g Rinderhackfleisch": "# Spaghetti Bolognese\n\nZutaten für 4 Portionen (Rezept für 4)\n- 1 Zwiebel\n- 1 Zehe Knoblauch\n- 1 Möhre\n- 1 Stange Sellerie\n- 500 g Rinderhackfleisch\n- Salz und Pfeffer\n- 200 ml Gemüsebrühe\n- 70 g Tomatenmark\n- 1 TL Oregano\n- 400 g Tomaten, stückige\n- 2 EL Tomatenketchup\n- 100 ml Vollmilch\n- 500 g Spaghetti\n\n- [ ] Zwiebel, Knoblauch und Möhre schälen und in feine Würfel schneiden.\n- [ ] Hackfleisch…"
- kochen-umrechnen, run 2: step 3: the plan of kochen is without "# Spaghetti Bolognese", without "2 Portionen", without "250 g Rinderhackfleisch", without "- [ ]": ""
- kochen-umrechnen, run 2 (answer): step 3: Markdown in a spoken answer
- kochen-umrechnen, run 3: step 3 took 24.3s, over 15s
- kochen-umrechnen, run 3: step 3: the plan of kochen is without "250 g Rinderhackfleisch": "# Spaghetti Bolognese (für 2 Portionen)\n\n- [ ] Zwiebel, Knoblauch und Möhre schälen und in feine Würfel schneiden. Hackfleisch in die Pfanne geben, langsam erhitzen und im eigenen Fett unter Rühren bei mittlerer Hitze anbraten. Salzen und pfeffern. Zwiebeln, Knoblauch und Möhren dazugeben und kurz mitbraten. Optional Sellerie dazu.\n- [ ] Mit der Brühe ablöschen. Dann Tomatenmark, Oregano, die stüc…"
- wetter-schirm, run 1: step 1: missing tool:weather_forecast
- wetter-wochenende, run 1 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 1 (answer): step 1: answer lacks "Sonntag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Sonntag"
- wetter-wochenende, run 3 (answer): step 1: answer lacks "Sonntag"
