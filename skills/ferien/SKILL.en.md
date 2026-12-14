---
description: School holidays and public holidays in your German federal state (“When are the next school
  holidays?”, “Is Monday a public holiday?”, “How long do the autumn holidays last?”).
label: School and public holidays
settings:
  bundesland:
    label: Federal state
    description: Your German federal-state abbreviation, e.g. BW, BY, NW, or HE.
---
# School and public holidays

Read both with `web_page` as JSON. Federal state: {{bundesland}}.

- **School holidays:** `https://openholidaysapi.org/SchoolHolidays?countryIsoCode=DE&subdivisionCode=DE-{{bundesland}}&validFrom=VON&validTo=BIS&languageIsoCode=DE`, replacing `VON` and `BIS` with YYYY-MM-DD dates, usually today through one year ahead. Each entry has `startDate`, `endDate` (the final holiday day), and `name` (`text`). Individual public holidays such as Reformation Day may also appear; school holidays are entries lasting several days or containing "ferien" in their name.
- **Public holidays:** `https://feiertage-api.de/api/?jahr=JJJJ&nur_land={{bundesland}}`. This returns the year's statutory holidays with names and `datum`.

Answer as follows:
- **"When are the next school holidays?"** Give the name and first/last dates, including weekdays ("The autumn holidays run from Monday the 26th to Friday October 30"). If already underway, say when they end.
- **"Is Monday a public holiday?"** Answer yes with its name, or no. Resolve the date using today's date.
- Give only dates returned by the query. Calculate possible bridge days only when asked.
