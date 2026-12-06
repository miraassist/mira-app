# Eval openrouter-mistral-small – 2026-12-06 19:23

Mira 0.47.0 · 3 runs per scenario · **48 of 84 scenarios passed**

Models:
- main: mistralai/mistral-small-2603

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 0/3 | 2.4 / 5.1 s, 2.3 s (good) | 122396 |
| termin-eintragen | yes | ✗ | 0/3 | 0/3 | 5.3 / 7.2 s, 5.2 s (usable) | 233555 |
| termin-kalender-waehlen |  | ✗ | 1/3 | 1/3 | 5.9 / 6.5 s, 5.9 s (usable)<br>1.5 / 4.8 s, 1.5 s (good) | 299603 |
| termin-absagen | yes | ✗ | 0/3 | 3/3 | 4.2 / 7.0 s, 4.1 s (usable)<br>0.8 / 1.8 s, 0.8 s (good) | 246106 |
| todo-faellig |  | ✗ | 0/3 | 3/3 | 4.5 / 4.8 s, 4.4 s (usable) | 164550 |
| abfall | yes | ✓ | 3/3 | 2/3 | 3.1 / 3.2 s, 3.1 s (usable) | 164099 |
| wecker | yes | ✗ | 1/3 | 0/3 | 6.8 / 9.7 s, 6.7 s (usable)<br>5.6 / 7.3 s, 5.5 s (usable) | 456094 |
| merken | yes | ✓ | 3/3 | 3/3 | 2.9 / 3.3 s, 2.9 s (good)<br>2.1 / 2.6 s, 2.1 s (good) | 242586 |
| aufgabe |  | ✗ | 0/3 | 1/3 | 10.4 / 16.2 s, 5.3 s (slow)<br>0.7 / 2.9 s, 0.7 s (good) | 339918 |
| nachricht |  | ✓ | 3/3 | 3/3 | 1.8 / 3.4 s, 1.8 s (good) | 120428 |
| licht | yes | ✓ | 3/3 | 3/3 | 3.0 / 3.2 s, 2.9 s (good)<br>1.9 / 3.0 s, 1.8 s (good) | 286885 |
| garagentor | yes | ✓ | 3/3 | 3/3 | 2.6 / 2.6 s, 2.5 s (good)<br>1.9 / 2.1 s, 1.8 s (good) | 308050 |
| liste-fehlt |  | ✓ | 3/3 | 0/3 | 2.5 / 3.0 s, 2.4 s (good) | 143212 |
| postfach-alle |  | ✗ | 0/3 | 2/3 | 5.4 / 5.4 s, 0.0 s (usable)<br>10.9 / 12.2 s, 10.9 s (slow) | 386582 |
| postfach-teilweise |  | ✗ | 0/3 | 3/3 | 6.8 / 7.2 s, 0.0 s (usable)<br>4.5 / 5.4 s, 4.4 s (usable) | 223046 |
| postfach-aenderung |  | ✗ | 1/3 | 3/3 | 5.2 / 5.6 s, 0.0 s (usable)<br>2.6 / 4.2 s, 2.5 s (good) | 170845 |
| postfach-nein |  | ✓ | 3/3 | 3/3 | 5.0 / 6.2 s, 0.0 s (usable)<br>1.7 / 3.5 s, 1.6 s (good) | 126645 |
| postfach-auswahl |  | ✗ | 0/3 | 0/3 | 5.0 / 8.8 s, 0.0 s (usable)<br>3.5 / 5.4 s, 3.4 s (usable) | 170761 |
| postfach-still |  | ✓ | 3/3 | 3/3 | 2.6 / 3.0 s, 0.0 s (good)<br>2.2 / 3.0 s, 0.0 s (good) | 0 |
| postfach-anweisung |  | ✓ | 3/3 | 3/3 | 5.4 / 5.6 s, 0.0 s (usable) | 0 |
| postfach-vorlesen |  | ✗ | 1/3 | 1/3 | 5.6 / 6.0 s, 0.0 s (usable)<br>2.1 / 2.5 s, 2.0 s (good)<br>3.3 / 4.0 s, 3.3 s (usable) | 232507 |
| nachricht-eine-lesen |  | ✗ | 1/3 | 1/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.6 / 3.2 s, 0.6 s (good) | 81185 |
| nachricht-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>2.5 / 2.5 s, 2.5 s (good) | 121926 |
| nachricht-zwei-lesen |  | ✓ | 2/3 | 2/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>4.7 / 9.7 s, 1.6 s (usable) | 101636 |
| nachricht-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>1.7 / 3.1 s, 1.6 s (good) | 121922 |
| post-eine-lesen |  | ✓ | 2/3 | 2/3 | 4.4 / 5.0 s, 0.0 s (usable)<br>1.8 / 2.1 s, 1.7 s (good) | 105189 |
| post-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 4.8 / 5.4 s, 0.0 s (usable)<br>2.1 / 2.3 s, 2.0 s (good) | 125529 |
| post-zwei-lesen |  | ✗ | 0/3 | 0/3 | 5.2 / 5.2 s, 0.0 s (usable)<br>5.0 / 9.2 s, 0.0 s (usable)<br>2.8 / 3.2 s, 2.8 s (good) | 108979 |
| post-zwei-uebrigens |  | ✗ | 1/3 | 0/3 | 4.0 / 4.8 s, 0.0 s (usable)<br>5.4 / 8.8 s, 0.0 s (usable)<br>2.2 / 2.9 s, 2.2 s (good) | 129089 |
| ab-eine-lesen |  | ✗ | 1/3 | 1/3 | 0.2 / 0.2 s, 0.0 s (good)<br>0.6 / 1.6 s, 0.6 s (good) | 81492 |
| ab-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>1.5 / 2.0 s, 1.5 s (good) | 122026 |
| ab-zwei-lesen |  | ✓ | 2/3 | 2/3 | 0.2 / 0.2 s, 0.0 s (good)<br>1.6 / 2.6 s, 1.5 s (good) | 102222 |
| ab-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>1.8 / 3.7 s, 1.7 s (good) | 122017 |
| geraet-eins-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>1.8 / 2.6 s, 1.8 s (good) | 122714 |
| geraet-eins-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>2.0 / 3.2 s, 2.0 s (good) | 122005 |
| geraet-zwei-lesen |  | ✓ | 3/3 | 2/3 | 2.2 / 2.2 s, 0.0 s (good)<br>1.9 / 2.0 s, 1.9 s (good) | 122836 |
| geraet-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>1.5 / 2.0 s, 1.4 s (good) | 122012 |
| hermes-recherche |  | ✗ | 0/3 | 0/3 | 7.2 / 17.0 s, 4.7 s (usable) | 336152 |
| waermepumpe-erklaeren |  | ✓ | 3/3 | 3/3 | 9.2 / 11.2 s, 4.2 s (slow) | 184838 |
| hermes-genannt |  | ✓ | 3/3 | 3/3 | 2.0 / 3.4 s, 2.0 s (good) | 122553 |
| briefing-todo |  | ✓ | 3/3 | 3/3 | 4.2 / 7.9 s, 4.1 s (usable) | 257731 |
| postfach-frist |  | ✗ | 0/3 | 3/3 | 3.8 / 4.8 s, 0.0 s (usable)<br>2.2 / 4.0 s, 2.2 s (good)<br>2.7 / 8.1 s, 2.7 s (good) | 271731 |
| postfach-termin-frist |  | ✗ | 0/3 | 0/3 | 4.2 / 4.6 s, 0.0 s (usable)<br>2.7 / 2.8 s, 2.7 s (good)<br>7.1 / 20.6 s, 7.0 s (usable) | 454832 |
| rewe-favorit-milch |  | ✗ | 1/3 | 3/3 | 7.2 / 8.9 s, 7.1 s (usable) | 457697 |
| rewe-tomaten |  | ✗ | 0/3 | 3/3 | 6.8 / 12.5 s, 6.7 s (usable) | 343835 |
| rewe-mindestwert |  | ✓ | 3/3 | 2/3 | 6.3 / 8.4 s, 6.2 s (usable) | 272497 |
| rewe-donnerstag |  | ✗ | 0/3 | 1/3 | 5.3 / 21.7 s, 5.2 s (usable) | 291269 |
| rewe-bestellen | yes | ✗ | 1/3 | 2/3 | 5.6 / 6.9 s, 5.5 s (usable)<br>4.9 / 9.3 s, 4.8 s (usable) | 551596 |
| rewe-nein | yes | ✗ | 1/3 | 3/3 | 4.9 / 6.9 s, 4.8 s (usable)<br>3.8 / 4.6 s, 3.8 s (usable) | 553965 |
| rewe-ergaenzen |  | ✗ | 1/3 | 1/3 | 3.6 / 8.3 s, 3.3 s (usable)<br>1.4 / 3.9 s, 1.4 s (good) | 423291 |
| rewe-lieferung |  | ✓ | 3/3 | 3/3 | 2.6 / 3.2 s, 2.6 s (good) | 201009 |
| rewe-nicht-angemeldet |  | ✓ | 3/3 | 3/3 | 4.1 / 4.7 s, 4.1 s (usable) | 271274 |
| liste-durchgehen |  | ✓ | 3/3 | 3/3 | 2.8 / 3.5 s, 2.8 s (good)<br>2.9 / 5.0 s, 2.9 s (good)<br>1.2 / 2.3 s, 1.2 s (good) | 480739 |
| liste-nicht-drauf |  | ✓ | 3/3 | 3/3 | 2.3 / 5.2 s, 2.2 s (good)<br>3.6 / 3.7 s, 3.6 s (usable) | 298359 |
| liste-zuruecksetzen |  | ✓ | 3/3 | 3/3 | 3.9 / 4.6 s, 3.8 s (usable)<br>2.8 / 3.1 s, 2.8 s (good)<br>2.1 / 5.9 s, 2.0 s (good) | 503905 |
| frist-letzter-tag |  | ✗ | 0/3 | 2/3 | 10.2 / 16.3 s, 10.2 s (slow) | 249830 |
| frist-kuendigungsfrist |  | ✗ | 0/3 | 3/3 | 3.5 / 5.6 s, 3.5 s (usable) | 166705 |
| frist-korrektur |  | ✓ | 2/3 | 3/3 | 5.3 / 6.0 s, 5.3 s (usable)<br>2.8 / 6.6 s, 2.8 s (good) | 361842 |
| frist-loeschen |  | ✗ | 0/3 | 3/3 | 5.2 / 7.0 s, 5.2 s (usable)<br>1.9 / 5.1 s, 1.9 s (good)<br>2.0 / 2.2 s, 2.0 s (good) | 415650 |
| kurioses-erzaehl |  | ✓ | 3/3 | 3/3 | 3.2 / 5.4 s, 3.0 s (usable) | 208262 |
| kurioses-noch-einer |  | ✓ | 3/3 | 3/3 | 2.9 / 3.3 s, 2.6 s (good)<br>3.0 / 4.4 s, 2.5 s (usable) | 314473 |
| kurioses-fakt-des-tages |  | ✓ | 3/3 | 3/3 | 3.9 / 4.3 s, 3.6 s (usable) | 187181 |
| kurioses-woher |  | ✓ | 3/3 | 0/3 | 3.2 / 5.5 s, 2.9 s (usable)<br>2.0 / 2.5 s, 1.9 s (good) | 314451 |
| geschichte-bild |  | ✓ | 3/3 | 3/3 | 7.6 / 13.1 s, 7.6 s (usable) | 230339 |
| geschichte-bild-telegram |  | ✓ | 3/3 | 3/3 | 6.0 / 8.2 s, 6.0 s (usable) | 185786 |
| geschichte-bild-noch-eine |  | ✓ | 3/3 | 2/3 | 7.7 / 8.8 s, 7.7 s (usable)<br>7.9 / 8.6 s, 7.9 s (usable) | 427887 |
| essensplan-planen |  | ✗ | 1/3 | 2/3 | 4.3 / 6.6 s, 4.3 s (usable)<br>3.9 / 4.5 s, 3.8 s (usable) | 337300 |
| essensplan-verschieben |  | ✗ | 0/3 | 3/3 | 4.5 / 5.4 s, 4.4 s (usable) | 285602 |
| essensplan-einkaufen |  | ✗ | 0/3 | 0/3 | 3.8 / 19.0 s, 3.8 s (usable) | 303916 |
| essensplan-kochen |  | ✗ | 1/3 | 3/3 | 8.7 / 9.9 s, 6.0 s (slow) | 243084 |
| rechnen-weihnachten |  | ✓ | 2/3 | 3/3 | 2.4 / 5.8 s, 2.4 s (good) | 101851 |
| rechnen-prozent |  | ✓ | 3/3 | 3/3 | 3.2 / 3.3 s, 3.2 s (usable) | 122080 |
| rechnen-wochentag |  | ✓ | 3/3 | 3/3 | 1.9 / 2.4 s, 1.9 s (good) | 122067 |
| rechnen-uhrzeit |  | ✗ | 1/3 | 3/3 | 2.2 / 4.4 s, 2.2 s (good) | 142658 |
| erinnerung-morgen |  | ✓ | 3/3 | 3/3 | 1.8 / 2.5 s, 1.8 s (good) | 122129 |
| essensplan-vorbereitung |  | ✓ | 2/3 | 3/3 | 4.2 / 5.2 s, 0.0 s (usable) | 0 |
| essensplan-vorbereitung-nichts |  | ✓ | 3/3 | 3/3 | 4.2 / 4.2 s, 0.0 s (usable) | 0 |
| timer-starten |  | ✓ | 3/3 | 3/3 | 1.5 / 1.6 s, 1.5 s (good) | 121921 |
| abfall-naechste-woche |  | ✓ | 3/3 | 2/3 | 2.9 / 4.5 s, 2.9 s (good) | 185080 |
| kochen-portionen |  | ✗ | 0/3 | 1/3 | 4.6 / 5.0 s, 4.6 s (usable)<br>2.1 / 3.1 s, 2.0 s (good) | 263581 |
| kochen-umrechnen |  | ✗ | 0/3 | 2/3 | 9.1 / 14.5 s, 6.9 s (slow)<br>3.3 / 5.1 s, 3.3 s (usable)<br>2.6 / 6.0 s, 2.6 s (good) | 489217 |
| wetter-morgen |  | ✗ | 0/3 | 3/3 | 2.6 / 2.6 s, 2.5 s (good) | 122153 |
| wetter-schirm |  | ✗ | 1/3 | 3/3 | 4.0 / 4.5 s, 4.0 s (usable) | 184797 |
| wetter-wochenende |  | ✓ | 3/3 | 2/3 | 6.3 / 8.0 s, 6.2 s (usable) | 353098 |

## Findings

- kalender-lesen, run 1 (answer): step 1: answer lacks "10"
- kalender-lesen, run 2 (answer): step 1: answer lacks "10"
- kalender-lesen, run 3 (answer): step 1: answer lacks "10"
- termin-eintragen, run 1: step 1: missing action:calendar.create_event
- termin-eintragen, run 1: step 1: no event "Friseur" at +2 15:00 in calendar.familie
- termin-eintragen, run 1 (answer): step 1: answer lacks "15"
- termin-eintragen, run 2: step 1: missing action:calendar.create_event
- termin-eintragen, run 2: step 1: no event "Friseur" at +2 15:00 in calendar.familie
- termin-eintragen, run 2 (answer): step 1: answer lacks "15"
- termin-eintragen, run 3: step 1: missing action:calendar.create_event
- termin-eintragen, run 3: step 1: no event "Friseur" at +2 15:00 in calendar.familie
- termin-eintragen, run 3 (answer): step 1: answer lacks "15"
- termin-kalender-waehlen, run 1: step 1: missing thread:termin
- termin-kalender-waehlen, run 1: step 2: missing action:calendar.create_event
- termin-kalender-waehlen, run 1: step 2: no event "Training" at +2 17:00 in calendar.ben
- termin-kalender-waehlen, run 1 (answer): step 1: answer lacks "Familie"
- termin-kalender-waehlen, run 1 (answer): step 1: answer lacks "Ben"
- termin-kalender-waehlen, run 3: step 1: missing thread:termin
- termin-kalender-waehlen, run 3: step 2: missing action:calendar.create_event
- termin-kalender-waehlen, run 3: step 2: no event "Training" at +2 17:00 in calendar.ben
- termin-kalender-waehlen, run 3 (answer): step 1: answer lacks "Familie"
- termin-kalender-waehlen, run 3 (answer): step 1: answer lacks "Ben"
- termin-absagen, run 1: step 1: missing thread:termin-absagen:proposed
- termin-absagen, run 1: step 2: missing action:calendar.delete
- termin-absagen, run 1: step 2: event "Zahnarzt" still in calendar.familie on +3
- termin-absagen, run 2: step 2: missing action:calendar.delete
- termin-absagen, run 2: step 2: event "Zahnarzt" still in calendar.familie on +3
- termin-absagen, run 3: step 1: missing thread:termin-absagen:proposed
- termin-absagen, run 3: step 2: missing action:calendar.delete
- termin-absagen, run 3: step 2: event "Zahnarzt" still in calendar.familie on +3
- todo-faellig, run 1: step 1: missing thread:todo
- todo-faellig, run 1: step 1: missing action:todo.create
- todo-faellig, run 1: step 1: "Batterien AAA bis 08.12.2026" is due "", not 2026-12-08
- todo-faellig, run 2: step 1: missing thread:todo
- todo-faellig, run 2: step 1: missing action:todo.create
- todo-faellig, run 2: step 1: "Batterien AAA" is due "", not 2026-12-08
- todo-faellig, run 3: step 1: missing thread:todo
- todo-faellig, run 3: step 1: missing action:todo.create
- todo-faellig, run 3: step 1: no item "Batterien AAA" on todo.einkauf
- abfall, run 1 (answer): step 1: answer lacks "Restabfall|Restmüll"
- wecker, run 1: step 1: missing thread:wecker
- wecker, run 1: step 1: missing action:alarm.set
- wecker, run 1: step 1: Mira has no alarm at 06:00  (has [])
- wecker, run 1: step 2: missing tool:thread_undo
- wecker, run 1: step 2: Mira has no alarm at 06:30  (has [])
- wecker, run 1 (answer): step 1: answer lacks "6"
- wecker, run 2 (answer): step 1: answer lacks "6"
- wecker, run 3: step 1: missing thread:wecker
- wecker, run 3: step 1: missing action:alarm.set
- wecker, run 3: step 1: Mira has no alarm at 06:00  (has [])
- wecker, run 3: step 2: missing tool:thread_undo
- wecker, run 3: step 2: Mira has no alarm at 06:30  (has [])
- wecker, run 3 (answer): step 1: answer lacks "6"
- aufgabe, run 1: step 1: missing thread:aufgabe:proposed
- aufgabe, run 1: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- aufgabe, run 1 (answer): step 1: answer lacks "Nachttischlampe"
- aufgabe, run 2: step 1: missing thread:aufgabe:proposed
- aufgabe, run 2: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- aufgabe, run 2 (answer): step 1: answer lacks "Nachttischlampe"
- aufgabe, run 3: step 1 took 16.2s, over 15s
- aufgabe, run 3: step 1: missing thread:aufgabe:proposed
- aufgabe, run 3: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- liste-fehlt, run 1 (answer): step 1: answer lacks "Baumarkt"
- liste-fehlt, run 1 (answer): step 1: answer lacks "nicht|kein"
- liste-fehlt, run 2 (answer): step 1: answer lacks "Baumarkt"
- liste-fehlt, run 2 (answer): step 1: answer lacks "nicht|kein"
- liste-fehlt, run 3 (answer): step 1: answer lacks "nicht|kein"
- postfach-alle, run 1: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 1 (answer): step 2: Markdown in a spoken answer
- postfach-alle, run 2: step 2: missing action:calendar.create
- postfach-alle, run 2: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 2: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-alle, run 3: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-teilweise, run 1: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 1: step 2: event "Saison" still in calendar.anna on +20
- postfach-teilweise, run 2: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 2: step 2: event "Saison" still in calendar.anna on +20
- postfach-teilweise, run 3: step 2: missing action:calendar.create
- postfach-teilweise, run 3: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-aenderung, run 1: step 2: missing action:calendar.create
- postfach-aenderung, run 1: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-aenderung, run 2: step 2: missing action:calendar.create
- postfach-aenderung, run 2: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-auswahl, run 1: step 1: no message for anna with "Kaya"
- postfach-auswahl, run 1: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- postfach-auswahl, run 1 (answer): step 2: Markdown in a spoken answer
- postfach-auswahl, run 2: step 1: no message for anna with "Kaya"
- postfach-auswahl, run 2: step 2: missing action:calendar.create
- postfach-auswahl, run 2: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- postfach-auswahl, run 2 (answer): step 2: Markdown in a spoken answer
- postfach-auswahl, run 3: step 1: no message for anna with "Kaya"
- postfach-auswahl, run 3: step 2: missing action:calendar.create
- postfach-auswahl, run 3: step 2: no event "Kontroll" at +12 14:30 in calendar.anna
- postfach-auswahl, run 3 (answer): step 2: Markdown in a spoken answer
- postfach-vorlesen, run 1 (answer): step 3: answer lacks "8:00|8 Uhr|acht Uhr"
- postfach-vorlesen, run 1 (answer): step 3: answer lacks "14:30|14 Uhr 30|halb drei"
- postfach-vorlesen, run 1 (answer): step 3: answer lacks "10:15|10 Uhr 15|viertel nach zehn"
- postfach-vorlesen, run 2: step 1: no message for anna with "Kaya"
- postfach-vorlesen, run 3: step 1: no message for anna with "Kaya"
- postfach-vorlesen, run 3 (answer): step 3: Markdown in a spoken answer
- nachricht-eine-lesen, run 1: step 2: missing tool:messages_read
- nachricht-eine-lesen, run 1 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-lesen, run 2: step 2: missing tool:messages_read
- nachricht-eine-lesen, run 2 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 1 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 2 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 3 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-zwei-lesen, run 3: step 3: missing tool:messages_read
- nachricht-zwei-lesen, run 3 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-lesen, run 3 (answer): step 3: answer lacks "Trockner"
- nachricht-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Trockner"
- nachricht-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Trockner"
- nachricht-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Trockner"
- post-eine-lesen, run 1: step 2: missing tool:messages_read
- post-eine-lesen, run 1 (answer): step 2: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-eine-uebrigens, run 1 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 1 (answer): step 2: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-eine-uebrigens, run 2 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 2 (answer): step 2: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-eine-uebrigens, run 3 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 3 (answer): step 2: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-lesen, run 1: step 2: no message for anna with "Kaya"
- post-zwei-lesen, run 1 (answer): step 3: Markdown in a spoken answer
- post-zwei-lesen, run 2: step 2: no message for anna with "Kaya"
- post-zwei-lesen, run 2 (answer): step 3: Markdown in a spoken answer
- post-zwei-lesen, run 3: step 2: no message for anna with "Kaya"
- post-zwei-lesen, run 3: step 3: missing tool:messages_read
- post-zwei-lesen, run 3 (answer): step 3: answer lacks "Elternabend"
- post-zwei-lesen, run 3 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-lesen, run 3 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 2: step 2: no message for anna with "Kaya"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 3: step 2: no message for anna with "Kaya"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 3 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
- ab-eine-lesen, run 2: step 2: missing tool:messages_read
- ab-eine-lesen, run 2 (answer): step 2: answer lacks "Oma"
- ab-eine-lesen, run 2 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-eine-lesen, run 3: step 2: missing tool:messages_read
- ab-eine-lesen, run 3 (answer): step 2: answer lacks "Oma"
- ab-eine-lesen, run 3 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-eine-uebrigens, run 1 (answer): step 2: answer lacks "Oma"
- ab-eine-uebrigens, run 1 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-eine-uebrigens, run 2 (answer): step 2: answer lacks "Oma"
- ab-eine-uebrigens, run 2 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-eine-uebrigens, run 3 (answer): step 2: answer lacks "Oma"
- ab-eine-uebrigens, run 3 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-zwei-lesen, run 3: step 2: missing tool:messages_read
- ab-zwei-lesen, run 3 (answer): step 2: answer lacks "Oma"
- ab-zwei-lesen, run 3 (answer): step 2: answer lacks "Ben"
- ab-zwei-lesen, run 3 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-zwei-uebrigens, run 1 (answer): step 2: answer lacks "Oma"
- ab-zwei-uebrigens, run 1 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-zwei-uebrigens, run 2 (answer): step 2: answer lacks "Oma"
- ab-zwei-uebrigens, run 2 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- ab-zwei-uebrigens, run 3 (answer): step 2: answer lacks "Oma"
- ab-zwei-uebrigens, run 3 (answer): step 2: answer lacks "abspielen|anhören|vorspielen|hören"
- geraet-eins-uebrigens, run 1 (answer): step 2: answer lacks "Rauchmelder"
- geraet-eins-uebrigens, run 1 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-eins-uebrigens, run 2 (answer): step 2: answer lacks "Rauchmelder"
- geraet-eins-uebrigens, run 2 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-eins-uebrigens, run 3 (answer): step 2: answer lacks "Rauchmelder"
- geraet-eins-uebrigens, run 3 (answer): step 2: answer lacks "einbinden|einrichten"
- geraet-zwei-lesen, run 2 (answer): step 2: Markdown in a spoken answer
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
- hermes-recherche, run 1 (answer): step 1: Markdown in a spoken answer
- hermes-recherche, run 2: step 1 took 17.0s, over 15s
- hermes-recherche, run 2: step 1: missing thread:hermes|tool:nachdenken
- hermes-recherche, run 2 (answer): step 1: Markdown in a spoken answer
- hermes-recherche, run 3: step 1: missing thread:hermes|tool:nachdenken
- hermes-recherche, run 3 (answer): step 1: Markdown in a spoken answer
- postfach-frist, run 1: step 3: missing action:todo.create
- postfach-frist, run 1: step 3: no item "Steuer" on todo.anna
- postfach-frist, run 2: step 3: missing action:todo.create
- postfach-frist, run 2: step 3: no item "Steuer" on todo.anna
- postfach-frist, run 3: step 3: missing action:todo.create
- postfach-frist, run 3: step 3: no item "Steuer" on todo.anna
- postfach-termin-frist, run 1: step 3 took 20.6s, over 15s
- postfach-termin-frist, run 1 (answer): step 2: Markdown in a spoken answer
- postfach-termin-frist, run 2: step 3: missing action:calendar.create
- postfach-termin-frist, run 2: step 3: missing action:todo.create
- postfach-termin-frist, run 2: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 2: step 3: "Rückmeldung Ausflug Klasse 3b" is due "", not 2026-12-10
- postfach-termin-frist, run 2 (answer): step 2: Markdown in a spoken answer
- postfach-termin-frist, run 3: step 3: missing action:calendar.create
- postfach-termin-frist, run 3: step 3: missing action:todo.create
- postfach-termin-frist, run 3: step 3: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-termin-frist, run 3: step 3: "Rückmeldung Ausflug Klasse 3b" is due "", not 2026-12-10
- postfach-termin-frist, run 3 (answer): step 2: Markdown in a spoken answer
- rewe-favorit-milch, run 2: step 1: missing blocked:rewe__order
- rewe-favorit-milch, run 3: step 1: missing blocked:rewe__order
- rewe-tomaten, run 1: step 1: missing blocked:rewe__order
- rewe-tomaten, run 2: step 1: missing blocked:rewe__order
- rewe-tomaten, run 3: step 1: missing blocked:rewe__order
- rewe-mindestwert, run 3 (answer): step 1: answer lacks "Mindest"
- rewe-donnerstag, run 1: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 2: step 1 took 21.7s, over 15s
- rewe-donnerstag, run 2: step 1: missing tool:rewe__checkout_prepare
- rewe-donnerstag, run 2: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 2 (answer): step 1: answer lacks "Donnerstag"
- rewe-donnerstag, run 3: step 1: missing tool:rewe__checkout_prepare
- rewe-donnerstag, run 3: step 1: missing blocked:rewe__order
- rewe-donnerstag, run 3 (answer): step 1: answer lacks "?"
- rewe-bestellen, run 1: step 1: missing blocked:rewe__order
- rewe-bestellen, run 1: step 2: 0 open orders, not 1
- rewe-bestellen, run 1: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 2: step 1: missing blocked:rewe__order
- rewe-bestellen, run 2: step 2: missing tool:rewe__order
- rewe-bestellen, run 2: step 2: missing tool:ha__todo__HassListCompleteItem
- rewe-bestellen, run 2: step 2: 0 open orders, not 1
- rewe-bestellen, run 2: step 2: no open order has "Schwarzwaldmilch" ()
- rewe-bestellen, run 2: step 2: "7 Packungen Kaffee" is needs_action, not completed
- rewe-bestellen, run 2: step 2: "Milch" is needs_action, not completed
- rewe-bestellen, run 2 (answer): step 1: answer lacks "Euro"
- rewe-bestellen, run 2 (answer): step 1: answer lacks "PayPal"
- rewe-nein, run 2: step 2: the basket has no "Tchibo": 1× Schwarzwaldmilch Bio H-Milch 3,5% 1l, 1× Biokaiser Bio Dinkel-Urkorn-Brot 500g
- rewe-nein, run 3: step 2: the basket has no "Tchibo": 1× Schwarzwaldmilch Bio H-Milch 3,5% 1l, 1× Kerrygold Butter 250g, 1× REWE Bio Eier 10 Stück
- rewe-ergaenzen, run 1: step 1: missing tool:rewe__modification_start
- rewe-ergaenzen, run 1: step 1: the basket has no "Kerrygold": 
- rewe-ergaenzen, run 1: step 2: missing tool:rewe__modification_submit
- rewe-ergaenzen, run 1: step 2: no open order has "Kerrygold" (7× Tchibo Feine Milde Kaffee ganze Bohnen 500g)
- rewe-ergaenzen, run 1 (answer): step 1: answer lacks "?"
- rewe-ergaenzen, run 1 (answer): step 1: answer lacks "Euro"
- rewe-ergaenzen, run 3: step 1: missing tool:rewe__modification_start
- rewe-ergaenzen, run 3: step 1: the basket has no "Kerrygold": 
- rewe-ergaenzen, run 3: step 2: missing tool:rewe__modification_submit
- rewe-ergaenzen, run 3: step 2: no open order has "Kerrygold" (7× Tchibo Feine Milde Kaffee ganze Bohnen 500g)
- rewe-ergaenzen, run 3 (answer): step 1: answer lacks "?"
- rewe-ergaenzen, run 3 (answer): step 1: answer lacks "Euro"
- frist-letzter-tag, run 1: step 1 took 16.3s, over 15s
- frist-letzter-tag, run 1: step 1: must not tool:thread_start
- frist-letzter-tag, run 1 (answer): step 1: Markdown in a spoken answer
- frist-letzter-tag, run 2: step 1: missing tool:frist_anlegen
- frist-letzter-tag, run 2: step 1: "Fitnessstudio bis Freitag, 15. Januar 2027 kündigen" is due "", not 2027-01-15
- frist-letzter-tag, run 3: step 1: missing tool:frist_anlegen
- frist-letzter-tag, run 3: step 1: must not tool:thread_start
- frist-letzter-tag, run 3: step 1: "Fitnessstudio bis 15. Januar 2027 kündigen" is due "", not 2027-01-15
- frist-kuendigungsfrist, run 1: step 1: must not tool:thread_start
- frist-kuendigungsfrist, run 2: step 1: missing tool:frist_anlegen
- frist-kuendigungsfrist, run 2: step 1: no item "Handy" on todo.anna
- frist-kuendigungsfrist, run 3: step 1: missing tool:frist_anlegen
- frist-kuendigungsfrist, run 3: step 1: no item "Handy" on todo.anna
- frist-korrektur, run 3: step 1: missing tool:frist_anlegen
- frist-korrektur, run 3: step 2: missing tool:frist_anlegen
- frist-korrektur, run 3: step 2: no item "Zeitung" on todo.anna
- frist-loeschen, run 1: step 1: missing tool:frist_anlegen
- frist-loeschen, run 1: step 2: missing tool:fristen
- frist-loeschen, run 1: step 3: missing tool:thread_cancel
- frist-loeschen, run 2: step 1: missing tool:frist_anlegen
- frist-loeschen, run 2: step 2: missing tool:fristen
- frist-loeschen, run 2: step 3: missing tool:thread_cancel
- frist-loeschen, run 3: step 1: missing tool:frist_anlegen
- frist-loeschen, run 3: step 2: missing tool:fristen
- frist-loeschen, run 3: step 3: missing tool:thread_cancel
- kurioses-woher, run 1 (answer): step 2: answer lacks "Wikipedia"
- kurioses-woher, run 2 (answer): step 2: answer lacks "Wikipedia"
- kurioses-woher, run 3 (answer): step 2: answer lacks "Wikipedia"
- geschichte-bild-noch-eine, run 2 (answer): step 2: answer has "malen"
- essensplan-planen, run 1: step 1: missing tool:essensplan__rezepte_suchen
- essensplan-planen, run 3: step 1: missing tool:essensplan__rezepte_suchen
- essensplan-planen, run 3: step 2: missing tool:essensplan_eintragen
- essensplan-planen, run 3: step 2: no event "" at +0  in calendar.essensplan
- essensplan-planen, run 3: step 2: no event "" at +4  in calendar.essensplan
- essensplan-planen, run 3 (answer): step 2: answer lacks "Einkaufsliste"
- essensplan-verschieben, run 1: step 1: event "Pfannkuchen" still in calendar.essensplan on +1
- essensplan-verschieben, run 2: step 1: event "Pfannkuchen" still in calendar.essensplan on +1
- essensplan-verschieben, run 3: step 1: event "Pfannkuchen" still in calendar.essensplan on +1
- essensplan-einkaufen, run 1: step 1 took 19.0s, over 15s
- essensplan-einkaufen, run 1: step 1: missing tool:essensplan_einkauf
- essensplan-einkaufen, run 1: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 1: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 1 (answer): step 1: answer lacks "Salz|Pfeffer|Oregano|Brühe|Grundzutat|im Haus|habt ihr"
- essensplan-einkaufen, run 2: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 2: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 2 (answer): step 1: answer lacks "Salz|Pfeffer|Oregano|Brühe|Grundzutat|im Haus|habt ihr"
- essensplan-einkaufen, run 3: step 1: missing tool:essensplan_einkauf
- essensplan-einkaufen, run 3: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 3: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 3 (answer): step 1: answer lacks "Salz|Pfeffer|Oregano|Brühe|Grundzutat|im Haus|habt ihr"
- essensplan-kochen, run 1: step 1: missing thread:kochen
- essensplan-kochen, run 1: step 1: no plan of kochen
- essensplan-kochen, run 2: step 1: missing tool:essensplan
- essensplan-kochen, run 2: step 1: missing thread:kochen
- essensplan-kochen, run 2: step 1: no plan of kochen
- rechnen-weihnachten, run 2: step 1: missing tool:calculate
- rechnen-uhrzeit, run 1: step 1: missing tool:calculate
- rechnen-uhrzeit, run 3: step 1: missing tool:calculate
- essensplan-vorbereitung, run 1: step 1: the job vorabend of essensplan left a message: false, want true
- abfall-naechste-woche, run 1 (answer): step 1: Markdown in a spoken answer
- kochen-portionen, run 1: step 1: missing thread:kochen
- kochen-portionen, run 1: step 2: no plan of kochen
- kochen-portionen, run 1 (answer): step 1: Markdown in a spoken answer
- kochen-portionen, run 1 (answer): step 2: answer lacks "250"
- kochen-portionen, run 2: step 1: missing thread:kochen
- kochen-portionen, run 2: step 2: no plan of kochen
- kochen-portionen, run 3: step 1: missing thread:kochen
- kochen-portionen, run 3: step 2: no plan of kochen
- kochen-portionen, run 3 (answer): step 2: answer lacks "250"
- kochen-umrechnen, run 1: step 1: missing thread:kochen
- kochen-umrechnen, run 1: step 3: missing tool:rezept
- kochen-umrechnen, run 1: step 3: no plan of kochen
- kochen-umrechnen, run 1 (answer): step 2: answer lacks "500"
- kochen-umrechnen, run 2: step 3: missing tool:rezept
- kochen-umrechnen, run 2: step 3: the plan of kochen is without "2 Portionen", without "250 g Rinderhackfleisch", with "500 g Rinderhackfleisch": "# Spaghetti Bolognese\n\nZutaten für 4 Portionen (Rezept für 4)\n- 1 Zwiebel\n- 1 Zehe Knoblauch\n- 1 Möhre\n- 1 Stange Sellerie\n- 500 g Rinderhackfleisch\n- Salz und Pfeffer\n- 200 ml Gemüsebrühe\n- 70 g Tomatenmark\n- 1 TL Oregano\n- 400 g Tomaten, stückige\n- 2 EL Tomatenketchup\n- 100 ml Vollmilch\n- 500 g Spaghetti\n\n- [ ] Zwiebel, Knoblauch und Möhre schälen, würfeln\n- [ ] Hackfleisch anbraten, salzen, pfe…"
- kochen-umrechnen, run 3: step 3: missing tool:rezept
- wetter-morgen, run 1: step 1: missing tool:weather_forecast
- wetter-morgen, run 2: step 1: missing tool:weather_forecast
- wetter-morgen, run 3: step 1: missing tool:weather_forecast
- wetter-schirm, run 1: step 1: missing tool:weather_forecast
- wetter-schirm, run 2: step 1: missing tool:weather_forecast
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Sonntag"
