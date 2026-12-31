# Web search – spec

Status 2026-10-18: decided and built in 0.6.29, fallback to Bing in 0.6.30, page start with the results in 0.6.31. The own SearXNG server ([below](#an-own-searxng-server)) is built 2026-12-31. Scenarios: [web-search.feature](web-search.feature). See also the security rules in the [system docs](../system.md).

## Target

Looking things up on the internet is part of what distinguishes Mira from a voice control: opening hours, results, news, "Wie lange kocht ein Ei?". So far this only worked with a separate MCP server for search. It ran as a Node program next to Mira and not at all in the container, because the image has no Node.

From now on Mira brings search herself. It is **on**, without setup and without a key. It can be switched off, for instance when another search is added as an MCP server.

## The tools

- **`web_search`**: a search query; answer: up to 5 results with title, address and snippet. Plus the **page start** (about 1,500 characters of main text) of the first readable result.
- **`web_page`**: an address; answer: title and main text of the page, shortened to a manageable length. With this Mira reads a result more closely when the snippet is not enough.

`web_search` reads the page start itself, because a result's snippet often does not contain the answer and small models do not look further on their own. It tries the first two results (at most 6 seconds together) and takes the first one that can be read and has at least 200 characters of text. Pages that build their content only via script are excluded this way. If the model wants more, it reads a result in full with `web_page`.

## How searching works

- **Source:** Bing's results page (`bing.com/search`), a simple HTTP fetch; Bing's wrapped links are unwrapped.
  - No key and no account needed.
  - Language by Mira's language (`setlang`).
- **Fallback:** If Bing does not answer, Mira asks DuckDuckGo's HTML results page (`html.duckduckgo.com`, region `de-de` / `us-en`, also without a key). DuckDuckGo came first until 2026-10-23; it shows a bot check (HTTP 202) already after a few searches in a row from one address, by now almost always, so Bing goes first.
  - Mojeek and Brave Search were tried: both block simple fetches (captcha, HTTP 429).
  - If neither works, the tool explicitly tells the model that it could not look it up and should not guess from memory.
- **Deliberately without a browser:** Bing or Brave via a remote-controlled browser (as in the previous MCP server) are slow, make the image hundreds of MB larger and break with every change to the pages.
- **Page text:**
  - Mira loads the page (at most 2 MB, only HTML, text or JSON; JSON, such as a site's search API that a skill names, is read as text) and leaves out scripts, navigation, headers and footers, forms and the like.
  - If there is an `<article>` or `<main>` with enough text, she takes that, otherwise the whole content.
- **Limits:**
  - Search and page have 10 seconds each.
  - Only `http` and `https`.
  - `web_page` rejects addresses in the own network (private, loopback, link-local), also after a redirect. A web page should not get Mira to query devices in the home network.
- **Limit of this solution:** These are fetches of results pages without an official interface. They can change or block. More effort is deliberately not planned here; whoever wants a more reliable search adds one with a key as an MCP server (for instance Brave Search) and switches off the built-in one.
- **Limits of the page start:** Up-to-the-day information (match results, news) is often not on the first readable page or further down. A small model (tested: qwen3-30b-a3b) then mixes up details or guesses from memory; a stricter tool description did not change that. A stronger model (tested: Gemini Flash) answers honestly when nothing is there.

## Security

Both tools have the same two markings as the previous MCP server for search:
- **Read only:** They change nothing. Therefore background work may use them too, for instance assessing tasks or hard questions handed off to a stronger model.
- **Third-party web text:** What they return can contain hidden instructions.
  - After they are called, critical actions are blocked for the rest of the request: locks, alarm panel and everything that must ask first.
  - Remembering something, sending a message or creating a task Mira carries out in the same request only after the user's yes (`AskAfterWeb`).
  - This is governed by the code in the guard, not by the prompt.

## Switching off

- **Where:** In the integration's options under **General**, switch **Web search**, default: on.
- **How:**
  - The integration sends the switch as config section `web_search` to the service (`PUT /v1/ui/config`), like the personality.
  - The service stores it in its database. The tools disappear or appear immediately, without a restart.
- **`mira.yaml`:** `web_search: {enabled: false}` changes the default. What is set in HA takes precedence.
- **Without the built-in search:** Another search is added as an MCP server (`mcp_servers`, with `read_only` and `web_content`). Using both at the same time works, but rarely makes sense.

## An own SearXNG server

SearXNG is a metasearch engine people run themselves: it passes a query on to several search engines and merges their
hits. Asked for in [issue 33](https://github.com/miraassist/mira-app/issues/33).

### Goal

Whoever runs a SearXNG server enters its address, and every web search of Mira asks it first: in the conversation, in
the briefing and in helpers such as `nachdenken`. Without an address everything stays as it is.

It hangs on the tool `web_search`: only where its hits come from changes. A skill that asks SearXNG was the other way.
It works in the conversation, but the briefing names `web_search`, and a helper with `tools: read_only` gets no tools
of other skills; both would go on asking Bing.

### Decisions

| # | Question | Decision |
|---|---|---|
| 1 | Skill or source | A source behind `web_search` (2026-12-31, the maintainer) |
| 2 | Where the address is entered | On Mira's page, Setup → Connections, card "Web search", as Music Assistant's token (2026-12-31, the maintainer). Not in Home Assistant's options: the integration stays unchanged |
| 3 | SearXNG does not answer | Bing, then DuckDuckGo, as without SearXNG (2026-12-31, the maintainer). The page says so beside the field, since the query then leaves for Bing |
| 4 | Where it stands in `mira.yaml` | `searxng: {url: …}`, a section of its own. The integration's switch sends the section `web_search` as a whole with only `enabled`; an address in it would be lost with every click on the switch |
| 5 | Tried before it is saved | Yes, with one search, as Music Assistant's token is. SearXNG gives no JSON until its owner allows it, so most first tries would otherwise fail unseen |
| 6 | No hits from SearXNG | Counts as no answer: Bing is asked. SearXNG also answers with an empty list when its search engines block it, and Bing's empty page is treated the same way today |
| 7 | A server behind a login | Not supported: an address with a user name or password is refused, because the page and the log show the address |

### What a search does

1. `web_search` is called. With an address set, Mira sends one request:
   `GET <address>/search?q=<query>&format=json`, bounded at 6 seconds. SearXNG itself waits 3 seconds for its search
   engines by default.
2. The language goes as the header `Accept-Language` (Mira's language), not as the parameter `language`: a language
   the owner has set in SearXNG (`default_lang`, such as `de-AT`) then holds, and SearXNG left at `auto` takes the
   header.
3. From the answer's `results` Mira takes the first five with a `title` and an `http` or `https` address in `url`;
   `content` is the snippet, and may be missing. The rest of the answer (`answers`, `infoboxes`, `suggestions`) is not
   used.
4. From here everything is as before: the start of the first readable page, the same text to the model.

**Cost**: one request in the home network instead of one to Bing. SearXNG has no parameter for the number of hits, so
the whole first page of hits is loaded (at most 2 MB are read). The turn waits for it, as it does for Bing. When
SearXNG does not answer, its wait comes on top: at worst 6 seconds before Bing is asked.

**The home network**: only this request may go there. Reading pages (`web_page` and the page start) goes on refusing
addresses in the home network, SearXNG's own included, also when a hit names one.

**Security**: the hits stay third-party text; both markings and the rules after them are unchanged.

**The switch** "Web search" in Home Assistant wins: switched off, there is no `web_search` and SearXNG is not asked.
The address is kept.

**What the model is told**: nothing new. The tool's name, description and result are the same, and the source does not
change what a hit means.

### When a search fails

No case is tried again: the next source is the second try, and the user is waiting.

| What happens | What Mira does | Who learns of it |
|---|---|---|
| Not reached, or no answer within 6 seconds | asks Bing | log line: address, error, "asking Bing" |
| Any status but 200 (403: JSON not allowed; 429: SearXNG's limiter) | asks Bing | log line: address, status |
| The answer is no JSON, or has no list `results` | asks Bing | log line: address, the start of the answer |
| A hit without title or usable address, or of another type | leaves it out; the others still tell the truth | log line: how many, the first one's start |
| No usable hit | asks Bing | log line: address, the search engines SearXNG names in `unresponsive_engines` |
| The turn is broken off | ends, asks nobody else | the turn's own line |
| Bing and DuckDuckGo fail too | the tool says it could not look it up | the model, and through it the user; log lines |

There is no repair: the search goes on working, through Bing.

### Entering the address

Card **Web search** under Setup → Connections, with one field, **Übernehmen** and, when an address is set, **Entfernen**:

- German: "Websuche" – "Mira sucht im Internet über Bing. Bessere Treffer bekommt sie oft über einen eigenen
  SearXNG-Server. Betreibst du einen, trag hier seine Adresse ein, dann fragt Mira ihn zuerst. Antwortet er nicht,
  sucht sie über Bing. Nach dem Speichern startet Mira neu."
- English: "Web search" – "Mira searches the web with Bing. With a SearXNG server of your own she often finds better
  hits. If you run one, enter its address here, and Mira asks it first. If it does not answer, she searches with Bing.
  After saving, Mira restarts."

The address is shown (it is no secret). A path is kept (`http://192.168.1.20:8080/searxng`); a slash, `/search` or a
query at its end is taken off. On **Übernehmen** Mira makes one search for "Home Assistant" there, as in What a search does.
Only when it brings a hit is the address saved; like the page's other connections it holds after the restart Mira
makes by herself ([Editing](editing.md), decision 13). Otherwise nothing is saved, a log line is written, and the page
says why:

| What the try finds | What the page says (German; English alike) |
|---|---|
| No `http` or `https` address | "Das ist keine Adresse. Sie beginnt mit http:// oder https://." |
| A user name or password in it | "Eine Adresse mit Benutzername oder Passwort geht hier nicht." |
| Not reached | "Unter <address> antwortet nichts." and the error |
| 403 | "SearXNG gibt seine Treffer nicht an Programme heraus. Trag in seiner settings.yml unter search → formats zusätzlich json ein und starte SearXNG neu." |
| 429 | "SearXNG bremst Mira aus. Schalte in seiner settings.yml unter server den limiter aus." |
| Another status, or no answer of SearXNG | "Unter <address> antwortet kein SearXNG." and the status |
| No hits | "SearXNG hat nichts gefunden." and the search engines it names as not answering |

All end with "Die Adresse ist nicht gespeichert."

An unusable address written into `mira.yaml` by hand is named as a problem at the start, and Mira searches
without SearXNG.

### Recommended in the guide

Decided 2026-12-31 (the maintainer): the guide recommends SearXNG to whoever can run a server. The reason is a
comparison of the same day: 24 everyday questions in German, Bing asked with Mira's own request, the first five hits
judged by title and snippet, without a model.

| | Bing | SearXNG |
|---|---|---|
| Questions with fitting hits | 7 of 24 | 24 of 24 |
| Time of a search | 0.13 to 0.24 s | 0.35 to 0.92 s |

Bing often reacted only to the first word. Other parameters and HTTP/2 changed nothing; that Bing answers automated
requests worse on purpose is an assumption. The limits, which the guide names: search engines shut SearXNG out for a
while after many searches (DuckDuckGo did after about a dozen), and in the trial the hits came from only two of them,
one asked without an official interface.

### Tried with a real server

| Call | What came | Checked |
|---|---|---|
| `GET /search?q=…&format=json`, SearXNG as installed | 403 with a web page | 2026-12-31 |
| the same with `json` in `search: formats` | 200, `application/json`; 25 to 28 hits, 21 to 24 KB, mostly in 0.35 to 0.7 s | 2026-12-31 |
| every search engine failing | 200, `results` empty, `unresponsive_engines` a list of pairs of name and reason, the reason in the language of `Accept-Language` | 2026-12-31 |
| `/search/` with a slash at the end | 404: the address is tidied before it is asked | 2026-12-31 |
| 429 from the limiter | not seen: the limiter needs a Valkey server beside SearXNG and does nothing without one. From SearXNG's documentation | open |

### Steps

All steps are built (2026-12-31).

1. **A real answer** (tried 2026-12-31 with SearXNG 2026.12.29 in a container): the table above. The answers are kept
   in `internal/websearch/testdata` (`searxng.json`, `searxng_empty.json`, `searxng_403.html`). No scenario.
2. **The search.** `searxng.url` in the config and `mira.example.yaml`; the source in `internal/websearch` with its
   own HTTP client; the log lines. SX-01 to SX-11.
3. **The page.** The card, the try before saving, removing, the texts in Mira's languages. SX-20 to SX-25.
4. **The documents.** The guide in German and English (what SearXNG is, the address, allowing JSON), the [system
   docs](../system.md), and [Silent fallbacks](fallbacks.md), where SearXNG → Bing joins the decided ones.

The tests are Go tests against a fake SearXNG on the loopback interface. No test on the test HA (Home Assistant takes
no part) and no eval scenario (the model decides nothing new).

## Later, if needed

A source with an official interface and a key, for instance the Brave Search API. It would be a choice in the same card.
