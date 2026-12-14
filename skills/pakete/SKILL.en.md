---
description: 'Parcels: which parcel is arriving when, based on the delivery companies'' shipping emails
  (“When will my parcel arrive?”, “Is anything arriving today?”).'
label: Parcels
mail:
  extract: 'These emails come from carriers and shops. Relevant emails announce a shipment to the recipient or report
    its status (dispatched, in transit, arriving today, delivered, left at a location, ready for collection, cancelled,
    returned to sender). Exclude advertising, invoices, review requests, surveys, and parcels the recipient sent
    themselves. Title: "Parcel from <shop or sender>", with contents when specified ("Parcel from Amazon: printer
    cartridges"); describe goods briefly, at most five words, never "1 item" or a number. For collection, "Parcel
    from <shop> ready for collection". If the shop is unknown, name the carrier ("Parcel via DHL"). keys includes
    every shipment/order identifier: tracking number, order number, shop shipment ID; not customer, invoice, or
    phone numbers. Status announced/dispatched/in transit/arriving today/ready for collection maps to scheduled;
    delivered/left at a location (including "will be left at the requested location")/collected maps to done; cancelled/returned
    to sender maps to cancelled. Day/time: promised delivery date and any window (start/end). For ranges ("in 1–2
    working days", "Wednesday to Friday"), use the first day, all-day. Without a delivery date (e.g. "dispatched"),
    leave day empty; dispatch date is not delivery date. Ready for collection uses email date, all-day; delivered/left
    uses email date. location is only a pickup point with its address; otherwise empty. A drop-off location belongs
    in details. details uses one "Label: value" per line, only "Carrier", "Tracking number", "Order number", "Drop-off
    location", "Collect by". Never include recipient names/addresses, opening hours, pickup codes, PINs, passwords,
    or links.'
---
# Parcels

Shipping emails become entries in calendars beginning with "Pakete": "Pakete" is household-wide, "Pakete <Name>" belongs to a person. Each entry is a parcel: its title gives shop and contents, its date/time window gives arrival, and its location gives a collection point. A leading ● and `done` status in the description mean delivered; do not speak the symbol.

For parcel questions ("When will my parcel arrive?", "Anything arriving today?", "Has the Amazon parcel arrived?"), use `calendar_events` to read "Pakete" and the speaker's personal parcel calendar if present, starting today. Never read other people's parcel calendars.

- Give day, time window ("between ten and twelve"), shop, and contents.
- For collection: where it is and the collection deadline. Never give a pickup code, even on request; it is in the email and carrier app.
- If nothing is recorded, say so. Mira knows only parcels announced by email.
- A `done` parcel is delivered; say that instead of announcing its arrival as upcoming.
