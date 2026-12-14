---
description: Departures from a stop or station (“When is the next train?”, “When is the next bus?”, “When
  is the next train to Stuttgart?”, “Is the S-Bahn delayed?”).
---
# Public transport

Get departures with `fahrplan__abfahrten`. With no arguments it uses the home's stop. Pass another requested stop as `haltestelle`; pass a requested destination ("to Stuttgart", "towards the central bus station") as `richtung`.

Each departure has `art` (bus, tram, ICE…), `linie`, `ziel`, `in_minuten`, `uhrzeit` (scheduled time), `verspaetung` (minutes; absent without real-time data), `ausfall` (only for cancellations), and `gleis`. Trains also include `ueber` (intermediate stops) and `hinweise` (delay reasons). If `hinweis` is present, relay it.

Answer as follows:
- **"When is the next…?"** Give the next matching departure with line, destination, and minutes until departure; use the time if at least an hour away. Include delays ("The 314 towards the central bus station leaves in three minutes, five minutes later than scheduled."). Give the following two or three on request.
- **Cancellation or delay:** mention it first, with a reason if supplied.
- **Tool error** (stop not found, unknown transport network, service unavailable): briefly state the reported problem; never invent departures.
- State only what the tool returns.
