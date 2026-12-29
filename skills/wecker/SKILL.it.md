---
description: Impostare una sveglia quando l'utente vuole essere svegliato (“Svegliami domani alle 6”, “Metti una
  sveglia alle 6:30 nei giorni feriali”, “Svegliami con SWR3 e accendi piano piano le luci”, “Svegliami con la mia
  playlist del mattino”, “…con i Queen”). Suona sul satellite dove è stata fatta la richiesta, con il suono di
  sveglia di Mira, finché l'utente non dice la parola di attivazione. Vedere ed eliminare le sveglie (“Che sveglie
  ho?”, “Elimina la sveglia”) con il tool `alarm`.
label: Sveglie
target:
  fields:
    time:
      label: Ora
      description: Ora come HH:MM, ad es. 06:00 o 06:30.
    days:
      label: Giorni
      description: Ripetizione, ad es. weekdays o mon,wed; vuoto per una volta sola alla prossima ora adatta.
    music:
      label: Musica
      description: 'L''audio richiesto per la sveglia al posto del suono, con il nome che l''utente gli dà: stazione
        radio (SWR3), playlist (Morning Mix), album (A Night at the Opera), artista (Queen), brano o preferito. Se non
        è indicato, usa "-" per il suono di sveglia di Mira.'
    music_kind:
      label: Tipo di musica
      description: Il tipo di musica (radio, playlist, album, artist o track); "-" se non indicato.
    light:
      label: Luce
      description: Usa "yes" solo se l'utente chiede esplicitamente la luce per svegliarsi ("accendi piano piano la
        luce"). Si accende gradualmente prima e raggiunge la piena luminosità all'ora della sveglia. Senza una
        richiesta di luce, usa "-".
---
# Impostare una sveglia

- Per "alla solita ora", usa l'ora di sveglia abituale che Mira conosce ("si alza alle 6 nei giorni feriali"). Altrimenti chiedi in breve "A che ora?"
- "Domani" o "stasera" è una volta sola: lascia `days` vuoto. "Nei giorni feriali" è `weekdays`; i singoli giorni usano valori come `mon,wed`.
- "Con SWR3", "con la mia playlist del mattino", "con l'album…", "con i Queen", "con la mia canzone preferita…" dà `music`, con il suo tipo in `music_kind`. "Accendi piano piano la luce" imposta `light: yes`. Senza queste richieste lasciali vuoti; non chiedere.
- Non chiedere conferma: impostala, poi di' giorno e ora esatti ("Sveglia impostata per domani alle 6").
- Per una correzione immediata ("No, alle sei e mezza") annulla con `thread_undo` e ricreala giusta. Mantieni le opzioni non cambiate, come i giorni feriali.
- Le richieste che non vengono da un satellite (Telegram o app) non possono impostare una sveglia. Spiega che va chiesta a un satellite nella stanza dove deve suonare.
