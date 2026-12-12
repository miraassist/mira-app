# The day's overview in one read (docs/spec/day-overview.md): the weather, the
# day's events of the briefing's calendars and the speaker's own, and the
# speaker's due to-dos. Facts per source, as Mira's tools give them; the
# model says them.

_WORDS = {"": 0, "heute": 0, "today": 0, "morgen": 1, "tomorrow": 1, "übermorgen": 2}

def _day(tag):
    """The day as YYYY-MM-DD, or fail() naming the value."""
    t = tag.strip().lower()
    now = time.now()
    if t in _WORDS:
        d = time.time(year = now.year, month = now.month, day = now.day + _WORDS[t])
        return d.format("2006-01-02")
    parts = t.split("-")
    if len(parts) == 3 and len(parts[0]) == 4 and len(parts[1]) == 2 and len(parts[2]) == 2 and \
            parts[0].isdigit() and parts[1].isdigit() and parts[2].isdigit():
        return t
    fail("tag ist %r: erlaubt sind heute, morgen, übermorgen oder ein Datum YYYY-MM-DD" % tag)

def _part(title, r):
    """One source's part: its text, or that it could not be read."""
    if r.ok:
        return "%s:\n%s" % (title, r.text.strip())
    return "%s: nicht lesbar: %s" % (title, r.error.strip())

def _calendars(s):
    """The calendars to read by name: the setting's, then the speaker's own
    and own parcels'; empty when the setting is empty (then all the speaker
    may see, in one read)."""
    names = [n.strip() for n in settings.get("kalender", "").split(",") if n.strip()]
    if not names:
        return []
    for own in [s.calendar, s.parcels]:
        if own and own.lower() not in [n.lower() for n in names]:
            names.append(own)
    return names

def tag(tag = "heute"):
    """Liest in einem Aufruf, was an einem Tag ansteht: das Wetter, die Termine aus den Kalendern des Briefings und dem eigenen Kalender des Sprechers samt seinen Paketen, und seine fälligen und überfälligen To-dos. Für den Überblick („Was steht heute an?“, „Gib mir mein Briefing“, „Was ist morgen los?“), nicht für eine einzelne Frage nach Terminen oder To-dos. Die Antwort sind Fakten je Quelle; sag sie in deinen Worten.

    Args:
      tag (str): heute, morgen, übermorgen oder ein Datum YYYY-MM-DD; ohne Angabe heute.
    """
    d = _day(tag)
    s = mira.turn()
    reads = [_part("Wetter", mira.tool("weather_forecast", {"from": d, "to": d}))]
    names = _calendars(s)
    if names:
        for n in names:
            reads.append(_part("Termine " + n, mira.tool("calendar_events", {"from": d, "to": d, "calendar": n})))
    else:
        reads.append(_part("Termine", mira.tool("calendar_events", {"from": d, "to": d})))
    if s.list:
        reads.append(_part("To-dos " + s.list, mira.tool("todo_due", {"list": s.list, "until": d})))
    if all([": nicht lesbar: " in p for p in reads]):
        fail("nichts lesbar: " + reads[0])
    return "Tag %s\n\n%s" % (d, "\n\n".join(reads))
