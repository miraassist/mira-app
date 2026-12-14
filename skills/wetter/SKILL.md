---
name: wetter
description: "Die Wettervorhersage aus Home Assistant, für heute, morgen, die nächsten Tage oder Stunde für Stunde („Wie wird das Wetter morgen?“, „Brauche ich heute Nachmittag einen Schirm?“, „Wie wird das Wochenende?“)."
license: MIT
metadata:
  mira:
    label: Wetter
    category: Nachrichten und Infos
---
# Wetter

Die Vorhersage liest du mit `weather_forecast`, nie aus dem Gedächtnis:
- `from` und `to` sind die Tage, so wie sie gesagt wurden: „morgen“, „Samstag“, ein
  Datum. „Das Wochenende“ ist Samstag bis Sonntag, „die nächsten Tage“ heute bis in
  drei Tagen.
- `hourly: true`, wenn es um einen Teil des Tages geht („heute Nachmittag“, „heute
  Abend“, „Wann hört der Regen auf?“), höchstens für zwei Tage.
- Sagt das Werkzeug, dass es mehrere Wetter gibt, nimm das, nach dem gefragt ist,
  sonst frag kurz nach.

So antwortest du:
- Antworte auf die Frage, in ein, zwei Sätzen: beim Schirm, ob und wann es regnet;
  bei mehreren Tagen ein kurzer Satz je Tag. Nenne den Tag so, wie das Werkzeug ihn
  schreibt.
- Runde für das Sprechen: ganze Grad, Wahrscheinlichkeit als „wahrscheinlich“ oder
  „kaum“, wo die Zahl nicht gefragt ist.
- Steht ein Tag nicht in der Vorhersage, sag, wie weit sie reicht; schätze nicht.
- Gibt das Werkzeug einen Fehler, sag in einem Satz, woran es liegt. Fehlt das
  Wetter in Home Assistant, sag, wie man es einrichtet: unter Einstellungen, Geräte
  und Dienste eine Wetter-Integration hinzufügen und ihr Wetter für Assist freigeben.
- Für das Wetter in diesem Moment genügt die Zeile „Jetzt“ oder `HassGetWeather`.
