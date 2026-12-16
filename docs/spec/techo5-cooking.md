# The cooking page on a TECHO5 screen

Status 2026-12-13: a trial, merged to main and released with 0.51.0 (the maintainer); Steps 1 to 3 built (the add-on 0.2.0 by hand on an
Echo Show 5 and an Echo Show 8, decisions 9 to 17 with it: the End button, the end going away, the whole screen,
the title and the picture from `rezept`, the tap answered at once, the page read from what Mira keeps), Step 4 (the
evals) open, Step 5 (the catalog) done: the add-on is listed in TECHO5's catalog. Scenarios: [techo5-cooking.feature](techo5-cooking.feature).

## Goal

While Mira cooks with someone ([Cooking](cooking.md)), a TECHO5 device in the kitchen shows the whole recipe at a
glance instead of a picture card per step: the current step in large letters, how far along it is, the servings and
the ingredients, with Back and Next to tap. A tap does what the words would do: "Weiter" on the screen is "weiter"
said at that device. TECHO5's add-on API (TECHO5's `docs/addon-api.md`) lets a program on the device draw such a page
in the device's own look; Mira's add-on is that program.

## Building blocks

- **The thread with a plan** of the skill `kochen` as it is ([Threads](threads.md), Plans): the plan is the one
  truth; the page only shows it. No new concept: the page is one more **display** of a plan, as the Plans tab on
  Mira's page is ([Threads](threads.md), Display), drawn on a device instead.
- **A turn**, for a tap: the tap turn is a turn of the voice channel with the device of the tap, as one through the
  conversation API is; it finds the thread as any turn in that area does ([Threads](threads.md), Assignment). The
  model decides what "weiter" means, with the plan in its context; no fixed handling of the tap in code.
- **The picture card** (`display_card`, [Sounds and cards](satellite.md)) stays for devices without Mira's add-on.
- **Departure:** a TECHO5 add-on is a program on the device, outside Home Assistant and outside the Mira service.
  Nothing in Home Assistant draws a page of buttons on a satellite; the add-on API is TECHO5's own way, and the device
  reaches it through Home Assistant's ESPHome link, so Mira talks to it only through Home Assistant (decision 1).

## Decisions (2026-12-08, the maintainer: "alles A")

1. **The way between Mira and the add-on is Home Assistant.** Mira calls the device's ESPHome action
   `esphome.<node>_addon_command` (addon `techo5-mira`); the add-on fires its taps as the event `esphome.techo5_addon` on
   Home Assistant's bus, which Mira subscribes to by its type. No connection of its own, no token in the add-on.
2. **A fixed cooking page in the add-on; Mira sends data, not layout.** The add-on draws the page from the command's
   arguments (title, picture, servings, the step, the ingredients); the model writes no scenes.
3. **The timer stays Home Assistant's**, as the skill sets it now; the page shows no countdown.
4. **A tap acts as the words would.** Next is "weiter", Back is "zurück", the servings stepper is "für N Portionen",
   each as a tap turn at the device of the tap, whose answer is spoken there.
5. **Devices without Mira's add-on** keep the picture card as before.

Decided while building (2026-12-08, confirmed by the maintainer the same day: "1a, 2a, 3a"):

6. **Which devices show it:** every device in the thread's area that has the action `esphome.<node>_addon_command`
   (a TECHO5 device); one whose call answers that the add-on is not running is left out for the rest of that thread.
7. **The picture is fetched by the add-on**, as the device fetches pictures only from the LAN and chefkoch's are on
   the internet (TECHO5's `docs/addon-api.md`, Scenes, an image's `url`).
8. **Only the skill `kochen`** has a page: the page is a cooking page (decision 2). The target is named once in the
   wiring. Widened 2026-12-16 to `kochen` and `kochen-mealie`, of which only one is on ([Cooking with Mealie](mealie-cooking.md),
   decision 14).

Decided after the first look on the real device (2026-12-13, the maintainer):

9. **The end goes away.** The last words ("Guten Appetit!", "Kochen beendet") stay on the page and the card for 10
   seconds; then the add-on puts the page away and takes the card from over the clock. A card that stays after the
   end, and opens a finished cooking again when tapped, is not acceptable. A time is the trigger here because no
   signal says that the last words were read; a new `cook` within the 10 seconds keeps the page and the card.
10. **An End button** between Back and Next ("Beenden", English "End"): a tap acts as the words would, as the others
    do (decision 4): "wir hören auf" (English "stop cooking"). The card cannot hold a button (TECHO5's add-on API,
    The card), so without the button cancelling at the device was possible only by voice.
11. **The page on the whole screen** (`screen.full`, 2026-12-13, the maintainer): the name bar said only "Mira"; the
    recipe's name is the page's title line instead (bold, up to two lines). The device draws its × in the top right
    corner over the page, so the right column starts with the servings at their own width (the × stays clear of the +) and the
    picture comes under them; End is a
    stop icon (■), not a second ×.
12. **The add-on says when it is ready** (2026-12-13, the maintainer): a page and a card go with the add-on's
    connection (TECHO5's add-on API, What stays), so after the add-on or TECHO5 restarts the page stayed empty until
    the plan changed. The add-on fires `ready` once it is connected; Mira sends a running cooking in the device's area
    to it again. Only the add-on knows it started empty, so the signal is its own. A device that boots during cooking
    is left out on purpose: the add-on may run before the device reaches Home Assistant, its `ready` is then refused
    and only written; the next change of the plan (a word or a tap) brings the page back.
13. **The free room of a larger screen** (2026-12-13, the maintainer, seen on an Echo Show 8 at 1280×800): the
    page hung at the top with a third of the screen empty: TECHO5 gives the whole height only to a column at a page's
    root, and the page's root was a row, as tall as its words (`addon_scene.go`, `layoutSceneAs`). Now the root is a
    column holding the row with a weight, so it takes the whole height: on the left the step (its weight) takes the
    room above Back, End and Next, which sit at the bottom edge; on the right the picture comes under the ingredients
    (`fit: contain`) with a weight. A list in a column always shares the room by weight, so the picture and the
    ingredients share what is left under the servings equally; a long list scrolls in its half.
14. **The picture comes from the recipe, not from the model** (2026-12-13, the maintainer): the page read the picture
    from the thread's request, which the model writes; on the Show 8 the request was only "Pfannkuchen kochen", the
    model's later try to add the address was refused, and the page had no picture. The tool `rezept` reads chefkoch's
    JSON, which names the picture (`previewImageUrlTemplate`, its `<format>` set to `crop-960x540`); it keeps the
    address on the plan of the open thread of `kochen` the call belongs to, as the plan's **picture**, and the page
    reads it there. Code, not the model: the address is data passed along. The request is no longer read for it.
15. **The title comes from the recipe too** (2026-12-13, the maintainer): on the Show 8 the model wrote the plan
    without its `# ` heading, and the page had no title. `rezept` keeps the recipe's title (chefkoch's `title`) on
    the plan beside the picture, and the page shows it; the plan's heading is shown only for a plan no title was
    kept on (a recipe not read by `rezept`), as before.
16. **A tap is answered at once** (2026-12-13, the maintainer: the End button was tapped three times, three turns,
    because nothing showed the first tap had come): the add-on puts an hourglass (`mdi:timer-sand`) on the tapped
    button (`scene.patch`, only that block), plays TECHO5's built-in `tick` (`sound.play`, capability `sound`), and
    takes no further tap until the page is drawn anew. The page is drawn anew by a signal: Mira sends the device the
    running cooking again as soon as the tap's turn has its answer (before it is spoken), whether or not the plan
    changed, and `cook_end` when the turn ended the cooking. A tap on the stepper is held the same way, without an
    hourglass (a stepper has no icon). **Safety net:** a page that hears nothing from Mira for 30 s (Mira not
    running, the tap's event lost) takes taps again and writes a line; no signal exists for "no answer will come".
    The tick is left out in quiet hours (`busy`) and when taps come faster than one a second (TECHO5's bound), with a
    line each; the hourglass shows anyway.
17. **Whether a device shows the page is read from what Mira keeps** (2026-12-13, the maintainer): `display_card`
    asked a list in memory of the devices a `cook` had reached; after a restart of the test Mira, a tap's turn
    called `display_card` before the first `cook`, and the old picture card covered the page on the Show 5. Now a
    device shows the page when a cooking runs in its area (the open threads in the store), it is among the area's
    devices with the add-on action, and it was not left out for that cooking (decision 6). This holds after a
    restart and before the first `cook`. A TECHO5 device without Mira's add-on counts as showing the page until
    its first `cook` fails as `unavailable` (left out from then on): after a restart that is the first change of
    the plan.

## What the page shows

Mira reads the plan as the skill writes it ([skills/kochen](../../skills/kochen/SKILL.md)): the title is the one
`rezept` kept (decision 15), else the first `# ` heading; the ingredients are the list items that are no checkboxes; the servings are the first number, the
recipe's servings the second, of the line before the first ingredient ("Zutaten für 2 Portionen (Rezept für 4)");
the steps are the checkboxes, the current step the first open one, its words without a note (` → …`). The picture is
the plan's picture, which `rezept` keeps (decision 14). A plan that has none of these shows what it has: no servings
without the line, no picture without one kept.

The add-on draws on the whole screen (decision 11): on the left the recipe's name as the title, "Schritt 3 von 8", the
step in large letters, a bar of the steps done, and at the bottom edge Back, End and Next as icons only (‹ ■ ›: three
labels beside the picture do not fit a Show 5); on the right the servings stepper, the ingredients as a list that
scrolls, and the picture in the room left under them (decision 13). Over the clock a
card with the title and "Schritt 3 von 8: <step>". Every step is shown when all are ticked ("Alle Schritte erledigt").
At the end the page and the card say "Guten Appetit!" (all ticked) or "Kochen beendet" (cancelled or expired), and the
screen may sleep again; 10 seconds later the page is put away and the card is gone (decision 9).

## State table

Tried on the test HA with the real Echo Show 5 (TECHO5 v1.6.66) and Mira's add-on put on it by hand
(2026-12-08).

| # | Transition | Trigger | Signal | How Mira learns of it | Checked on the test HA |
|---|---|---|---|---|---|
| 1 | The page comes up with the plan | `esphome.show_addon_command` `{addon: techo5-mira, command: cook, args: '{…}'}`, with `return_response` | the action answers `{"text": "ok"}` (0.3 s); the page is in view (screenshot) | the action's answer | 2026-12-08 |
| 2 | A tap on Next | a touch on the page's Next | `esphome.techo5_addon` `{device_id, addon: techo5-mira, name: tap, action: next}` on the bus, at the tap | subscription to the event type | 2026-12-08 |
| 3 | A tap on the servings stepper | a touch on its + | the same event with `action: servings, value: "3"` | subscription to the event type | 2026-12-08 |
| 5 | A tap on End | a touch on the page's End | the same event with `action: end` | subscription to the event type | 2026-12-13 (a tap turn "wir hören auf" per tap) |
| 6 | The end goes away | 10 s after `cook_end` (decision 9) | `screen.close` and `card.clear` answer ok; the page and the card are out of view | nothing: the add-on's own, a line in its log on an error | 2026-12-13 (the add-on's log: page put away, card taken) |
| 7 | The add-on starts again | the add-on connects to the device (its own restart, TECHO5's) | `esphome.techo5_addon` `{device_id, addon: techo5-mira, name: ready}` | subscription to the event type | 2026-12-13: Mira sent the running cooking again, the page came back; the event arrived twice for one fire (cause open, harmless: the same state drawn again) |
| 8 | A tap is seen | a touch on Next, Back, End or the stepper | `scene.patch` of the button answers ok, the hourglass is in view; `sound.play` `tick` answers ok and is heard | nothing: the add-on's own, a line in its log on an error | 2026-12-13 on the Show 5 and the Show 8 (the hourglass in view on the tapped button, the tick heard; the maintainer) |
| 9 | The tap's turn has its answer | the turn for the tap returns (answer, nothing, or an error) | `cook` with the running cooking to the tapped device (the action answers `{"text": "ok"}`), the page drawn without the hourglass; `cook_end` when the turn ended the cooking | the action's answer | 2026-12-13 on the test HA (Show 5) and the live HA (Show 8): "the running cooking sent again … a tap's turn returned" before the answer was said, the hourglass gone; without an answer (the taps' subscription lost before RY-53) the add-on took taps again after 30 s |
| 4 | The add-on is not there | the same call for an add-on that does not run | the action fails: `addon_command: unavailable: the add-on … is not running, or not connected to the device` | the action's error | 2026-12-08 |

**Interrupting:** the device's own screens come first (a ring, a call, the settings); the page waits behind them and
the card shows. The owner puts the page away with its ×; the next change of the plan brings it up again (the add-on
asks within 5 s of the command, as the API allows). **Cancelling:** ending the thread (`thread_cancel`, the plan's
end on Mira's page, its expiry) sends `cook_end`.

## Steps

1. **The add-on** (built; its own repository [miraassist/mira-techo5](https://github.com/miraassist/mira-techo5),
   id `techo5-mira`, MIT, decided 2026-12-08 with the catalog's naming): a Go program for TECHO5's add-on API, level
   1 with the screen (`api1`, `screen1`, and `page1` for `"drawer": false`: no tile in the Add-ons tab, the page
   comes up only when Mira asks), capabilities `commands`, `events`, `keepawake`, `screen`, `screen.full` (decision 11). Commands `cook` (title, picture,
   servings, base, step, steps, text, ingredients; every argument at most 1024 characters) and `cook_end` (text).
   - `cook`: sets the page and the card at once, keeps the screen awake for 30 minutes from each command, asks for
     the page to come up, and answers; Home Assistant waits 4 s for the answer. When the picture's address changed,
     a download of its own loads it (http or https, 10 s a try, at most 256 KB; http since [Cooking with Mealie](mealie-cooking.md), decision 4) and the loop puts it on the device and
     draws the page again; a download for an address no longer wanted is cancelled, and its result dropped.
   - **The picture's retries** ([Retries](retry.md)): a lost connection, a timeout, a 429 or a 5xx is tried again,
     at most three tries in all, waiting 2 s and then 4 s (exponential), or what a 429 or 503 names in
     `Retry-After`, at most 30 s; anything else (another 4xx, neither http nor https, larger than 256 KB) ends at once. Each try
     again writes a line with the address, the try, the error and the wait. Giving up, or a picture the device
     refuses, leaves the page without it and writes a line in the add-on's log with the address and why; a page or card the device refuses fails the command with the device's
     words, which Home Assistant's action fails with. A page that cannot come up (busy) writes a line; the card shows.
   - `cook_end`: the last words on the page and the card; lets the screen sleep. 10 seconds later (decision 9) the
     add-on puts the page away (`screen.close`) and takes the card away (`card.clear`); a `cook` meanwhile cancels
     that. Either call refused writes a line in the add-on's log with the call and the device's words; nothing
     else is tried (the owner can still swipe the card away).
   - The free room (decision 13): the page's root is a column holding the row with a weight; the picture comes
     under the ingredients with a weight.
   - Once connected, it fires `ready` (no data, decision 12). A fire the device refuses (Home Assistant not reached
     yet) writes a line; nothing else is tried.
   - A tap on Next, End, Back or the stepper fires `tap` with `action` (`next`, `end`, `back`, `servings`) and `value` (the
     servings). A fire the device refuses writes a line with the tap and why, takes taps again at once, and the
     cook taps again.
   - The tap is answered at once (decision 16): before the fire, the button's icon becomes the hourglass
     (`scene.patch`), `tick` is played (`sound.play`), and taps are held until the next `cook` or `cook_end`, or 30 s
     at the most (a line). A patch or a sound the device refuses writes a line with the call and the device's words;
     the tap goes on. Capability `sound` (a new consent at the update).
   - The connection to the device ending is written and tried again after 5 s; the device restarts an add-on that
     exits.
   - Tests (in its repository; CI on every push, releases from a tag with SHA256SUMS and build provenance): the
     scenes are valid for the device (`addonapi.ValidScene`), the page names the step, the arguments are read, the
     command is answered before the picture loads, a stale picture is dropped, taps are fired, the retries are
     classified and bounded; `mkcatalog -manifest` checks `addon.json` as a device does.
2. **The page follows the plan** (`internal/cookpage`, built): the threads call back after every saved change of a
   plan thread and at its end (`Options.PlanChanged`, `Options.Ended`). The callback only passes the thread on; one
   loop of `cookpage` works through them, the latest state of a thread replacing an older one still waiting.
   - For a thread of `kochen` placed in an area: for each device of the area with the action, `cook` with the plan
     read as above, at most once per change; at its end `cook_end`.
   - Costs: one action call per device in the area per change of the plan (ticking a step is one change); the
     devices are found in the structure Mira keeps (no call). Nothing waits for it: the turn that changed the plan
     has answered or answers meanwhile.
   - A call that fails with `unavailable` (decision 6): the device is left out for the rest of the thread, with one
     line in the log. Any other failure: a line with the device, the command and the error; the next change tries
     again. No retry of its own: the next change sends the whole state anyway.
   - **The title and the picture** (decisions 14 and 15): the plan's content gets `title` and `picture` (an http or https
     address) beside `plan`; writing the plan anew (`thread_plan`) keeps them. `rezept`
     (`internal/mealplan/cooking.go`) takes chefkoch's `title` and builds the picture from its
     `previewImageUrlTemplate`, and hands both, with its call, to the threads (`Manager.SetRecipe`): the open thread of
     `kochen` linked to the call's conversation, else the one open at the call's place (an agent's call); saving it
     is a change of the plan, so the page follows. The model is not told: the picture is only for a display, it
     changes nothing the model reads. Costs: no call of its own (the JSON is read anyway), one write of the thread.
     **When it fails**: a recipe without a picture hands only the title on and writes a line; no open thread of `kochen` for the call (the tool used
     before the thread is started) keeps nothing and writes a line with the title and the picture; a write that fails
     writes a line with the thread and the error. The tool's answer is the same either way.
   - `display_card` at a device that shows the page puts up no picture card and answers that the step is on the
     cooking page (the model is told so in the tool's answer; decision 5 for the others). Whether it shows the page
     is read as decision 17 says: one read of the open threads per call of `display_card` at a device, no call of
     Home Assistant (the devices are in the structure Mira keeps). A read that fails writes a line and puts the
     card up.
3. **A tap is a turn** (`internal/cookpage`, built): Mira subscribes to `esphome.techo5_addon`. The handler only
   passes an event of addon `techo5-mira` and name `ready` (below) or `tap` on (a queue of 8; a full queue drops it with a line); one loop
   runs the tap turns one after another.
   - The words: Next "weiter", Back "zurück", End "wir hören auf", the stepper "für N Portionen" (English: "next",
     "back", "stop cooking", "for N servings"), in Mira's language. End is a turn like the others: the model ends the
     thread as for the words said (`thread_cancel`), and its end sends `cook_end`. An event without a device or with another action is dropped with a line naming
     it.
   - The turn: the voice channel, the device of the tap, the conversation `screen-<device>`, the words as its text.
   - The answer is spoken at the device's satellite, after the satellite is out of a conversation (at most a minute,
     else dropped with a line): as a conversation that listens afterwards (`assist_satellite.start_conversation`)
     when the turn asks to keep listening, else as an announcement (`assist_satellite.announce`). A turn that fails,
     or a satellite that cannot be found, writes a line; nothing is said, and the page shows the plan as it is.
   - Costs: one turn (a model call) per tap, as for the words said; one action call to speak.
   - **After the tap's turn** (decision 16): as soon as the turn returns (with an answer, with nothing or with an
     error), before the answer is spoken, the device is passed to the page's loop as for `ready` (below), which sends
     it the running cooking of its area again; a turn that ended the cooking has sent `cook_end` already, and
     nothing more is sent. Costs: one read of the open threads and one action call per tap, no model call. A read
     that fails writes a line; the add-on takes taps again after its 30 s.
   - **Ready** (decision 12): the handler passes the device on to the page's loop (step 2), which sends `cook` with
     the plan of every open thread of `kochen` whose area has that device, read from the store (so a restart of Mira
     in between loses nothing), unless a change of it is already
     waiting (that one is sent anyway). A device left out for a thread because its add-on was not running is taken
     in again. Costs: one read of the open threads, one action call per running cooking in the device's area; no model
     call. A read that fails writes a line; the page comes with the next change of the plan. A `ready` without a
     device is dropped with a line.
4. **The evals** (open): a scenario of cooking with taps, once the eval runner can send a tap turn.
5. **The catalog** (listed 2026-12-13): listing Mira's add-on in TECHO5's catalog
   (HuskerMinion/techo5-addons, its form "Submit an add-on", issue 30; submitted with 0.1.0, moved to 0.3.0 before
   its review the same day, with `screen.full` and `sound`). The release
   [v0.3.0](https://github.com/miraassist/mira-techo5/releases/tag/v0.3.0) is built by CI from its tag: `arm` and
   `arm64` builds, `addon.json` and `SHA256SUMS`, with build provenance attestations. Submitted for the Echo Show
   family only, the one tried. Listed in the catalog on 2026-12-13.
6. **The guide** (added 2026-12-13 for the release): the cooking page under "Kochen und Backen", in both
   languages, with the add-on's repository and that it is in the catalog (wording updated when it was listed). Built 2026-12-13.

## Example dialogues

The skill's dialogues stay as they are ([skills/kochen](../../skills/kochen/SKILL.md)); what changes:

- **Starting:** "Lass uns Pfannkuchen backen" … "Das erste." – the recipe loads; the kitchen's Show brings up the
  cooking page with the recipe's picture, its servings and ingredients, "Schritt 1 von 8".
- **The usual step, by tap:** the cook taps Next – the Show says the next step ("Jetzt die Eier unterrühren.") and the
  page shows step 2.
- **Back, by tap:** Back – "Noch mal: Mehl und Milch glatt rühren." and the page shows step 1 again.
- **Servings, by tap:** + on the stepper (3) – "Für drei Portionen: 190 g Mehl, 3 Eier …"; the page shows the new
  amounts.
- **Asking back after a tap:** a step with a waiting time, by tap – "Jetzt 30 Minuten ruhen lassen. Soll ich einen
  Timer stellen?" and the Show listens; "Ja" said.
- **Ending:** "Wir hören auf", or a tap on End – "Kochen beendet" on the page and the card; 10 seconds later both are
  gone.
