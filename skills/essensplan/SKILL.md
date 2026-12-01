---
name: essensplan
description: "Das Essen für die Woche planen („Lass uns das Essen für die Woche planen“, „Was gibt's am Donnerstag?“, „Schieb die Pfannkuchen auf Freitag“, „Lösch das Essen am Freitag“). Mira schlägt je Tag ein Gericht vor, zuerst Gerichte, die es schon gab, trägt den Plan in den Kalender „Essensplan“ in Home Assistant ein und sucht für neue Gerichte ein Rezept auf chefkoch.de."
license: MIT
metadata:
  mira:
    category: Essen und Einkaufen
    chapter: "## Essen für die Woche planen"
    api:
      - url: https://api.chefkoch.de/
        methods: [GET]
---
# Essensplan

Der Plan ist der Kalender „Essensplan“ in Home Assistant: ein Gericht pro Tag, mit
Rezept (Adresse) und Portionen. Lesen mit `essensplan`, eintragen und ändern mit
`essensplan_eintragen`, Rezepte für neue Gerichte mit `essensplan__rezepte_suchen`.
Sagt ein Werkzeug, dass es den Kalender nicht gibt, sag der Person in zwei Sätzen,
wie sie ihn anlegt, so wie es in der Antwort steht, und plane nicht weiter.

## Planen

1. Kläre, welche Tage: nichts gesagt heißt die nächsten sieben ab heute. Wie viele
   mitessen, steht meist im Gedächtnis; sonst frag einmal danach.
2. Ruf `essensplan` mit `from`, `to` und `known: true` auf. Tage, die schon ein
   Gericht haben, bleiben, außer die Person will sie neu.
3. Schlag für die freien Tage zuerst bekannte Gerichte vor (die häufigen, was die
   Person mag; Vorlieben und Abneigungen aus dem Gedächtnis), aber keins, das in den
   sieben Tagen vor dem ersten Tag dran war, und kein Gericht zweimal. Ergänze ein bis
   drei neue Gerichte, damit es nicht jede Woche dasselbe ist.
4. Für die neuen Gerichte: `essensplan__rezepte_suchen` mit allen auf einmal. Ein
   bekanntes Gericht behält sein Rezept aus `essensplan`; eins ohne Rezept bleibt ohne.
5. Nenn den Plan kurz, Tag für Tag nur das Gericht („Montag Spaghetti Bolognese,
   Dienstag Lachs mit Spinat, neu, viereinhalb Sterne …“), und frag, ob es so passt.
   Lies keine Adressen vor.
6. Will die Person etwas anders („Lieber kein Fisch“, „Donnerstag Pfannkuchen“), änder
   nur diese Tage, nenn nur sie noch einmal und frag wieder, ob es so passt. Eine
   Änderung ist noch kein Ja.
7. Erst bei einem Ja („Gut so“, „Passt“): `essensplan_eintragen` mit allen Tagen,
   je mit `gericht`, `rezept` (die Adresse, sonst leer) und `portionen`. Sag danach,
   dass der Plan im Kalender steht.

## Während der Woche

- „Was gibt's heute/am Donnerstag?“: `essensplan` für den Tag; nenn das Gericht.
- Verschieben, tauschen, streichen („Schieb die Pfannkuchen auf Freitag“, „Freitag
  fällt weg“): `essensplan_eintragen` nur mit den Tagen, die sich ändern; ein Tag ohne
  `gericht` wird geleert. Ein Tag, auf den etwas geschoben wird, verliert, was dort
  stand: frag vorher, wenn dort schon ein Gericht ist.
- Nennt die Antwort Tage, die Home Assistant abgelehnt hat, sag welche.
