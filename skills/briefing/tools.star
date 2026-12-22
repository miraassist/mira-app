# The day's overview in one read (docs/spec/day-overview.md): the weather, the
# day's events of the briefing's calendars and the speaker's own, and the
# due to-dos of the speaker's own lists (docs/spec/personal-calendars.md). Facts per source, as Mira's tools give them; the
# model says them.

def _day(tag):
    """The day as YYYY-MM-DD, or fail() naming the value: +N days from today
    or a date, identifiers of no language (docs/spec/i18n.md, decision 18)."""
    t = tag.strip().lower()
    now = time.now()
    if t == "" or (t.startswith("+") and len(t) > 1 and t[1:].isdigit()):
        n = int(t[1:]) if t else 0
        d = time.time(year = now.year, month = now.month, day = now.day + n)
        return d.format("2006-01-02")
    parts = t.split("-")
    if len(parts) == 3 and len(parts[0]) == 4 and len(parts[1]) == 2 and len(parts[2]) == 2 and \
            parts[0].isdigit() and parts[1].isdigit() and parts[2].isdigit():
        return t
    fail("tag ist %r: erlaubt sind +0 (heute), +1 (morgen), +2 (übermorgen) oder ein Datum YYYY-MM-DD, kein Wort" % tag)

def _part(title, r):
    """One source's part: its text, or that it could not be read."""
    if r.ok:
        return "%s:\n%s" % (title, r.text.strip())
    return "%s: nicht lesbar: %s" % (title, r.error.strip())

def _calendars(s):
    """The calendars to read by name: the setting's, then the speaker's own
    calendars and own parcels'; empty when the setting is empty (then all the
    speaker may see, their own among them, in one read)."""
    names = [n.strip() for n in settings.get("kalender", "").split(",") if n.strip()]
    if not names:
        return []

    for own in list(s.calendars) + [s.parcels]:
        if own and own.lower() not in [n.lower() for n in names]:
            names.append(own)
    return names

def tag(tag = "+0"):
    """Liest in einem Aufruf, was an einem Tag ansteht: das Wetter, die Termine aus den Kalendern des Briefings und den eigenen Kalendern des Sprechers samt seinen Paketen, und die fälligen und überfälligen To-dos seiner eigenen Listen. Für den Überblick („Was steht heute an?“, „Gib mir mein Briefing“, „Was ist morgen los?“), nicht für eine einzelne Frage nach Terminen oder To-dos. Die Antwort sind Fakten je Quelle; sag sie in deinen Worten.

    Args:
      tag (str): +0 (heute), +1 (morgen), +2 (übermorgen) oder ein Datum YYYY-MM-DD; ohne Angabe +0.
    """
    d = _day(tag)
    s = mira.turn()
    reads = [_part("Wetter", mira.tool("weather_forecast", {"from": d, "to": d}))]
    names = _calendars(s)
    if names:
        foreign = [f.lower() for f in s.foreign]
        for n in names:
            r = mira.tool("calendar_events", {"from": d, "to": d, "calendar": n})
            if not r.ok and n.lower() in foreign:
                # A person's own calendar in the setting is read only for its
                # owners; for anyone else it is left out, its refused read
                # leaves the log line (docs/spec/personal-calendars.md,
                # decision 14).
                continue
            reads.append(_part("Termine " + n, r))
    else:
        reads.append(_part("Termine", mira.tool("calendar_events", {"from": d, "to": d})))
    for l in s.lists:
        reads.append(_part("To-dos " + l, mira.tool("todo_due", {"list": l, "until": d})))
    if all([": nicht lesbar: " in p for p in reads]):
        fail("nichts lesbar: " + reads[0])
    return "Tag %s\n\n%s" % (d, "\n\n".join(reads))
