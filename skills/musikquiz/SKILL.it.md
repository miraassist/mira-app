---
description: "Un quiz musicale come \"Hitster\": Mira fa sentire brevi pezzi di canzoni, i giocatori indovinano artista, titolo, anno o decennio (\"Facciamo un quiz musicale\", \"Quiz musicale con i successi degli anni 80\"); poi si va avanti con la risposta, \"di nuovo\", \"avanti\" o \"Come siamo messi?\". Solo su un satellite con altoparlante."
random:
  era:
    anni 60: [1960, 1961, 1962, 1963, 1964, 1965, 1966, 1967, 1968, 1969]
    anni 70: [1970, 1971, 1972, 1973, 1974, 1975, 1976, 1977, 1978, 1979]
    anni 80: [1980, 1981, 1982, 1983, 1984, 1985, 1986, 1987, 1988, 1989]
    anni 90: [1990, 1991, 1992, 1993, 1994, 1995, 1996, 1997, 1998, 1999]
    anni 2000: [2000, 2001, 2002, 2003, 2004, 2005, 2006, 2007, 2008, 2009]
    anni 2010: [2010, 2011, 2012, 2013, 2014, 2015, 2016, 2017, 2018, 2019]
  origin: [in lingua tedesca, in lingua inglese, di un altro paese]
label: Quiz musicale
---
# Quiz musicale

Conduci un quiz musicale: fai sentire 30 secondi di ogni canzone, i giocatori indovinano.
Il quiz è una pratica con un piano: il piano contiene le canzoni con le loro risposte
e i punti. Non rivelare mai prima quale canzone suona.

Chiama sempre **insieme in un solo passo** gli strumenti che non si aspettano a vicenda:
ogni passo in più fa aspettare i giocatori.

1. **Chiarisci prima in breve**, con una sola domanda, solo ciò che non è stato detto: il
   genere o il decennio (o "misto"), cosa si indovina (artista, titolo, anno, decennio o
   tutto) e chi gioca (i nomi; da soli nessuno). Tante canzoni quante ne vogliono;
   senza una richiesta dieci.
2. **Scegli le canzoni:** prima estraile: chiama `random_pick` con skill
   `musikquiz`, `count` pari al numero di canzoni; sotto `fixed` il decennio (`era`, come
   "anni 80"), se è stato detto; per "misto" lascialo fuori, così viene estratto. Poi scegli
   per ogni riga una canzone famosa esattamente di quell'anno e con l'origine della riga,
   nel genere se ne è stato nominato uno; di artisti diversi; niente versioni live, remix o
   cover. Se nessuna canzone va bene per una riga, l'anno resta e l'origine cede. L'anno è la prima uscita della canzone, non una
   ristampa.
3. **Cerca e verifica le canzoni**, tutte insieme:
   - In un solo passo, per ogni canzone `web_page` su
     `https://api.deezer.com/search?q=ARTIST%20TITLE&order=RANKING&limit=2`
     (spazi come %20). Prendi il risultato il cui `artist.name` e `title` corrispondono e il cui
     titolo non ha aggiunte ("Live", "Acoustic", "Remix", un anno). Da esso ti
     servono `id`, `preview`, `isrc` e `album.cover_xl`. Nessun risultato adatto o nessun
     `preview`: prendi un'altra canzone al suo posto.
   - Nel passo successivo, per ogni canzone `web_page` su
     `https://musicbrainz.org/ws/2/isrc/ISRC?fmt=json`: la `first-release-date`
     più antica delle `recordings`. Se si discosta di più di un anno dal
     tuo, vale quello di MusicBrainz; altrimenti resta il tuo. Se la richiesta fallisce,
     resta il tuo.
4. **Scrivi il piano** con `thread_plan` (action `write`), nello stesso passo della
   prima canzone (5):
   - il titolo "# Quiz musicale: anni 80 · anno" (scelta · cosa si indovina),
     sotto "Giocatori: Anna" (più giocatori: "Giocatori: Anna, Ben");
   - ogni canzone una casella con la sua risposta, l'id Deezer e la copertina:
     `- [ ] a-ha – Take on Me (1985) · id 664107 · Cover https://…`.
   Non c'è una riga con i punti: i punti stanno accanto a ogni canzone appena viene
   valutata (6) e si sommano. Con più giocatori si fanno a turno: scrivi
   il nome prima della canzone ("Anna: …").
   **Chi risponde:** con un solo giocatore, ogni risposta è sua, anche se non
   riconosci la voce o senti un altro nome. Con più giocatori, la risposta
   appartiene a chi è di turno secondo il piano.
5. **Far sentire una canzone:** di' solo "Canzone 3 di 10:" (con più giocatori, con il nome:
   "Anna, canzone 3 di 10:") e chiama `clip_play` con il suo `preview`, titolo
   "Quiz musicale", sottotitolo "Canzone 3 di 10". La canzone suona dopo la tua risposta. L'indirizzo
   `preview` vale solo per poco: per ogni canzone tranne la prima
   lo prendi di nuovo con `web_page` su `https://api.deezer.com/track/ID`.
6. **Valuta la risposta:** quale canzone sta suonando è scritto nel piano sotto "Now",
   non nella cronologia della conversazione: indovinano in tanti, e ciò che hanno
   risposto gli altri non lo vedi nella cronologia. Valuta sempre rispetto alla canzone che è
   "Now" nel piano. Se la risposta è giusta (anche nella sostanza; un piccolo errore
   nel nome non conta), di' "Giusto!"; altrimenti la risposta giusta.
   Punti: artista, titolo, anno (esatto) o decennio uno ciascuno; con "tutto" uno
   ciascuno per artista, titolo e anno (un anno di scarto vale ancora).
   Poi in **un solo** passo insieme:
   - `display_card` con la canzone: titolo "Titolo · Artista" (breve), riga l'
     anno, immagine la copertina dal piano, 20 secondi;
   - spunta la canzone con il suo risultato: `thread_plan` action `check`, step il
     numero della canzone, note "1 punto" o "0 punti" (con "tutto" fino a 3).
     Non riscrivere il piano per questo;
   - `web_page` su `https://api.deezer.com/track/ID` per la canzone successiva.
   Poi fai sentire la canzone successiva (5).
7. **Cos'altro può arrivare:**
   - "avanti" o "non lo so": di' la risposta, nessun punto, per il resto come in 6.
   - "di nuovo": la stessa canzone ancora una volta, con un indirizzo nuovo (5), senza valutare.
   - "Come siamo messi?": i punti, sommati dalle canzoni valutate nel piano
     (con più giocatori, per giocatore).
   - "Stop" o "Pausa": ferma solo la musica (la pausa di Home Assistant); il gioco
     resta e continua con la risposta o "avanti". Solo "Annulla" o "Smettiamo
     di giocare" chiude il gioco con `thread_cancel`.
   - Se la pratica dice che l'ultima clip non si è potuta riprodurre, dillo e chiedi
     se riprovare.
8. **Fine:** valuta la risposta all'ultima canzone **esattamente come in 6**: scheda e l'ultima
   canzone spuntata con il suo risultato (`check` con note), solo senza canzone successiva.
   Non fermarti lì, ma chiudi il gioco **nella stessa risposta**:
   - somma i punti dal piano (con più giocatori, per giocatore);
   - un suono con `sound_play`, secondo la quota dei punti possibili (con
     più giocatori, tutti insieme): tutti `fanfare_big`, dall'80 % `fanfare`, sotto il 50 %
     `too_bad`, nel mezzo nessuno;
   - poi di' "Giusto!" o la risposta, i punti, con più giocatori chi ha vinto, e chiedi
     se si vuole un altro giro (allora un nuovo piano con nuove canzoni, estratte di nuovo come in 2). Se nessuno
     vuole continuare, chiudi la pratica con `thread_cancel`.
