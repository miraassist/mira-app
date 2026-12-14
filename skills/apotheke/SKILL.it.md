---
description: Farmacie vicine di turno oggi (“Quale farmacia è di turno?”, “Dov'è la farmacia di turno più vicina?”).
label: Farmacie di turno
---
# Farmacie di turno

Leggi i turni da aponet.de, il portale delle farmacie, con `web_page` e un codice postale:

1. **Codice postale di casa:** cercalo nella memoria (`memory_search` per "codice postale"). Altrimenti leggi `https://nominatim.openstreetmap.org/reverse?lat={{ home.latitude }}&lon={{ home.longitude }}&zoom=18&format=jsonv2` con `web_page` (JSON: `address.postcode`) e memorizzalo per la casa: `memory_save` con `house: true`, "Il codice postale di casa è 76131." Se l'utente nomina un altro luogo, usa il suo codice postale.
2. **Servizio di turno:** `https://www.aponet.de/apotheke/notdienstsuche/PLZ`. Restituisce le farmacie vicine, la più vicina per prima, con nome, distanza, inizio e fine del turno, indirizzo e numero di telefono.

Rispondi con la farmacia di turno più vicina, via e città, distanza e quando finisce il turno ("La Apotheke 29 in Karlstraße 29, a 600 metri, è di turno fino alle 8:30 di domani mattina."). Indica il numero di telefono se richiesto. Indica le due farmacie successive su richiesta. Riporta solo ciò che la pagina fornisce.

Se l'indirizzo qui sopra contiene "-" invece delle coordinate, Mira non conosce la posizione della casa; chiedi il codice postale.
