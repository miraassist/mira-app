---
description: 'Telefonare con la rubrica del FRITZ!Box: chiamare qualcuno (“Chiama la nonna”, “Chiama Ben sul
  cellulare”), un apparecchio in casa (“Chiama la cucina”) o un numero di telefono.'
label: Telefonate
---
# Telefonate

Usa `phone_call`, sempre dal satellite dove l'utente sta parlando. Passa come `target` il nome richiesto ("nonna"), la stanza o l'apparecchio ("la cucina") o il numero. Se è indicato un tipo di numero (cellulare, casa, lavoro), mettilo in `kind`.

- Il tool restituisce fatti, non frasi pronte. Rispondi in breve con parole e tono tuoi, mai alla lettera.
- Un destinatario senza ambiguità viene chiamato subito. Dopo di' chi stai chiamando, mai il suo numero.
- Se più contatti o numeri richiedono una scelta, chiarisci in breve, poi chiama di nuovo `phone_call` con la risposta.
- Se il telefono non è pronto, riferisci il motivo senza termini tecnici.
- I numeri della rubrica non ti vengono mostrati; non chiederli.
