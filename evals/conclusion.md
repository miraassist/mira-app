*As of 2026-12-29: seven cloud models measured with the same 84 scenarios, five of them on 2026-12-06 and 07 (Mira
0.47.0 and the changes of 0.48.0), Qwen4 35B since 2026-12-12 (Mira 0.49.1) and Mistral 5 Nano on 2026-12-29 (0.58.0),
both with newer scenarios on top.*

**Qwen4 35B is the best model for Mira today**: 91 of 96 scenarios, all 10 core scenarios, and the quickest answers
(median 2.1 s). Of the 84 scenarios all seven share it passes 81. What it still misses: entering two appointments from
one mail after a "yes, both", and a to-do with a due date most of the time.

**Claude Haiku 5.5** is next with 78 of 84 scenarios, 9 of 10 core scenarios, and quick answers (median 3.2 s).
**Gemini 4 Hydrogen** (75) and **GPT-6 Luna** (71) follow, but each misses four core scenarios, and Hydrogen answers
about twice as slowly. **Qwen3.7 Flash** (60) is too slow for voice: median 7.2 s, and many steps go over the 15 seconds
a satellite waits; asking it to reason little changed nothing. **Mistral Small 2603** answers fast (median 2.9 s) but
passes only 49.

**Mistral 5 Nano**, measured on 2026-12-29 with Mira 0.58.0, passes 110 of 118 scenarios and 9 of 10 core scenarios,
with a median answer of 3.5 s. Of the shared 84 it passes 76, far more than Mistral Small. Calendar entries,
shopping, cooking, the weather and routines work well. Its weak spot is the mail: after a "yes" to a deadline it asks
which list to use and enters nothing, after "only the first" it often asks once more, and two entries at once can take
it over the 15 seconds. When asked to set up a task, it sometimes says it is taking care of it without asking for the
confirmation it needs.

What the first runs, on 2026-12-06 and 07, changed in Mira itself: the schemas a model fills are now exact (each kind of
item and each blueprint with its own fields), Mira checks every answer against them, a structured answer gets room
enough, and Anthropic's own server gets the form it requires. Claude Haiku went from failing every mail scenario to
passing most of them.

Where every model failed, the cause was Mira's: when several things from one mail waited and the user answered
"yes, both", Mira handed the answer to only one of them. Fixed on 2026-12-07 (the answer now stays where the question
was), as was a schema that wanted a mail's date proposals as one text where GPT-6 Luna wrote a list: now
`postfach-termin-frist` passes with Haiku, Hydrogen and Qwen3.7 Flash. Mistral Small now reads those mails too (the reading has
its own field descriptions since 2026-12-07), but in the conversation it confirms the wrong things and says an
appointment is entered that is not. For "only the first", Mira now lists the waiting appointments in the mail's order:
Haiku, Hydrogen and Luna take the right one (Hydrogen enters it, the other two ask once more), Mistral Small still
takes the last. Qwen3.7 Flash uses up the 4096 tokens of a structured answer before it writes one.
