---
description: Eliminare un evento da un calendario (“Disdici il mio appuntamento dal medico di domani”, “Cancella
  la riunione genitori-insegnanti”).
label: Disdire un appuntamento
target:
  fields:
    event:
      label: Appuntamento
      description: Identificativo dell'appuntamento da calendar_events, ad es. t3.
    all:
      label: Tutta la serie
      description: Per gli appuntamenti ricorrenti usa "yes" solo se l'utente vuole esplicitamente disdire tutta la serie;
        altrimenti vuoto.
---
# Disdire un appuntamento

- Prima trovalo con `calendar_events`, con il periodo e il termine di ricerca richiesti ("domani", "medico").
- Esattamente un risultato: inserisci il suo identificativo come `event`. Più risultati: chiedi in breve quale. Nessuno: dillo senza altre domande.
- Mira chiede prima di eliminare ("Disdico…?"). Concludi con `thread_confirm` solo dopo un sì.
- Per una serie ricorrente disdici solo quella volta, a meno che l'utente chieda esplicitamente tutta la serie.
