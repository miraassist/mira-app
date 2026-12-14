---
name: essensplan
description: "Das Essen für die Woche planen („Lass uns das Essen für die Woche planen“, „Was gibt's am Donnerstag?“, „Lass uns das Essen von heute kochen“, „Schieb die Pfannkuchen auf Freitag“, „Lösch das Essen am Freitag“, „Setz die Zutaten auf die Einkaufsliste“). Mira schlägt je Tag ein Gericht vor, zuerst Gerichte, die es schon gab, trägt den Plan in den Kalender „Essensplan“ in Home Assistant ein, sucht für neue Gerichte ein Rezept auf chefkoch.de und setzt die Zutaten auf die Einkaufsliste."
license: MIT
metadata:
  mira:
    label: Essensplan
    category: Essen und Einkaufen
    chapter: "## Essen für die Woche planen"
    api:
      - url: https://api.chefkoch.de/
        methods: [GET]
    jobs:
      vorbereitung:
        label: Vorbereitung am Vorabend
        description: Erinnerung am Vorabend, wenn das Essen von morgen etwas vorher braucht
        task: >-
          Lies mit essensplan den Tag von morgen (from und to beide morgen, schritte true).
          Steht dort nichts oder ein Gericht ohne Rezept: importance 0 und spoken leer.
          Sonst sieh dir die Ruhezeit und die Schritte an; stehen keine da, lies das Rezept
          mit web_page (die Adresse aus essensplan). Braucht es heute schon
          etwas (Tiefgekühltes auftauen, Hülsenfrüchte einweichen, über Nacht marinieren,
          ein Teig, der über Nacht ruht): importance 1, spoken in einem Satz mit dem Namen
          des Gerichts, z. B. "Morgen gibt's Chili con Carne: Denk dran, heute Abend die
          Bohnen einzuweichen." Braucht es nichts vorher, oder lässt sich das Rezept nicht
          lesen: importance 0 und spoken leer.
        first:
          - { name: vorabend, cron: "0 18 * * *" }
    agents:
      essensplan.zutaten:
        description: Liest die Zutaten eines Rezepts einer anderen Seite als chefkoch.de für eine Zahl von Portionen (chefkoch liest Mira selbst).
        context: background
        tools: [web_page]
        rights: [web]
        max_rounds: 3
        input:
          type: object
          properties:
            adresse: { type: string }
            portionen: { type: integer }
          required: [adresse]
        instructions: |-
          Du bekommst die Adresse eines Rezepts und manchmal eine Zahl von Portionen.
          Lies die Seite mit web_page. Ist eine Zahl genannt, rechne die Mengen auf N
          Portionen um.
          Schreib jede Zutat einzeln: name (wie auf einem Einkaufszettel, in der
          Mehrzahl, wenn man mehrere kauft: „Zwiebeln“, „Möhren“, „Kartoffeln“; ohne
          Zubereitung wie „gehackt“), menge als Zahl (leer, wenn keine genannt ist,
          etwa „etwas Salz“), einheit („g“, „ml“, „EL“, „Dose“; leer bei Stück).
          grundzutat ist true für das, was man meist im Haus hat: Salz, Pfeffer, Öl,
          Mehl, Zucker, Gewürze, getrocknete Kräuter, Brühe aus dem Glas, Wasser.
          Lässt sich die Seite nicht lesen oder ist es kein Rezept, lass zutaten leer
          und schreib in fehler in einem Satz, woran es lag.
        output:
          type: object
          properties:
            zutaten:
              type: array
              items:
                type: object
                properties:
                  name: { type: string }
                  menge: { type: number }
                  einheit: { type: string }
                  grundzutat: { type: boolean }
                required: [name, grundzutat]
            fehler: { type: string }
          required: [zutaten]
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

## Einkaufen

Nach dem Eintragen frag, ob die Zutaten auf die Einkaufsliste sollen. Bei einem Ja:
`essensplan_einkauf` mit denselben Tagen (`from`, `to`). Deine Antwort hat dann
diese Teile, je einen kurzen Satz, und lässt keinen weg, der in der Antwort des
Werkzeugs vorkommt:

1. wie viele Sachen dazukamen („Ich habe zwölf Sachen auf die Liste gesetzt“);
2. die Grundzutaten, die wegblieben, bis zu drei beim Namen („Salz, Pfeffer und
   Olivenöl habt ihr ja da“) – auch dann, wenn schon etwas auf der Liste stand;
3. was schon auf der Liste stand („Zwiebeln standen schon drauf“);
4. ein Gericht ohne Rezept oder eins, dessen Rezept sich nicht lesen ließ.

Lies die übrigen Sachen nicht vor; auf Nachfrage schon. Sagt die Person, was fehlt
(„Mehl ist alle“), setz es selbst auf die Liste.

## Kochen

Will die Person kochen, was im Plan steht („Lass uns das Essen von heute kochen“, „Was
gibt's heute? Dann los“): `essensplan` für den Tag. Hat das Gericht ein Rezept, starte
kochen ohne Auswahl mit `thread_start` (target kochen): das Rezept steht fest. In `request` stehen
der Name, die Adresse und die Portionen aus dem Plan („Spaghetti Bolognese,
https://www.chefkoch.de/rezepte/…, für 4 Portionen“). Ohne Rezept such mit kochen wie
sonst zwei Rezepte zur Auswahl.

## Während der Woche

- „Was gibt's heute/am Donnerstag?“: `essensplan` für den Tag; nenn das Gericht.
- Verschieben, tauschen, streichen („Schieb die Pfannkuchen auf Freitag“, „Freitag
  fällt weg“): `essensplan_eintragen` nur mit den Tagen, die sich ändern; ein Tag ohne
  `gericht` wird geleert. Ein Tag, auf den etwas geschoben wird, verliert, was dort
  stand: frag vorher, wenn dort schon ein Gericht ist.
- Nennt die Antwort Tage, die Home Assistant abgelehnt hat, sag welche.
