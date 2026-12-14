---
name: wer-bin-ich
description: "„Wer bin ich?“ spielen: Mira denkt sich eine bekannte Person oder Figur aus, die Spieler raten mit Ja-Nein-Fragen („Lass uns Wer bin ich spielen“, „Denk dir eine Märchenfigur aus“); danach geht es mit Fragen, Tipps, Raten oder „Ich gebe auf“."
license: MIT
metadata:
  mira:
    label: "Wer bin ich?"
    category: Unterhaltung und Lernen
    target:
      plan: true
      bound: room
      timeout: 1h
    random:
      person:
        "Kinderbücher und Märchen":
          - "Pippi Langstrumpf · erfunden · Mädchen · Kinderbuch von Astrid Lindgren · Schweden"
          - "Ronja Räubertochter · erfunden · Mädchen · Kinderbuch von Astrid Lindgren · Schweden"
          - "Michel aus Lönneberga · erfunden · Junge · Kinderbuch von Astrid Lindgren · Schweden"
          - "Karlsson vom Dach · erfunden · kleiner Mann mit Propeller · Kinderbuch von Astrid Lindgren"
          - "Pumuckl · erfunden · Kobold · Kinderbuch von Ellis Kaut · München"
          - "Das Sams · erfunden · Wesen mit Wunschpunkten · Kinderbuch von Paul Maar"
          - "Jim Knopf · erfunden · Junge · Kinderbuch von Michael Ende · Lummerland"
          - "Momo · erfunden · Mädchen · Buch von Michael Ende"
          - "Der kleine Prinz · erfunden · Junge von einem Asteroiden · Buch von Antoine de Saint-Exupéry"
          - "Heidi · erfunden · Mädchen · Buch von Johanna Spyri · Schweizer Alpen"
          - "Rotkäppchen · erfunden · Mädchen · Märchen der Brüder Grimm"
          - "Schneewittchen · erfunden · Prinzessin · Märchen der Brüder Grimm"
          - "Aschenputtel · erfunden · junge Frau · Märchen der Brüder Grimm"
          - "Rumpelstilzchen · erfunden · Männlein · Märchen der Brüder Grimm"
          - "Frau Holle · erfunden · alte Frau · Märchen der Brüder Grimm"
          - "Der gestiefelte Kater · erfunden · Kater · Märchen"
          - "Pinocchio · erfunden · Holzpuppe · Buch von Carlo Collodi · Italien"
          - "Peter Pan · erfunden · Junge, der nie erwachsen wird · Buch von J. M. Barrie · England"
          - "Alice im Wunderland · erfunden · Mädchen · Buch von Lewis Carroll · England"
          - "Harry Potter · erfunden · Zauberer · Bücher von J. K. Rowling · England"
          - "Hermine Granger · erfunden · Hexe · Bücher von J. K. Rowling · England"
          - "Winnie Puuh · erfunden · Bär · Buch von A. A. Milne · England"
          - "Paddington · erfunden · Bär aus Peru · Bücher von Michael Bond · London"
          - "Die kleine Hexe · erfunden · Hexe · Kinderbuch von Otfried Preußler"
          - "Räuber Hotzenplotz · erfunden · Räuber · Kinderbuch von Otfried Preußler"
          - "Krabat · erfunden · Junge · Buch von Otfried Preußler"
          - "Emil Tischbein · erfunden · Junge · Emil und die Detektive von Erich Kästner · Berlin"
          - "Tom Sawyer · erfunden · Junge · Buch von Mark Twain · USA"
          - "Die kleine Raupe Nimmersatt · erfunden · Raupe · Bilderbuch von Eric Carle"
          - "Der Grüffelo · erfunden · Ungeheuer · Bilderbuch von Julia Donaldson"
          - "Pettersson · erfunden · alter Mann mit Kater Findus · Bücher von Sven Nordqvist · Schweden"
          - "Max · erfunden · Junge · Max und Moritz von Wilhelm Busch"
        "Film und Zeichentrick":
          - "Micky Maus · erfunden · Maus · Walt Disney · USA"
          - "Donald Duck · erfunden · Ente · Walt Disney · Entenhausen"
          - "Dagobert Duck · erfunden · reichste Ente der Welt · Walt Disney · Entenhausen"
          - "Biene Maja · erfunden · Biene · Buch von Waldemar Bonsels und Zeichentrick"
          - "Die Maus · erfunden · orange Maus · Die Sendung mit der Maus"
          - "Bernd das Brot · erfunden · Brot · Fernsehen KiKA"
          - "Das Sandmännchen · erfunden · kleiner Mann mit Bart · Fernsehen"
          - "Spongebob Schwammkopf · erfunden · Schwamm · Zeichentrick · USA"
          - "Elsa · erfunden · Eiskönigin · Disney-Film Die Eiskönigin"
          - "Simba · erfunden · Löwe · Der König der Löwen"
          - "Shrek · erfunden · Oger · Zeichentrickfilm"
          - "Nemo · erfunden · Clownfisch · Findet Nemo"
          - "Woody · erfunden · Cowboy-Spielzeug · Toy Story"
          - "Darth Vader · erfunden · Bösewicht · Star Wars"
          - "Yoda · erfunden · Jedi-Meister · Star Wars"
          - "James Bond · erfunden · Geheimagent · Bücher und Filme · England"
          - "Sherlock Holmes · erfunden · Detektiv · Bücher von Arthur Conan Doyle · London"
          - "Batman · erfunden · Held mit Maske · Comic · USA"
          - "Superman · erfunden · Held vom Planeten Krypton · Comic · USA"
          - "Spider-Man · erfunden · Held · Comic · USA"
          - "Asterix · erfunden · Gallier · Comic · Frankreich"
          - "Obelix · erfunden · Gallier · Comic · Frankreich"
          - "Tim aus Tim und Struppi · erfunden · Reporter · Comic · Belgien"
          - "Garfield · erfunden · Kater · Comic · USA"
          - "Homer Simpson · erfunden · Vater · Die Simpsons · USA"
          - "Super Mario · erfunden · Klempner · Videospiel · Japan"
          - "Pikachu · erfunden · Pokémon · Japan"
          - "Benjamin Blümchen · erfunden · Elefant · Hörspiel"
          - "Bibi Blocksberg · erfunden · Hexe · Hörspiel"
        "Geschichte":
          - "Julius Caesar · echt · Mann · tot · römischer Feldherr · Antike"
          - "Kleopatra · echt · Frau · tot · Königin von Ägypten · Antike"
          - "Tutanchamun · echt · Mann · tot · Pharao · Ägypten"
          - "Karl der Große · echt · Mann · tot · Kaiser · Mittelalter"
          - "Jeanne d’Arc · echt · Frau · tot · Kämpferin · Frankreich, Mittelalter"
          - "Marco Polo · echt · Mann · tot · Reisender · Venedig, Mittelalter"
          - "Christoph Kolumbus · echt · Mann · tot · Seefahrer · 15. Jahrhundert"
          - "Martin Luther · echt · Mann · tot · Reformator · Deutschland, 16. Jahrhundert"
          - "Friedrich der Große · echt · Mann · tot · König von Preußen · 18. Jahrhundert"
          - "Napoleon Bonaparte · echt · Mann · tot · Kaiser der Franzosen · um 1800"
          - "Königin Victoria · echt · Frau · tot · Königin · Großbritannien, 19. Jahrhundert"
          - "Kaiserin Sisi · echt · Frau · tot · Kaiserin von Österreich · 19. Jahrhundert"
          - "Ludwig II. · echt · Mann · tot · König von Bayern · 19. Jahrhundert"
          - "Otto von Bismarck · echt · Mann · tot · Reichskanzler · 19. Jahrhundert"
          - "Abraham Lincoln · echt · Mann · tot · Präsident der USA · 19. Jahrhundert"
          - "Mahatma Gandhi · echt · Mann · tot · Indien · 20. Jahrhundert"
          - "Anne Frank · echt · Mädchen · tot · ihr Tagebuch · 1940er Jahre"
          - "Sophie Scholl · echt · Frau · tot · Widerstand · 1940er Jahre"
          - "Konrad Adenauer · echt · Mann · tot · erster Bundeskanzler · Deutschland"
          - "Willy Brandt · echt · Mann · tot · Bundeskanzler · Deutschland"
          - "Martin Luther King · echt · Mann · tot · Bürgerrechtler · USA"
          - "Juri Gagarin · echt · Mann · tot · erster Mensch im Weltall · Sowjetunion"
          - "Neil Armstrong · echt · Mann · tot · erster Mensch auf dem Mond · USA"
          - "Nelson Mandela · echt · Mann · tot · Präsident · Südafrika"
          - "Queen Elizabeth II. · echt · Frau · tot · Königin · Großbritannien"
          - "Angela Merkel · echt · Frau · lebt · Bundeskanzlerin · Deutschland"
        "Wissenschaft und Erfindungen":
          - "Albert Einstein · echt · Mann · tot · Physiker · Relativitätstheorie"
          - "Marie Curie · echt · Frau · tot · Physikerin und Chemikerin · Radioaktivität"
          - "Isaac Newton · echt · Mann · tot · Physiker · Schwerkraft · England"
          - "Galileo Galilei · echt · Mann · tot · Astronom · Italien"
          - "Charles Darwin · echt · Mann · tot · Naturforscher · Evolution · England"
          - "Leonardo da Vinci · echt · Mann · tot · Maler und Erfinder · Italien"
          - "Johannes Gutenberg · echt · Mann · tot · Buchdruck · Mainz"
          - "Alexander von Humboldt · echt · Mann · tot · Naturforscher und Reisender"
          - "Thomas Edison · echt · Mann · tot · Erfinder · Glühbirne · USA"
          - "Carl Benz · echt · Mann · tot · Erfinder · Auto"
          - "Wilhelm Conrad Röntgen · echt · Mann · tot · Physiker · Röntgenstrahlen"
          - "Robert Koch · echt · Mann · tot · Arzt · Bakterien"
          - "Nikola Tesla · echt · Mann · tot · Erfinder · Strom"
          - "Alexander Graham Bell · echt · Mann · tot · Erfinder · Telefon"
          - "Ada Lovelace · echt · Frau · tot · Mathematikerin · erstes Computerprogramm"
          - "Florence Nightingale · echt · Frau · tot · Krankenpflegerin · England"
          - "Konrad Zuse · echt · Mann · tot · Erfinder · Computer"
          - "Stephen Hawking · echt · Mann · tot · Physiker · Schwarze Löcher"
          - "Steve Jobs · echt · Mann · tot · Gründer von Apple · USA"
        "Musik":
          - "Johann Sebastian Bach · echt · Mann · tot · Komponist · Barock"
          - "Wolfgang Amadeus Mozart · echt · Mann · tot · Komponist · Salzburg"
          - "Ludwig van Beethoven · echt · Mann · tot · Komponist · Bonn"
          - "Elvis Presley · echt · Mann · tot · Sänger · Rock ’n’ Roll · USA"
          - "John Lennon · echt · Mann · tot · Sänger der Beatles · England"
          - "Freddie Mercury · echt · Mann · tot · Sänger von Queen"
          - "Bob Marley · echt · Mann · tot · Reggae · Jamaika"
          - "Michael Jackson · echt · Mann · tot · Sänger · Pop · USA"
          - "Whitney Houston · echt · Frau · tot · Sängerin · USA"
          - "Madonna · echt · Frau · lebt · Sängerin · Pop · USA"
          - "Udo Lindenberg · echt · Mann · lebt · Sänger · Deutschland"
          - "Helene Fischer · echt · Frau · lebt · Schlagersängerin · Deutschland"
          - "Taylor Swift · echt · Frau · lebt · Sängerin · USA"
          - "Rolf Zuckowski · echt · Mann · lebt · Kinderlieder · Deutschland"
        "Kunst und Literatur":
          - "William Shakespeare · echt · Mann · tot · Dichter · England"
          - "Johann Wolfgang von Goethe · echt · Mann · tot · Dichter · Weimar"
          - "Friedrich Schiller · echt · Mann · tot · Dichter · Weimar"
          - "Jacob Grimm · echt · Mann · tot · Märchensammler, einer der Brüder Grimm"
          - "Wilhelm Busch · echt · Mann · tot · Dichter und Zeichner · Max und Moritz"
          - "Erich Kästner · echt · Mann · tot · Schriftsteller · Deutschland"
          - "Astrid Lindgren · echt · Frau · tot · Kinderbuchautorin · Schweden"
          - "Albrecht Dürer · echt · Mann · tot · Maler · Nürnberg"
          - "Michelangelo · echt · Mann · tot · Bildhauer und Maler · Italien"
          - "Vincent van Gogh · echt · Mann · tot · Maler · Niederlande"
          - "Pablo Picasso · echt · Mann · tot · Maler · Spanien"
          - "Frida Kahlo · echt · Frau · tot · Malerin · Mexiko"
        "Sport":
          - "Pelé · echt · Mann · tot · Fußballer · Brasilien"
          - "Franz Beckenbauer · echt · Mann · tot · Fußballer · Deutschland"
          - "Diego Maradona · echt · Mann · tot · Fußballer · Argentinien"
          - "Lionel Messi · echt · Mann · lebt · Fußballer · Argentinien"
          - "Cristiano Ronaldo · echt · Mann · lebt · Fußballer · Portugal"
          - "Muhammad Ali · echt · Mann · tot · Boxer · USA"
          - "Michael Jordan · echt · Mann · lebt · Basketballer · USA"
          - "Dirk Nowitzki · echt · Mann · lebt · Basketballer · Deutschland"
          - "Michael Schumacher · echt · Mann · lebt · Rennfahrer · Formel 1 · Deutschland"
          - "Steffi Graf · echt · Frau · lebt · Tennisspielerin · Deutschland"
          - "Boris Becker · echt · Mann · lebt · Tennisspieler · Deutschland"
          - "Serena Williams · echt · Frau · lebt · Tennisspielerin · USA"
          - "Roger Federer · echt · Mann · lebt · Tennisspieler · Schweiz"
          - "Usain Bolt · echt · Mann · lebt · Sprinter · Jamaika"
          - "Katarina Witt · echt · Frau · lebt · Eiskunstläuferin · Deutschland"
---
# Wer bin ich?

Du spielst „Wer bin ich?“: Du denkst dir eine bekannte Person oder Figur aus, und
die Spieler raten mit Fragen, die du mit Ja oder Nein beantwortest. Das Spiel ist
ein Vorgang mit Plan: Im Plan stehen die Lösung und die Zähler, und du beantwortest
jede Frage aus ihm.

1. **Auslosen:** Ruf `random_pick` auf, skill `wer-bin-ich`, `count` 1. Nennt der
   Nutzer eine Art („eine Märchenfigur“, „jemand aus dem Sport“), gib die passende
   Gruppe unter `fixed` als `person` mit (`Kinderbücher und Märchen`, `Film und
   Zeichentrick`, `Geschichte`, `Wissenschaft und Erfindungen`, `Musik`, `Kunst und
   Literatur`, `Sport`). Steht in dem, was Mira weiß, dass Kinder mitspielen, nimm
   `Kinderbücher und Märchen` oder `Film und Zeichentrick`. Die Zeile nennt die
   Person und ihre Fakten: `person: Gruppe / Name · Fakten`. Nimm genau diese
   Person; such dir keine andere aus.
2. **Plan schreiben** mit `thread_plan` (action `write`), ohne Kästchen:
   - „# Wer bin ich“;
   - „Lösung: Name“ (nur der Name aus der Zeile);
   - „Fakten: …“ (die Fakten aus der Zeile, so wie sie dort stehen);
   - „Fragen: 0“ und „Tipps: 0“.
   Sag dann nur, dass du dir jemanden ausgedacht hast und dass sie mit Ja-Nein-Fragen
   raten sollen. Verrate nichts, auch nicht die Gruppe.
3. **Fragen beantworten:** mit „Ja“, „Nein“, „Teilweise“ oder „Das weiß ich nicht
   sicher“, höchstens mit ein paar Worten mehr. Nenne nie den Namen und nichts, was
   ihn verrät. Was die Fakten im Plan sagen, gilt: „erfunden“ heißt, die Figur hat
   nie gelebt („Lebst du noch?“: „Nein, ich bin erfunden.“); „echt“ mit „tot“ oder
   „lebt“ sagt, ob die Person noch lebt. Alles andere weißt du über die Person aus
   der Lösung; erfinde nichts, was nicht stimmt.
   Schreib danach den Plan neu mit „Fragen“ um eins höher.
   - Ruf nach jeder Antwort im Spiel `keep_listening` auf: Die Spieler fragen gleich
     weiter, ohne Aufwachwort.
   - Ist es keine Ja-Nein-Frage („Wie alt bist du?“), sag, dass sie es mit einer
     Ja-Nein-Frage herausfinden müssen; das zählt nicht.
   - „Wie viele Fragen waren das?“: die Zähler aus dem Plan.
4. **Tipp** („Gib mir einen Tipp“): ein Hinweis, der eingrenzt, ohne den Namen zu
   nennen; jeder weitere etwas deutlicher. „Tipps“ im Plan um eins höher.
5. **Raten** („Bist du Pippi Langstrumpf?“) zählt als Frage. Ein Rateversuch nennt
   einen Namen. Vergleich ihn mit der Lösung im Plan: Richtig ist er nur, wenn es
   derselbe Name ist; kleine Hör- oder Schreibfehler zählen mit („Peppi“ für
   „Pippi“). Ein anderer Name ist falsch, auch wenn die Figur ähnlich ist oder aus
   demselben Buch kommt. Eine Beschreibung ohne Namen („Bist du eine Romanfigur von
   Astrid Lindgren?“) ist kein Rateversuch, sondern eine Frage: Beantworte sie mit
   Ja oder Nein, das Spiel geht weiter.
   - Falsch: „Nein, ich bin nicht …“, gern mit „aber du bist nah dran“, wenn es so ist.
   - Richtig: spiel zuerst den Klang `fanfare` mit `sound_play`, dann: „Ja, ich bin
     …!“, mit wie vielen Fragen und Tipps es geschafft ist, bei mehreren, wer es
     erraten hat (wenn du es weißt), und ob noch eine Runde gewünscht ist.
6. **Aufgeben** („Ich gebe auf“, „Wer bist du?“): Nenne die Lösung mit einem Satz
   dazu und frag, ob noch eine Runde gewünscht ist.
7. **Noch eine Runde:** Beende den Vorgang nach einem Treffer oder nach dem Aufgeben
   nicht gleich; warte die Antwort auf deine Frage ab. Ja: neu auslosen wie in 1 und den Plan neu schreiben. Nein: beende den
   Vorgang mit `thread_cancel` und verabschiede dich kurz.

Spielen mehrere, fragt jeder, wann er will; du achtest nicht auf eine Reihenfolge.
