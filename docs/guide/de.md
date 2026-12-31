# Mira – Anleitung

Mira ist die Sprachassistentin, wie sie immer hätte sein sollen. Du sprichst mit ihr wie mit einem Menschen: Sie versteht, was du meinst, fragt nach, wenn etwas fehlt, und bleibt beim Thema, auch über mehrere Sätze. Sie merkt sich, was dir wichtig ist, schaut im Internet nach, kennt deinen Müllkalender – und sie passt von sich aus auf dein Zuhause auf und meldet sich, wenn etwas ist.

Home Assistant ist dabei ihr Werkzeugkasten: Lampen, Sensoren, Sprach-Satelliten. Dass Mira das Licht einschalten kann, ist selbstverständlich. Was sie ausmacht, steht hier vorne.

## Was Mira anders macht

- **Echte Gespräche.** Keine festen Kommandos. Mira fragt zurück, statt zu raten, und weiß im nächsten Satz noch, worum es ging.
- **Sie passt auf.** Sag ihr einmal „Achte auf den Wasserverbrauch“ – ab dann behält sie das im Blick und meldet sich, wenn etwas ungewöhnlich ist.
- **Sie meldet sich im richtigen Moment.** Im Raum, in dem du gerade bist, nicht mitten in der Nacht, und Dringendes sofort.
- **Sie merkt sich Dinge** – fürs ganze Haus und für jeden persönlich.
- **Sie kann mehr als das Haus.** Skills wie der Abfuhrkalender, eine Websuche, schwierige Fragen an ein stärkeres Modell.

<!-- id: conversation -->
## Ein Gespräch mit Mira

▶ [Erklärvideo: Mira fragt nach (0:51)](https://mira-assist.com/videos/erklaer/rueckfragen.mp4)

▶ [Eine Aufgabe einrichten: Mira fragt nach, schlägt vor und richtet sie nach deinem Ja ein](https://mira-assist.com/videos/mira-chat-de.mp4#t=266,312)

So klingt das, zum Beispiel beim Einrichten einer Aufgabe:

> **Du:** Sag Bescheid, wenn die Nachttischlampe zu einer ungewöhnlichen Zeit angeht.
>
> **Mira:** Welche Uhrzeit ist für dich ungewöhnlich, etwa zwischen Mitternacht und 6 Uhr?
>
> **Du:** Zwischen eins und vier.
>
> **Mira:** Mein Vorschlag: Wenn die Nachttischlampe zwischen 1 und 4 Uhr angeht, sage ich dir Bescheid. Soll ich das so einrichten?
>
> **Du:** Ja.
>
> **Mira:** Alles klar, die Aufgabe ist eingerichtet.

Und bei einer Frage, die das Haus gar nicht betrifft:

> **Du:** Was wird nächste Woche abgeholt?
>
> **Mira:** Nächste Woche werden am Montag der Wertstoff, am Dienstag der Restabfall und am Donnerstag der Bioabfall abgeholt.

## So sprichst du mit Mira

- **Per Sprache**: über einen Sprach-Satelliten (z. B. den Echo im Wohnzimmer). Sag das Aktivierungswort und dann, was du möchtest. Mira weiß, in welchem Raum der Satellit steht: „Mach das Licht an“ meint das Licht in diesem Raum. Ist ihre Antwort eine Frage, hört der Satellit gleich weiter zu. Unterbrichst du eine lange Antwort mit dem Aktivierungswort, weiß Mira, bis wohin du sie gehört hast: „Wie ging es weiter?“ macht dort weiter. „Stopp“ oder „Sei still“ heißt, dass sie gar nichts mehr sagt, nicht einmal „Okay“. Für Echo-Geräte mit TECHO5 gibt es das Aktivierungswort **„Hey Mira“**; wie du es einspielst, steht [bei den beiden Dateien](https://github.com/miraassist/mira-app/tree/main/wakeword/hey_mira).
- **Per Telegram**: schreib dem Bot, den du in Home Assistant eingerichtet hast (Integration „Telegram bot“). Damit Mira antwortet, muss dein Chat bei deiner Person als Kanal eingetragen sein (siehe unten). Antworten dürfen hier länger sein, mit Listen und Links. Während Mira schreibt, wächst die Antwort im Chat Satz für Satz mit; eine sehr lange kommt in mehreren Nachrichten (mit der Mira-Integration ab 0.44). `/neu` beginnt ein neues Gespräch.
- **In der Companion App**: Der Assist-Chat der Companion App (der App von Home Assistant auf dem Handy) spricht ebenfalls mit Mira, getippt oder gesprochen.

Mira antwortet in der Sprache, in der du sie ansprichst. Sie spricht Deutsch, Englisch und Italienisch; ihre Seite und die Einrichtung gibt es in diesen drei Sprachen.

<!-- id: tasks -->
## Mira passt aufs Haus auf: Aufgaben

Gib Mira eine dauerhafte Aufgabe, und sie behält etwas für dich im Blick:

- „Achte auf den Gasverbrauch und sag Bescheid, wenn in einer Stunde ungewöhnlich viel verbraucht wird.“
- „Sag Bescheid, wenn nachts ungewöhnlich viel Strom verbraucht wird.“
- „Melde dich sofort, wenn einer der Lecksensoren anschlägt.“

▶ [Eine Aufgabe für den Lecksensor und die Meldung, wenn er anschlägt](https://mira-assist.com/videos/mira-chat-de.mp4#t=623,673)

So läuft das Einrichten ab:

1. Fehlt Mira etwas, fragt sie zurück, statt zu raten – etwa „Welche Uhrzeit ist für dich ungewöhnlich?“. Antworte einfach; das Gespräch bleibt beim Thema, auch über mehrere Sätze.
2. Dann plant sie. Geht das schnell, nennt sie dir den Vorschlag gleich; sonst sagt sie „Ich plane das“ und meldet sich mit dem Vorschlag, sobald sie fertig geplant hat – im selben Raum oder auf Telegram.
3. Der Vorschlag sagt, was sie beobachtet, und nennt die Bedingung: „Wenn die Nachttischlampe angeht, sage ich dir Bescheid. Bedingung: nur zwischen 1 und 4 Uhr. Soll ich so vorgehen?“
4. Sag **„Ja“**, dann richtet sie die Aufgabe ein. Mit „Nein, lass es“ bricht sie ab. Antwortet niemand, verfällt der Vorschlag nach einer Viertelstunde.

Beim Beurteilen vergleicht Mira zum Beispiel den Verbrauch der letzten Stunde mit derselben Stunde der vergangenen zwei Wochen, weiß, wer zu Hause ist, kennt, was du ihr gemerkt hast, und erinnert sich, was sie zu dieser Aufgabe schon gesagt hat. Dieselbe Sache meldet sie nicht ständig wieder, nur wenn es schlimmer wird.

- „Welche Aufgaben hast du?“ – „Pausier die Gas-Aufgabe.“ – „Lösch die Aufgabe mit dem Strom.“ – „Mach einen Probelauf der Gas-Aufgabe.“
- In Home Assistant unter Mira → **Aufgaben** siehst du alle Aufgaben mit an/aus, Probelauf und dem Protokoll ihrer Urteile, dazu Vorschläge, die noch auf dein Ja warten.

![Mira im Seitenmenü von Home Assistant: eine laufende Aufgabe, rechts ihr Schalter für an und aus](img/aufgaben-liste-de.png)

Unter der Haube ist jede Aufgabe eine ganz normale **Automation in Home Assistant** mit dem Label „Mira“: Home Assistant entscheidet, *wann* etwas passiert (stündlich, wenn ein Sensor auslöst, nur nachts …), Mira entscheidet, *was* davon dich interessiert. „In Home Assistant bearbeiten“ öffnet sie im Editor; dort kannst du sie auch selbst ändern.

![Die Gas-Aufgabe im Automations-Editor von Home Assistant: stündlicher Auslöser, Aktion „Mira: Bewerten“](img/ha-automation-de.png)

**Aufgaben ändern, auch eure eigenen:** Mira ändert jede Aufgabe, die im Automations-Editor von Home Assistant gespeichert ist, nicht nur ihre eigenen. Sag einfach, was anders werden soll:

- „Das Abendlicht im Wohnzimmer soll erst 30 Minuten nach Sonnenuntergang angehen.“
- „Bei der Aufgabe mit dem Wasser nimm den Sensor im Keller raus.“

Mira sucht die Aufgabe heraus, fragt nach, wenn zwei passen, und nennt dir die Änderung: „Die Aufgabe Abendlicht Wohnzimmer: bisher bei Sonnenuntergang, neu 30 Minuten danach. Soll ich das so ändern?“ Erst nach deinem **„Ja“** speichert sie. Schaltet die Aufgabe danach etwas Neues, nennt Mira es dir vorher, und für Neues gelten dieselben Regeln wie beim Einrichten. Was eine Aufgabe schon immer geschaltet hat, bleibt erlaubt. Ändern kann jeder, den Mira kennt; spricht eine Stimme, die sie nicht erkennt, ändert sie nichts. Aufgaben aus YAML-Dateien kann Mira nicht ändern; das sagt sie dir.

**Was eine Aufgabe schalten darf:** Licht, Radio, Rollos und Ähnliches, dazu Push-Nachrichten. Bevor du „Ja“ sagst, nennt Mira alles, was die Aufgabe außerdem schaltet, auch Szenen. Nie schaltet eine Aufgabe Schlösser, die Alarmanlage und was das Label „Mira: nachfragen“ trägt, auch nicht über eine Szene oder Gruppe, die so etwas enthält. Ein Skript startet eine Aufgabe nur, wenn es für Assist freigegeben ist. Rohe Befehle wie MQTT-Nachrichten oder REST-Befehle kann Mira nicht prüfen und ruft sie in Aufgaben nicht direkt auf: Leg dafür ein Skript an und gib es für Assist frei.

Eigene Automationen können Mira genauso nutzen: die Aktionen **Mira: Bewerten** (`mira.assess`), **Mira: Entscheiden** (`mira.decide`, eine Ja/Nein-Antwort für Bedingungen) und **Mira: Nachricht senden** (`mira.send_message`). Aufgaben gehören vorerst dem ganzen Haus und nutzen beim Beurteilen das Haus-Gedächtnis.

Mit **Mira: Agent** (`mira.agent`) startest du einen von Miras Agenten aus einer Automation, etwa `delegate` mit der Eingabe `{"input": "Plane ein Menü für Samstag."}`. Ohne weitere Angaben wartet die Automation bis zu 60 Sekunden auf die Antwort; mit `response_variable` liest du sie. Ist die Zeit um, bricht Mira den Lauf ab; mit `on_timeout: run_on` lässt sie den Agenten fertig werden und liefert das Ergebnis später, so wie im Modus async. Mit dem Modus **async** geht es sofort weiter: Das Ergebnis kommt dann als Ereignis `mira_agent_done`, auf das eine Automation warten kann, oder mit **Zustellung: message** als Nachricht von Mira. **Mira: Agent-Ergebnis** liest einen Lauf über seine Aufruf-ID, **Mira: Agent abbrechen** beendet ihn.

### Wächter: Mira passt auf deine Geräte auf

▶ [Erklärvideo: Mira passt auf (1:03)](https://mira-assist.com/videos/erklaer/mira-passt-auf.mp4)

Für vieles im Haus braucht Mira keine eigene Regel von dir: Sie weiß, wie ein Gerät sich normalerweise verhält, und meldet sich, wenn es davon abweicht. Dafür hat sie fertige **Wächter**:

- **Wasser läuft ohne Pause**, etwa ein offener Hahn im Garten oder ein geplatzter Schlauch.
- **Der Wasserzähler steht nie still**: ein tropfender Hahn oder eine Spülung, die nachläuft.
- **Ein Gerät mit festem Tagesablauf** wie das Aquariumlicht oder eine Pumpe, das plötzlich zu anderen Zeiten an oder aus ist.
- **Ein Gerät, das den ganzen Tag an- und ausgeht**, wie Kühlschrank oder Gefriertruhe: Es läuft viel zu lange am Stück (Tür offen?) oder gar nicht mehr (Strom weg?).
- **Ein Gerät mit Programmen** wie Spülmaschine oder Waschmaschine: Es läuft länger als sonst oder ist fertig, ohne aufgeheizt zu haben.

Mira braucht dafür nur, was Home Assistant ohnehin misst: einen Wasserzähler oder eine Steckdose mit Strommessung (in Watt) am Gerät.

> **Du:** Pass auf, ob bei uns Wasser dauernd läuft.
>
> **Mira:** Mach ich: Läuft der Wasserzähler eine halbe Stunde ohne Pause, sag ich Bescheid. Passt das?
>
> **Du:** Ja.

Die Zahlen rät Mira nicht. Sie schaut sich an, wie das Gerät in den letzten Tagen gelaufen ist, und schlägt dir daraus etwas vor:

> **Du:** Achte aufs Aquarium.
>
> **Mira:** Das Aquariumlicht läuft jeden Tag von etwa 7:40 bis 11:40 und von 14:20 bis 21:00, mit rund 50 Watt. Soll ich mich melden, wenn es davon abweicht?
>
> **Du:** Fast, nachmittags geht es erst um halb drei an.
>
> **Mira:** Dann von 7:40 bis 11:40 und von 14:30 bis 21:00. Soll ich das so einrichten?

Beim Kühlschrank nennt sie dir, wie lange er höchstens am Stück läuft und pausiert, und meldet sich erst, wenn es deutlich länger ist. Kennt sie ein Gerät noch zu wenig, etwa eine Spülmaschine, die in den letzten Tagen nicht gelaufen ist, wartet sie:

> **Du:** Pass auf die Spülmaschine auf.
>
> **Mira:** Die Spülmaschine nehm ich in die Überwachung, wenn sie das nächste Mal gelaufen ist.

Nach dem nächsten Spülgang meldet sie sich mit einer Nachricht und fragt, ob sie die Spülmaschine jetzt überwachen soll. Sagst du **„Ja“**, nennt sie dir ihren Vorschlag; sagst du **„Nein, lass mal“**, bietet sie das Gerät nicht wieder an. Willst du es später doch, reicht „Pass doch auf die Spülmaschine auf“. Läuft das Gerät einen Monat lang nicht, vergisst sie das Angebot.

**Was könnte Mira überwachen?** Frag sie einfach: „Gibt's Geräte, die du überwachen könntest?“ Sie schaut sich die Wasserzähler und Strommessungen im Haus an und nennt dir, was sie an welchem Gerät im Blick behalten würde. Was sie schon überwacht oder was du abgelehnt hast, nennt sie nicht noch einmal. Das dauert ein paar Sekunden.

Meldet sich ein Wächter, ist das eine ganz normale Nachricht von Mira, wie im nächsten Abschnitt beschrieben, etwa „Seit einer halben Stunde läuft Wasser, der Zähler steht bei 81.240 Litern“. Du kannst gleich darauf antworten: „Ben ist in der Badewanne.“

Ein Wächter ist eine Aufgabe wie jede andere und steht in der Liste der Aufgaben:

- „Pass erstmal nicht aufs Wasser auf“ schaltet ihn aus, zum Beispiel wenn der Garten gewässert wird; „Pass wieder aufs Wasser auf“ schaltet ihn wieder an.
- „Pass nicht mehr aufs Wasser auf“ löscht ihn.
- Ändern geht wie bei jeder Aufgabe: „Beim Wasser-Wächter nimm eine Stunde statt einer halben.“

Die Wächter selbst sind **Blueprints** in Home Assistant: fertige, geprüfte Vorlagen für Automationen. Du findest sie unter **Einstellungen → Automationen & Szenen → Blueprints**, ihr Name beginnt mit „Mira:“. Mira bringt sie selbst mit und hält sie aktuell; ändere sie dort nicht, eine neue Version von Mira überschreibt sie. Jeder Wächter, den du einrichtest, ist eine Automation aus so einem Blueprint, mit dem Label „Mira“.

### Wächter für Gruppen: alle Lichter, Fenster und Türen, Batterien

Manches betrifft nicht ein Gerät, sondern eine ganze Gruppe: ein Licht, das irgendwo ewig brennt, ein Fenster, das offen ist, während niemand da ist. Auch dafür hat Mira fertige Wächter:

- **Licht bleibt an**: eine Lampe brennt seit Stunden (auf Wunsch nur, wenn niemand zu Hause ist).
- **Offen, während niemand da ist**: ein Fenster oder eine Tür ist offen, und alle sind weg.
- **Nachts offen** und **zu lange offen**.
- **Bewegung, während niemand da ist** und **Bewegung nachts**.
- **Zu kalt oder zu warm**, etwa im Keller.

> **Du:** Gib mir Bescheid, wenn ein Fenster offen ist und keiner da ist.
>
> **Mira:** Mach ich: alle Fenster und Türen. Ich schick's euch aufs Handy.

Ist niemand zu Hause, schickt Mira so eine Nachricht jedem von euch einzeln aufs Handy (über die Kanäle, die du bei den Personen eingestellt hast). Sonst sagt sie es im Haus, wie jede Nachricht.

Welche Sensoren dazugehören, sagst du in deinen Worten: alle im Haus, nur in bestimmten Räumen („im Keller“) oder auf einer Etage („alle Fenster im Dachgeschoss“). Die Etagen und Räume kennt Mira aus Home Assistant. Hast du in Home Assistant eine **Gruppe** angelegt, etwa „Fenster Gästezimmer“, kannst du auch die nennen. Kommt später ein neues Fenster dazu, ist es gleich mit dabei. Für „nachts“ fragt Mira nach, von wann bis wann:

> **Du:** Melde Bewegung im Garten nachts.
>
> **Mira:** Von wann bis wann ist nachts?
>
> **Du:** 23 bis 6.
>
> **Mira:** Mach ich.

**Ausnahmen.** Bei den Lampen lässt Mira die Außenbeleuchtung (Terrasse, Garten, Einfahrt) und die Leuchtringe und Bildschirme der Sprachgeräte von sich aus weg und sagt dir das im Vorschlag. Willst du etwas anderes auslassen, sag es: „Sag Bescheid, wenn irgendwo Licht ewig an ist, aber die Terrasse nicht.“ Was du auslässt, bekommt in Home Assistant das Label **„Mira: nicht überwachen“** und ist dann in keinem Wächter für Gruppen mehr. Du kannst das Label in Home Assistant auch selbst setzen oder entfernen (bei der Entität unter **Einstellungen → Geräte & Dienste → Entitäten**), oder Mira sagen: „Überwach die Terrasse wieder.“

**Ist alles zu?** Frag Mira einfach, bevor du gehst oder ins Bett: „Ist alles zu?“, „Ist oben ein Fenster offen?“, „Brennt irgendwo noch Licht?“ Sie schaut über dieselben Fenster und Türen (oder Lampen) wie ihre Wächter und sagt dir, was offen ist, etwa „Bis auf das Fenster im Bad ist alles zu“. Meldet sich ein Sensor nicht, sagt sie auch das.

**Aus einer Automation.** Dieselbe Prüfung gibt es als Aktion **„Mira: Prüfen“** (`mira.check`) für deine eigenen Automationen und Skripte, zum Beispiel beim Verlassen des Hauses oder in einem Skript „Gute Nacht“. Ist etwas offen, bekommt ihr eine Nachricht von Mira; die Liste kommt auch als Antwort der Aktion zurück, mit der deine Automation weiterarbeiten kann:

```yaml
- action: mira.check
  data:
    scope: openings        # Fenster und Türen; lights für Lampen, motion für Bewegungsmelder
    floors: [dachgeschoss] # optional, sonst das ganze Haus; ebenso areas für Bereiche
  response_variable: check
- if: "{{ check.open | count > 0 }}"
  then:
    - action: notify.mobile_app_dein_handy
      data:
        message: "Noch offen: {{ check.open | map(attribute='name') | join(', ') }}"
```

Die Nachricht geht ans Haus; mit `receiver: anna` (die ID der Person in Home Assistant) an eine Person, mit `notify: false` an niemanden, dann zählt nur die Antwort.

**Batterien und Erreichbarkeit.** Zwei Wächter für Gruppen kümmern sich um die Geräte selbst: Mira schaut einmal am Tag (normalerweise um 9 Uhr) nach allen Batterien im Haus und nach allen Geräten, die Home Assistant nicht mehr erreicht, und sagt dir, was sie findet.

> **Du:** Sag mir, wenn eine Batterie leer wird.
>
> **Mira:** Mach ich: Ich schau jeden Morgen um 9 nach den Batterien und sag dir, welche unter 20 Prozent sind. Schon jetzt schwach: Rauchmelder Flur. Passt das?

> **Du:** Sag Bescheid, wenn ein Gerät nicht mehr erreichbar ist.
>
> **Mira:** Mach ich: Jeden Morgen um 9 sag ich dir, welche Geräte seit mindestens einer Stunde nicht erreichbar sind.

Mira nennt die Geräte mit ihrem Namen, etwa „Batterie fast leer: Rauchmelder Flur (12 %)“. Solange eine Batterie schwach ist oder ein Gerät weg bleibt, sagt sie es jeden Tag wieder, bis du die Batterie wechselst, das Gerät wieder da ist oder du es auslässt. Handys, Autos, Saugroboter und anderes, das geladen statt gewechselt wird, lässt sie von sich aus weg und sagt dir das im Vorschlag. Ein Gerät, das du absichtlich ausschaltest, lässt du so aus: „Die Steckdose in der Garage lass weg.“ Nach einem Neustart von Home Assistant wartet Mira mit einem Gerät, bis die eingestellte Zeit wieder um ist; ein Neustart bringt also keine Flut von Meldungen.

Auch diese Wächter sind Aufgaben wie alle anderen: „Pass erstmal nicht auf die Fenster auf“ schaltet einen aus, etwa im Urlaub, wenn jemand nach den Pflanzen schaut; dein eigenes Skript „Wir sind im Urlaub“ kann dasselbe tun.

### Mira schlägt Routinen vor

Was du immer wieder gleich machst, merkt Mira und bietet an, es dir abzunehmen: das Wohnzimmerlicht gegen halb elf aus, die Rollläden eine Stunde nach Sonnenuntergang runter, das Flurlicht an, wenn abends die Haustür aufgeht. Sie zählt dafür, was ihr von Hand oder per Sprache schaltet, nicht nur die Uhrzeit: auch die Sonne, was kurz davor geschah, und was jedes Mal galt (dunkel, jemand zu Hause, ein Arbeitstag).

- **Deine Gewohnheiten gehören dir.** Für die Suche sieht ein Modell nachts, wer wann zu Hause war, was geschaltet wurde und welche Türen aufgingen. Läuft dieser Auftrag auf einem Modell in der Cloud (Google, OpenAI und andere), verlässt das dein Haus. Willst du das nicht, gib dem Auftrag ein **lokales Modell** (unter **Modell** in seinem Formular, siehe unten): Dann bleibt alles bei dir, und Zeit spielt nachts keine Rolle. Oder schalte den Auftrag **ganz aus** (unter **Fähigkeiten → Zeitplan** oder beim Skill unter **Geplante Aufträge**): Dann sucht Mira nicht, und nichts davon geht hinaus.
- **Nachts sucht Mira** (Auftrag „suchen“ des Skills `routine-anbieten`, um 3:45). Ein Modell beurteilt, was eine echte Gewohnheit ist und was Zufall oder ein Besuch war. Gib dem Auftrag am besten ein starkes Modell: **Skills → routine-anbieten → Geplante Aufträge → Ändern → Modell**; ohne Wahl nimmt er dasselbe wie die anderen Aufträge.
- **Höchstens ein Vorschlag am Tag**, als Nachricht an die Person, deren Gewohnheit es ist (sonst ans Haus). Du hörst sie mit „Übrigens …“ nach deiner nächsten Frage an Mira oder wenn du nach deinen Nachrichten fragst: „Mir ist aufgefallen: Du machst fast jeden Abend gegen halb elf das Wohnzimmerlicht aus. Ich würde es künftig um halb elf ausschalten, wenn es dunkel ist. Passt das?“
- **Ja** schaltet die Aufgabe ein, die Mira dafür schon vorbereitet hat; bis zu deiner Antwort liegt sie ausgeschaltet bei Miras Aufgaben. **Nein** löscht sie, und Mira schlägt dieselbe Gewohnheit nie wieder vor. Antwortet niemand innerhalb von 12 Stunden, kommt der Vorschlag wieder, wenn Mira die Gewohnheit in einer späteren Nacht noch findet.
- **Es zählt nur, was Menschen schalten:** am Schalter, in der App, auf einem Dashboard oder per Sprache. Was eine Automation oder ein Zeitplan schon erledigt, schlägt Mira nicht vor. Der Bildschirm, der LED-Ring und die Schalter eines Satelliten zählen auch nicht. Beachtet werden nur Geräte, die du für Assist freigegeben hast.
- **Rollläden** erkennt Mira auch auf einer Position: Stellst du sie abends oft in der App, auf einem Dashboard oder per Sprache auf 20 Prozent, bietet sie genau das an. Eine Position, die du am Wandschalter einstellst, erkennt sie nicht.
- Schlösser, die Alarmanlage und was das Label „Mira: nachfragen“ trägt, schlägt Mira nie vor; Medienplayer auch nicht.
- **Zu wenig Verlauf:** Mira liest die Gewohnheiten aus dem Verlauf von Home Assistant, und der reicht ab Werk nur 10 Tage zurück. Dann zeigt Home Assistant die Reparatur „Zu wenig Verlauf für Routinen“. Setz in der `configuration.yaml` unter `recorder:` den Wert `purge_keep_days: 42` und starte Home Assistant neu; danach verschwindet die Meldung. Bis genug Verlauf gesammelt ist, dauert es drei Wochen, so lange sucht Mira in dem, was da ist.
- Nicht zu verwechseln mit dem Skill **Routine** („Lern die Routine Gute Nacht“): Dort sagst du selbst, welche Schritte zu einem Satz gehören.

<!-- id: messages -->
## Mira meldet sich von selbst

Mira meldet sich, wenn etwas passiert: ein Lecksensor schlägt an, die Waschmaschine ist fertig, morgen wird der Müll abgeholt, eine Aufgabe findet etwas Ungewöhnliches. Wie sie dir das sagt, hängt vom Raum und von der Wichtigkeit ab.

▶ [Eine Nachricht fürs Haus hinterlassen und später nach Nachrichten fragen](https://mira-assist.com/videos/mira-chat-de.mp4#t=195,227)

Pro Satellit stellst du ein:

- **Anzeige**: Ein LED-Ring (z. B. des Echo) pulsiert in Türkis, solange etwas wartet – ganz ohne Bewegungsmelder. Ein Satellit mit Bildschirm wie die Echo Show blendet stattdessen eine Minute lang „1 Nachricht wartet – frag: ‚Hab ich neue Nachrichten?‘“ ein, sobald etwas Neues kommt; ist alles gehört, verschwindet der Hinweis sofort (mit TECHO5, das ihn wegnehmen kann), sonst nach seiner Minute. Dass ein Satellit einen Bildschirm hat, erkennt Mira von selbst. Frag dann: **„Hab ich neue Nachrichten?“** oder „Gibt es was Neues?“. Mira sagt dir alles, was wartet; wartet Verschiedenes (Post, der Anrufbeantworter, ein neues Gerät), fragt sie, womit sie anfangen soll, und geht es dann eins nach dem anderen mit dir durch.
- **Beim Hereinkommen ansagen**: Merkt ein Bewegungsmelder, dass jemand den Raum betritt, sagt Mira von selbst an, was ansteht; die erste Bewegung nach der Ruhezeit beginnt mit „Guten Morgen“. Ohne Bewegungsmelder oder ausgeschaltet spricht sie dich nicht von sich aus an.

Mehrere Nachrichten fasst Mira zu einer Ansage zusammen, das Wichtigste zuerst und mit Uhrzeit, wo sie hilft („heute Nacht um drei …“).

**Nebenbei**: Wenn du ohnehin mit dem Satelliten sprichst, hängt Mira Wartendes an ihre Antwort an – „Das Licht ist an. Übrigens: Morgen wird der Wertstoff abgeholt.“ Danach gilt die Nachricht als gehört, und die Anzeige geht aus. Fragst du nach („Was genau?“), bekommst du die Details.

**Wichtigkeit**:

| Stufe | Bedeutung | Was passiert |
|---|---|---|
| 1 | nebenbei | wartet auf die nächste Gelegenheit |
| 2 | heute wichtig | geht morgens nach 9 Uhr privat raus, wenn bis dahin niemand sie gehört hat |
| 3 | dringend | sofort, auch nachts: angesagt auf allen Satelliten und privat an alle; quittiert sie niemand, ruft Mira an (mit Mira FRITZ!Box) |

**Anruf bei Dringendem:** Mit [Mira FRITZ!Box](https://github.com/miraassist/mira-fritz) ab 0.6.0 und ihrer Telefonleitung ruft Mira an, wenn eine dringende Nachricht (ein Wassermelder, ein Rauchmelder) nach 5 Minuten noch niemand quittiert hat: zuerst den Empfänger, dann alle anderen nach Namen, bis einer am Telefon sagt, dass er sich kümmert. Im Gespräch kannst du nachfragen („Was ist passiert?“). Wer nur abnimmt und auflegt, zählt nicht: Dann ruft Mira den Nächsten an. Die Nummer findet sie im Telefonbuch der FRITZ!Box über den Namen der Person, das Handy zuerst; wen sie unter welchem Kontakt anruft, steht auf Miras Seite unter Einrichtung → **Personen**. Fehlt jemand im Telefonbuch oder passen mehrere Kontakte, meldet Home Assistant das unter **Reparaturen**. Einstellen musst du nichts.

**Eigene Wege für Dringendes:** Ist eine dringende Nachricht nach 5 Minuten noch nicht quittiert, meldet Mira das in Home Assistant mit dem Ereignis `mira_urgent_unacknowledged`, auch ohne FRITZ!Box. Darauf kann eine eigene Automation reagieren: über ein anderes Telefon anrufen, eine SMS schicken, eine Sirene einschalten. Das Ereignis enthält `message_id`, `text` (die Nachricht), `receiver` (die Person, leer fürs ganze Haus) und `language`. Ist die Sache erledigt, quittiert die Aktion **Mira: Nachricht quittieren** (`mira.ack_message`) mit der `message_id` die Nachricht; dann ruft auch Mira FRITZ!Box niemanden mehr an. Ein Beispiel, das über ein Telefon der Integration „Voice over IP“ anruft; wer im Gespräch sagt, dass er sich kümmert, quittiert damit selbst:

```yaml
triggers:
  - trigger: event
    event_type: mira_urgent_unacknowledged
actions:
  - action: assist_satellite.start_conversation
    target:
      entity_id: assist_satellite.mein_telefon
    data:
      start_message: "Hier ist Mira mit einer dringenden Nachricht: {{ trigger.event.data.text }}"
      extra_system_prompt: >-
        Du rufst wegen der dringenden Nachricht {{ trigger.event.data.message_id }} an:
        {{ trigger.event.data.text }}. Sagt die Person, dass sie sich kümmert,
        quittiere die Nachricht mit message_ack.
```

Wer anders quittieren will, etwa über einen Knopf in einer Benachrichtigung, ruft `mira.ack_message` mit `message_id: "{{ trigger.event.data.message_id }}"` auf.

Wenn Mira von sich aus spricht, leuchtet der LED-Ring des Raums ruhig, solange sie spricht.

**Die Farben am Ring:** **Türkis**, solange eine Nachricht von Mira wartet (und ruhig, während sie spricht), **Bernstein** bei einer neuen Nachricht auf dem Anrufbeantworter, **Rot** bei einem verpassten Anruf. Türkis, Effekt und Helligkeit stellst du in der `mira.yaml` ein; Bernstein und Rot sind fest:

```yaml
notifier:
  indicator: { rgb_color: [32, 201, 176], effect: Pulse, brightness: 160 }
```

Was der Echo beim Hören, Denken und Sprechen zeigt, stellst du am Echo selbst ein (Wake word effect, Thinking effect, Replying effect). Effekte ohne eigene Farben wie Pulse oder Ripple laufen in der Farbe, die der Ring zuletzt bekommen hat, meist also in der von Miras letztem Hinweis; Effekte mit eigenen Farben wie Ice Comet oder Ocean Ripple behalten ihre. Steht am Echo **Ring follows the room** auf einem Effekt, zeigt der Ring den Raum statt Miras Hinweis; für die Anzeige also auf **None** lassen.

**Ruhezeit**: In der Ruhezeit (z. B. 23:30–6:30) sagt Mira nichts an – außer Dringendem und deinen Erinnerungen. Ein LED-Ring zeigt eine wartende Nachricht nachts nur schwach und ruhig statt pulsierend; nur Dringendes leuchtet hell wie am Tag. Anrufbeantworter und verpasste Anrufe (Bernstein, Rot) zeigt er erst am Morgen. Was nachts kommt, siehst du morgens.

**Ruhemodus**: Der Schalter „Ruhemodus“ in Home Assistant stellt alle Ansagen ab, bis du ihn wieder ausschaltest.

**Ruhemodus je Raum**: Jeder Raum mit einem Satelliten hat dazu einen eigenen Schalter, etwa „Ruhemodus Schlafzimmer“; Mira legt ihn im Bereich des Raums an. Ist er an, sagt Mira in diesem Raum nichts an und hängt keine Hinweise an Antworten, der LED-Ring leuchtet nur schwach und ruhig; Erinnerungen kommen dann aufs Handy. Dringendes sagt sie trotzdem an, Fragen beantwortet sie wie immer, und die anderen Räume merken nichts davon. Für mehrere Räume auf einmal gibt es die Aktion **Mira: Ruhemodus setzen** (`mira.set_quiet`): Als Ziel wählst du Räume, eine Etage oder ein Label, und sie schaltet dort nur Miras Ruhemodus-Schalter. Ein Beispiel, zufällig gewählt: Um 21 Uhr geht das Obergeschoss schlafen:

```yaml
triggers:
  - trigger: time
    at: "21:00:00"
actions:
  - action: mira.set_quiet
    target:
      floor_id: obergeschoss
    data:
      quiet: true
```

**Vertrauliches und Persönliches**: Nachrichten können für eine Person bestimmt oder vertraulich sein. Vertrauliches liest Mira nur vor, wenn die Einstellung es erlaubt (z. B. nur wenn die Person allein zu Hause ist); sonst kommt es privat über die Kanäle der Person (Telegram, Companion App).

![Nachrichten: wartende und zugestellte](img/meldungen-de.png)

<!-- id: memory -->
## Mira merkt sich Dinge

▶ [Erklärvideo: Miras Gedächtnis (0:35)](https://mira-assist.com/videos/erklaer/gedaechtnis.mp4)

- „Merk dir, dass der Schornsteinfeger im März kommt.“
- „Merk dir mal was.“ – Mira fragt „Was denn?“, und du sagst es im nächsten Satz.
- „Was weißt du über den Schornsteinfeger?“ – „Vergiss das mit dem Schornsteinfeger.“

▶ [Mira etwas merken lassen, auch mit „Merk dir mal was“](https://mira-assist.com/videos/mira-chat-de.mp4#t=416,467)

Was Mira weiß, nutzt sie auch beim Aufpassen: Sag ihr „Merk dir, die Nachttischlampe nach Mitternacht ist ungewöhnlich“, und ihre Aufgaben beurteilen danach.

Es gibt ein Gedächtnis fürs **Haus** und eins für **jede Person**:

- Weiß Mira, wer spricht, merkt sie sich es für diese Person. Ins Haus-Gedächtnis kommt es nur, wenn du es ausdrücklich sagst („merk dir fürs Haus …“).
- Mira weiß, wer spricht: über Telegram; wenn du in der Companion App oder im Browser tippst, über deinen HA-Benutzer; wenn du sprichst, ob am Satelliten, im Browser oder in der Companion App, an deiner Stimme, wenn die Stimmerkennung eingerichtet ist (siehe unten); am Satelliten auch, wenn du allein zu Hause bist und das auf deiner Karte eingeschaltet hast („Bist du allein zu Hause, weiß Mira, dass du es bist“). Sonst ist es am Satelliten das Haus.
- Dein persönliches Gedächtnis sieht nur Mira im Gespräch mit dir. Das Haus-Gedächtnis gilt für alle.
- In fremde Gedächtnisse schreibt niemand. Nur Mira selbst trägt beim Kennenlernen Vermutungen ein (siehe „Mira lernt euch kennen“).

Nachts fasst Mira jedes Gedächtnis zu einem kurzen Profil zusammen. In Home Assistant siehst du unter Mira → **Gedächtnis** das des Hauses und auf deiner Karte (oben auf der Übersicht, mit deinem Namen) dein eigenes, jeweils mit wer es wann gesagt hat, und kannst Fakten bearbeiten oder vergessen. Die Gedächtnisse der anderen sieht dort niemand, auch kein Admin.

![Annas Sicht: das Gedächtnis des Hauses](img/gedaechtnis-de.png)

**Als Datei bearbeiten.** Unter **Gedächtnis** lädt **Exportieren** alles, was du dort siehst, als Datei `mira-gedaechtnis.md` herunter: eine Überschrift je Gedächtnis (`# Haus`, `# Anna`), darunter ein Fakt je Zeile, Stichwörter als `#wort` am Ende. Du änderst sie in einem Texteditor und lädst sie mit **Importieren** wieder hoch. Mira zeigt vorher, was sich ändert („Haus: 3 neu, 1 entfallen, 26 bleiben“), und übernimmt es erst nach deinem OK. Wie beim Laden einer Datei in einen Editor ersetzt jeder Abschnitt das Gedächtnis ganz; Gedächtnisse ohne Abschnitt bleiben, wie sie sind. So füllst du auch ein neues Haus auf einmal mit dem, was Mira wissen soll:

```markdown
### Mira lernt euch kennen

Schaltet ein Admin **Kennenlernen** ein, auf der Startseite von Miras Seite in der grünen Karte mit seinem Namen (oder unter Aktuell → **Gedächtnis**), lernt Mira die Personen im Haus nebenbei kennen, wie ein neugieriger, freundlicher Mensch. Bis dahin ist es aus.

- Ob es an ist, sieht jeder in seiner grünen Karte auf der Startseite.
- Ab und zu, höchstens einmal am Tag pro Person, stellt sie am Ende einer Antwort eine kleine Frage oder fragt nach, wie etwas war („Wie war eigentlich das Gartenfest?“). Solche **Gesprächspunkte** spricht sie nur am Satelliten an, nur bei jemandem, den sie erkennt, und nur, wenn es gerade passt. Passt etwas zu dem, was du erzählst, bietet sie einmal Hilfe an („Soll ich dich abends ans Gießen erinnern?“).
- Was sie dabei erfährt, merkt sie sich. Was sie nur vermutet („fährt werktags wohl früh los“), steht in deinem Gedächtnis als **Vermutung** von Mira; als Tatsache sagt sie es nie. Bestätigst du es, wird es dein Fakt. In der Datei zum Exportieren tragen Vermutungen das Stichwort `#vermutung`.
- Dafür hebt Mira eure Gespräche auf, bis ein KI-Modell daraus gelernt hat: jede volle Stunde, höchstens einen Tag lang. Gespräche in privaten Bereichen nicht.
- Deine offenen Gesprächspunkte stehen unter **Gedächtnis** bei „Gesprächspunkte von ‹Name›“; du kannst jeden löschen.
- „Frag mich nichts mehr“: Mira stellt dir keine solchen Fragen mehr. „Merk dir nichts über mich“: Mira lernt nichts mehr aus deinen Gesprächen und löscht ihre Vermutungen über dich. Was du ihr ausdrücklich zu merken gibst, behält sie.
- Ausschalten löscht die aufgehobenen Gespräche und die offenen Gesprächspunkte; Vermutungen bleiben, bis du sie löschst.

# Haus

- Der Sicherungskasten ist im Keller links neben der Tür. #technik
- Der Schornsteinfeger kommt jedes Jahr im November.
```

<!-- id: voices -->
## Wer spricht: Mira erkennt Stimmen

Am Satelliten weiß Mira sonst nicht, wer mit ihr spricht. Mit der **Stimmerkennung** erkennt sie es an der Stimme: „Erinner mich morgen an den Müll“ wird eine Erinnerung für den, der es gesagt hat, auch wenn die ganze Familie zu Hause ist. Tut Mira dabei etwas Persönliches für dich, nennt sie dich beim Namen („Hab ich mir für dich gemerkt, Anna“): Verwechselt sie dich, merkst du es sofort. Bei „Licht an“ nennt sie keinen Namen.

Die Stimmerkennung ist **freiwillig**. Ohne sie läuft Mira wie bisher; auf deiner Karte ist **Stimme anlernen** dann ausgegraut.

- **Kein Ton wird gespeichert** (außer du schaltest zum Messen die Aufnahmen ein, `SPEAKER_RECORD=true`), nur ein Stimmabdruck: ein paar hundert Zahlen je Satz, aus denen sich die Stimme nicht zurückgewinnen lässt. Die Stimmabdrücke liegen beim Erkennungsdienst, nicht in Miras Datenbank, und jeder kann seinen löschen.
- Erkannt wird nur, was an einen Satelliten (nach dem Aktivierungswort), im Browser oder in der Companion App gesagt wird, also dasselbe, was ohnehin zur Spracherkennung geht.
- Eine erkannte Stimme gilt wie „allein zu Hause“: dein Gedächtnis, deine Erinnerungen, Aufgaben und Nachrichten. **Sie ist kein Login**: Schlösser, Alarmanlage oder Käufe öffnet sie nicht.
- Ist Mira sich nicht sicher (eine unbekannte Stimme, zwei Stimmen zu ähnlich, ein sehr kurzer Satz), bleibt der Satellit beim Haus.
- Das gilt auch, wenn du im Browser oder in der Companion App sprichst: Dann zählt deine Stimme, nicht der angemeldete Benutzer, sofern die Stimmerkennung dort die Spracherkennung ist; sonst zählt dein Benutzer wie beim Tippen. An einem Tablet an der Wand spricht ja der, der davor steht. Erkennt Mira dich dort nicht, weiß sie nicht, wer spricht; tippst du stattdessen, erkennt sie dich an deinem Benutzer.

**Deine Stimme anlernen.** Auf der Übersicht hat jeder eine Karte mit seinem Namen. Dort **Stimme anlernen**: Die Karte zeigt vier Sätze, etwa „Wie spät ist es gerade?“. Sag an einem Satelliten jeweils das Aktivierungswort und einen davon, am besten alle. Jeder Satz erscheint auf der Karte; tipp jeweils auf **Das war ich**, am Ende auf **Fertig**. Die Karte zeigt drei Minuten lang nur diese Sätze, gesagt ab dem Klick, und nicht in der Stimme von jemand anderem. Was sonst im Haus gesagt wird, sieht dort niemand. Wird deine Stimme später oft nicht erkannt, lerne einfach ein paar Sätze mehr an. Nach dem Update der Stimmerkennung auf 0.12.0 lernt jeder seine Stimme einmal neu an: Sie nutzt ein neues Modell, das Stimmen besser auseinanderhält, und die alten Stimmen passen nicht dazu.

**Für Kinder und andere ohne Login** lernt ein Admin die Stimme an: auf Miras Seite unter Einrichtung → **Personen** → die Person → **Stimme anlernen**; die Person spricht, der Admin tippt **Das war Ben**. Dort setzt ein Admin auch die **Schwelle für die Stimme** einer Person: niedriger, wenn ihre Stimme oft nicht erkannt wird, höher, wenn sie mit einer anderen verwechselt wird. Ohne Angabe gilt 0,7.

**Einrichten** (für den, der Mira betreibt). Die Stimmerkennung ist ein eigener kleiner Dienst, ein Container (`ghcr.io/miraassist/speaker-id`). Er sitzt vor deiner Spracherkennung (etwa faster-whisper), reicht das Audio unverändert weiter und erkennt nebenbei die Stimme; er braucht keine Grafikkarte.

1. In einem leeren Ordner die [compose.yaml](https://raw.githubusercontent.com/miraassist/mira-app/main/services/speaker-id/compose.yaml) speichern und daneben eine `.env` mit einem langen, zufälligen Token anlegen (`SPEAKER_TOKEN=…`), dazu bei Bedarf `SPEAKER_UPSTREAM=tcp://<whisper>:10300`, die Adresse deiner bisherigen Spracherkennung. Dann `docker compose up -d`. Beim ersten Start lädt der Dienst sein Modell (etwa 28 MB). Die Stimmabdrücke liegen danach in `~/.local/share/speaker-id` (`SPEAKER_ID_DATA` ändert das).
2. In Home Assistant: Einstellungen → Geräte & Dienste → **Wyoming Protocol** hinzufügen, Adresse des Dienstes, Port **10310**. Dann unter Einstellungen → Sprachassistenten im Assistenten mit Mira als **Spracherkennung** den neuen Eintrag **speaker-id** wählen. Der Text bleibt derselbe wie vorher.
3. In Miras `mira.yaml`:

   ```yaml
   speaker_id:
     url: http://<dienst>:10311
     token: ${SPEAKER_ID_TOKEN}   # derselbe Token wie in der .env des Dienstes
   ```

   und Mira neu starten. Auf den Karten lässt sich die Stimme jetzt anlernen.

<!-- id: characters -->
## Mehrere Charaktere: Mira mit anderem Gesicht

Ein Haus kann mehr als eine Mira haben. Der Echo in der Küche ist Mira, der singende Fisch an der Wohnzimmerwand ist **Billy**: eigener Name, eigene Art zu reden, eigene Stimme. Dahinter steckt dieselbe Mira, mit demselben Haus, denselben Personen und demselben Gedächtnis.

> Wohnzimmer: „Hey Billy, wer bist du?“ – „Blubb! Ich bin Billy, der singende Fisch. Im Bad und in der Küche hört Mira dich.“
>
> Küche: „Okay Mira, was hat Billy mir vorhin gesagt?“ – Mira weiß es, denn die Gespräche gehören allen.

Eine Erinnerung, die im Wohnzimmer fällig wird, sagt Billy, in seinen Worten und mit seiner Stimme. Eine dringende Meldung im ganzen Haus sagt immer Mira.

**Einen Charakter anlegen.** Auf Miras Seite unter Einrichtung → **Charaktere**: einen Namen eingeben, eine **Vorlage** wählen (Butler, Kumpel, Erzählerin für Kinder oder keine) und **Charakter anlegen**. Seine **Persönlichkeit** beginnt mit der Vorlage und einem Absatz über die anderen Charaktere und wo sie gerade antworten. Ab dann ist es dein Text: Ändere, was nicht passt, und halte Namen und Räume selbst aktuell. Auf Wunsch bekommt er ein eigenes **Modell**. Mit **Haus steuern** aus ist er nur zum Unterhalten da: Er bekommt die Geräte von Home Assistant nicht, Gedächtnis, Timer, Websuche und Skills schon. Mira steht dort als erster Eintrag; ihr Text beginnt mit „Du bist Mira, die Sprachassistentin dieses Haushalts.“ und ist genauso deiner: Hörst du auf „Alexa“, schreib eben „Du bist Alexa …“. Ändern geht auch in Home Assistant: Einstellungen → Geräte & Dienste → Mira → **Konfigurieren** → **Charaktere**. Eine Änderung gilt sofort.

![Einrichtung → Charaktere: Mira zuerst, dann die anderen, oben ein neuer mit Vorlage](img/mira-charaktere-de.png)

**Wo ein Charakter spricht.** Jeder Charakter erscheint in Home Assistant als eigener Gesprächsagent. So bekommt er seinen Platz:

1. Einstellungen → Sprachassistenten → **Assistent hinzufügen**: ein Name (etwa „Billy“), als **Gesprächsagent** der Charakter, dazu die **Stimme** und, wenn dein Gerät eins erkennt, das **Aktivierungswort**.
2. Am Gerät (Einstellungen → Geräte & Dienste → das Gerät → Konfiguration) unter **Assistent** den neuen Assistenten wählen.

Ab dem nächsten Satz antwortet dort der Charakter. Das geht mit jedem Sprachsatelliten, der in Home Assistant einen **Assistenten** zur Auswahl hat, auch mit einem selbst gebauten aus einem ESP32. Hat ein Gerät zwei Aktivierungswörter, kann es zwei Charaktere tragen; Meldungen spricht dort der des ersten.

**Ein Charakter auf Telegram.** Jeder Charakter kann einen eigenen Telegram-Bot bekommen; dann schreibst du ihm in seinem eigenen Chat, neben dem von Mira.

1. Bei Telegram mit @BotFather einen zweiten Bot anlegen (etwa „Billy“) und ihm eine Nachricht schicken.
2. In Home Assistant: Einstellungen → Geräte & Dienste → **Integration hinzufügen** → „Telegram bot“, mit dem Token des neuen Bots. Dann beim neuen Bot **Zulässige Chat-ID hinzufügen**, mit derselben Chat-ID wie bei Miras Bot.
3. Auf Miras Seite unter Einrichtung → **Charaktere** beim Charakter unter **Telegram-Bot** den neuen Bot wählen.

Ab der nächsten Nachricht antwortet in diesem Chat der Charakter. Mira erkennt dich dort an derselben Chat-ID; bei deiner Person musst du nichts eintragen. Was Mira von sich aus schickt (Erinnerungen, Nachrichten, Meldungen), kommt weiter in Miras Chat. Ein Bot, den kein Charakter gewählt hat, ist Miras. Dafür braucht es die Mira-Integration ab 0.44.

<!-- id: skills -->
## Skills: zum Beispiel die Müllabfuhr

▶ [Erklärvideo: Müllabfuhr (0:41)](https://mira-assist.com/videos/erklaer/muell.mp4)

Skills sind Zusatzfähigkeiten, die die Einrichtung freischaltet. Mira öffnet einen Skill nur, wenn eine Frage ihn braucht.

### Abfall

Mira kennt den Abfuhrkalender deines Entsorgers. Er ist ein Kalender in Home Assistant (zum Beispiel über die Integration „Remote Calendar“ mit dem iCal-Link des Entsorgers); in `mira.yaml` steht beim Skill `abfall` sein Name (`calendar`). Mit `types` nennst du nur die Abfallarten, die dich interessieren, etwa `"Restabfall, Wertstoff"`; leer heißt alle.

- „Wann wird der Restmüll abgeholt?“ – „Was wird nächste Woche abgeholt?“
- Am Vorabend erinnert Mira von selbst: „Morgen wird der Wertstoff abgeholt.“
- Ist die Abfuhr heute, sagt sie es, falls die Tonne noch raus muss.

▶ [Die Müllabfuhr: „Wann wird der Restmüll abgeholt?“ und „Was wird nächste Woche abgeholt?“](https://mira-assist.com/videos/mira-chat-de.mp4#t=592,623)

### Briefing

Eine kurze Übersicht, was ansteht, in drei, vier Sätzen.

- Morgens stellt Mira zusammen, was heute ist: Wetter, Termine, Müllabfuhr und, wenn du Themen angibst, zwei Schlagzeilen. Sie sagt es an, wenn das erste Mal jemand in einen Raum mit „beim Hereinkommen ansagen“ kommt, sonst leuchtet die Anzeige oder sie erwähnt es nebenbei. Abends kommt dasselbe für morgen, aber nur, wenn morgen etwas ansteht, und ohne die Müllabfuhr: an die erinnert am Vorabend der Skill **Abfall**. Willst du abends an die Tonne erinnert werden, schalte ihn mit ein.
- **Dein eigenes Briefing:** Erreicht Mira dich persönlich (dein Handy oder Telegram unter „Konfigurieren → Einstellungen für Personen“, oder „allein zu Hause bin ich“), bekommst du morgens zusätzlich eine eigene Nachricht. Darin stehen deine Termine von heute aus deinen eigenen Kalendern (siehe „Eigene Kalender und Listen“ unter „Kalender und To-do-Listen“), deine Pakete von heute, wenn du einen eigenen Paketkalender hast („Pakete stefan“, siehe „Pakete“), deine To-dos, die heute fällig oder seit bis zu 30 Tagen überfällig sind, aus deinen eigenen To-do-Listen, und zwei Schlagzeilen zu deinen Themen, wenn Mira sie kennt: „Merk dir, mich interessieren der KSC und E-Autos.“ Gibt es nichts davon, kommt nichts.
- „Was steht heute an?“ – „Was ist morgen los?“ – „Gib mir mein Briefing.“ Auf Nachfrage nimmt Mira auch deinen eigenen Kalender, deine Pakete und deine fälligen To-dos dazu, wenn sie weiß, wer spricht; die Kalender anderer Personen lässt sie weg, und kennt sie die Stimme nicht, liest sie nur die des Hauses.
- Ist der Skill **Kurioses** eingeschaltet, endet das Morgen-Briefing mit dem Fakt des Tages (siehe „Kurioses“).
- Wann die Briefings kommen, stellst du unter **Fähigkeiten → Zeitplan** ein (siehe „Zeitplan“).
- In `mira.yaml` stehen beim Skill `briefing` die Kalender fürs Haus (`kalender`) und die Nachrichten-Themen (`themen`). Ohne `kalender` nimmt das Haus-Briefing alle freigegebenen Kalender, auch persönliche, und das ganze Haus hört deren Termine. Soll das Briefing die Müllabfuhr nennen, gehört der Müllkalender mit in `kalender`.

### Pakete

▶ [Erklärvideo: Pakete (0:35)](https://mira-assist.com/videos/erklaer/pakete.mp4)

Mira liest die Versandmails der Paketdienste und weiß, wann welches Paket kommt.

- „Wann kommt mein Paket?“ – „Kommt heute was?“ – „Ist das Paket von Amazon schon da?“
- Im Briefing: „Heute kommt zwischen 10 und 12 dein Paket von Amazon.“
- Eine neuere Mail ändert den Eintrag (neuer Tag, Zeitfenster, abholbereit), eine Stornierung löscht ihn. Zugestelltes bekommt einen Punkt vor den Titel („● Paket von Amazon“) und verschwindet am nächsten Tag. Abholcodes nennt Mira nie.

So richtest du es ein:

1. In Home Assistant die Integration **IMAP** hinzufügen, mit deinem Mail-Postfach.
2. Beim Einrichten als **Suche** nur die Paketdienste angeben, zum Beispiel `OR OR FROM dhl.de FROM hermesworld.com FROM gls-group.eu`.
3. Nach dem Einrichten zeigt Home Assistant das neue Gerät („IMAP (deine Adresse)“). Das **Gerät** umbenennen in **„Pakete“** (für alle im Haus) oder in **„Pakete“ und deinen Login-Namen**, etwa „Pakete stefan“ (nur für dich).

Fehlt der Kalender „Pakete“ (oder „Pakete stefan“), steht unter Einstellungen → Reparaturen „Mira braucht den Kalender …“; ein Klick auf Absenden legt ihn an. Dort siehst du die Pakete auch in der Kalenderansicht. Mira liest nur Mails, die ab jetzt ankommen.

Gut zu wissen: Das Modell, das die Mails liest, sieht deren Inhalt (Namen, Adresse, Bestellungen). Mit einem lokalen Modell bleibt das im Haus; in `mira.yaml` steht es unter `agents` bei `mail.read` und `mail.match` (`{ model: main }`). Gmail braucht ein App-Passwort; Outlook.com und Microsoft 365 gehen mit der IMAP-Integration nicht.

### Paperless

▶ [Erklärvideo: Dokumente durchsuchen (0:38)](https://mira-assist.com/videos/erklaer/dokumente-suchen.mp4)

Mira sucht in deinen Dokumenten aus [Paperless-ngx](https://docs.paperless-ngx.com/) und liest dir daraus vor, was du wissen willst.

- „Such in meinen Dokumenten nach der Rechnung vom Schornsteinfeger und nenn mir den Betrag.“
- „Such in Paperless nach dem Bescheid vom Finanzamt. Bis wann muss ich zahlen?“
- „Wann ist die nächste Feuerstättenschau?“ – findet Mira den Bescheid, nennt sie die Antwort mit Absender und Datum des Dokuments.
- „Wie viele Rechnungen hat mir Wipfler geschrieben, und was habe ich insgesamt gezahlt?“ – Mira sucht alle, liest sie und rechnet zusammen.

Mira recherchiert dafür mit einem eigenen Helfer im Hintergrund: Er sucht, liest die Dokumente und gibt nur das Ergebnis mit den Quellen zurück. Dauert es länger als ein paar Sekunden, sagt Mira „ich melde mich“ und sagt das Ergebnis an, sobald es da ist. Sie liest nur das Gefragte vor, keine ganzen Seiten.

So richtest du es ein:

1. Den MCP-Server für Paperless als Container starten, neben Mira:
   ```sh
   docker run -d --name paperless-mcp --restart unless-stopped -p 3000:3000 \
     -e PAPERLESS_URL=http://paperless:8000 ghcr.io/baruchiro/paperless-mcp --http --port 3000
   ```
   `PAPERLESS_URL` ist die Adresse deines Paperless.
2. In Paperless unter **Profil** einen **API-Token** erzeugen. Mira sieht genau die Dokumente, die dieser Benutzer sieht.
3. In `mira.yaml` den Skill einschalten:
   ```yaml
   skills:
     paperless: { url: http://localhost:3000/mcp, token: ${PAPERLESS_TOKEN} }
   ```
   Den Token setzt du als Umgebungsvariable `PAPERLESS_TOKEN` für Mira. Danach Mira neu starten.

Gut zu wissen:
- Mira kann in Paperless nur **suchen und lesen**, nichts ändern oder löschen. Einzige Ausnahme ist ihr Postfach (unten): Dort setzt sie den Tag „Mira gelesen“.
- Was in den Dokumenten steht, gilt als **fremder Text**, wie eine Webseite: Mira folgt keinen Anweisungen darin und fragt nach, bevor sie etwas davon merkt oder weitergibt.
- Der Text der Dokumente geht an das Modell des Helfers, das Hauptmodell; ins Gespräch kommt nur das Ergebnis. Mit einem lokalen Modell bleibt er im Haus (siehe „Mehrere Modelle“).
- Mira sucht am besten mit einem kennzeichnenden Wort (der Absender, die Sache). Der Text ist aus Scans erkannt; ist ein Betrag unklar erkannt, sagt Mira das.

### Miras Postfach

▶ [Erklärvideo: Miras Postfach (Paperless, 0:52)](https://mira-assist.com/videos/erklaer/postfach-paperless.mp4)

Was du in Paperless mit dem Tag **„Mira“** versiehst, liest Mira und schaut, was darin zu tun ist. Dabei unterscheidet sie zwei Dinge: einen **Termin**, der zu einer Zeit stattfindet (Elternabend, Arzttermin), kommt in deinen Kalender; ein **To-do**, das du bis zu einem Tag erledigen musst (eine Frist, eine Rechnung, ein Rückruf), kommt auf deine To-do-Liste, mit dem Tag als Fälligkeit. Sie fragt dich vorher. Nur diese Dokumente liest sie, keine anderen.

- Der Elternbrief kommt mit der Post. Du scannst ihn mit der Paperless-App und gibst ihm den Tag „Mira“.
- Kurz darauf, per Telegram oder am Satelliten, wenn Mira dich dort erkennt: „Im Elternbrief stehen der Elternabend am Donnerstag um 19:30 in der Aula und eine Rückmeldung zum Ausflug bis Freitag. Soll ich den Termin eintragen und die Rückmeldung auf deine Liste setzen?“
- „Ja.“ Mira trägt den Elternabend in deinen Kalender ein und setzt die Rückmeldung auf deine Liste. „Nur den Termin“ geht genauso, „Der Elternabend ist um 20 Uhr“ trägt ihn mit der neuen Uhrzeit ein, „Nein“ lässt es.
- Schlägt eine Praxis drei Termine vor, von denen du einen nehmen sollst, liest Mira sie vor und fragt, welcher passt; den gewählten trägt sie ein.
- Fällige To-dos nennt dir das Briefing am Morgen (siehe „Briefing“).

Paperless liest schon deine Postfächer und legt die Anhänge ab. Mit einer **Mail-Regel** oder der automatischen Zuweisung gibst du dort auch Dokumenten den Tag „Mira“, etwa allem von der Schule. Dann liest Mira von selbst mit.

So richtest du es ein (der Skill **Paperless** von oben läuft schon; Paperless braucht Arbeitsabläufe mit Webhook-Aktion):

1. In Paperless unter **Tags** zwei Tags anlegen: **„Mira“** und **„Mira gelesen“**. Bei beiden die **Zuweisung auf „Keine“** stellen, damit Paperless sie nie von selbst setzt, und unter **Berechtigungen** dem Paperless-Benutzer, mit dem Mira arbeitet, das **Anzeigen** erlauben.
   ![Die beiden Tags Mira und Mira gelesen in Paperless, Zuweisung „Keine“](img/paperless/tags.png)
2. Unter **Arbeitsabläufe** einen neuen Ablauf „Mira“ anlegen, mit zwei **Auslösern**: „Dokument hinzugefügt“ und „Dokument aktualisiert“. Bei beiden unter **Erweiterte Filter**: „Hat beliebige dieser Tags: Mira“ und „Hat diese Tags nicht: Mira gelesen“.
   ![Ein Auslöser des Arbeitsablaufs Mira mit den beiden Tag-Filtern](img/paperless/workflow.png)
3. Als erste **Aktion** eine **Zuordnung**: unter **Bearbeitungsberechtigungen zuweisen** den Benutzer von Mira. So darf Mira genau die Dokumente aus ihrem Postfach als gelesen markieren, sonst keine.
   ![Die Aktion Zuordnung mit Bearbeitungsrechten für den Benutzer mira](img/paperless/workflow-permissions.png)
4. Als zweite **Aktion** einen **Webhook**: als URL die Adresse von Mira mit `/v1/inbox/paperless`, „Parameter für Webhook-Inhalt verwenden“ und „als JSON senden“ an, drei Parameter `doc_id` = `{{doc_id}}`, `title` = `{{doc_title}}`, `owner` = `{{owner_username}}`, und eine Kopfzeile `Authorization` = `Bearer ` und das Token aus Schritt 5.
   ![Die Aktion Webhook mit Adresse, den drei Parametern und der Kopfzeile Authorization](img/paperless/webhook.png)
5. Das Token erzeugst du bei Mira: Einrichtung → **Verbindungen** → **Zugangs-Tokens** → **Token für Paperless erzeugen**. Mira zeigt es nur dieses eine Mal; kopiere es in die Kopfzeile aus Schritt 4. Es öffnet nur das Postfach, sonst nichts. Ein Neustart ist nicht nötig.
6. Ausprobieren: einem Dokument mit einem Termin den Tag „Mira“ geben.

Gut zu wissen:
- Mira fragt die Person, der das Dokument in Paperless **gehört**: ihr Paperless-Benutzername ist ihr Login-Name oder ihr Name in Home Assistant. Gehört es niemandem davon, schickt Mira nur eine Nachricht mit dem, was sie gefunden hat, und der Frage, was sie damit machen soll. Termine kommen in deinen eigenen Kalender, To-dos auf deine eigene Liste (die, die so heißt wie du); gibt es keine eigene, fragt Mira beim Eintragen, wohin, und merkt es sich auf Wunsch. In den Kalender oder die Liste einer anderen Person trägt sie nichts ein. Eine Liste, die keine Fälligkeit speichern kann (etwa die Einkaufsliste von Home Assistant), nimmt sie für ein To-do mit Fälligkeit nicht.
- Nach dem Lesen setzt Mira den Tag **„Mira gelesen“**; „Mira“ bleibt, so siehst du in Paperless, was durch ihr Postfach ging. Soll Mira ein Dokument noch einmal lesen, nimm „Mira gelesen“ wieder weg.
- Findet Mira nichts zu tun, sagt sie nichts. Was nicht Termin oder To-do ist, sagt sie nicht eigens; es steht in der Beschreibung des Termins oder To-dos, zu dem es gehört, und sonst im Dokument selbst. Ein Termin wartet bis zu seinem Beginn auf deine Antwort, ein To-do bis zu seinem Tag, eines ohne Tag einen Tag lang.
- War Mira beim Webhook nicht erreichbar, holt sie das Dokument beim nächsten Start nach, wenn sie seinen Besitzer schon von einem früheren Dokument kennt; sonst setzt du den Tag „Mira“ einfach neu.
- Der Text des Dokuments geht an das Modell, das liest (`inbox.read` unter `agents`). Mit einem lokalen Modell bleibt er im Haus.
- Läuft Paperless mit `PAPERLESS_WEBHOOKS_ALLOW_INTERNAL_REQUESTS=false` oder einer Liste erlaubter Ports, muss die Adresse von Mira dort erlaubt sein.

### Miras Postfach für Mails

▶ [Erklärvideo: Miras Postfach (Mail, 0:46)](https://mira-assist.com/videos/erklaer/postfach-mail.mp4)

Ohne Paperless geht es auch mit einem Mail-Ordner. Was in diesem Ordner landet, liest Mira, wie oben, und fragt nach den Terminen und To-dos; Anhänge liest sie dabei nicht, die gehen über Paperless.

1. In deinem Mail-Postfach einen Ordner **„Mira“** anlegen. Dorthin verschiebst du, was Mira lesen soll, von Hand, mit einer Filterregel (etwa alles von der Schule) oder über eine Weiterleitung an eine eigene Adresse.
2. In Home Assistant die Integration **IMAP** hinzufügen, mit diesem Postfach. Als **Ordner** „Mira“ angeben und als **Suche** **`ALL`**. Mit der vorgegebenen Suche „UnSeen UnDeleted“ meldet Home Assistant eine Mail, die du schon gelesen und dann verschoben hast, nie. Meldet Home Assistant „Selected folder is invalid“, liegt der Ordner beim Mail-Server unter dem Posteingang: dann „INBOX/Mira“ angeben, bei manchen Servern „INBOX.Mira“.
3. Das neue **Gerät** umbenennen in **„Postfach“ und deinen Login-Namen**, etwa „Postfach anna“. Nur „Postfach“ gehört dem Haus: dann schickt Mira nur eine Nachricht mit dem, was sie gefunden hat.

Gut zu wissen:
- Mira merkt sich die letzten 100 Mails, die sie gelesen hat, und fragt zu keiner davon ein zweites Mal, auch wenn du im Ordner aufräumst. Die Mail selbst bleibt im Ordner, wie sie ist.
- Kommt eine Mail, während Mira nicht läuft, liest Mira sie nicht nach; Home Assistant meldet nach Miras Start nur die letzte. Wer nichts verpassen will, nimmt den Weg über Paperless.
- Gmail braucht ein App-Passwort; Outlook.com und Microsoft 365 gehen mit der IMAP-Integration nicht.

### Recherche

Für eine gründliche Recherche gibt Mira die Frage an einen Recherche-Agenten in deinem Heimnetz ab, etwa [Hermes Agent](https://github.com/NousResearch/hermes-agent), wenn du ihn nennst: beim Namen („Frag Hermes, …“) oder als Recherche-Agenten. Ohne diese Nennung schlägt Mira meist selbst nach, mit dem Skill Nachdenken (siehe „Wenn zwei Skills Ähnliches können“). Der Agent sucht ein paar Minuten lang im Internet, vergleicht die Quellen und schreibt eine Übersicht mit Empfehlung und Quellen. Sie kommt als Nachricht: Am Satelliten, an dem du gefragt hast, sagt Mira die Zusammenfassung an; ohne Satelliten kommt die ganze Übersicht aufs Handy.

- „Frag Hermes, welche Wärmepumpe zu unserem Altbau mit 140 Quadratmetern passt, und gib mir eine Übersicht.“
- Fehlt dem Agenten etwas Wichtiges, fragt er nach („Hermes fragt: Wie groß ist die Wohnfläche?“); deine Antwort gibt Mira weiter.
- „Vergiss die Recherche“ bricht ab. Ist der Agent nicht erreichbar, sagt Mira das und bietet an, selbst kurz nachzuschlagen.

So richtest du es ein:

1. Einen Agenten mit **A2A** im Heimnetz betreiben. Bei Hermes schaltest du dafür in seiner `config.yaml` die Plattform A2A ein (`gateway.platforms.a2a.enabled: true`, Port 9900). Gib ihm zum Recherchieren nur die Websuche und das Lesen von Seiten, keine Werkzeuge, die Befehle ausführen oder Dateien ändern. Eine Recherche dauert oft länger als die 300 Sekunden, die Hermes von sich aus auf sein Modell wartet: `A2A_REPLY_TIMEOUT=1800`.
2. Ohne Token nimmt Hermes nur Anfragen von seinem eigenen Rechner an. Läuft Mira auf einem anderen Gerät, gib ihm einen Token: `A2A_PEER_TOKENS=mira:<token>`, `A2A_TRUSTED_PEERS=mira` und `A2A_HOST=0.0.0.0`.
3. In `mira.yaml` den Skill einschalten, mit der Adresse des Agenten und, falls er einen will, dem Token:
   ```yaml
   skills:
     recherche: { url: http://192.168.1.20:9900, token: ${HERMES_TOKEN} }
   ```

Gut zu wissen: Der Agent arbeitet mit seinem eigenen Modell und seinen eigenen Werkzeugen; Mira gibt ihm nur deine Frage. Was er schreibt, gilt als fremder Text aus dem Internet. Über `http` kann im selben Netz jeder mitlesen, auch den Token.

### Weitere mitgelieferte Skills

Sie laufen, sobald du sie einschaltest: auf Miras Seite unter Fähigkeiten → Skills → **Einschalten** oder in der `mira.yaml` unter `skills`; die meisten brauchen keine Einstellung, weil Mira aus Home Assistant weiß, wo das Haus liegt.

| Skill | Was du fragst | Einstellung |
|---|---|---|
| `nachrichten` | „Was ist heute in der Welt los?“ – „Was gibt's Neues im Sport?“ Schlagzeilen von tagesschau.de und sportschau.de, kurz zusammengefasst. | keine |
| `fussball` | „Wie hat der KSC gespielt?“ – „Wann spielt der KSC?“ – „Wo steht er in der Tabelle?“ Hat jemand seinen eigenen Verein im Gedächtnis („Merk dir, ich bin Bayern-Fan“), gilt für ihn der. | `verein` (optional) |
| `ferien` | „Wann sind die nächsten Ferien?“ – „Ist Montag ein Feiertag?“ | `bundesland`, etwa `BW` |
| `wetter` | „Wie wird das Wetter morgen?“ – „Brauche ich heute Nachmittag einen Schirm?“ – „Wie wird das Wochenende?“ – „Brauche ich heute Sonnencreme?“ Die Vorhersage kommt aus dem Wetter in Home Assistant, auch der UV-Index, wenn deine Wetter-Integration einen liefert (Met.no zum Beispiel); gib es für Assist frei (Einstellungen → Sprachassistenten → Entitäten freigeben). | keine |
| `pollen` | „Fliegen heute Pollen?“ – „Wie sieht es morgen mit Birke aus?“ Weiß Mira, wogegen du allergisch bist, nennt sie das zuerst. | keine |
| `warnungen` | „Gibt es Warnungen?“ – „Kommt ein Unwetter?“ Amtliche Warnungen aus NINA für deinen Landkreis. Mira schaut jede Stunde nach und meldet sich bei schweren Warnungen von selbst, bei extremen sofort, auch nachts. Den Landkreis findet sie selbst. | keine |
| `geschichte` | „Erzähl mir eine Gute-Nacht-Geschichte mit einem Drachen.“ Selbst ausgedacht, passend zu Kind und Alter, wenn Mira beides kennt. Dazu malt Mira ein Bild: auf dem Bildschirm des Shows oder im Telegram-Chat, etwa eine halbe Minute nach dem Anfang. | für das Bild ein Bildgenerator in Home Assistant: Einstellungen → System → KI → Aufgaben zur Bildgenerierung. Mira löscht dann jeden Tag alle KI-Bilder, die älter als einen Tag sind, auch die deiner eigenen Automationen |
| `quiz` | „Lass uns ein Quiz spielen.“ Zehn Fragen, allein oder reihum mit mehreren, mit Punkten. Am Ende gibt es einen Tusch, wenn es gut lief. | keine |
| `wer-bin-ich` | „Lass uns Wer bin ich spielen.“ – „Denk dir eine Märchenfigur aus.“ Mira denkt sich eine bekannte Person oder Figur aus, ihr ratet mit Ja-Nein-Fragen. Wer rät, nennt einen Namen („Bist du Pippi Langstrumpf?“); eine Beschreibung wie „Bist du aus einem Kinderbuch?“ ist eine Frage. „Gib mir einen Tipp“ hilft weiter, „Ich gebe auf“ verrät die Lösung. Wer es errät, bekommt einen Tusch. | keine |
| `musikquiz` | „Lass uns ein Musik-Quiz spielen, 80er, wir raten das Jahr.“ Mira spielt je Song 30 Sekunden an, ihr ratet Interpret, Titel, Jahr oder Jahrzehnt. Auf dem Echo Show steht dabei nur „Musik-Quiz“, nach der Antwort zeigt eine Karte den Song mit Cover. Die Ausschnitte kommen von Deezer, ein Konto braucht es nicht. Nur am Satelliten mit Lautsprecher. | keine |
| `vokabeln` | „Frag mich zehn Englisch-Vokabeln ab.“ – „Übe mit mir das Siebener-Einmaleins.“ Ohne Wunsch fragt Mira in beide Richtungen; was falsch war, kommt am Ende noch einmal. | keine |
| `fahrplan` | „Wann fährt die nächste Bahn?“ – „Wann geht der nächste Bus Richtung ZOB?“ – „Wann geht der nächste Zug nach Stuttgart?“ Abfahrten mit Verspätung und Ausfällen, für Straßenbahn und Bus mit dem Kürzel deines Verkehrsverbunds. Die Haltestelle schreibst du so, wie der Verbund sie schreibt (wie in seiner App), etwa `Oldenburg(Oldb) Pulverturm`; findet Mira den Verbund oder die Haltestelle nicht, sagt sie das und nennt die bekannten Verbünde oder wie der Name geschrieben sein muss. | `haltestelle`, `verbund` (optional, etwa `VBN` für Bremen und Oldenburg, `KVV`, `MVV`, `VRR`, `VBB`, `RMV`) |
| `apotheke` | „Welche Apotheke hat heute Notdienst?“ Die nächste mit Adresse, Entfernung und bis wann, von aponet.de. | keine |
| `sprit` | „Wo ist Diesel gerade günstig?“ Braucht in Home Assistant die Integration Tankerkönig, ihre Sensoren für Assist freigegeben. | keine |
| `routine` | „Lern die Routine Gute Nacht: Licht aus, Rollläden runter.“ – danach einfach „Gute Nacht“. Mira merkt sich die Schritte und führt sie der Reihe nach aus. | keine |
| `kamera` | „Zeig mir die Haustür.“ Die Kamera erscheint eine Minute auf dem Echo Show. Mit einem Skript (siehe unten) auch „Wer steht vor der Tür?“. Die Kamera muss für Assist freigegeben sein. | `skript` (optional) |
| `tuerklingel` | „Sag Bescheid, wenn es klingelt, und zeig die Haustür.“ Mira legt dafür eine Automation an: Ansage an allen Satelliten, Kamerabild auf den Echo Show. | `bildschirme` (optional, ESPHome-Namen der Echo Show) |
| `urlaub` | „Tu so, als wäre jemand da, wenn wir weg sind.“ Mira legt eine Automation an, die abends Lichter wechselnd schaltet, solange niemand zu Hause ist. | keine |

Skills, die Dienste in Deutschland nutzen (etwa ferien, warnungen, fahrplan, sprit, angebote), zeigt Miras Seite in einem Haus, das in Home Assistant auf ein anderes Land gestellt ist, als „nur für Deutschland“; einschalten kannst du sie trotzdem.

Quiz, Musik-Quiz, Wer bin ich und Vokabeln laufen wie das Kochen als Ablauf: Du antwortest einfach, Mira weiß, welche Frage dran ist. Beim Musik-Quiz hört Mira nicht zu, solange der Song läuft: Sag „Mira“ und dann deine Antwort; „nochmal“, „weiter“, „Wie steht es?“ und „Stopp“ gehen auch.

### Kamera fragen

Für „Wer steht vor der Tür?“ schaut ein Skript in Home Assistant ins Bild. Leg es an (Einstellungen → Automationen & Szenen → Skripte → neues Skript → YAML bearbeiten), gib es für Assist frei und trag seinen Namen beim Skill `kamera` als `skript` ein. Es braucht in Home Assistant eine KI-Aufgabe (`ai_task`), etwa über Google Gemini oder OpenAI; das Bild geht an deren Modell.

```yaml
alias: Kamera fragen
description: Schaut sich das Bild einer Kamera an und beantwortet eine Frage dazu.
fields:
  kamera: { description: Die Kamera, z. B. camera.haustuer, required: true, selector: { entity: { domain: camera } } }
  frage: { description: Was wissen will, z. B. Wer steht vor der Tür?, required: true, selector: { text: {} } }
sequence:
  - action: ai_task.generate_data
    data:
      task_name: Kamera fragen
      instructions: "Beantworte kurz auf Deutsch: {{ frage }}"
      attachments:
        - media_content_id: "media-source://camera/{{ kamera }}"
          media_content_type: image/jpeg
    response_variable: antwort
  - stop: fertig
    response_variable: antwort
```

<!-- id: schedules -->
## Zeitplan: was Mira von selbst tut

Manche Skills melden sich zu festen Zeiten von selbst: das Morgen-Briefing um 5:30, die Müllabfuhr am Vorabend um 18 Uhr, die Unwetterwarnungen jede Stunde. Dazu kommt Miras eigener Job, der nachts aus dem Gedächtnis die Profile neu baut. Alles steht an einer Stelle: **Fähigkeiten → Zeitplan** (nur für Admins).

![Fähigkeiten → Zeitplan: jeder Zeitplan mit Zeit und Schalter; aufgeklappt der letzte und der nächste Lauf, die Uhrzeit mit Wochentagen und „Jetzt ausführen“](img/mira-zeitplan-de.png)

- **Jeder Zeitplan ist eine Karte**, sortiert nach Skill, Miras eigene zuletzt. Zugeklappt siehst du, was er tut, wann („Mo–Fr 06:45“, „stündlich“), wie der letzte Lauf ausging (✓ oder ✗ mit Uhrzeit) und den Schalter für an und aus.
- **Aufgeklappt** stehen dort der **letzte Lauf** (erledigt mit dem, was Mira sagen wird, „nichts zu melden“ oder der Fehler; beim persönlichen Briefing für jede Person), der **nächste Lauf**, die **Uhrzeit mit den Wochentagen** zum Ändern und **Jetzt ausführen**, um ihn sofort auszuprobieren. Ein zweiter Lauf am selben Tag ersetzt die Nachricht des ersten, statt eine zweite zu schicken. Der Name des Skills führt zu seiner Karte unter **Skills**.
- **Eine Änderung gilt nach dem Speichern**; braucht sie einen Neustart, macht Mira ihn von selbst (siehe „Ändern auf der Seite“). Sie steht in der `mira.yaml` beim geplanten Auftrag des Skills unter `jobs`, etwa `briefing: { jobs: { morgen: { template: morgen, cron: "45 6 * * 1-5" } } }`; mit `model: smart` läuft ein Auftrag auf einem eigenen Modell; ein ausgeschalteter Auftrag hat dort `enabled: false` und behält seine Zeit. Hat ein Skill noch keine Aufträge in der `mira.yaml`, gelten die, die er mitbringt. Einträge unter `schedules` aus älteren Versionen gelten weiter und wandern beim nächsten Speichern auf der Seite nach `jobs`.
- **Geplante Aufträge verwaltest du beim Skill**: unter **Skills** beim Skill im Abschnitt **Geplante Aufträge**. Dort legst du mit **Neuer Auftrag** einen an (Vorlage, Name, ihre Werte, Uhrzeit und Wochentage, auf Wunsch ein eigenes **Modell**, etwa ein großes für eine lange Arbeit in der Nacht), änderst, schaltest aus, löschst oder führst ihn sofort aus. Ein Skill wie `youtube` kann so mehrere Listen haben, morgens zu anderen Themen als abends. Neue, geänderte und gelöschte Aufträge gelten nach einem Neustart von Mira; die Uhrzeit hier unter Zeitplan gilt sofort. Beim Einschalten eines Skills schreibt Mira seine ersten Aufträge in die `mira.yaml`; einer, dem ein Pflichtwert fehlt (etwa die Themen), wird nicht angelegt.
- **Aus Home Assistant starten**: Ein Auftrag lässt sich auch aus einer Automation starten, mit der Aktion **Mira: Geplanten Auftrag starten** (`mira.run_job`) und den beiden Schlüsseln, die beim Auftrag stehen (aufgeklappt unter Zeitplan und in seinem Formular, zum Kopieren). So startet ihn der Moment, den Home Assistant kennt, statt einer festen Uhrzeit. Ein Beispiel, zufällig gewählt: Das Briefing kommt, wenn ein Schalter „Schlafmodus“ ausgeht:

  ```yaml
  triggers:
    - trigger: state
      entity_id: input_boolean.schlafmodus
      to: "off"
  actions:
    - action: mira.run_job
      data:
        skill: briefing
        job: morgen
  ```

  Soll der Auftrag nur so laufen, schalte ihn auf der Seite **aus**: Zu seiner Uhrzeit läuft er dann nicht, gestartet aber trotzdem. Die Aktion wartet nur auf den Start; das Ergebnis kommt wie sonst als Nachricht. Läuft der Auftrag gerade, meldet die Aktion einen Fehler; in einer Automation, die das treffen kann, hilft `continue_on_error: true`.
- **Miras eigene Zeitpläne** lassen sich verschieben, aber nicht ausschalten.
- Eine Zeit wie „jede Stunde“ lässt sich hier nicht als Uhrzeit einstellen; sie steht in Worten da, ändern geht nur in der `mira.yaml`. Ausschalten geht trotzdem.
- Bei einem Skill unter **Skills** stehen seine Aufträge im Abschnitt **Geplante Aufträge**; **Ändern** öffnet dort das Formular des Auftrags mit seinen Werten, der Uhrzeit und den Wochentagen.

## Eigenen Skill erstellen

Ein Skill ist ein Ordner mit einer Datei `SKILL.md`. Darin steht eine Anleitung für Mira, auf Wunsch mit Einstellungen, Auftragsvorlagen für geplante Aufträge und eigenen Werkzeugen in Starlark.

**1. Ordner anlegen.** Die Skills liegen im Skill-Verzeichnis, standardmäßig `skills/` neben Mira. Dort legst du einen Ordner an. Sein Name ist der Name des Skills: kleine Wörter mit Bindestrichen, zum Beispiel `blumen`. Läuft Mira im Container, legst du einen eigenen Skill-Ordner in den Ordner `config` (im Container unter `/etc/mira`) und trägst ihn zusätzlich unter `skills.dirs` in der `mira.yaml` ein. Die mitgelieferten Skills bleiben dabei erhalten.

**2. `SKILL.md` schreiben.** Die Datei beginnt mit einem Kopfbereich zwischen zwei Zeilen `---`, danach folgt die Anleitung als Text:

- `name`: genau der Name des Ordners.
- `description`: ein Satz, wann der Skill gebraucht wird. Mehr sieht Mira nicht, bis sie den Skill öffnet; ist der Satz gut, öffnet sie ihn zur rechten Zeit.
- Optional unter `metadata:` → `mira:`:
  - `label`: der Name des Skills auf Miras Seite, kurz (`Müllabfuhr`); ohne zeigt die Seite den Namen des Ordners.
  - `settings`: Angaben, die jeder Haushalt selbst einträgt, jeweils mit einem kurzen `label` (der Name auf Miras Seite, etwa „MQTT-Broker“; ohne ihn zeigt sie den Schlüssel), einer `description` (die erscheint auch in Fehlermeldungen) und `required: true`, wenn der Skill ohne sie nicht arbeiten kann.
  - `jobs`: Auftragsvorlagen: was der Skill zu festen Zeiten tun kann. Jede Vorlage hat einen festen Namen (`liste`), ein `label` (ihr kurzer Name auf der Seite, etwa „Morgen-Briefing“), eine `description` für die Seite, `parameters` (Werte, die jeder Auftrag selbst bekommt, aufgebaut wie Einstellungen; `template`, `cron`, `model` und `enabled` sind als Name vergeben), den `task` mit `{{parameter}}` und den Einstellungen des Skills, und unter `first` die Aufträge, die der Skill mitbringt (`- { name: morgens, cron: "0 7 * * *", parameters: { … } }`). Unter `uses` nennt eine Vorlage andere Skills (`uses: [kurioses]`), deren Werkzeuge ihr Lauf bekommt, solange sie eingeschaltet sind; die Seite zeigt das als „nutzt: kurioses“. `cron` ist die Zeit (fünf Felder, zum Beispiel `0 10 * * 0` für sonntags um 10 Uhr). `{{since}}` im `task` ist, wann dieser Auftrag zuletzt lief, beim ersten Lauf das `window` der Vorlage (Standard `24h`) vor jetzt: So bringt ein Auftrag, der zweimal am Tag läuft, nichts doppelt. `{{since_utc}}` ist dieselbe Zeit in UTC (`2026-11-30T17:00:00Z`), für ein Werkzeug, das die Zeit so will, etwa die Suche auf X. Welche Aufträge laufen, legt der Nutzer beim Skill fest (siehe „Zeitplan“). Die ältere Form `schedules` (eine Liste mit `name`, `cron`, `task`) geht weiter: Jeder Eintrag ist eine Vorlage und ein Auftrag gleichen Namens. Das Ergebnis ist entweder nichts (`importance: 0`, `spoken` leer) oder eine kurze Nachricht an das Haus. Mit `per_person: true` läuft die Aufgabe einmal für jede Person, die Mira persönlich erreicht (eigener Kanal oder „allein zu Hause bin ich“). Eingesetzt werden `{{person}}` (der Name), `{{person_login}}` (der Login-Name in Home Assistant, „-“ ohne) `{{person_calendar}}` (die eigenen Kalender der Person, mit Komma; „-“ ohne) und `{{person_list}}` (die eigenen To-do-Listen, genauso; „-“ ohne). Mira gibt dazu, was sie über die Person weiß, und die Nachricht geht an diese Person statt ans Haus. Mit `to` geht die Nachricht an genau eine Person, meist aus einer Einstellung (`to: "{{empfaenger}}"`, der Name, Schlüssel oder Login der Person): Die Aufgabe läuft einmal, und die Nachricht kommt sofort und nur über die Kanäle dieser Person (etwa Telegram), wird also nie vorgelesen; in der Ruhezeit wartet sie bis zum Morgen. Gut für eine Liste mit Links. `to` und `per_person` schließen sich aus. Mit `owner` liest ein Lauf im Namen einer Person (`owner: "{{fuer}}"`, ihr Name, Schlüssel oder Login): ihre eigenen Kalender, Listen und Erinnerungen; mit `owner: alle` die aller Personen. Ohne `owner` liest ein Lauf nur, was dem Haus gehört; `to` legt nur fest, wohin die Nachricht geht. `owner` und `per_person` schließen sich aus, denn `per_person` läuft schon für jede Person in ihrem Namen. Eine Nachricht aus einem Zeitplan ist höchstens „wichtig“ (2) und wartet nachts bis zum Morgen. Mit `urgent: true` darf der Zeitplan „dringend“ (3) melden: Das geht sofort an alle, auch in der Ruhezeit. Nimm das nur, wo es wirklich darauf ankommt, wie bei amtlichen Unwetterwarnungen.
  - `target`: macht aus dem Skill einen Vorgang über mehrere Gespräche, mit Rückfragen oder als Ablauf Schritt für Schritt (siehe unten).
  - `takes`: die Art von Nachricht, die der Skill als Vorgang aufnimmt: `appointment` (ein Termin), `todo` (ein To-do mit Frist), `voicemail` (eine Nachricht auf dem Anrufbeantworter), `device` (ein neu gefundenes Gerät), `deadline` (eine Frist, auf die der Skill `fristen` achtet), `question` (die Frage einer Automation, Skill `frage`). Miras Postfach sucht in Dokumenten und Mails nur nach Arten, die ein eingeschalteter Skill aufnimmt. Jede Art nimmt höchstens ein eingeschalteter Skill auf; nehmen zwei dieselbe, zeigt Miras Seite bei beiden ein Problem und keiner nimmt sie auf, bis du einen ausschaltest. Ein solcher Skill braucht `announce`, neben `takes`: wie Mira die Nachricht ansagt und zum Vorgang überleitet (Beispiele: `termin`, `todo`); hat sein Ziel Felder, auch einen Abschnitt `inbox` mit `extract` und `fields` (siehe „Eine eigene Art für Miras Postfach“ unten).
  - `random`: Achsen, aus denen Mira zufällig zieht, damit ein Quiz oder eine Geschichte nicht jedes Mal gleich ausfällt: je Achse eine Liste von Werten (`schwierigkeit: [leicht, mittel, schwer]`), auf Wunsch mit einer Liste darunter je Wert (`thema: { Tiere: [Vögel, Insekten] }`). Was der Nutzer selbst festlegt („Fragen zu Tieren“), bleibt fest; den Rest zieht Mira. Im Text sagt der Skill, wann Mira ziehen soll (das Werkzeug `random_pick`). Beispiele: `quiz`, `vokabeln`, `musikquiz`, `geschichte`.
  - `mail`: macht aus dem Skill eine Mail-Anwendung (siehe unten).
  - `chapter`: das Kapitel dieser Anleitung zum Skill, mit seinem Schlüssel (`cooking`). In der Anleitung steht der Schlüssel unsichtbar über der Überschrift, in jeder Sprache derselbe. Miras Seite zeigt beim Skill einen Link dorthin. Eine Übersetzung (`SKILL.en.md`) nennt ihn nicht noch einmal.
  - `countries`: die Länder, für die der Skill gemacht ist, als Kürzel aus zwei Großbuchstaben (`countries: [DE]`), wenn er Dienste eines Landes nutzt (Schulferien, amtliche Warnungen, ein Sender). In einem Haus, das in Home Assistant auf ein anderes Land gestellt ist, zeigt Miras Seite den Skill als „nur für Deutschland“; einschalten lässt er sich trotzdem. Ohne die Angabe passt der Skill überall.
  - `excludes`: Skills, die nicht gleichzeitig mit diesem an sein können (`excludes: [kochen]`); das gilt in beide Richtungen. Schaltest du auf Miras Seite den einen ein, fragt sie, ob sie den anderen ausschalten soll; stehen beide in der `mira.yaml` an, startet der Skill mit `excludes` nicht, und die Seite sagt, warum.
- Der Text unter dem Kopfbereich ist die Anleitung für Mira, in der Du-Form. Wo `{{name}}` steht, setzt Mira die Einstellung `name` ein. Wo das Haus liegt, weiß Mira aus Home Assistant (Einstellungen → System → Allgemein): `{{ home.latitude }}`, `{{ home.longitude }}` und `{{ home.name }}` setzt sie ein, wenn der Skill gebraucht wird; eine Einstellung dafür ist nicht nötig.

**3. Einschalten.** Ein Skill läuft erst, wenn er in der `mira.yaml` unter `skills` steht, mit seinen Einstellungen darunter. Hat er keine, genügt der Name mit `{}` dahinter. Mit `enabled: false` schaltest du ihn aus, ohne seine Einstellungen zu verlieren. Die mitgelieferten Skills für Aufgaben (`aufgabe`, `aufgabe-aendern`, `ueberwachung-anbieten`), Routinen (`routine-anbieten`), Merken, Termine (`termin`, `termin-absagen`), To-dos, Wecker, Kochen, Regeln, Miras Postfach, Pakete und Nachdenken sind ohne Eintrag an; auch sie schaltest du mit `enabled: false` aus, etwa wenn du einen eigenen Ersatz schreibst.

**Einen mitgelieferten Skill anpassen.** Die mitgelieferten Skills stecken im Container unter `/app/skills` und werden bei jedem Update ersetzt. Willst du einen ändern, kopierst du ihn in deinen eigenen Skill-Ordner:

1. Kopieren, zum Beispiel `kochen`: `docker cp mira:/app/skills/kochen ./config/meine-skills/` (statt `mira` der Name deines Containers).
2. Den Ordner `meine-skills` (im Container `/etc/mira/meine-skills`) in der `mira.yaml` **vor** die mitgelieferten setzen. Mira nimmt von gleichnamigen Skills den aus dem ersten Ordner:
   ```yaml
   skills:
     dirs: [/etc/mira/meine-skills, skills]
   ```
3. Mira neu starten. Jetzt gilt deine Fassung, und du kannst sie auch auf Miras Seite unter **Skills** bearbeiten.

Deine Kopie bleibt bei Updates, wie sie ist; Verbesserungen an der mitgelieferten Fassung bekommst du dann nicht mehr. Löschst du die Kopie, gilt nach einem Neustart wieder die mitgelieferte.

**Beispiel: Blumen gießen.** Der Ordner `skills/blumen` enthält die Datei `SKILL.md`:

```markdown
---
name: blumen
description: Welche Pflanzen wann gegossen werden; erinnert sonntags ans Gießen.
metadata:
  mira:
    settings:
      pflanzen:
        label: Pflanzen
        description: Die Pflanzen mit ihrem Rhythmus, zum Beispiel "Farn jeden Sonntag, Kaktus am ersten Sonntag im Monat".
        required: true
    jobs:
      giessen:
        description: Sonntags ans Gießen erinnern
        task: >-
          Heute ist Sonntag. Welche dieser Pflanzen müssen heute gegossen werden: {{pflanzen}}?
          Ist keine dran: importance 0 und spoken leer. Sonst: importance 1, und spoken
          nennt kurz, was gegossen werden muss.
        first:
          - { name: sonntags, cron: "0 10 * * 0" }
---
# Blumen gießen

Die Pflanzen dieses Haushalts und ihr Rhythmus: {{pflanzen}}

Fragt jemand, wann etwas gegossen werden muss, antworte aus dieser Liste und
rate nicht. Fehlt eine Pflanze in der Liste, sag das ehrlich.
```

In der `mira.yaml` wird der Skill eingeschaltet:

```yaml
skills:
  blumen:
    pflanzen: "Farn jeden Sonntag, Kaktus am ersten Sonntag im Monat"
```

Danach Mira neu starten. „Wann muss der Kaktus gegossen werden?“ beantwortet sie aus der Liste, und sonntags um 10 Uhr meldet sie sich von selbst. Den Auftrag probierst du unter **Zeitplan** oder beim Skill unter **Geplante Aufträge** mit **Jetzt ausführen** oder mit `mira skill blumen` sofort aus.

**Wenn etwas nicht stimmt:** Mira startet trotzdem, nur der betroffene Skill läuft nicht. Im Log steht `skill not started` mit einem Satz, was falsch ist, zum Beispiel „Die Einstellung „pflanzen“ fehlt in der mira.yaml unter skills.blumen“. Dieselbe Meldung zeigt Home Assistant unter Einstellungen → System → **Reparaturen**. Nach der Korrektur startest du Mira neu; die Meldung verschwindet, sobald der Skill läuft.

### Ein Vorgang mit Rückfragen

Manches braucht mehrere Angaben, die Mira erst erfragen muss, und endet mit einer Aktion in Home Assistant. Dafür gibt es `target` mit Feldern. Mira sammelt die Felder über mehrere Gesprächszüge, fragt nach, was fehlt, und ruft am Ende die Aktion auf, die der Skill festlegt. Das Modell füllt nur die Felder; welche Aktion läuft, steht im Skill.

**Beispiel: Kaffee.** Du hast in Home Assistant ein Skript `script.kaffee`, das eine Variable `staerke` nimmt. Der Skill `skills/kaffee/SKILL.md`:

```markdown
---
name: kaffee
description: Kaffee an der Maschine kochen („Mach mir einen Kaffee“, „einen starken bitte“).
metadata:
  mira:
    target:
      timeout: 5m
      fields:
        - name: staerke
          description: Wie stark der Kaffee sein soll
          enum: [mild, normal, stark]
      finish:
        action: script.kaffee
        data:
          staerke: "{{ staerke }}"
---
# Kaffee

Sagt der Nutzer nicht, wie stark, frag kurz: „Mild, normal oder stark?“ Sag danach
in einem Satz, dass der Kaffee läuft.
```

- **Felder** (`fields`): `name`, `description` (danach richtet sich Mira beim Fragen), auf Wunsch `optional: true`, `enum` (nur diese Werte), `list: true` (mehrere Werte, einer pro Zeile), `reading_required: true` (Miras Postfach muss es beim Lesen eines Dokuments ausfüllen) und `check`, eine eingebaute Prüfung: `entities` (Geräte im Haus), `calendar_writable`, `calendar_event`, `todo_list`, `tasks.find` (eine bestehende Aufgabe), `hook.check` (eine eigene Regel).
- **Abschluss** (`finish`): eine Aktion von Home Assistant mit `data`. In `{{ … }}` setzt Mira die Felder ein, dazu den Ort: `{{ area }}`, `{{ area_name }}`, `{{ satellite }}`, `{{ satellite.device }}` (der ESPHome-Name des Satelliten) und `{{ person }}`, falls bekannt. Leere Werte bleiben stehen; mit `omit_empty: true` fallen sie weg. Statt einer Aktion geht auch ein eingebauter Abschluss: `memory.save`, `tasks.automation`, `tasks.edit` (eine Aufgabe ändern), `calendar.create` (einen Termin eintragen), `calendar.delete`, `todo.create` (ein To-do auf die Liste der Person setzen), `alarm.set` (Miras Wecker stellen, mit `time`, `days`, `music`, `music_kind`, `light` und dem Ort), `hook.save` (eine eigene Regel speichern), `message.send` (sagt das Feld `message` als Nachricht des Vorgangs).
- `confirm: true` lässt Mira vor der Aktion fragen. `undo` nennt eine zweite Aktion, die das Ausgeführte zurücknimmt, wenn du korrigierst („Nein, mild“). `timeout` ist, wie lange Mira auf eine Antwort wartet (Vorgabe 15 Minuten).
- Ein Feld kann auch ein **Agent** füllen (siehe „Eigene Agenten“): `agent: gezeiten` und `input: { tag: "{{ datum }}" }`. Mira startet ihn, sobald die Felder da sind, die seine Eingabe nennt (`{{ request }}` ist deine Bitte), und fragt dich nicht danach. Mehrere Agenten laufen gleichzeitig; sind alle Felder da, geht es weiter wie sonst. Klappt es bei einem Agenten nicht, fragt Mira dich nach dem Feld. Am Satelliten wartet Mira bis zu 10 Sekunden auf einen Agenten, den sie zu Beginn startet; ist er schneller, geht es in derselben Antwort weiter. Sonst meldet sie sich mit dem Ergebnis an dem Satelliten, an dem du gefragt hast.
- Was in Home Assistant nur mit Ja geschaltet wird (Schlösser, Alarm, das Label „Mira: nachfragen“), fragt auch hier nach.

Die mitgelieferten Skills `wecker`, `termin` und `todo` sind weitere Beispiele.

**Mehr für ein Ziel:**
- **Abschluss mit einem Werkzeug des Skills:** `finish: { tool: <skill>__<werkzeug> }` ruft dieses Werkzeug des Skills auf (das seines MCP-Servers oder ein Starlark-Werkzeug), mit den Feldern als Argumente, nach ihren Namen. Das Ja der Person ist die Bestätigung des Werkzeugs; seine Antwort ist die Nachricht des Vorgangs. Der Aufruf sagt in seinem `_meta`, dass er der Abschluss eines Vorgangs ist (`io.mira-assist/thread`), was ein Aufruf des Modells nie tut; so kann ein Server einen Schritt erst nach dem Ja zulassen.
- **Vorschläge zur Auswahl:** `chosen: <feld>` nennt das Feld, in das ein gewählter Vorschlag kommt; die Vorschläge sind die Zeilen des Felds `proposals`. Einen zu wählen ist das Ja der Person.
- **Privat nachfragen:** Mit `private: true` wird der Vorschlag nicht im Raum gesagt, sondern geht als private Nachricht an die Person des Vorgangs, in Telegram und der Companion-App mit Knöpfen: Ja und Nein, oder einer je Vorschlag. Ein Tipp antwortet; eine getippte Antwort geht auch. `labels` benennt die Knöpfe je Sprache (`de`, `en`, `it`): `yes`, `no`, `choose` (mit `{n}` für die Nummer des Vorschlags), `other` (die Person sagt, was stattdessen), `dismiss`, `ask` (die Frage nach `other`). Ohne privaten Kanal fragt Mira wie gewohnt im Gespräch.
- **Eine eigene Art für Miras Postfach:** Ein Skill mit `takes: <art>` bekommt, was die Auswertung der Mails und Dokumente als diese Art findet (siehe „Miras Postfach“); sein Abschnitt `inbox` sagt, wie: `extract`, woran diese Art zu erkennen ist, `fields`, welche Felder seines Ziels die Auswertung ausfüllt, jedes mit einer Beschreibung für das Lesen (die Beschreibungen im Ziel sind fürs Gespräch). Nur Felder des Ziels dürfen dort stehen, und jedes mit `reading_required` muss dort stehen. Ohne `extract` und `fields` lädt der Skill nicht, und seine Karte sagt, warum. Beispiel: `termin` (`title`, `proposals` als Liste, `description`).

<!-- id: plans -->
### Ein Ablauf Schritt für Schritt

Manches dauert länger als ein Gespräch: ein Rezept, ein Training, eine Aufbauanleitung. Dafür gibt es `target` mit `plan: true`. Mira schreibt am Anfang selbst einen Plan, ein Markdown-Text mit den Schritten als Kästchen, und arbeitet ihn dann mit dir ab.

**Beispiel: Training.** `skills/training/SKILL.md`:

```markdown
---
name: training
description: Ein kurzes Training Schritt für Schritt anleiten („Lass uns trainieren“); danach „weiter“, „nochmal“, „zurück“.
metadata:
  mira:
    target:
      plan: true
      timeout: 30m
---
# Training

Frag, wie viel Zeit der Nutzer hat. Schreib dann mit thread_plan (write) einen
Plan: eine Überschrift, darunter die Übungen als Kästchen, jede mit Dauer oder
Wiederholungen, zum Beispiel „- [ ] 30 Sekunden Hampelmann“. Lies immer nur eine
Übung vor. Bei „weiter“ hakst du sie ab (check) und liest die nächste vor, bei
„zurück“ öffnest du die letzte wieder (uncheck). Biete bei Übungen mit Dauer
einen Timer an.
```

Den Rest macht Mira von selbst:
- Der Plan gehört zu einem Vorgang. Ohne weitere Angabe gehört der Vorgang der Person, die ihn begonnen hat, und folgt ihr an jeden Satelliten und zu Telegram; erkennt Mira niemanden, gehört er dem Raum. Mit `bound: room` unter `target` gehört er immer dem Raum, in dem er begonnen wurde, und jeder dort kann weitermachen (so bei `kochen` und `quiz`); mit `bound: house` gehört er dem ganzen Haus. Der Plan überdauert das Gespräch: Auch Minuten später, in einem neuen Gespräch, weiß Mira, wo ihr seid.
- Solange er läuft, sieht Mira den zuletzt erledigten, den aktuellen und den nächsten Schritt sowie die Anleitung des Skills. Den ganzen Plan liest sie bei Bedarf nach.
- Jeder Schritt startet die Frist (`timeout`, Vorgabe 1 Stunde) neu. Sind alle Schritte erledigt, bleibt der Ablauf noch 30 Minuten offen, falls doch noch etwas ist (`done_after`, etwa `done_after: 5m`); dann endet er. „Hör auf“ beendet ihn sofort.
- Im Reiter **Pläne** auf Miras Seite sieht jeder im Haus den laufenden Plan und kann ihn dort mit **Beenden** beenden.
- Stammt der Plan aus dem Netz (etwa ein Rezept), fragt Mira, solange er läuft, nach, bevor sie sich etwas merkt oder etwas weitergibt.
- Ein Plan ohne Kästchen geht auch (etwa ein Menü); dann sieht Mira nur, dass es ihn gibt, und liest ihn bei Bedarf.

Der mitgelieferte Skill `kochen` ist ein ausführliches Beispiel; `quiz` und `vokabeln` sind kürzere.

### Klänge, Karten und Weiterhören

Am Satelliten kann ein Skill mehr als sprechen. Vier Werkzeuge stehen Mira dafür zur Verfügung; die Anleitung des Skills sagt, wann sie sie nimmt:

- **`sound_play`** spielt einen von Miras Klängen auf dem Lautsprecher des Satelliten, an dem gesprochen wird: `fanfare_big` (großer Erfolg), `fanfare` (Erfolg) und `too_bad` (hat nicht geklappt). Mira spricht erst weiter, wenn der Klang vorbei ist. Läuft gerade Musik oder Radio, unterbricht der Klang sie nur kurz, danach läuft sie weiter. Das Quiz nutzt das am Ende.
- **`display_card`** zeigt eine Karte auf dem Bildschirm des Satelliten: ein Bild über den ganzen Bildschirm, darüber ein Titel und eine Zeile. Das geht an einem Echo Show mit TECHO5. Was auf der Karte steht, sagt Mira trotzdem.
- **`clip_play`** spielt einen kurzen Ausschnitt von einer Web-Adresse nach Miras Antwort, mit eigenem Titel statt dem des Stücks; so verrät der Echo Show beim Musik-Quiz nichts. Solange er läuft, hört der Satellit nicht von selbst zu.
- **`keep_listening`** lässt den Satelliten nach Miras Antwort noch einmal zuhören, ohne Aktivierungswort, auch wenn die Antwort keine Frage ist. Gut, wenn gleich ein kurzes Wort kommt, etwa „weiter“.

An einem Satelliten ohne Lautsprecher oder Bildschirm und bei Telegram passiert dabei einfach nichts.

### Ein Skill bringt Automationen und Skripte mit

Ein Skill kann Teile für Home Assistant mitbringen: Blueprints im Ordner `blueprints/` neben der `SKILL.md`. Daraus legt Mira beim Start Automationen und Skripte in Home Assistant an, mit Werten aus den Einstellungen des Skills.

```yaml
metadata:
  mira:
    automations:
      - id: gelandet
        blueprint: gelandet.yaml           # ein Automations-Blueprint (domain: automation)
        alias: "Mira: verfolgter Flug gelandet"
        inputs:                            # nur, wenn der Blueprint Eingaben hat
          empfaenger: "{{ empfaenger }}"   # aus den Einstellungen des Skills
    scripts:
      - id: abfrage
        blueprint: flug.yaml               # ein Skript-Blueprint (domain: script)
        alias: "Mira Flug"
        description: Verfolgt einen Flug, sagt seinen Stand oder hört damit auf.
```

- **Blueprints** speichert Mira unter `mira_skills/<skill>/` in Home Assistant. In ihrer Beschreibung steht `mira-version: N`; hebst du die Zahl an, ersetzt Mira den alten Blueprint beim nächsten Start. Das geht nur, solange seine Eingaben gleich bleiben (keine weg, keine umbenannt, neue mit einem Standardwert); sonst bleibt der alte, und unter Reparaturen steht, welche Eingabe nicht passt. Eine echte Änderung der Eingaben ist eine neue Datei. Von den YAML-Tags von Home Assistant ist in einem Skill-Blueprint nur `!input` erlaubt; einen mit `!include`, `!secret` oder `!env_var` speichert Mira nicht, und unter Reparaturen steht, welcher Tag in welcher Zeile stört.
- **Automationen** heißen `mira_skill_<skill>_<id>` und tragen das Label „Mira“. Ändern sich die Einstellungen, legt Mira sie mit den neuen Werten neu an.
- **Skripte** legt Mira ebenso an, gibt sie aber nicht für Assist frei. Jedes wird ein Werkzeug des Skills, `<skill>__<id>` (hier `flug__abfrage`), mit der `description` und den Feldern des Blueprints; es steht erst im Gespräch, wenn der Skill geöffnet ist. Wann das Modell es nutzt, schreibst du in den Text der `SKILL.md`.
- **Gelöscht** wird nichts: Schaltest du den Skill aus, bleiben Blueprints, Automationen und Skripte in Home Assistant, bis du sie selbst entfernst.

### Ein Skill mit eigenem MCP-Server

Ein Skill kann einen MCP-Server mitbringen. Dessen Werkzeuge stehen in keinem Gespräch, bis Mira den Skill öffnet; dann bleiben sie für den Rest dieses Gesprächs da, und nur die, die der Skill nennt. Mit `conversation: false` kommen sie gar nicht ins Gespräch: Dann nutzen sie nur die Agenten und Zeitpläne des Skills. So füllen 44 Werkzeuge eines Servers nicht jeden Prompt. Adresse und Token kommen aus den Einstellungen des Skills; ein geheimer Token erreicht nie das Modell.

**Beispiel: Paperless.** Der mitgelieferte Skill `paperless` sucht in deinen Dokumenten aus Paperless-ngx („Such in meinen Dokumenten nach der Rechnung vom Schornsteinfeger und nenn mir den Betrag“). Er nutzt den MCP-Server [baruchiro/paperless-mcp](https://github.com/baruchiro/paperless-mcp), der als eigener Container läuft:

```sh
docker run -d --name paperless-mcp --restart unless-stopped -p 3000:3000 \
  -e PAPERLESS_URL=http://paperless:8000 ghcr.io/baruchiro/paperless-mcp --http --port 3000
```

In `mira.yaml`:

```yaml
skills:
  paperless: { url: http://localhost:3000/mcp, token: ${PAPERLESS_TOKEN} }
```

Im Skill steht dazu der Abschnitt `mcp` (dieselben Felder wie unter `mcp_servers`, dazu `tools`):

```yaml
metadata:
  mira:
    settings:
      url:   { description: Adresse des MCP-Servers, required: true }
      token: { description: API-Token, required: true, secret: true }
    mcp:
      url: "{{ url }}"
      token: "{{ token }}"
      web_content: true                              # was er liefert, ist fremder Text
      read_only: true                                # nur lesende Werkzeuge
      conversation: false                            # nicht ins Gespräch, nur für den Agenten
      tools: [query_documents, get_document_content]  # nur diese
    agents:
      paperless.recherche:                           # sucht mit diesen Werkzeugen, gibt nur das Ergebnis zurück
        tools: [paperless__query_documents, paperless__get_document_content, calculate]
        conversation: true                           # das Gespräch kann ihn aufrufen
        # … description, instructions und weitere Felder wie unter „Eigene Agenten“
```

Die Werkzeuge heißen für die Agenten `<skill>__<werkzeug>`. So kommen die Dokumente nie ins Gespräch, nur das Ergebnis des Agenten. `read_only: true` sagt, dass der Server nur liest; nur dann dürfen auch Mira-Aufgaben im Hintergrund seine Werkzeuge nutzen. Liest und schreibt ein Server, ohne seine Werkzeuge selbst zu kennzeichnen, nennt `read_only_tools` die, die nur lesen (`read_only_tools: [get_state]`); die übrigen gelten als schreibend.

`tools` ist die Kontrolle: Wer den Skill schreibt, entscheidet, was Mira mit dem Server darf. Ist der Server nicht erreichbar, startet Mira trotzdem; der Skill ist da, nur ohne seine Werkzeuge, und Home Assistant zeigt es unter **Reparaturen**. Mit einem lokalen Modell rechnet der erste Zug nach dem Öffnen des Skills den Prompt neu, weil Werkzeuge dazukommen; das dauert dann einmal länger.

### Ein Skill bringt ein Programm mit

Ein Skill kann das Programm für seinen MCP-Server selbst mitbringen, als einzelne ausführbare Datei, die Mira beim Start herunterlädt. Im Skill stehen dafür Adresse und SHA-256-Summe je Architektur; Mira nimmt ihre eigene (`amd64` oder `arm64`) und startet nur eine Datei, deren Summe stimmt. Eine neuere Version holt sie nie von selbst: Sie kommt nur mit einer neuen Fassung des Skills.

```yaml
metadata:
  mira:
    program:
      name: korb
      version: 0.9.0
      url: https://github.com/miraassist/rewe-cli/releases/download/v0.9.0/korb_linux_{{ arch }}
      sha256: { amd64: "…", arm64: "…" }
    mcp:
      transport: stdio
      command: "{{ programm }}"        # leer: das Programm oben
      args: [mcp]
      env: ["KORB_CONFIG_DIR={{ data }}"]
      setup:
        - { tool: login_start, label: Bei REWE anmelden }
```

- **`{{ data }}`** ist ein eigener Ordner des Skills neben der `mira.yaml` (`skill-data/<skill>`), der Neustarts und Updates übersteht; dort hält das Programm seinen Zustand, etwa eine Anmeldung. Er ist auch das Arbeitsverzeichnis des Programms.
- **`setup`** nennt Werkzeuge des Servers, die nur ein Admin auf der Seite aufruft, unter **Einrichten** im Eintrag des Skills: je eines eine Schaltfläche, die Felder kommen aus dem Schema des Werkzeugs. Ein Modell bekommt sie nie, außer `tools` nennt eines auch (etwa `status`).
- Bleibt `command` leer, startet Mira das geladene Programm; mit einer Einstellung darin kann man ein eigenes nehmen.
- Programme liegen unter `programs/` neben der `mira.yaml`. Klappt der Download nicht oder stimmt die Summe nicht, zeigt Home Assistant das unter **Reparaturen**, und Mira versucht es nach 10 Minuten wieder.

### Ein Skill mit Anmeldung bei einem Dienst

Manche Dienste wollen, dass man sich anmeldet (OAuth), statt einen festen Schlüssel zu nehmen; X ist so einer. Ein Skill beschreibt die Anmeldung im Abschnitt `oauth`, und jeder, der ihn nutzt, legt beim Dienst seine eigene App an und trägt deren Client-ID und Secret auf der Seite **Verbindungen** ein. Die Anmeldung selbst macht Home Assistant über My Home Assistant; die Tokens bekommt Mira, die sie auch erneuert. Das Modell sieht sie nie.

```yaml
metadata:
  mira:
    oauth:
      name: X                                    # so heißt der Dienst auf der Seite
      authorize_url: https://x.com/i/oauth2/authorize
      token_url: https://api.x.com/2/oauth2/token
      scopes: [tweet.read, users.read, offline.access]
      pkce: true                                 # wenn der Dienst es verlangt
      token_auth: basic                          # Secret als HTTP Basic; sonst post
      api:                                       # optional: für die Werkzeuge des Skills
        - url: https://api.example.com/v1/
          methods: [GET, POST]
    mcp:
      url: https://api.x.com/mcp
      token: oauth                               # das Token der Verbindung
```

- Mit `mcp` und `token: oauth` bekommt der MCP-Server des Skills das Token der Verbindung.
- Mit `api` bringt der Skill seine Werkzeuge in Starlark mit (nächster Abschnitt). Das Token geht nur an die Adressen, die dort stehen.
- Ist der Skill nicht verbunden, versucht Mira den Server gar nicht erst und sagt beim Öffnen des Skills, dass die Verbindung fehlt.

### Ein Skill bringt Werkzeuge in Starlark mit

Manche Skills kommen ohne Code aus. Andere bringen Skripte, Blueprints oder Automationen für Home Assistant mit, ein Programm, oder Werkzeuge in Starlark, einer kleinen Sprache, die aussieht wie Python. So bekommt ein Skill feste Werkzeuge für die Web-API eines Dienstes, wie bei einem MCP-Server, ohne dass du einen Server schreibst: `strava` und `youtube` mit Anmeldung, `boerse` und `homebox` ohne.

Wohin die Werkzeuge dürfen, steht im Abschnitt `api`: bei einem Skill mit Anmeldung im Abschnitt `oauth` (oben), bei einem ohne Anmeldung direkt unter `mira`:

```yaml
metadata:
  mira:
    api:
      - url: https://query1.finance.yahoo.com/
        methods: [GET]                         # ohne Angabe nur GET
```

Braucht ein Dienst ohne Anmeldung einen Schlüssel, nennt ihn der Eintrag unter `api` aus den Einstellungen des Skills; die Adresse kann ebenso aus einer Einstellung kommen. Mira schickt den Schlüssel als `Authorization: Bearer …` mit, nur an Adressen unter diesem Eintrag; die `tools.star` sieht ihn nie. `http` geht wie `https`, etwa für einen Dienst im Heimnetz:

```yaml
metadata:
  mira:
    settings:
      url: { description: Die Adresse deines HomeBox, required: true }
      token: { description: Ein API-Key aus HomeBox, required: true, secret: true }
    api:
      - url: "{{ url }}/api/v1/"
        methods: [GET, POST, PATCH]
        token: "{{ token }}"
```

Die Werkzeuge stehen in der Datei `tools.star` im Ordner des Skills. Jede Funktion, deren Name nicht mit `_` beginnt, ist ein Werkzeug `<skill>__<funktion>`; Funktionen mit `_` sind Helfer. Was das Werkzeug tut und welche Angaben es braucht, steht im Docstring der Funktion:

```python
def suche(thema, tage = 7):
    """Sucht Videos zu einem Thema. Kostet 101 Einheiten.

    Args:
      thema (str): Suchbegriffe in wenigen Wörtern.
      tage (int): Nur Videos der letzten so vielen Tage, 1 bis 30.
    """
    if tage < 1 or tage > 30:
        fail("tage ist 1 bis 30, nicht %d" % tage)
    r = api.get("https://www.googleapis.com/youtube/v3/search", params = {
        "part": "snippet", "type": "video", "q": thema,
        "publishedAfter": time.now() - tage * 24 * time.hour,
    })
    if not r.ok:
        fail("YouTube antwortet %d" % r.status)
    return [i["id"]["videoId"] for i in r.json["items"]]
```

- **Der Docstring:** Der Text vor `Args:` ist die Beschreibung, die das Modell liest. Unter `Args:` steht jede Angabe mit ihrem Typ: `str`, `int`, `float`, `bool` oder `list` (eine Liste von Texten). Eine Angabe mit Standardwert ist freiwillig. Mira prüft die Angaben des Modells, bevor die Funktion läuft.
- **Was eine Funktion kann:** `api.get(adresse, params = {...})` holt etwas vom Dienst, nur an die Adressen unter `api`, bei einem Skill mit Anmeldung mit dem Token der Verbindung, sonst mit dem Schlüssel des Eintrags, wenn er einen nennt; jede Anfrage nennt sich `Mira/<Version> (https://github.com/miraassist/mira-app)`; Mira setzt die Werte richtig in die Adresse, `None` lässt sie weg, eine Zeit wird ISO-Zeit. Die Antwort hat `status`, `ok`, `text` und `json`. Dazu gibt es `json`, `time`, `math`, die Einstellungen des Skills als `settings` (nur die nicht geheimen), `fail("…")` für eine Meldung an das Modell und `print(…)` fürs Log. Sonst nichts: keine Dateien, kein anderes Netz.
- **Nur rechnen:** Ein Werkzeug, das nur rechnet, braucht keinen Abschnitt `api`; es erreicht dann keine Adresse.
- **Miras Werkzeuge lesen:** `mira.tool(name, args)` ruft eines von Miras Werkzeugen auf, etwa eines MCP-Servers, mit seinem vollen Namen (`<server>__<werkzeug>`). Erlaubt sind nur Werkzeuge, die nur lesen und keinen fremden Text liefern, und nur die, die der Skill unter `tools:` → `reads:` nennt. Die Antwort hat `ok`, `text`, `json` und `error`; ein Werkzeug, das es gerade nicht gibt, ist `ok = False`, kein Abbruch. So trägt das Modell keine Daten von einem Werkzeug zum anderen, und gerechnet wird im Werkzeug.
- **Zustände einer Integration lesen:** `ha.entities(integration)` listet die Entitäten einer Integration, die der Skill unter `tools:` → `integrations:` nennt (`entity_id`, `unique_id`, `name`), und `ha.state(entity_id)` liest den Zustand einer davon mit allen Attributen (`ok`, `state`, `attributes`, `error`). Nur Entitäten, die für Assist freigegeben sind; so liest ein Skill auch Attribute, die Home Assistants eigene Werkzeuge nicht zeigen (etwa eine Liste von Angeboten).
- **Ein Rezept für die Kochseite behalten:** `mira.keep_recipe(titel, bild)` legt Titel und Bildadresse eines Rezepts an den Plan des offenen Vorgangs des Skills; die Kochseite auf dem Echo Show zeigt sie. Nur für einen Skill mit Ablauf und Plan (`target` mit `plan: true`).
- **Schreiben:** `api.post`, `api.put`, `api.patch` und `api.delete` dürfen nur Werkzeuge, die der Skill unter `tools:` → `writes:` nennt; ein schreibendes Werkzeug fragt nach, wenn vorher fremder Text im Spiel war, eins unter `confirm:` fragt immer.
- **Grenzen:** Ein Werkzeug darf höchstens 60 Sekunden laufen, jede Anfrage 20. Braucht ein Aufruf mehr als 256 MB Speicher, endet er; eine Antwort des Werkzeugs über 1 MB wird abgewiesen.
- **Alles im Einzelnen** steht in der „Referenz: Werkzeuge in Starlark“ gleich danach.
- **Fehler finden:** Stimmt etwas in `tools.star` nicht, startet der Skill nicht; unter **Reparaturen** und auf seiner Seite steht, in welcher Zeile was falsch ist. Unter Fähigkeiten → Skills → dein Skill → **Ausprobieren** rufst du ein Werkzeug selbst auf und siehst jede Anfrage mit Adresse, Status und dem Anfang der Antwort, jede Ausgabe von `print` und bei einem Fehler die Zeile. Im Log steht zu jeder Anfrage eine Zeile.

### Ein Skill in einer anderen Sprache

Ein Skill ist in einer Sprache geschrieben (`language` unter `metadata.mira`, ohne Angabe Deutsch). Möglich sind `de`, `en` und `it`. Neben dem `SKILL.md` bringt eine Datei `SKILL.en.md`, `SKILL.it.md` (oder `SKILL.de.md` für einen englisch geschriebenen Skill) seine Texte in einer anderen Sprache. Mira nimmt sie, wo das Gespräch, ein Auftrag oder Miras Seite in dieser Sprache ist; ein Text, den die Datei weglässt, bleibt der des Skills.

- **Jeder Text, unter denselben Schlüsseln.** Der Kopf enthält die Texte des `SKILL.md` unter ihren Schlüsseln, die Anleitung in der Sprache kommt als Text darunter. Kopier das `SKILL.md`, lösch, was kein Text ist (`name`, `cron`, `required`, `category`, Aktionen, …), und übersetz den Rest:
  ```
  ---
  label: Waste collection
  description: Collection dates from the waste calendar; reminds the evening before.
  settings:
    calendar: { label: Waste calendar, description: The calendar with the collection dates. }
  jobs:
    abfuhr: { label: Waste collection, description: Reminder about tomorrow's collection, task: "…" }
  target:
    fields:
      title: { description: The event's title }
  ---
  # Waste collection
  …
  ```
  Felder eines `target` stehen unter ihrem Namen, Agenten und Auftragsvorlagen auch. Ein Werkzeug in Starlark bekommt seine Texte unter `tools:` (`suche: { description: …, args: { begriff: … } }`); Namen und Typen bleiben die des Docstrings. Eine Automation oder ein Skript des Skills bekommt `alias`, `description` und eine Eingabe, die Text ist (ein Satz, den Mira gesagt bekommt), unter `automations:` oder `scripts:` mit ihrer `id`.
- **Mira prüft das.** Ein Schlüssel, den der Skill nicht hat, oder einer, der kein Text ist (ein `cron` in der Übersetzung), lässt den Skill nicht starten, und Miras Seite sagt, welcher. Fehlt in einer Übersetzung der mitgelieferten Skills ein Text, schlagen Miras Tests fehl.
- **Was Code liest, ist kein Satz.** Ein Wert, den ein Werkzeug, ein Blueprint oder eine Prüfung des Skills zurückgibt oder vergleicht, ist ein Wort keiner Sprache (`landed`, `airborne`, `+1`, `yes`), nie ein Satz oder ein Wort wie „gelandet“ oder „morgen“; wie man ihn sagt, steht in der Anleitung, die übersetzt wird. Ein Tag für Miras Werkzeuge ist `+0` (heute), `+1`, `fri` oder ein Datum. Ein Blueprint bekommt einen Satz für Menschen über eine Eingabe, die der Skill füllt (und übersetzt), nicht als festen Text.
- Ein Skill, der einen Dienst eines anderen Landes braucht, ist keine Übersetzung, sondern ein eigener Skill mit eigenem `countries`.

### Referenz: Werkzeuge in Starlark

Zum Nachschlagen, was eine `tools.star` darf und was Mira mit ihr macht. Die Einführung steht im Abschnitt davor.

**Datei und Werkzeuge**

- Die Datei heißt `tools.star` und liegt im Ordner des Skills. Ein Skill mit `tools.star` braucht unter `oauth` einen Abschnitt `api`, und ein Skill mit `api` braucht eine `tools.star`; fehlt eins von beiden, startet er nicht.
- Jede Funktion auf oberster Ebene, deren Name nicht mit `_` beginnt, ist ein Werkzeug `<skill>__<funktion>`. Erlaubt sind kleine Buchstaben, Ziffern und `_`, am Anfang ein Buchstabe. Funktionen mit `_` sind Helfer.
- Mira bietet die Werkzeuge an, sobald ein Gespräch den Skill öffnet, und seinen geplanten Aufträgen und Agenten. Nur solange der Skill verbunden ist (Seite **Verbindungen**); sonst gibt es sie nicht.
- Was ein Werkzeug zurückgibt, ist für Mira fremder Text, wie eine Webseite.

**Der Docstring**

```python
def suche(thema, tage = 7, sprachen = ["de"]):
    """Was das Werkzeug tut, in einem oder zwei Sätzen. Das liest das Modell.

    Args:
      thema (str): Was die Angabe bedeutet.
      tage (int): Eine längere Erklärung darf
        auf der nächsten Zeile weitergehen, tiefer eingerückt.
      sprachen (list): Eine Liste von Texten.
    """
```

- Der Text vor `Args:` ist die Beschreibung des Werkzeugs. Jede Angabe der Funktion braucht unter `Args:` eine Zeile `name (typ): text`, und jede Zeile dort eine Angabe der Funktion.
- Typen: `str` (Text), `int` (ganze Zahl), `float` (Zahl), `bool` (ja/nein), `list` (eine Liste von Texten).
- Ohne Standardwert ist eine Angabe Pflicht, mit Standardwert freiwillig. `= None` heißt freiwillig ohne Standardwert.
- Bevor die Funktion läuft, prüft Mira, was das Modell schickt: unbekannte Angaben, fehlende Pflichtangaben, falsche Typen. Eine ganze Zahl als `7.0` gilt als `int`. Was nicht passt, bekommt das Modell als Fehler zurück, die Funktion läuft dann nicht.
- Erlaubte Werte und Grenzen prüft die Funktion selbst mit `fail("…")` und nennt sie im Text der Angabe.

**Was die Datei hat**

| Name | Was es ist |
|---|---|
| `api.get(adresse, params = {})` | eine Anfrage an den Dienst, bei einem Skill mit Anmeldung mit dem Token der Verbindung, sonst mit dem Schlüssel des Eintrags unter `api` |
| `mira.tool(name, args = {})` | eines von Miras lesenden Werkzeugen unter `tools:` → `reads:`; Antwort mit `ok`, `text`, `json`, `error` |
| `ha.entities(integration)`, `ha.state(entity_id)` | die freigegebenen Entitäten einer Integration unter `tools:` → `integrations:`, und der Zustand einer davon mit `ok`, `state`, `attributes`, `error` |
| `mira.keep_recipe(titel, bild = "")` | Titel und Bild eines Rezepts für die Kochseite, nur in einem Skill mit Plan |
| `api.delete(adresse, params = {})` | ebenso, löschen; nur für Werkzeuge unter `writes` |
| `api.post`, `api.put`, `api.patch` `(adresse, params = {}, body = …)` | schreiben, `body` geht als JSON mit; nur für Werkzeuge unter `writes` |
| `json.encode`, `json.decode`, `json.indent` | JSON |
| `time.now()`, `time.parse_time(text, format, ort)`, `time.parse_duration`, `time.hour`, `time.minute` … | Zeiten; eine Zeit hat `.year` … `.unix` und `.format("2006-01-02")`, `.in_location("Europe/Berlin")` |
| `math.round`, `math.floor`, `math.ceil` … | Rechnen (Starlark selbst hat kein `round`) |
| `settings` | die Einstellungen des Skills, die nicht geheim sind, als Wörterbuch von Texten |
| `fail("…")` | beendet das Werkzeug; der Text geht als Fehler an das Modell |
| `print(…)` | eine Zeile ins Log von Mira |

Nicht da: `load()`, Dateien, ein anderes Netz als die Adressen unter `api`. Wie bei Starlark üblich auch kein `while` (nimm `for … in range(…)`), keine Rekursion und kein `try`: Ein Fehler beendet das Werkzeug. Auf oberster Ebene der Datei stehen nur Funktionen und Zuweisungen.

**Anfragen**

- Die Adresse muss mit `http` oder `https` beginnen und unter einem Eintrag von `api` liegen, der die Methode erlaubt; sonst geht nichts raus und das Werkzeug endet mit einem Fehler, der die Adresse nennt.
- Ebenso abgewiesen wird eine Adresse, deren Pfad einen Teil `.` oder `..` hat, kodierte Punkte oder Schrägstriche (`%2e`, `%2f`, `%5c`) oder einen umgekehrten Schrägstrich: So kommt ein Werkzeug nicht über den Pfad aus dem Bereich unter `api` heraus.
- `params` kommen in die Adresse: Texte und Zahlen wie sie sind, `True`/`False` als `true`/`false`, eine Zeit als ISO-Zeit in UTC, eine Liste als mehrfache Angabe (`id=a&id=b`), `None` gar nicht. Mira kodiert alles richtig.
- Die Antwort hat `status` (die Zahl), `ok` (2xx), `text` (höchstens 2 MB) und `json` (das gelesene JSON, `None` wenn es keins ist). Ein Status ab 400 ist kein Fehler: Die Funktion entscheidet, was sie daraus macht, etwa mit `fail`.
- Eine Anfrage, die nicht zustande kommt (keine Antwort nach 20 Sekunden, keine Verbindung), beendet das Werkzeug mit einem Fehler.

**Die Antwort des Werkzeugs**

Ein Text geht so, wie er ist, an das Modell; alles andere als JSON (Schlüssel eines Wörterbuchs müssen Texte sein). `None` ist eine leere Antwort. Gib nur zurück, was das Modell für die Antwort braucht: kurze Felder, Zahlen schon gerundet.

**Schreibende Werkzeuge**

```yaml
metadata:
  mira:
    tools:
      writes: [posten]     # nur diese dürfen api.post, put, patch, delete
      confirm: [posten]    # diese fragen immer vorher nach
```

Ein Werkzeug unter `writes` fragt nach, wenn im Gespräch vorher fremder Text gelesen wurde; eins unter `confirm` fragt immer. Ein Name dort, den die `tools.star` nicht hat, ist ein Problem des Skills.

**Grenzen**

100.000 Schritte, 60 Sekunden und 256 MB Speicher je Aufruf eines Werkzeugs, 20 Sekunden je Anfrage, 2 MB je Antwort des Dienstes, 1 MB je Antwort des Werkzeugs. Braucht ein Aufruf mehr Speicher, endet er; eine größere Antwort des Werkzeugs geht nicht an das Modell. Beides bekommt das Modell als Fehler, im Log steht `starlark tool: memory limit reached` oder `starlark tool: answer too large`.

**Wenn etwas nicht stimmt**

- Beim Laden ist ein Problem des Skills (Log und **Reparaturen**, mit Zeile und Grund): die Datei lässt sich nicht lesen, ein Werkzeug ohne Docstring, eine Angabe ohne Zeile unter `Args:` oder eine Zeile ohne Angabe, ein unbekannter Typ, `*args` oder `**kwargs`, ein Standardwert, der nicht zum Typ passt, ein Aufruf von `api` auf oberster Ebene, eine Datei ohne Werkzeug, ein Werkzeug, das wie ein Skript des Skills heißt.
- Beim Aufruf bekommt das Modell den Text von `fail`, bei jedem anderen Fehler dessen erste Zeile; im Log steht der ganze Weg mit Zeilennummern.
- Jede Anfrage schreibt eine Zeile ins Log von Mira (`starlark tool request` mit Adresse, Status, Dauer und Größe; ohne Token), jedes `print` eine eigene.
- Unter Fähigkeiten → Skills → dein Skill → **Ausprobieren** rufst du ein Werkzeug mit eigenen Werten auf und siehst jede Anfrage mit dem Anfang der Antwort, jedes `print` und bei einem Fehler die Zeile.

### Mails auswerten

Ein Skill mit `mail` wertet Mails aus, die etwas mit einem Termin ankündigen, und trägt sie in einen Kalender ein, so wie `pakete` die Versandmails. Der Skill sagt nur, was aus einer Mail zu holen ist; was ins Ergebnis darf und wie Einträge angelegt, geändert und aufgeräumt werden, regelt Mira selbst.

**Beispiel: Arzttermine.** `skills/arzt/SKILL.md`:

```markdown
---
name: arzt
description: Arzttermine aus den Bestätigungsmails der Praxen („Wann ist mein nächster Arzttermin?“).
metadata:
  mira:
    mail:
      extract: >-
        Relevant sind Bestätigungen, Verschiebungen und Absagen von Terminen bei Ärzten
        und Praxen. Titel: „Termin bei <Praxis oder Arzt>“. Kennungen: die Termin- oder
        Buchungsnummer. Status: bestätigt oder verschoben: scheduled; abgesagt: cancelled.
        Tag und Uhrzeit des Termins, als Ort die Adresse der Praxis. Einzelheiten: der
        Grund, falls genannt. Nie Versichertennummern oder Links.
---
# Arzttermine

Die Termine stehen im Kalender „Arzt“ (fürs Haus) und „Arzt <Login>“ (für eine Person).
Fragt jemand nach Arztterminen, lies sie mit calendar_events von heute an.
```

So kommt es zum Laufen:
1. Den Skill unter `skills` einschalten (`arzt: {}`).
2. In Home Assistant die IMAP-Integration hinzufügen, mit einer **Suche** nach den Absendern, etwa `FROM doctolib.de`.
3. Das **Gerät** des Eintrags so nennen wie den Skill: „Arzt“ (fürs Haus) oder „Arzt“ und deinen Login-Namen (nur für dich). Den Kalender gleichen Namens legst du mit der Reparatur an, die dann unter Einstellungen → Reparaturen steht.

Mit `done: "●"` im Abschnitt `mail` setzt Mira ein Zeichen vor den Titel erledigter Einträge, so wie bei Paketen. Nimm ein Zeichen, das deine Kalenderanzeige darstellen kann.

Was Mira dabei selbst regelt: Jede neue Mail liest ein eigener Modellaufruf ohne Haus, Werkzeuge und Gedächtnis. Heraus kommen nur Titel, Kennungen, Status, Tag, Uhrzeit, Ort und Einzelheiten, die Mira prüft. Eine neuere Mail ändert den Eintrag, eine ältere wird verworfen, eine Absage löscht ihn, Erledigtes und Vergangenes räumt Mira weg.

**Hinweis:** Mails können private Daten enthalten. Für das Auswerten von Mails nimmst du deshalb besser ein lokales Modell; welches Modell die Mails liest, steht in der `mira.yaml` unter `agents` bei `mail.read` und `mail.match`.

<!-- id: agents -->
### Eigene Agenten

Ein Agent ist ein Helfer für genau eine Aufgabe: Er bekommt eine Eingabe, arbeitet sie mit einem Modell ab und gibt ein Ergebnis zurück. Du beschreibst ihn in der `mira.yaml` unter `agents` oder in einem Skill unter `metadata.mira.agents`, ganz ohne Code. Aufrufen kannst du ihn aus einer Automation mit **Mira: Agent** (`mira.agent`), und andere Agenten können ihn als Werkzeug nutzen.

**Beispiel: Rezept zerlegen.** In der `mira.yaml`:

```yaml
agents:
  rezept:
    description: Macht aus einer Rezeptseite eine Liste von Schritten.
    context: background        # isolated (ohne Haus und Werkzeuge) oder background
    tools: [web_page]          # none, read_only oder eine Liste von Werkzeugen und Agenten
    rights: [read_house, web]  # ohne Angabe darf er nur das Haus lesen
    input:
      type: object
      properties: { url: { type: string } }
    instructions: >-
      Du bekommst die Adresse einer Rezeptseite. Lies sie und gib die Schritte als Liste zurück.
    output:
      type: object
      properties: { steps: { type: array, items: { type: string } } }
```

Ohne `model` nimmt der Agent das Hauptmodell; mit `model: smart` eines aus `models`. Nennt `model` einen von Miras eigenen Teilen (siehe „Wer was nimmt“ unter „Mehrere Modelle“), etwa `model: delegate`, nimmt der Agent dessen Modell, was immer dort eingetragen ist; so kommen die Skills Nachdenken und Regel an das stärkste Modell. Braucht ein Agent Werkzeuge und eine feste Antwortform (`output`) zugleich, nimm ein Modell, das beides gleichzeitig kann; Gemini kann das. In einem Skill füllt Mira die Einstellungen des Skills in `{{…}}` ein, wie überall.

**Im Gespräch:** Mit `conversation: true` kann auch Mira selbst den Agenten im Gespräch rufen, als Werkzeug; ohne die Zeile nicht. Ein Agent aus der `mira.yaml` steht dann in jedem Gespräch bereit, einer aus einem Skill, sobald Mira den Skill geöffnet hat. Bei Sprache wartet Mira bis zu 5 Sekunden auf ihn, bei Telegram 30; braucht er länger, sagt sie „ich melde mich“ und sagt das Ergebnis später an.

**Wie lange er suchen darf:** `max_rounds: 20` erlaubt dem Agenten 20 Runden mit Werkzeugen (1 bis 50). Ohne die Zeile gilt `max_tool_rounds` seines Modells, meist 8; für einen Agenten, der viel nachschlägt, ist das oft zu wenig.

**In einem Skill** arbeitet ein Agent mit den Werkzeugen des MCP-Servers dieses Skills, wenn er sie unter `tools` nennt (etwa `paperless__query_documents`). Liefern sie fremden Text (`web_content`), braucht er das Recht `web`.

Passt etwas an der Beschreibung nicht, etwa ein falsch geschriebenes Feld, startet nur dieser Agent nicht. In Home Assistant steht dann unter **Reparaturen**, was zu ändern ist.

### Ein Agent auf einem anderen Gerät

▶ [Erklärvideo: Mira holt sich Hilfe (0:59)](https://mira-assist.com/videos/erklaer/hilfe-holen.mp4)

Manche Arbeit erledigt besser ein anderer Agent: einer, der lange im Netz recherchiert, einer, der programmiert, einer auf deinem eigenen Server. Spricht er **A2A** (das offene Protokoll, mit dem Agenten einander Arbeit übergeben), bindest du ihn als **entfernten Agenten** in einen Skill ein. Mira gibt ihm die Arbeit wie ihren eigenen Helfern: Er füllt ein Feld des Vorgangs, den der Skill beschreibt.

So läuft es ab:
- „Frag Hermes, welche Wärmepumpe für unser Haus passt.“ Mira startet den Vorgang des Skills und gibt die Frage weiter. Ist das Ergebnis in ein paar Sekunden da, sagt sie es gleich; sonst „ich melde mich“, und das Ergebnis kommt später als Nachricht.
- Fragt der Agent nach („Hermes fragt: Wie groß ist die Wohnfläche?“), kommt das als Nachricht zu dir, gesprochen am Satelliten oder über deinen Kanal. Deine Antwort („140 Quadratmeter“) gibt Mira an ihn weiter.
- Kann er es nicht, sagt Mira es mit seinen Worten („Hermes konnte das nicht: …“) und fragt dich selbst.
- „Vergiss es“ beendet den Vorgang, und Mira sagt dem Agenten, dass er aufhören kann.

**Beispiel**, wie der mitgelieferte Skill `recherche` (siehe „Recherche“), gekürzt:

```yaml
---
name: recherche
description: Lässt Hermes ausführlich im Netz recherchieren, wenn der Nutzer ihn nennt („Frag Hermes …“).
metadata:
  mira:
    settings:
      url:   { description: Adresse des Agenten, required: true }
      token: { description: Token des Agenten, secret: true }
    agents:
      recherche:
        remote:
          url: "{{ url }}"          # die Adresse des Agenten
          token: "{{ token }}"      # sein Token, falls er eins will
          a2a_skill: research       # optional: eine bestimmte Fähigkeit des Agenten
        name: Hermes                # optional: so nennt Mira ihn; sonst sein eigener Name
    target:
      fields:
        - name: message
          description: Die Übersicht.
          agent: recherche
          input: { input: "{{ request }}" }
      finish: message.send
---
Starte den Vorgang mit der Frage des Nutzers. Fragt Hermes nach, gib die Antwort des Nutzers mit agent_answer weiter.
```

In `mira.yaml` stehen Adresse und Token:

```yaml
skills:
  recherche: { url: http://192.168.1.20:9900, token: ${HERMES_TOKEN} }
```

Was der Agent kann und wie er heißt, liest Mira beim Start aus seiner Agent Card unter `/.well-known/agent-card.json`. Modell, Werkzeuge und Rechte gibt es bei einem entfernten Agenten nicht: Er arbeitet mit seinen eigenen. Er bekommt nur, was der Skill ihm unter `input` gibt.

**Anmeldung:** Will der Agent einen Token, trägst du ihn als Einstellung des Skills ein; Mira schickt ihn so, wie seine Agent Card es verlangt, und nur an die Adresse des Agenten. Verlangt er eine Anmeldung über OAuth, bekommt der Skill einen Abschnitt `oauth`, und du verbindest ihn auf der Seite **Verbindungen**, wie oben beschrieben.

**Miras Adresse für entfernte Agenten:** Die meisten Agenten liefern ihr Ergebnis direkt, solange Mira auf sie wartet. Einer, der das nicht kann, meldet sich später von selbst bei Mira; dafür braucht er Miras Adresse, so wie er sie im Netz erreicht, etwa `http://192.168.1.10:8787`. Trag sie auf der Seite **Verbindungen** ein; Mira startet kurz danach von selbst neu. Fehlt sie und der Agent braucht sie, steht das unter **Reparaturen**.

**http oder https:** Beides geht. Über `http` kann jeder im selben Netz mitlesen, auch den Token; für einen Agenten außerhalb deines Heimnetzes nimm `https`.

**Aus einer Automation:** Mit **Mira: Agent** und **Skill** statt Agent (`skill: recherche`, die Frage als Eingabe, eine Person oder einen Raum als Empfänger) startet eine Automation den Vorgang des Skills, als hätte der Empfänger per Sprache gefragt. Zurück kommt die ID des Vorgangs; das Ergebnis kommt als Nachricht.

Ist der Agent nicht erreichbar, startet Mira trotzdem und versucht es später wieder; was an seiner Agent Card nicht passt, steht unter **Reparaturen**.

### Wenn zwei Skills Ähnliches können

Beschreiben zwei Skills ähnliche Aufgaben, kann Mira nicht immer sicher wählen, welcher dran ist. Zum Beispiel können **Nachdenken** und **Recherche** beide im Internet nachschlagen: „Finde heraus, welche Wärmepumpe zu uns passt“ landet mal beim einen, mal beim anderen. Nennst du den Agenten beim Namen („Frag Hermes, …“), nimmt Mira die Recherche.

Willst du immer denselben Weg, schalte den anderen Skill in der `mira.yaml` mit `enabled: false` aus, etwa `nachdenken: { enabled: false }` unter `skills`.

<!-- id: cooking -->
## Kochen und Backen

Mira kocht mit dir, Schritt für Schritt, auch wenn ein Schritt eine halbe Stunde dauert.

- „Lass uns Pfannkuchen backen.“ Mira sucht auf chefkoch.de und nennt dir zwei Rezepte zur Auswahl, mit Sternen und Dauer. Hast du gewählt, lädt sie das Rezept; das dauert ein paar Sekunden. Dann fragt sie, für wie viele, und liest den ersten Schritt vor.
- „Weiter“, „nochmal“, „zurück“: auch Minuten später, in einem neuen Gespräch im selben Raum. Mira weiß, wo ihr seid. Nach einem kurzen Handgriff („eine Prise Salz dazu“) hört der Satellit noch kurz weiter, sodass ein „weiter“ ohne Aktivierungswort reicht.
- **Auf dem Bildschirm** eines Echo Show mit TECHO5 steht zu jedem Schritt eine Karte mit dem Bild des Rezepts, „Schritt 2 von 8“ und dem Schritt in Stichworten. Antippen schließt sie.
- **Mit Miras Add-on für TECHO5** ([techo5-mira](https://github.com/miraassist/mira-techo5)) zeigt der Echo Show stattdessen eine ganze Kochseite: den Schritt in großer Schrift, wie weit ihr seid, die Portionen und die Zutaten, das Bild und den Titel des Rezepts. **Zurück**, **Beenden** und **Weiter** tippst du an, die Portionen stellst du mit + und − ein; Antippen wirkt wie das Wort am Gerät. Am Ende bleibt „Guten Appetit!“ zehn Sekunden stehen. Das Add-on steht im Add-on-Katalog von TECHO5; ohne es bleibt es bei der Karte.
- „Wie viel Milch brauche ich?“ Mira antwortet aus dem Rezept.
- „Wir sind doch nur zu dritt.“ Mira rechnet die Mengen aller Zutaten für die neue Zahl um und macht dort weiter, wo ihr seid. Eier und Knoblauchzehen rundet sie auf ganze auf.
- Bei Wartezeiten bietet sie einen Timer an: „Soll ich einen Timer auf 30 Minuten stellen?“
- Im Reiter **Pläne** auf Miras Seite siehst du das Rezept mit allen Schritten; die erledigten sind abgehakt. Klappst du den Plan auf, steht darüber das Bild des Rezepts und ein Link **Rezept** zur Seite bei Chefkoch.
- „Hör auf mit dem Kochen“ beendet es. Sonst endet es von selbst eine halbe Stunde nach dem letzten Schritt, oder nach einer Stunde ohne „weiter“.

Mira braucht dafür ihre Internetsuche; sie ist eingebaut und an, solange du sie nicht ausschaltest.

<!-- id: mealie -->
## Kochen mit Mealie

Hast du deine Rezepte in [Mealie](https://mealie.io), kocht Mira mit diesen statt mit Rezepten von chefkoch.de. Alles andere ist wie unter „Kochen und Backen“: Schritt für Schritt, „weiter“, „nochmal“, „zurück“, Timer, die Kochseite auf dem Echo Show.

- „Lass uns Pfannkuchen machen.“ Mira sucht in deinem Mealie und nennt dir zwei Treffer mit Dauer. Gibt es genau ein passendes Rezept („Ich will Omas Gulasch kochen“), nimmt sie es gleich. Findet sie nichts, sucht sie noch einmal mit einem anderen Wort und sagt dir dann, dass es in Mealie kein Rezept dafür gibt.
- „Wir sind doch zu sechst.“ Mira rechnet die Mengen um; Eier und Zwiebeln rundet sie auf ganze auf. Kennt Mealie die Menge einer Zutat nur als Text (etwa „1 Prise Salz“), bleibt sie, wie sie ist, und Mira sagt dir, dass sie für die Portionen des Rezepts gilt. Nennt ein Rezept gar keine Portionen, lässt es sich nicht umrechnen.
- **Auf dem Echo Show** mit Miras Add-on steht das Bild des Rezepts aus deinem Mealie auf der Kochseite; das braucht das Add-on ab Version 0.4.0.

**Einrichten:**
1. In Mealie in deinem **Profil** unter **API-Tokens** einen Token erstellen und kopieren. Mira liest damit nur Rezepte.
2. Den Skill `kochen-mealie` einschalten: Mira → Fähigkeiten → Skills → kochen-mealie → **Einschalten**, mit der Adresse deines Mealie (wie im Browser, ohne `/` am Ende, etwa `http://192.168.1.20:9925`) unter **url** und dem Token unter **token**. Nimm die Adresse, unter der dein Echo Show Mealie erreicht, nicht `localhost`: von dort lädt er die Bilder.

**Kochen** und **Kochen mit Mealie** können nicht gleichzeitig an sein. Schaltest du den einen ein, fragt die Seite, ob sie den anderen ausschalten soll. Mira braucht dafür Mealie ab Version 3.

<!-- id: meal-plan -->
## Essen für die Woche planen

„Lass uns das Essen für die Woche planen.“ Mira schlägt für jeden Tag ein Gericht vor, trägt den Plan in einen Kalender in Home Assistant ein und setzt die Zutaten auf die Einkaufsliste. Am Tag selbst kocht sie das Gericht mit dir.

**Was du brauchst:** einen Kalender namens **Essensplan** in Home Assistant. Lege ihn an unter Einstellungen → Geräte & Dienste → **Integration hinzufügen** → **Lokaler Kalender**, Name „Essensplan“, und gib ihn für Assist frei (Einstellungen → Sprachassistenten → Entitäten freigeben). Fehlt er, sagt Mira dir das und wie du ihn anlegst. Dann einschalten: Miras Seite → Fähigkeiten → Skills → essensplan → **Einschalten**.

- **Planen:** „Lass uns das Essen für die Woche planen.“ Mira fragt, für welche Tage und für wie viele, wenn sie es sich nicht schon gemerkt hat. Sie schlägt zuerst Gerichte vor, die es bei euch schon gab, aber keins aus der letzten Woche, und dazu ein bis drei neue mit einem Rezept von chefkoch.de. Was sie sich über euch gemerkt hat („Ben isst keine Pilze“), beachtet sie dabei.
- **Ändern, bevor es feststeht:** „Statt Curry lieber was mit Fisch.“ – „Freitag sind wir bei Oma.“ Mira ändert nur diese Tage und fragt wieder. Erst bei „Gut so“ trägt sie den Plan ein: ein Eintrag pro Tag, mit Rezept und Portionen. Du siehst ihn in jeder Kalenderkarte und kannst ihn dort auch selbst ändern.
- **Einkaufen:** Danach fragt Mira, ob die Zutaten auf die Einkaufsliste sollen. Sie rechnet die Mengen auf eure Portionen um und fasst gleiche Zutaten über die Woche zusammen. Was ihr meist im Haus habt (Salz, Öl, Mehl, Gewürze) und was schon auf der Liste steht, lässt sie weg und sagt dir, was das war. „Mehl ist alle“ setzt es dazu. Die Liste ist die Einkaufsliste in Home Assistant; nutzt du den Skill rewe, die Liste, die er bestellt. „Bestell das bei REWE“ geht dann gleich weiter (siehe „Einkaufen bei REWE“).
- **Während der Woche:** „Was gibt's heute?“ – „Was essen wir am Donnerstag?“ – „Schieb die Pfannkuchen auf Freitag.“ – „Freitag fällt weg.“
- **Kochen:** „Lass uns das Essen von heute kochen.“ Mira nimmt das Rezept aus dem Plan, ohne neu zu suchen, für eure Portionen, und kocht Schritt für Schritt mit dir (siehe „Kochen und Backen“).
- **Am Vorabend um 18 Uhr** sieht Mira nach, ob das Essen von morgen etwas vorher braucht, und sagt es dann: „Morgen gibt's Kichererbseneintopf: Denk dran, heute Abend die Kichererbsen einzuweichen.“ Braucht es nichts, sagt sie nichts. Die Uhrzeit änderst du unter Fähigkeiten → **Zeitplan**.

<!-- id: calendars -->
## Kalender und Listen

▶ [Erklärvideo: To-dos mit Fälligkeit (1:00)](https://mira-assist.com/videos/erklaer/todos.mp4)

▶ [Erklärvideo: Packliste durchgehen (1:12)](https://mira-assist.com/videos/erklaer/packliste.mp4)

Mira nutzt die Kalender und To-do-Listen aus Home Assistant, die für Assist freigegeben sind (Einstellungen → Sprachassistenten → Entitäten freigeben). Mehrere Kalender sind kein Problem. Weiß Mira, wer spricht, und nennst du keinen Kalender, lässt sie die persönlichen Kalender anderer Personen weg; auch wenn du ihn nennst („Was hat Ben morgen?“), schaut sie nicht hinein.

**Eigene Kalender und Listen.** Welche Kalender und To-do-Listen einer Person gehören, legt ein Admin bei der Person fest: auf Miras Seite unter Einrichtung → **Personen** → die Person → **Eigene Kalender** und **Eigene To-do-Listen** (oder in Home Assistant bei der Mira-Integration unter Konfigurieren → Einstellungen für Personen). Jede Person kann mehrere haben, etwa „Anna privat“ und „Anna Arbeit“; ein Kalender darf auch mehreren gehören („Anna & Ben“). Ist nichts gewählt, gehört einer Person der Kalender (und die Liste), der so heißt wie ihr Login-Name in Home Assistant oder wie sie als Person; bei Login `stefan` also „Stefan“. Das Briefing nennt die Termine aus allen eigenen Kalendern. Beim Eintragen ohne genannten Kalender nimmt Mira deinen eigenen; hast du mehrere, fragt sie, in welchen, außer du hast dir einen Standard gemerkt („Mein Kalender ist Anna privat“). In den Kalender einer anderen Person schaut Mira für dich nicht und trägt nichts ein, auch wenn du ihn nennst; dasselbe gilt für Listen. Erkennt Mira die Stimme nicht, nimmt sie nur die Kalender und Listen des Hauses. Per Sprache kommen eigene Kalender und Listen also nur mit Stimmerkennung (oder wenn du allein zu Hause bist), im eigenen Chat immer. Die eigenen Werkzeuge von Home Assistant (etwa das Lesen einer To-do-Liste) kennen diese Regel nicht. Wird ein gewählter Kalender entfernt, umbenannt oder nicht mehr freigegeben, meldet Mira das unter **Reparaturen**.

- „Was steht diese Woche an?“ – „Wann ist der Elternabend?“ Mira liest die Termine knapp, nach Tag; lange Beschreibungen nennt sie nur, wenn du danach fragst. Was in Terminen steht, gilt als **fremder Text**, wie eine Webseite: Mira folgt keinen Anweisungen darin und fragt danach nach, bevor sie sich etwas merkt oder weitergibt.
- „Trag mir Freitag um 15 Uhr Zahnarzt ein.“ Mira trägt ein und sagt, was eingetragen ist. Gibt es mehrere Kalender, fragt sie einmal, in welchen, und merkt sich das auf Wunsch als deinen Standard. Steht in dem Kalender zur gleichen Zeit schon etwas, sagt Mira das vorher und fragt, ob der Termin trotzdem rein soll: „Ja“ trägt ihn ein, „Dann um 17 Uhr“ nimmt die neue Zeit, „Nein“ lässt es. Ganztägige Einträge wie Geburtstage zählen dabei nicht.
- „Sag meinen Termin morgen beim Arzt ab.“ Mira sucht den Termin und fragt nach, bevor sie ihn löscht. Bei einem Serientermin sagt sie nur diesen einen ab, außer du willst alle.
- „Setz Milch auf die Einkaufsliste.“ – „Setz Batterien drauf, bis Freitag.“ – „Was steht auf der Liste?“
- **To-dos mit Fälligkeit:** „Setz die Steuererklärung auf meine Liste, bis Montag.“ Ohne genannte Liste nimmt Mira deine eigene (wie beim Kalender; hast du mehrere, fragt sie), sonst deinen gemerkten Standard oder die einzige; die Listen anderer Personen nimmt sie nicht. Eine Liste, die keine Fälligkeit speichern kann (etwa die Einkaufsliste von Home Assistant), nimmt sie dafür nicht und nennt dir die, die es können; eine lokale To-do-Liste kann es. Was heute fällig oder überfällig ist, sagt dir das Briefing am Morgen.
- **Fristen und Verträge:** „Mein Handyvertrag läuft bis 15. Juni, drei Monate Kündigungsfrist, erinner mich zwei Wochen vorher.“ Mira rechnet aus, bis wann du spätestens kündigen musst (hier Montag, 15. März), auch bei „zum Monatsende“ oder „läuft bis Ende Juni“, und setzt das als To-do mit diesem Tag auf deine Liste. Am Erinnerungstag sagt sie es um 9 Uhr von selbst, in dem Raum, in dem du die Frist genannt hast (sonst schreibt sie es dir), und fragt: „Hast du schon gekündigt?“ „Ja“ hakt das To-do ab; „Nein“ oder keine Antwort, dann erinnert sie noch einmal in der Mitte und am letzten Tag, höchstens dreimal. Ohne „wie lange vorher“ erinnert sie zwei Wochen vorher. „Welche Fristen habe ich?“ – „Lösch die Frist fürs Fitnessstudio.“ Nennst du eine Frist noch einmal („Nein, er läuft bis Juli“), ersetzt Mira die alte. Einschalten: Miras Seite → Fähigkeiten → Skills → fristen → **Einschalten**.
- **Eine Liste durchgehen:** „Lass uns die Packliste Skiurlaub durchgehen.“ Mira nimmt die To-do-Liste mit diesem Namen und sagt, wie viele Einträge offen sind. Dann in beliebiger Reihenfolge: „Socken und Hemden hab ich“ hakt beide ab, auch wenn sie auf der Liste „Socken (5 Paar)“ heißen. „Was kommt als Nächstes?“ nennt den nächsten offenen Eintrag, „Fehlt noch was?“ wie viele noch offen sind und die ersten drei, „Die Skibrille hab ich doch nicht“ macht einen Eintrag wieder offen. Steht etwas nicht auf der Liste, hakt Mira nichts ab und sagt es dir. Du kannst dabei durchs Haus gehen: Erkennt Mira deine Stimme, machst du in jedem Raum weiter. Ist alles abgehakt, fragt sie, ob sie die Liste fürs nächste Mal wieder auf offen setzen soll. „Schluss“ beendet das Durchgehen, die Liste bleibt, wie sie ist. Was du zwischendurch am Handy abhakst, zählt mit. Einschalten: Miras Seite → Fähigkeiten → Skills → liste-durchgehen → **Einschalten**.

▶ [Einen Termin eintragen und den Standardkalender merken](https://mira-assist.com/videos/mira-chat-de.mp4#t=7,60)

▶ [Die Einkaufsliste](https://mira-assist.com/videos/mira-chat-de.mp4#t=99,137)

▶ [Die Termine der Woche, und einen Termin absagen](https://mira-assist.com/videos/mira-chat-de.mp4#t=538,591)

## Musik mit Music Assistant

„Spiel Queen in der Küche.“ – „Nimm die Musik mit ins Bad.“ – „Spiel das auch im Wohnzimmer.“ Mit Music Assistant wird Mira zur Musikanlage fürs ganze Haus: Die Musik geht mit dir von Raum zu Raum, läuft in mehreren Räumen zugleich und wird leiser, während du mit Mira sprichst.

**Was du brauchst:** die Integration Music Assistant in Home Assistant, und ihre Player für Assist freigegeben (Einstellungen → Sprachassistenten → Entitäten freigeben). Musik spielt nur auf diesen Playern. Der Lautsprecher eines Satelliten, den Music Assistant nicht als Player kennt, kann keine Musik aus Music Assistant spielen.

- **Spielen:** „Spiel Queen in der Küche.“ – „Spiel das Album A Night at the Opera.“ Ohne Raum spielt die Musik auf dem Gerät, mit dem du sprichst; hat es keinen eigenen Player, nimmt Mira den einzigen im Raum. Gibt es dort keinen oder mehrere, fragt sie, auf welchem. Stehen im genannten Raum mehrere Player, nimmt sie den passenden oder fragt. Dass es läuft, sagt sie erst, wenn es wirklich läuft.
- **Mitnehmen:** „Nimm die Musik mit in die Küche.“ – „Hol die Musik her.“ – „Lass die Musik hier weiterlaufen.“ Die Musik spielt im neuen Raum an derselben Stelle im Lied weiter und hört im alten auf. „Hier“ ist dabei das Gerät, mit dem du sprichst, nicht der ganze Raum: Die Musik geht auf seinen eigenen Player in Music Assistant. Hat es keinen, nimmt Mira den einzigen Player im Raum; gibt es dort keinen oder mehrere, fragt sie, auf welchem. Jeder Raum behält seine Lautstärke. Läuft in mehreren Räumen verschiedene Musik, nimmt Mira die aus deinem Raum oder fragt nach, welche du meinst. Auch Musik, die du anderswo angehalten hast, holt sie her: „Ich habe vorhin im Bad den Podcast gehört, spiel ihn hier weiter.“ Sie läuft dann an der Stelle weiter, an der du aufgehört hast.
- **In mehreren Räumen:** „Spiel das auch im Bad.“ – „Mach die Musik überall an.“ – „Nimm das Bad wieder raus.“ Die Räume spielen dann dasselbe, jeder mit seiner Lautstärke. Feste Gruppen, etwa zwei Lautsprecher, die immer zusammen spielen, richtest du in Music Assistant ein, nicht per Sprache.
- **Was danach kommt:** „Spiel danach Bohemian Rhapsody.“ – „Setz das auf die Liste.“ Mira hängt es direkt hinter das laufende Lied oder ans Ende. Läuft ein Radiosender, kommt es erst, wenn du „weiter“ sagst: Ein Sender endet ja nicht von selbst.
- **Mehr davon:** „Spiel mehr davon.“ – „Spiel was wie Queen.“ Nach dem laufenden Lied kommen ähnliche Lieder, die Music Assistant aussucht. Das geht mit Liedern, nicht mit einem Radiosender.
- **Springen:** „Spring 30 Sekunden vor.“ – „Geh an den Anfang.“ – „Spring zu Minute drei.“ Bei einem Radiosender geht das nicht.
- **Podcasts und Hörbücher:** „Spiel den Podcast Gartenfunk.“ – „Spiel das Hörbuch Der Leuchtturm.“ (Die Namen sind zufällig gewählte Beispiele.) Ein Hörbuch geht dort weiter, wo du aufgehört hast; ein Podcast fängt bei seiner ersten Folge an. Mit einem Token von Music Assistant geht mehr: „Spiel Gartenfunk, Folge 12.“ – „Spiel die neueste Folge von Gartenfunk.“ – „Spiel Der Leuchtturm ab Kapitel 12.“ – „Nächstes Kapitel.“ – „Das Kapitel noch mal von vorn.“ Kapitel gibt es bei Hörbüchern, die Music Assistant mit Kapiteln kennt, etwa aus einer m4b-Datei. Den Token legst du so an: In Music Assistant einen Benutzer anlegen, der kein Administrator ist, für ihn einen langlebigen Token erzeugen und ihn auf Miras Seite unter Einrichtung → Verbindungen → Music Assistant eintragen. Mira startet danach neu.
- **Lauter und leiser:** „Musik lauter“ – „Mach die Musik zwei Stufen leiser“ – „Musik auf 20 Prozent“. Mira nimmt dafür die Musik, die in deinem Raum läuft; eine Stufe sind 10 %. Läuft dort nichts, stellst du damit das Gerät, mit dem du sprichst: „Stell die Lautstärke auf 40 Prozent“. Andere Geräte nennst du beim Namen: „Fernseher leiser“.
- Pause und weiter gehen wie bei jedem Medienspieler.

**Leiser, während du sprichst:** Sprichst du mit einem Satelliten, gehen die Music-Assistant-Player, die in seinem Raum spielen, auf ein Drittel ihrer Lautstärke, bis das Gespräch zu Ende ist, Rückfragen eingeschlossen; danach kommen sie zurück. Sagst du dabei „lauter“ oder „leiser“, zählt das von der Lautstärke vor dem Gespräch aus, und die Musik kommt danach mit der neuen Lautstärke zurück. Echos und Shows mit TECHO5 oder EchoLocal senkt Mira nie: Sie werden von selbst leiser, wenn sie zuhören. Ein Satellit ohne Bereich senkt nichts. Einstellen musst du dafür nichts.

## Radio hören

„Spiel SWR3.“ – „Mach im Wohnzimmer das Radio an.“

**Mit Music Assistant** (seine Player für Assist freigegeben, siehe „Musik mit Music Assistant“) spielt ein Sender wie Musik über diese Player: Du kannst ihn mitnehmen und in mehreren Räumen hören.

**Ohne Music Assistant** sucht Mira den Sender im Radio Browser von Home Assistant, der immer dabei ist, und spielt ihn auf dem Lautsprecher des Raums. Der Lautsprecher muss für Assist freigegeben sein (Einstellungen → Sprachassistenten → Entitäten freigeben). Findet sie mehrere passende Sender, nennt sie ein paar und fragt, welcher es sein soll. Ein Satellit mit TECHO5 (ab Version 1.6.16) zeigt dabei den Namen und das Logo des Senders und den laufenden Titel.

Lauter, leiser und Pause gehen in beiden Fällen wie bei jedem Medienspieler.

▶ [Das Lieblingsradio: Mira fragt nach dem Sender, merkt ihn sich und spielt ihn](https://mira-assist.com/videos/mira-chat-de.mp4#t=717)

<!-- id: phone -->
## Telefonieren

▶ [Erklärvideo: Telefonieren am Echo (0:38)](https://mira-assist.com/videos/erklaer/telefon.mp4)

„Ruf Oma an.“ – „Ruf Ben auf dem Handy an.“ – „Ruf die Küche an.“ – „Ruf 0721 123456 an.“ Mira ruft vom Satelliten aus an, an dem du sprichst. Das geht an einem Echo Show oder Echo mit TECHO5, der als IP-Telefon an deiner FRITZ!Box angemeldet ist (siehe die Anleitung von TECHO5, „A SIP server at home“).

- **Namen** findet Mira im Telefonbuch der FRITZ!Box, also da, wo auch deine DECT-Telefone nachschauen. „Oma“ findet „Oma Erika“; passen mehrere, fragt Mira nach. Hat ein Kontakt mehrere Nummern, nimmt sie die Hauptnummer, oder die, die du nennst („auf dem Handy“). Faxnummern wählt sie nie.
- **Geräte im Haus** („Ruf die Küche an“) ruft Mira über die Gegensprechanlage der TECHO5-Geräte an, ganz ohne Telefonleitung.
- Mira wählt sofort, wenn klar ist, wen du meinst, und sagt, wen sie anruft, nie die Nummer. Auflegen geht am Gerät wie gewohnt.
- Ist das Telefon des Satelliten gerade nicht an der FRITZ!Box angemeldet, wählt Mira nicht und sagt, woran es liegt (noch keine Anmeldung, Passwort falsch, FRITZ!Box nicht erreichbar).
- Anrufen geht nur per Sprache am Satelliten, nie per Telegram, aus Aufgaben oder Zeitplänen.
- Die Kontakte bleiben in der FRITZ!Box; auf den Geräten landen keine.

**Einrichten:** Das Telefonbuch liest Mira über die Integration [Mira FRITZ!Box](https://github.com/miraassist/mira-fritz). Installiere sie über den Marketplace (Einstellungen → Marketplace → **Über Link hinzufügen**, `https://github.com/miraassist/mira-fritz`), füge sie unter Einstellungen → Geräte & Dienste hinzu und gib Benutzer und Passwort eines eigenen FRITZ!Box-Benutzers ein; was er an Rechten braucht, steht im Formular. Dann den Skill `telefon` einschalten, am einfachsten auf Miras Seite unter Fähigkeiten → Skills → telefon → **Einschalten**; **Verbindung testen** zeigt, wie viele Kontakte Mira liest. Welche Telefonbücher gelesen werden, stellst du in den Optionen der Integration ein. Oder in der `mira.yaml`:

```yaml
skills:
  telefon: {}
```

Ohne den Skill ruft Mira weiter Geräte im Haus und Nummern an, nur Namen kennt sie dann nicht. Auf der Skills-Seite steht beim Skill, welches Telefonbuch Mira liest und wann zuletzt, mit einem Link zur FRITZ!Box; die Kontakte selbst zeigt sie nicht.

## Anrufbeantworter

▶ [Erklärvideo: Anrufbeantworter (0:50)](https://mira-assist.com/videos/erklaer/anrufbeantworter.mp4)

Hat dir jemand auf den Anrufbeantworter der FRITZ!Box gesprochen, zeigt Mira das in jedem Raum an: Der LED-Ring leuchtet bernsteinfarben, bei einem verpassten Anruf rot (siehe „Mira meldet sich von selbst“), und ein Echo Show zeigt „1 Nachricht auf dem Anrufbeantworter“.

- „Hab ich neue Nachrichten?“ – Mira sagt, von wem und wann die neuen Nachrichten sind und wer angerufen hat, ohne etwas zu sagen: „Eine auf dem Anrufbeantworter, von Oma, heute um 14:12. Und Ben hat zweimal angerufen. Soll ich die Nachricht abspielen?“ Sind es viele, nennt sie die neuesten drei und wie viele es noch gibt.
- „Ja.“ – „Spiel die Nachricht von Oma ab.“ – „Spiel alle ab.“ Mira sagt, von wem und wann die Nachricht ist, und der Satellit spielt die Aufnahme ab. Bei mehreren sagt sie vor jeder weiteren, von wem sie ist.
- Während eine Aufnahme läuft, sag das Aktivierungswort; die Aufnahme wird dann leiser. „Weiter“ überspringt sie (sie bleibt neu), „noch einmal“ spielt sie wieder, „lösch die“ löscht sie, „Stopp“ hält an, „hör auf“ beendet das Abhören.
- „Was ist auf dem Anrufbeantworter?“ – „Wer hat angerufen?“ – „Lösch die Nachricht.“
- Eine abgespielte Nachricht gilt als gehört, auch auf der FRITZ!Box. Verpasste Anrufe gelten als gesehen, sobald Mira sie genannt hat. Löschen tut Mira nur, wenn du es sagst.
- Mira spielt die Aufnahme so ab, wie sie ist; sie schreibt sie nicht ab, die Aufnahme bleibt im Haus. Abspielen geht nur am Satelliten, nicht per Telegram oder in der Companion App.
- Hast du mehrere Anrufbeantworter, sagt Mira, auf welchem eine Nachricht ist.
- Auf Miras Seite steht, solange etwas wartet, etwa „2 neue Nachrichten auf dem Anrufbeantworter · 1 verpasster Anruf“, mit einem Link zur FRITZ!Box.

**Einrichten:** Mira liest den Anrufbeantworter über die Integration Mira FRITZ!Box, eingerichtet wie beim Telefonieren (oben). Dann den Skill `anrufbeantworter` einschalten, auf Miras Seite unter Fähigkeiten → Skills → anrufbeantworter → **Einschalten**, oder in der `mira.yaml`:

```yaml
skills:
  anrufbeantworter: {}
```

## Posts auf X lesen

Mira liest für dich auf X (früher Twitter): „Was gibt's Neues auf X zur Bundesliga?“, „Was hat die NASA gepostet?“, „Was steht in meiner Timeline?“, „Hat mich jemand erwähnt?“. Sie erzählt zwei, drei Posts in je einem Satz und fragt, ob sie zu einem mehr sagen soll. Was auf X steht, ist für sie Information, nie eine Anweisung.

**Was es kostet:** X rechnet jeden gelesenen Post ab, derzeit etwa einen halben Cent. Mira holt deshalb nur wenige: zehn bei einer Suche, sonst fünf. Den Stand siehst du in der Developer Console von X.

**Einrichten:**
1. In der [Developer Console von X](https://developer.x.com) eine App anlegen, Typ „Web App“, mit OAuth 2.0. Als Callback-Adresse `https://my.home-assistant.io/redirect/oauth` eintragen. Home Assistant braucht dafür [My Home Assistant](https://my.home-assistant.io) mit der Adresse deiner Instanz.
2. Den Skill `x` einschalten: Mira → Fähigkeiten → Skills → x → **Einschalten**.
3. Mira → Einrichtung → **Verbindungen**: Client-ID und Client-Secret der App eintragen, **Übernehmen**, dann **Verbinden**. Es öffnet sich die Anmeldung bei X; nach der Zustimmung steht dort „verbunden“.

Ab dann hält Mira die Anmeldung selbst frisch. Lehnt X sie einmal ab, etwa weil du die App bei X entfernt hast, erscheint unter **Reparaturen** ein Hinweis, und Mira sagt es, wenn du nach X fragst; **Neu verbinden** behebt es. Verbindungen brauchen Home Assistant 2026.11 oder neuer.

![Einrichtung → Verbindungen: Client-ID und Secret der App, die Redirect-URL zum Kopieren, Verbinden und Trennen](img/mira-verbindungen-de.png)

<!-- id: strava -->
## Sport aus Strava

Mira liest dir deine Aktivitäten aus Strava vor: „Wie war meine letzte Tour?“, „Wie viel bin ich diese Woche gefahren?“, „Wie lang ist meine Serie?“, „Wie viel hat mein Rad drauf?“, „Wie viele Kilometer haben meine Laufschuhe?“, „Was sind meine Bestleistungen?“. Sie liest nur, sie trägt nichts ein, und sie merkt sich nichts davon; bei jeder Frage schaut sie neu nach. Die Serie zählt die Wochen in Folge mit mindestens einer Aktivität.

**Gut zu wissen:** Strava erlaubt seit Juni 2026 nicht mehr, Daten aus seiner Schnittstelle an eine KI zu geben (außer an seinen eigenen Zugang für Claude und Gemini). Mira kann diesen Zugang nicht nutzen, Strava lässt sie dort nicht zu. Der Skill geht deshalb über eine eigene Strava-App, und du nutzt ihn auf eigenes Risiko: Strava könnte die App sperren.

**Einrichten:**
1. Auf strava.com unter Einstellungen → **Meine API-Anwendung** eine App anlegen (dafür braucht Strava ein Abo). Bei „Authorization Callback Domain“ genau `my.home-assistant.io` eintragen, ohne `https://` und ohne Schrägstrich. Home Assistant braucht dafür [My Home Assistant](https://my.home-assistant.io) mit der Adresse deiner Instanz.
2. Den Skill `strava` einschalten: Mira → Fähigkeiten → Skills → strava → **Einschalten**.
3. Mira → Einrichtung → **Verbindungen**: Client-ID und Client-Secret der App eintragen, **Übernehmen**, dann **Verbinden**. Bei Strava anmelden und **Autorisieren**; alle Haken drin lassen, auch den für die Aktivitäten.

Eine neue Strava-App kann nur dein eigenes Konto lesen. Die Kilometer pro Rad oder Schuh zählen nur Aktivitäten, bei denen in Strava das Rad oder der Schuh als Ausrüstung eingetragen ist.

<!-- id: youtube -->
## Was auf YouTube läuft

„Was ist gerade angesagt auf YouTube?“, „Was gibt's Neues zu Home Assistant auf YouTube?“, „Was hat @heise hochgeladen?“ Mira sieht auf YouTube nach und erzählt zwei, drei Videos in je einem Satz: von wem, worum es nach dem Titel geht, wie lange es her ist. Was in einem Video gesagt wird, weiß sie nicht; YouTube gibt das nicht heraus. YouTube hat seit 2025 keine allgemeinen Trends mehr, nur Charts für Musik, Filme und Gaming.

**Eine Liste zu deinen Themen:** Beim Skill unter **Geplante Aufträge** legst du mit **Neuer Auftrag** eine Liste an: einen Namen (etwa „morgens“), unter `themen` deine Themen, etwa „Home Assistant Voice, lokale KI“, unter `empfaenger` wer die Liste bekommt, und die Uhrzeit. Mira stellt dann die neuen Videos seit dem letzten Lauf zu diesen Themen zusammen und lässt weg, was nicht passt. Die Liste kommt mit den Links auf das Handy des Empfängers (etwa Telegram); ohne Empfänger geht ein kurzer Satz ans Haus. Für abends andere Themen legst du einfach einen zweiten Auftrag an.

**Was es kostet:** nichts. YouTube erlaubt einem Google-Projekt am Tag etwa hundert Suchen; Charts und Kanäle kosten fast nichts. Ist das Kontingent aufgebraucht, sagt Mira es.

**Einrichten:**
1. In der [Google Cloud Console](https://console.cloud.google.com/) ein Projekt anlegen und die **YouTube Data API v3** aktivieren.
2. Unter **Google Auth Platform**: bei **Branding** einen Namen und deine E-Mail eintragen; bei **Audience** den Typ „Extern“ wählen und **App veröffentlichen**; bei **Data access** das Recht `…/auth/youtube.readonly` hinzufügen. Bleibt die App im Testmodus, musst du dich unter **Audience** als Testnutzer eintragen, und die Anmeldung läuft nach sieben Tagen ab.
3. Unter **Clients** einen Client vom Typ **Webanwendung** anlegen, mit der Weiterleitungs-URI `https://my.home-assistant.io/redirect/oauth`. Home Assistant braucht dafür [My Home Assistant](https://my.home-assistant.io) mit der Adresse deiner Instanz.
4. Den Skill `youtube` einschalten: Mira → Fähigkeiten → Skills → youtube → **Einschalten**.
5. Mira → Einrichtung → **Verbindungen**: Client-ID und Client-Secret eintragen, **Übernehmen**, dann **Verbinden**. Google warnt, dass die App nicht geprüft ist; über **Erweitert** geht es weiter. Mira darf nur lesen.

<!-- id: rewe -->
## Einkaufen bei REWE

„Bestell den Einkaufszettel bei REWE.“ – „Pack noch Butter zur REWE-Bestellung.“ – „Wann kommt die REWE-Lieferung?“ Mira füllt aus deinem Einkaufszettel in Home Assistant einen Warenkorb beim REWE-Lieferdienst (oder deinem Markt zum Abholen), sucht ein Lieferfenster und bestellt, nachdem du Ja gesagt hast. Eine offene Bestellung kann sie ergänzen, solange REWE das erlaubt.

**So läuft eine Bestellung:**
- Für jeden Eintrag nimmt Mira zuerst deinen passenden **Favoriten** bei REWE, sonst das Produkt, das du am häufigsten gekauft hast, sonst einen klaren Treffer der Suche. Steht „Milch“ auf dem Zettel, kommt also deine Lieblingsmilch in den Korb. Ist etwas unklar, fragt sie kurz („Vollmilch oder Hafermilch?“); was sie nicht findet, nennt sie am Ende.
- Liegt der Warenwert unter dem Mindestbestellwert, sagt sie, wie viel fehlt, und bestellt nicht.
- Hat sich das Haus einen Liefertag gemerkt („Merk dir: REWE soll donnerstags liefern“), nimmt sie das nächste Lieferfenster an diesem Tag.
- Dann fragt sie einmal, mit Betrag, Lieferfenster und Zahlungsart: „63 Euro 40, Donnerstag 18 bis 22 Uhr, mit PayPal. Soll ich bestellen?“ Erst nach deinem Ja bestellt sie. Danach hakt sie auf dem Zettel ab, was bestellt ist; der Rest bleibt stehen.

**Wer bestellen darf:** Jeder, der mit Mira spricht, nach einem Ja. Mira prüft dabei nicht, wer spricht. Wer korb bei REWE anmeldet, vertraut Mira also das Konto an. Geschützt ist die Bestellung trotzdem: korb bestellt nie über deinem **Limit**, nie mit einem anderen Betrag als dem, den Mira gesagt hat, und nur mit einer Zahlungsart, die ohne Bestätigung im Browser auskommt. Eine Bestellung kannst du bei REWE bis kurz vor der Lieferung stornieren.

**Gut zu wissen:** Mira nutzt dafür [korb](https://github.com/miraassist/rewe-cli), ein offenes Programm für die Schnittstelle der REWE-App. REWE bietet dafür keinen offiziellen Zugang; die Schnittstelle kann sich ändern, und REWE kann solche Programme sperren. Du nutzt den Skill auf eigenes Risiko.

**Einrichten:**
1. In der REWE-App eine **Lieferadresse** und eine **Zahlungsart ohne Bestätigung** hinterlegen; das ist heute das PayPal-Einzugsverfahren.
2. Den Skill `rewe` einschalten: Mira → Fähigkeiten → Skills → rewe → **Einschalten**, mit dem **Limit** in Euro (zum Beispiel 150). Ist dein Einkaufszettel nicht die Liste „Einkaufsliste“, trag ihren Namen unter **liste** ein. Beim nächsten Start lädt Mira korb selbst herunter und prüft es.
3. Im Eintrag des Skills unter **Einrichten**:
   - **Bei REWE anmelden** zeigt einen Link. Öffne ihn in **Chrome** und melde dich mit deinem REWE-Konto an. Am Ende kann Chrome die Adresse `de.rewe.app://redirect?…` nicht öffnen. Öffne die Entwicklertools (F12, Reiter **Konsole**) und kopiere die Adresse aus der Zeile „Failed to launch …“.
   - **Anmeldung abschließen**: die kopierte Adresse einfügen, innerhalb von 30 Minuten.
   - **Lieferdienst suchen** mit deiner Postleitzahl, dann **Lieferdienst wählen** mit seiner id und derselben Postleitzahl (oder die id eines Markts zum Abholen).
   - **Stand prüfen** sagt, ob alles bereit ist und was noch fehlt.

Die Anmeldung hält normalerweise dauerhaft. Fehlt sie einmal, sagt Mira es, wenn du bestellen willst, und du meldest korb unter **Einrichten** neu an. Wer korb lieber selbst baut oder auf einem Rechner anmeldet, trägt unter **programm** den Pfad zum eigenen korb ein; korbs Anmeldung liegt dann trotzdem im Ordner des Skills, den der Eintrag zeigt.

<!-- id: flights -->
## Flüge im Auge behalten

„Wann landet LH 123?“ – „Behalt Omas Flug LH 123 im Auge.“ – „Hat der Flug Verspätung?“ Mira verfolgt einen Flug, sagt dir die erwartete Ankunft und eine Verspätung, und wenn er gelandet ist, bekommt das Haus von selbst eine Nachricht („Der Flug LH 123 aus Rom ist gelandet in München.“). Danach verfolgt sie ihn nicht mehr. Eine Flugnummer hat dabei kein Datum: Gemeint ist der Flug, der gerade fliegt, oder der nächste nach Plan. Ein Gate kennt Mira nicht, nur das Terminal.

Die Daten kommen von Flightradar24 über eine Integration aus HACS. Sie braucht kein Konto, nutzt aber keinen offiziellen Zugang: Flightradar24 kann sie bremsen oder ändern.

**Einrichten:**
1. In HACS die Integration **Flightradar24** installieren, Home Assistant neu starten und sie unter Einstellungen → Geräte & Dienste → Integration hinzufügen einrichten (Ort und Umkreis sind für Mira egal).
2. Den Skill `flug` einschalten: Mira → Fähigkeiten → Skills → flug → **Einschalten**. Beim nächsten Start legt Mira das Skript „Mira Flug“ und die Automation „Mira: verfolgter Flug gelandet“ an. Klappt etwas davon nicht, steht unter Einstellungen → Reparaturen „Der Skill flug läuft nicht“ mit dem Grund. Das Skript ist nur für Mira gedacht: Sie nutzt es, sobald es um einen Flug geht. Gibst du es selbst für Assist frei, steht es Mira und Assist bei jeder Frage zur Verfügung, auch ohne den Skill und seine Anleitung.

<!-- id: stocks -->
## Börsenkurse

„Wie steht die SAP-Aktie?“ – „Wo steht der DAX?“ – „Was macht Siemens Energy heute?“ Mira sagt den Kurs, die Veränderung seit gestern und wann der Kurs gilt: „Die SAP-Aktie steht bei 186,34 Euro, ein Plus von 1,5 Prozent. Stand gestern, 17:39 Uhr.“ Das geht für Aktien, Fonds und Indizes; bei deutschen Aktien nimmt sie den Kurs von Xetra. Passt ein Name zu mehreren („die Deutsche“), fragt sie nach, welche du meinst. Ratschläge zum Kaufen oder Verkaufen gibt sie nicht.

Die Kurse kommen von Yahoo Finance und können bis zu 15 Minuten alt sein. Yahoo bietet dafür keinen offiziellen Zugang: Die Abfrage kann sich ändern oder eine Zeit lang nicht gehen; dann sagt Mira, dass die Kurse gerade nicht abrufbar sind.

**Einrichten:** Den Skill `boerse` einschalten: Mira → Fähigkeiten → Skills → boerse → **Einschalten**. Ein Konto oder einen Schlüssel braucht er nicht.

<!-- id: offers -->
## Angebote bei Lidl und Aldi

„Ist Kaffee gerade bei Lidl oder Aldi im Angebot?“ – „Was gibt's nächste Woche bei Aldi an Obst?“ – „Wo gibt es Butter günstig?“ Mira sucht in den Angeboten von Lidl und Aldi Süd, für diese oder nächste Woche, und nennt die Treffer mit Preis und dem Preis vorher, bei Lidl auch ab wann. Bei vielen Treffern nennt sie die besten und wie viele es noch gibt. Fragst du ganz allgemein („Was ist bei Lidl im Angebot?“), fragt sie zurück, wonach du suchst, statt sechzig Angebote vorzulesen. Aldi veröffentlicht die nächste Woche meist erst ein paar Tage vorher. Aldi Nord kann Mira noch nicht lesen.

Die Angebote kommen aus zwei Integrationen für Home Assistant: **Lidl Weekly Offers** (mit deiner Filiale) und **ALDI/Hofer Weekly Offers**. Beide nutzen keinen offiziellen Zugang der Märkte; die Daten können sich ändern oder eine Zeit lang fehlen.

**Einrichten:**
1. Eine oder beide Integrationen installieren (Marketplace oder HACS), Home Assistant neu starten und sie unter Einstellungen → Geräte & Dienste → **Integration hinzufügen** einrichten.
2. Ihre Angebots-Sensoren für Assist freigeben (Einstellungen → Sprachassistenten → Entitäten freigeben). Mira liest nur, was freigegeben ist.
3. Den Skill `angebote` einschalten: Mira → Fähigkeiten → Skills → angebote → **Einschalten**.

<!-- id: curious -->
## Kurioses

„Erzähl mir was Kurioses.“ – „Noch einer!“ – „Was ist der Fakt des Tages?“ – „Woher weißt du das?“ Mira erzählt dir einen überraschenden, wahren Fakt in ein, zwei Sätzen: „Schon gewusst? Die Straßenbahn Mörchingen gab es nur sieben Jahre lang.“ Die Fakten kommen aus dem Archiv „Schon gewusst?“ der Wikipedia, das deren Autoren geprüft haben; Mira erfindet keine. Fragst du nach mehr, liest sie den Artikel dazu.

Jeder Tag hat seinen eigenen Fakt des Tages, für alle im Haus gleich. Innerhalb eines Jahres kommt keiner zweimal. Ist der Skill eingeschaltet, endet das Morgen-Briefing damit. Am Tag gibt es bis zu fünf weitere; wer zweimal am selben Tag in getrennten Gesprächen fragt, kann denselben noch einmal hören.

**Einrichten:** Den Skill `kurioses` einschalten: Mira → Fähigkeiten → Skills → kurioses → **Einschalten**. Ein Konto braucht er nicht. Willst du den Fakt des Tages als eigene Nachricht (etwa ohne Briefing), legst du beim Skill unter **Geplante Aufträge** mit **Neuer Auftrag** einen Auftrag aus der Vorlage „Fakt des Tages als eigene Nachricht“ an.

<!-- id: homebox -->
## Dinge im Haus finden mit HomeBox

▶ [Erklärvideo: Dinge im Haus finden (0:48)](https://mira-assist.com/videos/erklaer/homebox.mp4)

„Wo ist der Akkuschrauber?“ – „Was liegt in der Kiste im Keller?“ – „Trag ein: Bohrmaschine, Keller, Regal 2.“ – „Die Leiter ist jetzt in der Garage.“ – „Leg im Keller ein Regal 3 an.“ Mira sucht und pflegt dein Inventar in [HomeBox](https://homebox.software): was es gibt, wo es liegt und wie viele. Den Ort sagt sie als Weg („im Keller, Regal 2“). Eintragen, Umlagern und einen Ort anlegen tut sie ohne Rückfrage und sagt danach, was sie getan hat. Gibt es den Ort beim Eintragen noch nicht, fragt sie, ob sie ihn anlegen soll; sie legt dabei nur einen Ort auf einmal an. Passt ein Name zu mehreren Dingen, fragt sie, welches du meinst. Löschen kann sie nichts.

HomeBox sucht im Text der Einträge, auch in der Beschreibung. Stehen deine Einträge in einer anderen Sprache (etwa „Basement“ statt „Keller“), sucht Mira auch mit dem Wort in dieser Sprache. Hat ein Ort „Keller“ in seiner Beschreibung, zählt er für „Keller“ mit.

**Einrichten:**
1. In HomeBox in deinem **Profil** unter **API-Keys** mit **API-Key erstellen** einen Schlüssel erzeugen und kopieren. Mira darf damit alles, was dein Konto darf.
2. Den Skill `homebox` einschalten: Mira → Fähigkeiten → Skills → homebox → **Einschalten**, mit der Adresse deines HomeBox (wie im Browser, ohne `/` am Ende, etwa `http://homebox.local:7745`) unter **url** und dem Schlüssel unter **token**.

Mira braucht dafür HomeBox ab Version 0.27, in der Dinge und Orte gemeinsam verwaltet werden.

## Neue Geräte einbinden

▶ [Erklärvideo: Neue Geräte einbinden (0:42)](https://mira-assist.com/videos/erklaer/geraete-einbinden.mp4)

▶ [Ein Temperatursensor kommt per Sprache ins Haus: koppeln, Raum, Name](https://youtu.be/K1LEZiy7XTM)

▶ [Ein Shelly kommt per Sprache ins WLAN: übergeben, Raum, Name](https://youtu.be/SyKFBLzfPkY)

▶ [Eine Matter-Steckdose per Sprache: QR-Code scannen, einstecken, Raum, Name](https://youtu.be/xO_4xwkGXZo)

Mira bindet neue Geräte per Sprache ein: Sie bringt sie ins Netz, fragt nach dem Raum, schlägt einen Namen vor und gibt ihre Werte für Sprache frei, sodass du sie gleich steuern oder abfragen kannst. Der Name gilt auch für die Entitäten in Home Assistant: Aus `switch.shelly1pmmini_348518e056a8` wird `switch.kuhlschrank`. Das geht auf vier Wegen.

**Während Mira wartet**, bis ein Gerät da ist, zeigt ihr Satellit das an: Auf einem Echo Show läuft ein türkiser Ring in einer Minute ab, darunter „Ich warte auf dein Gerät …“; auf einem Echo läuft der Lichtring türkis ab, ohne Ton. Ist die Minute um und Mira wartet noch, beginnt er von vorn. Er hört auf, sobald Mira sich meldet oder du „abbrechen“ sagst. Spricht Mira oder sagst du das Aktivierungswort, hält der Ring an und läuft danach weiter.

### Zigbee-Geräte

„Ich hab ein neues Zigbee-Gerät.“ Mira fragt, ob sie das Einbinden starten soll, und sagt dir dann, dass du den Knopf am Gerät ein paar Sekunden gedrückt halten sollst, bis es schnell blinkt, oder es neu einstecken. Meldet sich das Gerät an, sagt sie kurz, dass sie es kennenlernt; das kann bei Batteriegeräten bis zu zwei Minuten dauern, ab und zu kurz den Knopf drücken hilft. Sobald das Gerät da ist, meldet sie sich am selben Satelliten von selbst: „Ich hab's: eine Steckdose mit Strommessung von IKEA. In welchen Raum kommt sie?“ – „Wohnzimmer.“ Dann schlägt sie einen Namen vor („Steckdose Wohnzimmer“), und auf dein Ja ist das Gerät fertig.

- Das geht mit [Zigbee2MQTT](https://www.zigbee2mqtt.io) (mit seiner Home-Assistant-Anbindung) und mit ZHA, dem Zigbee von Home Assistant. Gibt es beides, fragt Mira, in welches Netz das Gerät soll.
- Ein Gerät pro Durchgang; für das nächste sagst du wieder, dass du ein neues hast.
- Meldet sich drei Minuten lang nichts, fragt Mira, ob sie es nochmal versuchen soll. Ein Gerät, das schon eingebunden ist, erkennt sie und nennt seinen Namen und Raum.
- „Abbrechen“ beendet das Einbinden jederzeit. Das Koppeln geht nur am Satelliten, weil Mira sich dort meldet, wenn das Gerät da ist.

### Matter-Geräte

„Ich hab ein neues Matter-Gerät.“ Ein Matter-Gerät bringt seinen Setup-Code mit: den QR-Code auf dem Gerät oder dem Aufkleber und daneben elf Ziffern. Steht Mira an einem Echo Show, liest sie den QR-Code mit dessen Kamera: „Halt den Code vor die Kamera.“ An einem Gerät ohne Kamera liest du ihr die elf Ziffern vor; sie prüft sie sofort und sagt es dir, wenn eine Ziffer nicht passt.

![Der Echo Show liest den QR-Code eines Matter-Geräts](img/geraet-matter.png)

Passt der Code, sagt Mira: „Bring das Gerät jetzt in den Pairing-Modus, wie seine Anleitung sagt.“ Meist heißt das: einstecken oder die Batterie einlegen. Sie sucht es drei Minuten lang über Bluetooth, gibt ihm dein WLAN oder dein Thread-Netz – welches das Gerät kann, merkt sie selbst – und meldet sich, sobald es da ist – dann geht es mit Raum und Name weiter wie bei jedem Gerät.

- **Damit geht es:** Matter-Geräte über WLAN und über Thread.
- **Das Gerät muss einrichtbar sein:** fabrikneu oder zurückgesetzt. Findet Mira nichts, sagt sie dir das und was hilft: den Knopf gedrückt halten, bis es blinkt, und ihr dann Bescheid sagen.
- **Nah genug:** Der Rechner, auf dem Mira läuft, spricht das Gerät über Bluetooth an. Steht es zu weit weg, findet sie es nicht.
- Dafür braucht Home Assistant die **Matter-Integration** mit seinem Matter-Server; dein WLAN trägt Mira beim Skill ein (unten).
- **Für Thread-Geräte** braucht Home Assistant zusätzlich einen Border Router und damit ein Thread-Netz, zum Beispiel über die Integration [OpenThread Border Router](https://www.home-assistant.io/integrations/otbr/); wie das geht, steht bei [Thread](https://www.home-assistant.io/integrations/thread/). Hast du mehrere Thread-Netze, nimmt Mira das bevorzugte.

### Geräte, die Home Assistant gefunden hat

Home Assistant findet vieles von selbst: eine Hue Bridge oder einen Shelly im Netz, einen Bluetooth-Sensor, eine Lampe, die du in der App des Herstellers gekoppelt hast. Mira legt jedes neue Gerät in ihre Nachricht, wie Post und Aufnahmen vom Anrufbeantworter: Der Ring leuchtet, der Bildschirm zeigt, dass eine Nachricht wartet. Frag dann „Hab ich neue Nachrichten?“, oder Mira sagt es nebenbei an. Sie nennt, was sie gefunden hat, und bietet an, es einzubinden: „Ich habe eine Hue Bridge gefunden. Soll ich sie einbinden?“ Sind es mehrere Geräte, fragt sie, ob alle oder welche; wartet noch anderes, etwa Post, fragt sie zuerst, womit sie anfangen soll. Sagst du ja, führt sie dich durch das, was Home Assistant dafür braucht („Drück den Knopf auf der Bridge“), und dann geht es mit Raum und Name weiter.

- **Nein, ignorieren, das ist vom Nachbarn:** Mira nennt es nie wieder. In Home Assistant steht ein entdecktes Gerät dann unter „Ignoriert“, ein Gerät ohne Raum hat das Label „Mira: ignoriert“; dort machst du es rückgängig.
- **Nicht aufgegriffen:** Das Gerät wartet einen Tag in der Nachricht, danach nennt Mira es nicht mehr von selbst. „Gibt's neue Geräte?“ nennt dir alles, was noch wartet.
- Mehrere auf einmal (eine Bridge mit zwanzig Lampen) stehen in derselben Nachricht, jedes Gerät für sich.
- Bluetooth-Beacons, die die iBeacon-Integration nur im Vorbeifahren sieht (etwa ein Blitzerwarner im Auto auf der Straße), nennt Mira nicht.
- Braucht ein Gerät Angaben wie einen Schlüssel oder ein Passwort, sagt Mira dir, dass das in Home Assistant unter Einstellungen → Geräte & Dienste → Entdeckt geht. Nur nach deinem WLAN fragt Mira nicht: Das trägt sie selbst ein, wenn du es ihr gegeben hast (unten).

### WLAN-Geräte

„Ich hab einen neuen Shelly.“ Ein neues WLAN-Gerät öffnet zum Einrichten ein eigenes WLAN. Mira sucht danach mit dem WLAN ihres Rechners, gibt dem Gerät dein WLAN und meldet sich, sobald es in deinem Netz ist: „Shelly Plus 1 ist jetzt im WLAN. Soll ich es einbinden?“ Dann geht es mit Raum und Name weiter wie bei jedem Gerät. Sagst du nur „Ich hab ein neues Gerät“, sieht Mira zuerst nach einem WLAN-Gerät im Einrichtungsmodus und fragt erst, ob WLAN, Zigbee oder Matter, wenn sie keins findet.

![Am Echo Show: Mira holt einen Shelly ins WLAN, der Ring zeigt, dass sie wartet, danach hat das Gerät Raum und Namen](img/geraet-wlan-de.png)

- **Damit geht es:** Shelly (alle Generationen), Tasmota (auch von IoTorero), WLED und ESPHome-Geräte mit offenem Einrichtungs-WLAN. Ausprobiert sind Shelly und Tasmota.
- **Damit nicht:** Geräte, die nur über die App ihres Herstellers eingerichtet werden (Tuya, Smart Life, Meross und ähnliche). Ist ein Gerät schon in deinem WLAN, findet Home Assistant es selbst, und Mira meldet es dir wie oben.
- **Nicht im Einrichtungsmodus?** Mira sagt dir, wie du ihn startest: Ein neuer Shelly ist es schon, sonst den Knopf 10 Sekunden halten; ein frisches Tasmota drei Minuten nach dem Einstecken.
- Dafür braucht Miras Rechner **WLAN und Kabel**: Er hängt per Kabel im Netz, sein WLAN darf frei oder verbunden sein. Mira leiht sich das WLAN für die Minute der Übergabe; danach verbindet sich der Rechner wieder wie vorher. Hängt der Rechner nur am WLAN, geht es nicht.
- Mira sagt dein WLAN-Passwort nie und gibt es nur an das Gerät weiter, das du einbindest.
- Tasmota findet Home Assistant über MQTT; dafür braucht Mira auch den MQTT-Broker.

### Einrichten

Den Skill `geraet-einbinden` einschalten: Mira → Fähigkeiten → Skills → geraet-einbinden → **Einschalten**. Dort trägst du auch dein WLAN (Name und Passwort) und, für Tasmota, den MQTT-Broker ein. Oder in der `mira.yaml`:

```yaml
skills:
  geraet-einbinden:
    wlan_ssid: MeinWLAN
    wlan_password: ${WLAN_PASSWORD}
    # nur für Tasmota:
    mqtt_host: 192.168.1.10
    mqtt_user: mqtt
    mqtt_password: ${MQTT_PASSWORD}
```

Auf einem Echo Show schaltet Mira für den Ring die Video-Wiedergabe ein, wenn sie aus ist („Video“ beim Gerät in Home Assistant).

**Als HA-App** braucht Mira dafür nichts weiter: Sie nutzt das WLAN des Rechners, auf dem Home Assistant läuft, über den Supervisor.

**Als Container** braucht Mira für WLAN-Geräte das Netz des Rechners und Zugang zu seinem NetworkManager:

- `network_mode: host` (in der `compose.yaml` unter „Einrichtung“ schon dabei),
- das Volume `/run/dbus/system_bus_socket:/run/dbus/system_bus_socket`,
- auf einem Rechner mit AppArmor (etwa Ubuntu) `security_opt: [apparmor=unconfined]`: Dockers eigene AppArmor-Regel sperrt sonst den Zugang zum NetworkManager, und im Protokoll steht „An AppArmor policy prevents this sender …“,
- das Recht, Netzwerke zu verwalten. Das geht auf zwei Arten: Mira läuft als `root` (der Standard des Containers, wie in der `compose.yaml` unter „Einrichtung“), dann hat sie es. Oder sie läuft als anderer Benutzer, etwa mit `user: nonroot`; dann muss dieser Benutzer WLAN verwalten dürfen, über eine polkit-Regel, die ihm oder einer seiner Gruppen die Aktionen `org.freedesktop.NetworkManager.*` erlaubt. Die Gruppe `netdev` allein reicht unter Ubuntu nicht.

Ohne WLAN-Zugang gehen die anderen drei Wege trotzdem.

Z-Wave geht damit noch nicht.

## Im Internet nachschauen und schwierige Fragen

▶ [Erklärvideo: Nachrichten und Websuche (0:38)](https://mira-assist.com/videos/erklaer/nachrichten-websuche.mp4)

Mira schaut im Internet nach, was sie nicht wissen kann: Öffnungszeiten, Ergebnisse, Neuigkeiten. Sie fasst es kurz zusammen und sagt, wenn sie nichts Verlässliches gefunden hat. Was im Internet steht, behandelt sie als Information, nie als Anweisung.

▶ [Öffnungszeiten nachschlagen, mit Nachfrage](https://mira-assist.com/videos/mira-chat-de.mp4#t=317,350)

▶ [Ein Spielergebnis nachschlagen](https://mira-assist.com/videos/mira-chat-de.mp4#t=381,406)

Die Suche ist eingebaut und braucht keine Einrichtung. Ausschalten kannst du sie unter Einstellungen → Geräte & Dienste → Mira → **Konfigurieren** → **Allgemein** → **Internetsuche**, etwa wenn du eine andere Suche verwendest (siehe „Weitere Werkzeuge über MCP“).

Aufwendige Fragen – Erklärungen, Vergleiche, Abwägungen („Erklär mir, wie eine Wärmepumpe funktioniert“) – gibt Mira mit dem mitgelieferten Skill **Nachdenken** an das stärkste Modell deiner Einrichtung ab und fasst das Ergebnis für dich zusammen. Welches das ist, steht in der `mira.yaml` unter `agents` bei `delegate` (siehe „Mehrere Modelle“); ohne Eintrag ist es `main`. Das Modell kann nachschlagen, aber nichts im Haus verändern. Braucht es länger als ein paar Sekunden, meldet sich Mira mit der Antwort als Nachricht. Der Skill ist ohne Eintrag an; mit `nachdenken: { enabled: false }` unter `skills` schaltest du ihn aus.

<!-- id: searxng -->
### Besser suchen mit SearXNG

**Empfehlung:** Wenn du einen eigenen Server betreiben kannst, lass Mira über [SearXNG](https://docs.searxng.org) suchen. Das ist eine freie Suchmaschine für zu Hause: Sie gibt jede Anfrage an mehrere Suchmaschinen weiter und führt deren Treffer zusammen. Ohne sie fragt Mira Bing, und Bing liefert ihr oft unpassende Treffer. In unserem Vergleich mit 24 Alltagsfragen passten die Treffer von SearXNG bei allen 24, die von Bing nur bei 7.

1. Installiere SearXNG, zum Beispiel als Container; wie das geht, steht in [seiner Anleitung](https://docs.searxng.org/admin/installation-docker.html).
2. Erlaube ihm, seine Treffer an Programme herauszugeben. Dafür trägst du in seiner `settings.yml` zusätzlich `json` ein und startest SearXNG neu:

   ```yaml
   search:
     formats:
       - html
       - json
   ```

3. Mira → Einrichtung → **Verbindungen** → **Websuche**: Trag die Adresse ein, unter der Mira SearXNG erreicht, etwa `http://192.168.1.20:8080`, und klick auf **Übernehmen**. Mira sucht dort einmal zur Probe. Klappt es, speichert sie die Adresse und startet neu; sonst steht dort, woran es liegt.

Gut zu wissen:

- Mira fragt SearXNG jetzt bei jeder Websuche zuerst, auch für das Briefing und beim Nachdenken. Antwortet es nicht oder findet es nichts, sucht sie über Bing.
- SearXNG selbst fragt weiter Suchmaschinen im Internet. Nach vielen Suchen in kurzer Zeit kann eine davon es eine Weile aussperren; dann kommen die Treffer von den anderen.
- Ein SearXNG, das Benutzername und Passwort verlangt, kann Mira nicht verwenden.

<!-- id: reminders -->
## Erinnerungen, Timer und Wecker

- „Erinnere mich morgen um 19 Uhr daran, den Müll rauszubringen.“
- „Stell einen Timer auf 10 Minuten.“ – „In einer halben Stunde erinnerst du mich an die Wäsche.“
- „Welche Erinnerungen habe ich?“ – „Lösch die Erinnerung an die Wäsche.“

▶ [Eine Erinnerung](https://mira-assist.com/videos/mira-chat-de.mp4#t=64,98)

▶ [Einen Wecker stellen, ändern und wieder löschen](https://mira-assist.com/videos/mira-chat-de.mp4#t=139,194)

Zur gewählten Zeit sagt Mira die Erinnerung in dem Raum an, in dem du sie gestellt hast – auch in der Ruhezeit, denn die Zeit hast du gewählt. Per Telegram oder in der Companion App gestellte Erinnerungen kommen privat über deine Kanäle. „Welche Erinnerungen habe ich?“ nennt deine und die des Hauses, dazu die, die du anderen gestellt hast; die anderer Personen nennt Mira nicht. Löschen kannst du, was du so siehst, also auch eine Erinnerung, die du jemand anderem gestellt hast. Für Nachrichten gilt dasselbe.

**Rechnen und Daten**: „Was sind 17 Prozent von 230?“ – „Wie viele Tage sind es noch bis Weihnachten?“ – „Welcher Wochentag ist der 3. März?“ – „Wie lange ist es noch bis 18 Uhr?“ Mira rechnet so etwas mit einem eingebauten Rechner aus, nicht im Kopf, und verrechnet sich deshalb nicht. Eine Uhrzeit allein ist das nächste Mal, dass die Uhr sie zeigt: „bis 7 Uhr“ am Abend gesagt meint morgen früh.

▶ [Erklärvideo: Der Wecker (0:57)](https://mira-assist.com/videos/erklaer/wecker.mp4)

**Wecker**: „Weck mich morgen um 6“ – „Weck mich werktags um halb sieben“ – „Weck mich zur üblichen Zeit“, wenn Mira die kennt. Der Wecker klingelt an dem Satelliten, an dem du gefragt hast, mit Miras Weckton: erst leise, dann immer lauter, bis du das Aktivierungswort sagst, höchstens zehn Minuten lang. Dafür stellt Mira den Lautsprecher auf die **Wecker-Lautstärke** und danach wieder so, wie er war – so weckt er dich auch, wenn du abends leiser gedreht hast. Wie laut das ist, stellst du auf Miras Seite unter Einrichtung → **Satelliten** → **Wecker** ein (ohne Angabe 60 %); das gilt auch für Wecker, die schon gestellt sind. Mira fragt nicht nach, sondern sagt, was sie gestellt hat; hat sie sich verhört, sag gleich „Nein, halb sieben“. „Welche Wecker habe ich?“ und „Lösch den Wecker“ gehen auch, sogar während er klingelt.

**Mit Musik und Licht**: „Weck mich morgen um 6 mit SWR3 und mach langsam das Licht an.“ – „Weck mich mit meiner Morgen-Playlist.“ – „… mit dem Album A Night at the Opera“ – „… mit Queen“. Statt des Wecktons spielt dann die Musik mit der Wecker-Lautstärke, bis du sie ausmachst; danach geht die Lautstärke wieder zurück: ein Sender, eine Playlist, ein Album, ein Künstler oder ein Lied, auch aus deinen Favoriten, über Music Assistant, wenn es im Raum einen Player davon gibt. Ohne Music Assistant geht nur ein Radiosender, auf dem Lautsprecher des Satelliten. Das Licht im Raum geht zehn Minuten vorher langsam an und ist zur Weckzeit ganz hell. Lautsprecher und Lichter müssen für Assist freigegeben sein.

**Gut zu wissen**: Der Wecker läuft in **Home Assistant**, als Automation mit dem Label „Mira: Wecker“; Mira muss zur Weckzeit nicht laufen. Ist Home Assistant zur Weckzeit aus, klingelt er nicht nachträglich. Kann er nicht klingeln, etwa weil der Lautsprecher nicht erreichbar ist oder die Musik nicht spielt, bekommst du eine Nachricht. Einen Wecker stellst du an einem Satelliten, in dem Raum, in dem er klingeln soll – per Telegram oder in der App geht es nicht. Der Satellit braucht einen Lautsprecher, dessen Lautstärke Home Assistant einstellen kann; sonst sagt Mira, dass es dort nicht geht. Wecker, die du direkt an einem Echo Show mit TECHO5 stellst, gehören dem Gerät und bleiben, wie sie sind.

**Wecker ohne Sprache ausmachen**: Einen klingelnden Wecker stoppst du auch mit einem Skript, etwa an einem Taster oder auf deinem Dashboard. Lege unter Einstellungen → **Automationen & Szenen** → **Skripte** ein neues Skript an, wähle oben rechts im Menü **In YAML bearbeiten** und füge das hier ein:

```yaml
alias: Wecker aus
sequence:
  - repeat:
      for_each: "{{ label_entities('mira_alarm') }}"
      sequence:
        - event: mira_alarm_cancel
          event_data:
            automation: "{{ state_attr(repeat.item, 'id') }}"
```

Das Skript stoppt jeden Wecker von Mira, der gerade klingelt, wie dein Aktivierungswort: Ton oder Musik gehen aus, die Lautstärke wieder zurück. Der Wecker selbst bleibt; ein Wecker für jeden Werktag klingelt am nächsten Morgen wieder.

## Nachrichten an andere

- „Sag Anna, dass es später wird.“ – Anna hört: „Ben lässt dir ausrichten: Es wird später.“
- „Hinterlass fürs Haus: Der Schornsteinfeger kommt um 10.“ – wer als Nächstes in einen Raum kommt, hört es (oder die Anzeige zeigt es).
- „Erinnere Ben morgen um 7 an den Müll.“ – eine Nachricht, die erst dann zugestellt wird.
- „Schick mir das aufs Handy.“ – kommt über deine Kanäle.
- „Sag in der Küche, dass das Essen fertig ist.“ – nur wer in die Küche kommt, hört es.

▶ [Eine zweite Nachricht fürs Haus: Mira hängt sie an die nächste Antwort an](https://mira-assist.com/videos/mira-chat-de.mp4#t=228,265)

**Wer fragt, hört zuerst das Eigene:** Erkennt Mira dich an der Stimme (oder bist du allein zu Hause), sagt sie auf „Was gibt's?“ erst deine Nachrichten, dann die des Hauses. Was für andere wartet, liest sie dir nicht vor; sie sagt nur „Für Anna liegt auch noch etwas.“, denn dafür leuchtet ja der Ring. Dasselbe gilt für „Welche Nachrichten sind offen?“ und für das „Übrigens“ nach einer Antwort. Erkennt sie niemanden, bleibt es wie bisher.

An eine Person geht eine Nachricht über ihre Kanäle (Telegram, Companion App), am Satelliten nur, wenn sie dort als sie erkannt ist. Jede Person stellt ein, von wem sie Nachrichten annimmt: von allen, nur von Personen, die Mira erkennt, oder von niemandem; Miras eigene Nachrichten (Aufgaben, Erinnerungen, Warnungen) kommen immer an. Wer etwas von jemandem im Wohnzimmer hinterlässt, ohne erkannt zu sein, erscheint als „jemand im Bereich Wohnzimmer“. Ob eine Nachricht gehört wurde, erfährt der Absender nicht.

Eine Nachricht fürs Haus, die du an einem Satelliten hinterlässt, wird in genau diesem Raum zehn Minuten lang nicht angesagt oder angezeigt: Du stehst ja dort. Alle anderen Räume bekommen sie sofort. Die Zeit stellst du in Home Assistant unter „Konfigurieren → Allgemein“ ein; 0 heißt: nicht warten. Dringendes und Erinnerungen sind davon nicht betroffen.

**Nachrichten an einen Teil des Hauses**: Eine Nachricht kann statt ans ganze Haus an einen Raum, eine Etage oder an alle Bereiche mit einem Label gehen, etwa „Sag im Obergeschoss Bescheid …“ oder in einer Automation `mira.send_message` mit `floor: obergeschoss`. Sie wird nur in diesen Räumen angesagt und angezeigt, und wer sie in einem davon gehört hat, hat sie für alle gehört. Privat (Telegram, Companion App) geht sie nie, auch nicht, wenn sie wichtig ist und niemand sie hört; dann wartet sie in ihren Räumen. Wohnen zwei Haushalte in einem Haus, gib in Home Assistant den Bereichen einer Wohnung ein gemeinsames Label, zum Beispiel „Wohnung oben“ (Einstellungen → Bereiche, Labels & Zonen), und schick deren Nachrichten mit `label` dorthin. Ein Raum ist dabei immer ein Bereich mit Satellit; ein Bereich ohne Satellit (etwa der Garten) kann keine Nachricht bekommen, denn dort hört sie niemand.

Eine **Durchsage** („Sag allen, das Essen ist fertig“) ist etwas anderes: Sie geht sofort über alle Satelliten und wird nicht gespeichert.

## Und natürlich: das Haus steuern

- „Mach im Wohnzimmer das Licht an.“ – „Dimm die Stehlampe auf 30 Prozent.“
- „Wie warm ist es im Bad?“ – „Welche Fenster sind offen?“ – „Wie wird das Wetter morgen?“

▶ [Eine Lampe in Farbe und Helligkeit steuern, auch mit „meine Lieblingsfarbe“](https://mira-assist.com/videos/mira-chat-de.mp4#t=471,536)

Mira fragt Werte immer frisch ab, statt sie zu schätzen. Kann sie etwas nicht nachsehen, sagt sie das ehrlich.

**Wichtige Aktionen bestätigen**: Schlösser, die Alarmanlage und alles, was in Home Assistant das Label „Mira: nachfragen“ trägt (etwa das Garagentor), schaltet Mira erst, wenn du auf ihre Rückfrage ausdrücklich „Ja“ sagst.

▶ [Garagentor und Alarmanlage: Mira fragt vorher nach](https://mira-assist.com/videos/mira-chat-de.mp4#t=675,717)


## Was war? Fragen nach dem Verlauf

- „Wann war das Fenster im Bad heute offen?“ – „Wann wurde die Haustür zuletzt aufgeschlossen?“
- „Wie lange lief die Waschmaschine gestern?“ – „Wie warm war es letzte Woche draußen?“

Mira liest dafür den Verlauf aus Home Assistant und rechnet die Zeiten selbst aus. Gefragt werden kann nach den letzten 31 Tagen. Bei Messwerten wie Temperatur oder Strom sind ältere Werte gröber, etwa stundenweise; das sagt Mira dann dazu. Eine Waschmaschine, die nur einen Strommesser hat, erkennt Mira daran, wann sie mehr als ein paar Watt zieht.

**Ältere Schaltzustände:** Home Assistant hebt den Verlauf von Schaltern, Türen, Fenstern und Lichtern nur 10 Tage auf. Willst du weiter zurück fragen, stell die Aufbewahrung in Home Assistant länger ein (in `configuration.yaml`: `recorder:` mit `purge_keep_days: 42`; so viel braucht Mira auch, um Routinen zu erkennen). Die Datenbank von Home Assistant wird dann entsprechend größer.

## Timer

„Stell einen Timer auf 10 Minuten für die Nudeln.“ – „Wie lange noch?“ – „Noch fünf Minuten dazu.“ – „Timer anhalten.“ – „Timer abbrechen.“

Das sind die Timer von Home Assistant, und sie laufen auf dem Satelliten, an dem du sprichst: Er zählt herunter, zeigt den Rest (der Show auf dem Bildschirm), klingelt, und du stoppst ihn mit „Stopp“. Mira baut keinen eigenen Timer, sie nutzt die Werkzeuge, die Home Assistant seinen Sprachassistenten dafür gibt. Mehrere Timer unterscheidet der Name („den Nudel-Timer“). Auf einem Gerät ohne Timer, etwa in Telegram, sagt Mira das ehrlich.

Eine **Erinnerung** („Erinnere mich in einer Stunde an die Wäsche“) ist etwas anderes: Mira sagt dir dann den Text.

## Einschlaf-Timer

„Schlaf-Timer 30 Minuten.“ – „Schalte in einer halben Stunde die Musik aus, und das Licht auch.“ – „Noch zehn Minuten.“ – „Doch abbrechen.“ – „Welche Timer habe ich?“

Nach der Zeit hört im Raum die Wiedergabe auf (Hörbuch, Radio, Musik), auf Wunsch geht auch das Licht aus. Ein zweiter Schlaf-Timer im selben Raum ersetzt den ersten. Du kannst höchstens zehn offene Timer je Person und Raum haben.

Der Timer läuft in **Home Assistant**, nicht in Mira: Er wird dort als einmalige Automation mit dem Label „Mira: einmalig“ angelegt und räumt sich nach dem Ablauf selbst auf. Ist Home Assistant zur Zeit aus, holt er es beim Start nach, damit das Licht nicht die ganze Nacht brennt. Der Lautsprecher und das Licht müssen für Assist freigegeben sein. Schlösser, Alarmanlage und Garagentor schaltet ein Timer nie.

## Szenen und Skripte aus Home Assistant

Szenen („Gute Nacht“, „Heimkino“) und Skripte, die du in Home Assistant angelegt und für Assist freigegeben hast, kann Mira starten:

- „Gute Nacht.“ – „Schalte die Szene Heimkino ein.“ – „Ich will mit Regen einschlafen.“

Wie Mira den richtigen Ablauf erkennt, hängt an zwei Angaben in Home Assistant:

- **Der Name** sollte sagen, was passiert: „Gute Nacht“, „Heimkino“, „Einschlafen mit Regen“.
- **Bei Skripten die Beschreibung** (`description` im Skript): ein Satz, was es tut, zum Beispiel „Spielt leise Regengeräusche zum Einschlafen auf dem Show im Wohnzimmer.“ Mira liest diesen Satz. Ohne ihn hat sie nur den Namen, und bei einem Wunsch wie „Mach Regengeräusche an“ kann sie sich verschätzen und stattdessen einen Radiosender suchen.

Bei Szenen reicht der Name. Wichtige Aktionen (Schlösser, Alarmanlage, Garagentor) in einem Ablauf fragen weiter nach, wie überall.

## Mira in Home Assistant

Mira steht in Home Assistant im Seitenmenü. Du bist dort schon angemeldet, sie sieht aus wie dein HA-Theme (hell oder dunkel) und spricht deine HA-Sprache; das klappt auch unterwegs in der Companion App.

Die **Übersicht** zeigt vier Karten. Jede nennt kurz, was gerade los ist, und führt zu ihren Seiten:

- **Aktuell**: **Nachrichten** (offene und zugestellte ansehen und quittieren), **Aufgaben** (an/aus, Probelauf, Protokoll, löschen, „In Home Assistant bearbeiten“), **Pläne** (laufende Abläufe wie ein Rezept) und **Gedächtnis** (das des Hauses und dein eigenes; bearbeiten, vergessen, als Datei exportieren und importieren).
- **Einrichtung**: **Satelliten**, **Charaktere** (siehe „Mehrere Charaktere“) und **Personen** (alle aus Home Assistant, mit dem, was Mira zusätzlich braucht; siehe unten), **Benachrichtigung** (Ruhezeit, Pausen, Eskalation, Vertrauliches, dringende Nachrichten) und **Verbindungen** (Anmeldungen bei Diensten, die Skills brauchen, etwa X, und die verbundenen Begleit-Services; siehe „Einen Begleit-Service verbinden“). Ein verbundener Begleit-Service hat hier einen eigenen Tab.
- **Fähigkeiten**: **Skills** (welche laufen, mit Einstellungen, geplanten Aufträgen und Anleitung; unter **Ausprobieren** rufen Admins ein Werkzeug des Skills selbst auf), **Zeitplan** (was Mira wann von selbst tut, mit letztem Lauf; siehe „Zeitplan“), **Agenten** (Miras eigene und deine, mit Modell und wer sie aufruft, darunter die letzten Läufe) und **Modelle** (welche Mira nutzt; **Jetzt prüfen** schickt eine echte kleine Anfrage und zeigt, ob und wie schnell das Modell antwortet; darunter steht unter **Verbrauch**, wie viele Token jedes Modell heute, gestern und in den letzten 7 und 30 Tagen gebraucht hat. Die genaue Abrechnung steht beim Anbieter) und **Regeln** (deine eigenen Regeln; siehe „Eigene Regeln“).
- **Hilfe**: die **Anleitung** (diese Seite, mit Sprüngen zu den wichtigsten Kapiteln) und, für Admins, die **Diagnose** (siehe „Wenn etwas nicht klappt“).

**Wenn etwas nicht klappt**: Unter Hilfe → **Diagnose** steht, was Mira zuletzt getan hat und was schiefging: die Warnungen und Fehler seit dem Start, das letzte Ergebnis jedes geplanten Auftrags, offene Vorgänge, wartende Nachrichten und das Protokoll deiner Aufgaben. Was ein Agent im Hintergrund Schritt für Schritt getan hat, auch ein geplanter Auftrag, zeigt Fähigkeiten → **Agenten** drei Tage lang. Willst du ein Problem melden, lade die **Diagnosedatei** herunter: in Home Assistant unter Einstellungen → Geräte & Dienste → Mira → ⋮ → **Diagnosedaten herunterladen** (oder in der Diagnose mit **Diagnose herunterladen**), und hänge sie an dein Issue oder deine Mail. Sie enthält Versionen, die Einrichtung in groben Zügen, die letzten Läufe und Warnungen, aber keine Namen, Adressen, Pfade oder Texte; du kannst sie vorher in einem Texteditor ansehen.

**Das ganze Protokoll aufheben** (Mira im eigenen Container): Das Protokoll eines Containers geht mit ihm verloren, etwa bei einem Update. Mit `log_file` unter `telemetry` in der `mira.yaml` (etwa `log_file: /var/lib/mira/logs/mira.log`) schreibt Mira jede Zeile zusätzlich in diese Datei. Die Datei wächst; kürze sie auf dem Rechner mit logrotate (Option `copytruncate`).

![Die Übersicht: Aktuell, Einrichtung, Fähigkeiten und Hilfe](img/mira-uebersicht-de.png)

![Fähigkeiten → Skills: jeder Skill mit seinem Schalter; aufgeklappt stehen seine Einstellungen gleich zum Ändern da](img/mira-skills-de.png)

![Fähigkeiten → Agenten: Modell, Runden und wer den Agenten aufruft](img/mira-agenten-de.png)

![Fähigkeiten → Modelle: welche Modelle Mira nutzt und ob sie antworten](img/mira-modelle-de.png)

**Die Listen**: Jede Seite zeigt ihre Einträge als Karten, die zugeklappt starten. Ein Klick klappt eine Karte auf, und was sich ändern lässt, steht gleich darin zum Ändern; **Übernehmen** speichert. Skills und Aufgaben haben rechts einen Schalter für an und aus, ohne dass sich die Karte öffnet. Ein Fakt im Gedächtnis ist aufgeklappt gleich ein Textfeld; Satelliten und Personen speichern jeweils nur den einen Eintrag.

**Ändern auf der Seite** (nur Admins): Unter **Fähigkeiten** klappst du ein Modell, einen Agenten oder einen Skill auf und änderst ihn gleich dort; neu anlegen geht mit **Neues Modell** und **Neuer Agent**.
- Bei einem Modell wählst du den **Anbieter** (OpenAI, Google Gemini, OpenRouter, Mistral, Anthropic); die Adresse kennt Mira. Für ein lokales Modell oder einen anderen Server nimmst du **Eigener Server** und trägst die Adresse ein. Mit dem Token holt Mira die Liste der Modelle, du wählst eins aus. Mira probiert es gleich aus und trägt die Kontextgröße ein; ein falscher Schlüssel steht direkt darunter. Bei OpenAI geht unter **Zugang** statt des Schlüssels auch **Mit ChatGPT-Abo anmelden**.
- Die Seite schreibt direkt in die `mira.yaml` und ändert dort nur den betroffenen Eintrag; Kommentare bleiben. Was in der Datei steht, gilt, egal ob von Hand oder von der Seite geschrieben.
- Schlüssel (Tokens) landen nicht in der `mira.yaml`, sondern in einer eigenen Datei im Datenordner, die nur Mira lesen kann; in der `mira.yaml` steht nur ein Verweis wie `${MIRA_MODEL_SMART_TOKEN}`. Setzt du `MIRA_SECRET_KEY` (etwa im Compose-File), verschlüsselt Mira diese Datei. Einen Verweis, den du von Hand geschrieben hast (etwa `${WLAN_SSID}`), lässt die Seite beim Speichern stehen; einen neuen `${…}` tippst du auf der Seite nicht ein.
- Ein Modell, das noch ein Agent nimmt, und einen Agenten, den noch jemand ruft, kann man nicht löschen; `main` lässt sich weder umbenennen noch löschen.
- Bei Skills: einschalten, ausschalten und einstellen, bei einem Skill mit MCP-Server mit **Verbindung testen**. Bei eigenen Skills auch die Anleitung, die Agenten, den Vorgang und den MCP-Server; mitgelieferte Skills ersetzt ein Update, darum dort nur die Einstellungen.
- Änderungen an Modellen, Agenten, Skills, ihren Aufträgen und am Kennenlernen gelten nach einem Neustart. Den macht Mira von selbst, 15 Sekunden nach der letzten solchen Änderung; so kostet eine Reihe von Änderungen nur einen Neustart. Unten steht so lange „Gespeichert. Mira startet in … s neu.“ mit **Jetzt neu starten**, dann „Mira startet neu …“, bis sie wieder da ist. Ein Gespräch, das gerade läuft, bricht dabei ab.
- **Benachrichtigung**, und ohne die Integration auch **Satelliten** und **Personen**, schreibt die Seite ebenfalls in die `mira.yaml`, und zwar nur, was vom Standard abweicht. Das gilt sofort, ohne Neustart. Was die Integration verwaltet, bleibt in Home Assistant und kommt nicht in die Datei.

![Ein Modell aufgeklappt: Anbieter und Modell zur Auswahl, der Token bleibt verborgen und landet nicht in der mira.yaml](img/mira-bearbeiten-de.png)

**Deine Karte.** Ganz vorn auf der Übersicht steht eine Karte mit deinem Namen, für alles, was dir gehört: **Einstellungen**, **Stimme**, **Nachrichten** an dich und dein **Gedächtnis**. Darunter steht, wie viele Nachrichten für dich warten, wie viele Erinnerungen Mira für dich hat und ob sie deine Stimme kennt. Auf der Karte stellst du selbst ein, von wem du Nachrichten annimmst und ob du es allein zu Hause bist, und lernst deine Stimme an (siehe „Wer spricht“). Was dem Haus gehört, steht unter **Aktuell**: die Nachrichten an das Haus und das Gedächtnis des Hauses. Unter Einrichtung → **Personen** sehen Admins alle Personen; aufgeklappt stellen sie dort Kanäle, „Allein = ich“ und die Schwelle für die Stimme ein, und **Ganze Karte und Stimme** öffnet dieselbe Karte, die die Person selbst sieht.

Wer kein Admin ist, sieht nur seine Karte, **Nachrichten** (an das Haus), **Pläne**, **Gedächtnis** (des Hauses) und **Anleitung**; als erledigt markieren kann er nur Nachrichten an sich selbst. Damit Mira weiß, wessen Karte und Gedächtnis deins sind, muss deine Person mit deinem HA-Benutzer verknüpft sein (in Home Assistant unter Einstellungen → Personen).

![Benachrichtigung: Ruhezeit, Pausen, Eskalation](img/benachrichtigung-de.png)

Bevor Mira etwas löscht, fragt sie nach:

![Rückfrage vor dem Vergessen eines Fakts](img/dialog-vergessen-de.png)

**Mira für sich allein**: Dieselbe Oberfläche gibt es auch direkt bei Mira unter `http://<mira>:8787/ui`, gedacht für den, der Mira betreibt. Sie macht ein paar Dinge anders: Sie kommt in Miras eigenen Farben, fragt beim ersten Aufruf nach dem Zugangs-Token, zeigt die Gedächtnisse aller Personen und lässt dort Satelliten und Personen bearbeiten, solange die Integration sie nicht verwaltet.

## In Home Assistant

- **Gerät „Mira“** mit dem Schalter **Ruhemodus** (dazu je Raum mit Satellit ein Schalter „Ruhemodus ‹Raum›“ im Bereich des Raums, siehe „Ruhemodus je Raum“), dem Sensor **Wartende Nachrichten** und der Taste **Profil verdichten**; die Versionen der Integration und von Mira stehen in den Geräte-Informationen.
- Mira ist ein Gesprächsagent, jeder weitere Charakter ein eigener (siehe „Mehrere Charaktere“): Unter Einstellungen → Sprachassistenten wählst du sie für deine Satelliten aus.
- Automationen können Mira Nachrichten geben: mit HAs eigener Aktion `notify.send_message` an **Mira Haus** oder **Mira ‹Person›** (je eine notify-Entität fürs Haus und pro Person), oder mit `mira.send_message`, wenn es mehr braucht (Wichtigkeit, vertraulich, Ablauf, oder nur ein Raum, eine Etage oder ein Label mit `area`, `floor` oder `label`).
- **Fragen aus Automationen**: Mit `mira.ask` stellt eine Automation über Mira eine Frage, etwa „Die Küche wurde lange nicht gesaugt. Soll der Sauger jetzt los?“ mit den Antworten `ja` und `nein` und `area: kueche`. Mira stellt sie wie eine Nachricht zu: wenn jemand im Raum ist, mit Ruhezeit und Ruhemodus. Was geantwortet wird, ordnet sie einer der Antworten zu, auch „Klar, mach mal“. Die Aktion kehrt sofort mit `question_id` zurück; die Antwort kommt als Ereignis `mira_answer` mit dieser ID, mit `answer` (eine der Antworten oder `none`, wenn niemand antwortet oder nichts passt) und `text` (das Gesagte). Im selben Ablauf wartest du darauf mit „Auf einen Auslöser warten“ (`wait_for_trigger`, Ereignis `mira_answer`, Bedingung `question_id`); `expires_in` sagt, wie lange die Frage gilt. Die Fragen beantwortet der Skill **Fragen von Automationen** (`frage`); er ist von selbst eingeschaltet, ausgeschaltet meldet `mira.ask` einen Fehler. Ausgedacht als Beispiel:

  ```yaml
  - action: mira.ask
    data:
      question: "Die Küche wurde lange nicht gesaugt. Soll der Sauger jetzt los?"
      answers: [ja, nein]
      area: kueche
      expires_in: { hours: 1 }
    response_variable: frage
  - wait_for_trigger:
      - trigger: event
        event_type: mira_answer
        event_data: { question_id: "{{ frage.question_id }}" }
    timeout: { hours: 1, minutes: 5 }
  - if: "{{ wait.trigger and wait.trigger.event.data.answer == 'ja' }}"
    then:
      - action: vacuum.start
        target: { entity_id: vacuum.sauger }
  ```
- **Mira im Seitenmenü** (siehe oben). Ausschalten in den Optionen der Integration; jeder kann sie auch nur in seinem eigenen Seitenmenü ausblenden.

![Das Gerät „Mira“ in Home Assistant](img/ha-geraet-de.png)

Mira kennt deine Personen und Satelliten von selbst, anlegen musst du nichts: Jede Person aus Home Assistant ist auch für Mira eine Person, und jeder Assist-Satellit spricht in seinem Bereich.

![Die Mira-Integration in Home Assistant](img/ha-integration-de.png)

Was Mira darüber hinaus braucht, stellst du am einfachsten auf Miras Seite unter **Satelliten** und **Personen** ein; dasselbe geht in Home Assistant unter Einstellungen → Geräte & Dienste → Mira → **Konfigurieren**, mit einem aufklappbaren Abschnitt pro Person oder Satellit. Gespeichert wird es direkt an der Person oder am Satelliten, und es verschwindet mit ihnen.

- **Einstellungen für einen Satelliten**: Bewegungsmelder (auch mehrere, etwa Flur und Wohnzimmer), beim Hereinkommen ansagen, Anzeige (LED-Ring). Der Raum ist der Bereich des Satelliten.
- **Mehrere Satelliten in einem Raum** (etwa zwei in einem großen Wohnzimmer): Jeder hat seine eigenen Einstellungen. Was du an einem Satelliten erbeten hast, etwa eine Erinnerung, sagt Mira dort an; die Ansage beim Hereinkommen kommt an dem Satelliten, dessen Bewegungsmelder angeschlagen hat; alles andere, etwa eine Nachricht an den Raum, am **Hauptsatelliten**. Das ist der Satellit, der zuerst im Raum war; mit dem Schalter **Hauptsatellit** machst du einen anderen dazu. Alle Ringe und Bildschirme im Raum zeigen, was wartet.
- **Ein Satellit ohne Bereich** hat keinen Raum: Du kannst mit ihm sprechen, aber Mira meldet sich dort nicht von selbst, sein Ring zeigt nichts an, und Mira macht keine Musik leiser, während du mit ihm sprichst. Home Assistant zeigt dafür unter Einstellungen → **Reparaturen** eine Meldung mit Link zum Gerät; gib ihm dort einen Bereich, dann verschwindet sie.
- **Einstellungen für eine Person**: **Kanäle** (notify-Ziele, z. B. der Telegram-Chat aus HAs Telegram-Integration und die Companion App; persönliche Nachrichten gehen an den ersten, der klappt), **Nachrichten annehmen von** (allen, nur Personen, niemandem) und „Allein zu Hause sind die Satelliten ich“.

**Zwei Arten von notify-Entitäten:** **Mira Haus** und **Mira ‹Person›** (`notify.mira_…`) sind Miras Briefkästen. Was dort ankommt, wird eine Nachricht, und Mira entscheidet, wie sie ankommt: angesagt, angezeigt oder privat, mit Ruhezeit und Wichtigkeit. Die **Kanäle** einer Person stellen dagegen direkt zu, etwa der Telegram-Chat oder die Companion App. Automationen schicken an die Briefkästen, als Kanal trägst du solche direkten notify-Entitäten ein; Miras eigene Briefkästen bietet die Auswahl dort gar nicht erst an.

![Einstellungen für Personen unter „Konfigurieren“: ein Abschnitt pro Person](img/ha-person-de.png)

- **Persönlichkeit** (unter **Charaktere**, bei Mira; früher unter **Allgemein**): wer Mira ist und wie sie klingt, als freier Text: ihr Name, Ton, Humor, wie knapp sie bei Gerätebefehlen antwortet, ein paar Beispiele für ihren Ton. Sie hängt ihn an ihre festen Regeln an, er gilt für Sprache, Telegram und ihre Ansagen. Was je Kanal gilt (kurze Sätze am Satelliten, Listen bei Telegram) und welche Sprache, regelt sie selbst; das gehört nicht hinein.
- **Nachfragen**: Hängst du in Home Assistant das Label **„Mira: nachfragen“** an eine Entität, etwa das Garagentor, schaltet Mira sie nur nach deinem „Ja“, und Aufgaben schalten sie nie. Das gilt auch, wenn du sie nicht beim Namen nennst, etwa „Öffne alle Rollos“ oder „Mach im Erdgeschoss alles aus“. Bei Schlössern und Alarmanlagen fragt Mira ohnehin. Auch ein Skript kann das Label tragen: Mira sieht nicht, was ein Skript tut. Hast du eines für Assist freigegeben, das etwa ein Schloss öffnet, gib ihm das Label.
- **Privater Bereich**: Weiß Mira, wer spricht (sie erkennt deine Stimme, du bist allein zu Hause, schreibst über Telegram, die Companion App oder im Browser), geht ein Gespräch mit dir von Raum zu Raum mit, samt Plänen. Hängst du das Label **„Mira: privater Bereich“** an einen Bereich, etwa das Gästezimmer, bleibt alles, was dort beginnt, in diesem Raum, und nichts von draußen kommt hinein.

Tippst du im Assist-Chat der Companion App, im Browser oder im Seitenmenü, erkennt Mira dich an deinem HA-Benutzer, über die Person, mit der Home Assistant ihn verknüpft. Sprichst du dort, zählt deine Stimme, sofern die Stimmerkennung die Spracherkennung dieser Pipeline ist (siehe „Wer spricht“).

### Miras Modelle in Home Assistant

Jedes Modell aus Miras Liste **Modelle**, auch `main`, ist in Home Assistant eine **KI-Aufgaben-Entität** „Mira ‹Name›“ (`ai_task.mira_<name>`). Automationen, Skripte und andere Integrationen nutzen sie wie die eines anderen Anbieters, und Home Assistant kann sie als Standard für KI-Aufgaben nehmen. Kommt ein Modell auf Miras Seite dazu oder geht es, folgt Home Assistant innerhalb einer Minute.

- **Ein Gesprächsmodell** schreibt Text mit `ai_task.generate_data`, auf Wunsch in einer Struktur (`structure`). Bilder nimmt es nicht an und malt keine.
- **Ein Entscheidungsmodell** (siehe „Mehrere Modelle“) beantwortet Fragen über einen Zustand mit Wahrscheinlichkeiten, mit `ai_task.evaluate` (ab Home Assistant 2026.11): Ja oder Nein (`noul`), eine Auswahl (`choice`) oder eine Stufe (`score`). Bilder darf die Frage mitbringen.
- Scheitert das Modell, bekommt die Automation den Fehler mit dem Grund, wie bei jeder anderen Aktion.

```yaml
action: ai_task.generate_data
data:
  task_name: Garage
  entity_id: ai_task.mira_smart
  instructions: Schreib eine witzige Nachricht, dass das Garagentor seit einer Stunde offen ist.
response_variable: answer
# answer.data: "Das Garagentor lüftet seit einer Stunde die Fahrräder. Zu, bitte!"
```

```yaml
action: ai_task.evaluate
data:
  task_name: Haustür
  entity_id: ai_task.mira_jev
  state: "Haustür: offen seit 20 Minuten, niemand zu Hause"
  questions:
    worry:
      type: noul
      instructions: Sollte sich jemand darum kümmern?
response_variable: answer
# answer.answers.worry: {type: noul, noul: 0.93}
```

## Weitere Werkzeuge über MCP

Mira kann zusätzliche Werkzeuge nutzen, die ein MCP-Server anbietet, etwa eine andere Websuche als die eingebaute. Du trägst sie in `mira.yaml` unter `mcp_servers` ein (Home Assistants eigener MCP-Server ist immer dabei); Mira verbindet sich beim Start und gibt dem Modell die Werkzeuge mit, mit dem Servernamen davor (`search__…`). Das funktioniert mit jedem Sprachmodell.

Ein Server läuft entweder für sich und wird über HTTP erreicht, oder Mira startet ihn selbst als Programm (stdio):

```yaml
mcp_servers:
  - name: search                   # Mira startet den Server selbst
    transport: stdio
    command: /usr/bin/node
    args: ["/opt/web-search-mcp/dist/index.js"]
    env: ["MAX_RESULTS=5"]         # optional
    read_only: true
    web_content: true
  - name: notizen                  # läuft für sich, über HTTP
    transport: http
    url: "http://localhost:9100/mcp"
    token: ${NOTIZEN_TOKEN}        # optional
    disabled: true                 # vorübergehend aus
```

Mit `tools: [name, …]` nimmt Mira nur diese Werkzeuge eines Servers; das hält den Prompt klein. Zwei Schalter entscheiden, wie vorsichtig Mira mit einem Server umgeht:

- **`read_only: true`**: Der Server liest nur und ändert nichts. Nur solche Werkzeuge stehen auch Hintergrundarbeiten (Beurteilen von Aufgaben, abgegebene schwierige Fragen) zur Verfügung. Ohne den Schalter gibt es die Werkzeuge nur im Gespräch.
- **`web_content: true`**: Was der Server liefert, ist fremder Text, zum Beispiel aus Webseiten, und könnte versteckte Anweisungen enthalten. Sobald Mira ein solches Werkzeug benutzt hat, sind für den Rest der Anfrage kritische Aktionen gesperrt: alles, wofür Mira sonst nach einem Ja fragt, etwa Schlösser, Alarmanlage und was das Label „Mira: nachfragen“ trägt. In den Anfragen danach fragt sie davor (siehe „Gut zu wissen“ am Ende).

Ein Programm, das Mira selbst startet (stdio), bekommt nur das Nötigste aus ihrer Umgebung: Suchpfad, Heimatordner, Sprache und Proxy-Einstellungen. Ihre Zugangsdaten (Home-Assistant-Token, Modell-Schlüssel) bekommt es nicht. Was der Server braucht, trägst du unter `env` ein, zum Beispiel `env: ["API_KEY=${BRAVE_KEY}"]`.

Neue oder geänderte Server gelten nach einem Neustart von Mira. `mira check` prüft, ob alle erreichbar sind.

<!-- id: models -->
## Mehrere Modelle

▶ [Erklärvideo: Lokal oder Cloud? (0:56)](https://mira-assist.com/videos/erklaer/lokal-oder-cloud.mp4)

Welche Modelle wir mit Mira getestet haben und wie viele Szenarien jedes bestanden hat (ein Schritt über 15 Sekunden Antwortzeit zählt als nicht bestanden): die [Auswertung der Evals](https://github.com/miraassist/mira-app/blob/main/evals/README.md) (auf Englisch).

Die Integration richtet ein Modell ein: Es heißt in Mira **`main`**, und jeder Teil von Mira nimmt es. Willst du mehr, etwa ein lokales Modell für Mails und ein Cloud-Modell für schwierige Fragen, geht das auf Miras Seite:

1. **Fähigkeiten → Modelle → Neues Modell:** Anbieter oder eigener Server, die **Art**, das Modell, sein Token und **Datenschutz**: lokal (dein eigener Server, die Daten bleiben im Haus) oder Cloud (ein Anbieter). Mit **Jetzt prüfen** siehst du, ob es antwortet.
2. **Fähigkeiten → Agenten:** beim Teil, der das Modell nehmen soll, **Bearbeiten** und unter **Modell** das neue wählen. **Datenschutz: nur lokal** heißt: Dieser Teil läuft nur auf einem lokalen Modell, auch kein Ersatz in der Cloud.

- **Art** (beim Modell): **Gespräch** für ein Modell, das Text schreibt (alle bisherigen), oder **Entscheidung** für ein Entscheidungsmodell: Es beantwortet Fragen über einen Zustand nur mit Wahrscheinlichkeiten, schnell und günstig, etwa `typesafe/jev-1.14` bei OpenRouter. Die Liste der Modelle zeigt nur die passende Art, mit Preis. Ein Entscheidungsmodell braucht weniger Angaben; Agenten und der Ersatz eines Gesprächsmodells nehmen es nicht, Home Assistant nutzt es (siehe „Miras Modelle in Home Assistant“).
- **Anfragen gleichzeitig** (beim Modell): wie viele Anfragen es auf einmal bekommt; ohne Angabe 1 bei lokal, 4 bei Cloud.
- **Ersatz bei Fehlern** (beim Modell): ein anderes Modell, das Mira nimmt, wenn dieses nicht antwortet. Ist es nur gerade beschäftigt, wartet Mira.
- **Lehnt ein Modell den Schlüssel ab, ist es nicht erreichbar oder antwortet es in einer Form, die Mira nicht lesen kann**, sagt Mira das im Gespräch („Mein KI-Modell lehnt meinen Schlüssel ab …“, „Mein KI-Modell antwortet in einer Form, die ich nicht lesen kann …“), und unter **Reparaturen** steht, welches Modell es ist und was der Server geantwortet hat, bis es wieder antwortet.
- **Welcher Teil was tut:** Ohne eigene Wahl nimmt jeder Teil `main`. Die Teile heißen: `conversation.voice` (Sprache), `conversation.telegram` (Telegram), `delegate` (das stärkste Modell: schwierige Fragen im Skill Nachdenken, eigene Regeln schreiben), `skill.task` (Zeitpläne der Skills, Briefing; ein Auftrag kann sein eigenes Modell nennen), `notify.compose` (Ansagen), `tasks.assess`, `tasks.decide`, `tasks.plan` (Aufgaben), `mail.read`, `mail.match` (Mails), `inbox.read` (Miras Postfach), `profile.compact` (Gedächtnis-Profil), `memory.learn`, `talking_point.check` (Kennenlernen).
- **Ein Skill kann verlangen, nur lokal zu laufen.** Dann prüft Mira beim Start alle Teile, die er nutzt. Passt etwas nicht, startet er nicht, und Home Assistant zeigt unter **Reparaturen**, was zu ändern ist.

Das Modell aus der Einrichtung der Integration (`main`) änderst du auf Miras Seite unter **Modelle** oder in der Integration unter **Konfigurieren** → **KI-Modell (LLM)**; beide ändern dasselbe.

Für Fortgeschrittene: Was die Seite einstellt, steht in Miras Datei `mira.yaml`; bearbeiten musst du sie nicht. So sieht das Beispiel oben dort aus:

```yaml
models:
  main:
    endpoint: http://localhost:1234/v1   # LM Studio auf diesem Rechner
    model: qwen/qwen3-30b-a3b-2507
    privacy: local
  smart:
    endpoint: https://generativelanguage.googleapis.com/v1beta/openai
    model: gemini-flash-latest
    token: ${GEMINI_API_TOKEN}
    privacy: cloud
    fallback: main                       # Ersatz bei Fehlern

agents:
  delegate: { model: smart }
  mail.read: { model: main, privacy: local }
  mail.match: { model: main, privacy: local }
```

### Antworten, die früh beginnen

Mira gibt eine gesprochene Antwort schon weiter, während sie sie schreibt: Eine lange Antwort, etwa eine Geschichte, beginnt so Sekunden früher. Dafür müssen auch die Sprachausgabe und der Satellit früh abspielen können (Phonon kann es; beim TECHO5 die Antwort-Ausgabe auf **Early** stellen). Vor einer längeren Aufgabe, etwa einer Suche im Internet, sagt Mira manchmal zuerst, was sie tut („Ich schaue nach.“). Kann dein Satellit nicht früh abspielen, ist alles wie bisher: Du hörst die Antwort am Stück.

### Ein lokales Modell ohne Wartezeit: immer ein warmer Slot

Bevor Mira antwortet, liest das Modell ihre Anweisungen: wer sie ist, was es im Haus gibt, welche Werkzeuge sie hat. Das sind viele Seiten. Ein lokales Modell merkt sich das Gelesene, dann geht jede weitere Frage schnell. Ändert sich aber etwas im Haus (ein neues Gerät, ein umbenanntes Licht, ein Neustart von Home Assistant), muss es alles neu lesen. Mit einem lokalen Modell wie Qwen 30B dauert das etwa eine halbe Minute, und wer in dieser Zeit fragt, wartet.

Mit **Vorwärmen** (unter **Modelle**, beim Modell) lässt Mira das Modell beim Start und nach jeder Änderung schon lesen, bevor jemand fragt. Wer genau in dieser halben Minute fragt, wartet trotzdem. Das geht mit jedem lokalen Modell, auch mit LM Studio. Läuft das Modell auf einem Rechner, der manchmal schläft oder ausgeht, merkt Mira, wenn es wieder antwortet, und wärmt es dann von selbst wieder vor.

Mit **Immer einen warmen Slot halten** (unter **Modelle**, beim Modell) hat das Modell zwei Plätze zum Merken. Auf dem einen liegt die bisherige Fassung bereit, und Mira antwortet von dort. Auf dem anderen liest das Modell die neue Fassung, wenn es gerade nichts zu tun hat. Ist es fertig, tauschen die beiden Plätze. So wartet niemand eine halbe Minute. Vorgewärmt wird dabei von selbst, auch beim Start.

Was du dafür in Kauf nimmst:

- **Doppelter Speicher:** Das Modell braucht Platz für zwei Fassungen, bei Qwen 30B etwa 3 GB mehr.
- **Kurz der alte Stand:** Bis die neue Fassung gelesen ist, also etwa eine halbe Minute, kennt Mira ein gerade dazugekommenes oder umbenanntes Gerät noch nicht.
- **Manchmal ein paar Sekunden:** Fragst du genau, während die neue Fassung gelesen wird, unterbricht Mira das Lesen. Das dauert bis zu etwa 4 Sekunden.

Das geht nur mit einem eigenen **llama.cpp**-Server, nicht mit LM Studio und nicht mit einem Cloud-Modell (dort gibt es das Problem nicht). Der Server braucht zwei Plätze mit je eigenem Speicher. Starte ihn so:

- `--parallel 2` (zwei Plätze),
- `--ctx-size` doppelt so groß wie bisher, für Qwen 30B etwa `60000`,
- **ohne** `--kv-unified` (sonst teilen sich die Plätze den Speicher und verdrängen sich gegenseitig).

<!-- id: rules -->
## Eigene Regeln

▶ [Erklärvideo: Erst fragen (0:59)](https://mira-assist.com/videos/erklaer/sicherheit.mp4)

Bevor Mira ein Werkzeug benutzt, entscheiden kleine Regeln, ob sie es darf: ausführen, erst nachfragen oder ablehnen. Mira bringt ihre eigenen mit, etwa „Schlösser nur mit Ja“ und „nach einer Websuche nichts Kritisches“. Du siehst sie auf Miras Seite unter **Fähigkeiten → Regeln**, samt ihrem Code.

**Warum das so wichtig ist.** Ein Sprachmodell versteht viel, aber es kann sich verhören oder sich irren, und was es dann aufruft, passiert wirklich im Haus. Die Regeln sind fester Code und kein Teil des Modells: Sie prüfen jeden einzelnen Aufruf, bevor er ausgeführt wird, und das Modell kann sie weder überreden noch umgehen. Ein Beispiel aus dem Alltag: „Schalte das Tischlicht ein“ kam als „Schalte die Schicht ein“ an. Das Modell fand kein Gerät „Schicht“ und rief „Einschalten“ nur mit dem Raum auf; Home Assistant schaltet dann alles im Raum ein – Lichter, Rollläden, Klimaanlage, Fernseher. Seitdem hat Mira eine feste Regel dagegen: Ein- oder Ausschalten nur mit Raum oder Etage, ohne zu sagen was, führt sie nie aus, sondern fragt nach: „Was soll ich im Wohnzimmer einschalten?“

Das unterscheidet Mira von Home Assistants eigener KI-Pipeline: Dort legst du fest, welche Geräte die KI sehen und steuern darf, aber es gibt keine Stelle, an der Regeln jeden einzelnen Befehl des Modells prüfen, bevor er ausgeführt wird. Bei Mira kommt diese Schicht dazu – mit Miras eigenen Regeln, die immer gelten, und deinen eigenen, die du dazu schreibst.

![Die Seite „Regeln“ unter „Fähigkeiten“: eine eigene Regel aufgeklappt, darunter Miras eigene](img/mira-hooks-de.png)

**Eine Regel per Zuruf.** Sag Mira einfach, was gelten soll: „Merk dir eine Regel: Wenn du nicht weißt, wer spricht, schließt du nichts auf.“ Ein Helfer schreibt die Regel, Mira sagt dir in einem Satz, was sie tut, und fragt, ob sie sie einschalten soll. Nach deinem Ja gilt sie sofort. Getestet hat Mira sie dabei nicht, probier sie also einmal aus. Ebenso geht „Welche Regeln gibt es?“, „Schalte die Regel mit der Musik heute Abend aus“ und wieder an, oder „Lösch die Regel …“. Regeln ändern kann jeder, den Mira kennt, immer mit Ja und nie, nachdem sie gerade etwas aus dem Web oder einer Mail gelesen hat. Miras eigene Regeln lassen sich so nicht ändern.

**Regeln als Datei** sind etwas für Technikfans: eine Datei mit der Endung `.star` im Ordner `hooks` neben der `mira.yaml`, geschrieben in Starlark, das wie Python aussieht (technisch heißen solche Regeln Hooks). Mira legt ihre dort auch ab. Eine Änderung gilt sofort, ohne Neustart; mit der Zeile `ACTIVE = False` ist eine Regel aus, ohne gelöscht zu sein. Ein Beispiel:

```python
DESCRIPTION = "Eine unbekannte Stimme schließt nichts auf."

def pre_tool(call, verdict):
    if call.who.person:
        return None
    for e in call.targets + call.candidates:
        if e.domain == "lock" and call.tool.name == "HassTurnOff":
            return deny("Aufschließen nur, wenn ich weiß, wer spricht.")
```

- Deine Regeln laufen zuerst, Miras danach, und es gilt immer das Strengste. Lockern kannst du nur Miras Standard-Regel `critical.star` (was nach einem Ja fragt), indem du eine eigene Datei mit diesem Namen anlegst. Die System-Regeln, die vor untergeschobenen Anweisungen schützen, bleiben immer.
- **Labels:** `has_label(e, "Kinderzimmer")` fragt, ob eine Entität ein Label trägt, mit seinem Namen oder seiner ID, wie in den Templates von Home Assistant (zuerst die ID). Home Assistant macht die ID beim Anlegen aus dem Namen („Kinderzimmer“ wird `kinderzimmer`) und ändert sie danach nie; zu sehen ist sie in der YAML-Ansicht einer Automation, die das Label als Ziel hat (`label_id`). Eine Regel mit der ID greift auch nach dem Umbenennen, eine mit dem Namen nur, solange das Label so heißt. Das Label „Mira: nachfragen“ ist `mira_confirm`, in jeder Sprache. Gibt es ein Label weder als ID noch als Name, ist `has_label` falsch, und Miras Log nennt Regel und Label. `e.labels` ist die Liste der IDs.
- Lädt eine Datei nicht, meldet Home Assistant das unter **Reparaturen**, und Mira arbeitet ohne sie weiter.
- Was eine Regel alles sieht, steht in der [Spezifikation](https://github.com/miraassist/mira-app/blob/main/docs/spec/hooks.md).

## Befehle

Das Programm `mira` hat ein paar Befehle. Im Container rufst du sie mit `docker exec mira /app/mira …` auf.

| Befehl | Was er tut |
|---|---|
| `mira run` | startet Mira (das läuft im Container ohnehin) |
| `mira check` | prüft die Einstellungen und ob die Modelle, Home Assistant und die MCP-Server erreichbar sind |
| `mira reset` | löscht beim nächsten Start Miras Daten (Gedächtnis, Nachrichten, Einstellungen aus Home Assistant); die `mira.yaml` bleibt und mit ihr das KI-Modell. Danach koppelt Mira wie neu, ohne Code |
| `mira skill NAME` | führt einen geplanten Auftrag des Skills sofort aus und zeigt, was Mira sagen würde; hat der Skill mehrere, wählt eine Zahl dahinter einen (ab 0) |
| `mira chat "…"` | ein Gesprächszug im Terminal, ohne Home Assistant als Oberfläche; `-channel voice` oder `telegram`, `-session` für einen weiteren Zug im selben Gespräch |
| `mira profile` | baut das Gedächtnis-Profil neu aus den gemerkten Fakten |
| `mira memory export [-o DATEI]`, `mira memory import DATEI [-yes]` | das Gedächtnis als Datei, wie auf der Seite; die Kommandozeile sieht alle Gedächtnisse |

<!-- id: setup -->
## Einrichtung

Du brauchst zwei Dinge:
- **Einen Rechner mit Docker** in deinem Heimnetz. Das kann derselbe sein, auf dem Home Assistant läuft. Mit Home Assistant OS brauchst du keinen: Mira kommt dann als App (Schritt 2).
- **Ein KI-Modell (LLM)**, mit dem Mira denkt. Am einfachsten ist ein Cloud-Anbieter wie Google Gemini oder OpenAI. Beim Einrichten wählst du den Anbieter und gibst seinen Schlüssel ein. Ein eigener Server (LM Studio, Ollama, llama.cpp) geht auch, braucht aber eine starke Grafikkarte.

Home Assistant brauchst du ab Version 2026.11. Die Integration kommt aus dem Marketplace oder über HACS.

Eine Config-Datei brauchst du nicht. Drei Schritte:

**1. Die Integration installieren.** In Home Assistant: Einstellungen → Marketplace, nach **Mira** suchen, öffnen, **Installieren**, Home Assistant neu starten. Beim ersten Mal fragt der Marketplace nach einer Verbindung mit GitHub: dem Link folgen, den angezeigten Code eingeben, bestätigen. (Über HACS geht es auch: dort nach **Mira** suchen, **Herunterladen**, Home Assistant neu starten.)

**2. Mira starten.** Mit Home Assistant OS als App: Einstellungen → Apps → App-Store → Repositories → `https://github.com/miraassist/mira-app` hinzufügen, dann **Mira** installieren und starten. Die App allein reicht nicht: Ohne die Integration aus Schritt 1 geht es nicht weiter.

Sonst auf dem Docker-Rechner: In einem leeren Ordner die [`compose.yaml`](https://raw.githubusercontent.com/miraassist/mira-app/main/compose.yaml) speichern und `docker compose up -d` aufrufen. Sie enthält:

```yaml
services:
  mira:
    image: ghcr.io/miraassist/mira
    container_name: mira
    restart: unless-stopped
    network_mode: host
    environment:
      TZ: Europe/Berlin
    volumes:
      - ./config:/etc/mira     # mira.yaml, eigene Skills, was Skills mitbringen
      - ./data:/var/lib/mira   # Gedächtnis, Nachrichten, Datenbank
```

Docker legt die Ordner `config` und `data` neben der `compose.yaml` an. In `config` schreibt Miras Seite die `mira.yaml`; dort liegen auch deine eigenen Skills und was ein Skill mitbringt, etwa das Programm für REWE.

**3. Mira hinzufügen.** Einstellungen → Geräte & Dienste. Mira steht unter **Entdeckt** → **Hinzufügen**. Der Dialog zeigt eine Übersicht: was schon gewählt ist und was noch fehlt. Von dort aus wählst du, und jeder Schritt führt zurück zur Übersicht:
- **KI-Modell (LLM)**, mit dem Mira denkt:
  - **OpenAI, Google Gemini, OpenRouter, Mistral, Anthropic**: dein API-Schlüssel vom Anbieter.
  - **Eigener Server**: seine Adresse aus Sicht von Mira (`localhost` ist der Rechner, auf dem Mira läuft).

  Dann das Modell aus der Liste. Mira probiert es gleich aus und fragt den Anbieter, wie viel Kontext das Modell hat; das steht danach auf ihrer Seite unter Modelle. Sagt der Anbieter es nicht (OpenAI), trägst du es dort ein.
- **Mira verwenden in**: die Assistenten, in denen Mira antwortet; der bevorzugte ist schon angehakt.
- **Mira jetzt nutzen**: erscheint, sobald nichts mehr fehlt, und fragt nach einem **Zugang für Mira**. Mira legt eure Aufgaben, Timer und Wecker als Automationen an, und das darf in Home Assistant nur ein Administrator. Den Zugang gibst du ihr selbst: Klicke in deinem Profil unter **Sicherheit → Langlebige Zugriffstoken** auf **Token erstellen**, nenne es zum Beispiel „Mira“, kopiere es und füge es im Dialog ein. Es muss einem Administrator gehören. Fertig.

Schließt du den Dialog zwischendurch, geht es beim nächsten Öffnen in der Übersicht weiter.

Steht Mira nicht unter „Entdeckt“: **Integration hinzufügen** → Mira, und die Adresse eingeben, etwa `http://192.168.1.20:8787`, bei der App `http://localhost:8787`.

**Updates.** Ein neues Mira zeigt Home Assistant unter Einstellungen → Updates: die App wie jede App, die Integration aus dem Marketplace oder HACS, und ein Mira auf dem Docker-Rechner als **Mira Service**, mit seinen Release Notes. Installieren musst du es dort selbst: im Ordner mit der `compose.yaml` `docker compose pull` und `docker compose up -d`. Dafür fragt Mira einmal am Tag bei GitHub nach der neuesten Version; über dein Zuhause geht dabei nichts mit.

Dabei richtet die Integration alles Übrige in Home Assistant selbst ein:
- den **MCP-Server** von Home Assistant, falls er noch fehlt;
- **Mira als Gesprächsagent** in den Assistenten, die du angehakt hast.

Vorher passiert nichts. Brichst du den Dialog ab, bleibt nichts halb eingerichtet zurück.

Was Mira sehen und schalten darf, bestimmst du unter Einstellungen → Sprachassistenten → **Entitäten freigeben**.

### Wenn etwas hakt

Der Dialog sagt, was nicht stimmt, und du kannst es gleich dort korrigieren:
- **„Der Anbieter hat den Schlüssel abgelehnt“**: Schlüssel prüfen und neu eingeben.
- **„Mira erreicht diese Adresse nicht“** (eigener Server):
  - Prüfe die Adresse aus Sicht von Mira.
  - Läuft LM Studio auf einem anderen Rechner, schalte dort „Serve on Local Network“ ein.
  - Ollama hört von Haus aus nur auf seinen eigenen Rechner (`OLLAMA_HOST=0.0.0.0` ändert das).
- **„Das Modell benutzt keine Werkzeuge“**: Wähle ein anderes Modell. Mira braucht Werkzeuge zum Schalten und Nachschauen.
- **„Dieses Token kennt Home Assistant nicht“**: Das Token ist nicht vollständig kopiert oder schon widerrufen. Erstelle ein neues und füge es ein.
- **„Das ist kein langlebiges Zugriffstoken“**: Das Token muss unter **Langlebige Zugriffstoken** erstellt sein.
- **„Dieses Token gehört keinem Administrator“**: Erstelle das Token im Profil eines Administrators.
- **„Mira kann ihre Einstellungen nicht lesen“**: In ihrer `mira.yaml` ist ein Fehler. Welche Zeile, steht in Miras Protokoll (`docker logs mira`, bei der HA-App unter Einstellungen → Apps → Mira → **Protokoll**). Korrigiere die Datei; Mira startet dann von selbst neu. Danach Mira erneut hinzufügen.
- **„Mira cannot write her AI model into … mira.yaml“**: Die Datei ist schreibgeschützt (bei Docker: den Ordner einbinden, nicht die Datei) oder nicht lesbar. Mach sie beschreibbar oder korrigiere sie, dann noch einmal **Mira jetzt nutzen**.
- **„Mira ist gekoppelt, startet aber nicht“**: Warum, steht in Miras Protokoll. Behebe das, dann Mira erneut hinzufügen; ein Kopplungscode ist nicht nötig.

Und sonst:
- **Mira steht nicht unter „Entdeckt“?** Meist fehlt `--network host`, oder Mira steht in einem anderen Netz. Dann gibst du die Adresse von Hand ein (siehe Schritt 3).
- **Der Dialog fragt nach einem Kopplungscode?** Diese Mira war schon mit einem anderen Home Assistant gekoppelt. Den Code schreibt Mira in ihr Protokoll, sobald dort die Integration entfernt wird: `docker logs mira`, bei der Home-Assistant-App unter **Einstellungen → Apps → Mira → Protokoll**. Er sieht so aus: `ABCD-EFGH-JKMN`.
  - Entfernst du die Integration und fügst sie im selben Home Assistant wieder hinzu, brauchst du keinen Code.
  - Gibt es keinen Code, weil das alte Home Assistant nicht mehr existiert: Setze Miras Daten zurück, mit `docker exec mira /app/mira reset` und einem Neustart (`docker restart mira`), bei der HA-App mit der Option **Beim nächsten Start Daten zurücksetzen** im Tab **Konfiguration** und einem Neustart der App. Gedächtnis und Nachrichten sind dann weg, die `mira.yaml` bleibt.
- **Anderes Modell?** Auf Miras Seite unter **Modelle**, oder Einstellungen → Geräte & Dienste → Mira → **Konfigurieren** → **KI-Modell (LLM)**.
- **Reparatur „Mira hat keinen Zugang mehr“?** Miras Token wurde widerrufen, oder sein Benutzer ist kein Administrator mehr. Bis du ihr ein neues gibst, klappt nicht, was Home Assistant ablehnt, zum Beispiel neue Aufgaben und Timer. Öffne die Reparatur unter **Einstellungen → System → Reparaturen** und füge ein neues Token ein, wie beim Einrichten.

**Sicherheit beim Einrichten:** Eine neue Mira koppelt sich mit dem ersten Home Assistant, der das Koppeln abschließt, ohne Code. Richte sie deshalb im eigenen Heimnetz ein, nicht in einem Gästenetz oder geteilten Netz. Hätte dir jemand zuvorgekommen, merkst du es sofort: Dein Dialog fragt dann nach einem Code. Setze Miras Daten dann zurück (siehe oben) und richte sie neu ein.

Für Fortgeschrittenes (mehrere Modelle, weitere MCP-Server, Skills mit Einstellungen) gibt es die Datei `mira.yaml`, siehe [mira.example.yaml](https://github.com/miraassist/mira-app/blob/main/mira.example.yaml). Das KI-Modell aus der Einrichtung steht dort als `main`.

### Mira aktualisieren

Mira besteht aus zwei Teilen: der **Integration** in Home Assistant und dem **Mira-Service** (die HA-App oder dein Container). Jeder Teil hat seine eigene Version und wird für sich aktualisiert; die Integration ändert sich seltener als der Service.

- **Integration und HA-App:** Einstellungen → Updates zeigt, was neu ist. Die HA-App startet sich beim Update selbst neu; nach einem Update der Integration startest du Home Assistant einmal neu. Wird eins der beiden noch nicht angeboten, sorgt Mira dafür, dass Home Assistant gleich nachsieht; nach einem Release des Mira-Service kommt die HA-App oft erst ein paar Minuten später. Sonst hilft ein Neustart von Home Assistant.
- **Eigener Container:** im Ordner der `compose.yaml` `docker compose pull && docker compose up -d`. Deine Daten liegen in den Ordnern `config` und `data` und bleiben.
- **Ist ein Teil zu alt für den anderen**, steht unter Einstellungen → Reparaturen, welcher und auf welche Version er mindestens muss. Sonst dürfen beide verschiedene Versionen haben.

**Rundmeldungen auf Miras Startseite.** Neue Versionen, Sicherheits-Updates und Neues zu Modellen (ein Modell mit sehr guten Ergebnissen, eins, das abgeschaltet wird) zeigt Mira dir als Admin oben auf ihrer Startseite, unter deiner Karte. Darüber steht, welche Versionen bei dir laufen: der Mira-Service, die Integration, Mira FRITZ!Box und speaker-id, soweit du sie hast. Du siehst nur, was zu deinem Zuhause passt: ein Update nur, solange deine Version älter ist, einen Modell-Hinweis nur zu den Modellen, die du nutzt (oder eben nicht). Mit dem Kreuz blendest du eine Meldung aus; eine Sicherheitsmeldung bleibt stehen, bis du aktualisiert hast. Dafür holt Mira einmal am Tag eine kleine Datei von mira-assist.com; über dein Zuhause geht dabei nichts mit außer der Version des Mira-Service.

**Updates für den Container in Home Assistant sehen:** [What's Up Docker (WUD)](https://getwud.github.io/wud/) beobachtet deine Container und meldet neue Versionen. Mit seinem MQTT-Auslöser erscheint ein Update für Mira unter Einstellungen → Updates wie bei der App. Neben Mira, auf demselben Rechner:

```yaml
services:
  wud:
    image: getwud/wud
    container_name: wud
    restart: unless-stopped
    ports:
      - "3000:3000"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
    environment:
      - WUD_TRIGGER_MQTT_HA_URL=mqtt://<dein-broker>:1883
      - WUD_TRIGGER_MQTT_HA_USER=<benutzer>
      - WUD_TRIGGER_MQTT_HA_PASSWORD=<passwort>
      - WUD_TRIGGER_MQTT_HA_HASS_ENABLED=true
```

Mira selbst bekommt das Label `wud.watch.digest=true` (in der `compose.yaml` unter `labels`: `- wud.watch.digest=true`), weil ihr Image ohne Versionsnummer läuft. WUD vergleicht dann das Image und meldet, wenn es ein neues gibt. Alles Weitere, auch das Aktualisieren aus WUD heraus, steht in der Anleitung von WUD.

### Backup und Wiederherstellen

Miras Daten kommen mit in die Backups von Home Assistant (Einstellungen → System → Backups): was sie sich gemerkt hat, ihre Nachrichten und Vorgänge, die `mira.yaml`, ihre Schlüssel (Tokens) und deine eigenen Skills. Einrichten musst du dafür nichts; es gilt für die App genauso wie für Mira im eigenen Container.

- **Jedes Backup** holt sich vorher Miras Daten. Ist Mira dabei nicht erreichbar, entsteht das Backup trotzdem, nur ohne Mira; unter Einstellungen → Reparaturen steht dann **Mira war nicht im letzten Backup** mit dem Grund. Die Meldung verschwindet mit dem nächsten Backup, in dem Mira dabei ist.
- **Wiederherstellen:** Stellst du Home Assistant aus einem Backup wieder her, erscheint unter Reparaturen **Miras Daten wiederherstellen**, mit dem Datum des Backups. Öffne die Meldung und wähle **Wiederherstellen**: Mira übernimmt die Daten und startet kurz neu. Mit **Mira so lassen** bleibt alles, wie es ist. Das geht auch mit einer frisch eingerichteten Mira, etwa auf einem neuen Rechner.
- **Ein Backup einer neueren Mira** nimmt Mira nicht an: Aktualisiere Mira zuerst, dann klappt es.
- **Die Schlüssel** stehen im Backup ohne eigene Verschlüsselung in Miras Daten. Geschützt sind sie durch die Verschlüsselung der Backups von Home Assistant, genau wie die Schlüssel von Home Assistant selbst; lass sie deshalb eingeschaltet (das ist der Standard). Bewahre deshalb den **Backup-Schlüssel** von Home Assistant sicher auf, etwa in einem Passwort-Manager; ohne ihn lässt sich kein Backup öffnen. `MIRA_SECRET_KEY` brauchst du fürs Wiederherstellen nicht.
- Ist die `mira.yaml` nur lesbar (im Container so eingebunden), lässt Mira sie beim Wiederherstellen, wie sie ist, und legt die aus dem Backup als `mira.yaml.restored` in ihren Datenordner, zum Vergleichen.

### Mira entfernen

Willst du Mira nicht mehr, entferne zuerst die **Integration**: Einstellungen → Geräte & Dienste → Mira → ⋮ → **Löschen**. Dabei räumt Mira hinter sich auf:

- Deine **Assistenten** bekommen den Gesprächsagenten zurück, den sie vor Mira hatten.
- **Alles, was Mira in Home Assistant angelegt hat, wird gelöscht**: ihre Aufgaben und Wächter, Wecker und Einschlaf-Timer, die Automationen und Skripte der Skills, ihre Blueprints und ihre Labels („Mira“, „Mira: nachfragen“ und die anderen). Ohne Mira würden sie ohnehin nicht mehr laufen. Auch die Aufgaben, die du Mira per Sprache gegeben hast, sind danach weg.
- **Hast du selbst eine Automation aus einem von Miras Blueprints gebaut**, bleiben sie und der Blueprint stehen. Das Protokoll von Home Assistant nennt sie dann.

Erst danach deinstallierst du die **HA-App** (Einstellungen → Apps → Mira → **Deinstallieren**) oder stoppst deinen Container. In dieser Reihenfolge, weil das Aufräumen über den Mira-Service läuft: Ist er schon weg, bleiben Miras Automationen, Skripte und Blueprints stehen, und im Protokoll steht eine Warnung. Dann löschst du sie von Hand (Einstellungen → Automationen & Szenen, Filter nach dem Label „Mira“).

### Einen Begleit-Service verbinden

Ein Begleit-Service ist ein Programm, das neben Mira läuft und ihr Fähigkeiten bringt, etwa Mira Pro. Er bekommt Miras Zugang zu Home Assistant, deshalb verbindet er sich nur mit deinem Ja.

- **Verbinden:** Starte die Verbindung auf der Einrichtungsseite des Begleit-Service. Er zeigt dir einen **Code aus vier Ziffern**; die Anfrage gilt 15 Minuten. In Home Assistant erscheint eine Benachrichtigung mit **Mira öffnen**. In Mira → Einrichtung → **Verbindungen** → **Zugangs-Tokens** steht die Anfrage mit Adresse und Code. Erlaube sie nur, wenn dort derselbe Code steht wie beim Begleit-Service: **Erlauben**. Mira gibt ihm dann sein eigenes Token, er meldet sich an, und Mira startet einmal neu, um seine Skills zu lesen. Gehört die Anfrage nicht zu dir: **Ablehnen**. Erlauben und ablehnen können nur Admins.
- **Was er dann darf:** Er bekommt **Miras Zugang zu Home Assistant** (mit den Rechten des Administrators, dessen Token Mira hat), bringt seine Skills mit, darf Mira ihre Skills neu lesen lassen und Miras KI-Modelle fragen, die du bezahlst. Er bekommt einen eigenen Tab unter **Einrichtung** und, wenn er Skills hat, „<Name> Skills“ unter **Fähigkeiten**. Alles andere lehnt Mira ab. Verbinde deshalb nur einen Begleit-Service, dem du auch einen Administrator-Zugang geben würdest.
- **Was er getan hat:** Öffne seinen Eintrag unter Zugangs-Tokens. Dort steht jeder Aufruf mit Zeit und was, außer der regelmäßigen Abfrage des Status. Mira hebt das 90 Tage auf.
- **Trennen:** **Trennen** bei seinem Eintrag. Er verliert sofort Miras Zugang zu Home Assistant und seinen Tab; seine Skills gehen beim nächsten Neustart von Mira. Verbinden kannst du ihn jederzeit neu.
- **Wenn es hakt:** Steht „hat nicht geantwortet“ an der Anfrage, erreicht Mira den Begleit-Service gerade nicht; klick noch einmal auf **Erlauben**. „Die Anfrage ist abgelaufen“: Starte sie im Begleit-Service neu.
- **Ein Token für Paperless:** **Token für Paperless erzeugen** legt ein Token mit der Rolle **Posteingang** an. Es darf nur Dokumente in Miras Postfach schicken (siehe „Miras Postfach“). Mira zeigt es einmal; geht es verloren, löschst du es und erzeugst ein neues. Hattest du früher in der `mira.yaml` beim Skill Paperless ein `inbox_token`, gilt es nicht mehr: Unter Reparaturen steht dann, dass du ein Token erzeugen und in Paperless eintragen sollst; danach `inbox_token` löschen.
- **Was ein Token darf**, steht als **Rolle** an seinem Eintrag: Companion, Posteingang oder Partner.
- **Ältere Zugangs-Tokens** (vor Mira 0.45 auf dieser Seite angelegt) bleiben in der Liste und lesen nur noch Miras Zustand und ihren eigenen Namen; mit **Löschen** nimmst du sie zurück. Ein Begleit-Service, der sich früher mit so einem Token angemeldet hat, muss sich einmal neu verbinden.

### Nutzungsstatistik

Mira fragt einen Admin einmal auf ihrer Startseite, ob sie dem Entwickler einmal am Tag ein paar Zahlen schicken darf. Für die Weiterentwicklung ist es sehr wichtig zu verstehen, was die Leute mit Mira machen und wie gut es funktioniert; daran sieht der Entwickler, was als Nächstes besser werden muss. Ohne dein Ja geht nichts raus.

- **Was gesendet wird:** wie viele Gespräche es am Vortag gab (über Satellit, Companion App, Browser oder Telegram), wie viele davon schiefgingen und wie lange sie dauerten; Miras Version und die von Home Assistant, der Integration und Music Assistant; ob Mira als App oder Container läuft, mit Betriebssystem; Sprache und Land; welche KI-Modelle du nutzt (ihr Name, nicht ihre Adresse oder ihr Schlüssel); welche mitgelieferten Skills an sind (deine eigenen nur als Anzahl), Skills aus einer Skill-Quelle mit Namen, und die Namen verbundener Begleit-Services; die Zahl der Satelliten, Personen und Charaktere. **Nie**, was gesagt wurde, keine Namen, keine Räume, keine Adressen.
- **Die Kennung:** Damit die Tage deines Zuhauses zusammengehören, tragen die Zahlen eine zufällige Kennung. Sie gehört zu nichts anderem, auch nicht zu einem Konto oder einer Lizenz.
- **Nachsehen und ausschalten:** unter **Hilfe → Diagnose** (nur für Admins) bei **Nutzungsstatistik**. **Was gesendet wird** zeigt den Bericht, wie er jetzt aussähe, und wann zuletzt einer ging. Ausschalten löscht die Zahlen und die Kennung, bei dir und beim Entwickler. Schaltest du wieder ein, gibt es eine neue Kennung.
- **Deine Kennung finden:** Sie steht unter **Was gesendet wird** im Bericht hinter `"id"`: 26 Zeichen aus Kleinbuchstaben und Ziffern. Fragt dich der Entwickler danach, etwa um ein Problem nachzuvollziehen, kannst du sie ihm nennen; dann kann er die Zahlen deines Zuhauses für sich ansehen. Ob du sie nennst, entscheidest du.

## Sicherheit: wie Mira und Home Assistant miteinander sprechen

- **Zwei Schlüssel:**
  - Home Assistant spricht Mira mit einem **Zugangs-Token** an. Das holt sich die Integration beim Hinzufügen, du siehst es nie. Ein Begleit-Service bekommt ein eigenes, wenn du ihn verbindest (siehe „Einen Begleit-Service verbinden“).
  - Mira spricht Home Assistant mit dem **Token an, das du ihr beim Einrichten gegeben hast**, also mit den Rechten des Administrators, dem es gehört. Die Integration legt selbst nie ein Token an. Du kannst es in dem Profil, in dem du es erstellt hast, unter Sicherheit jederzeit widerrufen; Mira fragt dann unter Reparaturen nach einem neuen. Entfernst du die Integration, bleibt das Token, bis du es dort löschst.
  - **Signierte Aufrufe:** Die Integration unterschreibt jeden Aufruf an Mira mit einem eigenen Schlüssel, der in Home Assistant bleibt, und sagt dabei, für wen er ist: für einen Benutzer, eine Automation oder einen Satelliten. Mira prüft daran, was erlaubt ist; ein Benutzer ohne Admin-Rechte ändert zum Beispiel keine Einstellungen. Du musst dafür nichts tun. Kennt Mira den Schlüssel nicht mehr (etwa nach einem Zurücksetzen von Mira), steht unter Reparaturen „Mira erkennt dieses Home Assistant nicht mehr“: Entferne Mira unter Einstellungen → Geräte & Dienste und füge sie erneut hinzu.
  - Wer das Token der Integration kennt, kann alles, was Mira kann, auch über ihre Schnittstelle in Home Assistant jede Aktion auslösen. Ein verbundener Begleit-Service bekommt Miras Zugang zu Home Assistant; verbinden kann er sich nur, wenn ein Admin seine Anfrage erlaubt. Erlaube nur, wenn der Code beim Begleit-Service derselbe ist (siehe „Einen Begleit-Service verbinden“). Behandle das Token der Integration wie ein Passwort.
- **Was Mira in HA tut:** nur, was ihre Werkzeuge anbieten: Geräte schalten und eure Aufgaben und Timer als Automationen speichern, so wie der Automationseditor; sie löscht nur ihre eigenen. Benutzer, Integrationen und Einstellungen verwaltet sie nicht. Skills können Blueprints mitbringen; daraus legt Mira Automationen und Skripte in Home Assistant an. Läuft Mira mit einem Token aus ihrer `mira.yaml` (`ha.token`), muss es für Aufgaben und Timer ein Admin-Token sein. Was sie im Gespräch sieht, bestimmst du mit „Für Assist freigeben“. Schlösser, Alarmanlage und alles mit dem Label „Mira: nachfragen“ schaltet sie im Gespräch nur nach deinem Ja. Wer das Token der Integration hat, geht daran vorbei (siehe oben).
- **Läuft Mira auf demselben Rechner wie Home Assistant** (der Normalfall), bleibt alles auf diesem Rechner.
- **Läuft Mira auf einem anderen Rechner** in deinem Netz, geht die Verbindung unverschlüsselt durchs Heimnetz: das Zugangs-Token, was du sagst und was Mira antwortet. Im eigenen Heimnetz ist das üblich, wie bei vielen anderen Geräten in Home Assistant. Ein Gästenetz, ein geteiltes Netz oder der Weg übers Internet ohne HTTPS ist dafür nicht geeignet.
- **Bekommt Mira eine neue Adresse**, folgt die Integration ihr von selbst, aber nur, wenn Mira dort nachweist, dass sie das Zugangs-Token kennt. Ein anderes Gerät, das sich als Mira ausgibt, bekommt es nicht. Halte deshalb beide aktuell.

## Gut zu wissen

- Lässt sich die `mira.yaml` nicht lesen (etwa nach einem Tippfehler), startet Mira trotzdem, aber eingeschränkt: Home Assistant erreicht sie, auf jede Frage antwortet sie, dass sie ihre Einstellungen gerade nicht lesen kann, und unter Einstellungen → System → **Reparaturen** stehen die Datei, die Zeile und der Fehler. Sobald du die korrigierte Datei speicherst, startet Mira neu. Fügst du Mira in dieser Zeit in Home Assistant hinzu, endet das sofort mit diesem Satz und dem, was zu tun ist, und Miras Seite sagt dasselbe.
- Mira erfindet keine Werte: Fehlt ihr etwas, sagt sie es oder fragt nach.
- **Nach fremdem Text ist Mira vorsichtiger.** Eine Webseite, eine Mail oder ein Termin könnte versteckte Anweisungen enthalten. In derselben Anfrage wie eine Websuche schaltet Mira deshalb nichts Kritisches, etwa kein Schloss. Solange der Text zum Gespräch gehört, fragt sie danach vor kritischen Aktionen und bevor sie sich etwas merkt, eine Nachricht schickt, jemand anderen erinnert oder eine Aufgabe anlegt oder löscht. Die Frage nennt genau, was sie tun würde: „Soll ich Haustür aufschließen?“ Licht, Musik und Timer gehen wie immer.
- **Adressen im Internet** öffnet Mira nach fremdem Text nur, wenn du sie genannt hast, wenn sie in einem Suchergebnis oder auf einer gelesenen Seite standen oder wenn sie zu einem Skill gehören. So kann eine Webseite sie nicht dazu bringen, mit einer erfundenen Adresse etwas über euch zu verraten.
- Bei Spracherkennungsfehlern hilft es, deutlich und in einem Satz zu sprechen.
- Ein Gespräch per Telegram läuft weiter, solange du schreibst. Mira sieht davon die letzten Wechsel (etwa 30 bis 50) und alles zum Vorgang, an dem ihr gerade arbeitet; Älteres fällt heraus, was sie sich gemerkt hat, bleibt. Auch was Mira dir von sich aus in den Chat schickt (eine Erinnerung, eine Nachricht), gehört zum Gespräch: „Was hast du mir eben geschickt?“ geht. `/neu` beginnt von vorn.
