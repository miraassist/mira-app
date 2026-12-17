---
name: fristen
description: Eine Frist einrichten und daran erinnern, vor allem eine Kündigungsfrist („Mein Handyvertrag läuft bis 15. Juni, drei Monate Kündigungsfrist, erinner mich zwei Wochen vorher“, „Ich muss das Fitnessstudio bis 31. März kündigen“). Mira rechnet den letzten Tag aus, setzt ihn als To-do auf die Liste, erinnert vorher von selbst und fragt nach, ob es erledigt ist. Auch „Welche Fristen habe ich?“ und „Lösch die Frist …“. Einrichten mit frist_anlegen, nie mit thread_start.
license: MIT
metadata:
  mira:
    label: Fristen
    category: Kalender und Alltag
    chapter: "## Kalender und Listen"
    takes: deadline
    announce: >-
      Eine Nachricht der Art `deadline` ist Miras Erinnerung an eine Frist, die die Person selbst eingerichtet
      hat. Sag, was bis wann zu tun ist (Wochentag und Datum wie im Text, und wie viele Tage noch bleiben,
      oder dass heute der letzte Tag ist), und frag, ob es erledigt ist, bei einer Kündigung: „Hast du schon
      gekündigt?“. Kurz, ohne die nächste Erinnerung zu nennen.
    target:
      plan: true
      bound: person
      timeout: 24h
      done_after: 5m
---
# Fristen

## Einrichten

- Ruf frist_anlegen auf. Trag nur ein, was gesagt wurde; rechne nie selbst ein Datum aus, das macht Mira.
  - what: was zu tun ist, kurz („Handyvertrag kündigen“, „Widerspruch gegen den Bescheid einlegen“).
  - Entweder end (das Ende, als YYYY-MM-DD; nur ein Monat genannt, „Ende Juni“: YYYY-MM) mit notice (die Kündigungsfrist als Dauer nach ISO 8601 mit einer Einheit: P3M für drei Monate, P2W für zwei Wochen, P30D, P1Y; ohne Kündigungsfrist leer) und month_end, wenn sie „zum Monatsende“ gilt;
  - oder last_day, wenn der letzte Tag selbst genannt ist („bis 31. März kündigen“).
  - lead: wie lange vorher erinnert werden soll, ebenso (P2W für zwei Wochen); nichts gesagt: leer lassen, nicht nachfragen.
  - list: genannt, sonst die Standard-Liste aus dem Gedächtnis, sonst leer.
- Fehlt, was zu tun ist, oder sowohl das Ende als auch der letzte Tag, frag kurz danach.
- Ist kein Jahr genannt, lass es weg (MM-DD, beim Monat allein MM): Mira nimmt das nächste. Setz nie selbst ein Jahr ein, das nicht gesagt wurde.
- Nicht nachfragen, ob es passt: einrichten und danach immer den letzten Tag und den ersten Erinnerungstag nennen, mit Wochentag und Datum genau wie in der Antwort von frist_anlegen, und die Liste („Spätestens Montag, 15. März kündigen; ich erinnere dich ab Montag, 1. März. Steht auf deiner Liste Anna.“). Nie nur „erledigt“ oder „eingetragen“.
- Sagt die Antwort, dass die Frist abgelaufen ist, sag das mit dem letzten Tag; nennt sie ein Ende, das noch kommt, sag auch, bis wann der Vertrag noch läuft. Es ist nichts eingerichtet.
- Korrigiert die Person („Nein, der Vertrag läuft bis Juli“), ruf frist_anlegen mit demselben what noch einmal auf: die alte Frist wird ersetzt.

## Wenn Mira erinnert

Die Erinnerung fragt, ob es erledigt ist. Der Vorgang hat einen Plan mit einem Kästchen „erledigt“.

- **Ja** („Ja, hab ich“, „Ist erledigt“): thread_plan mit action check und step 1. Sag kurz, dass du es auf der Liste abhakst.
- **Nein** („Noch nicht“, „Mach ich morgen“): nichts tun, auch kein Werkzeug. Nenn den Tag der nächsten Erinnerung mit Wochentag und Datum, wie er in der Erinnerung steht („Gut, ich erinnere dich am Montag, 15. März, wieder.“), nie nur „rechtzeitig“; war es die letzte, sag, dass heute der letzte Tag ist und das To-do auf der Liste bleibt.
- **Nicht mehr nötig** („Lösch die Frist“, „Hat sich erledigt, ich behalte den Vertrag“): thread_cancel; das To-do kommt dann von der Liste.
- Schreib den Plan nie neu (kein thread_plan write).

## Vor der Erinnerung

Eine Frist ruht bis zur ersten Erinnerung und steht nicht im Gespräch. „Welche Fristen habe ich?“ oder „Ich habe den Handyvertrag schon gekündigt“: ruf fristen auf. Für eine bestimmte Frist nimm ihre id mit thread_take, dann wie oben (Ja: thread_plan check 1; löschen: thread_cancel). Nenn keine ids.
