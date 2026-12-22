package skills

import (
	"fmt"

	"github.com/miraassist/mira-app/internal/i18n"
)

// Problem is why an enabled skill did not start, worded so that whoever
// wrote or enabled it can see what to fix. A skill with a problem is left
// out; the service starts all the same (docs/spec/skill-actions.md).
type Problem struct {
	Skill string
	kind  string
	args  []any
}

func problem(kind string, args ...any) *Problem { return &Problem{kind: kind, args: args} }

// NewProblem is for the checks outside this package (an unknown building
// block of a target).
func NewProblem(skill, kind string, args ...any) Problem {
	return Problem{Skill: skill, kind: kind, args: args}
}

// Kinds used outside the package.
const (
	KindUnknownFinish = "unknownfinish"
	KindUnknownAgent  = "unknownagent"
	KindNotLocal      = "notlocal"
	KindMCPDown       = "mcpdown"
	KindMCPTools      = "mcptools"
	KindOAuthExpired  = "oauthexpired"
	KindOAuthNone     = "oauthnone"
	KindNoAnnounce    = "noannounce"
	// KindTakesTwice: two switched-on skills take the same kind of message
	// (docs/spec/messages.md, decision 33).
	KindTakesTwice = "takestwice"
	// KindExcluded: the skill names a switched-on skill under excludes
	// (docs/spec/mealie-cooking.md, decision 15); it is not loaded.
	KindExcluded = "excluded"
	// A remote agent (docs/spec/remote-agents.md): its card cannot be
	// read, is refused, or says something Mira cannot use.
	KindRemoteDown      = "remotedown"
	KindRemoteRefused   = "remoterefused"
	KindRemoteNoWay     = "remotenoway"
	KindRemoteNoAddress = "remotenoaddress"
	KindRemoteScheme    = "remotescheme"
	KindRemoteOAuth     = "remoteoauth"
	KindRemoteToken     = "remotetoken"
	KindRemoteSkill     = "remoteskill"
	KindRemoteTransport = "remotetransport"
	KindRemoteElsewhere = "remoteelsewhere"
	// The skill source (docs/spec/skill-source.md, Errors): the problem's
	// skill is the source's host for what concerns the whole source.
	KindSourceDown  = "sourcedown"
	KindSourceKey   = "sourcekey"
	KindSourceNot   = "sourcenot"
	KindSourceURL   = "sourceurl"
	KindSourceSkill = "sourceskill"
	KindSourceTwice = "sourcetwice"
	// A companion as a skill source (docs/spec/companions.md, decision 25):
	// the problem's skill is the companion's title.
	KindCompanionDown = "companiondown"
	KindCompanionKey  = "companionkey"
	KindCompanionNot  = "companionnot"
	// Skill blueprints and skill automations (docs/spec/skill-files.md,
	// Errors): the skill runs, without them.
	KindBlueprintUnusable = "blueprintunusable"
	KindBlueprintList     = "blueprintlist"
	KindBlueprintSave     = "blueprintsave"
	KindBlueprintRefused  = "blueprintrefused"
	KindAutomationInput   = "automationinput"
	KindAutomationNeeds   = "automationneeds"
	KindAutomationRead    = "automationread"
	KindAutomationSave    = "automationsave"
	// Skill scripts (docs/spec/skill-files.md, step 5).
	KindBlueprintKind = "blueprintkind"
	KindScriptInput   = "scriptinput"
	KindScriptNeeds   = "scriptneeds"
	KindScriptRead    = "scriptread"
	KindScriptSave    = "scriptsave"
	KindScriptTool    = "scripttool"
	KindScriptTools   = "scripttools"
	// Programs for skills (docs/spec/skill-programs.md): the download.
	KindProgramDownload = "programdownload"
	KindProgramSum      = "programsum"
)

// Text is the problem in a language, without the skill's name.
func (p Problem) Text(l i18n.Lang) string {
	t := i18n.Pick(problemTexts, l)
	format, ok := t[p.kind]
	if !ok {
		return p.kind
	}
	return fmt.Sprintf(format, p.args...)
}

// Error is the English text, for logs and tests that read errors.
func (p *Problem) Error() string { return p.Skill + ": " + p.Text(i18n.EN) }

type problemTable map[string]string

var problemTexts = map[i18n.Lang]problemTable{
	i18n.DE: {
		"nofolder":            "Es gibt keinen Ordner „%[1]s“ mit einer Datei SKILL.md in %[2]s. Lege ihn dort an, oder nimm „%[1]s“ unter skills in der mira.yaml heraus (oder schreib dort enabled: false).",
		"unreadable":          "Die Datei SKILL.md lässt sich nicht lesen (%s).",
		"nofront":             "Die Datei SKILL.md muss oben mit einer Zeile --- beginnen; dahinter steht der Kopfbereich mit Name und Beschreibung.",
		"frontopen":           "Der Kopfbereich in SKILL.md ist nicht geschlossen: nach den Angaben fehlt eine Zeile mit ---.",
		"yaml":                "Der Kopfbereich von SKILL.md ist kein gültiges YAML (%s). Meist stimmt eine Einrückung oder ein Doppelpunkt nicht.",
		"name":                "Der Name im Kopfbereich („%s“) muss genauso heißen wie der Ordner und aus kleinen Wörtern mit Bindestrichen bestehen.",
		"nodesc":              "Im Kopfbereich fehlt die Beschreibung (description).",
		"nosettings":          "Die Einstellung „%s“ in der mira.yaml gibt es nicht: Dieser Skill hat keine Einstellungen.",
		"unknownsetting":      "Die Einstellung „%s“ in der mira.yaml gibt es bei diesem Skill nicht. Möglich sind: %s.",
		"required":            "Die Einstellung „%[1]s“ fehlt in der mira.yaml unter skills.%[3]s. Sie wird gebraucht: %[2]s",
		"cron":                "Zeitplan %d: Die Zeitangabe (cron) ist ungültig (%s).",
		"notask":              "Zeitplan %d hat keine Aufgabe (task).",
		"toperperson":         "Zeitplan %d hat to und per_person; ein Zeitplan geht entweder an eine Person (to) oder an jede (per_person).",
		"schedulessetting":    "Eine Einstellung darf nicht schedules heißen: Unter diesem Namen ändert die mira.yaml die Zeitpläne.",
		"scheduledup":         "Zwei Zeitpläne heißen „%s“; jeder braucht einen eigenen Namen (name).",
		"scheduleentry":       "Der Eintrag schedules in der mira.yaml ist so nicht lesbar: %v.",
		"schedulecron":        "Die Zeit für den Zeitplan „%s“ in der mira.yaml ist ungültig (%s).",
		"scheduleunknown":     "Einen Zeitplan „%s“ hat dieser Skill nicht; nimm ihn unter schedules in der mira.yaml heraus.",
		"jobsandschedules":    "Der Skill hat jobs und schedules; schedules ist die alte Form von jobs. Nimm eins von beiden.",
		"jobssetting":         "Die Einstellung „jobs“ heißt wie die geplanten Aufträge des Skills. Nenn sie anders.",
		"templatename":        "Die Auftragsvorlage „%s“: ihr Name darf nur kleine Buchstaben, Ziffern und Bindestriche haben.",
		"templatetask":        "Die Auftragsvorlage „%s“ hat keine Aufgabe (task).",
		"templateto":          "Die Auftragsvorlage „%s“ hat to und per_person; sie geht entweder an eine Person (to) oder an jede (per_person).",
		"templateowner":       "Die Auftragsvorlage „%s“ hat owner und per_person; per_person läuft schon für jede Person als ihr Eigentümer.",
		"templatewindow":      "Die Auftragsvorlage „%s“: window „%s“ ist keine Dauer wie 24h.",
		"templateuses":        "Die Auftragsvorlage „%s“: uses „%s“ ist kein Name eines Skills.",
		"templateparamkey":    "Die Auftragsvorlage „%s“: ein Wert darf nicht „%s“ heißen, so heißt schon ein Feld jedes Auftrags.",
		"jobname":             "Der geplante Auftrag „%s“: sein Name darf nur kleine Buchstaben, Ziffern und Bindestriche haben.",
		"jobcron":             "Der geplante Auftrag „%s“ hat eine ungültige Zeit (%s); er läuft nicht.",
		"jobparamunknown":     "Der geplante Auftrag „%s“ hat den Wert „%s“, den seine Vorlage nicht kennt; er läuft nicht.",
		"jobparammissing":     "Dem geplanten Auftrag „%s“ fehlt „%s“ (%s); er läuft nicht, bis er es hat.",
		"jobtemplate":         "Der geplante Auftrag „%s“ nennt die Vorlage „%s“, die der Skill nicht hat; er läuft nicht.",
		"jobsentry":           "Die geplanten Aufträge unter jobs in der mira.yaml lassen sich nicht lesen (%v).",
		"targetneeds":         "Das Gespräch (target) braucht mindestens ein Feld (fields) und einen Abschluss (finish).",
		"targetplan":          "Ein Ablauf mit Plan (target mit plan: true) hat keine Felder (fields) und keinen Abschluss (finish).",
		"targetaction":        "Die Aktion „%s“ braucht einen Dienstbereich vor dem Punkt, zum Beispiel esphome.show_alarm_set.",
		"targetfield":         "Feld %d des Gesprächs (target) braucht einen Namen aus kleinen Wörtern und eine Beschreibung.",
		"targetchosen":        "chosen: „%s“ muss ein Feld des Gesprächs (target) sein, und das Gespräch braucht ein Feld proposals mit den Vorschlägen.",
		"targetlabel":         "labels.%s braucht {n} für die Nummer des Vorschlags.",
		"targettimeout":       "Das Zeitlimit „%s“ ist keine Dauer wie 15m.",
		"targetbound":         "bound ist „%s“; möglich sind person und room (ohne Angabe: person).",
		"unknownfinish":       "Der Abschluss „%s“ ist Mira nicht bekannt. Bekannt sind: %s. Oder rufe stattdessen eine Home-Assistant-Aktion auf (finish: action).",
		"mailextract":         "Der Abschnitt mail braucht eine Anleitung (extract): wie Mira die Mails liest.",
		"inboxextract":        "Der Abschnitt inbox braucht eine Anleitung (extract): wie Mira die Dokumente liest.",
		"inboxfields":         "Der Skill übernimmt Funde aus der Post (takes): Sein Abschnitt inbox braucht eine Anleitung (extract) und die Felder, die Mira beim Lesen ausfüllt (fields).",
		"inboxfieldunknown":   "Das Feld %s im Abschnitt inbox gibt es im Gespräch (target) nicht.",
		"inboxfieldrequired":  "Das Feld %s muss beim Lesen ausgefüllt werden (reading_required), fehlt aber im Abschnitt inbox.",
		"agent":               "Der Agent „%s“ unter agents ist so nicht lesbar (%s).",
		"unknownagent":        "Das Gespräch (target) nennt den Agenten „%s“, den es nicht gibt. Beschreibe ihn unter agents, in der mira.yaml oder im Skill.",
		"privacyword":         "privacy ist „%s“; hier geht nur local.",
		"language":            "language ist „%s“; möglich sind de, en und it (ohne Angabe: de).",
		"translation":         "Die Übersetzung %s ist so nicht lesbar (%v).",
		"translationunknown":  "Die Übersetzung %s nennt %s; das hat der Skill nicht.",
		"country":             "countries nennt „%s“; ein Land ist ein Kürzel aus zwei Großbuchstaben (ISO 3166-1), z. B. DE.",
		"translationnotext":   "Die Übersetzung %s nennt %s; das ist kein Text und gehört nur in SKILL.md.",
		"randomnone":          "%s: Unter random steht keine Achse; schreib darunter Achsen mit ihren Werten, oder nimm random heraus.",
		"randomaxis":          "%s: Die Achse „%s“ unter random braucht eine Liste von Werten, oder Werte mit je einer Liste darunter (nicht tiefer).",
		"randomempty":         "%s: Die Achse „%s“ unter random hat keinen Wert, oder einer ihrer Werte hat keine Liste darunter.",
		"mcpurl":              "Der Abschnitt mcp braucht eine Adresse (url), meist aus einer Einstellung wie \"{{ url }}\".",
		"mcpcommand":          "Der Abschnitt mcp mit transport stdio braucht ein Programm (command).",
		"companionprogram":    "Ein Skill eines Begleit-Service startet kein Programm: sein Abschnitt mcp nennt einen Server über http beim Begleit-Service.",
		"mcptransport":        "transport „%s“ im Abschnitt mcp geht nicht; möglich sind http und stdio.",
		"mcpconfirm":          "Diese Werkzeuge stehen unter confirm, aber nicht unter tools: %s. Nimm sie unter tools auf oder aus confirm heraus.",
		"programfields":       "Der Abschnitt program braucht name, version, url und sha256.",
		"mcpsetup":            "Das Werkzeug %s steht unter setup und unter confirm. Auf der Seite fragt niemand nach einem Ja: nimm es aus confirm heraus.",
		"mcpsetupentry":       "Jeder Eintrag unter setup braucht tool und label.",
		"programname":         "name und version im Abschnitt program dürfen nur Buchstaben, Ziffern, Punkt, Binde- und Unterstrich enthalten: %q, %q.",
		"programarch":         "%s gibt es nicht für diese Architektur (%s): unter sha256 fehlt sie.",
		"programurl":          "Die Adresse des Programms muss mit https beginnen: %s",
		"programsumformat":    "sha256 für %s ist keine SHA-256-Summe (64 Hex-Zeichen).",
		"programdownload":     "Das Programm ließ sich nicht von %s laden: %v. Mira versucht es in 10 Minuten wieder.",
		"programsum":          "Das Programm von %s ist nicht das erwartete (SHA-256 erwartet %s, bekommen %s). Es wird weder gespeichert noch gestartet.",
		"skilldata":           "Der Ordner des Skills ließ sich nicht anlegen: %v",
		"reservedsetting":     "Die Einstellung %q heißt wie ein Platzhalter von Mira (data, arch). Nenn sie anders.",
		"mcpdown":             "Der MCP-Server des Skills ist nicht erreichbar (%s). Der Skill ist da, aber ohne seine Werkzeuge; Mira versucht es weiter.",
		"mcptools":            "Diese Werkzeuge nennt der Skill unter tools, der Server hat sie aber nicht: %s. Die übrigen gehen.",
		"oauthurl":            "Der Abschnitt oauth braucht authorize_url und token_url, beide als Adresse mit http:// oder https://.",
		"oauthauth":           "token_auth „%s“ im Abschnitt oauth geht nicht; möglich sind post und basic.",
		"oauthapi":            "Die Adresse „%s“ unter api muss mit http:// oder https:// beginnen.",
		"oauthmethod":         "Die Methode „%s“ für %s unter api geht nicht; möglich sind GET, POST, PUT, PATCH und DELETE.",
		"oauthmcp":            "Der Abschnitt mcp nimmt token: oauth, aber der Skill hat keinen Abschnitt oauth.",
		"starmissing":         "Der Skill hat einen Abschnitt api, aber keine tools.star mit seinen Werkzeugen.",
		"apitwice":            "Der Skill hat einen Abschnitt api unter mira und einen unter oauth: Ein Skill mit Anmeldung nennt ihn nur unter oauth.",
		"apitoken":            "Die Adresse „%s“ unter oauth nennt einen token: Ein Skill mit Anmeldung schickt den Token seiner Verbindung, keinen eigenen.",
		"starnofile":          "Der Skill nennt unter tools Werkzeuge, hat aber keine tools.star.",
		"starload":            "tools.star lässt sich nicht laden: %s",
		"starname":            "„%s“ unter tools ist kein Werkzeug der tools.star (da sind: %s).",
		"starclash":           "Das Werkzeug „%s“ der tools.star heißt wie ein Skript des Skills.",
		"oauthnone":           "Der Skill ist noch nicht mit %s verbunden. Verbinde ihn in Mira auf der Seite Verbindungen.",
		"oauthexpired":        "Die Verbindung mit %s ist abgelaufen oder wurde widerrufen. Verbinde den Skill in Mira auf der Seite Verbindungen neu.",
		"noannounce":          "In SKILL.md fehlt unter metadata → mira der Eintrag „%s“. Er sagt, wie Mira die Nachrichten dieses Skills ansagt; bis er da ist, sagt sie sie nicht an.",
		"excluded":            "Dieser Skill ist aus, weil %[1]s an ist: Die beiden können nicht gleichzeitig an sein. Schalte einen der beiden aus.",
		"excludesname":        "excludes nennt „%s“: Das muss der Name eines anderen Skills sein (kleine Wörter mit Bindestrichen).",
		"takestwice":          "Dieser Skill und der Skill %[2]s nehmen beide die Nachrichten der Art %[1]s auf. Schalte einen der beiden aus; bis dahin nimmt keiner sie auf.",
		"notlocal":            "Der Skill muss lokal laufen (privacy: local), aber sein Agent %s läuft auf dem Modell „%s“ (%s). Gib dem Agenten in der mira.yaml unter agents ein lokales Modell.",
		"agentname":           "Der Agent „%s“ hat einen Namen (name); den gibt es nur für einen Agenten, der anderswo läuft (remote).",
		"remotefields":        "Der Agent „%s“ läuft anderswo (remote); %s geht dann nicht: Modell, Werkzeuge und Anleitung hat er selbst. Lass das Feld weg.",
		"remoteprivacy":       "Der Skill muss lokal laufen (privacy: local), aber sein Agent „%s“ läuft anderswo (remote); Mira kann nicht wissen, wo er die Daten verarbeitet.",
		"remoteurl":           "Der Agent „%s“ unter remote braucht eine Adresse (url) mit http:// oder https://, meist aus einer Einstellung wie \"{{ url }}\"; da steht „%s“.",
		"remotedown":          "%s ist nicht erreichbar (%s). Der Skill ist da, aber ohne diesen Agenten; Mira versucht es weiter.",
		"remoterefused":       "%s gibt seine Beschreibung nicht heraus (%s). Prüfe die Adresse in den Einstellungen des Skills; Mira versucht es erst nach einem Neustart wieder.",
		"remotenoway":         "%s kann Ergebnisse weder schicken (Push) noch streamen; so bekommt Mira kein Ergebnis. Der Skill ist da, aber ohne diesen Agenten.",
		"remotenoaddress":     "%s meldet Ergebnisse nur von sich aus, und dafür fehlt Miras Adresse für entfernte Agenten. Trag sie auf Miras Seite unter „Verbindungen“ ein (zum Beispiel http://192.168.1.10:8787) und starte Mira neu. Der Skill ist da, aber ohne diesen Agenten.",
		"remotescheme":        "%s verlangt eine Anmeldung, die Mira nicht kann (%s). Mira kann einen Token (Bearer), einen API-Schlüssel und OAuth2. Der Skill ist da, aber ohne diesen Agenten.",
		"remoteoauth":         "%s verlangt eine Anmeldung mit OAuth2 (%s), aber der Skill hat keinen Abschnitt oauth für die Verbindung. Der Skill ist da, aber ohne diesen Agenten.",
		"remotetoken":         "%s verlangt einen Token (%s), aber die Einstellung des Skills dafür ist leer. Der Skill ist da, aber ohne diesen Agenten.",
		"remoteskill":         "%s hat keinen Skill „%s“ (a2a_skill). Seine Skills: %s. Der Skill ist da, aber ohne diesen Agenten.",
		"remotetransport":     "%s nennt keine Schnittstelle, die Mira spricht (%s); Mira spricht A2A 1.0 über JSON-RPC und HTTP+JSON. Der Skill ist da, aber ohne diesen Agenten.",
		"remoteelsewhere":     "%s nimmt Anfragen unter %s an, nicht unter seiner Adresse %s; Mira schickt den Token nur an die Adresse des Skills. Trag in den Einstellungen des Skills die Adresse ein, unter der er Anfragen annimmt.",
		"automationid":        "Automation %d unter automations braucht eine id aus kleinen Wörtern mit - oder _; da steht „%s“.",
		"automationtwice":     "Zwei Automationen unter automations heißen „%s“; jede braucht eine eigene id.",
		"automationblueprint": "Die Automation „%s“ nennt den Blueprint „%s“, den der Skill nicht hat; er gehört als Datei mit der Endung .yaml in den Ordner %s des Skills.",
		"sourcedown":          "Die Skills aus dem Abo konnten nicht geladen werden (%[1]s: %[2]s); Mira versucht es beim nächsten Start wieder.",
		"sourcekey":           "Dein Abo ist abgelaufen oder der Schlüssel stimmt nicht (%[1]s antwortet %[2]v). Trag auf Miras Seite unter „Verbindungen“ den gültigen Schlüssel ein.",
		"sourcenot":           "Unter %[1]s ist keine Skill-Quelle (%[2]v). Prüfe die Adresse auf Miras Seite unter „Verbindungen“.",
		"sourceurl":           "Die Adresse der Skill-Quelle „%s“ muss mit http:// oder https:// beginnen.",
		"sourceskill":         "Die Skill-Quelle %[1]s liefert den Skill „%[2]s“ so, dass Mira ihn nicht nimmt: %[3]s.",
		"sourcetwice":         "Den Skill „%[1]s“ gibt es im Ordner %[2]s und im Abo (%[3]s). Mira nimmt den aus dem Ordner; benenne einen der beiden um, um den aus dem Abo zu nutzen.",
		"companiondown":       "Die Skills von %[1]s konnten nicht geladen werden (%[2]s: %[3]s); Mira versucht es beim nächsten Start wieder.",
		"companionkey":        "%[1]s lehnt Miras Token ab (%[2]s antwortet %[3]v); es meldet sich bei seinem nächsten Start neu an.",
		"companionnot":        "%[1]s liefert unter %[2]s keine Skills, die Mira lesen kann (%[3]v).",
		"blueprintunusable":   "Der Blueprint %s des Skills lässt sich nicht verwenden (%s). Der Skill läuft, aber ohne ihn und ohne die Automationen daraus.",
		"blueprintlist":       "Home Assistant konnte nicht nach seinen Blueprints gefragt werden (%s). Die Blueprints und Automationen des Skills kommen beim nächsten Start.",
		"blueprintsave":       "Der Blueprint %s konnte nicht in Home Assistant gespeichert werden (%s). Der Skill läuft; Mira versucht es beim nächsten Start wieder.",
		"blueprintrefused":    "Die neue Version des Blueprints %s passt nicht zu den Automationen, die ihn nutzen: %s. Home Assistant behält die alte Version, und ihre Automationen laufen weiter. Wer den Skill schreibt: Eine geänderte Schnittstelle braucht eine neue Blueprint-Datei.",
		"automationinput":     "Die Automation „%s“ füllt die Eingabe „%s“, die der Blueprint %s nicht hat. Sie wird nicht angelegt.",
		"automationneeds":     "Die Automation „%s“ braucht die Eingabe „%s“ des Blueprints %s, hat aber keinen Wert dafür; trag die Einstellung des Skills ein. Bis dahin wird sie nicht angelegt.",
		"automationread":      "Die Automation „%s“ ließ sich in Home Assistant nicht lesen (%s); Mira versucht es beim nächsten Start wieder.",
		"automationsave":      "Die Automation „%s“ konnte nicht in Home Assistant gespeichert werden (%s); Mira versucht es beim nächsten Start wieder.",
		"scriptid":            "Skript %d unter scripts braucht eine id aus kleinen Wörtern mit - oder _; da steht „%s“.",
		"scripttwice":         "Zwei Skripte unter scripts heißen „%s“; jedes braucht eine eigene id.",
		"scriptblueprint":     "Das Skript „%s“ nennt den Blueprint „%s“, den der Skill nicht hat; er gehört als Datei mit der Endung .yaml in den Ordner %s des Skills.",
		"blueprintkind":       "„%s“ unter %s nennt den Blueprint %s, der für %s ist. Eine Automation braucht einen Automations-Blueprint, ein Skript einen Skript-Blueprint. Es wird nicht angelegt.",
		"scriptinput":         "Das Skript „%s“ füllt die Eingabe „%s“, die der Blueprint %s nicht hat. Es wird nicht angelegt.",
		"scriptneeds":         "Das Skript „%s“ braucht die Eingabe „%s“ des Blueprints %s, hat aber keinen Wert dafür; trag die Einstellung des Skills ein. Bis dahin wird es nicht angelegt.",
		"scriptread":          "Das Skript „%s“ ließ sich in Home Assistant nicht lesen (%s); Mira versucht es beim nächsten Start wieder.",
		"scriptsave":          "Das Skript „%s“ konnte nicht in Home Assistant gespeichert oder geladen werden (%s); Mira versucht es beim nächsten Start wieder.",
		"scriptdesc":          "Das Skript „%s“ unter scripts braucht eine description: ein, zwei Sätze, was es tut und welche Felder es hat. Sie ist die Beschreibung seines Werkzeugs.",
		"scripttool":          "Das Skript „%s“ ist in Home Assistant nicht als Aktion %s da (nicht angelegt, umbenannt oder nicht geladen); der Skill hat dieses Werkzeug deshalb nicht.",
		"scripttools":         "Home Assistant konnte nicht nach seinen Aktionen gefragt werden (%s); die Skripte des Skills sind bis zum nächsten Start keine Werkzeuge.",
	},
	i18n.EN: {
		"nofolder":            "There is no folder \"%[1]s\" with a SKILL.md file in %[2]s. Create it there, or take \"%[1]s\" out from under skills in mira.yaml (or write enabled: false there).",
		"unreadable":          "The SKILL.md file cannot be read (%s).",
		"nofront":             "SKILL.md must begin with a line of ---; the header with name and description follows.",
		"frontopen":           "The header in SKILL.md is not closed: a line with --- is missing after it.",
		"yaml":                "The header of SKILL.md is not valid YAML (%s). Usually an indent or a colon is wrong.",
		"name":                "The name in the header (\"%s\") must match the folder's name and be lower-case words with hyphens.",
		"nodesc":              "The header has no description.",
		"nosettings":          "The setting \"%s\" in mira.yaml does not exist: this skill has no settings.",
		"unknownsetting":      "The setting \"%s\" in mira.yaml does not exist for this skill. Possible: %s.",
		"required":            "The setting \"%[1]s\" is missing in mira.yaml under skills.%[3]s. It is needed: %[2]s",
		"cron":                "Schedule %d: the time (cron) is invalid (%s).",
		"notask":              "Schedule %d has no task.",
		"toperperson":         "Schedule %d has to and per_person; a schedule goes either to one person (to) or to each (per_person).",
		"schedulessetting":    "A setting must not be called schedules: under that name mira.yaml changes the schedules.",
		"scheduledup":         "Two schedules are named \"%s\"; each needs a name of its own.",
		"scheduleentry":       "The entry schedules in mira.yaml cannot be read: %v.",
		"schedulecron":        "The time for the schedule \"%s\" in mira.yaml is invalid (%s).",
		"scheduleunknown":     "This skill has no schedule \"%s\"; take it out from under schedules in mira.yaml.",
		"jobsandschedules":    "The skill has jobs and schedules; schedules is the old form of jobs. Keep one of them.",
		"jobssetting":         "The setting \"jobs\" has the name of the skill's scheduled jobs. Name it differently.",
		"templatename":        "The job template \"%s\": its name may have only small letters, digits and hyphens.",
		"templatetask":        "The job template \"%s\" has no task.",
		"templateto":          "The job template \"%s\" has to and per_person; it goes either to one person (to) or to each (per_person).",
		"templateowner":       "The job template \"%s\" has owner and per_person; per_person runs for each person as its owner already.",
		"templatewindow":      "The job template \"%s\": window \"%s\" is no duration such as 24h.",
		"templateuses":        "The job template \"%s\": uses \"%s\" is no skill's name.",
		"templateparamkey":    "The job template \"%s\": a value may not be named \"%s\", every job has a field of that name.",
		"jobname":             "The scheduled job \"%s\": its name may have only small letters, digits and hyphens.",
		"jobcron":             "The scheduled job \"%s\" has an invalid time (%s); it does not run.",
		"jobparamunknown":     "The scheduled job \"%s\" has the value \"%s\", which its template does not know; it does not run.",
		"jobparammissing":     "The scheduled job \"%s\" lacks \"%s\" (%s); it does not run until it has it.",
		"jobtemplate":         "The scheduled job \"%s\" names the template \"%s\", which the skill does not have; it does not run.",
		"jobsentry":           "The scheduled jobs under jobs in mira.yaml cannot be read (%v).",
		"targetneeds":         "The conversation (target) needs at least one field (fields) and a finish.",
		"targetplan":          "A run with a plan (target with plan: true) has no fields and no finish.",
		"targetaction":        "The action \"%s\" needs a domain before the dot, such as esphome.show_alarm_set.",
		"targetfield":         "Field %d of the conversation (target) needs a name in lower-case words and a description.",
		"targetchosen":        "chosen: \"%s\" must be a field of the target, and the target needs a field proposals with the proposals.",
		"targetlabel":         "labels.%s needs {n} for the proposal's number.",
		"targettimeout":       "The timeout \"%s\" is not a duration like 15m.",
		"targetbound":         "bound is \"%s\"; possible are person and room (none: person).",
		"unknownfinish":       "Mira does not know the finish \"%s\". Known: %s. Or call a Home Assistant action instead (finish: action).",
		"mailextract":         "The mail section needs instructions (extract): how Mira reads the mails.",
		"inboxextract":        "The inbox section needs instructions (extract): how Mira reads the documents.",
		"inboxfields":         "The skill takes findings from the mail (takes): its inbox section needs instructions (extract) and the fields Mira fills when reading (fields).",
		"inboxfieldunknown":   "The field %s of the inbox section is not a field of the conversation (target).",
		"inboxfieldrequired":  "The field %s must be filled when reading (reading_required) but is missing from the inbox section.",
		"agent":               "The agent \"%s\" under agents cannot be read like this (%s).",
		"unknownagent":        "The conversation (target) names the agent \"%s\", which does not exist. Describe it under agents, in mira.yaml or in the skill.",
		"privacyword":         "privacy is \"%s\"; only local goes here.",
		"language":            "language is \"%s\"; possible are de, en and it (none: de).",
		"translation":         "The translation %s cannot be read like this (%v).",
		"translationunknown":  "The translation %s names %s, which the skill does not have.",
		"country":             "countries names \"%s\"; a country is a code of two capital letters (ISO 3166-1), e.g. DE.",
		"translationnotext":   "The translation %s names %s, which is no text and belongs in SKILL.md only.",
		"randomnone":          "%s: there is no axis under random; write axes with their values under it, or take random out.",
		"randomaxis":          "%s: the axis \"%s\" under random needs a list of values, or values with a list under each (no deeper).",
		"randomempty":         "%s: the axis \"%s\" under random has no value, or one of its values has no list under it.",
		"mcpurl":              "The mcp section needs an address (url), usually from a setting like \"{{ url }}\".",
		"mcpcommand":          "The mcp section with transport stdio needs a program (command).",
		"companionprogram":    "A companion service's skill starts no program: its mcp section names a server over http at the companion.",
		"mcptransport":        "transport \"%s\" in the mcp section does not work; possible are http and stdio.",
		"mcpconfirm":          "These tools are under confirm but not under tools: %s. Add them to tools or take them out of confirm.",
		"programfields":       "The section program needs name, version, url and sha256.",
		"mcpsetup":            "The tool %s is under setup and under confirm. Nobody asks for a yes on the page: take it out of confirm.",
		"mcpsetupentry":       "Every entry under setup needs tool and label.",
		"programname":         "name and version in the section program may hold only letters, digits, dot, hyphen and underscore: %q, %q.",
		"programarch":         "%s is not available for this architecture (%s): sha256 lacks it.",
		"programurl":          "The program's address must start with https: %s",
		"programsumformat":    "sha256 for %s is no SHA-256 sum (64 hex characters).",
		"programdownload":     "The program could not be downloaded from %s: %v. Mira tries again in 10 minutes.",
		"programsum":          "The program from %s is not the expected one (SHA-256 expected %s, got %s). It is neither kept nor started.",
		"skilldata":           "The skill's folder could not be created: %v",
		"reservedsetting":     "The setting %q has the name of a placeholder of Mira's (data, arch). Name it differently.",
		"mcpdown":             "The skill's MCP server cannot be reached (%s). The skill is there, but without its tools; Mira keeps trying.",
		"mcptools":            "The skill names these tools under tools, but the server does not have them: %s. The others work.",
		"oauthurl":            "The oauth section needs authorize_url and token_url, both as addresses with http:// or https://.",
		"oauthauth":           "token_auth \"%s\" in the oauth section does not work; possible are post and basic.",
		"oauthapi":            "The address \"%s\" under api must begin with http:// or https://.",
		"oauthmethod":         "The method \"%s\" for %s under api does not work; possible are GET, POST, PUT, PATCH and DELETE.",
		"oauthmcp":            "The mcp section takes token: oauth, but the skill has no oauth section.",
		"starmissing":         "The skill has an api section but no tools.star with its tools.",
		"apitwice":            "The skill has an api section under mira and one under oauth: a skill with a login names it only under oauth.",
		"apitoken":            "The address \"%s\" under oauth names a token: a skill with a login sends its connection's token, not one of its own.",
		"starnofile":          "The skill names tools under tools but has no tools.star.",
		"starload":            "tools.star does not load: %s",
		"starname":            "\"%s\" under tools is no tool of tools.star (it has: %s).",
		"starclash":           "The tool \"%s\" of tools.star has the name of a script of the skill.",
		"oauthnone":           "The skill is not connected with %s yet. Connect it in Mira on the Connections page.",
		"oauthexpired":        "The connection with %s has expired or was revoked. Connect the skill again in Mira on the Connections page.",
		"noannounce":          "SKILL.md has no entry \"%s\" under metadata → mira. It says how Mira announces this skill's messages; until it is there, she does not announce them.",
		"excluded":            "This skill is off because %[1]s is on: the two cannot be on at the same time. Switch one of them off.",
		"excludesname":        "excludes names \"%s\": it must be the name of another skill (small words with hyphens).",
		"takestwice":          "This skill and the skill %[2]s both take the messages of the kind %[1]s. Switch one of them off; until then neither takes them.",
		"notlocal":            "The skill must run locally (privacy: local), but its agent %s runs on the model \"%s\" (%s). Give the agent a local model in mira.yaml under agents.",
		"agentname":           "The agent \"%s\" has a name; that is only for an agent that runs elsewhere (remote).",
		"remotefields":        "The agent \"%s\" runs elsewhere (remote); %s does not go with it: it has its own model, tools and instructions. Leave the field out.",
		"remoteprivacy":       "The skill must run locally (privacy: local), but its agent \"%s\" runs elsewhere (remote); Mira cannot know where it handles the data.",
		"remoteurl":           "The agent \"%s\" under remote needs an address (url) with http:// or https://, usually from a setting like \"{{ url }}\"; it says \"%s\".",
		"remotedown":          "%s cannot be reached (%s). The skill is there, but without this agent; Mira keeps trying.",
		"remoterefused":       "%s does not give out its description (%s). Check the address in the skill's settings; Mira tries again only after a restart.",
		"remotenoway":         "%s can neither send results (push) nor stream them, so Mira gets no result. The skill is there, but without this agent.",
		"remotenoaddress":     "%s reports results only on its own, and for that Mira's address for remote agents is missing. Enter it on Mira's page under \"Connections\" (for example http://192.168.1.10:8787) and restart Mira. The skill is there, but without this agent.",
		"remotescheme":        "%s asks for a login Mira cannot do (%s). Mira can do a token (bearer), an API key and OAuth2. The skill is there, but without this agent.",
		"remoteoauth":         "%s asks for a login with OAuth2 (%s), but the skill has no oauth section for the connection. The skill is there, but without this agent.",
		"remotetoken":         "%s asks for a token (%s), but the skill's setting for it is empty. The skill is there, but without this agent.",
		"remoteskill":         "%s has no skill \"%s\" (a2a_skill). Its skills: %s. The skill is there, but without this agent.",
		"remotetransport":     "%s names no interface Mira speaks (%s); Mira speaks A2A 1.0 over JSON-RPC and HTTP+JSON. The skill is there, but without this agent.",
		"remoteelsewhere":     "%s takes requests at %s, not under its address %s; Mira sends the token only to the skill's address. Enter the address where it takes requests in the skill's settings.",
		"automationid":        "Automation %d under automations needs an id of small words with - or _; it says \"%s\".",
		"automationtwice":     "Two automations under automations are called \"%s\"; each needs an id of its own.",
		"automationblueprint": "The automation \"%s\" names the blueprint \"%s\", which the skill does not have; it belongs as a file ending in .yaml in the skill's folder %s.",
		"sourcedown":          "The skills of the subscription could not be loaded (%[1]s: %[2]s); Mira tries again at the next start.",
		"sourcekey":           "Your subscription has ended or the key is wrong (%[1]s answers %[2]v). Enter the valid key on Mira's page under \"Connections\".",
		"sourcenot":           "There is no skill source at %[1]s (%[2]v). Check the address on Mira's page under \"Connections\".",
		"sourceurl":           "The skill source's address \"%s\" must begin with http:// or https://.",
		"sourceskill":         "The skill source %[1]s delivers the skill \"%[2]s\" in a way Mira does not take: %[3]s.",
		"sourcetwice":         "The skill \"%[1]s\" is in the folder %[2]s and in the subscription (%[3]s). Mira takes the folder's; rename one of them to use the subscription's.",
		"companiondown":       "The skills of %[1]s could not be loaded (%[2]s: %[3]s); Mira tries again at the next start.",
		"companionkey":        "%[1]s refuses Mira's token (%[2]s answers %[3]v); it registers anew at its next start.",
		"companionnot":        "%[1]s delivers no skills Mira can read at %[2]s (%[3]v).",
		"blueprintunusable":   "The skill's blueprint %s cannot be used (%s). The skill runs, but without it and the automations made from it.",
		"blueprintlist":       "Home Assistant could not be asked for its blueprints (%s). The skill's blueprints and automations come at the next start.",
		"blueprintsave":       "The blueprint %s could not be saved in Home Assistant (%s). The skill runs; Mira tries again at the next start.",
		"blueprintrefused":    "The new version of the blueprint %s does not fit the automations using it: %s. Home Assistant keeps the old version, and its automations keep running. For the skill's author: a changed interface needs a new blueprint file.",
		"automationinput":     "The automation \"%s\" fills the input \"%s\", which the blueprint %s does not have. It is not made.",
		"automationneeds":     "The automation \"%s\" needs the input \"%s\" of the blueprint %s but has no value for it; enter the skill's setting. Until then it is not made.",
		"automationread":      "The automation \"%s\" could not be read in Home Assistant (%s); Mira tries again at the next start.",
		"automationsave":      "The automation \"%s\" could not be saved in Home Assistant (%s); Mira tries again at the next start.",
		"scriptid":            "Script %d under scripts needs an id of small words with - or _; it says \"%s\".",
		"scripttwice":         "Two scripts under scripts are called \"%s\"; each needs an id of its own.",
		"scriptblueprint":     "The script \"%s\" names the blueprint \"%s\", which the skill does not have; it belongs as a file ending in .yaml in the skill's folder %s.",
		"blueprintkind":       "\"%s\" under %s names the blueprint %s, which is for %s. An automation needs an automation blueprint, a script a script blueprint. It is not made.",
		"scriptinput":         "The script \"%s\" fills the input \"%s\", which the blueprint %s does not have. It is not made.",
		"scriptneeds":         "The script \"%s\" needs the input \"%s\" of the blueprint %s but has no value for it; enter the skill's setting. Until then it is not made.",
		"scriptread":          "The script \"%s\" could not be read in Home Assistant (%s); Mira tries again at the next start.",
		"scriptsave":          "The script \"%s\" could not be saved or loaded in Home Assistant (%s); Mira tries again at the next start.",
		"scriptdesc":          "The script \"%s\" under scripts needs a description: a sentence or two on what it does and its fields. It is its tool's description.",
		"scripttool":          "The script \"%s\" is not in Home Assistant as the action %s (not made, renamed or not loaded); so the skill does not have this tool.",
		"scripttools":         "Home Assistant could not be asked for its actions (%s); the skill's scripts are no tools until the next start.",
	},
	i18n.IT: {
		"nofolder":            "Non c'è una cartella \"%[1]s\" con un file SKILL.md in %[2]s. Creala lì, oppure togli \"%[1]s\" da skills nel mira.yaml (o scrivi lì enabled: false).",
		"unreadable":          "Il file SKILL.md non si può leggere (%s).",
		"nofront":             "Il file SKILL.md deve iniziare con una riga ---; dopo viene l'intestazione con nome e descrizione.",
		"frontopen":           "L'intestazione in SKILL.md non è chiusa: dopo i dati manca una riga con ---.",
		"yaml":                "L'intestazione di SKILL.md non è YAML valido (%s). Di solito è sbagliato un rientro o un due punti.",
		"name":                "Il nome nell'intestazione (\"%s\") deve essere uguale a quello della cartella ed essere fatto di parole minuscole con trattini.",
		"nodesc":              "Nell'intestazione manca la descrizione (description).",
		"nosettings":          "L'impostazione \"%s\" nel mira.yaml non esiste: questa skill non ha impostazioni.",
		"unknownsetting":      "L'impostazione \"%s\" nel mira.yaml non esiste per questa skill. Possibili: %s.",
		"required":            "Nel mira.yaml manca l'impostazione \"%[1]s\" sotto skills.%[3]s. Serve: %[2]s",
		"cron":                "Pianificazione %d: l'orario (cron) non è valido (%s).",
		"notask":              "La pianificazione %d non ha un compito (task).",
		"toperperson":         "La pianificazione %d ha to e per_person; una pianificazione va o a una persona (to) o a ciascuna (per_person).",
		"schedulessetting":    "Un'impostazione non può chiamarsi schedules: con questo nome il mira.yaml cambia le pianificazioni.",
		"scheduledup":         "Due pianificazioni si chiamano \"%s\"; ognuna ha bisogno di un nome proprio (name).",
		"scheduleentry":       "La voce schedules nel mira.yaml non si può leggere così: %v.",
		"schedulecron":        "L'orario della pianificazione \"%s\" nel mira.yaml non è valido (%s).",
		"scheduleunknown":     "Questa skill non ha una pianificazione \"%s\"; toglila da schedules nel mira.yaml.",
		"jobsandschedules":    "La skill ha jobs e schedules; schedules è la vecchia forma di jobs. Tienine uno solo.",
		"jobssetting":         "L'impostazione \"jobs\" ha il nome dei compiti pianificati della skill. Chiamala in un altro modo.",
		"templatename":        "Il modello di compito \"%s\": il suo nome può avere solo lettere minuscole, cifre e trattini.",
		"templatetask":        "Il modello di compito \"%s\" non ha un compito (task).",
		"templateto":          "Il modello di compito \"%s\" ha to e per_person; va o a una persona (to) o a ciascuna (per_person).",
		"templateowner":       "Il modello di compito \"%s\" ha owner e per_person; per_person gira già per ogni persona come suo proprietario.",
		"templatewindow":      "Il modello di compito \"%s\": window \"%s\" non è una durata come 24h.",
		"templateuses":        "Il modello di compito \"%s\": uses \"%s\" non è il nome di una skill.",
		"templateparamkey":    "Il modello di compito \"%s\": un valore non può chiamarsi \"%s\", ogni compito ha già un campo con questo nome.",
		"jobname":             "Il compito pianificato \"%s\": il suo nome può avere solo lettere minuscole, cifre e trattini.",
		"jobcron":             "Il compito pianificato \"%s\" ha un orario non valido (%s); non viene eseguito.",
		"jobparamunknown":     "Il compito pianificato \"%s\" ha il valore \"%s\", che il suo modello non conosce; non viene eseguito.",
		"jobparammissing":     "Al compito pianificato \"%s\" manca \"%s\" (%s); non viene eseguito finché non ce l'ha.",
		"jobtemplate":         "Il compito pianificato \"%s\" nomina il modello \"%s\", che la skill non ha; non viene eseguito.",
		"jobsentry":           "I compiti pianificati sotto jobs nel mira.yaml non si possono leggere (%v).",
		"targetneeds":         "La conversazione (target) ha bisogno di almeno un campo (fields) e di una conclusione (finish).",
		"targetplan":          "Un flusso con un piano (target con plan: true) non ha campi (fields) né conclusione (finish).",
		"targetaction":        "L'azione \"%s\" ha bisogno di un dominio prima del punto, per esempio esphome.show_alarm_set.",
		"targetfield":         "Il campo %d della conversazione (target) ha bisogno di un nome in parole minuscole e di una descrizione.",
		"targetchosen":        "chosen: \"%s\" deve essere un campo della conversazione (target), e la conversazione ha bisogno di un campo proposals con le proposte.",
		"targetlabel":         "labels.%s ha bisogno di {n} per il numero della proposta.",
		"targettimeout":       "Il limite di tempo \"%s\" non è una durata come 15m.",
		"targetbound":         "bound è \"%s\"; possibili sono person e room (se manca: person).",
		"unknownfinish":       "Mira non conosce la conclusione \"%s\". Conosciute: %s. Oppure chiama invece un'azione di Home Assistant (finish: action).",
		"mailextract":         "La sezione mail ha bisogno di istruzioni (extract): come Mira legge le mail.",
		"inboxextract":        "La sezione inbox ha bisogno di istruzioni (extract): come Mira legge i documenti.",
		"inboxfields":         "La skill prende ciò che trova nella posta (takes): la sua sezione inbox ha bisogno di istruzioni (extract) e dei campi che Mira compila leggendo (fields).",
		"inboxfieldunknown":   "Il campo %s della sezione inbox non esiste nella conversazione (target).",
		"inboxfieldrequired":  "Il campo %s deve essere compilato leggendo (reading_required), ma manca nella sezione inbox.",
		"agent":               "L'agente \"%s\" sotto agents non si può leggere così (%s).",
		"unknownagent":        "La conversazione (target) nomina l'agente \"%s\", che non esiste. Descrivilo sotto agents, nel mira.yaml o nella skill.",
		"privacyword":         "privacy è \"%s\"; qui va solo local.",
		"language":            "language è \"%s\"; possibili sono de, en e it (se manca: de).",
		"translation":         "La traduzione %s non si può leggere così (%v).",
		"translationunknown":  "La traduzione %s nomina %s, che la skill non ha.",
		"country":             "countries nomina \"%s\"; un paese è un codice di due lettere maiuscole (ISO 3166-1), ad es. IT.",
		"translationnotext":   "La traduzione %s nomina %s, che non è un testo e va solo in SKILL.md.",
		"randomnone":          "%s: sotto random non c'è nessun asse; scrivici sotto degli assi con i loro valori, oppure togli random.",
		"randomaxis":          "%s: l'asse \"%s\" sotto random ha bisogno di una lista di valori, oppure di valori con una lista ciascuno (non più in profondità).",
		"randomempty":         "%s: l'asse \"%s\" sotto random non ha valori, oppure uno dei suoi valori non ha una lista sotto.",
		"mcpurl":              "La sezione mcp ha bisogno di un indirizzo (url), di solito da un'impostazione come \"{{ url }}\".",
		"mcpcommand":          "La sezione mcp con transport stdio ha bisogno di un programma (command).",
		"companionprogram":    "La skill di un servizio companion non avvia programmi: la sua sezione mcp nomina un server via http presso il servizio companion.",
		"mcptransport":        "transport \"%s\" nella sezione mcp non funziona; possibili sono http e stdio.",
		"mcpconfirm":          "Questi strumenti sono sotto confirm ma non sotto tools: %s. Aggiungili a tools o toglili da confirm.",
		"programfields":       "La sezione program ha bisogno di name, version, url e sha256.",
		"mcpsetup":            "Lo strumento %s è sotto setup e sotto confirm. Sulla pagina nessuno chiede un sì: toglilo da confirm.",
		"mcpsetupentry":       "Ogni voce sotto setup ha bisogno di tool e label.",
		"programname":         "name e version nella sezione program possono contenere solo lettere, cifre, punto, trattino e trattino basso: %q, %q.",
		"programarch":         "%s non è disponibile per questa architettura (%s): manca sotto sha256.",
		"programurl":          "L'indirizzo del programma deve iniziare con https: %s",
		"programsumformat":    "sha256 per %s non è una somma SHA-256 (64 caratteri esadecimali).",
		"programdownload":     "Non è stato possibile scaricare il programma da %s: %v. Mira riprova fra 10 minuti.",
		"programsum":          "Il programma da %s non è quello atteso (SHA-256 atteso %s, ricevuto %s). Non viene né tenuto né avviato.",
		"skilldata":           "Non è stato possibile creare la cartella della skill: %v",
		"reservedsetting":     "L'impostazione %q ha il nome di un segnaposto di Mira (data, arch). Chiamala in un altro modo.",
		"mcpdown":             "Il server MCP della skill non è raggiungibile (%s). La skill c'è, ma senza i suoi strumenti; Mira continua a provare.",
		"mcptools":            "La skill nomina questi strumenti sotto tools, ma il server non li ha: %s. Gli altri funzionano.",
		"oauthurl":            "La sezione oauth ha bisogno di authorize_url e token_url, entrambi come indirizzi con http:// o https://.",
		"oauthauth":           "token_auth \"%s\" nella sezione oauth non funziona; possibili sono post e basic.",
		"oauthapi":            "L'indirizzo \"%s\" sotto api deve iniziare con http:// o https://.",
		"oauthmethod":         "Il metodo \"%s\" per %s sotto api non funziona; possibili sono GET, POST, PUT, PATCH e DELETE.",
		"oauthmcp":            "La sezione mcp usa token: oauth, ma la skill non ha una sezione oauth.",
		"starmissing":         "La skill ha una sezione api ma nessun tools.star con i suoi strumenti.",
		"apitwice":            "La skill ha una sezione api sotto mira e una sotto oauth: una skill con un accesso la nomina solo sotto oauth.",
		"apitoken":            "L'indirizzo \"%s\" sotto oauth nomina un token: una skill con un accesso invia il token della sua connessione, non uno proprio.",
		"starnofile":          "La skill nomina strumenti sotto tools ma non ha un tools.star.",
		"starload":            "tools.star non si carica: %s",
		"starname":            "\"%s\" sotto tools non è uno strumento di tools.star (ha: %s).",
		"starclash":           "Lo strumento \"%s\" di tools.star ha il nome di uno script della skill.",
		"oauthnone":           "La skill non è ancora collegata con %s. Collegala in Mira nella pagina Connessioni.",
		"oauthexpired":        "Il collegamento con %s è scaduto o è stato revocato. Collega di nuovo la skill in Mira nella pagina Connessioni.",
		"noannounce":          "SKILL.md non ha la voce \"%s\" sotto metadata → mira. Dice come Mira annuncia i messaggi di questa skill; finché manca, Mira non li annuncia.",
		"excluded":            "Questa skill è spenta perché %[1]s è attiva: le due non possono essere attive insieme. Spegnine una.",
		"excludesname":        "excludes nomina «%s»: deve essere il nome di un'altra skill (parole minuscole con trattini).",
		"takestwice":          "Questa skill e la skill %[2]s prendono entrambe i messaggi del tipo %[1]s. Disattivane una; fino ad allora nessuna delle due li prende.",
		"notlocal":            "La skill deve girare in locale (privacy: local), ma il suo agente %s usa il modello \"%s\" (%s). Dai all'agente un modello locale nel mira.yaml sotto agents.",
		"agentname":           "L'agente \"%s\" ha un nome; serve solo a un agente che gira altrove (remote).",
		"remotefields":        "L'agente \"%s\" gira altrove (remote); %s non va con esso: ha il suo modello, i suoi strumenti e le sue istruzioni. Togli il campo.",
		"remoteprivacy":       "La skill deve girare in locale (privacy: local), ma il suo agente \"%s\" gira altrove (remote); Mira non può sapere dove tratta i dati.",
		"remoteurl":           "L'agente \"%s\" sotto remote ha bisogno di un indirizzo (url) con http:// o https://, di solito da un'impostazione come \"{{ url }}\"; c'è scritto \"%s\".",
		"remotedown":          "%s non è raggiungibile (%s). La skill c'è, ma senza questo agente; Mira continua a provare.",
		"remoterefused":       "%s non fornisce la sua descrizione (%s). Controlla l'indirizzo nelle impostazioni della skill; Mira riprova solo dopo un riavvio.",
		"remotenoway":         "%s non può né inviare i risultati (push) né trasmetterli in streaming, quindi Mira non riceve nessun risultato. La skill c'è, ma senza questo agente.",
		"remotenoaddress":     "%s comunica i risultati solo di sua iniziativa, e per questo manca l'indirizzo di Mira per gli agenti remoti. Inseriscilo nella pagina di Mira sotto \"Connessioni\" (per esempio http://192.168.1.10:8787) e riavvia Mira. La skill c'è, ma senza questo agente.",
		"remotescheme":        "%s chiede un accesso che Mira non sa fare (%s). Mira sa usare un token (bearer), una chiave API e OAuth2. La skill c'è, ma senza questo agente.",
		"remoteoauth":         "%s chiede un accesso con OAuth2 (%s), ma la skill non ha una sezione oauth per il collegamento. La skill c'è, ma senza questo agente.",
		"remotetoken":         "%s chiede un token (%s), ma l'impostazione della skill per questo è vuota. La skill c'è, ma senza questo agente.",
		"remoteskill":         "%s non ha una skill \"%s\" (a2a_skill). Le sue skill: %s. La skill c'è, ma senza questo agente.",
		"remotetransport":     "%s non nomina nessuna interfaccia che Mira parla (%s); Mira parla A2A 1.0 su JSON-RPC e HTTP+JSON. La skill c'è, ma senza questo agente.",
		"remoteelsewhere":     "%s accetta richieste su %s, non al suo indirizzo %s; Mira invia il token solo all'indirizzo della skill. Inserisci nelle impostazioni della skill l'indirizzo dove accetta le richieste.",
		"automationid":        "L'automazione %d sotto automations ha bisogno di un id di parole minuscole con - o _; c'è scritto \"%s\".",
		"automationtwice":     "Due automazioni sotto automations si chiamano \"%s\"; ognuna ha bisogno di un id proprio.",
		"automationblueprint": "L'automazione \"%s\" nomina il blueprint \"%s\", che la skill non ha; va messo come file con estensione .yaml nella cartella %s della skill.",
		"sourcedown":          "Non è stato possibile caricare le skill dell'abbonamento (%[1]s: %[2]s); Mira riprova al prossimo avvio.",
		"sourcekey":           "Il tuo abbonamento è terminato o la chiave è sbagliata (%[1]s risponde %[2]v). Inserisci la chiave valida nella pagina di Mira sotto \"Connessioni\".",
		"sourcenot":           "Non c'è nessuna fonte di skill su %[1]s (%[2]v). Controlla l'indirizzo nella pagina di Mira sotto \"Connessioni\".",
		"sourceurl":           "L'indirizzo della fonte di skill \"%s\" deve iniziare con http:// o https://.",
		"sourceskill":         "La fonte di skill %[1]s fornisce la skill \"%[2]s\" in un modo che Mira non accetta: %[3]s.",
		"sourcetwice":         "La skill \"%[1]s\" è nella cartella %[2]s e nell'abbonamento (%[3]s). Mira prende quella della cartella; rinominane una per usare quella dell'abbonamento.",
		"companiondown":       "Non è stato possibile caricare le skill di %[1]s (%[2]s: %[3]s); Mira riprova al prossimo avvio.",
		"companionkey":        "%[1]s rifiuta il token di Mira (%[2]s risponde %[3]v); si registra di nuovo al suo prossimo avvio.",
		"companionnot":        "%[1]s non fornisce su %[2]s skill che Mira sa leggere (%[3]v).",
		"blueprintunusable":   "Il blueprint %s della skill non si può usare (%s). La skill funziona, ma senza di esso e senza le automazioni create da esso.",
		"blueprintlist":       "Non è stato possibile chiedere a Home Assistant i suoi blueprint (%s). I blueprint e le automazioni della skill arrivano al prossimo avvio.",
		"blueprintsave":       "Non è stato possibile salvare il blueprint %s in Home Assistant (%s). La skill funziona; Mira riprova al prossimo avvio.",
		"blueprintrefused":    "La nuova versione del blueprint %s non va bene per le automazioni che lo usano: %s. Home Assistant tiene la vecchia versione e le sue automazioni continuano a funzionare. Per l'autore della skill: un'interfaccia cambiata ha bisogno di un nuovo file blueprint.",
		"automationinput":     "L'automazione \"%s\" compila l'input \"%s\", che il blueprint %s non ha. Non viene creata.",
		"automationneeds":     "L'automazione \"%s\" ha bisogno dell'input \"%s\" del blueprint %s ma non ha un valore per esso; inserisci l'impostazione della skill. Fino ad allora non viene creata.",
		"automationread":      "Non è stato possibile leggere l'automazione \"%s\" in Home Assistant (%s); Mira riprova al prossimo avvio.",
		"automationsave":      "Non è stato possibile salvare l'automazione \"%s\" in Home Assistant (%s); Mira riprova al prossimo avvio.",
		"scriptid":            "Lo script %d sotto scripts ha bisogno di un id di parole minuscole con - o _; c'è scritto \"%s\".",
		"scripttwice":         "Due script sotto scripts si chiamano \"%s\"; ognuno ha bisogno di un id proprio.",
		"scriptblueprint":     "Lo script \"%s\" nomina il blueprint \"%s\", che la skill non ha; va messo come file con estensione .yaml nella cartella %s della skill.",
		"blueprintkind":       "\"%s\" sotto %s nomina il blueprint %s, che è per %s. Un'automazione ha bisogno di un blueprint di automazione, uno script di un blueprint di script. Non viene creato.",
		"scriptinput":         "Lo script \"%s\" compila l'input \"%s\", che il blueprint %s non ha. Non viene creato.",
		"scriptneeds":         "Lo script \"%s\" ha bisogno dell'input \"%s\" del blueprint %s ma non ha un valore per esso; inserisci l'impostazione della skill. Fino ad allora non viene creato.",
		"scriptread":          "Non è stato possibile leggere lo script \"%s\" in Home Assistant (%s); Mira riprova al prossimo avvio.",
		"scriptsave":          "Non è stato possibile salvare o caricare lo script \"%s\" in Home Assistant (%s); Mira riprova al prossimo avvio.",
		"scriptdesc":          "Lo script \"%s\" sotto scripts ha bisogno di una description: una o due frasi su cosa fa e quali campi ha. È la descrizione del suo strumento.",
		"scripttool":          "Lo script \"%s\" non c'è in Home Assistant come azione %s (non creato, rinominato o non caricato); per questo la skill non ha questo strumento.",
		"scripttools":         "Non è stato possibile chiedere a Home Assistant le sue azioni (%s); gli script della skill non sono strumenti fino al prossimo avvio.",
	},
}
