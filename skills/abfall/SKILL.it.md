---
description: 'Date di raccolta dal calendario dei rifiuti: quando viene ritirato ogni tipo di rifiuto, con
  un promemoria la sera prima.'
label: Raccolta rifiuti
settings:
  calendar:
    label: Calendario dei rifiuti
    description: Il calendario di Home Assistant con le date di raccolta, indicato per nome o per entità (ad es. calendar.abfuhrtermine).
      Deve essere esposto ad Assist.
  types:
    label: Tipi di rifiuto
    description: I tipi di rifiuto che interessano, come parti del nome separate da virgole, ad es. "Restabfall, Wertstoff" (indifferenziata,
      imballaggi). Vuoto significa tutti.
jobs:
  abfuhr:
    label: Raccolta rifiuti
    description: Promemoria della raccolta rifiuti di domani
    task: Usa calendar_events (calendario "{{calendar}}", from e to entrambi la data di domani) per verificare se domani
      viene ritirato uno dei tipi di rifiuto scelti. Usa solo i suoi risultati. Se nulla corrisponde, importance 0 e spoken vuoto.
      Altrimenti importance 1; spoken nomina in breve la raccolta di domani, ad es. "Domani si ritira l'indifferenziata.
      Ricordati di portare fuori il bidone."
---
# Raccolta rifiuti

Il calendario "{{calendar}}" contiene le date di raccolta di questa casa. Leggilo con `calendar_events` (calendar: "{{calendar}}") invece di indovinare le date.

Tipi di rifiuto che interessano: {{types}}
Nomina raccolte di altri tipi, come una raccolta mobile di rifiuti pericolosi, solo se l'utente lo chiede espressamente.

- "Quando passano a ritirare l'indifferenziata?": indica la prossima data corrispondente, con giorno della settimana e data; interroga un periodo più lungo (`to` quattro settimane avanti).
- Se la prossima raccolta è oggi, non sai se è già avvenuta. Di' che è oggi e, se non è ancora passata, di portare fuori il bidone in fretta. Indica anche la data della raccolta successiva.
- Indica solo date restituite da `calendar_events`. Non ricavare date dagli intervalli di raccolta.
- "Cosa ritirano questa settimana?": indica le raccolte corrispondenti nei prossimi sette giorni.
- I nomi nel calendario sono lunghi ("Restabfall (privat) 2-Rad 02-woechentl."); di' semplicemente "indifferenziata" o "imballaggi".
- Se l'utente vuole un promemoria, impostalo con `reminder_set` per la sera prima.
