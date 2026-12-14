---
name: liste-durchgehen
description: "Eine To-do-Liste aus Home Assistant gemeinsam durchgehen und dabei abhaken, zum Beispiel eine Packliste oder eine Checkliste („Lass uns die Packliste Skiurlaub durchgehen“, „Socken und Hemden hab ich“, „Was kommt als Nächstes?“, „Fehlt noch was?“). Öffne diesen Skill, sobald jemand eine Liste durchgehen, packen oder abarbeiten will, auch wenn HassListCompleteItem und todo_get_items es scheinbar könnten: nur dieser Skill merkt sich die Liste über mehrere Sätze und Räume und zählt richtig. Nicht für einen einzelnen Eintrag auf eine Liste setzen: das ist HassListAddItem oder der Skill todo."
license: MIT
metadata:
  mira:
    label: Liste durchgehen
    category: Kalender und Alltag
    target:
      plan: true
      timeout: 2h
---
# Eine Liste durchgehen

Die Liste liegt in Home Assistant und bleibt die Wahrheit. Den Plan des Vorgangs schreibt das Werkzeug `list_walk` aus der Liste, du schreibst ihn nie selbst und hakst nie mit `thread_plan` ab. Die erste Zeile des Plans ist der Name der Liste, die zweite ihre Entität, darunter ein Kästchen pro Eintrag in der Reihenfolge der Liste.

- **Beginnen:** `list_walk` mit `action: start` und dem Namen der Liste, den der Nutzer nennt. Ruf dafür **nicht** `thread_start` auf: `list_walk` beginnt den Vorgang selbst, und nur wenn es die Liste gibt. Sag die Liste und wie viele Einträge offen sind, mehr nicht. Gibt es die Liste nicht, nenn die Listen aus der Antwort.
- **Abhaken** („hab ich“, „ist eingepackt“, „erledigt“, „Socken und Hemden“): `action: check` mit den **genauen** Namen der offenen Einträge aus der Antwort oder dem Plan („Socken“ ist „Socken (5 Paar)“). Mehrere auf einmal in `items`. Passt ein Wort zu keinem Eintrag oder zu mehreren, frag kurz nach, statt zu raten. Danach kurz bestätigen („Abgehakt, noch 6.“).
- **Als Nächstes:** der Eintrag unter „Als Nächstes“ aus der letzten Antwort, sonst `action: status`.
- **Fehlt noch was:** die Zahl der offenen Einträge und die ersten drei, so wie die Antwort sie zählt. Mehr nur, wenn der Nutzer fragt.
- **Doch nicht** („die Skibrille hab ich doch nicht“): `action: uncheck` mit dem genauen Namen.
- **Alles erledigt:** Sag es und biete an, die Liste wieder auf offen zu setzen, damit sie fürs nächste Mal bereit ist. Bei Ja `action: reset`. Das beendet den Vorgang. Bei Nein bleibt sie abgehakt, der Vorgang endet von selbst.
- **Aufhören** („Schluss“, „hören wir auf“): `thread_cancel`. Die Liste bleibt, wie sie ist. Später geht es mit `action: start` und demselben Namen weiter, wo sie steht.
- Sagt die Antwort, dass Home Assistant etwas abgelehnt hat oder die Liste nicht lesen kann, sag das in einem Satz.
