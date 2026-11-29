# The tool of the skill kurioses (docs/spec/kurioses.md): a fact of the day
# from the archive of German Wikipedia's "Schon gewusst?".

_API = "https://de.wikipedia.org/w/api.php"
_SEITE = "Wikipedia:Hauptseite/Schon_gewusst/Archiv/%d/%s"
_ARTIKEL = "https://de.wikipedia.org/wiki/"
_BOX = "{{Hauptseite Schon-gewusst-Archivbox"

# The archive years read (decision 3), fixed: a new year would shift the
# rotation.
_ERSTES = 2009
_LETZTES = 2025
_JAHRE = _LETZTES - _ERSTES + 1

# How many source years a day's list reaches (Which entry, 2).
_TIEFE = 3
_HOECHSTENS = 6

_ENTITAETEN = [
    ("&shy;", ""), ("&#65279;", ""), ("&#8203;", ""), ("&nbsp;", " "), ("&#160;", " "), ("&thinsp;", " "), ("&#8239;", " "),
    ("&ndash;", "–"), ("&mdash;", "—"), ("&amp;", "&"), ("&quot;", "\""),
]

def fakt(nummer = 1, datum = ""):
    """Ein überraschender, wahrer Fakt aus dem Archiv von „Schon gewusst?“ der deutschen Wikipedia: der Text, die verlinkten Artikel und die Quelle. Derselbe Tag gibt immer dieselben Fakten; kein Tag eines Jahres wiederholt den eines anderen.

    Kostet eine Abfrage bei Wikipedia, für eine hohe nummer bis zu drei.

    Args:
      nummer (int): 1 ist der Fakt des Tages (auch im Briefing); 2 für „Erzähl mir was Kurioses“; jede weitere Nummer ein weiterer Fakt desselben Tages, höchstens 6.
      datum (str): Optional ein anderer Tag als heute, als JJJJ-MM-TT (für „Was war gestern der Fakt?“); leer heißt heute.
    """
    if nummer < 1 or nummer > _HOECHSTENS:
        fail("nummer must be between 1 and %d." % _HOECHSTENS)
    jahr, monat, tag = _tag(datum)
    quelle = _quelljahr(jahr)
    liste = []
    for k in range(_TIEFE):
        j = _ERSTES + (quelle - _ERSTES + k) % _JAHRE
        liste.extend(_eintraege(j, monat, tag))
        if len(liste) >= nummer:
            break
    if not liste:
        fail("Für den %d.%d. finde ich im Archiv nichts." % (tag, monat))
    if len(liste) < nummer:
        fail("Für den %d.%d. hat das Archiv nur %d Fakten; nummer %d gibt es nicht." % (tag, monat, len(liste), nummer))
    e = liste[nummer - 1]
    return {
        "fakt": e["fakt"],
        "artikel": e["artikel"],
        "quelle": _ARTIKEL + e["haupt"].replace(" ", "_") if e["haupt"] else "",
        "nummer": nummer,
        "archiv": e["datum"],
    }

def _quelljahr(jahr):
    """The archive year a calendar year reads (Which entry, 1): 2026 reads 2025, 2027 2024, …"""
    return _LETZTES - (jahr - 2026) % _JAHRE

def _tag(datum):
    """Year, month and day of datum (JJJJ-MM-TT), or of today in Mira's time zone."""
    d = datum.strip()
    if not d:
        jetzt = time.now()
        return jetzt.year, jetzt.month, jetzt.day
    teile = d.split("-")
    if len(teile) != 3 or not (teile[0].isdigit() and teile[1].isdigit() and teile[2].isdigit()) or len(teile[0]) != 4:
        fail("datum must be YYYY-MM-DD, got „%s“." % datum)
    j, m, t = int(teile[0]), int(teile[1]), int(teile[2])
    if m < 1 or m > 12 or t < 1 or t > 31:
        fail("datum must be YYYY-MM-DD, got „%s“." % datum)
    return j, m, t

def _eintraege(jahr, monat, tag):
    """The entries of that day in the archive month, in the archive's order."""
    seite = _SEITE % (jahr, ("0" + str(monat))[-2:])
    r = api.get(_API, params = {"action": "parse", "page": seite, "prop": "wikitext", "format": "json", "formatversion": "2"})
    if not r.ok:
        fail("Wikipedia antwortet nicht (Status %d, Seite %s): %s" % (r.status, seite, r.text[:200]))
    text = ((r.json or {}).get("parse") or {}).get("wikitext")
    if type(text) != "string":
        fail("Das Archiv %s hat keinen Text: %s" % (seite, r.text[:200]))
    out = []
    for roh in text.split(_BOX)[1:]:
        # The date first, cheaply: only the day's boxes are read field by
        # field (the step limit).
        d = _datum(roh[:300])
        nr = d.split(".")[0].strip()
        if not nr.isdigit():
            print("box left out (%s), no date: %s" % (seite, roh[:120].replace("\n", " ").strip()))
            continue
        if int(nr) != tag:
            continue
        box = _felder(roh)
        inhalt = box.get("text", "")
        if not inhalt:
            print("box left out (%s), no text: %s" % (seite, roh[:120].replace("\n", " ").strip()))
            continue
        sauber, artikel = _klartext(inhalt)
        if not sauber:
            print("box left out (%s), empty after cleaning: %s" % (seite, roh[:120].replace("\n", " ").strip()))
            continue
        haupt = box.get("lemma", "") or (artikel[0] if artikel else "")
        out.append({"fakt": sauber, "artikel": artikel, "haupt": haupt, "datum": d})
    return out

def _datum(kopf):
    """The value of the field Datum at the start of a box, or empty."""
    i = kopf.find("Datum")
    if i < 0:
        return ""
    rest = kopf[i + 5:].lstrip(" ")
    if not rest.startswith("="):
        return ""
    return rest[1:].split("\n")[0].split("|")[0].strip()

def _felder(roh):
    """The fields of a box: |Name = value, up to the box's closing }}. A value
    runs to the next field; templates inside it are kept for _klartext."""
    felder = {}
    tiefe = 0
    feld = ""
    wert = []
    i = 0
    n = len(roh)
    for _ in range(n):
        if i >= n:
            break
        zwei = roh[i:i + 2]
        if zwei == "{{" or zwei == "[[":
            tiefe += 1
            wert.append(zwei)
            i += 2
            continue
        if zwei == "}}" or zwei == "]]":
            if tiefe == 0 and zwei == "}}":
                break
            tiefe = max(0, tiefe - 1)
            wert.append(zwei)
            i += 2
            continue
        c = roh[i]
        if c == "|" and tiefe == 0:
            if feld:
                felder[feld] = "".join(wert).strip()
            name = roh[i + 1:].split("=", 1)[0]
            feld = name.strip().lower()
            i += 1 + len(name) + 1
            wert = []
            continue
        wert.append(c)
        i += 1
    if feld:
        felder[feld] = "".join(wert).strip()
    return felder

def _klartext(s):
    """Wikitext to plain text (decision 5) and the linked articles' titles."""
    s = _ohne_refs(s)
    for alt, neu in _ENTITAETEN:
        s = s.replace(alt, neu)
    s = _ohne_vorlagen(s)
    s, artikel = _links(s)
    s = s.replace("'''", "").replace("''", "")
    s = _ohne_tags(s)
    return " ".join(s.split()), artikel

def _ohne_refs(s):
    for _ in range(len(s)):
        a = s.find("<ref")
        if a < 0:
            break
        zu = s.find("/>", a)
        ende = s.find("</ref>", a)
        if zu >= 0 and (ende < 0 or zu < s.find(">", a) + 1):
            s = s[:a] + s[zu + 2:]
        elif ende >= 0:
            s = s[:a] + s[ende + 6:]
        else:
            s = s[:a]
    return s

def _ohne_vorlagen(s):
    """Templates removed; a language template ({{lang|en|word}}) keeps its last part."""
    for _ in range(len(s)):
        a = s.find("{{")
        if a < 0:
            break
        tiefe, i, ende = 0, a, -1
        for _ in range(len(s)):
            if i >= len(s):
                break
            if s[i:i + 2] == "{{":
                tiefe += 1
                i += 2
            elif s[i:i + 2] == "}}":
                tiefe -= 1
                i += 2
                if tiefe == 0:
                    ende = i
                    break
            else:
                i += 1
        if ende < 0:
            s = s[:a]
            break
        innen = s[a + 2:ende - 2]
        name = innen.split("|")[0].strip().lower()
        ersatz = ""
        if name in ("lang", "lang-de", "polytonisch", "unicode", "nowrap", "nobr", "+") or name.startswith("lang"):
            ersatz = innen.split("|")[-1]
        s = s[:a] + ersatz + s[ende:]
    return s

def _links(s):
    artikel = []
    for _ in range(len(s)):
        a = s.find("[[")
        if a < 0:
            break
        e = s.find("]]", a)
        if e < 0:
            break
        innen = s[a + 2:e]
        ziel, _, gezeigt = innen.partition("|")
        ziel = ziel.strip()
        if ziel.lower().startswith(("datei:", "bild:", "file:", "image:")):
            s = s[:a] + s[e + 2:]
            continue
        ziel = ziel.split("#")[0].strip()
        if ziel and ziel not in artikel:
            artikel.append(ziel)
        s = s[:a] + (gezeigt or innen.strip()) + s[e + 2:]
    # External links [https://… text] keep their text.
    for _ in range(len(s)):
        a = s.find("[http")
        if a < 0:
            break
        e = s.find("]", a)
        if e < 0:
            break
        teile = s[a + 1:e].split(" ", 1)
        s = s[:a] + (teile[1] if len(teile) > 1 else "") + s[e + 1:]
    return s, artikel

def _ohne_tags(s):
    for _ in range(len(s)):
        a = s.find("<")
        if a < 0:
            break
        e = s.find(">", a)
        if e < 0:
            break
        s = s[:a] + s[e + 1:]
    return s
