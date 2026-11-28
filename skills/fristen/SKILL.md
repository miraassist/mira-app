---
name: fristen
description: Eine Frist einrichten und daran erinnern, vor allem eine Kündigungsfrist („Mein Handyvertrag läuft bis 15. Juni, drei Monate Kündigungsfrist, erinner mich zwei Wochen vorher“, „Ich muss das Fitnessstudio bis 31. März kündigen“). Mira rechnet den letzten Tag aus, setzt ihn als To-do auf die Liste, erinnert vorher von selbst und fragt nach, ob es erledigt ist. Auch „Welche Fristen habe ich?“ und „Lösch die Frist …“.
license: MIT
metadata:
  mira:
    category: Kalender und Alltag
    chapter: "## Kalender und Listen"
    takes: deadline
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
  - Entweder end (das Ende, als YYYY-MM-DD; nur ein Monat genannt, „Ende Juni“: YYYY-MM) mit notice (die Kündigungsfrist, „3 Monate“, „2 Wochen“; ohne Kündigungsfrist leer) und month_end, wenn sie „zum Monatsende“ gilt;
  - oder last_day, wenn der letzte Tag selbst genannt ist („bis 31. März kündigen“).
  - lead: wie lange vorher erinnert werden soll („2 Wochen“); nichts gesagt: leer lassen, nicht nachfragen.
  - list: genannt, sonst die Standard-Liste aus dem Gedächtnis, sonst leer.
- Fehlt, was zu tun ist, oder sowohl das Ende als auch der letzte Tag, frag kurz danach. Ein Jahr, das nicht genannt ist, ist das nächste, in dem der Tag noch kommt.
- Nicht nachfragen, ob es passt: einrichten und sagen, was die Antwort sagt, mit den Daten genau so (letzter Tag, Liste, Erinnerungstage).
- Sagt die Antwort, dass die Frist schon vorbei ist, sag das mit dem Datum; es ist nichts eingerichtet.
- Korrigiert die Person („Nein, der Vertrag läuft bis Juli“), ruf frist_anlegen mit demselben what noch einmal auf: die alte Frist wird ersetzt.

## Wenn Mira erinnert

Die Erinnerung fragt, ob es erledigt ist. Der Vorgang hat einen Plan mit einem Kästchen „erledigt“.

- **Ja** („Ja, hab ich“, „Ist erledigt“): thread_plan mit action check und step 1. Sag kurz, dass du es auf der Liste abhakst.
- **Nein** („Noch nicht“, „Mach ich morgen“): nichts tun. Sag, wann du wieder erinnerst, wie es in der Erinnerung steht; war es die letzte, sag, dass heute der letzte Tag ist und das To-do auf der Liste bleibt.
- **Nicht mehr nötig** („Lösch die Frist“, „Hat sich erledigt, ich behalte den Vertrag“): thread_cancel; das To-do kommt dann von der Liste.
- Schreib den Plan nie neu (kein thread_plan write).

## Vor der Erinnerung

Eine Frist ruht bis zur ersten Erinnerung und steht nicht im Gespräch. „Welche Fristen habe ich?“ oder „Ich habe den Handyvertrag schon gekündigt“: ruf fristen auf. Für eine bestimmte Frist nimm ihre id mit thread_take, dann wie oben (Ja: thread_plan check 1; löschen: thread_cancel). Nenn keine ids.

## Ansage

Eine Nachricht der Art `deadline` ist Miras Erinnerung an eine Frist, die die Person selbst eingerichtet hat. Sag, was bis wann zu tun ist (Wochentag und Datum wie im Text, und wie viele Tage noch bleiben, oder dass heute der letzte Tag ist), und frag, ob es erledigt ist, bei einer Kündigung: „Hast du schon gekündigt?“. Kurz, ohne die nächste Erinnerung zu nennen.
