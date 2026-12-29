---
name: termin-absagen
description: Einen Termin aus einem Kalender löschen („Sag meinen Termin morgen beim Arzt ab“, „Lösch den Elternabend“).
license: MIT
metadata:
  mira:
    label: Termin absagen
    category: Kalender und Alltag
    chapter: calendars
    target:
      timeout: 10m
      confirm: true
      fields:
        - name: event
          label: Termin
          description: Kennung des Termins aus calendar_events, z. B. t3
          check: calendar_event
        - name: all
          label: Ganze Serie
          description: Bei Serienterminen "yes", wenn der Nutzer ausdrücklich alle Termine der Serie absagen will; sonst leer
          enum: ["yes"]
          optional: true
      finish: calendar.delete
---
# Termin absagen

- Such den Termin zuerst mit calendar_events: Zeitraum und Suchwort aus dem, was der Nutzer sagt („morgen“, „Arzt“).
- Genau ein Treffer: trag seine Kennung als event ein. Mehrere: frag kurz, welcher. Keiner: sag es und frag nicht weiter.
- Vor dem Löschen fragt Mira nach („… absagen?“). Erst nach dem Ja mit thread_confirm abschließen.
- Bei einer Serie wird nur dieser eine Termin abgesagt, außer der Nutzer will ausdrücklich alle.
