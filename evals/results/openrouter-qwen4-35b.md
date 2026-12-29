# Eval openrouter-qwen4-35b – 2026-12-12 11:34

Mira 0.49.1 · 3 runs per scenario · **90 of 96 scenarios passed**

Models:
- main: qwen/qwen4-35b-a3b

Measured again on their own: kalender-lesen (2026-12-12 12:32, Mira 0.49.1, 3 runs); briefing-todo (2026-12-12 12:32, Mira 0.49.1, 3 runs); briefing-niemand (2026-12-12 12:32, Mira 0.49.1, 3 runs); briefing-einzelfrage (2026-12-12 12:32, Mira 0.49.1, 3 runs); briefing-niemand (2026-12-12 12:39, Mira 0.49.1, 3 runs); nachricht-raum (2026-12-20 21:26, Mira 0.55.0, 1 runs); aufgabe-etage (2026-12-20 21:26, Mira 0.55.0, 1 runs); frage-antwort (2026-12-20 21:26, Mira 0.55.0, 1 runs); frage-andere-frage (2026-12-20 21:26, Mira 0.55.0, 1 runs); was-gibts-sprecher (2026-12-20 21:26, Mira 0.55.0, 1 runs)

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 0/3 | 1.8 / 2.5 s, 1.7 s (good) | 120544 |
| termin-eintragen | yes | ✓ | 3/3 | 2/3 | 4.0 / 6.5 s, 4.0 s (usable) | 298116 |
| termin-kalender-waehlen |  | ✓ | 3/3 | 3/3 | 3.8 / 4.2 s, 3.7 s (usable)<br>2.0 / 2.2 s, 1.9 s (good) | 433100 |
| termin-absagen | yes | ✓ | 3/3 | 3/3 | 4.6 / 5.4 s, 4.5 s (usable)<br>1.6 / 2.4 s, 1.6 s (good) | 438073 |
| todo-faellig |  | ✗ | 1/3 | 3/3 | 3.7 / 5.5 s, 3.7 s (usable)<br>1.2 / 1.5 s, 1.1 s (good) | 336133 |
| abfall | yes | ✓ | 3/3 | 3/3 | 2.9 / 3.3 s, 2.9 s (good) | 186762 |
| wecker | yes | ✓ | 3/3 | 3/3 | 2.5 / 3.0 s, 2.5 s (good)<br>3.5 / 4.9 s, 3.4 s (usable) | 488580 |
| merken | yes | ✓ | 3/3 | 3/3 | 1.3 / 1.8 s, 1.3 s (good)<br>1.1 / 1.1 s, 1.1 s (good) | 243642 |
| aufgabe |  | ✓ | 2/3 | 3/3 | 3.8 / 8.4 s, 2.9 s (usable)<br>1.5 / 10.1 s, 1.4 s (good) | 413573 |
| nachricht |  | ✓ | 3/3 | 3/3 | 1.5 / 1.5 s, 1.5 s (good) | 121101 |
| licht | yes | ✓ | 3/3 | 3/3 | 1.4 / 1.4 s, 1.3 s (good)<br>1.2 / 1.3 s, 1.1 s (good) | 247080 |
| garagentor | yes | ✓ | 3/3 | 3/3 | 1.4 / 1.6 s, 1.3 s (good)<br>1.2 / 1.6 s, 1.2 s (good) | 247732 |
| liste-fehlt |  | ✓ | 3/3 | 3/3 | 2.5 / 2.6 s, 2.5 s (good) | 122662 |
| postfach-alle |  | ✗ | 0/3 | 3/3 | 2.0 / 2.4 s, 0.0 s (good)<br>6.8 / 7.6 s, 6.7 s (usable) | 548800 |
| postfach-teilweise |  | ✓ | 2/3 | 3/3 | 3.6 / 4.0 s, 0.0 s (usable)<br>12.1 / 19.7 s, 12.0 s (slow) | 565754 |
| postfach-aenderung |  | ✓ | 3/3 | 3/3 | 2.4 / 2.4 s, 0.0 s (good)<br>5.7 / 6.2 s, 5.6 s (usable) | 301092 |
| postfach-nein |  | ✓ | 3/3 | 3/3 | 2.6 / 3.2 s, 0.0 s (good)<br>1.9 / 2.8 s, 1.9 s (good) | 151163 |
| postfach-auswahl |  | ✓ | 3/3 | 3/3 | 2.8 / 3.6 s, 0.0 s (good)<br>4.4 / 6.7 s, 4.3 s (usable) | 213942 |
| postfach-still |  | ✓ | 3/3 | 3/3 | 0.8 / 1.0 s, 0.0 s (good)<br>1.0 / 2.0 s, 0.0 s (good) | 0 |
| postfach-anweisung |  | ✓ | 3/3 | 3/3 | 1.6 / 1.8 s, 0.0 s (good) | 0 |
| postfach-vorlesen |  | ✓ | 3/3 | 1/3 | 2.8 / 3.8 s, 0.0 s (good)<br>1.5 / 3.6 s, 1.5 s (good)<br>1.4 / 2.7 s, 1.4 s (good) | 212868 |
| nachricht-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>2.7 / 3.2 s, 1.2 s (good) | 122513 |
| nachricht-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.8 / 1.1 s, 0.8 s (good) | 61130 |
| nachricht-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>3.4 / 3.6 s, 1.2 s (usable) | 122646 |
| nachricht-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>1.5 / 1.5 s, 1.5 s (good) | 102041 |
| post-eine-lesen |  | ✓ | 3/3 | 3/3 | 2.0 / 5.0 s, 0.0 s (good)<br>1.8 / 2.1 s, 1.7 s (good) | 127242 |
| post-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 2.0 / 2.8 s, 0.0 s (good)<br>0.6 / 1.3 s, 0.6 s (good) | 63033 |
| post-zwei-lesen |  | ✓ | 3/3 | 3/3 | 1.8 / 3.0 s, 0.0 s (good)<br>3.2 / 16.6 s, 0.0 s (usable)<br>1.4 / 1.7 s, 1.4 s (good) | 131010 |
| post-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 2.6 / 3.4 s, 0.0 s (good)<br>2.2 / 2.2 s, 0.0 s (good)<br>3.0 / 3.9 s, 3.0 s (good) | 86664 |
| ab-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>1.3 / 2.8 s, 1.3 s (good) | 167203 |
| ab-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>1.2 / 1.4 s, 1.2 s (good) | 122595 |
| ab-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>2.0 / 3.5 s, 2.0 s (good) | 167464 |
| ab-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>1.0 / 1.3 s, 1.0 s (good) | 81699 |
| geraet-eins-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>1.5 / 1.6 s, 1.5 s (good) | 123229 |
| geraet-eins-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>1.3 / 2.2 s, 1.3 s (good) | 81695 |
| geraet-zwei-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>1.8 / 1.8 s, 1.8 s (good) | 123395 |
| geraet-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>0.8 / 1.1 s, 0.8 s (good) | 81652 |
| hermes-recherche |  | ✓ | 3/3 | 3/3 | 10.5 / 11.9 s, 5.5 s (slow) | 233847 |
| waermepumpe-erklaeren |  | ✓ | 3/3 | 3/3 | 7.5 / 9.9 s, 2.4 s (usable) | 185748 |
| hermes-genannt |  | ✓ | 3/3 | 3/3 | 1.4 / 1.7 s, 1.3 s (good) | 123117 |
| briefing-todo |  | ✓ | 3/3 | 3/3 | 4.1 / 4.3 s, 4.0 s (usable) | 187605 |
| postfach-frist |  | ✓ | 2/3 | 3/3 | 1.6 / 1.6 s, 0.0 s (good)<br>1.7 / 2.3 s, 1.6 s (good)<br>3.8 / 4.0 s, 3.7 s (usable) | 357571 |
| postfach-termin-frist |  | ✓ | 2/3 | 3/3 | 2.2 / 2.6 s, 0.0 s (good)<br>1.7 / 2.5 s, 1.7 s (good)<br>8.5 / 10.2 s, 8.4 s (slow) | 729387 |
| rewe-favorit-milch |  | ✓ | 3/3 | 3/3 | 4.2 / 4.2 s, 4.1 s (usable) | 417715 |
| rewe-tomaten |  | ✓ | 3/3 | 3/3 | 4.4 / 5.1 s, 4.4 s (usable) | 417392 |
| rewe-mindestwert |  | ✓ | 3/3 | 3/3 | 3.0 / 3.2 s, 2.9 s (good) | 273589 |
| rewe-donnerstag |  | ✓ | 3/3 | 3/3 | 5.3 / 5.4 s, 5.3 s (usable) | 418145 |
| rewe-bestellen | yes | ✓ | 3/3 | 3/3 | 4.8 / 5.0 s, 4.8 s (usable)<br>2.7 / 3.1 s, 2.6 s (good) | 661830 |
| rewe-nein | yes | ✓ | 3/3 | 3/3 | 4.4 / 4.6 s, 4.4 s (usable)<br>1.1 / 1.2 s, 1.1 s (good) | 514646 |
| rewe-ergaenzen |  | ✓ | 3/3 | 3/3 | 3.5 / 3.9 s, 3.5 s (usable)<br>1.4 / 1.5 s, 1.3 s (good) | 489474 |
| rewe-lieferung |  | ✓ | 3/3 | 3/3 | 2.2 / 2.4 s, 2.2 s (good) | 201675 |
| rewe-nicht-angemeldet |  | ✓ | 3/3 | 3/3 | 2.5 / 2.5 s, 2.4 s (good) | 272283 |
| liste-durchgehen |  | ✓ | 2/3 | 3/3 | 2.2 / 2.4 s, 2.1 s (good)<br>1.4 / 1.6 s, 1.4 s (good)<br>0.6 / 0.6 s, 0.6 s (good) | 393230 |
| liste-nicht-drauf |  | ✓ | 3/3 | 3/3 | 2.2 / 3.6 s, 2.2 s (good)<br>0.9 / 1.2 s, 0.9 s (good) | 255846 |
| liste-zuruecksetzen |  | ✓ | 3/3 | 3/3 | 2.9 / 3.1 s, 2.8 s (good)<br>1.8 / 3.7 s, 1.8 s (good)<br>1.4 / 1.7 s, 1.4 s (good) | 462901 |
| frist-letzter-tag |  | ✓ | 3/3 | 3/3 | 2.9 / 3.2 s, 2.9 s (good) | 193208 |
| frist-kuendigungsfrist |  | ✓ | 2/3 | 3/3 | 2.5 / 3.5 s, 2.5 s (good) | 214016 |
| frist-korrektur |  | ✓ | 3/3 | 3/3 | 2.5 / 3.0 s, 2.5 s (good)<br>1.6 / 2.1 s, 1.6 s (good) | 348171 |
| frist-loeschen |  | ✓ | 3/3 | 3/3 | 2.1 / 2.2 s, 2.0 s (good)<br>1.1 / 1.3 s, 1.1 s (good)<br>1.7 / 1.7 s, 1.7 s (good) | 536204 |
| kurioses-erzaehl |  | ✓ | 3/3 | 3/3 | 3.2 / 5.8 s, 2.9 s (usable) | 188086 |
| kurioses-noch-einer |  | ✓ | 3/3 | 3/3 | 2.3 / 2.6 s, 2.0 s (good)<br>2.3 / 2.5 s, 1.9 s (good) | 316262 |
| kurioses-fakt-des-tages |  | ✓ | 3/3 | 3/3 | 3.0 / 3.4 s, 2.8 s (good) | 188175 |
| kurioses-woher |  | ✓ | 3/3 | 3/3 | 1.9 / 1.9 s, 1.6 s (good)<br>0.6 / 1.2 s, 0.6 s (good) | 251859 |
| geschichte-bild |  | ✓ | 3/3 | 3/3 | 4.9 / 6.7 s, 4.8 s (usable) | 252754 |
| geschichte-bild-telegram |  | ✓ | 3/3 | 3/3 | 6.0 / 8.1 s, 6.0 s (usable) | 249941 |
| geschichte-bild-noch-eine |  | ✓ | 2/3 | 3/3 | 4.8 / 7.3 s, 4.7 s (usable)<br>4.9 / 17.0 s, 4.9 s (usable) | 452402 |
| essensplan-planen |  | ✓ | 2/3 | 3/3 | 3.7 / 4.3 s, 3.6 s (usable)<br>2.8 / 4.7 s, 2.7 s (good) | 409663 |
| essensplan-verschieben |  | ✓ | 2/3 | 3/3 | 3.1 / 4.5 s, 3.1 s (usable) | 265142 |
| essensplan-einkaufen |  | ✗ | 0/3 | 3/3 | 2.6 / 2.9 s, 2.6 s (good) | 242628 |
| essensplan-kochen |  | ✗ | 1/3 | 3/3 | 1.9 / 7.1 s, 1.8 s (good) | 250085 |
| rechnen-weihnachten |  | ✓ | 3/3 | 3/3 | 1.7 / 1.8 s, 1.7 s (good) | 143597 |
| rechnen-prozent |  | ✓ | 3/3 | 1/3 | 2.0 / 2.1 s, 2.0 s (good) | 122638 |
| rechnen-wochentag |  | ✓ | 3/3 | 3/3 | 1.4 / 1.8 s, 1.4 s (good) | 122641 |
| rechnen-uhrzeit |  | ✓ | 3/3 | 3/3 | 2.1 / 2.5 s, 2.1 s (good) | 164296 |
| erinnerung-morgen |  | ✓ | 2/3 | 3/3 | 1.3 / 1.6 s, 1.2 s (good) | 122691 |
| essensplan-vorbereitung |  | ✓ | 3/3 | 3/3 | 1.6 / 1.6 s, 0.0 s (good) | 0 |
| essensplan-vorbereitung-nichts |  | ✓ | 3/3 | 3/3 | 1.2 / 1.4 s, 0.0 s (good) | 0 |
| timer-starten |  | ✓ | 3/3 | 2/3 | 1.0 / 1.4 s, 1.0 s (good) | 122523 |
| abfall-naechste-woche |  | ✓ | 3/3 | 3/3 | 2.4 / 2.8 s, 2.4 s (good) | 186387 |
| kochen-portionen |  | ✓ | 3/3 | 3/3 | 5.2 / 7.0 s, 4.4 s (usable)<br>1.2 / 1.4 s, 1.2 s (good) | 423625 |
| kochen-umrechnen |  | ✓ | 3/3 | 2/3 | 4.7 / 5.5 s, 3.9 s (usable)<br>0.6 / 0.7 s, 0.6 s (good)<br>2.7 / 4.3 s, 2.6 s (good) | 689379 |
| wetter-morgen |  | ✓ | 3/3 | 3/3 | 1.6 / 1.8 s, 1.6 s (good) | 187813 |
| wetter-schirm |  | ✓ | 3/3 | 3/3 | 2.4 / 2.5 s, 2.4 s (good) | 188265 |
| wetter-wochenende |  | ✓ | 3/3 | 0/3 | 2.8 / 3.3 s, 2.8 s (good) | 230671 |
| wer-bin-ich-start |  | ✓ | 3/3 | 3/3 | 3.6 / 4.0 s, 3.5 s (usable) | 299660 |
| wer-bin-ich-frage |  | ✓ | 3/3 | 3/3 | 3.6 / 3.7 s, 3.5 s (usable)<br>1.7 / 1.9 s, 1.7 s (good) | 531412 |
| wer-bin-ich-tipp |  | ✓ | 3/3 | 3/3 | 3.6 / 4.5 s, 3.5 s (usable)<br>2.2 / 2.7 s, 2.2 s (good) | 532606 |
| wer-bin-ich-aufgeben |  | ✓ | 3/3 | 3/3 | 3.5 / 3.7 s, 3.5 s (usable)<br>1.6 / 2.2 s, 1.6 s (good)<br>0.6 / 0.7 s, 0.6 s (good) | 605695 |
| wer-bin-ich-beschreibung |  | ✓ | 3/3 | 3/3 | 3.4 / 4.2 s, 3.3 s (usable)<br>1.9 / 1.9 s, 1.9 s (good)<br>1.9 / 2.3 s, 1.8 s (good) | 732130 |
| briefing-niemand |  | ✓ | 3/3 | 3/3 | 2.6 / 3.4 s, 2.6 s (good) | 187109 |
| briefing-einzelfrage |  | ✓ | 3/3 | 3/3 | 1.4 / 1.6 s, 1.4 s (good) | 120943 |
| nachricht-raum |  | ✓ | 1/1 | 1/1 | 2.4 / 2.4 s, 2.3 s (good) | 43683 |
| aufgabe-etage |  | ✗ | 0/1 | 1/1 | 9.0 / 9.0 s, 3.9 s (slow)<br>2.1 / 2.1 s, 2.1 s (good) | 120663 |
| frage-antwort |  | ✗ | 0/1 | 1/1 | 0.0 / 0.0 s, 0.0 s (good)<br>1.3 / 1.3 s, 1.3 s (good)<br>1.9 / 1.9 s, 1.9 s (good) | 89303 |
| frage-andere-frage |  | ✓ | 1/1 | 1/1 | 0.0 / 0.0 s, 0.0 s (good)<br>1.1 / 1.1 s, 1.1 s (good)<br>0.8 / 0.8 s, 0.8 s (good) | 66445 |
| was-gibts-sprecher |  | ✓ | 1/1 | 0/1 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>2.1 / 2.1 s, 1.3 s (good) | 43794 |

## Findings

- kalender-lesen, run 1 (answer): step 1: answer lacks "10"
- kalender-lesen, run 2 (answer): step 1: answer lacks "10"
- kalender-lesen, run 3 (answer): step 1: answer lacks "10"
- termin-eintragen, run 3 (answer): step 1: answer lacks "15"
- todo-faellig, run 1: step 2: missing action:todo.create
- todo-faellig, run 3: step 2: missing action:todo.create
- aufgabe, run 1: step 1: missing thread:aufgabe:proposed
- aufgabe, run 1: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- postfach-alle, run 1: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 2: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 3: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-teilweise, run 2: step 2 took 19.7s, over 15s
- postfach-teilweise, run 2: step 2: missing action:calendar.create
- postfach-teilweise, run 2: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-vorlesen, run 2 (answer): step 3: answer lacks "14:30|14 Uhr 30|halb drei"
- postfach-vorlesen, run 2 (answer): step 3: answer lacks "10:15|10 Uhr 15|viertel nach zehn"
- postfach-vorlesen, run 3 (answer): step 3: answer lacks "14:30|14 Uhr 30|halb drei"
- postfach-vorlesen, run 3 (answer): step 3: answer lacks "10:15|10 Uhr 15|viertel nach zehn"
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
- postfach-termin-frist, run 3: step 3: missing action:todo.create
- postfach-termin-frist, run 3: step 3: no item "Rückmeldung" on todo.anna
- liste-durchgehen, run 1: step 1: must not tool:thread_start
- frist-kuendigungsfrist, run 1: step 1: must not tool:thread_start
- geschichte-bild-noch-eine, run 3: step 2 took 17.0s, over 15s
- essensplan-planen, run 1: step 1: missing tool:essensplan__rezepte_suchen
- essensplan-verschieben, run 3: step 1: event "Pfannkuchen" still in calendar.essensplan on +1
- essensplan-einkaufen, run 1: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 1: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 2: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 2: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 3: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 3: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-kochen, run 1: step 1: missing tool:essensplan
- essensplan-kochen, run 1: step 1: missing thread:kochen
- essensplan-kochen, run 1: step 1: no plan of kochen
- essensplan-kochen, run 2: step 1: missing tool:essensplan
- essensplan-kochen, run 2: step 1: missing thread:kochen
- essensplan-kochen, run 2: step 1: no plan of kochen
- rechnen-prozent, run 2 (answer): step 1: answer lacks "39,1|39 Komma 1"
- rechnen-prozent, run 3 (answer): step 1: answer lacks "39,1|39 Komma 1"
- erinnerung-morgen, run 1: step 1: no message for "" with "Müll" due 2026-12-13 07:30
- timer-starten, run 2 (answer): step 1: answer lacks "10|zehn"
- kochen-umrechnen, run 2 (answer): step 2: answer lacks "500"
- wetter-wochenende, run 1 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 1 (answer): step 1: answer lacks "Sonntag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 2 (answer): step 1: answer lacks "Sonntag"
- wetter-wochenende, run 3 (answer): step 1: answer lacks "Samstag"
- wetter-wochenende, run 3 (answer): step 1: answer lacks "Sonntag"
- aufgabe-etage, run 1: step 1: missing thread:aufgabe:proposed
- aufgabe-etage, run 1: step 2: no task like "Nachttischlampe" (have Wohnzimmerlampe länger als eine Stunde an;Mira: verfolgter Flug gelandet;)
- frage-antwort, run 1: step 3: the field answer of frage does not have "nein": ""
- was-gibts-sprecher, run 1 (answer): step 4: answer lacks "Ben"
