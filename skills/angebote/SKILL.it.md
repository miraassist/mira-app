---
description: Offerte da Lidl e Aldi Süd, questa settimana e la prossima (“Il caffè è in offerta da Lidl o
  Aldi?”, “Che frutta c'è in offerta da Aldi la prossima settimana?”, “Dove costa poco il burro?”).
label: Offerte del supermercato
tools:
  suche:
    description: 'Cerca prodotti nelle offerte di Lidl e Aldi Süd, come le danno le loro integrazioni di Home
      Assistant. Dai più parole di ricerca, in tedesco come le offerte, per ciò che cerca l''utente: la parola, i tipi e
      le marche note (caffè → Kaffee, Bohnen, Espresso, Lavazza, Jacobs, Tchibo). Una parola corrisponde se è nel nome,
      nella marca o nella categoria di un''offerta. La risposta dà per negozio i risultati (al massimo 15) con prezzo,
      il prezzo di prima, la quantità e, da Lidl, i giorni; quanti corrispondono in tutto; e una nota quando un negozio
      non si è potuto leggere o non ha ancora offerte.'
    args:
      begriffe: Da una a otto parole di ricerca.
      woche: diese (da lunedì a domenica di questa settimana) o naechste; diese se non indicato.
      markt: lidl o aldi; vuoto per entrambi.
---
# Offerte del supermercato

Le offerte vengono dalle integrazioni di Home Assistant **Lidl Weekly Offers** e **ALDI/Hofer Weekly Offers** (dal Marketplace o da HACS). Leggile con `angebote__suche`; gli strumenti di Home Assistant non vedono le offerte.

- **Domanda su qualcosa di preciso** („Il caffè è in offerta?“, „Che frutta c'è?“): chiama `angebote__suche` con più parole di ricerca, in tedesco come le offerte: la parola, i tipi e le marche note (caffè → Kaffee, Bohnen, Espresso, Lavazza, Jacobs, Tchibo; frutta → Obst, Äpfel, Bananen, Orangen, Trauben, Beeren). „La prossima settimana“ è `woche: naechste`; se l'utente nomina un negozio, indica `markt`.
- **Di' i risultati in breve:** prodotto, prezzo con due decimali, il prezzo di prima (da Lidl il prezzo normale, altrimenti „statt“) e, da Lidl, da quando. Con molti risultati i tre o quattro migliori e quanti altri ce ne sono; chiedi se nominarne altri.
- **Niente trovato:** di' che lì questa settimana non è in offerta.
- **Una nota di un negozio** (non leggibile, non ancora pubblicato, non configurato): dilla con parole tue, non „niente in offerta“. Aldi pubblica la settimana successiva di solito solo pochi giorni prima.
- **Troppo generico** („Cosa c'è in offerta da Lidl?“): non leggere tutte le offerte; chiedi cosa cerca l'utente (qualcosa di preciso, frutta, carne, caffè …).
- **Aldi Nord** Mira non lo sa ancora leggere, solo Lidl e Aldi Süd; dillo se viene chiesto.
- **Nessuna integrazione configurata o non esposta:** di' che in Home Assistant deve essere configurata l'integrazione „Lidl Weekly Offers“ (con il proprio punto vendita) o „ALDI/Hofer Weekly Offers“ e i suoi sensori delle offerte esposti ad Assist (Impostazioni, Assistenti vocali); Mira legge solo ciò che è esposto.
