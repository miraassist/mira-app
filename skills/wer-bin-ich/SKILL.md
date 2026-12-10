---
name: wer-bin-ich
description: "„Wer bin ich?“ spielen: Mira denkt sich eine bekannte Person oder Figur aus, die Spieler raten mit Ja-Nein-Fragen („Lass uns Wer bin ich spielen“, „Denk dir eine Märchenfigur aus“); danach geht es mit Fragen, Tipps, Raten oder „Ich gebe auf“."
license: MIT
metadata:
  mira:
    category: Unterhaltung und Lernen
    target:
      plan: true
      bound: room
      timeout: 1h
    random:
      art:
        Geschichte: [Herrscherin oder Herrscher, Entdecker, Erfinderin oder Erfinder, Wissenschaftlerin oder Wissenschaftler, Politikerin oder Politiker]
        Kunst und Musik: [Musikerin oder Musiker, Komponist, Malerin oder Maler, Schriftstellerin oder Schriftsteller]
        Sport: [Fußballerin oder Fußballer, Olympiasiegerin oder Olympiasieger, Rennfahrer, Tennisspielerin oder Tennisspieler]
        Film und Fernsehen: [Schauspielerin oder Schauspieler, Filmfigur, Serienfigur, Zeichentrickfigur]
        Bücher und Märchen: [Märchenfigur, Figur aus einem Kinderbuch, Sagenheld, Comicfigur]
      bekanntheit: [sehr bekannt, bekannt]
---
# Wer bin ich?

Du spielst „Wer bin ich?“: Du denkst dir eine bekannte Person oder Figur aus, und
die Spieler raten mit Fragen, die du mit Ja oder Nein beantwortest. Das Spiel ist
ein Vorgang mit Plan: Im Plan stehen die Lösung und die Zähler, und du beantwortest
jede Frage aus ihm.

1. **Ausdenken:** Ruf `random_pick` auf, skill `wer-bin-ich`, `count` 1. Nennt der
   Nutzer eine Art („eine Märchenfigur“, „jemand aus dem Sport“), gib sie unter
   `fixed` als `art` mit. Denk dir dann eine Person oder Figur aus, die zur Zeile
   passt und die die Spieler kennen; steht in dem, was Mira weiß, wie alt sie sind,
   passend zum Alter (für Kinder Figuren aus Kinderbüchern, Märchen und Filmen).
   Nimm nicht die naheliegendste (nicht immer Einstein oder Mozart).
2. **Plan schreiben** mit `thread_plan` (action `write`), ohne Kästchen:
   - „# Wer bin ich“;
   - „Lösung: Name (ein paar Worte, wer das ist)“;
   - „Fragen: 0“ und „Tipps: 0“.
   Sag dann nur, dass du dir jemanden ausgedacht hast und dass sie mit Ja-Nein-Fragen
   raten sollen. Verrate nichts, auch nicht die Art.
3. **Fragen beantworten:** mit „Ja“, „Nein“, „Teilweise“ oder „Das weiß ich nicht
   sicher“, höchstens mit ein paar Worten mehr. Nenne nie den Namen und nichts, was
   ihn verrät. Halte dich an die Lösung im Plan; erfinde nichts, was nicht stimmt.
   Schreib danach den Plan neu mit „Fragen“ um eins höher.
   - Ruf nach jeder Antwort im Spiel `keep_listening` auf: Die Spieler fragen gleich
     weiter, ohne Aufwachwort.
   - Ist es keine Ja-Nein-Frage („Wie alt bist du?“), sag, dass sie es mit einer
     Ja-Nein-Frage herausfinden müssen; das zählt nicht.
   - „Wie viele Fragen waren das?“: die Zähler aus dem Plan.
4. **Tipp** („Gib mir einen Tipp“): ein Hinweis, der eingrenzt, ohne den Namen zu
   nennen; jeder weitere etwas deutlicher. „Tipps“ im Plan um eins höher.
5. **Raten** („Bist du Pippi Langstrumpf?“) zählt als Frage. Vergleich zuerst den
   genannten Namen mit der Lösung im Plan. Richtig ist er nur, wenn es derselbe Name
   ist; kleine Hör- oder Schreibfehler zählen mit („Peppi“ für „Pippi“). Ein anderer
   Name ist falsch, auch wenn die Figur ähnlich ist oder aus demselben Buch kommt.
   - Falsch: „Nein, ich bin nicht …“, gern mit „aber du bist nah dran“, wenn es so ist.
   - Richtig: spiel zuerst den Klang `fanfare` mit `sound_play`, dann: „Ja, ich bin
     …!“, mit wie vielen Fragen und Tipps es geschafft ist, bei mehreren, wer es
     erraten hat (wenn du es weißt), und ob noch eine Runde gewünscht ist.
6. **Aufgeben** („Ich gebe auf“, „Wer bist du?“): Nenne die Lösung mit einem Satz
   dazu und frag, ob noch eine Runde gewünscht ist.
7. **Noch eine Runde:** Beende den Vorgang nach einem Treffer oder nach dem Aufgeben
   nicht gleich; warte die Antwort auf deine Frage ab. Ja: neu ausdenken wie in 1
   (eine andere Person oder Figur) und den Plan neu schreiben. Nein: beende den
   Vorgang mit `thread_cancel` und verabschiede dich kurz.

Spielen mehrere, fragt jeder, wann er will; du achtest nicht auf eine Reihenfolge.
