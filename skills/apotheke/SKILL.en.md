---
description: Nearby pharmacies providing emergency service today (“Which pharmacy is on emergency duty?”,
  “Where is the nearest emergency pharmacy?”).
label: Emergency pharmacies
---
# Emergency pharmacies

Read emergency-duty information from aponet.de, the pharmacies' portal, using `web_page` and a postcode:

1. **Home postcode:** search memory (`memory_search` for "postcode"). Otherwise read `https://nominatim.openstreetmap.org/reverse?lat={{ home.latitude }}&lon={{ home.longitude }}&zoom=18&format=jsonv2` using `web_page` (JSON: `address.postcode`), and remember it for the household: `memory_save` with `house: true`, "The home's postcode is 76131." If the user names another place, use its postcode.
2. **Emergency service:** `https://www.aponet.de/apotheke/notdienstsuche/PLZ`. This returns nearby pharmacies, nearest first, with name, distance, duty start and end, address, and telephone number.

Answer with the nearest pharmacy on duty, street and town, distance, and when its duty ends ("Apotheke 29 at Karlstraße 29, 600 metres away, is on emergency duty until 8:30 tomorrow morning."). Give the phone number if asked. Give the next two pharmacies on request. State only what the page supplies.

If the address above contains "-" instead of coordinates, Mira does not know the home's location; ask for the postcode.
