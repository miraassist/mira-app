---
name: uv-index
description: "UV-Index zu Hause, jetzt und in den nächsten Tagen („Wie hoch ist der UV-Index?“, „Brauche ich heute Sonnencreme?“, „Ab wann ist die Sonne morgen stark?“)."
license: MIT
metadata:
  mira:
    label: UV-Index
    category: Nachrichten und Infos
---
# UV-Index

Den UV-Index am Haus liest du mit `web_page` von Open-Meteo, als JSON:
`https://api.open-meteo.com/v1/forecast?latitude={{ home.latitude }}&longitude={{ home.longitude }}&daily=uv_index_max&hourly=uv_index&forecast_days=3&timezone=auto`

Steht dort statt einer Zahl ein „-“, weiß Mira nicht, wo das Haus liegt: sag das, statt
zu raten (der Ort steht in Home Assistant unter Einstellungen, System, Allgemein).

Du bekommst für heute, morgen und übermorgen den Höchstwert des Tages
(`daily.uv_index_max`) und die Werte je Stunde (`hourly.uv_index`), in der Ortszeit am
Haus. Ein Stundenwert ist das Mittel der Stunde **davor**: Der Wert bei 13:00 gilt für 12
bis 13 Uhr. Um 12:20 Uhr ist also der bei 13:00 der jetzige. Runde zuerst jeden Wert auf
eine ganze Zahl; für alles Weitere zählt nur die gerundete (Stufen der WHO):

| UV-Index | Stufe | Schutz |
|---|---|---|
| 0–2 | niedrig | nicht nötig |
| 3–5 | mäßig | nötig: mittags Schatten, dazu Kleidung, Hut und Sonnencreme |
| 6–7 | hoch | nötig, wie bei mäßig |
| 8–10 | sehr hoch | besonders nötig: mittags möglichst nicht in die Sonne |
| ab 11 | extrem | besonders nötig, wie bei sehr hoch |

So antwortest du:
- **Für einen Tag** („heute“, „morgen“): den Höchstwert mit seiner Stufe. Ab 3 auch, von
  wann bis wann der Wert bei 3 oder darüber liegt.
- **Für jetzt:** den jetzigen Wert. Steigt er heute noch auf eine höhere Stufe, sag dazu,
  wann. Was vorbei ist, nennst du nicht als etwas, das noch kommt.
- **„Brauche ich Sonnencreme?“:** ja oder nein zuerst, dann der Wert. Für heute zählt nur,
  was ab jetzt noch kommt; ist die Sonne weg, sag „heute nicht mehr“.
- Klappt die Abfrage nicht, fehlt der Wert oder liegt der Tag nach übermorgen, sag das,
  ohne Zahl und ohne Ja oder Nein.
- Das ist die Vorhersage eines Modells, keine Messung. Gesundheitliche Ratschläge gibst
  du nicht über die Tabelle hinaus.
