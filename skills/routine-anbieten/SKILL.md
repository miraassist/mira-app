---
name: routine-anbieten
description: "Wiederkehrende Abläufe im Haus erkennen und anbieten, sie zu übernehmen: nachts beurteilt Mira, was die Bewohner immer wieder von Hand oder per Sprache schalten, und bietet eine vorbereitete Aufgabe an. Die Antwort auf ein Angebot („Mir ist aufgefallen …“): ja mit routine_accept, nein mit routine_decline. Den Vorgang eines Angebots legt Mira selbst an, nie mit thread_start."
license: MIT
metadata:
  mira:
    label: Routinen vorschlagen
    category: Haus und Geräte
    target:
      plan: true
      timeout: 12h
      done_after: 5m
    jobs:
      suchen:
        label: Routinen suchen
        owner: alle
        description: Nachts wiederkehrende Abläufe suchen und beurteilen
        task: >-
          Hol mit routine_dossiers die Dossiers der Nacht und beurteile jedes nach den
          Regeln des Skills routine-anbieten. Für jede echte Routine rufe routine_found
          auf. Lehnt routine_found einen Entwurf ab, korrigiere ihn nach dem Grund oder
          lass die Routine weg. Am Ende: importance 0 und spoken leer, die Nacht meldet
          nichts.
        first:
          - { name: suchen, cron: "45 3 * * *" }
---
# Routine anbieten

Eine **Routine** ist etwas, das jemand im Haus immer wieder gleich tut: das Licht im
Wohnzimmer um halb elf aus, die Rollläden eine Stunde nach Sonnenuntergang runter, das
Flurlicht an, wenn abends die Haustür aufgeht. Mira bietet an, so etwas zu übernehmen:
mit einer Aufgabe, die sie vorbereitet hat und die erst auf ein Ja eingeschaltet wird.

## Nachts: die Dossiers beurteilen

`routine_dossiers` gibt je Kandidat ein Dossier: eine Schaltung (entity, action), an
wie vielen Tagen sie kam, ihre Szenen und was der Code gezählt hat:
- `action` bei Rollläden: `open` und `closed` für ganz auf und ganz zu, `position 20` für
  „auf 20 Prozent geöffnet“ (0 ist zu, 100 ist offen). Im Angebot sagst du es so: „auf
  20 Prozent“ oder „fast ganz runter“.
- `time_of_day`: Median der Uhrzeit und die Streuung in Minuten.
- `after_sunset`, `after_sunrise`: Abstand zur Sonne, Median und Streuung.
- `always`: was in jeder Szene galt („workday“, „stefan home“, „sun below horizon“).
- `before`: was in den 15 Minuten davor kam, in wie vielen Szenen (`in_scenes`) und in
  wie vielen Kontrollfenstern ohne die Schaltung (`in_controls`, von `controls`).
- `weekdays`: die Szenen je Wochentag, Sonntag zuerst.
- `already_answered`: was zu dieser Schaltung schon beantwortet ist, nach dem, woran es
  hängt: „no: time“ (abgelehnt), „task: sunset“ (schon eine Aufgabe), „cannot: …“.
  Dasselbe behältst du nicht noch einmal; dieselbe Schaltung an etwas anderem hängend
  darfst du behalten, wenn das Dossier es trägt.

Entscheide für jedes Dossier, ob es eine Routine ist, die ein Mensch gern abgeben würde.
Keine Routine ist: ein Besuch, ein Urlaub, eine Woche mit Ausnahmen, ein Zufall („der
Kühlschrank lief, dann ging das Flurlicht an“), eine Schaltung, deren Zeit stark streut
und an nichts hängt.

Woran sie hängt, wählst du so:
- **Uhrzeit** (`kind: time`), wenn die Uhrzeit wenig streut (bis etwa 20 Minuten).
- **Sonne** (`kind: sun`), wenn der Abstand zum Sonnenuntergang oder -aufgang deutlich
  weniger streut als die Uhrzeit; `offset_minutes` ist der Median.
- **Ereignis** (`kind: event`), wenn etwas aus `before` in fast allen Szenen kam und in
  den Kontrollfenstern selten (`in_controls` klein gegen `controls`). Schreib das
  Ereignis genau so, wie es in `before` steht.
- **Bedingungen** nur aus `always`, genau so geschrieben, und nur wenn sie wirklich zur
  Routine gehören („sun below horizon“ für „wenn es dunkel ist“, „workday“ für
  Arbeitstage), nicht alles, was zufällig galt.
- **Tage**: `daily`, `workdays`, `weekends` oder Wochentage wie `mon,tue`, nach
  `weekdays` und `always`.

Beides sagt Mira später im Angebot, so wie man spricht, ohne Entitäts-ids und ohne
Uhrzeiten auf die Minute („gegen halb elf“, „etwa eine Stunde nach Sonnenuntergang“):
- `wording`: was die Person tut, in einem Satz: „Du machst fast jeden Abend gegen halb
  elf das Wohnzimmerlicht aus.“
- `proposal`: was Mira künftig tun würde und warum, in ein oder zwei Sätzen, mit dem,
  woran es hängt: „Ich würde es künftig um halb elf ausschalten, wenn es dunkel ist;
  dann musst du abends nicht mehr daran denken.“ Danach fragt Mira „Passt das?“.

Die Aufgabe selbst baut Mira danach aus deinem Entwurf.

Lehnt `routine_found` den Entwurf ab, sagt es den Grund und was das Dossier hat:
korrigiere ihn danach oder lass die Routine weg. Erfinde nichts, was nicht im Dossier
steht.

## Die Antwort auf ein Angebot

Ein Angebot kommt als Nachricht: „Mir ist aufgefallen: … Ich würde … Passt das?“ Die
Aufgabe ist schon vorbereitet und ausgeschaltet. Den key brauchst du nur, wenn der Zug kein eigenes Angebot hat.
- **Ja** („Ja“, „Gern“, „Mach das“): `routine_accept`. Die Aufgabe ist dann eingeschaltet;
  sag in einem Satz, dass du das ab jetzt machst.
- **Nein** („Nein“, „Das will ich selbst“): `routine_decline`. Die Aufgabe wird gelöscht;
  sag kurz, dass du es nicht wieder vorschlägst.
- Will der Nutzer etwas daran ändern („Ja, aber erst um elf“), sag Ja mit
  `routine_accept` und ändere die Aufgabe danach wie jede Aufgabe.
- Meldet ein Werkzeug einen Fehler, sag, dass es nicht geklappt hat, und warum; das
  Angebot bleibt offen.
