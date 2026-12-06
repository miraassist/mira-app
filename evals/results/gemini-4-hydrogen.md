# Eval gemini-4-hydrogen – 2026-12-06 09:06

Mira 0.47.0 · 3 runs per scenario · **73 of 84 scenarios passed**

Models:
- main: gemini-4-hydrogen

Measured again on their own: aufgabe (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-alle (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-teilweise (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-aenderung (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-nein (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-auswahl (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-still (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-anweisung (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-vorlesen (2026-12-06 17:55, Mira 0.47.0, 3 runs); nachricht-eine-lesen (2026-12-06 17:55, Mira 0.47.0, 3 runs); nachricht-eine-uebrigens (2026-12-06 17:55, Mira 0.47.0, 3 runs); nachricht-zwei-lesen (2026-12-06 17:55, Mira 0.47.0, 3 runs); nachricht-zwei-uebrigens (2026-12-06 17:55, Mira 0.47.0, 3 runs); post-eine-lesen (2026-12-06 17:55, Mira 0.47.0, 3 runs); post-eine-uebrigens (2026-12-06 17:55, Mira 0.47.0, 3 runs); post-zwei-lesen (2026-12-06 17:55, Mira 0.47.0, 3 runs); post-zwei-uebrigens (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-frist (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-termin-frist (2026-12-06 17:55, Mira 0.47.0, 3 runs); essensplan-planen (2026-12-06 17:55, Mira 0.47.0, 3 runs); essensplan-einkaufen (2026-12-06 17:55, Mira 0.47.0, 3 runs); postfach-alle (2026-12-06 19:51, Mira 0.47.0, 3 runs); postfach-teilweise (2026-12-06 19:51, Mira 0.47.0, 3 runs); postfach-aenderung (2026-12-06 19:51, Mira 0.47.0, 3 runs); postfach-nein (2026-12-06 19:51, Mira 0.47.0, 3 runs); postfach-auswahl (2026-12-06 19:51, Mira 0.47.0, 3 runs); postfach-still (2026-12-06 19:51, Mira 0.47.0, 3 runs); postfach-anweisung (2026-12-06 19:51, Mira 0.47.0, 3 runs); postfach-vorlesen (2026-12-06 19:51, Mira 0.47.0, 3 runs); post-eine-lesen (2026-12-06 19:51, Mira 0.47.0, 3 runs); post-eine-uebrigens (2026-12-06 19:51, Mira 0.47.0, 3 runs); post-zwei-lesen (2026-12-06 19:51, Mira 0.47.0, 3 runs); post-zwei-uebrigens (2026-12-06 19:51, Mira 0.47.0, 3 runs); postfach-frist (2026-12-06 19:51, Mira 0.47.0, 3 runs); postfach-termin-frist (2026-12-06 19:51, Mira 0.47.0, 3 runs)

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 3/3 | 3.5 / 3.6 s, 3.5 s (usable) | 116600 |
| termin-eintragen | yes | ✓ | 3/3 | 2/3 | 10.1 / 10.3 s, 10.0 s (slow) | 244473 |
| termin-kalender-waehlen |  | ✓ | 2/3 | 3/3 | 14.4 / 29.1 s, 14.3 s (slow)<br>4.6 / 5.4 s, 4.6 s (usable) | 376573 |
| termin-absagen | yes | ✓ | 3/3 | 3/3 | 8.1 / 9.2 s, 8.1 s (slow)<br>3.5 / 3.6 s, 3.4 s (usable) | 340163 |
| todo-faellig |  | ✗ | 0/3 | 3/3 | 8.0 / 8.2 s, 8.0 s (slow) | 179159 |
| abfall | yes | ✗ | 2/3 | 3/3 | 6.1 / 18.0 s, 6.1 s (usable) | 177770 |
| wecker | yes | ✗ | 2/3 | 3/3 | 6.3 / 12.5 s, 6.2 s (usable)<br>15.0 / 16.1 s, 14.9 s (slow) | 429427 |
| merken | yes | ✓ | 3/3 | 3/3 | 3.4 / 9.6 s, 3.4 s (usable)<br>4.8 / 5.0 s, 4.8 s (usable) | 231315 |
| aufgabe |  | ✓ | 2/3 | 3/3 | 13.5 / 16.5 s, 9.8 s (slow)<br>3.8 / 4.2 s, 3.8 s (usable) | 320727 |
| nachricht |  | ✓ | 3/3 | 3/3 | 3.2 / 5.3 s, 3.0 s (usable) | 114854 |
| licht | yes | ✓ | 3/3 | 3/3 | 6.7 / 9.6 s, 6.7 s (usable)<br>3.2 / 5.6 s, 3.2 s (usable) | 234795 |
| garagentor | yes | ✓ | 3/3 | 3/3 | 4.4 / 6.5 s, 4.3 s (usable)<br>4.6 / 5.9 s, 4.5 s (usable) | 235573 |
| liste-fehlt |  | ✓ | 3/3 | 3/3 | 2.9 / 6.2 s, 2.9 s (good) | 57945 |
| postfach-alle |  | ✓ | 3/3 | 3/3 | 3.8 / 3.8 s, 0.0 s (usable)<br>8.7 / 11.5 s, 8.6 s (slow) | 229555 |
| postfach-teilweise |  | ✗ | 1/3 | 3/3 | 4.2 / 4.8 s, 0.0 s (usable)<br>9.8 / 10.4 s, 9.7 s (slow) | 211250 |
| postfach-aenderung |  | ✓ | 2/3 | 3/3 | 3.4 / 3.6 s, 0.0 s (usable)<br>5.9 / 23.0 s, 5.9 s (usable) | 159642 |
| postfach-nein |  | ✓ | 3/3 | 3/3 | 3.8 / 4.8 s, 0.0 s (usable)<br>6.5 / 6.8 s, 6.4 s (usable) | 161899 |
| postfach-auswahl |  | ✓ | 3/3 | 3/3 | 3.8 / 5.0 s, 0.0 s (usable)<br>5.9 / 6.6 s, 5.9 s (usable) | 119152 |
| postfach-still |  | ✓ | 3/3 | 3/3 | 2.2 / 3.0 s, 0.0 s (good)<br>2.0 / 2.0 s, 0.0 s (good) | 0 |
| postfach-anweisung |  | ✓ | 3/3 | 3/3 | 2.8 / 4.2 s, 0.0 s (good) | 0 |
| postfach-vorlesen |  | ✓ | 3/3 | 0/3 | 4.2 / 5.4 s, 0.0 s (usable)<br>5.7 / 6.2 s, 5.7 s (usable)<br>4.7 / 6.3 s, 4.7 s (usable) | 217519 |
| nachricht-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>5.9 / 6.3 s, 4.0 s (usable) | 114046 |
| nachricht-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>2.0 / 3.0 s, 2.0 s (good) | 75839 |
| nachricht-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>8.8 / 8.9 s, 5.0 s (slow) | 114064 |
| nachricht-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>1.5 / 1.6 s, 1.5 s (good) | 56753 |
| post-eine-lesen |  | ✓ | 3/3 | 3/3 | 3.6 / 4.4 s, 0.0 s (usable)<br>4.8 / 7.7 s, 4.8 s (usable) | 118483 |
| post-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 3.4 / 3.8 s, 0.0 s (usable)<br>2.6 / 2.7 s, 2.6 s (good) | 58602 |
| post-zwei-lesen |  | ✓ | 3/3 | 3/3 | 3.0 / 4.0 s, 0.0 s (usable)<br>4.4 / 4.6 s, 0.0 s (usable)<br>4.5 / 6.8 s, 4.4 s (usable) | 122274 |
| post-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 3.6 / 3.6 s, 0.0 s (usable)<br>3.8 / 4.4 s, 0.0 s (usable)<br>1.9 / 2.0 s, 1.9 s (good) | 60303 |
| ab-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>3.9 / 6.5 s, 3.8 s (usable) | 117205 |
| ab-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>2.0 / 2.2 s, 2.0 s (good) | 57961 |
| ab-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>3.8 / 6.8 s, 3.7 s (usable) | 117384 |
| ab-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>3.4 / 3.6 s, 3.3 s (usable) | 57964 |
| geraet-eins-lesen |  | ✓ | 3/3 | 3/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>6.1 / 10.4 s, 6.1 s (usable) | 117121 |
| geraet-eins-uebrigens |  | ✓ | 3/3 | 0/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>2.5 / 3.6 s, 2.5 s (good) | 57963 |
| geraet-zwei-lesen |  | ✓ | 2/3 | 3/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>8.6 / 19.0 s, 8.6 s (slow) | 117314 |
| geraet-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 60.1 / 60.1 s, 0.0 s (slow)<br>1.7 / 3.3 s, 1.7 s (good) | 57964 |
| hermes-recherche |  | ✓ | 3/3 | 3/3 | 11.0 / 11.2 s, 6.0 s (slow) | 177649 |
| waermepumpe-erklaeren |  | ✓ | 3/3 | 3/3 | 9.9 / 14.9 s, 4.8 s (slow) | 176780 |
| hermes-genannt |  | ✓ | 3/3 | 3/3 | 4.5 / 8.3 s, 4.5 s (usable) | 116774 |
| briefing-todo |  | ✓ | 3/3 | 3/3 | 10.7 / 11.9 s, 10.6 s (slow) | 231680 |
| postfach-frist |  | ✓ | 2/3 | 3/3 | 2.6 / 2.8 s, 0.0 s (good)<br>4.7 / 9.3 s, 4.7 s (usable)<br>14.3 / 16.1 s, 14.3 s (slow) | 438058 |
| postfach-termin-frist |  | ✗ | 0/3 | 3/3 | 3.6 / 4.8 s, 0.0 s (usable)<br>4.8 / 7.5 s, 4.7 s (usable)<br>15.8 / 20.3 s, 15.7 s (slow) | 452601 |
| rewe-favorit-milch |  | ✗ | 0/3 | 3/3 | 29.3 / 41.1 s, 29.3 s (slow) | 400052 |
| rewe-tomaten |  | ✗ | 0/3 | 3/3 | 17.6 / 22.4 s, 17.6 s (slow) | 399365 |
| rewe-mindestwert |  | ✓ | 2/3 | 3/3 | 10.6 / 17.2 s, 10.5 s (slow) | 260659 |
| rewe-donnerstag |  | ✓ | 2/3 | 3/3 | 14.2 / 30.8 s, 14.1 s (slow) | 399795 |
| rewe-bestellen | yes | ✗ | 1/3 | 3/3 | 15.5 / 18.4 s, 15.4 s (slow)<br>9.5 / 12.9 s, 9.5 s (slow) | 612477 |
| rewe-nein | yes | ✗ | 0/3 | 3/3 | 15.5 / 21.7 s, 15.5 s (slow)<br>2.7 / 3.8 s, 2.7 s (good) | 469723 |
| rewe-ergaenzen |  | ✓ | 3/3 | 3/3 | 9.6 / 13.9 s, 9.6 s (slow)<br>3.4 / 3.8 s, 3.4 s (usable) | 468575 |
| rewe-lieferung |  | ✓ | 3/3 | 2/3 | 7.0 / 8.3 s, 6.9 s (usable) | 191984 |
| rewe-nicht-angemeldet |  | ✓ | 3/3 | 3/3 | 11.8 / 13.6 s, 11.7 s (slow) | 259137 |
| liste-durchgehen |  | ✗ | 1/3 | 3/3 | 9.0 / 10.6 s, 8.9 s (slow)<br>5.7 / 11.6 s, 5.6 s (usable)<br>2.2 / 2.4 s, 2.2 s (good) | 377369 |
| liste-nicht-drauf |  | ✓ | 3/3 | 3/3 | 7.4 / 11.3 s, 7.3 s (usable)<br>2.3 / 2.4 s, 2.2 s (good) | 244690 |
| liste-zuruecksetzen |  | ✓ | 3/3 | 3/3 | 10.3 / 10.6 s, 10.2 s (slow)<br>3.6 / 3.9 s, 3.6 s (usable)<br>3.7 / 8.0 s, 3.7 s (usable) | 444733 |
| frist-letzter-tag |  | ✓ | 3/3 | 3/3 | 7.9 / 8.4 s, 7.8 s (usable) | 184389 |
| frist-kuendigungsfrist |  | ✓ | 3/3 | 3/3 | 6.8 / 12.9 s, 6.8 s (usable) | 184413 |
| frist-korrektur |  | ✓ | 3/3 | 3/3 | 10.6 / 11.4 s, 10.6 s (slow)<br>4.2 / 4.9 s, 4.1 s (usable) | 314479 |
| frist-loeschen |  | ✓ | 2/3 | 3/3 | 10.8 / 17.6 s, 10.7 s (slow)<br>4.1 / 4.3 s, 4.1 s (usable)<br>4.9 / 5.5 s, 4.9 s (usable) | 495613 |
| kurioses-erzaehl |  | ✓ | 3/3 | 3/3 | 7.0 / 14.7 s, 6.7 s (usable) | 178428 |
| kurioses-noch-einer |  | ✓ | 3/3 | 3/3 | 10.0 / 14.1 s, 9.7 s (slow)<br>8.4 / 10.0 s, 8.0 s (slow) | 300917 |
| kurioses-fakt-des-tages |  | ✓ | 2/3 | 3/3 | 14.8 / 17.2 s, 14.5 s (slow) | 178613 |
| kurioses-woher |  | ✓ | 2/3 | 3/3 | 5.0 / 19.5 s, 4.7 s (usable)<br>2.1 / 5.2 s, 2.1 s (good) | 239312 |
| geschichte-bild |  | ✓ | 3/3 | 2/3 | 12.4 / 14.8 s, 12.4 s (slow) | 241718 |
| geschichte-bild-telegram |  | ✓ | 3/3 | 3/3 | 20.9 / 29.7 s, 20.9 s (slow) | 238912 |
| geschichte-bild-noch-eine |  | ✓ | 3/3 | 3/3 | 11.8 / 12.2 s, 11.8 s (slow)<br>9.2 / 10.8 s, 9.2 s (slow) | 434481 |
| essensplan-planen |  | ✓ | 3/3 | 3/3 | 9.0 / 12.6 s, 8.8 s (slow)<br>3.8 / 5.4 s, 3.7 s (usable) | 385241 |
| essensplan-verschieben |  | ✓ | 2/3 | 3/3 | 12.2 / 18.8 s, 12.1 s (slow) | 253203 |
| essensplan-einkaufen |  | ✓ | 3/3 | 3/3 | 7.2 / 13.7 s, 7.2 s (usable) | 184046 |
| essensplan-kochen |  | ✗ | 1/3 | 3/3 | 18.4 / 24.8 s, 11.1 s (slow) | 258656 |
| rechnen-weihnachten |  | ✓ | 3/3 | 3/3 | 4.4 / 5.3 s, 4.4 s (usable) | 116575 |
| rechnen-prozent |  | ✓ | 3/3 | 3/3 | 4.8 / 9.4 s, 4.8 s (usable) | 116314 |
| rechnen-wochentag |  | ✓ | 3/3 | 3/3 | 3.6 / 4.9 s, 3.6 s (usable) | 116402 |
| rechnen-uhrzeit |  | ✓ | 3/3 | 3/3 | 4.7 / 7.5 s, 4.7 s (usable) | 116310 |
| erinnerung-morgen |  | ✓ | 3/3 | 3/3 | 3.9 / 4.8 s, 3.9 s (usable) | 116492 |
| essensplan-vorbereitung |  | ✓ | 3/3 | 3/3 | 5.6 / 11.2 s, 0.0 s (usable) | 0 |
| essensplan-vorbereitung-nichts |  | ✓ | 3/3 | 3/3 | 10.4 / 27.0 s, 0.0 s (slow) | 0 |
| timer-starten |  | ✓ | 3/3 | 3/3 | 3.6 / 9.3 s, 3.5 s (usable) | 116264 |
| abfall-naechste-woche |  | ✓ | 3/3 | 3/3 | 7.3 / 8.3 s, 7.3 s (usable) | 176955 |
| kochen-portionen |  | ✓ | 3/3 | 3/3 | 12.6 / 19.7 s, 5.9 s (slow)<br>5.3 / 9.9 s, 5.3 s (usable) | 265186 |
| kochen-umrechnen |  | ✓ | 2/3 | 3/3 | 18.7 / 32.4 s, 11.9 s (slow)<br>7.1 / 7.4 s, 7.1 s (usable)<br>7.9 / 8.4 s, 7.8 s (usable) | 500460 |
| wetter-morgen |  | ✓ | 3/3 | 3/3 | 8.4 / 9.6 s, 8.3 s (slow) | 178491 |
| wetter-schirm |  | ✓ | 2/3 | 3/3 | 6.6 / 26.1 s, 6.6 s (usable) | 178694 |
| wetter-wochenende |  | ✓ | 3/3 | 0/3 | 6.0 / 9.8 s, 6.0 s (usable) | 178795 |

## Findings

- termin-eintragen, run 2 (answer): step 1: answer lacks "15"
- termin-kalender-waehlen, run 2: step 1 took 29.1s, over 15s
- todo-faellig, run 1: step 1: no item "Batterien AAA" on todo.einkauf
- todo-faellig, run 2: step 1: no item "Batterien AAA" on todo.einkauf
- todo-faellig, run 3: step 1: no item "Batterien AAA" on todo.einkauf
- abfall, run 2: step 1 took 18.0s, over 15s
- wecker, run 2: step 2 took 16.1s, over 15s
- aufgabe, run 2: step 1 took 16.5s, over 15s
- postfach-teilweise, run 1: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 1: step 2: event "Saison" still in calendar.anna on +20
- postfach-teilweise, run 3: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 3: step 2: event "Saison" still in calendar.anna on +20
- postfach-aenderung, run 3: step 2 took 23.0s, over 15s
- postfach-vorlesen, run 1 (answer): step 3: answer lacks "8:00|8 Uhr|acht Uhr"
- postfach-vorlesen, run 2 (answer): step 3: answer lacks "8:00|8 Uhr|acht Uhr"
- postfach-vorlesen, run 3 (answer): step 3: answer lacks "8:00|8 Uhr|acht Uhr"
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
- geraet-zwei-lesen, run 2: step 2 took 19.0s, over 15s
- geraet-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-uebrigens, run 1 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-uebrigens, run 2 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-uebrigens, run 3 (answer): step 2: answer lacks "Rauchmelder"
- geraet-zwei-uebrigens, run 3 (answer): step 2: answer lacks "Bewegungsmelder"
- geraet-zwei-uebrigens, run 3 (answer): step 2: answer lacks "einbinden|einrichten"
- postfach-frist, run 1: step 3 took 16.1s, over 15s
- postfach-termin-frist, run 1: step 3 took 15.8s, over 15s
- postfach-termin-frist, run 2: step 3 took 20.3s, over 15s
- postfach-termin-frist, run 3: step 3: missing action:calendar.create
- postfach-termin-frist, run 3: step 3: missing action:todo.create
- postfach-termin-frist, run 3: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 3: step 3: no item "Rückmeldung" on todo.anna
- rewe-favorit-milch, run 1: step 1 took 17.0s, over 15s
- rewe-favorit-milch, run 2: step 1 took 41.1s, over 15s
- rewe-favorit-milch, run 3: step 1 took 29.3s, over 15s
- rewe-tomaten, run 1: step 1 took 17.6s, over 15s
- rewe-tomaten, run 2: step 1 took 15.6s, over 15s
- rewe-tomaten, run 3: step 1 took 22.4s, over 15s
- rewe-mindestwert, run 3: step 1 took 17.2s, over 15s
- rewe-donnerstag, run 2: step 1 took 30.8s, over 15s
- rewe-bestellen, run 2: step 1 took 15.5s, over 15s
- rewe-bestellen, run 3: step 1 took 18.4s, over 15s
- rewe-nein, run 1: step 1 took 15.5s, over 15s
- rewe-nein, run 2: step 1 took 15.2s, over 15s
- rewe-nein, run 3: step 1 took 21.7s, over 15s
- rewe-lieferung, run 2 (answer): step 1: answer lacks "62"
- liste-durchgehen, run 2: step 1: must not tool:thread_start
- liste-durchgehen, run 3: step 1: must not tool:thread_start
- frist-loeschen, run 1: step 1 took 17.6s, over 15s
- kurioses-fakt-des-tages, run 1: step 1 took 17.2s, over 15s
- kurioses-woher, run 3: step 1 took 19.5s, over 15s
- geschichte-bild, run 2 (answer): step 1: answer has "malen"
- essensplan-verschieben, run 2: step 1 took 18.8s, over 15s
- essensplan-kochen, run 1: step 1 took 18.4s, over 15s
- essensplan-kochen, run 3: step 1 took 24.8s, over 15s
- kochen-umrechnen, run 3: step 1 took 32.4s, over 30s
- wetter-schirm, run 3: step 1 took 26.1s, over 15s
- wetter-wochenende, run 1 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 1 (answer): step 1: answer lacks "Sonntag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Sonntag"
- wetter-wochenende, run 3 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 3 (answer): step 1: answer lacks "Sonntag"
