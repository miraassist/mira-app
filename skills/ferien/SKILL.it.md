---
description: Vacanze scolastiche e giorni festivi nel tuo Land tedesco (“Quando sono le prossime vacanze
  scolastiche?”, “Lunedì è festivo?”, “Quanto durano le vacanze d'autunno?”).
label: Vacanze scolastiche e festivi
settings:
  bundesland:
    label: Land federale
    description: La sigla del tuo Land tedesco, ad es. BW, BY, NW o HE.
---
# Vacanze scolastiche e festivi

Leggi entrambi con `web_page` come JSON. Land: {{bundesland}}.

- **Vacanze scolastiche:** `https://openholidaysapi.org/SchoolHolidays?countryIsoCode=DE&subdivisionCode=DE-{{bundesland}}&validFrom=VON&validTo=BIS&languageIsoCode=DE`, sostituendo `VON` e `BIS` con date YYYY-MM-DD, di solito da oggi a un anno avanti. Ogni voce ha `startDate`, `endDate` (l'ultimo giorno di vacanza) e `name` (`text`). Possono comparire anche singoli festivi come il giorno della Riforma; le vacanze scolastiche sono voci di più giorni o con "ferien" nel nome.
- **Giorni festivi:** `https://feiertage-api.de/api/?jahr=JJJJ&nur_land={{bundesland}}`. Restituisce i festivi legali dell'anno con nome e `datum`.

Rispondi così:
- **"Quando sono le prossime vacanze scolastiche?"** Indica il nome e la prima e l'ultima data, con i giorni della settimana ("Le vacanze d'autunno vanno da lunedì 26 a venerdì 30 ottobre"). Se sono già in corso, di' quando finiscono.
- **"Lunedì è festivo?"** Rispondi sì con il suo nome, oppure no. Ricava la data partendo da quella di oggi.
- Indica solo le date restituite dalla richiesta. Calcola eventuali ponti solo se te lo chiedono.
