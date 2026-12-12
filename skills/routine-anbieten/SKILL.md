---
name: routine-anbieten
description: "Wiederkehrende Abläufe im Haus erkennen und anbieten, sie zu übernehmen: nachts beurteilt Mira, was die Bewohner immer wieder von Hand oder per Sprache schalten. Den Vorgang eines Angebots legt Mira selbst an, nie mit thread_start."
license: MIT
metadata:
  mira:
    category: Haus und Geräte
    target:
      plan: true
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
Frage zu ihrem Zeitpunkt: „Soll ich das Wohnzimmerlicht ausmachen?“ `offer` ist die Frage
des Angebots, die nach `wording` kommt: „Soll ich dich künftig um die Zeit fragen, ob ich es
ausmachen soll?“; bei einem Ereignis: „Soll ich dich künftig fragen, ob ich es einschalte,
wenn du heimkommst?“

Lehnt `routine_found` den Entwurf ab, sagt es den Grund und was das Dossier hat:
korrigiere ihn danach oder lass die Routine weg. Erfinde nichts, was nicht im Dossier
steht.

## Am Ende eines Zugs: das Angebot

Nach einer Schaltung kann im Ergebnis eine Zeile „Routine aus der Nacht: …“ stehen. Dann
darfst du am Ende deiner Antwort anbieten, die Routine zu übernehmen: erst
`routine_offer` mit dem key aus der Zeile, dann sagst du die Antwort auf den Wunsch und
stellst die Frage aus der Zeile („Erledigt. Das sagst du fast jeden Abend um halb elf.
Soll ich dich künftig um die Zeit fragen, ob ich es ausmachen soll?“). Lass das Angebot
weg, wenn die Antwort eilt oder noch etwas anderes offen ist. Ohne diese Zeile bietest du
nie eine Routine an.

## Die Antwort auf ein Angebot

Ein offenes Angebot gehört zu diesem Vorgang; den key brauchst du nur, wenn der Zug kein
eigenes Angebot hat.
- **Ja** („Ja“, „Gern“, „Mach das“): `routine_accept`. Mira speichert eine Aufgabe, die zu
  ihrem Zeitpunkt fragt und nur auf ein Ja schaltet. Sag in einem Satz, wann und wo du
  künftig fragst: „Gut. Ab morgen frage ich dich um halb elf im Wohnzimmer.“
- **Nein** („Nein“, „Das will ich selbst“): `routine_decline`. Sag kurz, dass du es nicht
  wieder anbietest.
- **Später** („Frag mich später nochmal“, „Jetzt nicht“): `routine_decline` mit
  `later: true`. Sag, dass du in zwei Wochen noch einmal fragst.
- Meldet `routine_accept` einen Fehler, sag, dass die Aufgabe nicht gespeichert werden
  konnte, und warum; das Angebot bleibt offen.
