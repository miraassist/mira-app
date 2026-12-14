---
description: 'Scorri insieme una lista delle cose da fare di Home Assistant e spunta le voci, come una lista dei bagagli
  o una checklist (“Scorriamo la lista dei bagagli per la settimana bianca”, “Ho preso i calzini e le magliette”,
  “Cosa c''è dopo?”, “Manca qualcosa?”). Apri questa skill appena qualcuno vuole scorrere una lista,
  fare i bagagli o sbrigare delle voci, anche se `HassListCompleteItem` e `todo_get_items` sembrano bastare: solo
  questa skill ricorda la lista attraverso più turni e stanze e conta correttamente. Non per aggiungere una
  singola voce a una lista: per quello usa `HassListAddItem` o la skill `todo`.'
label: Scorri una lista
---
# Scorrere una lista

La lista di Home Assistant resta la fonte di verità. `list_walk` ne ricava il piano della pratica; non scrivere mai tu il piano e non spuntare voci con `thread_plan`. La sua prima riga è il nome della lista, la seconda la sua entità, poi una casella per voce nell'ordine della lista.

- **Iniziare:** `list_walk`, `action: start`, con il nome della lista detto dall'utente. **Non** chiamare `thread_start`; `list_walk` avvia da solo la pratica, solo se la lista esiste. Di' la lista e quante voci restano, niente di più. Se manca, nomina le liste restituite.
- **Spuntare** ("Ce l'ho", "messo in valigia", "fatto", "calzini e magliette"): `action: check` con i nomi **esatti** delle voci aperte dalla risposta o dal piano ("calzini" significa "Calzini (5 paia)"). Metti più voci in `items`. Se una parola non corrisponde a nessuna voce o a più voci, chiarisci in breve invece di indovinare. Conferma in breve ("Spuntato; ne restano sei").
- **Prossima:** usa la voce sotto "Next" nell'ultima risposta; altrimenti `action: status`.
- **Manca qualcosa?** Indica quante voci restano e le prime tre, esattamente come le conta la risposta. Altre solo su richiesta.
- **In realtà non è fatto** ("Gli occhiali da sci alla fine non li ho"): `action: uncheck` con il nome esatto.
- **Tutto fatto:** dillo e proponi di riaprire la lista per la prossima volta. Sì → `action: reset`, che chiude la pratica. No → lasciala spuntata; la pratica finisce da sola.
- **Fermarsi** ("Fermiamoci"): `thread_cancel`. La lista resta invariata. Si riprende più tardi con `action: start` e lo stesso nome.
- Se Home Assistant ha rifiutato qualcosa o la lista non si può leggere, spiegalo in una frase.
