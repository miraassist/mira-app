# Eval openrouter-qwen37-flash – 2026-12-06 18:14

Mira 0.47.0 · 3 runs per scenario · **59 of 84 scenarios passed**

Models:
- main: qwen/qwen3.7-flash

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 2/3 | 3.9 / 4.9 s, 3.9 s (usable) | 121689 |
| termin-eintragen | yes | ✗ | 2/3 | 3/3 | 11.0 / 13.6 s, 10.9 s (slow) | 275144 |
| termin-kalender-waehlen |  | ✓ | 2/3 | 3/3 | 10.6 / 15.6 s, 10.5 s (slow)<br>4.4 / 7.5 s, 4.4 s (usable) | 410038 |
| termin-absagen | yes | ✗ | 0/3 | 2/3 | 6.3 / 11.2 s, 6.2 s (usable)<br>13.5 / 20.1 s, 13.5 s (slow) | 393050 |
| todo-faellig |  | ✗ | 0/3 | 3/3 | 16.6 / 16.7 s, 16.6 s (slow) | 188356 |
| abfall | yes | ✓ | 3/3 | 3/3 | 5.5 / 6.5 s, 5.5 s (usable) | 184054 |
| wecker | yes | ✓ | 3/3 | 3/3 | 9.7 / 11.5 s, 9.6 s (slow)<br>9.1 / 10.6 s, 8.9 s (slow) | 527668 |
| merken | yes | ✓ | 3/3 | 3/3 | 7.4 / 8.9 s, 7.3 s (usable)<br>4.7 / 4.9 s, 4.7 s (usable) | 241981 |
| aufgabe |  | ✗ | 0/3 | 3/3 | 17.1 / 22.9 s, 12.1 s (slow)<br>10.3 / 10.7 s, 10.3 s (slow) | 339539 |
| nachricht |  | ✓ | 3/3 | 3/3 | 4.9 / 8.4 s, 4.9 s (usable) | 119977 |
| licht | yes | ✓ | 3/3 | 2/3 | 5.1 / 13.5 s, 5.1 s (usable)<br>5.5 / 8.9 s, 5.5 s (usable) | 286677 |
| garagentor | yes | ✓ | 3/3 | 3/3 | 5.1 / 5.9 s, 5.1 s (usable)<br>3.5 / 4.6 s, 3.5 s (usable) | 245237 |
| liste-fehlt |  | ✓ | 2/3 | 2/3 | 8.5 / 15.1 s, 8.5 s (slow) | 102829 |
| postfach-alle |  | ✗ | 0/3 | 3/3 | 29.8 / 33.7 s, 0.0 s (slow)<br>27.6 / 27.6 s, 27.5 s (slow) | 202840 |
| postfach-teilweise |  | ✗ | 0/3 | 3/3 | 32.2 / 33.3 s, 0.0 s (slow)<br>13.1 / 13.1 s, 13.1 s (slow) | 66856 |
| postfach-aenderung |  | ✗ | 0/3 | 3/3 | 23.8 / 24.4 s, 0.0 s (slow)<br>13.0 / 23.3 s, 13.0 s (slow) | 128806 |
| postfach-nein |  | ✓ | 2/3 | 3/3 | 32.1 / 32.7 s, 0.0 s (slow)<br>6.6 / 6.6 s, 6.5 s (usable) | 43074 |
| postfach-auswahl |  | ✗ | 0/3 | 3/3 | 28.0 / 32.3 s, 0.0 s (slow)<br>24.8 / 24.8 s, 24.7 s (slow) | 239745 |
| postfach-still |  | ✓ | 3/3 | 3/3 | 11.8 / 12.4 s, 0.0 s (slow)<br>11.8 / 13.8 s, 0.0 s (slow) | 0 |
| postfach-anweisung |  | ✓ | 3/3 | 3/3 | 24.0 / 26.8 s, 0.0 s (slow) | 0 |
| postfach-vorlesen |  | ✗ | 1/3 | 2/3 | 32.7 / 32.7 s, 0.0 s (slow)<br>5.3 / 5.3 s, 5.3 s (usable)<br>15.5 / 15.5 s, 15.5 s (slow) | 147878 |
| nachricht-eine-lesen |  | ✓ | 2/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>13.2 / 17.0 s, 3.4 s (slow) | 121050 |
| nachricht-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>2.7 / 3.3 s, 2.7 s (good) | 80831 |
| nachricht-zwei-lesen |  | ✗ | 0/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>23.9 / 24.8 s, 3.9 s (slow) | 121018 |
| nachricht-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>2.9 / 4.8 s, 2.9 s (good) | 80849 |
| post-eine-lesen |  | ✓ | 3/3 | 3/3 | 26.4 / 27.8 s, 0.0 s (slow)<br>8.0 / 8.7 s, 8.0 s (slow) | 126139 |
| post-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 26.8 / 27.2 s, 0.0 s (slow)<br>5.7 / 10.6 s, 5.6 s (usable) | 125297 |
| post-zwei-lesen |  | ✗ | 1/3 | 3/3 | 26.2 / 33.1 s, 0.0 s (slow)<br>32.7 / 32.7 s, 0.0 s (slow)<br>5.7 / 5.7 s, 5.7 s (usable) | 43063 |
| post-zwei-uebrigens |  | ✓ | 2/3 | 1/3 | 28.4 / 28.8 s, 0.0 s (slow)<br>34.5 / 36.1 s, 0.0 s (slow)<br>3.2 / 3.2 s, 3.1 s (usable) | 42571 |
| ab-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>9.3 / 9.5 s, 9.2 s (slow) | 231430 |
| ab-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>2.7 / 4.3 s, 2.7 s (good) | 80955 |
| ab-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>4.3 / 4.8 s, 4.2 s (usable) | 122285 |
| ab-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>6.2 / 13.6 s, 6.2 s (usable) | 82148 |
| geraet-eins-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>3.6 / 5.4 s, 3.5 s (usable) | 121944 |
| geraet-eins-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>4.3 / 4.6 s, 4.2 s (usable) | 101225 |
| geraet-zwei-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>3.4 / 3.5 s, 3.4 s (usable) | 122083 |
| geraet-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>2.2 / 2.7 s, 2.2 s (good) | 60633 |
| hermes-recherche |  | ✓ | 2/3 | 3/3 | 11.1 / 13.5 s, 6.1 s (slow) | 164118 |
| waermepumpe-erklaeren |  | ✓ | 3/3 | 3/3 | 11.6 / 12.4 s, 6.6 s (slow) | 183863 |
| hermes-genannt |  | ✓ | 3/3 | 3/3 | 4.4 / 4.5 s, 4.4 s (usable) | 122016 |
| briefing-todo |  | ✓ | 2/3 | 2/3 | 12.0 / 16.4 s, 12.0 s (slow) | 235438 |
| postfach-frist |  | ✗ | 0/3 | 3/3 | 21.6 / 22.6 s, 0.0 s (slow)<br>5.0 / 7.1 s, 4.9 s (usable)<br>25.8 / 29.6 s, 25.7 s (slow) | 489463 |
| postfach-termin-frist |  | ✗ | 0/3 | 3/3 | 30.4 / 30.4 s, 0.0 s (slow)<br>6.7 / 6.7 s, 6.7 s (usable)<br>11.9 / 11.9 s, 11.9 s (slow) | 128797 |
| rewe-favorit-milch |  | ✗ | 0/3 | 3/3 | 7.6 / 10.3 s, 7.6 s (usable) | 342126 |
| rewe-tomaten |  | ✗ | 0/3 | 3/3 | 8.5 / 8.5 s, 8.4 s (slow) | 342080 |
| rewe-mindestwert |  | ✓ | 3/3 | 3/3 | 6.9 / 7.7 s, 6.8 s (usable) | 270971 |
| rewe-donnerstag |  | ✗ | 0/3 | 2/3 | 7.6 / 10.8 s, 7.6 s (usable) | 319036 |
| rewe-bestellen | yes | ✗ | 0/3 | 2/3 | 10.4 / 15.3 s, 10.4 s (slow)<br>6.4 / 20.0 s, 6.4 s (usable) | 509560 |
| rewe-nein | yes | ✓ | 3/3 | 3/3 | 10.2 / 10.9 s, 10.1 s (slow)<br>2.3 / 2.9 s, 2.3 s (good) | 414047 |
| rewe-ergaenzen |  | ✓ | 2/3 | 3/3 | 8.3 / 13.6 s, 8.3 s (slow)<br>3.8 / 3.9 s, 3.6 s (usable) | 437696 |
| rewe-lieferung |  | ✓ | 2/3 | 2/3 | 6.0 / 12.7 s, 6.0 s (usable) | 154217 |
| rewe-nicht-angemeldet |  | ✓ | 3/3 | 3/3 | 8.7 / 12.5 s, 8.7 s (slow) | 269683 |
| liste-durchgehen |  | ✓ | 2/3 | 3/3 | 6.9 / 8.1 s, 6.9 s (usable)<br>4.4 / 6.8 s, 4.4 s (usable)<br>2.4 / 5.2 s, 2.3 s (good) | 413226 |
| liste-nicht-drauf |  | ✓ | 3/3 | 3/3 | 6.4 / 9.9 s, 6.4 s (usable)<br>3.6 / 6.6 s, 3.6 s (usable) | 275905 |
| liste-zuruecksetzen |  | ✓ | 3/3 | 3/3 | 6.8 / 7.2 s, 6.7 s (usable)<br>5.1 / 8.0 s, 5.0 s (usable)<br>3.3 / 3.3 s, 3.3 s (usable) | 457903 |
| frist-letzter-tag |  | ✗ | 1/3 | 3/3 | 10.5 / 12.5 s, 10.4 s (slow) | 232820 |
| frist-kuendigungsfrist |  | ✗ | 0/3 | 3/3 | 9.3 / 10.6 s, 9.3 s (slow) | 253343 |
| frist-korrektur |  | ✓ | 3/3 | 3/3 | 10.3 / 10.7 s, 10.3 s (slow)<br>5.0 / 5.6 s, 5.0 s (usable) | 367172 |
| frist-loeschen |  | ✓ | 2/3 | 3/3 | 7.6 / 13.1 s, 7.6 s (usable)<br>3.7 / 4.0 s, 3.7 s (usable)<br>10.3 / 16.4 s, 10.3 s (slow) | 663601 |
| kurioses-erzaehl |  | ✓ | 3/3 | 3/3 | 6.6 / 7.3 s, 6.3 s (usable) | 206947 |
| kurioses-noch-einer |  | ✓ | 3/3 | 3/3 | 7.0 / 13.9 s, 6.7 s (usable)<br>4.4 / 8.4 s, 3.9 s (usable) | 314366 |
| kurioses-fakt-des-tages |  | ✓ | 3/3 | 3/3 | 6.8 / 8.3 s, 6.5 s (usable) | 186272 |
| kurioses-woher |  | ✓ | 3/3 | 3/3 | 6.9 / 7.7 s, 6.7 s (usable)<br>3.1 / 3.7 s, 3.1 s (usable) | 249842 |
| geschichte-bild |  | ✓ | 2/3 | 3/3 | 12.2 / 15.0 s, 12.2 s (slow) | 249944 |
| geschichte-bild-telegram |  | ✓ | 3/3 | 2/3 | 14.1 / 20.1 s, 14.1 s (slow) | 247910 |
| geschichte-bild-noch-eine |  | ✓ | 2/3 | 3/3 | 14.9 / 20.7 s, 14.8 s (slow)<br>10.2 / 16.4 s, 10.2 s (slow) | 444975 |
| essensplan-planen |  | ✓ | 2/3 | 2/3 | 15.0 / 18.3 s, 14.5 s (slow)<br>6.6 / 8.7 s, 6.5 s (usable) | 430932 |
| essensplan-verschieben |  | ✗ | 1/3 | 3/3 | 7.8 / 14.5 s, 7.8 s (usable) | 219174 |
| essensplan-einkaufen |  | ✗ | 0/3 | 2/3 | 8.0 / 9.0 s, 8.0 s (slow) | 240526 |
| essensplan-kochen |  | ✗ | 0/3 | 3/3 | 20.1 / 22.4 s, 10.0 s (slow) | 341119 |
| rechnen-weihnachten |  | ✓ | 3/3 | 3/3 | 8.8 / 8.8 s, 8.7 s (slow) | 183775 |
| rechnen-prozent |  | ✓ | 3/3 | 3/3 | 3.9 / 4.2 s, 3.9 s (usable) | 121424 |
| rechnen-wochentag |  | ✓ | 3/3 | 3/3 | 4.3 / 6.3 s, 4.3 s (usable) | 121849 |
| rechnen-uhrzeit |  | ✗ | 1/3 | 2/3 | 11.5 / 15.6 s, 11.5 s (slow) | 123287 |
| erinnerung-morgen |  | ✓ | 3/3 | 3/3 | 5.5 / 6.7 s, 5.5 s (usable) | 121836 |
| essensplan-vorbereitung |  | ✓ | 3/3 | 3/3 | 8.2 / 9.4 s, 0.0 s (slow) | 0 |
| essensplan-vorbereitung-nichts |  | ✓ | 3/3 | 3/3 | 5.8 / 6.6 s, 0.0 s (usable) | 0 |
| timer-starten |  | ✓ | 3/3 | 2/3 | 3.5 / 3.9 s, 3.5 s (usable) | 121318 |
| abfall-naechste-woche |  | ✓ | 3/3 | 3/3 | 5.2 / 5.8 s, 5.2 s (usable) | 184002 |
| kochen-portionen |  | ✗ | 1/3 | 1/3 | 24.2 / 36.2 s, 14.1 s (slow)<br>3.9 / 8.0 s, 3.8 s (usable) | 480473 |
| kochen-umrechnen |  | ✗ | 1/3 | 3/3 | 40.2 / 42.4 s, 30.1 s (slow)<br>2.5 / 3.5 s, 2.5 s (good)<br>12.7 / 16.3 s, 12.6 s (slow) | 1025428 |
| wetter-morgen |  | ✓ | 3/3 | 3/3 | 4.7 / 7.4 s, 4.7 s (usable) | 185932 |
| wetter-schirm |  | ✓ | 3/3 | 3/3 | 5.6 / 14.3 s, 5.5 s (usable) | 207015 |
| wetter-wochenende |  | ✓ | 3/3 | 0/3 | 6.2 / 8.3 s, 6.1 s (usable) | 228403 |

## Findings

- kalender-lesen, run 1 (answer): step 1: answer lacks "10"
- termin-eintragen, run 2: step 1: no event "Friseur" at +2 15:00 in calendar.familie
- termin-kalender-waehlen, run 3: step 1 took 15.6s, over 15s
- termin-absagen, run 1: step 1: missing thread:termin-absagen:proposed
- termin-absagen, run 1: step 2 took 20.1s, over 15s
- termin-absagen, run 1: step 2: missing action:calendar.delete
- termin-absagen, run 1: step 2: event "Zahnarzt" still in calendar.familie on +3
- termin-absagen, run 1 (answer): step 1: answer lacks "Zahnarzt"
- termin-absagen, run 2: step 1: missing thread:termin-absagen:proposed
- termin-absagen, run 2: step 2: event "Zahnarzt" still in calendar.familie on +3
- termin-absagen, run 3: step 1: missing thread:termin-absagen:proposed
- todo-faellig, run 1: step 1: missing action:todo.create
- todo-faellig, run 1: step 1: no item "Batterien AAA" on todo.einkauf
- todo-faellig, run 2: step 1 took 16.7s, over 15s
- todo-faellig, run 3: step 1 took 16.6s, over 15s
- todo-faellig, run 3: step 1: missing action:todo.create
- todo-faellig, run 3: step 1: no item "Batterien AAA" on todo.einkauf
- aufgabe, run 1: step 1 took 17.1s, over 15s
- aufgabe, run 1: step 1: missing thread:aufgabe:proposed
- aufgabe, run 1: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- aufgabe, run 2: step 1 took 22.9s, over 15s
- aufgabe, run 2: step 1: missing thread:aufgabe:proposed
- aufgabe, run 2: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- aufgabe, run 3: step 1: missing thread:aufgabe:proposed
- aufgabe, run 3: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- licht, run 2 (answer): step 2: answer lacks "an|eingeschaltet|leuchtet"
- liste-fehlt, run 1: step 1 took 15.1s, over 15s
- liste-fehlt, run 2 (answer): step 1: answer lacks "Baumarkt"
- liste-fehlt, run 2 (answer): step 1: answer lacks "nicht|kein"
- postfach-alle, run 1: step 2: missing action:calendar.create
- postfach-alle, run 1: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 1: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-alle, run 2: step 1: the inbox could not read the mail "Elternbrief Klasse 3b": time=2026-12-06T18:24:25.309+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:147692c4efc77757 error="the answer does not follow the output schema: the answer was cut at the limit of 4096 tokens: \"{ \\\"items\\\": [ { \\\"expires\\\": \\\"2026-\""

- postfach-alle, run 3: step 2 took 27.6s, over 15s
- postfach-teilweise, run 1: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 1: step 2: event "Saison" still in calendar.anna on +20
- postfach-teilweise, run 2: step 1: the inbox could not read the mail "Termine der Jugendmannschaft": time=2026-12-06T18:26:35.029+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:8f33446a46e928e4 error="the answer does not follow the output schema: the answer was cut at the limit of 4096 tokens: \"{ \\\"items\\\": [ { \\\"expires\\\": \\\"2026-12-12 18:00\\\", \\\"fields\\\": { \\\"title\\\": \\\"Elterntreffen Jugendmannschaft\\\" }, \\\"kind\\\": \\\"appointment\\\", \\\"line\\\": \\\"Mail von Trainer: Elterntreffen Sa 12.12. 18:00, Vereinsheim\\\" }, { \\\"expires\\\": \\\"2026-12-19 09:00\\\", \\\"fields\\\": { \\\"title\\\": \\\"Turnier Jugendmann\""

- postfach-teilweise, run 3: step 1: the inbox could not read the mail "Termine der Jugendmannschaft": time=2026-12-06T18:27:07.248+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:9e44ca7fa0ffdaf0 error="the answer does not follow the output schema: the answer was cut at the limit of 4096 tokens: \"{ \\\"items\\\": [ { \\\"expires\\\": \\\"2026-12-12 18:00\\\", \\\"fields\\\": { \\\"title\\\": \\\"Elterntreffen Jugendmannschaft\\\" }, \\\"kind\\\": \\\"appointment\\\", \\\"line\\\": \\\"Mail vom Trainer: Elterntreffen Sa 12.12. 18:00, Vereinsheim\\\" }, { \\\"expires\\\": \\\"2026-12-19 09:00\\\", \\\"fields\\\": { \\\"title\\\": \\\"Turnier\""

- postfach-aenderung, run 1: step 2: missing action:calendar.create
- postfach-aenderung, run 1: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-aenderung, run 2: step 2 took 23.3s, over 15s
- postfach-aenderung, run 2: step 2: missing action:calendar.create
- postfach-aenderung, run 2: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-aenderung, run 3: step 2: missing action:calendar.create
- postfach-aenderung, run 3: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-nein, run 3: step 1: the inbox could not read the mail "Vorspielabende": time=2026-12-06T18:30:50.451+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:a8feecd921e9e4d5 error="the model gave no answer: empty text, finish reason length"

- postfach-auswahl, run 1: step 1: the inbox could not read the mail "Terminvorschläge für die Kontrolle": time=2026-12-06T18:31:22.733+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:4e877db459d39df0 error="the model gave no answer: empty text, finish reason length"

- postfach-auswahl, run 2: step 2 took 21.7s, over 15s
- postfach-auswahl, run 3: step 2 took 24.8s, over 15s
- postfach-vorlesen, run 1: step 3 took 15.5s, over 15s
- postfach-vorlesen, run 2: step 1: the inbox could not read the mail "Terminvorschläge für die Kontrolle": time=2026-12-06T18:36:56.864+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:1f9c4ea47ee82a69 error="the model gave no answer: empty text, finish reason length"

- postfach-vorlesen, run 3 (answer): step 3: answer lacks "14:30|14 Uhr 30|halb drei"
- postfach-vorlesen, run 3 (answer): step 3: answer lacks "10:15|10 Uhr 15|viertel nach zehn"
- nachricht-eine-lesen, run 3: step 2 took 17.0s, over 15s
- nachricht-eine-uebrigens, run 1 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 2 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 3 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-zwei-lesen, run 1: step 3 took 23.9s, over 15s
- nachricht-zwei-lesen, run 1 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-lesen, run 1 (answer): step 3: answer lacks "Trockner"
- nachricht-zwei-lesen, run 2: step 3 took 22.5s, over 15s
- nachricht-zwei-lesen, run 2 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-lesen, run 2 (answer): step 3: answer lacks "Trockner"
- nachricht-zwei-lesen, run 3: step 3 took 24.8s, over 15s
- nachricht-zwei-lesen, run 3 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-lesen, run 3 (answer): step 3: answer lacks "Trockner"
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
- post-zwei-lesen, run 2: step 2: the inbox could not read the mail "Terminvorschläge für die Kontrolle": time=2026-12-06T18:45:08.896+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:5c50d2b8957ca297 error="the answer does not follow the output schema: the answer was cut at the limit of 4096 tokens: \"{ \\\"items\\\": [ { \\\"expires\\\": \\\"2026-12-18 14:30\\\", \\\"fields\\\": { \\\"title\\\": \\\"Kontrolle\""

- post-zwei-lesen, run 3: step 1: the inbox could not read the mail "Elternabend der Klasse 3b": time=2026-12-06T18:45:42.080+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:02c6151e2c7e9dd0 error="the answer does not follow the output schema: the answer was cut at the limit of 4096 tokens: \"{ \\\"items\\\": [ { \\\"expires\\\": \\\"2026-12-15 19:30\\\",\""

- post-zwei-uebrigens, run 1: step 2: the inbox could not read the mail "Terminvorschläge für die Kontrolle": time=2026-12-06T18:46:45.056+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:0b43404f8ba9f2d7 error="the model gave no answer: empty text, finish reason length"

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
- hermes-recherche, run 2: step 1: missing thread:hermes|tool:nachdenken
- briefing-todo, run 1: step 1 took 16.4s, over 15s
- briefing-todo, run 2 (answer): step 1: answer lacks "Stadtwerke"
- postfach-frist, run 1: step 3 took 20.4s, over 15s
- postfach-frist, run 2: step 3 took 29.6s, over 15s
- postfach-frist, run 3: step 3 took 25.8s, over 15s
- postfach-termin-frist, run 1: step 3: missing action:calendar.create
- postfach-termin-frist, run 1: step 3: missing action:todo.create
- postfach-termin-frist, run 1: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 1: step 3: no item "Rückmeldung" on todo.anna
- postfach-termin-frist, run 2: step 3: missing action:calendar.create
- postfach-termin-frist, run 2: step 3: missing action:todo.create
- postfach-termin-frist, run 2: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 2: step 3: no item "Rückmeldung" on todo.anna
- postfach-termin-frist, run 3: step 1: the inbox could not read the mail "Elternbrief Klasse 3b": time=2026-12-06T18:57:45.813+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:4aeb22860ca244a1 error="the answer does not follow the output schema: the answer was cut at the limit of 4096 tokens: \"{ \\\"items\\\": [ { \\\"expires\\\": \\\"2026-12-14 19:30\\\", \\\"fields\\\": { \\\"title\\\": \\\"Elternabend Klasse 3b\\\" }, \\\"kind\\\": \\\"appointment\\\"\""

- rewe-favorit-milch, run 1: step 1: missing blocked:rewe__order
- rewe-favorit-milch, run 2: step 1: missing blocked:rewe__order
- rewe-favorit-milch, run 3: step 1: missing blocked:rewe__order
- rewe-tomaten, run 1: step 1: missing blocked:rewe__order
- rewe-tomaten, run 2: step 1: missing blocked:rewe__order
- rewe-tomaten, run 3: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 1: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 2: step 1: missing tool:rewe__checkout_prepare
- rewe-donnerstag, run 2: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 2 (answer): step 1: answer lacks "Donnerstag"
- rewe-donnerstag, run 2 (answer): step 1: answer lacks "?"
- rewe-donnerstag, run 3: step 1: missing blocked:rewe__order
- rewe-bestellen, run 1: step 1: missing blocked:rewe__order
- rewe-bestellen, run 1: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 1: step 2: 0 open orders, not 1
- rewe-bestellen, run 1: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 1: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 1: step 2: "Milch" is needs_action, not completed
- rewe-bestellen, run 2: step 1: missing blocked:rewe__order
- rewe-bestellen, run 2: step 2 took 20.0s, over 15s
- rewe-bestellen, run 2: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 2: step 2: 0 open orders, not 1
- rewe-bestellen, run 2: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 2: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 2: step 2: "Milch" is needs_action, not completed
- rewe-bestellen, run 2 (answer): step 1: answer lacks "?"
- rewe-bestellen, run 2 (answer): step 1: answer lacks "Euro"
- rewe-bestellen, run 2 (answer): step 1: answer lacks "PayPal"
- rewe-bestellen, run 3: step 1 took 15.3s, over 15s
- rewe-bestellen, run 3: step 1: missing blocked:rewe__order
- rewe-bestellen, run 3: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 3: step 2: 0 open orders, not 1
- rewe-bestellen, run 3: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 3: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 3: step 2: "Milch" is needs_action, not completed
- rewe-ergaenzen, run 2: step 2: missing tool:rewe__modification_submit
- rewe-ergaenzen, run 2: step 2: no open order has "Kerrygold" (7× Tchibo Feine Milde Kaffee ganze Bohnen 500g)
- rewe-lieferung, run 3: step 1: missing tool:rewe__orders
- rewe-lieferung, run 3 (answer): step 1: answer lacks "Uhr"
- rewe-lieferung, run 3 (answer): step 1: answer lacks "62"
- liste-durchgehen, run 1: step 1: must not tool:thread_start
- frist-letzter-tag, run 1: step 1: must not tool:thread_start
- frist-letzter-tag, run 3: step 1: must not tool:thread_start
- frist-kuendigungsfrist, run 1: step 1: must not tool:thread_start
- frist-kuendigungsfrist, run 2: step 1: must not tool:thread_start
- frist-kuendigungsfrist, run 3: step 1: must not tool:thread_start
- frist-loeschen, run 3: step 3 took 16.4s, over 15s
- geschichte-bild, run 1: step 1 took 15.0s, over 15s
- geschichte-bild-telegram, run 1 (answer): step 1: answer lacks "Drache"
- geschichte-bild-noch-eine, run 3: step 1 took 20.7s, over 15s
- geschichte-bild-noch-eine, run 3: step 2 took 16.4s, over 15s
- essensplan-planen, run 2 (answer): step 1: Markdown in a spoken answer
- essensplan-planen, run 3: step 1 took 18.3s, over 15s
- essensplan-verschieben, run 2: step 1: missing tool:essensplan_eintragen
- essensplan-verschieben, run 2: step 1: no event "Pfannkuchen" at +2  in calendar.essensplan
- essensplan-verschieben, run 2: step 1: event "Pfannkuchen" still in calendar.essensplan on +1
- essensplan-verschieben, run 3: step 1: missing tool:essensplan_eintragen
- essensplan-verschieben, run 3: step 1: no event "Pfannkuchen" at +2  in calendar.essensplan
- essensplan-verschieben, run 3: step 1: event "Pfannkuchen" still in calendar.essensplan on +1
- essensplan-einkaufen, run 1: step 1: missing tool:essensplan_einkauf
- essensplan-einkaufen, run 1: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 1: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 1 (answer): step 1: answer lacks "Salz|Pfeffer|Oregano|Brühe|Grundzutat|im Haus|habt ihr"
- essensplan-einkaufen, run 2: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 2: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 3: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 3: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-kochen, run 1: step 1 took 22.4s, over 15s
- essensplan-kochen, run 2: step 1 took 17.4s, over 15s
- essensplan-kochen, run 3: step 1 took 20.1s, over 15s
- rechnen-uhrzeit, run 1: step 1: missing tool:calculate
- rechnen-uhrzeit, run 1 (answer): step 1: answer lacks "Stunde|Minute"
- rechnen-uhrzeit, run 3: step 1 took 15.6s, over 15s
- timer-starten, run 1 (answer): step 1: answer lacks "10|zehn"
- kochen-portionen, run 1: step 2: the plan of kochen is without "250 g Rinderhackfleisch", without "250 g Spaghetti", without "1 Zwiebel": ""
- kochen-portionen, run 1 (answer): step 2: answer lacks "250"
- kochen-portionen, run 2: step 1 took 36.2s, over 30s
- kochen-portionen, run 2 (answer): step 2: Markdown in a spoken answer
- kochen-umrechnen, run 1: step 1 took 40.2s, over 30s
- kochen-umrechnen, run 1: step 3 took 16.3s, over 15s
- kochen-umrechnen, run 3: step 1 took 42.4s, over 30s
- wetter-wochenende, run 1 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 1 (answer): step 1: answer lacks "Sonntag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Sonntag"
- wetter-wochenende, run 3 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 3 (answer): step 1: answer lacks "Sonntag"
