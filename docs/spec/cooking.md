# Cooking: the recipe from chefkoch's JSON

Status 2026-12-04: built (Steps 1 to 3).

## Goal

The skill `kochen` reads a recipe on chefkoch.de and goes through it step by step. Until now its agent
`kochen.rezept` read the recipe's web page with `web_page`, and the model copied ingredients, amounts and steps out of
the page; for another number of portions the page scaled the amounts, and in the middle of cooking the model scaled
them itself. chefkoch keeps every recipe as JSON (`api.chefkoch.de/v2/recipes/<id>`: `title`, `servings`,
`ingredientGroups` with amount, unit and name, `instructions`, `restingTime`), and the meal plan reads it so since
2026-12-01 ([Meal plan](meal-plan.md), decision 11). Now `kochen` does too.

## The building blocks it hangs on

- The skill `kochen` as it is: a thread with a plan (`target`, `plan: true`), written in the background by the agent
  `kochen.rezept`, gone through with `thread_plan` ([Threads](threads.md)). No new concept.
- A new own tool of the skill, `rezept`, in the meal plan's package: it reads the recipe as the meal plan does
  (`internal/mealplan/chefkoch.go`), with the same scaling and the same forms of names.

## Decisions (2026-12-04, the maintainer: "A, bau das")

1. **Who does what.** Code: fetching the JSON, scaling the amounts to the portions, rounding what is counted (eggs,
   cloves) up to whole ones, writing the ingredient list. The model: splitting the instructions into short steps that
   can be read aloud, a waiting time as a step of its own. Arithmetic is code; text is the model.
2. **The amounts in the steps come from the list.** The instructions are chefkoch's text for the recipe's servings;
   their amounts are not scaled. The tool says so, and the agent takes the amounts of a step from the ingredient list,
   or leaves them out.
3. **Another number of portions in the middle of cooking** is a new call of `rezept` with that number; the model
   writes the plan anew with the new list, the steps as before, and keeps the ticks. It no longer works out amounts.
4. **Only chefkoch.** The search stays as it is (two recipes from chefkoch's search). An address that is not a
   chefkoch recipe is refused by the tool with what it got; there is no reading of the web page as a fallback.
5. **`kochen` can be opened with `skill_open`.** A skill with a target that has tools of its own can be opened
   before its thread runs ([Threads](threads.md), Tools and context of a turn in a thread); with `rezept` this is now
   true of `kochen`. Opening it gives the model the skill's instructions, which start the thread with `thread_start`;
   until now `skill_open` with `kochen` answered that there is no such skill.
6. **No retry.** The plan is written in the background while the user waits for it; a failed read is said at once
   ("Das Rezept lässt sich gerade nicht laden"), and the user asks again. The read is bounded by 20 s.

## The tool `rezept`

Input: `adresse` (the recipe's address on chefkoch.de), `portionen` (optional, 1 to 20; without it the recipe's own).

What it does: one `GET https://api.chefkoch.de/v2/recipes/<id>`, nothing else; the answer is read up to 2 MB. Cost:
one request per call, about the size of the recipe; nothing grows with the user's data.

Answer (in the turn's language), for the model:

```
Rezept: Der perfekte Pfannkuchen
Portionen: 2 (das Rezept ist für 4; die Mengen unten sind umgerechnet)
Zutaten:
- 125 g Mehl
- 2 Eier
- 1 Prise Salz
Ruhezeit: 30 Minuten
Anleitung (für 4 Portionen; ihre Mengen sind nicht umgerechnet, nimm die Mengen aus den Zutaten): …
```

Without `portionen` the line says "Portionen: 4". "Ruhezeit" only when chefkoch names one. The instructions are cut
at 3000 characters, as for the meal plan.

It is a tool of the skill `kochen` (the conversation has it while the skill's thread runs, and the agent lists it),
it only reads, and its answer is web content (third-party text): the right **web**, as `web_page`.

### When it fails

| Case | What happens | Who learns of it |
|---|---|---|
| `adresse` missing or not a chefkoch recipe | the tool's error names the address it got | the model: the agent says in one sentence that it can only read chefkoch recipes; the plan is not written, the user hears it |
| `portionen` below 1 or above 20 | the tool's error names the number and the bound | the model asks again |
| chefkoch not reached, a timeout, not 200, no JSON | the error names the URL, the status or the error, and the start of the answer | the agent says in one sentence why; the thread's plan stays empty and the user hears it ("Das Rezept lässt sich gerade nicht laden") |
| the JSON has no ingredients | the error names the URL | as above |

No log line of its own: the tool's error goes to its caller, the agent's run, which keeps it in its trace.

## Example dialogues

1. **Start with portions.** "Lass uns Pfannkuchen backen, für zwei." → search (two recipes), the user picks one →
   `thread_start` with name, address, picture and "für 2 Portionen" → the agent calls `rezept` with `portionen: 2`
   and writes the plan: the ingredients as the tool listed them, the steps as boxes → "Rezept geladen: Pfannkuchen,
   zwanzig Minuten." and the first step.
2. **Start without portions.** "Ich will Lasagne kochen." → as above without a number; the plan is for the recipe's
   servings → "Für wie viele?" "Für sechs." → `rezept` with `portionen: 6`, the plan written anew with the new list →
   the first step.
3. **The usual steps.** "weiter", "nochmal", "zurück", "Wie viel Mehl?" → as before, from the plan.
4. **Other portions in the middle.** "Wir sind doch nur zu dritt." → `rezept` with `portionen: 3`, the plan written
   anew, the ticked steps ticked again → "Gut, für drei. Weiter mit …".
5. **The recipe cannot be read.** chefkoch answers 503 → the agent's answer "Das Rezept lässt sich gerade nicht
   laden." → Mira says so and asks whether to try again.
6. **End.** The last step ticked → "Guten Appetit!", as before.

## Steps

1. **The tool** (built 2026-12-04): `rezept` in `internal/mealplan/cooking.go`, its texts in German and English. KO-01
   to KO-05.
2. **The skill** (built 2026-12-04): `kochen.rezept` lists `rezept` instead of `web_page`, its instructions say who does
   what (decisions 1 and 2); the skill's step 4 calls `rezept` for other portions (decision 3). The model is told in
   the tool's description and answer what the amounts are.
3. **The evals** (written 2026-12-04): the plan's ingredient list comes from the tool, for the portions asked
   (`81-kochen-portionen`), and other portions in the middle call the tool again (`82-kochen-umrechnen`). The first
   turn waits while the agent writes the plan (about 15 to 25 s with Gemini Flash, the agent's model round on the
   recipe's JSON); its step has 30 s. Found by the first run (2026-12-04): writing the plan anew for other portions,
   the model left out the title and the ingredients; the skill's step 4 now names every part of the plan.
