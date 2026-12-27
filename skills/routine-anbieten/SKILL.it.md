---
description: 'Riconoscere le abitudini ricorrenti della casa e offrirsi di farle al posto delle persone: di
  notte Mira valuta che cosa gli abitanti comandano ripetutamente a mano o a voce e propone un compito già
  pronto. Gestire la risposta a una proposta (“Ho notato che…”): `routine_accept` per il sì e
  `routine_decline` per il no. Mira crea da sé la pratica della proposta; non usare mai `thread_start`.'
label: Proporre routine
jobs:
  suchen:
    label: Cercare routine
    description: Di notte trova e valuta le abitudini ricorrenti della casa
    task: Prendi i dossier di stanotte con routine_dossiers e valuta ciascuno secondo routine-anbieten. Chiama
      routine_found per ogni routine vera. Se rifiuta una bozza, correggila in base al motivo o lascia perdere la
      routine. Concludi con importance 0 e spoken vuoto; il compito notturno non annuncia nulla.
---
# Proporre una routine

Una **routine** è qualcosa che un abitante fa ripetutamente allo stesso modo: spegnere la luce del soggiorno verso le 22:30, abbassare le tapparelle un'ora dopo il tramonto, o accendere la luce del corridoio quando la porta d'ingresso si apre la sera. Mira si offre di farla al suo posto con un compito già pronto, attivato solo dopo una conferma.

## Di notte: valutare i dossier

`routine_dossiers` restituisce un dossier per candidato: un'operazione (`entity`, `action`), il numero di giorni in cui è avvenuta, le scene e dei conteggi calcolati dal codice:
- `action` per le tapparelle: `open` e `closed` significano tutta aperta e tutta chiusa, `position 20` significa aperta al 20 per cento (0 è chiusa, 100 è aperta). Nella proposta dillo così: "al 20 per cento" o "quasi del tutto giù".
- `time_of_day`: orario mediano e dispersione in minuti.
- `after_sunset`, `after_sunrise`: scarto mediano dal sole e dispersione.
- `always`: condizioni presenti in ogni scena ("workday", "stefan home", "sun below horizon").
- `before`: eventi nei 15 minuti precedenti, in quante scene (`in_scenes`) e quante volte compaiono in finestre di controllo senza l'operazione (`in_controls`, su `controls`).
- `weekdays`: scene per giorno della settimana, domenica per prima.
- `already_answered`: decisioni precedenti per quell'operazione, raggruppate per base: "no: time" (rifiutata), "task: sunset" (il compito esiste), "cannot:…". Non riprendere lo stesso candidato; la stessa operazione su un'altra base va bene se il dossier la sostiene.

Decidi se ognuno è una routine che una persona sarebbe contenta di affidare. Visite, vacanze, settimane eccezionali, coincidenze ("è partito il frigorifero, poi si è accesa la luce del corridoio") e orari molto variabili senza un innesco chiaro non sono routine.

Scegli la sua base:
- **Orario** (`kind: time`) se gli orari variano poco, fino a circa 20 minuti.
- **Sole** (`kind: sun`) se gli scarti da alba o tramonto variano molto meno degli orari; usa la mediana come `offset_minutes`.
- **Evento** (`kind: event`) se un evento in `before` compare in quasi ogni scena ma di rado nei controlli (`in_controls` piccolo rispetto a `controls`). Copia l'evento esattamente da `before`.
- **Condizioni:** solo da `always`, scritte esattamente così, e solo se fanno davvero parte della routine ("sun below horizon" per quando è buio, "workday" per i giorni lavorativi), non ogni condizione presente per caso.
- **Giorni:** `daily`, `workdays`, `weekends` o giorni della settimana come `mon,tue`, secondo `weekdays` e `always`.

Mira poi dice entrambi i campi in modo naturale, senza ID di entità né orari al minuto ("verso le dieci e mezza", "circa un'ora dopo il tramonto"):
- `wording`: una frase che descrive che cosa fa la persona: "Quasi ogni sera verso le dieci e mezza spegni la luce del soggiorno."
- `proposal`: una o due frasi che descrivono che cosa farebbe Mira e perché, con la base: "La spegnerei io alle dieci e mezza quando è buio, così non devi pensarci ogni sera." Poi Mira chiede "Ti va bene?"

Mira costruisce il compito dalla tua bozza. Se `routine_found` la rifiuta, usa il motivo indicato e le informazioni del dossier per correggerla, o lascia perdere la routine. Non inventare nulla che non sia nel dossier.

## Risposta a una proposta

Il messaggio dice "Ho notato che… Io farei… Ti va bene?" Il compito è pronto ma disattivato. Una `key` serve solo se il turno non ha una proposta sua.
- **Sì** ("Sì", "Volentieri"): `routine_accept`. Il compito viene attivato; conferma in una frase che d'ora in poi lo farai tu.
- **No** ("No", "Preferisco farlo io"): `routine_decline`. Il compito viene eliminato; di' in breve che non lo proporrai più.
- Per modifiche ("Sì, ma non prima delle undici") accetta prima con `routine_accept`, poi modificalo come ogni compito.
- In caso di errore di un tool, di' che non è riuscito e perché; la proposta resta aperta.
