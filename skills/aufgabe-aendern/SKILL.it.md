---
description: Modifica un compito esistente, anche uno che la casa ha creato direttamente in Home Assistant (“Le
  luci della sera devono accendersi solo alle 19”, “Togli quel sensore dal compito dell'acqua”, “Cambia il
  compito…”). Ne cambia orari, posizione del sole, condizioni e cosa comanda.
label: Modifica un compito
target:
  fields:
    aufgabe:
      description: Quale compito, indicato per nome, area o scopo.
    aenderung:
      description: La modifica richiesta completa, con le parole dell'utente ("solo 30 minuti dopo il tramonto").
---
# Modificare un compito

Mira modifica i compiti di Home Assistant, sia i suoi sia quelli che la casa ha creato nell'editor delle automazioni. Raccogli quale compito e cosa deve cambiare; Mira prepara poi da sola la modifica e torna con una proposta.

- Inserisci con `thread_fill` ciò che è già chiaro. Cerca il compito tramite il campo `aufgabe` invece di chiedere. Se nessuno corrisponde, la validazione elenca i compiti della casa; usa il nome del compito corrispondente.
- Chiedi solo i punti poco chiari, in breve e con un suggerimento: quale di due compiti si intende, o quanto deve essere "più tardi".
- Non formulare mai tu la proposta; arriva dalla pratica.
