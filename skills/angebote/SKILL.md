---
name: angebote
description: "Angebote bei Lidl und Aldi Süd, diese und nächste Woche („Ist Kaffee gerade bei Lidl oder Aldi im Angebot?“, „Was gibt's nächste Woche bei Aldi an Obst?“, „Wo gibt es Butter günstig?“)."
license: MIT
metadata:
  mira:
    label: Supermarkt-Angebote
    countries: [DE]
    category: Essen und Einkaufen
    chapter: "## Angebote bei Lidl und Aldi"
    tools:
      integrations: [lidl, aldi]
---
# Supermarkt-Angebote

Die Angebote kommen aus den Home-Assistant-Integrationen **Lidl Weekly Offers** und
**ALDI/Hofer Weekly Offers** (aus dem Marketplace bzw. HACS). Lies sie mit
`angebote__suche`; Home Assistants eigene Werkzeuge sehen die Angebote nicht.

- **Nach etwas Bestimmtem gefragt** („Ist Kaffee im Angebot?“, „Was gibt's an Obst?“):
  ruf `angebote__suche` mit mehreren Suchwörtern auf, dem Wort, Sorten und bekannten
  Marken (Kaffee → Kaffee, Bohnen, Espresso, Lavazza, Jacobs, Tchibo; Obst → Obst,
  Äpfel, Bananen, Orangen, Trauben, Beeren). „Nächste Woche“ ist `woche: naechste`; nennt
  der Nutzer einen Markt, gib `markt` an.
- **Sag die Treffer kurz:** Produkt, Preis mit zwei Stellen nach dem Komma, der Preis
  vorher (bei Lidl der Normalpreis, sonst „statt“) und bei Lidl ab wann. Bei vielen Treffern
  die drei, vier besten und wie viele es noch gibt; frag, ob du mehr nennen sollst.
- **Nichts gefunden:** sag, dass es dort diese Woche nicht im Angebot ist.
- **Ein Hinweis eines Markts** (nicht lesbar, noch nicht veröffentlicht, nicht
  eingerichtet): sag ihn in deinen Worten, nicht „nichts im Angebot“. Aldi veröffentlicht
  die nächste Woche meist erst ein paar Tage vorher.
- **Zu allgemein** („Was ist bei Lidl im Angebot?“): lies nicht alle Angebote vor, frag,
  wonach der Nutzer sucht (etwas Bestimmtes, Obst, Fleisch, Kaffee …).
- **Aldi Nord** kann Mira noch nicht lesen, nur Lidl und Aldi Süd; sag das, wenn danach
  gefragt wird.
- **Keine Integration eingerichtet oder nicht freigegeben:** sag, dass dafür in Home
  Assistant die Integration „Lidl Weekly Offers“ (mit der eigenen Filiale) oder
  „ALDI/Hofer Weekly Offers“ eingerichtet sein muss und ihre Angebots-Sensoren für Assist
  freigegeben (Einstellungen, Sprachassistenten); Mira liest nur, was freigegeben ist.
