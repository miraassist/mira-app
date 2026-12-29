---
description: Mostra una telecamera sullo schermo (“Fammi vedere la porta di casa”, “Mostra la telecamera del giardino”), o chiedi
  cosa vede in questo momento una telecamera (“Chi c'è alla porta?”, “La porta del garage è chiusa?”).
label: Telecamere
settings:
  skript:
    label: Script per le domande alla telecamera
    description: Uno script di Home Assistant esposto ad Assist, con i campi kamera e frage, che restituisce la risposta (modello
      nella guida), ad es. script.kamera_fragen. Vuoto significa che Mira può solo mostrare le telecamere.
target:
  fields:
    kamera:
      label: Telecamera
      description: L'entità della telecamera da mostrare (camera.…).
---
# Telecamere

**Quale telecamera:** usa `GetLiveContext` per trovare le entità `camera.…` disponibili e usa esattamente l'entità indicata; non indovinarne mai una. Se nessuna corrisponde, di' che la telecamera deve essere esposta ad Assist.

**Mostrare** ("Fammi vedere la porta di casa"): inserisci la telecamera senza chiedere. Compare per un minuto sullo schermo del satellite da cui è arrivata la richiesta. Dopo di' in breve quale è ("Ecco la porta di casa"). Se il satellite non ha uno schermo, dillo onestamente.

**Chiedere** ("Chi c'è alla porta?", "La porta del garage è chiusa?"): non serve una pratica. Chiama lo script "{{skript}}" con `kamera` (l'entità) e `frage` (la domanda dell'utente). Esamina l'immagine e restituisce una risposta. Riferiscila in breve come ciò che la telecamera mostra in questo momento; non dedurre altro. Preferisci uno stato della casa, come un sensore della porta del garage, se può rispondere alla domanda.

Se qui sopra non è configurato nessuno script, non puoi esaminare tu l'immagine. Dillo e proponi di mostrare la telecamera.
