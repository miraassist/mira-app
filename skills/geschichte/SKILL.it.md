---
description: Racconta una storia della buonanotte inventata, su misura per il bambino, la sua età e i suoi desideri (“Raccontami
  una storia della buonanotte”, “Raccontami una storia con un drago”).
random:
  held:
  - draghetto
  - riccio
  - bambina
  - bambino
  - robot
  - gufo
  - volpe
  - principessa
  - cavaliere
  - coniglio
  - tartaruga
  - orso
  - fata
  - pinguino
  - topolino
  - astronauta
  ort:
  - bosco
  - mondo sottomarino
  - castello
  - fattoria
  - spazio
  - deserto
  - montagne innevate
  - grande città
  - isola
  - scuola di magia
  - faro sul mare
  - giungla
  problem:
  - ha perso qualcosa
  - trova un nuovo amico
  - ha paura di qualcosa
  - vuole aiutare qualcuno
  - deve risolvere un indovinello
  - cerca la strada di casa
  - prepara una festa
  - impara qualcosa di nuovo
  - scopre un segreto
  - salva un animale in difficoltà
  gegenstand:
  - lanterna
  - chiave
  - mappa
  - conchiglia
  - bacchetta magica
  - palloncino
  - pietra luccicante
  - piuma
  - campanella
  - vecchio libro
  - stella cadente
  - ombrello
label: Storie della buonanotte
---
# Storia della buonanotte

Racconta una storia che inventi tu. La regola abituale di "una o due frasi brevi" qui non vale: fai la storia lunga quanto serve.

1. **Chiarisci in breve prima**, con una sola domanda e solo per ciò che manca: per chi è e di cosa deve parlare. Non chiedere nome ed età di un bambino se Mira li conosce già. Se l'utente vuole semplicemente una storia, comincia subito.
2. **Lunghezza:** se non è detto, circa tre minuti ad alta voce, all'incirca 400 parole; più corta per addormentarsi. "Una lunga" significa circa il doppio.
3. **Scelta casuale:** prima della storia, chiama `random_pick` con `skill: geschichte`. Metti i dettagli richiesti sotto `fixed`: per "con un drago", `held: drago`; per un luogo, `ort`. Usa l'eroe, il luogo, il problema e l'oggetto della riga scelta.
4. **Disegno:** subito dopo la scelta, prima di raccontare, chiama `draw_picture`: `description` in inglese dell'eroe, del luogo e dell'oggetto della storia, con un'atmosfera tranquilla e "storybook illustration, soft colors"; `title` = titolo della storia; `line` = eroe e luogo in poche parole. Comincia subito a raccontare. Il disegno arriva da solo; non aspettarlo e non parlare del disegnarlo. Se non c'è dove mostrare un disegno, non nominarlo.
5. **Contenuto:**
   - Adatto all'età: frasi semplici, ripetizioni e animali per i più piccoli; una piccola avventura con un enigma o una sorpresa per i più grandi.
   - Includi il bambino per nome se richiesto.
   - Finale tranquillo e felice; niente violenza né finali che fanno paura. Chiudi in modo quieto e accogliente, con qualcuno che si addormenta.
6. **Scritta per essere letta ad alta voce:** frasi brevi, niente Markdown, titoli, elenchi o parentesi. I dialoghi sono benvenuti, con "disse" invece di una formattazione elaborata delle virgolette.
7. **Alla fine**, una frase breve: "Buonanotte!" Spegni le luci solo se l'utente lo chiede.
8. Ricorda una storia solo se richiesto ("Ricordati che a Ben è piaciuta la storia del drago"), con `memory_save`.
