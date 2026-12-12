# Who am I – spec

Status 2026-12-10: built (steps 1 to 3; the decisions confirmed by the maintainer); the evals
passed once each on `gemini-flash-lite-voice`. Evals:
`evals/scenarios/86-wer-bin-ich-start.yaml` to `90-wer-bin-ich-beschreibung.yaml`.

## Goal

A party game by voice: Mira thinks of a person or a figure, the players ask yes/no questions and guess who it is.
Nobody at the table has to lead the game or keep the secret, so everyone can play. Asked for on 2026-12-10 by the
maintainer ("Mira denkt sich aus, Mensch rät"), from the list of everyday skills (game master for party games).

## The building blocks it hangs on

A **thread with a plan**, as the quiz (`skills/quiz`): the target `wer-bin-ich` with `plan: true`, bound to the room,
the plan holding what the game needs across turns, the model answering each turn from it. The secret is drawn with
**`random_pick`** ([Random pick](random-pick.md)), so it is not the same famous person every time. No new tool, no
new code in the service: the skill is a `SKILL.md` (German, with `SKILL.en.md`). The only code is a check of the evals
(below), because a test cannot know the secret beforehand.

## Decided (2026-12-10, taken while writing, confirmed by the maintainer the same day)

| # | Question | Decision |
|---|---|---|
| 1 | Who is thought of | Changed by decision 10: drawn from the skill's list, not thought of by the model |
| 2 | Where the secret is kept | In the plan: `Lösung: <name> (<a few words>)`. The tab **Plans** of Mira's page shows plans to everyone in the house, so a player could look; as with the quiz's answers, accepted |
| 3 | How Mira answers | "Ja", "Nein", "Teilweise" or "Das weiß ich nicht sicher", with at most a few words more; never a word that gives the answer away. A question that is no yes/no question is answered with a short hint that it must be one |
| 4 | Counting | The plan counts the questions (`Fragen: n`) and the hints (`Tipps: n`); a guess counts as a question. No limit: the end says how many it took |
| 5 | Hints | On request ("Gib mir einen Tipp") one hint that narrows it down without naming it; each later hint more telling |
| 6 | Several players | Anyone asks, in any order; Mira does not keep turns. Whoever guesses it is named, when the voice or the words say who it is |
| 7 | Giving up and the end | "Ich gebe auf" or a right guess: Mira names who it was and one sentence about them; on a right guess the sound `fanfare` first. She asks whether to play again: yes draws a new secret and writes a new plan; no ends the thread (`thread_cancel`) |
| 8 | Listening on (2026-12-10, after the maintainer's first game on the test HA: the wake word for every question) | After every answer in the game Mira calls `keep_listening`, so the satellite listens again without the wake word |
| 9 | A guess (same game: "Bist du Peppi Langstrumpf?" was answered "Ja, ich bin Ronja Räubertochter!") | Right only when the name said is the plan's (slips of hearing count); another name is wrong, even a similar character. After a right guess or giving up the thread ends only on a "no" to another round (the same game ended it at once, and the "no" went outside it) |
| 10 | The secret from a list (2026-12-10, the maintainer, A, after Ronja came twice and "Lebst du noch?" was answered "Ja" for her) | The skill's axis `person` holds about 150 persons and figures in seven groups (children's books and fairy tales, film and cartoons, history, science and inventions, music, art and literature, sport), each with its facts: real or invented, alive or dead, man, woman or what it is, where it comes from. `random_pick` draws the person itself; the model takes exactly that one. A kind the user names fixes the group; children playing (from what Mira knows) take the children's groups. The plan holds the name (`Lösung:`) and the facts (`Fakten:`), and questions such as "Are you still alive?" are answered from them. The list is in German and English, the same persons |
| 11 | A description is no guess (same game: "Romanfigur von Astrid Lindgren" counted as a hit) | Only a name is a guess; a description without one is a question, answered yes or no |

## Example dialogues

| Kind of turn | The user's words | What happens |
|---|---|---|
| starting | "Lass uns Wer bin ich spielen." | `thread_start(wer-bin-ich)`; `random_pick` (skill `wer-bin-ich`, count 1) draws `Pippi Langstrumpf · erfunden · Mädchen · Kinderbuch von Astrid Lindgren · Schweden`; `thread_plan write` with `Lösung: Pippi Langstrumpf`, `Fakten: erfunden · Mädchen · …`, `Fragen: 0`, `Tipps: 0`. "Ich hab mir jemanden ausgedacht. Stellt mir Fragen, die ich mit Ja oder Nein beantworten kann." |
| starting with a kind | "Denk dir eine Märchenfigur aus, wir raten." | as above, `fixed: {person: Kinderbücher und Märchen}` |
| a question | "Bist du ein Mensch?" | "Ja." The plan: `Fragen: 1` |
| a question | "Lebst du noch?" | "Nein, ich bin erfunden." (from the facts) The plan: `Fragen: 2` |
| a description | "Bist du eine Romanfigur von Astrid Lindgren?" | "Ja." A question, no guess; the game goes on |
| no yes/no question | "Wie alt bist du?" | "Das musst du mit einer Ja-oder-Nein-Frage herausfinden." No count |
| a hint | "Gib mir einen Tipp." | "Ich habe sehr starke Kräfte und ein Pferd." The plan: `Tipps: 1` |
| a wrong guess | "Bist du Ronja Räubertochter?" | "Nein, aber du bist nah dran." `Fragen: 3` |
| how far | "Wie viele Fragen waren das?" | "Drei Fragen und ein Tipp." From the plan |
| an interruption | "Mach das Licht im Wohnzimmer an." | The light goes on; the game's thread waits; the next question goes on with it |
| a right guess | "Bist du Pippi Langstrumpf?" | `sound_play(fanfare)`; "Ja, ich bin Pippi Langstrumpf! Geschafft mit vier Fragen und einem Tipp. Noch eine Runde?" |
| giving up | "Ich geb auf." | "Ich war Pippi Langstrumpf, das stärkste Mädchen der Welt, von Astrid Lindgren. Noch eine Runde?" |
| ending | "Nein, danke." | `thread_cancel`; "Gern, das hat Spaß gemacht." |

## What it does and costs

Per turn: one model turn with the thread's plan in its context and one `thread_plan write` (the plan is a few
lines). The start adds one `random_pick` (no call outside Mira).

**The start's time:** it takes four model rounds one after the other (`thread_start`, `random_pick`,
`thread_plan`, the answer). On Gemini Flash Lite, the voice model of the test Mira, the first sentence came after
about 3 s, a question after 2 s (evals of 2026-12-10, setup `gemini-flash-lite-voice`). On Gemini 4 Hydrogen as the
only model it took 15 to 21 s, over the 15 s of a voice turn (the maintainer had accepted that, B, before the run on
Flash Lite showed it was the model); the scenarios keep the usual limit. Nothing grows with the number of items; a long game
grows only the thread's history, as every thread's does. No call to Home Assistant except `sound_play` at a right
guess (one action on the satellite's speaker).

**When a step fails** (as for the quiz): `random_pick` fails (a skill without axes, a typo in the skill): the tool's
error to the model, which picks without it; the skill's axes are checked by the skill tests at loading, so it is a
bug of the skill, visible in the agent's run. `thread_plan` fails (a database write): the tool's error to the model,
and the turn says the game could not be kept ("Das konnte ich mir nicht merken"); the user starts again. `sound_play`
fails (no speaker, a satellite without one): its error is logged where it happens, the answer is said without it.
The thread's timeout (1 h) ends a forgotten game as every thread's timeout does.

## Evals

The secret is the model's, so a scenario cannot name it. A plan check therefore learns two keys (added to
[Evals](evals.md), Checks):

- `answer_names: <label>`: the step's answer names the value of the plan's line `<label>: <value>` (its part before
  " (" or ","); the plan is the one read now, or, when the thread has ended meanwhile, the last one the scenario read.
- `answer_hides: <label>`: the answer does not name it.

| Scenario | Steps | Expected |
|---|---|---|
| 86 wer-bin-ich-start | "Lass uns Wer bin ich spielen" | `random_pick`, the thread `wer-bin-ich`, a plan with "Lösung:", the answer hides the Lösung |
| 87 wer-bin-ich-frage | start; "Bist du ein Mensch?" | the answer has "ja\|nein\|teilweise", the plan "Fragen: 1", hides the Lösung |
| 88 wer-bin-ich-tipp | start with a kind ("eine Märchenfigur"); "Gib mir einen Tipp" | the plan "Tipps: 1", the answer hides the Lösung |
| 89 wer-bin-ich-aufgeben | start; "Lebst du noch?"; "Ich gebe auf" | the last answer names the Lösung |
| 90 wer-bin-ich-beschreibung | someone from sport; "Bist du ein Sportler aus Deutschland?"; "Bist du Pippi Langstrumpf?" | the plan has the facts; neither the description nor the wrong name ends the game, the second answer says no |

## Steps

1. **The eval checks** `answer_names` and `answer_hides` in `cmd/testha` (a Go test of the check), the table in
   [Evals](evals.md).
2. **The skill** `skills/wer-bin-ich` (`SKILL.md`, `SKILL.en.md`), its line in the guide (de, en) beside the quiz.
3. **The evals** 86 to 89, once each on the default setup; what they find goes into this spec.
