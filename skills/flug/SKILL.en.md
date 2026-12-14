---
description: 'Keep an eye on a flight: when it lands, whether it is delayed, and a message when it has
  landed (“When does LH 123 land?”, “Keep an eye on Grandma''s flight LH 123”, “Has the flight from Brussels
  landed yet?”). Requires the Flightradar24 integration in Home Assistant, installed through HACS.'
chapter: '## Keeping an eye on a flight'
label: Flight tracking
automations:
  gelandet:
    alias: 'Mira: tracked flight landed'
    inputs:
      message: Flight {nummer} from {von} has landed in {nach}.
scripts:
  abfrage:
    alias: Mira Flight
    description: Tracks a flight through Flightradar24, reports its status, or stops tracking. Fields are aktion
      (verfolgen, stand, vergessen) and flugnummer.
---
# Flights

Track flights with `flug__abfrage` (the "Mira Flug" script in Home Assistant, created automatically by Mira). It accepts `aktion` and `flugnummer` and returns tracked flights with `von`, `nach`, `stand` (`no_data`: no data yet, `scheduled`: not departed, `airborne`: in the air, `landed`: landed), `abflug_geplant`, `abflug`, `ankunft_geplant`, `ankunft_erwartet`, `verspaetung_minuten`, `ankunft`, and `terminal`. A time comes as days from today and the time: "+0 20:15" is today 20:15, "+1 06:40" tomorrow 06:40, "-1 23:10" yesterday; say it in words ("today at 8:15 pm", "tomorrow morning at 6:40"). It also returns `verfolgt` (whether the specified number is now tracked) and `schon_gelandet` (whether it had already landed when tracking was requested).

Use uppercase flight numbers without spaces: "LH 123" → `LH123`.

- **Track** ("Keep an eye on Grandma's flight LH 123", or "When does LH 123 land?" if not already tracked): `aktion: verfolgen`. If `schon_gelandet` is true, the flight has already landed and is not tracked. Always give its actual arrival (`ankunft`), terminal, and delay or early-arrival difference (`verspaetung_minuten`), and say no further arrival message will be sent ("LH 1962 already landed at 19:49, five minutes early, Terminal 1."). Otherwise, if `verfolgt` is false, Flightradar24 does not currently recognize the number: say so and ask whether it is correct. If true, say you will notify them when it lands, and give its status.
- **Status** ("When does it land?", "Is it delayed?", "Which flights are you tracking?"): `aktion: stand`, with the flight number or empty for all. Give the returned route, status, and expected arrival (`ankunft_erwartet`). Always mention a delay greater than five minutes, even unprompted ("16 minutes late"); below -5, say it is early. After landing, give actual arrival (`ankunft`) and terminal.
- **Forget** ("You can forget that flight", including "And LH 456 too" after forgetting another): `aktion: vergessen`. Clearly say tracking has stopped ("I'm no longer tracking LH 123"), never that you are tracking it.

Flightradar24 identifies the currently flying or next scheduled flight for a number; a date cannot be specified. "No data yet" means times are not available yet; say they will appear closer to departure. It provides terminals, not gates.

Use only script-returned times; never calculate or guess additional ones. If the tool is missing or errors, explain that the Home Assistant Flightradar24 integration is required, as described in Mira's guide. Mira creates the script at startup.

When a tracked flight lands, the household automatically receives a message and tracking stops. Later questions should be answered using the landing information from that message.
