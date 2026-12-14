# Days and calculating – spec

Status 2026-12-02: decisions 1 and 13 by the maintainer, 2 to 12 confirmed by the maintainer the same day. Steps 1 to 5
built (`internal/when`, the meal plan, reminders, `internal/calc`, the evals).
Scenarios: [calculating.feature](calculating.feature) (`RC-…`). Terms: [Glossary](../glossary.md), Capabilities
(day expression, time expression, calculator).

## Goal

The model gets arithmetic wrong, and dates most of all: "morgen" one day off, a weekday that does not fit its date, a
dish from five days ago taken as two weeks old, 17 % of 230. Seen on the test HA on 2026-12-01 (the meal plan's eval
`essensplan-einkaufen`: "Für morgen steht noch nichts im Essensplan" with tomorrow's dish in the calendar) and before
(the job of X that searched "the last 14 hours" worked out by the model, [Scheduled jobs](scheduled-jobs.md),
decision 14; the deadlines, [Deadlines](deadlines.md)).

Two things:

1. **Tools take a day as it was said.** A tool with a day as a parameter takes "+1", "fri" or "+3" (identifiers, since
   2026-12-14: [Languages and countries](i18n.md), decision 18); the code
   works out the date. The model no longer converts words into dates in between.
2. **A calculator for the person's questions.** "Wie viele Tage sind es noch bis Weihnachten?", "Was sind 17 Prozent
   von 230?", "Welcher Wochentag ist der 3. März?": the arithmetic is the answer, and a tool makes it right.

## The building blocks it hangs on

- **Deterministic is code** ([Deadlines](deadlines.md): the last day worked out by `frist_anlegen`, a day without a
  year taken as the next one; [Scheduled jobs](scheduled-jobs.md): `{{since_utc}}` instead of the model converting
  a time). The building block makes this one rule for every tool with a day, instead of each tool parsing its own.
- **A tool of the conversation** ([Threads](threads.md), Tools and context): the calculator is a tool of Mira's own,
  always offered, read-only, as `calendar_events`.
- **The clock** ([Tests](tests.md)): the building block takes "now" from the caller's clock and the house's time zone;
  a test passes a fixed date.
Departures: the arithmetic is read by an evaluator of its own, not by Starlark ([API tools in Starlark](api-tools.md)):
Starlark has no `**`, and for numbers and five signs a whole language, switched down, is more than needed (decision 10).

## Decided

### By the maintainer

| # | Question | Decision |
|---|---|---|
| 1 | A calculator the model may call, or code in the tools (2026-12-01) | Both (A): a building block for days in the code, used by every tool with a day; and a calculator tool for the person's questions. Not chosen: only the building block (B); one general calculator the model also calls in between for other tools (C) |
| 13 | Times between, units, holidays (2026-12-02) | Times between are in (A): `days` also takes time expressions and answers in hours and minutes. Units and holidays stay out, for the reasons under Deliberately not. Not chosen: Easter worked out in the building block as well (B); all three out (C) |

### Taken while writing (2026-12-01, confirmed by the maintainer 2026-12-02)

| # | Question | Decision | Reason |
|---|---|---|---|
| 2 | What a day expression is (changed 2026-12-14 by [Languages and countries](i18n.md), decision 18: identifiers, no words of a language; scenario RC-01 is gone) | `YYYY-MM-DD`; `MM-DD` (the next such day, today included); `+N` and `-N` (days from today: `+0` today, `+1` tomorrow); a weekday as `mon` … `sun`: the next one from tomorrow on, 1 to 7 days ahead. Letter case and spaces do not matter; a word ("morgen", "Freitag") is an error naming the forms | What people say, as the model writes it down; "in drei Tagen" is `+3` for the model, an easy step. Fewer forms, each with one meaning |
| 3 | A weekday on its own day | `mon` on a Monday is next Monday; today is `+0` | One meaning; "am Montag" on a Monday means next week more often than today |
| 4 | "nächsten Montag" | The same as "Montag" | Its meaning differs between people; Mira's answer names the date, and the person corrects it |
| 5 | What a time expression is | A day expression with a time `HH:MM` (`+1 07:30`, `fri 18:00`, `+0 07:30`); a time alone (`07:30`), the next time the clock shows it: today, or tomorrow when it is not after now, as the alarm reads a time; or `+Nm`, `+Nh` from now. A time with a day that has passed stays on that day: the tool decides what a past time means. Changed by the maintainer 2026-12-02 (A): first a time alone was today, also when it had passed | Reminders take a time ([Reminders](messages.md)); `+20m` is what "in 20 Minuten" becomes. "Um halb acht" said in the evening means the next morning, for a reminder as for the alarm |
| 6 | What the building block gives back | The date (a time for a time expression) in the house's time zone, and on failure an error that names the input and the allowed forms | The tool passes the error to the model, which writes it again |
| 7 | Where the building block lives | `internal/when`: `Day(expr, now, loc)` and `Moment(expr, now, loc)` | One place; every tool with a day uses it |
| 8 | Which tools take it now | The meal plan's (`essensplan`, `essensplan_eintragen`, `essensplan_einkauf`) and `reminder_set` (`at`). The other tools with a day (`calendar.create`'s fields, `todo_due`, `frist_anlegen`, the alarm, `state_history`) when they are next changed, each named in its spec then | One flow at a time; the meal plan and reminders are where the error was seen and where it is most common |
| 9 | The calculator's name and kinds | One tool `calculate` with two kinds: `expression` (arithmetic) and `days` (dates) | One tool for one need, the person's question |
| 10 | Arithmetic | Numbers (point or comma as the decimal mark), `+ - * / %` (`%` is the remainder, as in code; a percentage is written `230 * 17 / 100`), `**`, parentheses; nothing else (no names, no functions). Evaluated by a small evaluator of Mira's own (`internal/calc`) that reads only these signs, at most 500 characters; the result rounded to 10 significant digits and given with a comma in German. Changed by the maintainer 2026-12-02 (A): first Starlark, which has no `**` (a power only as `math.pow`, a name) | Safe by construction: the evaluator cannot read a name |
| 11 | Dates | `days` with `from` (a day expression, default today) and one of: `to` (a day expression: the days between, also as weeks and days), `add` (a number of days, may be negative: the day it gives). The answer always names each day with its weekday. When `from` or `to` is a time expression (decision 13), `from` defaults to now and the answer is the hours and minutes between; a time that has passed is answered as passed, by how long | The questions people ask: how long until, which day is N days after, which weekday is a date (`from` alone), how long until a time today or tomorrow |
| 12 | The model is told | The tool's description: for every question whose answer is a calculation or a date, never in the head. The descriptions of the tools that take day expressions name the forms instead of `YYYY-MM-DD` | What the code models, the model is told |

## What it does

### The building block `internal/when`

`Day(expr string, now time.Time, loc *time.Location) (time.Time, error)`: trims, lowercases, then tries the forms of
decision 2 in turn. `Moment(expr, now, loc)`: `+Nm`/`+Nh` from `now`; else splits off a trailing `HH:MM`, reads the
rest as a day expression and joins them; with no rest, today's time, or tomorrow's when it is not after `now`.

**What it costs:** nothing outside the process.

**Errors:**

| What fails | What happens | Who learns of it |
|---|---|---|
| An expression that fits no form (also `MM-DD` like `02-30`) | no date | the caller's error: `day "<input>" not understood; allowed: …` in the turn's language; the tool passes it on, the model writes it again; the conversation logs the tool's error |

### The tools that take day expressions

The meal plan: `from`, `to` (`essensplan`, `essensplan_einkauf`) and `datum` (`essensplan_eintragen`) take a day
expression. The checks stay the tools' (no day before today when entering, at most 14 days). The answers keep naming
each day as weekday and `YYYY-MM-DD`, so the model and the person see which day was meant.

`reminder_set`: `at` takes a time expression besides `YYYY-MM-DD HH:MM` (also with `T` and seconds, as before);
`in_minutes` stays. `message_send`'s `at` (a message sent later) shares the parameter and its description, so it
takes the same. A time alone is the next such time (decision 5); a time with a day that has passed is refused as
past, as before.

### The calculator `calculate`

Parameters: `kind` (`expression` or `days`); `expression`; `from`, `to`, `add`.

Step by step: `expression`: the evaluator of decision 10; the answer is the expression and its
result (`230 * 17 / 100 = 39,1`). `days`: `from` and `to` through `when.Day`; the answer is the days between
(`2026-12-01 (Dienstag) bis 2026-12-24 (Donnerstag): 23 Tage, 3 Wochen und 2 Tage`), the day `add` days on, or the
weekday of `from`. With a time expression in `from` or `to`: both through `when.Moment` (`from` empty: now), the answer
the hours and minutes between (`jetzt (15:25) bis heute 18:00: 2 Stunden und 35 Minuten`); `to` before `from` is
answered as passed (`heute 14:15 ist seit 1 Stunde und 10 Minuten vorbei`); a time alone is the next such time
(decision 5), so `14:15` at 15:25 is tomorrow's. A time expression with `add` is an error.

**What it costs:** one tool call, no call outside the process; one model round of the turn.

**Errors:**

| What fails | What happens | Who learns of it |
|---|---|---|
| A sign that is not allowed, or an expression that does not parse | no result | the tool's error naming the expression and what is allowed |
| Division by zero, a result too large or not a number (`(-8) ** 0,5`), more than 500 characters | no result | the tool's error naming the expression and why |
| A day expression not understood | no result | the tool's error from `when` |
| `days` with both `to` and `add`, or a time expression with `add` | no result | the tool's error |

## Deliberately not

- **Units** (decision 13): a fixed factor (Kilometer in Meilen, Fahrenheit in Celsius) is an `expression` the model
  writes (`5 * 1.609`); the factor is what it knows reliably. Tassen in Gramm depends on the ingredient: no fixed
  arithmetic exists for code to own.
- **Holidays and named days** (decision 13): which holidays hold depends on the country and the region, and Home
  Assistant has them (the Holiday integration, a calendar), which the model reads with `calendar_events` where it is set
  up. A fixed day the model writes as `MM-DD` (`12-24`). Easter and the days that hang on it are not worked out here.

## Steps

1. **The building block** `internal/when`, `Day` and `Moment`. RC-01 to RC-07 Built 2026-12-02; the error is `when.Error`, its
   `Message` in the turn's language.
2. **The meal plan takes day expressions** (`internal/mealplan`, its tool descriptions). RC-08 Built 2026-12-02; a day entered
   twice under two names (`morgen` and its date) is refused as twice. The meal plan's eval
   `essensplan-einkaufen` runs again.
3. **`reminder_set` takes a time expression.** RC-09. Built 2026-12-02, with `message_send`'s `at`, which
   shares the parameter.
4. **The calculator `calculate`.** RC-10 to RC-15. Built 2026-12-02 (`internal/calc`), offered always, read-only.
5. **Evals:** "Wie viele Tage sind es noch bis Weihnachten?", "Was sind 17 Prozent von 230?", "Welcher Wochentag ist
   der 3. März?", "Wie lange ist es noch bis 18 Uhr?", "Erinner mich morgen um halb acht an den Müll".
   Built 2026-12-02: `rechnen-weihnachten`, `rechnen-prozent`, `rechnen-wochentag`, `rechnen-uhrzeit`,
   `erinnerung-morgen` (the reminder's due time checked by `message_for` with `day` and `time`); one run each with
   Gemini Flash Lite passed.

## Later

- The other tools with a day (decision 8), each when it is next changed.
- Easter and other movable days, if the evals show the need and the Holiday integration does not answer it.
