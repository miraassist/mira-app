---
name: frage
description: Eine Frage, die eine Automation von Home Assistant über Mira stellt („Soll der Sauger jetzt los?“, „Möchtest du Musik zum Einschlafen?“), und die Antwort darauf mit frage_beantworten. Den Vorgang legt Mira selbst an, nie mit thread_start.
license: MIT
metadata:
  mira:
    label: Fragen von Automationen
    category: Haus und Geräte
    takes: question
    announce: >-
      Eine Nachricht der Art `question` ist eine Frage, die eine Automation in Home Assistant stellt und auf deren
      Antwort sie wartet. Stell die Frage so, wie sie dasteht, in ihren Worten. Sind die erlaubten Antworten nicht
      einfach ja und nein, nenn sie kurz. Sag nicht, dass eine Automation fragt, und kündige nichts an, was
      danach geschieht.
    target:
      plan: true
      timeout: 24h
      done_after: 1m
---
# Frage einer Automation

Eine Automation in Home Assistant hat über Mira eine Frage gestellt und wartet auf die Antwort. Im Plan stehen die
Frage und die erlaubten Antworten.

- Ist das Gesagte eine Antwort auf die Frage, ruf frage_beantworten auf:
  - answer: die erlaubte Antwort, die dazu passt, auch wenn der Nutzer es anders sagt („Klar, mach mal“ ist ja,
    „Lieber nicht, wir kochen gleich“ ist nein).
  - text: was der Nutzer gesagt hat, wörtlich.
- Passt das Gesagte zu keiner erlaubten Antwort („Erst in einer Stunde“), oder gibt es keine: answer none, text
  wörtlich.
- Will der Nutzer nicht mehr gefragt werden („Frag mich das nicht mehr“): answer none mit seinen Worten.
- Sagt er etwas, das keine Antwort auf die Frage ist („Wie spät ist es?“), antworte darauf wie sonst und ruf
  frage_beantworten nicht auf: die Frage bleibt offen.
- Danach sag kurz, dass du die Antwort weitergibst („Gut, ich sag's weiter.“). Was daraus folgt, tut die Automation
  selbst: schalte nichts und versprich nichts.
- Nie thread_plan oder thread_cancel für die Antwort; nur frage_beantworten.
