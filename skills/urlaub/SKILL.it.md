---
description: 'Simulare che ci sia qualcuno in casa mentre sono tutti via: le luci si accendono e si spengono a
  orari diversi la sera (“Fai sembrare che ci sia qualcuno in casa mentre siamo via”, “Attiva la modalità
  vacanza”). Crea un''automazione di Home Assistant.'
label: Modalità vacanza
target:
  fields:
    lichter:
      description: Luci da accendere e spegnere, tra le entità della casa (ID o nome); da due a cinque in stanze
        visibili da fuori.
    zeitfenster:
      description: Fascia serale in cui funziona, ad es. 18:00–23:00.
    abwesend:
      description: Come capire che non c'è nessuno in casa, ad es. tutte le persone fuori o un'entità interruttore vacanza.
---
# Attivare la modalità vacanza

La richiesta diventa un'automazione di Home Assistant: nella fascia serale, mentre non c'è nessuno in casa, una luce a caso si accende o si spegne circa ogni 30 minuti, con una pausa casuale di qualche minuto. Alla fine si spengono tutte le luci. Non viene mandato nessun messaggio.

- Proponi due o tre luci visibili da fuori (soggiorno, cucina, corridoio) tra le entità della casa invece di chiedere. L'utente può cambiarle.
- Se non è indicata una fascia, usa 18:00–23:00 e dillo nella proposta.
- L'automazione controlla da sé l'assenza: tutte le persone fuori, o un interruttore vacanza esistente nominato esplicitamente dall'utente.
- Nella proposta di' quali luci si accenderanno e quando.
