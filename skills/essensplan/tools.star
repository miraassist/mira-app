# The tool of the skill essensplan in Starlark (docs/spec/meal-plan.md,
# Searching recipes): per dish one search on chefkoch.de, the best rated of
# the first five hits.

_SUCHE = "https://api.chefkoch.de/v2/recipes"

_MAX = 14

# A rating counts from this many votes; with none that many, the best of all.
_STIMMEN = 20

def rezepte_suchen(gerichte):
    """Sucht für neue Gerichte je ein Rezept auf chefkoch.de: das am besten bewertete unter den ersten fünf Treffern (mit mindestens 20 Stimmen, wenn es solche gibt), mit Titel, Sternen, Minuten und Adresse (rezept), die essensplan_eintragen als rezept bekommt.

    Kostet eine Abfrage bei chefkoch.de je Gericht, eine nach der anderen.

    Args:
      gerichte (list): Die Namen der Gerichte, höchstens 14 (Lachs mit Spinat, Gemüsecurry).
    """
    namen = [g.strip() for g in gerichte if type(g) == "string" and g.strip()]
    if not namen:
        fail("gerichte ist leer: nenne mindestens ein Gericht.")
    if len(namen) > _MAX:
        fail("%d Gerichte auf einmal; höchstens %d." % (len(namen), _MAX))
    return [_suche(n) for n in namen]

def _suche(name):
    r = api.get(_SUCHE, params = {"query": name, "limit": 5})
    if not r.ok:
        return {"gericht": name, "fehler": "chefkoch.de antwortet HTTP %d: %s" % (r.status, r.text[:120])}
    if type(r.json) != "dict":
        return {"gericht": name, "fehler": "chefkoch.de antwortet kein JSON: %s" % r.text[:120]}
    treffer = []
    for t in r.json.get("results") or []:
        rez = t.get("recipe") if type(t) == "dict" else None
        if type(rez) == "dict" and rez.get("siteUrl"):
            treffer.append(rez)
    genug = [rez for rez in treffer if _wert(rez)[1] >= _STIMMEN]
    beste = None
    for rez in genug or treffer:
        if beste == None or _wert(rez) > _wert(beste):
            beste = rez
    if beste == None:
        return {"gericht": name, "fehler": "kein Rezept gefunden"}
    out = {"gericht": name, "titel": beste.get("title", ""), "rezept": beste["siteUrl"]}
    b = beste.get("rating")
    if type(b) == "dict" and b.get("rating") != None:
        out["sterne"] = float(int(b["rating"] * 10 + 0.5)) / 10
        out["stimmen"] = b.get("numVotes", 0)
    if beste.get("preparationTime"):
        out["minuten"] = beste["preparationTime"]
    return out

def _wert(rez):
    """Die Bewertung, bei Gleichstand die mit mehr Stimmen."""
    b = rez.get("rating")
    if type(b) != "dict":
        return (0, 0)
    return (b.get("rating") or 0, b.get("numVotes") or 0)
