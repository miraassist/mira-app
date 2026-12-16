# Supermarket offers (skill `angebote`) – Spec

Status 2026-12-16: decided (decisions 1 to 4 and 11 by the maintainer, 5 to 10 taken while writing); steps 1 to 4
built. Scenarios: [angebote.feature](angebote.feature) (AN-01 to AN-09); evals `angebote-*` in `evals/scenarios`.

## Goal

"Ist Kaffee gerade bei Lidl oder Aldi im Angebot?", "Was gibt's nächste Woche bei Aldi an Obst?", "Wo gibt es diese
Woche Butter günstig?": Mira says which offers of the user's Lidl and Aldi Süd match, with price, the price before and
when the offer holds. "Was ist bei Lidl im Angebot?" alone is too broad to say aloud (a week has 60 to 200 offers per
market): Mira asks what the user looks for.

## The building blocks it hangs on

- **Home Assistant integrations**, not a source of Mira's own ("Do not rebuild what Home Assistant offers"): Lidl
  Weekly Offers (`lidl`, [FaserF/ha-lidl](https://github.com/FaserF/ha-lidl)) and ALDI/Hofer Weekly Offers (`aldi`,
  [FaserF/ha-aldi](https://github.com/FaserF/ha-aldi)), both custom integrations through the Marketplace (HACS), by
  the same maintainer, maintained (commits on 2026-12-15 and 2026-12-16). They read the chains' app and brochure
  backends, which are not public interfaces: when a chain changes them, the integration breaks and is repaired there,
  not in Mira. Neither needs an account for the offers; Lidl asks for a store.
- **A skill with a Starlark tool** ([API tools](api-tools.md)) that reads their sensors with the module `ha`
  (its decision 24, built for this skill). The offers are in a sensor's attribute `discounts` (up to 100 KB per
  sensor); Home Assistant's `GetLiveContext` shows the model only the state (the number of offers) and a fixed set of
  attributes, so the model cannot read them with Home Assistant's tools (checked 2026-12-16 in Home Assistant
  2026.12.0, `components/homeassistant/llm.py`, `interesting_attributes`).

Not chosen: a price comparison through Google Shopping (tried 2026-12-16 with SerpApi: for three of four products its
lowest price was 5 % to more than 100 % above idealo's, so "the cheapest price" would be wrong); the product filters of
ha-aldi (keywords set beforehand in the integration's options, which Home Assistant's tools could read, but only those
words and only for Aldi).

## What the integrations give (checked on the test HA, 2026-12-16)

Lidl 1.3.1 with a store in Munich, without a Lidl Plus login; ALDI 1.2.0 with "ALDI SÜD & NORD"; week 51 (Monday
14 December).

| Sensor (unique id) | Offers | What one offer has |
|---|---|---|
| Lidl, offers (`lidl_<store>`) | 68 | `title`, `brand`, `price` ("9.89 €"), `old_price`, `discount` ("-50%¹⁾"), `packaging` (quantity, the normal price and the price per kg on lines), `price_per_unit`, `start_date`, `end_date` (ISO days), `category` ("Store") |
| Lidl, preview (`lidl_<store>_preview`) | 13 | the same; the offers starting in the next days (here 17 to 19 December), not a whole next week |
| Aldi Süd, this week (`aldi_sued_<region>_current`) | 206 | `product` (brand and name), `price` ("1.69"), `base_price` (origin, quantity, "(orig: 1.99)"), `category` ("Obst - Zitrusfrüchte"); no day per offer |
| Aldi Süd, next week (`aldi_sued_<region>_next`) | 0 | Aldi publishes them only a few days before the week (ha-aldi's README) |
| Aldi Süd, the week after (`…_preview`) | 0 | as next week |
| Aldi Nord (`aldi_nord_<region>_…`) | 261 / 231 | unusable: many prices 0.00 or 0.25, names like "Trocken", 196 of 231 next week without a name |

The sensors' state is the number of offers; `unknown` or `unavailable` while the integration cannot read its source.

## Decisions

### By the maintainer (2026-12-16)

| # | Question | Decision |
|---|---|---|
| 1 | Where the offers come from | The Home Assistant integrations of Lidl and Aldi (above); they look maintained, and both are by the same maintainer |
| 2 | How the skill reads them | The module `ha` for Starlark tools (1A): `ha.entities` and `ha.state` ([API tools](api-tools.md), decision 24), a building block other skills can use. Not chosen: a Go tool of Mira's for offers only (B); ha-aldi's product filters only (C) |
| 3 | Who finds the matching offers | The model names several search words ("Kaffee, Bohnen, Espresso, Lavazza, Jacobs"), the code filters the lists by them (2A). Not chosen: all titles to the model (B), about 6,000 tokens per question |
| 4 | Aldi Nord | Left out while its data is this poor (3A): the skill says it knows Lidl and Aldi Süd |
| 11 | Only exposed sensors (added the same day, A) | The skill reads only offer sensors the owner exposed to Assist; `ha` sees no other ([API tools](api-tools.md), decision 24). Home Assistant does not expose these sensors by itself, so setting the skill up means exposing them; the skill's text has Mira say so when nothing is to be seen |

### Taken while writing (2026-12-16, following from 1 to 4)

| # | Question | Decision |
|---|---|---|
| 5 | Which sensor is which | By its unique id (above), not its entity id, which the user may rename: `lidl_<store>` and `lidl_<store>_preview` of the integration `lidl`; `aldi_sued_<region>_current`, `_next`, `_preview` of `aldi`. Other sensors of the two (coupons, receipts, recipes, filters, Aldi Nord) are not read |
| 6 | The week | `diese` (this week, Monday to Sunday) and `naechste`. Lidl: from both sensors the offers whose `start_date` to `end_date` touches that week. Aldi Süd: the sensor `_current` for this week, `_next` for the next; it has no day per offer |
| 7 | A match | A search word is in the offer's name, brand or category, case ignored (`Kaffee` finds "Kaffeepads", `Bio` finds "Bio-Karotten"). At least one word, at most 8; at most 15 hits per market, in the sensor's order; how many matched in all goes along |
| 8 | What a hit says | market (Lidl with its store), name, price, the quantity; Lidl also brand, `statt` (its `old_price`), the normal price (from `packaging`), the discount, the price per unit, from and to; Aldi Süd also `statt` (the price after "orig:" when it differs from the price) and the category. Lidl has two prices before (`old_price` 19.99 € and "Normalpreis: 12.88" for the same coffee): both go along, the skill has Mira say the normal price. The footnote marks of Lidl's discount ("¹⁾") are left out, as nobody can say them |
| 9 | A market without offers for that week | The answer says so per market: no sensor (the integration not set up, or its offer sensors not exposed to Assist; Aldi Süd's sensor of that week not exposed), not readable (its state `unknown` or `unavailable`, or `ha.state` failed), or no offers published yet (Aldi's next week); the skill has Mira say it, not "nothing on offer" |
| 10 | The broad question | "Was ist bei Lidl im Angebot?" without a product: Mira asks what the user looks for (a product, or a kind such as fruit or coffee), and does not read 60 offers. The skill's text says so; the tool needs at least one word |

## What it does, step by step

1. The model calls `angebote__suche(begriffe, woche = "diese", markt = "")` with the words and, when the user names
   it, the week and the market (`lidl`, `aldi`, or empty for both).
2. The tool lists the entities of `lidl` and `aldi` exposed to Assist (`ha.entities`, from Mira's copy of the
   registry: no call) and picks the sensors by decision 5.
3. For each sensor of the market and week it reads the state (`ha.state`, one `GET /api/states/<entity>` each): for
   this week Lidl's two and Aldi Süd's `_current`, at most three reads.
4. It filters the offers by the words (decision 7) and returns per market the hits (decision 8), the number of
   matches, and what is missing (decision 9).
5. The model says the hits in its words: price with two decimals, the price before, and from when (Lidl).

**Fails:** an empty list of words, more than 8, or a week or market it does not know → the tool's error naming the
value. A sensor that cannot be read → that market's note "nicht lesbar" with the error, one log line of `ha.state`;
the other market still answers. Neither integration set up, or nothing of them exposed → the answer says so, and the skill
has Mira say that the integrations must be set up in Home Assistant (with their names) and their offer sensors exposed
to Assist (decision 11). Each failure is a line the model reads, never an
empty answer.

## What it costs

At most three `GET /api/states/<entity>` to Home Assistant per question (no call to Lidl or Aldi: the integrations
fetch once a day on their own), up to 100 KB each, filtered in the tool; the turn waits for them (milliseconds on the
test HA). The answer grows with the hits, at most 15 per market. Nothing stored.

## Example dialogues

- **A product, both markets:** "Ist Kaffee gerade bei Lidl oder Aldi im Angebot?" → `angebote__suche(begriffe:
  [Kaffee, Bohnen, Espresso, Lavazza, Jacobs, Tchibo])` → "Bei Lidl gibt es Lavazza ganze Bohnen, ein Kilo für 9,89
  Euro statt 12,88, ab morgen bis Samstag. Bei Aldi Süd ist diese Woche kein Kaffee im Angebot."
- **A kind, next week:** "Was gibt's nächste Woche bei Aldi an Obst?" → `angebote__suche(begriffe: [Obst, Äpfel,
  Bananen, Orangen, Trauben, Beeren], woche: naechste, markt: aldi)` → names the fruit with prices; when Aldi has not
  published the week yet: "Aldi hat die Angebote für nächste Woche noch nicht veröffentlicht; meist kommen sie ein paar
  Tage vorher."
- **Asking back:** "Was ist bei Lidl im Angebot?" → no call; "Wonach suchst du? Ich kann dir sagen, ob etwas
  Bestimmtes im Angebot ist, etwa Kaffee oder Obst." → "Fleisch" → `angebote__suche(begriffe: [Fleisch, Hähnchen,
  Rind, Schwein, Hack], markt: lidl)`.
- **Nothing found:** "Ist Nutella bei Aldi im Angebot?" → `angebote__suche(begriffe: [Nutella, Nuss-Nougat], markt:
  aldi)` → "Nein, Nutella ist diese Woche bei Aldi Süd nicht im Angebot."
- **Not set up:** "Ist Butter im Angebot?" without either integration, or with their sensors not exposed → "Dafür
  müssen in Home Assistant die Integrationen für Lidl oder Aldi eingerichtet und ihre Angebote für Assist freigegeben
  sein."
- **Aldi Nord asked for:** "Was hat Aldi Nord im Angebot?" → "Aldi Nord kann ich noch nicht lesen, nur Lidl und Aldi
  Süd."

## Tests

- **Unit (Go):** the tool with a reader that answers like Home Assistant (AN-01 to AN-09); the module `ha` itself
  ([API tools](api-tools.md), SL-31 to SL-34).
- **Fakes in the test HA:** `testenv/lidl_fake` and `testenv/aldi_fake`, mounted as the integrations `lidl` and
  `aldi` with fixed offers whose days follow the week the test HA runs in ([Fake devices](fake-devices.md)), so the
  evals give the same answer every week; `testha up` exposes the offer sensors to Assist.
- **Evals** (`evals/scenarios`): `angebote-kaffee` (both markets, one hit at Lidl), `angebote-naechste-woche` (Aldi
  next week, fruit), `angebote-rueckfrage` (the broad question asks back), `angebote-nicht-im-angebot` (no hit).

## Steps

1. **The module `ha`** ([API tools](api-tools.md), decision 24, step 11). SL-31 to SL-34.
2. **The fakes `lidl` and `aldi`** in the test HA ([Fake devices](fake-devices.md)).
3. **The skill `angebote`**: `skills/angebote` with `SKILL.md` (German, English, Italian) and `tools.star` with
   `suche`. AN-01 to AN-09.
4. **The evals** above, one run each.
