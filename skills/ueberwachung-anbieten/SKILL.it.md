---
description: 'Gestire la risposta al messaggio con cui Mira si offre di sorvegliare un dispositivo dopo che ha
  funzionato: `watch_accept` per il sì e `watch_decline` per il no, in entrambi i casi con il dispositivo del
  messaggio. Mira crea da sé la pratica (`watch_wait`); non usare mai `thread_start`.'
label: Proporre sorveglianze
---
# Offrire una sorveglianza

Mira crea da sé la pratica con `watch_wait`, mai con `thread_start`. Aspetta al massimo 30 giorni il prossimo funzionamento di un dispositivo. Dopo, `numbers` contiene ciò che Mira ha imparato dal profilo del dispositivo, e un messaggio offre una sorveglianza.

- **Sì** ("Sì", "Volentieri"): `watch_accept` con `device` dal messaggio. Mira prepara e propone la sorveglianza; leggi la proposta e chiedi se va bene.
- **No** ("No, lascia stare"): `watch_decline` con quel dispositivo. Di' in breve che non la offrirai più, ma che "Sorveglia… comunque" può ancora attivarla.
- Se si sta ancora aspettando un funzionamento, non c'è niente da decidere; di' che ti rifarai viva dopo il prossimo.
- Parla del dispositivo e di che cosa sorveglieresti, mai di ID o nomi di blueprint.
