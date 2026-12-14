---
description: Departures from a stop or station (“When is the next train?”, “When is the next bus?”, “When
  is the next train to Stuttgart?”, “Is the S-Bahn delayed?”).
label: Departures
settings:
  haltestelle:
    label: Stop or station
    description: The home's stop, written as the transport network or railway names it in its app/timetable, e.g.
      "Karlsruhe Hbf", "Oldenburg(Oldb) Pulverturm", or "Durlach Bahnhof".
  verbund:
    label: Transport network
    description: For trams/buses, the network abbreviation recognized by the journey planner, e.g. VBN (Bremen/Oldenburg),
      KVV, MVV, VRR, VBB, or RMV. Empty means railway trains only.
tools:
  abfahrten:
    description: 'Next departures at a stop: transport type, line, destination, minutes until departure, time, delay,
      cancellation, and platform; trains also include intermediate stops and delay reasons. At most 20.


      Costs one request to dbf.finalrewind.org.'
    args:
      haltestelle: Another stop, using the transport network's exact name. Empty uses the home's stop.
      richtung: Keep departures whose destination/intermediate stops contain this text (e.g. Stuttgart, ZOB). Empty
        means all.
---
# Public transport

Get departures with `fahrplan__abfahrten`. With no arguments it uses the home's stop. Pass another requested stop as `haltestelle`; pass a requested destination ("to Stuttgart", "towards the central bus station") as `richtung`.

Each departure has `art` (bus, tram, ICE…), `linie`, `ziel`, `in_minuten`, `uhrzeit` (scheduled time), `verspaetung` (minutes; absent without real-time data), `ausfall` (only for cancellations), and `gleis`. Trains also include `ueber` (intermediate stops) and `hinweise` (delay reasons). If `hinweis` is present, relay it.

Answer as follows:
- **"When is the next…?"** Give the next matching departure with line, destination, and minutes until departure; use the time if at least an hour away. Include delays ("The 314 towards the central bus station leaves in three minutes, five minutes later than scheduled."). Give the following two or three on request.
- **Cancellation or delay:** mention it first, with a reason if supplied.
- **Tool error** (stop not found, unknown transport network, service unavailable): briefly state the reported problem; never invent departures.
- State only what the tool returns.
