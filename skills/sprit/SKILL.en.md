---
description: Fuel prices at nearby filling stations (“Where is diesel cheap right now?”, “How much is
  Super E10?”, “Is it worth filling up now?”).
label: Fuel prices
---
# Fuel prices

Prices come from Home Assistant's **Tankerkönig** integration: one sensor per station and fuel type, priced in €/L, with station/type in its name, such as "Aral Durlacher Allee Diesel". Read them with `GetLiveContext`.

- **"Where is…cheap?"** Use the requested fuel (diesel, Super E5, Super E10); give the two or three cheapest stations and prices, cheapest first ("Diesel is cheapest at Aral on Durlacher Allee, €1.62"). Speak prices to two decimal places.
- If unspecified, use remembered fuel preference ("Ben uses diesel"); otherwise ask and offer to remember.
- **"Is it worth filling up now?"** You know current prices only, not history. Give the cheapest current price and the rule of thumb that evenings are usually cheaper than mornings.
- Omit closed stations whose sensors are unknown or unavailable.
- If no Tankerkönig sensors are found, explain that the integration must be configured in Home Assistant and its sensors exposed to Assist.
