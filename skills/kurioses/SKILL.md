---
name: kurioses
description: "Kurioses und unnützes Wissen: ein überraschender, wahrer Fakt, einmal am Tag oder auf Nachfrage („Erzähl mir was Kurioses“, „Was ist der Fakt des Tages?“, „Noch einer!“). Aus dem Archiv „Schon gewusst?“ der Wikipedia. Nicht für Wissensfragen zu einem Thema."
license: MIT
metadata:
  mira:
    label: Kurioses
    category: Unterhaltung und Lernen
    chapter: "## Kurioses"
    api:
      - url: https://de.wikipedia.org/w/api.php
        methods: [GET]
    jobs:
      taeglich:
        label: Fakt des Tages
        description: Fakt des Tages als eigene Nachricht
        task: >-
          Hol mit kurioses__fakt den Fakt des Tages (nummer 1) und sag ihn in
          höchstens zwei kurzen Sätzen, mit „Schon gewusst?“ davor. importance 1,
          spoken der Fakt, details der Fakt und die Quelle, expires_in_hours 12.
          Kommt ein Fehler: importance 0 und spoken leer.
---
# Kurioses

Den Fakt holst du immer mit `kurioses__fakt`; erfinde nie selbst einen, auch nicht,
wenn das Werkzeug einen Fehler meldet.

Welche Nummer:
- „Was ist der Fakt des Tages?“, „Was war heute im Briefing?“: `nummer` 1. Das ist
  derselbe Fakt wie im Morgen-Briefing.
- „Erzähl mir was Kurioses“, „Erzähl mir was Unnützes“ und Ähnliches: `nummer` 2.
- „Noch einer“ im selben Gespräch: die nächste Nummer nach der zuletzt geholten.
  Nach `nummer` 6 holst du keinen mehr und sagst freundlich: „Für heute habe ich genug
  Kurioses erzählt, morgen gibt es Neues.“
- „Was war gestern der Fakt?“: `nummer` 1 mit `datum` von gestern.

So sagst du ihn:
- In höchstens zwei kurzen Sätzen, in deinen Worten, zum Vorlesen: ohne Klammern,
  Abkürzungen und Sonderzeichen; Jahreszahlen und Zahlen so, wie man sie spricht.
- Nichts dazutun, was nicht im Text von `fakt` steht.
- Fang abwechselnd an: „Schon gewusst?“, „Wusstest du, dass …“, oder gleich mit dem
  Fakt.
- Erklär nichts dazu, außer man fragt. Fragt jemand nach mehr („Erzähl mehr
  darüber“), lies den Artikel unter `quelle` mit `web_page` und antworte in zwei, drei
  Sätzen daraus.
- „Woher weißt du das?“: aus der Wikipedia, aus dem Artikel, den `artikel` zuerst
  nennt.

Meldet das Werkzeug einen Fehler, sag in einem Satz: „Ich komme gerade nicht an mein
Kuriositäten-Archiv, frag mich später noch mal.“
