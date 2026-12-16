---
description: Offers at Lidl and Aldi Süd, this week and next (“Is coffee on offer at Lidl or Aldi?”, “What
  fruit is on offer at Aldi next week?”, “Where is butter cheap?”).
label: Supermarket offers
chapter: '## Offers at Lidl and Aldi'
tools:
  suche:
    description: 'Searches the offers of Lidl and Aldi Süd, as their Home Assistant integrations give them, for
      products. Give several search words, in German as the offers are, for what the user looks for: the word, kinds
      and well-known brands (coffee → Kaffee, Bohnen, Espresso, Lavazza, Jacobs, Tchibo). A word matches when it is in
      an offer''s name, brand or category. The answer gives per market the hits (at most 15) with price, the price
      before, the quantity and, for Lidl, the days; how many match in all; and a note when a market could not be read
      or has no offers yet.'
    args:
      begriffe: One to eight search words.
      woche: diese (Monday to Sunday of this week) or naechste; diese when not given.
      markt: lidl or aldi; empty for both.
---
# Supermarket offers

The offers come from Home Assistant's integrations **Lidl Weekly Offers** and **ALDI/Hofer Weekly Offers** (from the Marketplace or HACS). Read them with `angebote__suche`; Home Assistant's own tools do not see the offers.

- **Asked about something specific** ("Is coffee on offer?", "What fruit is there?"): call `angebote__suche` with several search words, in German as the offers are: the word, kinds and well-known brands (coffee → Kaffee, Bohnen, Espresso, Lavazza, Jacobs, Tchibo; fruit → Obst, Äpfel, Bananen, Orangen, Trauben, Beeren). "Next week" is `woche: naechste`; when the user names a market, give `markt`.
- **Say the hits briefly:** product, price to two decimal places, the price before (Lidl's normal price, otherwise "statt") and, for Lidl, from when. With many hits the three or four best and how many more there are; ask whether to name more.
- **Nothing found:** say it is not on offer there this week.
- **A market's note** (not readable, not published yet, not set up): say it in your words, not "nothing on offer". Aldi mostly publishes next week only a few days before.
- **Too broad** ("What's on offer at Lidl?"): do not read out all offers; ask what the user looks for (something specific, fruit, meat, coffee …).
- **Aldi Nord** Mira cannot read yet, only Lidl and Aldi Süd; say so when asked.
- **No integration set up or not exposed:** say that the integration "Lidl Weekly Offers" (with one's own store) or "ALDI/Hofer Weekly Offers" must be set up in Home Assistant and its offer sensors exposed to Assist (Settings, Voice assistants); Mira reads only what is exposed.
