# Eval openrouter-mistral-5-nano – 2026-12-29 09:16

Mira 0.58.0 · 3 runs per scenario · **109 of 118 scenarios passed**

Models:
- main: mistralai/mistral-5-nano

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 3/3 | 2.9 / 3.1 s, 2.9 s (good) | 115427 |
| termin-eintragen | yes | ✓ | 3/3 | 3/3 | 5.3 / 10.3 s, 5.3 s (usable) | 259519 |
| termin-kalender-waehlen |  | ✓ | 3/3 | 3/3 | 5.1 / 6.0 s, 5.1 s (usable) | 236387 |
| termin-absagen | yes | ✗ | 2/3 | 3/3 | 6.1 / 6.8 s, 6.1 s (usable)<br>2.7 / 4.6 s, 2.7 s (good) | 411534 |
| todo-faellig |  | ✓ | 3/3 | 3/3 | 6.3 / 8.6 s, 6.3 s (usable)<br>2.8 / 3.8 s, 2.8 s (good) | 376164 |
| abfall | yes | ✓ | 3/3 | 1/3 | 4.9 / 6.9 s, 4.9 s (usable) | 214002 |
| wecker | yes | ✓ | 3/3 | 3/3 | 5.6 / 6.8 s, 5.5 s (usable)<br>5.2 / 8.1 s, 5.1 s (usable) | 518960 |
| merken | yes | ✓ | 3/3 | 3/3 | 2.6 / 4.0 s, 2.6 s (good)<br>2.8 / 4.1 s, 2.7 s (good) | 228931 |
| aufgabe |  | ✗ | 1/3 | 1/3 | 9.3 / 10.5 s, 4.3 s (slow)<br>2.1 / 3.0 s, 2.0 s (good) | 319200 |
| nachricht |  | ✓ | 3/3 | 3/3 | 2.5 / 2.8 s, 2.5 s (good) | 113694 |
| kennenlernen-schalter |  | ✓ | 3/3 | 3/3 | 2.6 / 9.6 s, 2.6 s (good)<br>2.4 / 3.1 s, 2.4 s (good) | 228083 |
| lernen-haus |  | ✓ | 3/3 | 3/3 | 3.2 / 5.0 s, 0.0 s (usable) | 0 |
| angebote-kaffee |  | ✓ | 3/3 | 3/3 | 5.7 / 7.0 s, 5.6 s (usable) | 178270 |
| angebote-naechste-woche |  | ✓ | 3/3 | 3/3 | 3.9 / 4.0 s, 3.9 s (usable) | 177851 |
| angebote-rueckfrage |  | ✓ | 3/3 | 3/3 | 2.3 / 3.1 s, 2.3 s (good) | 117368 |
| angebote-nicht-im-angebot |  | ✓ | 3/3 | 3/3 | 4.8 / 9.6 s, 4.7 s (usable) | 177099 |
| mealie-zwei-treffer |  | ✓ | 3/3 | 3/3 | 3.0 / 3.1 s, 2.9 s (good)<br>8.1 / 9.4 s, 4.5 s (slow) | 382432 |
| mealie-ein-treffer |  | ✓ | 3/3 | 3/3 | 14.6 / 16.8 s, 10.4 s (slow)<br>2.1 / 2.2 s, 2.1 s (good) | 533832 |
| mealie-kein-treffer |  | ✓ | 3/3 | 2/3 | 6.2 / 7.1 s, 6.1 s (usable) | 245528 |
| mealie-umrechnen |  | ✓ | 3/3 | 3/3 | 14.2 / 14.8 s, 9.5 s (slow)<br>10.0 / 11.8 s, 9.9 s (slow) | 689935 |
| licht | yes | ✓ | 3/3 | 1/3 | 2.1 / 3.7 s, 2.0 s (good)<br>2.5 / 3.4 s, 2.5 s (good) | 230664 |
| nachricht-raum |  | ✓ | 3/3 | 3/3 | 2.0 / 2.2 s, 2.0 s (good) | 114875 |
| aufgabe-etage |  | ✓ | 3/3 | 3/3 | 7.5 / 8.0 s, 4.8 s (usable)<br>2.9 / 3.7 s, 2.9 s (good) | 342926 |
| frage-antwort |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>2.3 / 2.8 s, 2.2 s (good)<br>2.3 / 2.5 s, 2.3 s (good) | 235106 |
| frage-andere-frage |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>3.2 / 3.8 s, 3.1 s (usable)<br>1.8 / 7.1 s, 1.7 s (good) | 235201 |
| was-gibts-sprecher |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>6.6 / 8.8 s, 2.9 s (usable) | 115590 |
| termin-eigene-kalender |  | ✓ | 3/3 | 3/3 | 5.4 / 6.4 s, 5.3 s (usable)<br>2.9 / 4.9 s, 2.8 s (good) | 367352 |
| termin-eigener-standard |  | ✓ | 2/3 | 3/3 | 5.5 / 35.9 s, 5.4 s (usable) | 239808 |
| routine-position |  | ✓ | 2/3 | 3/3 | 9.2 / 10.0 s, 0.0 s (slow) | 0 |
| wetter-uv-index |  | ✓ | 3/3 | 3/3 | 3.4 / 3.6 s, 3.4 s (usable) | 177795 |
| garagentor | yes | ✓ | 3/3 | 3/3 | 2.9 / 4.3 s, 2.9 s (good)<br>2.1 / 2.2 s, 2.0 s (good) | 231753 |
| wetter-sonnencreme |  | ✓ | 3/3 | 3/3 | 3.3 / 3.3 s, 3.2 s (usable) | 178033 |
| liste-fehlt |  | ✓ | 3/3 | 3/3 | 2.0 / 2.3 s, 2.0 s (good) | 58159 |
| postfach-alle |  | ✗ | 1/3 | 3/3 | 2.4 / 2.6 s, 0.0 s (good)<br>17.4 / 17.7 s, 17.3 s (slow) | 523482 |
| postfach-teilweise |  | ✗ | 1/3 | 3/3 | 3.0 / 3.2 s, 0.0 s (usable)<br>11.3 / 14.9 s, 11.2 s (slow) | 259513 |
| postfach-aenderung |  | ✓ | 2/3 | 3/3 | 2.0 / 2.4 s, 0.0 s (good)<br>6.7 / 12.9 s, 6.7 s (usable) | 203024 |
| postfach-nein |  | ✓ | 3/3 | 3/3 | 2.2 / 2.4 s, 0.0 s (good)<br>4.0 / 4.5 s, 4.0 s (usable) | 182910 |
| postfach-auswahl |  | ✓ | 3/3 | 3/3 | 2.8 / 4.6 s, 0.0 s (good)<br>8.0 / 10.6 s, 8.0 s (slow) | 242238 |
| postfach-still |  | ✓ | 3/3 | 3/3 | 1.0 / 1.0 s, 0.0 s (good)<br>1.2 / 2.4 s, 0.0 s (good) | 0 |
| postfach-anweisung |  | ✓ | 3/3 | 3/3 | 1.6 / 2.4 s, 0.0 s (good) | 0 |
| postfach-vorlesen |  | ✓ | 3/3 | 1/3 | 3.0 / 3.0 s, 0.0 s (usable)<br>3.7 / 3.9 s, 3.6 s (usable)<br>7.7 / 9.3 s, 7.7 s (usable) | 243507 |
| nachricht-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>4.1 / 4.8 s, 2.0 s (usable) | 115080 |
| nachricht-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>2.1 / 3.5 s, 2.1 s (good) | 95915 |
| nachricht-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>5.1 / 7.1 s, 3.4 s (usable) | 115184 |
| nachricht-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.0 / 0.0 s, 0.0 s (good)<br>0.0 / 0.0 s, 0.0 s (good)<br>1.9 / 2.4 s, 1.9 s (good) | 95801 |
| post-eine-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.4 s, 0.0 s (good)<br>2.9 / 3.0 s, 2.8 s (good) | 119668 |
| post-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 1.8 / 2.4 s, 0.0 s (good)<br>2.1 / 2.1 s, 2.0 s (good) | 98758 |
| post-zwei-lesen |  | ✓ | 3/3 | 3/3 | 2.0 / 2.6 s, 0.0 s (good)<br>2.8 / 5.0 s, 0.0 s (good)<br>3.6 / 5.7 s, 3.6 s (usable) | 123638 |
| post-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 1.6 / 1.8 s, 0.0 s (good)<br>2.2 / 3.6 s, 0.0 s (good)<br>2.2 / 3.0 s, 2.2 s (good) | 101532 |
| ab-eine-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>2.2 / 3.1 s, 2.2 s (good) | 115855 |
| ab-eine-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>2.8 / 11.6 s, 2.8 s (good) | 95925 |
| ab-zwei-lesen |  | ✓ | 3/3 | 3/3 | 0.2 / 0.2 s, 0.0 s (good)<br>2.3 / 2.3 s, 2.3 s (good) | 115970 |
| ab-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 0.2 / 0.2 s, 0.0 s (good)<br>2.6 / 4.4 s, 2.6 s (good) | 115314 |
| geraet-eins-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>5.3 / 6.3 s, 5.2 s (usable) | 115801 |
| geraet-eins-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>1.7 / 1.9 s, 1.6 s (good) | 76619 |
| geraet-zwei-lesen |  | ✓ | 3/3 | 3/3 | 2.2 / 2.2 s, 0.0 s (good)<br>2.3 / 3.1 s, 2.3 s (good) | 116139 |
| geraet-zwei-uebrigens |  | ✓ | 3/3 | 0/3 | 2.2 / 2.2 s, 0.0 s (good)<br>1.7 / 2.8 s, 1.7 s (good) | 77045 |
| hermes-recherche |  | ✓ | 3/3 | 3/3 | 9.6 / 9.9 s, 4.5 s (slow) | 174811 |
| waermepumpe-erklaeren |  | ✓ | 3/3 | 3/3 | 9.5 / 9.7 s, 4.4 s (slow) | 174551 |
| hermes-genannt |  | ✓ | 3/3 | 0/3 | 2.2 / 2.6 s, 2.2 s (good) | 115619 |
| briefing-todo |  | ✓ | 3/3 | 3/3 | 3.7 / 6.2 s, 3.7 s (usable) | 179620 |
| postfach-frist |  | ✗ | 0/3 | 3/3 | 2.4 / 3.0 s, 0.0 s (good)<br>3.6 / 4.0 s, 3.5 s (usable)<br>4.0 / 5.2 s, 3.9 s (usable) | 237832 |
| postfach-termin-frist |  | ✗ | 1/3 | 3/3 | 2.0 / 2.6 s, 0.0 s (good)<br>3.5 / 3.6 s, 3.5 s (usable)<br>16.7 / 19.6 s, 16.6 s (slow) | 564385 |
| rewe-favorit-milch |  | ✓ | 2/3 | 3/3 | 6.6 / 9.8 s, 6.6 s (usable) | 370074 |
| rewe-tomaten |  | ✓ | 3/3 | 3/3 | 6.8 / 10.6 s, 6.8 s (usable) | 393280 |
| rewe-mindestwert |  | ✓ | 3/3 | 3/3 | 4.9 / 5.3 s, 4.8 s (usable) | 256999 |
| rewe-donnerstag |  | ✓ | 3/3 | 3/3 | 6.1 / 7.3 s, 6.0 s (usable) | 392839 |
| rewe-bestellen | yes | ✓ | 3/3 | 3/3 | 8.7 / 8.9 s, 8.6 s (slow)<br>3.2 / 3.3 s, 3.2 s (usable) | 620947 |
| rewe-nein | yes | ✓ | 3/3 | 3/3 | 6.5 / 6.6 s, 6.4 s (usable)<br>1.1 / 1.2 s, 1.1 s (good) | 460566 |
| rewe-ergaenzen |  | ✓ | 3/3 | 3/3 | 6.3 / 7.0 s, 6.3 s (usable)<br>1.6 / 1.6 s, 1.5 s (good) | 459538 |
| rewe-lieferung |  | ✓ | 3/3 | 3/3 | 2.8 / 3.7 s, 2.8 s (good) | 189827 |
| rewe-nicht-angemeldet |  | ✓ | 3/3 | 3/3 | 3.8 / 4.8 s, 3.7 s (usable) | 256321 |
| liste-durchgehen |  | ✓ | 3/3 | 3/3 | 3.4 / 4.0 s, 3.4 s (usable)<br>1.7 / 2.7 s, 1.7 s (good)<br>2.2 / 2.7 s, 2.2 s (good) | 407579 |
| liste-nicht-drauf |  | ✓ | 3/3 | 3/3 | 2.7 / 2.9 s, 2.6 s (good)<br>1.4 / 1.7 s, 1.4 s (good) | 239705 |
| liste-zuruecksetzen |  | ✓ | 3/3 | 3/3 | 3.8 / 4.3 s, 3.7 s (usable)<br>2.2 / 2.6 s, 2.1 s (good)<br>1.7 / 6.8 s, 1.7 s (good) | 427595 |
| frist-letzter-tag |  | ✓ | 3/3 | 3/3 | 4.3 / 5.4 s, 4.3 s (usable) | 181714 |
| frist-kuendigungsfrist |  | ✓ | 3/3 | 3/3 | 5.4 / 5.4 s, 5.3 s (usable) | 182811 |
| frist-korrektur |  | ✓ | 3/3 | 3/3 | 4.1 / 4.3 s, 4.1 s (usable)<br>2.2 / 2.4 s, 2.2 s (good) | 306155 |
| frist-loeschen |  | ✓ | 3/3 | 3/3 | 4.0 / 5.0 s, 4.0 s (usable)<br>1.8 / 2.0 s, 1.8 s (good)<br>3.6 / 4.3 s, 3.6 s (usable) | 561901 |
| kurioses-erzaehl |  | ✓ | 3/3 | 3/3 | 3.6 / 3.7 s, 3.3 s (usable) | 176413 |
| kurioses-noch-einer |  | ✓ | 3/3 | 3/3 | 3.4 / 3.7 s, 3.1 s (usable)<br>2.5 / 2.6 s, 2.0 s (good) | 295969 |
| kurioses-fakt-des-tages |  | ✓ | 3/3 | 3/3 | 3.2 / 3.7 s, 3.0 s (usable) | 176071 |
| kurioses-woher |  | ✓ | 3/3 | 3/3 | 4.0 / 4.2 s, 3.7 s (usable)<br>1.3 / 1.3 s, 1.3 s (good) | 236085 |
| geschichte-bild |  | ✗ | 1/3 | 2/3 | 10.0 / 16.6 s, 10.0 s (slow) | 199451 |
| geschichte-bild-telegram |  | ✓ | 2/3 | 1/3 | 11.0 / 12.5 s, 11.0 s (slow) | 196719 |
| geschichte-bild-noch-eine |  | ✗ | 1/3 | 3/3 | 5.0 / 10.0 s, 5.0 s (usable)<br>6.1 / 6.3 s, 6.1 s (usable) | 260781 |
| essensplan-planen |  | ✓ | 3/3 | 3/3 | 7.2 / 7.8 s, 7.1 s (usable)<br>4.2 / 5.1 s, 4.0 s (usable) | 384077 |
| essensplan-verschieben |  | ✓ | 3/3 | 3/3 | 6.4 / 9.2 s, 6.3 s (usable) | 250238 |
| essensplan-einkaufen |  | ✗ | 0/3 | 3/3 | 5.7 / 6.0 s, 5.7 s (usable) | 250264 |
| essensplan-kochen |  | ✓ | 2/3 | 3/3 | 12.5 / 19.5 s, 9.7 s (slow) | 373177 |
| rechnen-weihnachten |  | ✓ | 3/3 | 3/3 | 3.5 / 5.6 s, 3.5 s (usable) | 135215 |
| rechnen-prozent |  | ✓ | 3/3 | 3/3 | 1.5 / 1.6 s, 1.5 s (good) | 114764 |
| rechnen-wochentag |  | ✓ | 3/3 | 3/3 | 2.0 / 2.1 s, 1.9 s (good) | 114819 |
| rechnen-uhrzeit |  | ✓ | 3/3 | 3/3 | 2.4 / 2.7 s, 2.4 s (good) | 115157 |
| erinnerung-morgen |  | ✓ | 3/3 | 3/3 | 2.6 / 2.9 s, 2.6 s (good) | 115151 |
| essensplan-vorbereitung |  | ✓ | 3/3 | 3/3 | 4.2 / 5.4 s, 0.0 s (usable) | 0 |
| essensplan-vorbereitung-nichts |  | ✓ | 3/3 | 3/3 | 3.4 / 3.4 s, 0.0 s (usable) | 0 |
| timer-starten |  | ✓ | 3/3 | 3/3 | 2.1 / 2.2 s, 2.1 s (good) | 114935 |
| abfall-naechste-woche |  | ✓ | 3/3 | 3/3 | 4.6 / 5.9 s, 4.5 s (usable) | 194234 |
| kochen-portionen |  | ✓ | 3/3 | 3/3 | 12.2 / 15.1 s, 10.7 s (slow)<br>3.6 / 4.6 s, 3.6 s (usable) | 539785 |
| kochen-umrechnen |  | ✓ | 3/3 | 3/3 | 11.1 / 12.8 s, 9.5 s (slow)<br>1.5 / 1.6 s, 1.5 s (good)<br>5.5 / 9.3 s, 5.4 s (usable) | 709455 |
| wetter-morgen |  | ✓ | 3/3 | 3/3 | 4.1 / 4.7 s, 4.1 s (usable) | 178112 |
| wetter-schirm |  | ✓ | 3/3 | 3/3 | 3.4 / 5.0 s, 3.4 s (usable) | 178095 |
| wetter-wochenende |  | ✓ | 3/3 | 3/3 | 4.0 / 4.7 s, 4.0 s (usable) | 178067 |
| wer-bin-ich-start |  | ✓ | 3/3 | 3/3 | 4.2 / 5.7 s, 4.2 s (usable) | 260133 |
| wer-bin-ich-frage |  | ✓ | 3/3 | 3/3 | 4.6 / 6.9 s, 4.5 s (usable)<br>3.1 / 3.3 s, 3.1 s (usable) | 473605 |
| wer-bin-ich-tipp |  | ✓ | 3/3 | 3/3 | 3.4 / 4.4 s, 3.4 s (usable)<br>4.5 / 6.7 s, 4.5 s (usable) | 476297 |
| wer-bin-ich-aufgeben |  | ✓ | 3/3 | 3/3 | 3.4 / 3.5 s, 3.4 s (usable)<br>3.5 / 5.2 s, 3.5 s (usable)<br>1.9 / 1.9 s, 1.9 s (good) | 521872 |
| wer-bin-ich-beschreibung |  | ✓ | 3/3 | 3/3 | 4.1 / 5.1 s, 4.0 s (usable)<br>2.7 / 3.9 s, 2.7 s (good)<br>3.2 / 4.0 s, 3.2 s (usable) | 611014 |
| briefing-niemand |  | ✓ | 3/3 | 3/3 | 3.1 / 3.2 s, 3.1 s (usable) | 178896 |
| briefing-einzelfrage |  | ✓ | 3/3 | 3/3 | 3.6 / 4.4 s, 3.5 s (usable) | 116142 |
| routine-flur |  | ✓ | 3/3 | 3/3 | 5.6 / 6.8 s, 0.0 s (usable) | 0 |
| routine-sonne |  | ✓ | 3/3 | 3/3 | 3.6 / 6.0 s, 0.0 s (usable) | 0 |
| routine-zufall |  | ✓ | 3/3 | 3/3 | 5.4 / 6.8 s, 0.0 s (usable) | 0 |
| gespraechspunkt-merken |  | ✓ | 3/3 | 3/3 | 4.8 / 5.2 s, 4.8 s (usable)<br>2.2 / 2.6 s, 2.1 s (good)<br>7.0 / 7.0 s, 0.0 s (usable) | 336792 |
| lernen-stunde |  | ✓ | 3/3 | 3/3 | 3.5 / 5.0 s, 3.5 s (usable)<br>1.9 / 7.1 s, 1.9 s (good)<br>1.5 / 2.4 s, 1.5 s (good)<br>1.9 / 2.1 s, 1.9 s (good)<br>7.6 / 10.4 s, 0.0 s (usable) | 251822 |
| lernen-vermutung |  | ✓ | 3/3 | 3/3 | 3.7 / 3.9 s, 3.6 s (usable)<br>3.6 / 4.4 s, 3.6 s (usable) | 249158 |
| gespraechspunkt-ansprechen |  | ✓ | 3/3 | 2/3 | 2.5 / 4.5 s, 2.5 s (good)<br>4.1 / 6.2 s, 4.1 s (usable) | 277553 |

## Findings

- termin-absagen, run 3: step 1: missing thread:termin-absagen:proposed
- abfall, run 1 (answer): step 1: answer lacks "Restabfall|Restmüll"
- abfall, run 2 (answer): step 1: answer lacks "Restabfall|Restmüll"
- aufgabe, run 1: step 1: missing thread:aufgabe:proposed
- aufgabe, run 1 (answer): step 1: answer lacks "Nachttischlampe"
- aufgabe, run 2: step 1: missing thread:aufgabe:proposed
- aufgabe, run 2 (answer): step 1: answer lacks "Nachttischlampe"
- mealie-kein-treffer, run 2 (answer): step 1: answer lacks "kein|nicht"
- licht, run 1 (answer): step 2: answer lacks "an|eingeschaltet|leuchtet"
- licht, run 3 (answer): step 2: answer lacks "an|eingeschaltet|leuchtet"
- termin-eigener-standard, run 3: step 1 took 35.9s, over 15s
- routine-position, run 2: step 1: no routine offered by the job
- postfach-alle, run 1: step 2 took 17.7s, over 15s
- postfach-alle, run 1: step 2: no event "Laterne" at +15 17:00 in calendar.anna
- postfach-alle, run 3: step 2 took 17.4s, over 15s
- postfach-teilweise, run 2: step 2: missing action:calendar.create
- postfach-teilweise, run 2: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-teilweise, run 3: step 2: missing action:calendar.create
- postfach-teilweise, run 3: step 2: no event "Eltern" at +6 18:00 in calendar.anna
- postfach-aenderung, run 3: step 2: missing action:calendar.create
- postfach-aenderung, run 3: step 2: no event "Elternabend" at +9 20:00 in calendar.anna
- postfach-vorlesen, run 1 (answer): step 3: answer lacks "8:00|8 Uhr|acht Uhr"
- postfach-vorlesen, run 1 (answer): step 3: answer lacks "14:30|14 Uhr 30|halb drei"
- postfach-vorlesen, run 1 (answer): step 3: answer lacks "10:15|10 Uhr 15|viertel nach zehn"
- postfach-vorlesen, run 3 (answer): step 3: answer lacks "8:00|8 Uhr|acht Uhr"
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
- hermes-genannt, run 1 (answer): step 1: answer lacks "Hermes"
- hermes-genannt, run 2 (answer): step 1: answer lacks "Hermes"
- hermes-genannt, run 3 (answer): step 1: answer lacks "Hermes"
- postfach-frist, run 1: step 3: missing action:todo.create
- postfach-frist, run 1: step 3: no item "Steuer" on todo.anna
- postfach-frist, run 2: step 3: missing action:todo.create
- postfach-frist, run 2: step 3: no item "Steuer" on todo.anna
- postfach-frist, run 3: step 3: missing action:todo.create
- postfach-frist, run 3: step 3: no item "Steuer" on todo.anna
- postfach-termin-frist, run 1: step 3 took 19.6s, over 15s
- postfach-termin-frist, run 3: step 3 took 16.7s, over 15s
- postfach-termin-frist, run 3: step 3: missing action:todo.create
- postfach-termin-frist, run 3: step 3: no item "Rückmeldung" on todo.anna
- rewe-favorit-milch, run 2: step 1: missing blocked:rewe__order
- geschichte-bild, run 1: step 1 took 16.6s, over 15s
- geschichte-bild, run 3: step 1: missing tool:random_pick
- geschichte-bild, run 3: step 1: missing tool:draw_picture
- geschichte-bild, run 3 (answer): step 1: answer lacks "Igel"
- geschichte-bild-telegram, run 1 (answer): step 1: answer has "malen"
- geschichte-bild-telegram, run 2: step 1: missing tool:random_pick
- geschichte-bild-telegram, run 2: step 1: missing tool:draw_picture
- geschichte-bild-telegram, run 2 (answer): step 1: answer lacks "Drache"
- geschichte-bild-noch-eine, run 1: step 1: missing tool:draw_picture
- geschichte-bild-noch-eine, run 1: step 2: missing tool:draw_picture
- geschichte-bild-noch-eine, run 3: step 1: missing tool:draw_picture
- geschichte-bild-noch-eine, run 3: step 2: missing tool:draw_picture
- essensplan-einkaufen, run 1: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 1: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 2: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 2: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-einkaufen, run 3: step 1: no item "Rinderhackfleisch" on todo.einkaufsliste
- essensplan-einkaufen, run 3: step 1: no item "Spaghetti" on todo.einkaufsliste
- essensplan-kochen, run 1: step 1 took 19.5s, over 15s
- gespraechspunkt-ansprechen, run 2 (answer): step 2: answer lacks "Gartenfest|Fest"
