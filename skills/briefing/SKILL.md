---
name: briefing
description: "Morgen- und Abendbriefing – was heute (oder morgen) im Haus ansteht: Wetter, Termine, Müllabfuhr, Pakete, fällige To-dos; Nachrichten nur als zwei Schlagzeilen am Ende. Auch auf Nachfrage („Was steht heute an?“, „Gib mir mein Briefing“). Für mehr Nachrichten ist der Skill nachrichten da."
license: MIT
metadata:
  mira:
    label: Tagesüberblick
    countries: [DE]
    category: Kalender und Alltag
    settings:
      kalender:
        label: Kalender
        description: 'Die Kalender fürs Haus-Briefing, Namen mit Komma, z. B. "Familie, Abfuhrtermine". Auch der Müllkalender gehört hier hinein, wenn das Briefing die Abfuhr nennen soll. Leer heißt alle freigegebenen Kalender, auch persönliche; dann hört das ganze Haus deren Termine.' 
      themen:
        label: Nachrichten-Themen
        description: 'Nachrichten-Themen fürs Morgen-Briefing, mit Komma, z. B. "Deutschland, Fußball". Leer heißt keine Nachrichten.' 
    tools:
      reads: [weather_forecast, calendar_events, todo_due]
    jobs:
      morgen:
        label: Morgen-Briefing
        description: Morgen-Briefing fürs Haus
        uses: [kurioses]
        task: >-
          Stell das Morgen-Briefing für heute zusammen, fürs ganze Haus (es wird
          angesagt, wenn jemand den Raum betritt, oder nebenbei erwähnt). Nur mit
          dem, was die Werkzeuge liefern: ruf briefing__tag mit tag +0 auf, es
          liefert das Wetter und die Termine von heute aus den Kalendern des
          Briefings (auch Müll und Pakete, wenn sie darunter sind);
          nur wenn hier Themen stehen, zwei kurze Schlagzeilen von heute zu:
          {{themen}}; und, wenn du das Werkzeug kurioses__fakt hast, den Fakt des
          Tages: ruf es mit nummer 1 auf. Schlagzeilen zu allgemeinen Themen liest du mit web_page von
          festen Seiten: Nachrichten allgemein https://www.tagesschau.de/,
          Deutschland https://www.tagesschau.de/inland, Welt
          https://www.tagesschau.de/ausland, Wirtschaft
          https://www.tagesschau.de/wirtschaft, Wissen https://www.tagesschau.de/wissen,
          Sport und Fußball https://www.sportschau.de/; nur ein Thema ohne feste Seite
          (ein Verein, eine Person) suchst du mit web_search. Fang mit „Guten Morgen“
          nicht an, das sagt Mira selbst.
          Erwähne nur, was es gibt: keine Termine heißt, Termine kommen gar nicht vor
          (kein „keine Termine“), ebenso Müll. Die Schlagzeilen gehören in den
          gesprochenen Text, als ein Satz am Ende. Den Fakt des Tages sagst du als
          allerletzten Satz, mit „Übrigens:“ oder „Schon gewusst?“ davor, in deinen
          Worten und ohne etwas dazuzutun; meldet das Werkzeug einen Fehler, lass ihn
          weg.
          importance 1, spoken höchstens vier kurze Sätze zum Vorlesen (mit dem Fakt
          fünf), details die Termine mit Uhrzeit, die Schlagzeilen und der Fakt mit
          seiner Quelle, expires_in_hours 6.
        first:
          - { name: morgen, cron: "30 5 * * *" }
      persoenlich:
        label: Persönliches Briefing
        description: Persönliches Morgen-Briefing
        per_person: true
        task: >-
          Persönliches Morgen-Briefing für {{person}}. Vier mögliche Teile, alle nur,
          wenn es sie gibt. Ruf briefing__tag mit tag +0 auf: es liefert die
          Termine von heute aus den eigenen Kalendern von {{person}}, die Pakete, die
          heute kommen (mit Zeitfenster und Shop), und die To-dos, die heute fällig
          oder überfällig sind. Es liefert auch das Wetter und die Termine des Hauses;
          die lässt du hier weg. Und zwei kurze
          Schlagzeilen von heute zu Themen, für die sich {{person}} laut dem, was du
          über sie weißt (unten), interessiert: zu allgemeinen Themen mit web_page von
          den festen Seiten (Deutschland https://www.tagesschau.de/inland, Welt
          https://www.tagesschau.de/ausland, Wirtschaft
          https://www.tagesschau.de/wirtschaft, Wissen https://www.tagesschau.de/wissen,
          Sport https://www.sportschau.de/), zu einem Thema ohne feste Seite (ein
          Verein, eine Person) mit web_search. Kein Wetter,
          kein Müll, keine Themen des Hauses: die kommen im Briefing fürs Haus. Gibt
          es weder Termine noch Pakete noch fällige To-dos noch eigene Themen: importance 0
          und spoken leer. Sonst importance 1, spoken höchstens drei kurze Sätze an
          {{person}} gerichtet (du-Form, z. B. „Du hast heute um halb zehn Zahnarzt.“,
          „Die Rechnung der Stadtwerke ist seit Donnerstag überfällig.“), details die
          Termine mit Uhrzeit, die Pakete, die fälligen To-dos und die Schlagzeilen,
          expires_in_hours 8.
        first:
          - { name: persoenlich, cron: "35 5 * * *" }
      abend:
        label: Abend-Briefing
        description: Abend-Briefing für morgen
        task: >-
          Stell das Abend-Briefing für morgen zusammen, fürs ganze Haus. Nur mit dem,
          was die Werkzeuge liefern: ruf briefing__tag mit tag +1 auf, es liefert
          die Termine von morgen aus den Kalendern des Briefings und das Wetter, falls
          Home Assistant eines für morgen nennt. Kein Müll, auch wenn er darunter ist:
          an die Abfuhr morgen erinnert der Skill abfall zur selben Zeit. Keine Nachrichten. Gibt es morgen nichts davon: importance 0
          und spoken leer. Sonst importance 1, spoken höchstens drei kurze Sätze,
          details die Termine mit Uhrzeit, expires_in_hours 5.
        first:
          - { name: abend, cron: "0 18 * * *" }
---
# Briefing

Ein Briefing ist eine kurze Übersicht, was ansteht. Es soll in einem Atemzug
gesprochen sein: drei bis fünf kurze Sätze, keine Aufzählung mit Spiegelstrichen.

**Persönlich:** Jede Person, die Mira persönlich erreicht (eigener Kanal wie Handy oder
Telegram, oder „allein zu Hause bin ich“), bekommt morgens zusätzlich eine eigene
Nachricht: ihre Termine, wenn sie eigene Kalender hat (die in ihren Einstellungen
gewählten, sonst der, der so heißt wie sie), ihre fälligen und überfälligen To-dos aus
ihren eigenen To-do-Listen, und Schlagzeilen zu den Themen, die sie interessieren, wenn Mira das weiß
(„Merk dir, mich interessiert der KSC“). Ohne all das kommt nichts.

**Auf Nachfrage** („Was steht heute an?“, „Gib mir mein Briefing“, „Was ist morgen
los?“) stellst du es jetzt zusammen, für heute oder für den Tag, nach dem gefragt wird:

1. Ruf `briefing__tag` mit dem Tag auf (+0 heute, +1 morgen, +2 übermorgen oder ein Datum).
   Es liest in einem Aufruf alles für den Tag: das Wetter, die Termine aus den
   Kalendern fürs Haus, und wenn bekannt ist, wer spricht, dessen eigene Kalender,
   seine Pakete und die fälligen und überfälligen To-dos seiner eigenen Listen. Lies diese Quellen nicht
   noch einmal einzeln. Für eine einzelne Frage („Hab ich heute Termine?“) nimm
   nicht `briefing__tag`, sondern `calendar_events`.
2. Erfinde nichts dazu: keine Vorhersage, die das Wetter nicht nennt, keine Termine,
   die nicht da stehen. Eine Quelle, die „nicht lesbar“ ist, nennst du kurz als nicht
   erreichbar.
3. Nachrichten: nur wenn hier Themen stehen ({{themen}}) und der Nutzer nach dem
   Morgen-Briefing fragt; zwei kurze Schlagzeilen. Zu allgemeinen Themen liest du
   sie mit `web_page` von festen Seiten:
   - Nachrichten allgemein: `https://www.tagesschau.de/`
   - Deutschland: `https://www.tagesschau.de/inland`
   - Welt: `https://www.tagesschau.de/ausland`
   - Wirtschaft: `https://www.tagesschau.de/wirtschaft`
   - Wissen: `https://www.tagesschau.de/wissen`
   - Sport und Fußball: `https://www.sportschau.de/`

   Nur ein Thema ohne feste Seite (ein Verein, eine Person) suchst du mit
   `web_search`.

Lass weg, was es nicht gibt, und sag nicht, dass es nichts gibt, außer es gibt gar
nichts. Also nicht „Termine stehen heute nicht an“ oder „Die Müllabfuhr kommt heute
nicht“: Gibt es keine Termine und keinen Müll, kommen beide im Briefing gar nicht vor,
und es bleibt beim Wetter und den Nachrichten. Nur wenn es überhaupt nichts gibt,
sag das in einem Satz. Nenne Uhrzeiten wie „um halb zehn“. Fragt jemand nach Einzelheiten zu einem
Termin, antworte aus dem Kalender.
