---
name: routine-anbieten
description: "Wiederkehrende Abläufe im Haus erkennen und anbieten, sie zu übernehmen: nachts beurteilt Mira, was die Bewohner immer wieder von Hand oder per Sprache schalten. Den Vorgang eines Angebots legt Mira selbst an, nie mit thread_start."
license: MIT
metadata:
  mira:
    category: Haus und Geräte
    target:
      plan: true
      bound: house
      timeout: 168h
      done_after: 5m
    jobs:
      suchen:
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
erst als Aufgabe, die vorher fragt.

## Nachts: die Dossiers beurteilen

`routine_dossiers` gibt je Kandidat ein Dossier: eine Schaltung (entity, action), an
wie vielen Tagen sie kam, ihre Szenen und was der Code gezählt hat:
- `time_of_day`: Median der Uhrzeit und die Streuung in Minuten.
- `after_sunset`, `after_sunrise`: Abstand zur Sonne, Median und Streuung.
- `always`: was in jeder Szene galt („workday“, „stefan home“, „sun below horizon“).
- `before`: was in den 15 Minuten davor kam, in wie vielen Szenen (`in_scenes`) und in
  wie vielen Kontrollfenstern ohne die Schaltung (`in_controls`, von `controls`).
- `weekdays`: die Szenen je Wochentag, Sonntag zuerst.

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

`wording` ist ein kurzer Satz für das Angebot, wie man ihn sagt, ohne Entitäts-ids:
„Du machst fast jeden Abend um halb elf das Wohnzimmerlicht aus.“ `question` ist die
Frage zu ihrem Zeitpunkt: „Soll ich das Wohnzimmerlicht ausmachen?“

Lehnt `routine_found` den Entwurf ab, sagt es den Grund und was das Dossier hat:
korrigiere ihn danach oder lass die Routine weg. Erfinde nichts, was nicht im Dossier
steht.
