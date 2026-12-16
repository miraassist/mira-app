# Supermarket offers of Lidl and Aldi Süd from their Home Assistant
# integrations (docs/spec/angebote.md): the offer sensors exposed to Assist,
# found by their unique id, read with ha.state, filtered by the model's
# words. Aldi Nord is left out (decision 4).

_WEEKDAYS = {"Mon": 0, "Tue": 1, "Wed": 2, "Thu": 3, "Fri": 4, "Sat": 5, "Sun": 6}
_MAX_WORDS = 8
_WOCHE = {"diese": "diese Woche", "naechste": "nächste Woche"}
_MAX_HITS = 15
_MARKS = ["¹⁾", "²⁾", "³⁾", "⁴⁾", "¹", "²", "³", "⁴", "*"]

def _week(woche):
    """Monday and Sunday of the week as YYYY-MM-DD."""
    now = time.now()
    back = _WEEKDAYS[now.format("Mon")]
    shift = 7 if woche == "naechste" else 0
    mon = time.time(year = now.year, month = now.month, day = now.day - back + shift)
    sun = time.time(year = now.year, month = now.month, day = now.day - back + shift + 6)
    return mon.format("2006-01-02"), sun.format("2006-01-02")

def _sensors():
    """The offer sensors by their unique id (decision 5): Lidl's offers and
    preview per store, Aldi Süd's current and next week; ha.entities gives
    only those exposed to Assist (decision 11)."""
    lidl = []
    for e in ha.entities("lidl"):
        rest = e.unique_id[len("lidl_"):] if e.unique_id.startswith("lidl_") else ""
        if rest and "_" not in rest:
            lidl.append(e.entity_id)
        elif rest.endswith("_preview") and "_" not in rest[:-len("_preview")]:
            lidl.append(e.entity_id)
    aldi = {}
    for e in ha.entities("aldi"):
        if not e.unique_id.startswith("aldi_sued_"):
            continue
        parts = e.unique_id[len("aldi_sued_"):].split("_")
        if len(parts) == 2 and parts[1] in ["current", "next"]:
            aldi[parts[1]] = e.entity_id
    return lidl, aldi

def _read(entity):
    """The sensor's offers, or the reason it cannot be read."""
    s = ha.state(entity)
    if not s.ok:
        return None, "nicht lesbar: " + s.error
    if s.state in ["unknown", "unavailable", ""]:
        return None, "nicht lesbar: der Sensor ist %s" % (s.state or "leer")
    return s.attributes, ""

def _matches(words, fields):
    text = " ".join([f for f in fields if f]).lower()
    return any([w in text for w in words])

def _clean(text):
    for m in _MARKS:
        text = text.replace(m, "")
    return text.strip()

def _lidl_hit(d):
    lines = [l.strip() for l in (d.get("packaging") or "").split("\n") if l.strip()]
    normal = ""
    menge = []
    for l in lines:
        if l.startswith("Normalpreis:"):
            normal = l[len("Normalpreis:"):].strip()
        elif " = " not in l:
            menge.append(l)
    hit = {"produkt": d.get("title") or "", "preis": d.get("price") or ""}
    for key, value in [("marke", d.get("brand")), ("statt", d.get("old_price")), ("normalpreis", normal),
                       ("rabatt", _clean(d.get("discount") or "")), ("menge", ", ".join(menge)),
                       ("grundpreis", d.get("price_per_unit")), ("von", d.get("start_date")), ("bis", d.get("end_date"))]:
        if value:
            hit[key] = value
    return hit

def _aldi_hit(d):
    base = d.get("base_price") or ""
    statt = ""
    at = base.find("(orig:")
    if at >= 0:
        statt = base[at + len("(orig:"):].rstrip(") ").strip()
        base = base[:at].strip()
    hit = {"produkt": d.get("product") or "", "preis": d.get("price") or ""}
    if statt and statt != hit["preis"]:
        hit["statt"] = statt
    if base:
        hit["menge"] = base
    if d.get("category") and d.get("category") != "Angebote":
        hit["kategorie"] = d.get("category")
    return hit

def _lidl(words, entities, mon, sun):
    """Lidl's offers that touch the week, from the offers and the preview."""
    hits, seen, found, notes, name = [], {}, 0, [], "Lidl"
    for entity in entities:
        attrs, why = _read(entity)
        if attrs == None:
            notes.append(why)
            continue
        if attrs.get("store_name"):
            name = "Lidl " + attrs["store_name"]
        for d in attrs.get("discounts") or []:
            key = d.get("id") or d.get("title")
            if key in seen:
                continue
            start, end = d.get("start_date") or "", d.get("end_date") or ""
            if start and start > sun:
                continue
            if end and end < mon:
                continue
            seen[key] = True
            if _matches(words, [d.get("title"), d.get("brand"), d.get("category")]):
                found += 1
                if len(hits) < _MAX_HITS:
                    hits.append(_lidl_hit(d))
    out = {"markt": name, "gefunden": found, "treffer": hits}
    if notes and len(notes) == len(entities):
        out["hinweis"] = notes[0]
    return out

def _aldi(words, entity, woche):
    out = {"markt": "Aldi Süd", "gefunden": 0, "treffer": []}
    if not entity:
        out["hinweis"] = "Bei Aldi Süd ist der Sensor für %s nicht für Assist freigegeben" % _WOCHE[woche]
        return out
    attrs, why = _read(entity)
    if attrs == None:
        out["hinweis"] = why
        return out
    offers = attrs.get("discounts") or []
    if not offers:
        out["hinweis"] = "Aldi hat für %s noch keine Angebote veröffentlicht; meist kommen sie ein paar Tage vorher" % _WOCHE[woche]
        return out
    for d in offers:
        if _matches(words, [d.get("product"), d.get("category")]):
            out["gefunden"] += 1
            if len(out["treffer"]) < _MAX_HITS:
                out["treffer"].append(_aldi_hit(d))
    return out

def suche(begriffe, woche = "diese", markt = ""):
    """Sucht in den Angeboten von Lidl und Aldi Süd, wie die Integrationen in Home Assistant sie liefern, nach Produkten. Gib mehrere Suchwörter für das, was der Nutzer sucht: das Wort, Sorten und bekannte Marken („Kaffee“ → Kaffee, Bohnen, Espresso, Lavazza, Jacobs, Tchibo). Ein Wort passt, wenn es im Namen, in der Marke oder in der Kategorie eines Angebots steht. Die Antwort nennt je Markt die Treffer (höchstens 15) mit Preis, dem Preis vorher, der Menge und bei Lidl den Tagen, wie viele insgesamt passen, und einen Hinweis, wenn ein Markt nicht gelesen werden konnte oder noch keine Angebote hat.

    Args:
      begriffe (list): Ein bis acht Suchwörter.
      woche (str): diese (Montag bis Sonntag dieser Woche) oder naechste; ohne Angabe diese.
      markt (str): lidl oder aldi; leer für beide.
    """
    words = [w.strip().lower() for w in begriffe if w.strip()]
    if not words:
        fail("begriffe ist leer: nenne mindestens ein Suchwort")
    if len(words) > _MAX_WORDS:
        fail("begriffe hat %d Wörter: höchstens %d" % (len(words), _MAX_WORDS))
    if woche not in ["diese", "naechste"]:
        fail("woche ist %r: erlaubt sind diese oder naechste" % woche)
    m = markt.strip().lower()
    if m not in ["", "lidl", "aldi"]:
        fail("markt ist %r: erlaubt sind lidl, aldi oder leer für beide" % markt)
    mon, sun = _week(woche)
    lidl, aldi = _sensors()
    if not lidl and not aldi:
        return {"woche": woche, "von": mon, "bis": sun, "maerkte": [],
                "hinweis": "In Home Assistant sind keine Angebote von Lidl oder Aldi zu sehen: die Integrationen sind nicht eingerichtet oder ihre Angebots-Sensoren nicht für Assist freigegeben"}
    maerkte = []
    if m in ["", "lidl"]:
        if lidl:
            maerkte.append(_lidl(words, lidl, mon, sun))
        else:
            maerkte.append({"markt": "Lidl", "gefunden": 0, "treffer": [],
                            "hinweis": "In Home Assistant ist die Integration für Lidl nicht eingerichtet oder ihre Angebots-Sensoren sind nicht für Assist freigegeben"})
    if m in ["", "aldi"]:
        if aldi:
            maerkte.append(_aldi(words, aldi.get("current" if woche == "diese" else "next"), woche))
        else:
            maerkte.append({"markt": "Aldi Süd", "gefunden": 0, "treffer": [],
                            "hinweis": "In Home Assistant ist die Integration für Aldi nicht eingerichtet oder ihre Angebots-Sensoren sind nicht für Assist freigegeben"})
    return {"woche": woche, "von": mon, "bis": sun, "maerkte": maerkte}
