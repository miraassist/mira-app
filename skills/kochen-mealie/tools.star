# The tools of the skill kochen-mealie (docs/spec/mealie-cooking.md): the
# household's own recipes from Mealie's API. suchen finds recipes, rezept reads
# one with its amounts scaled by this code and keeps its title and picture for
# the cooking page. The token goes with every request (the api section's); this
# file never sees it.

_TREFFER = 5          # hits of a search (decision 9)
_PORTIONEN = 20       # most portions (decision 10)
_SCHRITTE = 3000      # most characters of the steps, as kochen's rezept
# Units whose amount is a number of things, rounded up to whole ones, as
# kochen does (internal/mealplan, counted); no unit is counted too.
_GEZAEHLT = ["zehen", "zehe", "stangen", "stange", "bund", "pck.", "päckchen", "dose", "dosen", "kleine", "große",
             "m.-große", "scheiben", "scheibe", "stück", "prise", "prisen"]

def suchen(gericht):
    """Sucht Rezepte in Mealie, der Rezeptsammlung des Haushalts. Findet auch Wortteile und mehrere Wörter („Pfannk“, „suppe kartoffel“). Eine Anfrage.

    Die Antwort: gefunden (wie viele passen) und bis zu 5 treffer mit name, kennung (für rezept und den Vorgang), bewertung und dauer, wenn das Rezept sie hat, und bild (die Adresse des Bildes, für das Anliegen).

    Args:
      gericht (str): Das Gericht, ein Wort oder wenige („Pfannkuchen“, „Gulasch“).
    """
    wort = gericht.strip()
    if not wort:
        fail("gericht ist leer: nenne ein Gericht")
    r = _get("recipes", {"search": wort, "perPage": _TREFFER})
    if type(r) != "dict" or type(r.get("items")) != "list":
        fail("Mealies Antwort auf die Suche nach %r hat keine Liste items: %s" % (wort, str(r)[:200]))
    treffer = []
    for i in r["items"][:_TREFFER]:
        t = {"name": i.get("name") or "", "kennung": i.get("slug") or ""}
        if i.get("rating"):
            t["bewertung"] = i["rating"]
        if i.get("totalTime"):
            t["dauer"] = i["totalTime"]
        if i.get("image") and i.get("id"):
            t["bild"] = _bild(i["id"])
        treffer.append(t)
    return {"gefunden": r.get("total") or len(treffer), "treffer": treffer}

def rezept(kennung, portionen = 0):
    """Liest ein Rezept aus Mealie: Zutaten mit Mengen, für die gewünschten Portionen schon umgerechnet, und die Schritte. Eine Anfrage.

    Übernimm die Mengen der Zutaten so, wie sie sind. „(nicht umgerechnet)“ heißt: Mealie kennt die Menge dieser Zutat nur als Text, sie gilt für die Portionen des Rezepts. Die Schritte gelten für die Portionen des Rezepts; ihre Mengen sind nicht umgerechnet. Für eine andere Zahl von Portionen ruf das Werkzeug erneut auf, rechne nie selbst.

    Args:
      kennung (str): Die Kennung des Rezepts aus suchen (pfannkuchen, omas-gulasch).
      portionen (int): Für wie viele Portionen (1 bis 20); ohne: so viele, wie das Rezept angibt.
    """
    k = kennung.strip()
    if not k or not all([c.isalnum() or c == "-" for c in k.elems()]):
        fail("kennung ist %r: eine Kennung aus suchen hat nur Buchstaben, Ziffern und Bindestriche" % kennung)
    if portionen < 0 or portionen > _PORTIONEN:
        fail("%d Portionen gehen nicht; es sind 1 bis %d" % (portionen, _PORTIONEN))
    resp = api.get(_basis() + "recipes/" + k)
    if resp.status == 404:
        fail("Mealie kennt kein Rezept mit der Kennung %r" % k)
    r = _pruefe(resp)
    if type(r) != "dict":
        fail("Mealies Antwort auf das Rezept %r ist kein Rezept: %s" % (k, resp.text[:200]))
    zutaten = r.get("recipeIngredient") or []
    schritte = [s for s in (r.get("recipeInstructions") or []) if (s.get("text") or "").strip()]
    if not zutaten:
        fail("Das Rezept %r hat in Mealie keine Zutaten: %s" % (k, resp.text[:200]))
    if not schritte:
        fail("Das Rezept %r hat in Mealie keine Schritte: %s" % (k, resp.text[:200]))
    name = (r.get("name") or k).strip()
    basis = r.get("recipeServings") or 0
    faktor = 1.0
    zeilen = ["Rezept: " + name]
    if basis <= 0:
        zeilen.append("Portionen: das Rezept nennt keine; die Mengen sind nicht umgerechnet")
    elif portionen > 0 and portionen != basis:
        faktor = portionen / basis
        zeilen.append("Portionen: %d (das Rezept ist für %s; die Mengen unten sind umgerechnet)" % (portionen, _zahl(basis)))
    else:
        zeilen.append("Portionen: " + _zahl(basis))
    if r.get("totalTime"):
        zeilen.append("Dauer: " + r["totalTime"])
    zeilen.append("Zutaten:")
    for z in zutaten:
        zeile = _zutat(z, faktor)
        if zeile:
            zeilen.append("- " + zeile)
    fuer = (_zahl(basis) + " Portionen") if basis > 0 else "die Portionen des Rezepts"
    zeilen.append("Schritte (für %s; ihre Mengen sind nicht umgerechnet, nimm die Mengen aus den Zutaten):" % fuer)
    text = 0
    for n, s in enumerate(schritte):
        t = " ".join(s["text"].split())
        if s.get("title"):
            t = s["title"].strip() + ": " + t
        text += len(t)
        if text > _SCHRITTE:
            zeilen.append("(weitere Schritte abgeschnitten)")
            break
        zeilen.append("%d. %s" % (n + 1, t))
    bild = _bild(r["id"]) if r.get("image") and r.get("id") else ""
    mira.keep_recipe(name, bild)
    return "\n".join(zeilen)

def _zutat(z, faktor):
    """One ingredient's line: a split one written anew from the scaled amount,
    an unsplit one as Mealie shows it, marked when the portions differ."""
    menge = z.get("quantity") or 0
    food = z.get("food")
    if not food or menge <= 0:
        zeile = " ".join(((z.get("display") or z.get("note") or z.get("originalText") or "")).split())
        if zeile and faktor != 1.0:
            zeile += " (nicht umgerechnet)"
        return zeile
    unit = z.get("unit")
    einheit = ""
    if unit:
        einheit = (unit.get("abbreviation") if unit.get("useAbbreviation") and unit.get("abbreviation") else unit.get("name")) or ""
    m = menge * faktor
    if einheit.lower() in _GEZAEHLT or not einheit:
        m = math.ceil(m - 0.000000001)
    essen = food.get("name") or ""
    if m != 1 and food.get("pluralName"):
        essen = food["pluralName"]
    teile = [_zahl(m)]
    if einheit:
        teile.append(einheit)
    teile.append(essen)
    if (z.get("note") or "").strip():
        teile.append(z["note"].strip())
    return " ".join(teile)

def _zahl(x):
    """A number as the house writes it: whole without decimals, else at most
    two, with a comma."""
    x = math.round(x * 100) / 100
    if x == int(x):
        return str(int(x))
    return str(x).replace(".", ",")

def _basis():
    return settings["url"].rstrip("/") + "/api/"

def _bild(rid):
    return settings["url"].rstrip("/") + "/api/media/recipes/" + rid + "/images/min-original.webp"

def _get(pfad, params = {}):
    return _pruefe(api.get(_basis() + pfad, params = params))

def _pruefe(r):
    if r.status in (401, 403):
        fail("Mealie lehnt den API-Token ab (%d): Der Token in Miras Einstellungen zu Kochen mit Mealie stimmt nicht." % r.status)
    if not r.ok:
        fail("Mealie antwortet mit Fehler %d: %s" % (r.status, r.text[:200]))
    if r.json == None:
        fail("Mealies Antwort ist kein JSON: %s" % r.text[:200])
    return r.json
