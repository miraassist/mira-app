---
description: Results, upcoming matches, and league standings for your football club (“How did KSC do?”,
  “When are KSC playing?”, “Where are KSC in the league table?”).
label: Football
settings:
  verein:
    label: Club
    description: The household's club, using a word from its OpenLigaDB name, e.g. Karlsruher or Bayern. If memory
      records a person's own club, use that for them.
---
# Football

Read matches from OpenLigaDB, a free football database, using `web_page`. Responses are JSON.

**Which club:** use one explicitly named by the user. Otherwise use the speaker's club if Mira knows it ("Ben is a KSC fan"); otherwise the household club, "{{verein}}". If unknown, ask and offer to remember it (`memory_save`, for example "Ben is a KSC fan"). In the URLs below, `VEREIN` is a word from the club's name ("Karlsruher", "Bayern").

- **Recent and upcoming matches:** `https://api.openligadb.de/getmatchesbyteam/VEREIN/1/1` covers one week back and one ahead. Each match includes `matchDateTime`, `team1`/`team2` (`teamName`), `leagueName`, `matchIsFinished`, and the final result ("Endergebnis") in `matchResults` (`pointsTeam1` : `pointsTeam2`). Some matches appear twice through duplicate league entries; choose the entry with a result. Increase the numbers for a wider period: `/4/0` means four weeks back.
- **Table:** `https://api.openligadb.de/getbltable/LIGA/SAISON`, with `LIGA` = `bl1`, `bl2`, or `bl3`, and `SAISON` the year the season started (October 2026 → 2026). Find the league in the matches' `leagueName`.

Answer as follows:
- **"How did they do?"** Give the latest completed match, opponent, score from the club's perspective, and weekday ("KSC beat Darmstadt 4–0 on Saturday").
- **"When do they play?"** Give the next opponent, day, time, home/away, and competition if not the league, such as a cup.
- **Table:** give the club's position and points; neighbouring positions on request.
- Use only OpenLigaDB data. For an ongoing match, give the available score and say it is still in progress.
