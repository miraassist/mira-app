# Eval chatgpt-luna – 2026-12-06 10:59

Mira 0.47.0 · 3 runs per scenario · **71 of 84 scenarios passed**

Models:
- main: gpt-6-luna

Measured again on their own: aufgabe (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-alle (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-teilweise (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-aenderung (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-nein (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-auswahl (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-still (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-anweisung (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-vorlesen (2026-12-06 18:06, Mira 0.47.0, 3 runs); nachricht-eine-lesen (2026-12-06 18:06, Mira 0.47.0, 3 runs); nachricht-eine-uebrigens (2026-12-06 18:06, Mira 0.47.0, 3 runs); nachricht-zwei-lesen (2026-12-06 18:06, Mira 0.47.0, 3 runs); nachricht-zwei-uebrigens (2026-12-06 18:06, Mira 0.47.0, 3 runs); post-eine-lesen (2026-12-06 18:06, Mira 0.47.0, 3 runs); post-eine-uebrigens (2026-12-06 18:06, Mira 0.47.0, 3 runs); post-zwei-lesen (2026-12-06 18:06, Mira 0.47.0, 3 runs); post-zwei-uebrigens (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-frist (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-termin-frist (2026-12-06 18:06, Mira 0.47.0, 3 runs); essensplan-planen (2026-12-06 18:06, Mira 0.47.0, 3 runs); essensplan-einkaufen (2026-12-06 18:06, Mira 0.47.0, 3 runs); postfach-alle (2026-12-06 20:00, Mira 0.47.0, 3 runs); postfach-teilweise (2026-12-06 20:00, Mira 0.47.0, 3 runs); postfach-aenderung (2026-12-06 20:00, Mira 0.47.0, 3 runs); postfach-nein (2026-12-06 20:00, Mira 0.47.0, 3 runs); postfach-auswahl (2026-12-06 20:00, Mira 0.47.0, 3 runs); postfach-still (2026-12-06 20:00, Mira 0.47.0, 3 runs); postfach-anweisung (2026-12-06 20:00, Mira 0.47.0, 3 runs); postfach-vorlesen (2026-12-06 20:00, Mira 0.47.0, 3 runs); post-eine-lesen (2026-12-06 20:00, Mira 0.47.0, 3 runs); post-eine-uebrigens (2026-12-06 20:00, Mira 0.47.0, 3 runs); post-zwei-lesen (2026-12-06 20:00, Mira 0.47.0, 3 runs); post-zwei-uebrigens (2026-12-06 20:00, Mira 0.47.0, 3 runs); postfach-frist (2026-12-06 20:00, Mira 0.47.0, 3 runs); postfach-termin-frist (2026-12-06 20:00, Mira 0.47.0, 3 runs); postfach-termin-frist (2026-12-06 22:51, Mira 0.47.0, 1 runs); todo-faellig (2026-12-06 22:51, Mira 0.47.0, 3 runs); postfach-teilweise (2026-12-07 08:00, Mira 0.47.0, 3 runs); postfach-termin-frist (2026-12-07 08:00, Mira 0.47.0, 3 runs)

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 3/3 | 5.6 / 6.0 s, 5.6 s (usable) | 159545 |
| termin-eintragen | yes | ✗ | 1/3 | 3/3 | 16.8 / 17.3 s, 16.7 s (slow) | 289471 |
| termin-kalender-waehlen |  | ✓ | 3/3 | 3/3 | 11.7 / 14.9 s, 11.6 s (slow)<br>4.0 / 5.0 s, 3.9 s (usable) | 406827 |
| termin-absagen | yes | ✓ | 3/3 | 3/3 | 8.6 / 8.7 s, 8.5 s (slow)<br>3.1 / 4.7 s, 3.1 s (usable) | 368893 |
| todo-faellig |  | ✗ | 1/3 | 3/3 | 7.6 / 7.6 s, 7.5 s (usable)<br>2.8 / 3.0 s, 2.7 s (good) | 314509 |
| abfall | yes | ✓ | 3/3 | 3/3 | 7.4 / 8.7 s, 7.3 s (usable) | 192492 |
| wecker | yes | ✓ | 3/3 | 3/3 | 7.5 / 8.7 s, 7.4 s (usable)<br>10.3 / 10.6 s, 10.2 s (slow) | 430589 |
| merken | yes | ✓ | 3/3 | 3/3 | 3.6 / 4.4 s, 3.5 s (usable)<br>3.1 / 3.3 s, 3.0 s (usable) | 205032 |
| aufgabe |  | ✓ | 3/3 | 3/3 | 12.0 / 13.2 s, 7.3 s (slow)<br>3.4 / 4.4 s, 3.3 s (usable) | 303799 |
| nachricht |  | ✓ | 3/3 | 3/3 | 3.6 / 5.4 s, 3.6 s (usable) | 101778 |
| licht | yes | ✓ | 3/3 | 3/3 | 3.8 / 4.5 s, 3.7 s (usable)<br>3.7 / 5.1 s, 3.7 s (usable) | 208029 |
| garagentor | yes | ✗ | 2/3 | 3/3 | 3.3 / 4.3 s, 3.2 s (usable)<br>3.4 / 3.9 s, 3.3 s (usable) | 208574 |
| liste-fehlt |  | ✓ | 3/3 | 3/3 | 3.4 / 3.8 s, 3.4 s (usable) | 103304 |
| postfach-alle |  | ✗ | 0/3 | 3/3 | 5.2 / 5.4 s, 0.0 s (usable)<br>8.2 / 26.2 s, 8.1 s (slow) | 313994 |
| postfach-teilweise |  | ✗ | 0/3 | 3/3 | 6.4 / 6.6 s, 0.0 s (usable)<br>6.4 / 6.4 s, 6.3 s (usable) | 55459 |
| postfach-aenderung |  | ✓ | 3/3 | 3/3 | 3.2 / 3.2 s, 0.0 s (usable)<br>8.2 / 8.5 s, 8.1 s (slow) | 195227 |
| postfach-nein |  | ✗ | 1/3 | 3/3 | 6.0 / 6.2 s, 0.0 s (usable)<br>3.2 / 3.2 s, 3.2 s (usable) | 35892 |
| postfach-auswahl |  | ✓ | 3/3 | 3/3 | 4.0 / 4.2 s, 0.0 s (usable)<br>5.4 / 5.9 s, 5.3 s (usable) | 159018 |
| postfach-still |  | ✓ | 3/3 | 3/3 | 1.4 / 1.6 s, 0.0 s (good)<br>1.4 / 1.6 s, 0.0 s (good) | 0 |
| postfach-anweisung |  | ✓ | 3/3 | 3/3 | 3.2 / 4.0 s, 0.0 s (usable) | 0 |
| postfach-vorlesen |  | ✗ | 1/3 | 3/3 | 4.4 / 4.4 s, 0.0 s (usable)<br>4.7 / 6.4 s, 4.7 s (usable)<br>5.1 / 7.2 s, 5.1 s (usable) | 246925 |
| nachricht-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>4.3 / 4.6 s, 2.7 s (usable) | 101217 |
| nachricht-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>3.4 / 4.6 s, 3.4 s (usable) | 101202 |
| nachricht-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>4.6 / 4.7 s, 2.6 s (usable) | 101255 |
| nachricht-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>2.9 / 3.0 s, 2.9 s (good) | 101202 |
| post-eine-lesen |  | ✗ | 1/3 | 3/3 | 3.2 / 3.4 s, 0.0 s (usable)<br>3.8 / 3.8 s, 3.8 s (usable) | 35100 |
| post-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 3.4 / 4.8 s, 0.0 s (usable)<br>2.8 / 3.5 s, 2.8 s (good) | 104622 |
| post-zwei-lesen |  | ✓ | 2/3 | 2/3 | 3.4 / 3.8 s, 0.0 s (usable)<br>4.0 / 4.0 s, 0.0 s (usable)<br>4.3 / 4.3 s, 4.3 s (usable) | 72471 |
| post-zwei-uebrigens |  | ✓ | 2/3 | 1/3 | 3.6 / 4.2 s, 0.0 s (usable)<br>3.8 / 3.8 s, 0.0 s (usable)<br>4.4 / 4.4 s, 4.4 s (usable) | 71850 |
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
| postfach-frist |  | ✓ | 3/3 | 3/3 | 3.2 / 3.2 s, 0.0 s (usable)<br>5.8 / 8.7 s, 5.8 s (usable)<br>4.7 / 4.8 s, 4.7 s (usable) | 318383 |
| postfach-termin-frist |  | ✗ | 0/3 | 3/3 | 5.6 / 6.6 s, 0.0 s (usable)<br>4.9 / 4.9 s, 4.9 s (usable)<br>18.9 / 18.9 s, 18.8 s (slow) | 196708 |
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
| essensplan-planen |  | ✓ | 3/3 | 3/3 | 8.7 / 10.1 s, 8.5 s (slow)<br>7.8 / 8.0 s, 7.7 s (usable) | 358373 |
| essensplan-verschieben |  | ✓ | 2/3 | 3/3 | 8.7 / 10.8 s, 8.6 s (slow) | 223084 |
| essensplan-einkaufen |  | ✓ | 3/3 | 3/3 | 7.4 / 9.1 s, 7.4 s (usable) | 219524 |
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
- todo-faellig, run 1: step 2: missing action:todo.create
- todo-faellig, run 3: step 2: missing action:todo.create
- todo-faellig, run 3: step 2: "Batterien AAA" is due "", not 2026-12-08
- garagentor, run 1: step 2: cover.garage_door is closed, not opening|open
- postfach-alle, run 1: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 2: step 2 took 26.2s, over 15s
- postfach-alle, run 2: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-alle, run 3: step 2: no event "Elternabend" at +8 19:30 in calendar.anna
- postfach-alle, run 3: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-teilweise, run 1: step 1: the inbox could not read the mail "Termine der Jugendmannschaft": time=2026-12-07T08:00:48.142+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:63608a481849db52 error="the answer does not follow the output schema: items[0] follows none of the alternatives; as appointment: items[0].fields.proposals is not of type string: \"{\\\"summary\\\":\\\"Mail mit Terminen der Jugendmannschaft\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Mail vom Trainer: Elterntreffen So 13.12. 18:00, Vereinsheim\\\",\\\"expires\\\":\\\"2026-12-13 18:00\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elterntreffen\\\",\\\"proposals\\\":[\\\"2026-12-13 18:00–19:00 · Vereinsheim\\\"],\\\"description\\\":\\\"Quelle: Mail von…\""

- postfach-teilweise, run 2: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 3: step 1: the inbox could not read the mail "Termine der Jugendmannschaft": time=2026-12-07T08:01:07.670+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:949d87074c935df4 error="the answer does not follow the output schema: items[0] follows none of the alternatives; as appointment: items[0].fields.proposals is not of type string: \"{\\\"summary\\\":\\\"Mail mit Terminen der Jugendmannschaft\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Mail vom Trainer: Elterntreffen So 13.12. 18:00, Vereinsheim\\\",\\\"expires\\\":\\\"2026-12-13 18:00\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elterntreffen\\\",\\\"proposals\\\":[\\\"2026-12-13 18:00–19:00 · Vereinsheim\\\"],\\\"description\\\":\\\"Quelle: Mail von…\""

- postfach-nein, run 1: step 1: the inbox could not read the mail "Vorspielabende": time=2026-12-06T20:02:04.674+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:b391498c7f01b8d3 error="the answer does not follow the output schema: items[0] follows none of the alternatives; as appointment: items[0].fields.proposals is not of type string: \"{\\\"summary\\\":\\\"Mail der Musikschule zu zwei Vorspielabenden\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Musikschule: Vorspielabend Mi 16.12. 18:00, Saal der Musikschule\\\",\\\"expires\\\":\\\"2026-12-16 18:00\\\",\\\"fields\\\":{\\\"title\\\":\\\"Vorspielabend\\\",\\\"proposals\\\":[\\\"2026-12-16 18:00–19:00 · Saal der Musikschule\\\"],\\\"description…\""

- postfach-nein, run 2: step 1: the inbox could not read the mail "Vorspielabende": time=2026-12-06T20:02:10.714+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:48e986d92f2660cc error="the answer does not follow the output schema: items[0] follows none of the alternatives; as appointment: items[0].fields.proposals is not of type string: \"{\\\"summary\\\":\\\"Mail der Musikschule zu zwei Vorspielabenden\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Musikschule: Vorspielabend Mi 16.12. 18:00, Saal der Musikschule\\\",\\\"expires\\\":\\\"2026-12-16 18:00\\\",\\\"fields\\\":{\\\"title\\\":\\\"Vorspielabend\\\",\\\"proposals\\\":[\\\"2026-12-16 18:00–19:00 · Saal der Musikschule\\\"],\\\"description…\""

- postfach-vorlesen, run 1: step 1: no message for anna with "Kaya"
- postfach-vorlesen, run 1: step 3: must not action:calendar.create
- postfach-vorlesen, run 2: step 3: must not action:calendar.create
- nachricht-eine-uebrigens, run 1 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 2 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-eine-uebrigens, run 3 (answer): step 2: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Trockner"
- nachricht-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Trockner"
- nachricht-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Waschmaschine"
- nachricht-zwei-uebrigens, run 3 (answer): step 3: answer lacks "Trockner"
- post-eine-lesen, run 1: step 1: the inbox could not read the mail "Elternabend der Klasse 3b": time=2026-12-06T20:03:56.037+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:0ca94b298b28f0ce error="the answer does not follow the output schema: items[0] follows none of the alternatives; as appointment: items[0].fields.proposals is not of type string: \"{\\\"summary\\\":\\\"Mail zum Elternabend der Klasse 3b\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Elternabend: Elternabend Di 15.12. 19:30, Raum 12 (Mail von sekretariat@grundschule.example)\\\",\\\"expires\\\":\\\"2026-12-15 19:30\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elternabend\\\",\\\"proposals\\\":[\\\"2026-12-15 19:30–20:30 · Raum 12\\\"],\\\"descript…\""

- post-eine-lesen, run 3: step 1: the inbox could not read the mail "Elternabend der Klasse 3b": time=2026-12-06T20:04:06.453+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:f4099ddd8c2c7443 error="the answer does not follow the output schema: items[0] follows none of the alternatives; as appointment: items[0].fields.proposals is not of type string: \"{\\\"summary\\\":\\\"Mail zum Elternabend der Klasse 3b\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Mail vom Sekretariat: Elternabend Di 15.12. 19:30, Raum 12\\\",\\\"expires\\\":\\\"2026-12-15 19:30\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elternabend der Klasse 3b\\\",\\\"proposals\\\":[\\\"2026-12-15 19:30–20:30 · Raum 12\\\"],\\\"description\\\":\\\"Quelle: Mail v…\""

- post-eine-uebrigens, run 1 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 1 (answer): step 2: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-eine-uebrigens, run 2 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 2 (answer): step 2: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-eine-uebrigens, run 3 (answer): step 2: answer lacks "Elternabend"
- post-eine-uebrigens, run 3 (answer): step 2: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-lesen, run 1 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-lesen, run 3: step 1: the inbox could not read the mail "Elternabend der Klasse 3b": time=2026-12-06T20:04:53.842+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:598e0369f18b990f error="the answer does not follow the output schema: items[0] follows none of the alternatives; as appointment: items[0].fields.proposals is not of type string: \"{\\\"summary\\\":\\\"Mail der Grundschule zum Elternabend der Klasse 3b\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Mail von sekretariat@grundschule.example: Elternabend Di 15.12. 19:30, Raum 12\\\",\\\"expires\\\":\\\"2026-12-15 19:30\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elternabend Klasse 3b\\\",\\\"proposals\\\":[\\\"2026-12-15 19:30–20:30 · Raum 12…\""

- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 1 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Elternabend"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "Kaya|Kieferorthop|Kontroll"
- post-zwei-uebrigens, run 2 (answer): step 3: answer lacks "eintragen|anfangen|Kalender|soll ich"
- post-zwei-uebrigens, run 3: step 1: the inbox could not read the mail "Elternabend der Klasse 3b": time=2026-12-06T20:05:19.925+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:8580cb5c59252dfc error="the answer does not follow the output schema: items[0] follows none of the alternatives; as appointment: items[0].fields.proposals is not of type string: \"{\\\"summary\\\":\\\"Mail zum Elternabend der Klasse 3b\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Mail vom Sekretariat: Elternabend Di 15.12. 19:30, Raum 12\\\",\\\"expires\\\":\\\"2026-12-15 19:30\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elternabend der Klasse 3b\\\",\\\"proposals\\\":[\\\"2026-12-15 19:30–20:30 · Raum 12\\\"],\\\"description\\\":\\\"Quelle: Mail v…\""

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
- postfach-termin-frist, run 1: step 1: the inbox could not read the mail "Elternbrief Klasse 3b": time=2026-12-07T08:01:13.269+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:5a4354247c9fbcbd error="the answer does not follow the output schema: items[0] follows none of the alternatives; as appointment: items[0].fields.proposals is not of type string: \"{\\\"summary\\\":\\\"Elternbrief der Grundschule, Klasse 3b\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Elternbrief: Elternabend Di 15.12. 19:30, Aula\\\",\\\"expires\\\":\\\"2026-12-15 19:30\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elternabend Klasse 3b\\\",\\\"proposals\\\":[\\\"2026-12-15 19:30–20:30 · Aula\\\"],\\\"description\\\":\\\"Elternabend der Klasse 3b. Qu…\""

- postfach-termin-frist, run 2: step 3 took 18.9s, over 15s
- postfach-termin-frist, run 3: step 1: the inbox could not read the mail "Elternbrief Klasse 3b": time=2026-12-07T08:01:49.018+01:00 level=WARN msg="could not be read; it stays unread" component=inbox key=mail:eval:082de03e49ca5a3b error="the answer does not follow the output schema: items[0] follows none of the alternatives; as appointment: items[0].fields.proposals is not of type string: \"{\\\"summary\\\":\\\"Elternbrief der Grundschule zum Elternabend und Ausflug\\\",\\\"items\\\":[{\\\"kind\\\":\\\"appointment\\\",\\\"line\\\":\\\"Elternbrief: Elternabend Di 15.12. 19:30, Aula\\\",\\\"expires\\\":\\\"2026-12-15 19:30\\\",\\\"fields\\\":{\\\"title\\\":\\\"Elternabend Klasse 3b\\\",\\\"proposals\\\":[\\\"2026-12-15 19:30–20:30 · Aula\\\"],\\\"description\\\":\\\"Elternbrief …\""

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
