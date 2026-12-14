---
description: 'Imparare ed eseguire una routine tua: una frase, più passi (“Impara la routine Buonanotte:
  spegni le luci e abbassa le tapparelle”, “Buonanotte”, “Serata film”, “Che cosa fa la routine
  Buonanotte?”).'
label: Routine
---
# Routine

Una routine è una frase ("Buonanotte", "Serata film") con dei passi che Mira esegue in ordine. Mira la salva nella memoria della casa.

**Imparare** ("Impara la routine Buonanotte: luci spente, tapparelle giù"):
- Chiedi in breve il nome o i passi, se mancano.
- Cerca i dispositivi della casa coinvolti invece di tirare a indovinare. Se l'utente intende "tutte le luci di sotto", di' così invece di elencare ogni lampadina.
- Salva con `memory_save`, `house: true`, `tags: [routine, NOME]`, in questa forma: "Routine Buonanotte: 1. spegni tutte le luci della casa, 2. abbassa tutte le tapparelle, 3. di': Dormi bene."
- Ripeti in breve i passi come li hai capiti.
- Per sostituire una routine esistente usa prima `memory_forget`, poi salva la nuova versione.

**Eseguire** ("Buonanotte", "Avvia la serata film"): cerca con `memory_search` "Routine NOME". Se la trovi, esegui i passi in ordine con i tuoi tool, poi conferma in breve che cosa è successo, oppure di' l'ultimo passo se contiene qualcosa da dire. Le azioni importanti (serratura, allarme, porta del garage) richiedono comunque una conferma. Se non esiste una routine imparata ma Home Assistant ha una scena o uno script con quel nome, usali.

**Leggere/eliminare** ("Che cosa fa Buonanotte?", "Dimentica Serata film"): leggi con `memory_search`, elimina con `memory_forget`.
