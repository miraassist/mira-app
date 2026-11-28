# The tools of the skill homebox (docs/spec/homebox.md, docs/spec/api-tools.md):
# each reads or writes HomeBox's web API and returns what the answer needs,
# places as a path ("Keller › Regal 2"). The key goes with every request
# (the api section's token); this file never sees it.

_SUCHE = 5      # hits of a search
_FINDE = 10     # hits when one entity is looked for by its name
_INHALT = 50    # things listed of a place

def suchen(begriff):
    """Sucht Dinge in HomeBox und sagt, wo sie sind: Name, Anzahl, Ort als Pfad. Findet kein Ding, sucht es unter den Orten.

    Sucht in Name, Beschreibung, Hersteller, Modell- und Seriennummer und Schlagwörtern. 1 bis 7 Anfragen.

    Args:
      begriff (str): Wonach gesucht wird, ein Wort oder wenige, in der Sprache der Einträge.
    """
    r = _get("entities", {"q": begriff, "pageSize": _SUCHE})
    if not r["items"]:
        r = _get("entities", {"q": begriff, "pageSize": _SUCHE, "isLocation": "true"})
    items = r["items"] or []
    if not items:
        return {"treffer": 0, "hinweis": _nichts(begriff)}
    dinge = []
    for i in items:
        d = {"name": i["name"], "anzahl": _anzahl(i), "ort": _ort(i)}
        if _ist_ort(i):
            d["ist_ort"] = True
        if i.get("description"):
            d["beschreibung"] = i["description"][:150]
        dinge.append(d)
    out = {"treffer": r["total"], "dinge": dinge}
    if r["total"] > len(items):
        out["weitere"] = r["total"] - len(items)
    return out

def inhalt(ort):
    """Was in einem Ort liegt (einem Raum, Regal, einer Kiste): die Dinge darin mit ihrer Anzahl.

    Nennt höchstens 50; gibt es mehr, steht ihre Zahl in weitere. 3 bis 4 Anfragen.

    Args:
      ort (str): Der Ort, wie er in HomeBox heißt, oder seine Kennung (#000-019) aus einem Hinweis.
    """
    e, h = _finde(ort, True)
    if h:
        return h
    pfad = _pfad(e)
    r = _get("entities", {"parentIds": [e["id"]], "pageSize": _INHALT})
    items = r["items"] or []
    out = {"ort": " › ".join(pfad), "dinge": [{"name": i["name"], "anzahl": _anzahl(i)} for i in items]}
    if r["total"] > len(items):
        out["weitere"] = r["total"] - len(items)
    if not items:
        out["hinweis"] = "In %s ist nichts eingetragen." % out["ort"]
    return out

def eintragen(name, ort, beschreibung = "", anzahl = 1):
    """Trägt ein neues Ding in HomeBox ein, in einen Ort, den es schon gibt.

    Legt keinen neuen Ort an. Passt der Ort nicht eindeutig, wird nichts eingetragen und ein Hinweis nennt die
    Möglichkeiten. 3 bis 4 Anfragen.

    Args:
      name (str): Der Name des Dings, kurz (Bohrmaschine).
      ort (str): Wo es liegt, wie der Ort in HomeBox heißt, oder seine Kennung (#000-019) aus einem Hinweis.
      beschreibung (str): Was der Nutzer dazu sagt, sonst leer.
      anzahl (int): Wie viele, mindestens 1.
    """
    if anzahl < 1:
        fail("anzahl ist mindestens 1, nicht %d" % anzahl)
    e, h = _finde(ort, True, True)
    if h:
        h["hinweis"] += " Es ist nichts eingetragen."
        return h
    pfad = _pfad(e)
    body = {"name": name, "parentId": e["id"], "quantity": anzahl}
    if beschreibung:
        body["description"] = beschreibung
    _pruefe(api.post(_basis() + "entities", body = body))
    return {"eingetragen": name, "anzahl": anzahl, "ort": " › ".join(pfad)}

def umlagern(ding, ort):
    """Legt ein Ding in HomeBox an einen anderen Ort, den es schon gibt.

    Passt das Ding oder der Ort nicht eindeutig, wird nichts geändert und ein Hinweis nennt die Möglichkeiten.
    4 bis 6 Anfragen.

    Args:
      ding (str): Das Ding, wie es in HomeBox heißt, oder seine Kennung (#000-019) aus einem Hinweis.
      ort (str): Der neue Ort, wie er in HomeBox heißt, oder seine Kennung (#000-019) aus einem Hinweis.
    """
    d, h = _finde(ding, False)
    if h:
        h["hinweis"] += " Es ist nichts geändert."
        return h
    von = _pfad(d)[:-1]
    o, h = _finde(ort, True, True)
    if h:
        h["hinweis"] += " Es ist nichts geändert."
        return h
    if o["id"] == d["id"]:
        fail("%s kann nicht in sich selbst liegen" % d["name"])
    nach = _pfad(o)
    _pruefe(api.patch(_basis() + "entities/" + d["id"], body = {"id": d["id"], "parentId": o["id"]}))
    return {"umgelagert": d["name"], "von": " › ".join(von), "nach": " › ".join(nach)}

def ort_anlegen(name, in_ort = ""):
    """Legt einen neuen Ort in HomeBox an (Raum, Regal, Kiste), in einem Ort, den es schon gibt, oder ganz oben.

    Legt nur diesen einen Ort an: Fehlt auch in_ort, wird nichts angelegt und ein Hinweis sagt das. Gibt es dort
    schon einen Ort dieses Namens, wird nichts angelegt. 3 bis 6 Anfragen.

    Args:
      name (str): Der Name des neuen Orts (Regal 2).
      in_ort (str): Der Ort, in dem er liegt (Keller), oder seine Kennung (#000-019) aus einem Hinweis; leer für einen Ort ganz oben.
    """
    body = {"name": name}
    pfad = []
    if in_ort:
        e, h = _finde(in_ort, True)
        if h:
            h["hinweis"] = ("Den Ort „%s“, in dem „%s“ liegen soll, gibt es nicht oder nicht eindeutig. " % (in_ort, name) +
                            h["hinweis"] + " Es ist nichts angelegt.")
            return h
        body["parentId"] = e["id"]
        pfad = _pfad(e)
    da = _get("entities", _anfrage(name, True))["items"] or []
    for i in da:
        oben = (i.get("parent") or {}).get("id", "")
        if i["name"].lower() == name.strip().lower() and oben == body.get("parentId", ""):
            return {"hinweis": "Den Ort %s gibt es schon. Es ist nichts angelegt." % " › ".join(pfad + [i["name"]])}
    body["entityTypeId"] = _ortstyp()
    _pruefe(api.post(_basis() + "entities", body = body))
    return {"angelegt": " › ".join(pfad + [name])}

def _ortstyp():
    """The id of the type of a place: the one named Location, else the first."""
    typen = [t for t in (_get("entity-types") or []) if t.get("isLocation")]
    if not typen:
        fail("HomeBox hat keinen Typ für Orte")
    for t in typen:
        if t["name"] == "Location":
            return t["id"]
    return typen[0]["id"]

def _finde(name, ort, anlegen = False):
    """One entity by its name or asset id: (entity, None), or (None, a hint).

    anlegen: a place that is not found may be created (ort_anlegen); the hint says so.
    """
    r = _get("entities", _anfrage(name, ort))
    if ort and not r["items"]:
        r = _get("entities", _anfrage(name, False))
    items = r["items"] or []
    gleich = [i for i in items if i["name"].lower() == name.strip().lower()]
    if len(gleich) == 1:
        return gleich[0], None
    if not gleich and len(items) == 1 and r["total"] == 1:
        return items[0], None
    kandidaten = gleich or items
    if not kandidaten and anlegen:
        return None, {"hinweis": ("Den Ort „%s“ gibt es in HomeBox nicht. Hast du noch nicht mit dem Wort in der Sprache " +
                                  "der Einträge gesucht, tu das zuerst. Sonst frag, ob du ihn anlegen sollst, und in welchem Ort er liegt, falls " +
                                  "der Nutzer es nicht gesagt hat. Beim Ja: homebox__ort_anlegen, danach dieses Werkzeug " +
                                  "noch einmal.") % name}
    if not kandidaten:
        return None, {"hinweis": _nichts(name)}
    return None, {
        "hinweis": "Mehrere passen zu „%s“. Frag, welches gemeint ist (nenn sie mit ihrem Ort), und ruf das Werkzeug dann mit dessen Kennung auf. Lies die Kennung nie vor." % name,
        "kandidaten": [_kandidat(i) for i in kandidaten],
    }

def _anfrage(name, ort):
    q = {"q": name, "pageSize": _FINDE}
    if ort:
        q["isLocation"] = "true"
    return q

def _kandidat(i):
    k = {"name": i["name"], "ort": (i.get("parent") or {}).get("name", "")}
    if i.get("assetId"):
        k["kennung"] = "#" + i["assetId"]
    return k

def _nichts(name):
    return ("In HomeBox heißt nichts „%s“. Die Einträge können in einer anderen Sprache stehen: Such dann mit dem " +
            "Wort in deren Sprache oder mit einem kürzeren.") % name

def _ist_ort(i):
    return bool((i.get("entityType") or {}).get("isLocation"))

def _anzahl(i):
    return int(i.get("quantity") or 1)

def _ort(i):
    """Where a thing is: the path above it."""
    return " › ".join(_pfad(i)[:-1])

def _pfad(i):
    """The names from the top place down to the entity itself."""
    return [p["name"] for p in _get("entities/%s/path" % i["id"])]

def _basis():
    return settings["url"] + "/api/v1/"

def _get(pfad, params = {}):
    return _pruefe(api.get(_basis() + pfad, params = params))

def _pruefe(r):
    if r.status in (401, 403):
        fail("HomeBox lehnt den Schlüssel ab (%d): Der API-Key in Miras Einstellungen zu HomeBox stimmt nicht." % r.status)
    if not r.ok:
        fail("HomeBox antwortet mit Fehler %d: %s" % (r.status, r.text[:200]))
    return r.json
