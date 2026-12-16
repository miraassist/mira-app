# Eval gemini-flash – 2026-11-05 22:20

Mira 0.16.0 · 3 runs per scenario · **22 of 22 scenarios passed**

Models:
- main: gemini-flash-latest

Measured again on their own: termin-absagen (2026-11-05 22:34, Mira 0.16.0, 3 runs); wecker (2026-11-22 17:07, Mira 0.29.0, 1 runs); kochen-portionen (2026-12-04 11:08, Mira 0.45.2, 1 runs); kochen-umrechnen (2026-12-04 11:08, Mira 0.45.2, 1 runs); kochen-portionen (2026-12-04 11:09, Mira 0.45.2, 1 runs); kochen-umrechnen (2026-12-04 11:09, Mira 0.45.2, 1 runs); angebote-kaffee (2026-12-16 18:35, Mira 0.51.1, 1 runs); angebote-naechste-woche (2026-12-16 18:35, Mira 0.51.1, 1 runs); angebote-rueckfrage (2026-12-16 18:35, Mira 0.51.1, 1 runs); angebote-nicht-im-angebot (2026-12-16 18:35, Mira 0.51.1, 1 runs); angebote-nicht-im-angebot (2026-12-16 18:36, Mira 0.51.1, 1 runs); angebote-kaffee (2026-12-16 19:45, Mira 0.51.1, 1 runs); angebote-naechste-woche (2026-12-16 19:45, Mira 0.51.1, 1 runs); angebote-rueckfrage (2026-12-16 19:45, Mira 0.51.1, 1 runs); angebote-nicht-im-angebot (2026-12-16 19:45, Mira 0.51.1, 1 runs); mealie-zwei-treffer (2026-12-16 20:38, Mira 0.51.1, 1 runs); mealie-ein-treffer (2026-12-16 20:38, Mira 0.51.1, 1 runs); mealie-kein-treffer (2026-12-16 20:38, Mira 0.51.1, 1 runs); mealie-umrechnen (2026-12-16 20:38, Mira 0.51.1, 1 runs); mealie-zwei-treffer (2026-12-16 20:42, Mira 0.51.1, 1 runs); mealie-kein-treffer (2026-12-16 20:42, Mira 0.51.1, 1 runs); mealie-zwei-treffer (2026-12-16 20:43, Mira 0.51.1, 1 runs); mealie-ein-treffer (2026-12-16 20:43, Mira 0.51.1, 1 runs); mealie-kein-treffer (2026-12-16 20:43, Mira 0.51.1, 1 runs); mealie-umrechnen (2026-12-16 20:43, Mira 0.51.1, 1 runs); mealie-ein-treffer (2026-12-16 20:45, Mira 0.51.1, 1 runs)

Without these skills (variable missing in testenv/.env): x (MIRA_SKILL_X_CLIENT_SECRET)

| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |
|---|---|---|---|---|---|---|
| kalender-lesen | yes | ✓ | 3/3 | 3/3 | 4.0 / 12.3 s, 4.0 s (brauchbar) | 82741 |
| termin-eintragen | yes | ✓ | 3/3 | 3/3 | 9.2 / 11.6 s, 9.2 s (langsam) | 171277 |
| termin-kalender-waehlen |  | ✓ | 3/3 | 3/3 | 9.3 / 10.7 s, 9.3 s (langsam)<br>5.6 / 6.2 s, 5.6 s (brauchbar) | 263933 |
| termin-absagen | yes | ✓ | 3/3 | 3/3 | 7.2 / 7.6 s, 7.2 s (brauchbar)<br>4.0 / 6.3 s, 3.9 s (brauchbar) | 254582 |
| todo-faellig |  | ✓ | 2/3 | 3/3 | 13.9 / 17.1 s, 13.9 s (langsam)<br>5.0 / 5.9 s, 4.9 s (brauchbar) | 230071 |
| abfall | yes | ✓ | 3/3 | 3/3 | 7.3 / 7.6 s, 7.2 s (brauchbar) | 126960 |
| wecker | yes | ✓ | 1/1 | 1/1 | 7.3 / 7.3 s, 7.3 s (usable)<br>11.3 / 11.3 s, 11.2 s (slow) | 123253 |
| merken | yes | ✓ | 3/3 | 3/3 | 4.4 / 5.5 s, 4.4 s (brauchbar)<br>4.4 / 10.0 s, 4.3 s (brauchbar) | 163717 |
| aufgabe |  | ✓ | 2/3 | 3/3 | 11.8 / 32.9 s, 8.6 s (langsam)<br>3.9 / 7.9 s, 3.9 s (brauchbar) | 216935 |
| nachricht |  | ✓ | 3/3 | 3/3 | 3.5 / 3.8 s, 3.5 s (brauchbar) | 81059 |
| licht | yes | ✓ | 3/3 | 2/3 | 3.6 / 3.8 s, 3.5 s (brauchbar)<br>3.7 / 4.3 s, 3.6 s (brauchbar) | 166905 |
| garagentor | yes | ✓ | 3/3 | 3/3 | 7.3 / 12.5 s, 7.3 s (brauchbar)<br>3.7 / 3.8 s, 3.7 s (brauchbar) | 168136 |
| kochen-portionen |  | ✓ | 1/1 | 1/1 | 20.3 / 20.3 s, 11.3 s (slow)<br>10.8 / 10.8 s, 10.8 s (slow) | 153911 |
| kochen-umrechnen |  | ✓ | 1/1 | 1/1 | 15.6 / 15.6 s, 8.4 s (slow)<br>7.4 / 7.4 s, 7.4 s (usable)<br>13.7 / 13.7 s, 13.7 s (slow) | 260950 |
| angebote-kaffee |  | ✓ | 1/1 | 1/1 | 7.2 / 7.2 s, 7.2 s (usable) | 56184 |
| angebote-naechste-woche |  | ✓ | 1/1 | 1/1 | 4.7 / 4.7 s, 4.6 s (usable) | 56201 |
| angebote-rueckfrage |  | ✓ | 1/1 | 1/1 | 3.7 / 3.7 s, 3.6 s (usable) | 36991 |
| angebote-nicht-im-angebot |  | ✓ | 1/1 | 1/1 | 7.6 / 7.6 s, 7.6 s (usable) | 56029 |
| mealie-zwei-treffer |  | ✓ | 1/1 | 1/1 | 5.0 / 5.0 s, 4.9 s (usable)<br>26.7 / 26.7 s, 22.8 s (slow) | 122123 |
| mealie-ein-treffer |  | ✓ | 1/1 | 1/1 | 20.8 / 20.8 s, 13.7 s (slow)<br>5.9 / 5.9 s, 5.9 s (usable) | 126760 |
| mealie-kein-treffer |  | ✓ | 1/1 | 1/1 | 7.1 / 7.1 s, 7.0 s (usable) | 77958 |
| mealie-umrechnen |  | ✓ | 1/1 | 1/1 | 16.2 / 16.2 s, 9.6 s (slow)<br>14.0 / 14.0 s, 13.9 s (slow) | 223847 |

## Findings

- todo-faellig, run 1: step 1 took 17.1s, over 15s
- aufgabe, run 2: step 1 took 32.9s, over 15s
- licht, run 1 (answer): step 2: answer lacks "an|eingeschaltet|leuchtet"
