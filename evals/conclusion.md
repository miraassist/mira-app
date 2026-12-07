*As of 2026-12-07, Mira 0.47.0, five cloud models measured on the same day with the same 84 scenarios.*

**Claude Haiku 5.5 is the best model for Mira today**: 78 of 84 scenarios, 9 of 10 core scenarios, and quick
answers (median 3.3 s). **Gemini 4 Hydrogen** (75) and **GPT-6 Luna** (71) follow closely, but each misses four core
scenarios, and Hydrogen answers about twice as slowly. **Qwen3.7 Flash** (59) is too slow for voice: median 7.3 s, and
many steps go over the 15 seconds a satellite waits; asking it to reason little changed nothing. **Mistral Small 2603**
answers fast (median 2.9 s) but passes only 49.

What the day changed in Mira itself, found through these runs: the schemas a model fills are now exact (each kind of
item and each blueprint with its own fields), Mira checks every answer against them, a structured answer gets room
enough, and Anthropic's own server gets the form it requires. Claude Haiku went from failing every mail scenario to
passing most of them.

Where every model failed, the cause was Mira's: when several things from one mail waited and the user answered
"yes, both", Mira handed the answer to only one of them. Fixed on 2026-12-07 (the answer now stays where the question
was), as was a schema that wanted a mail's date proposals as one text where GPT-6 Luna wrote a list: now
`postfach-termin-frist` passes with Haiku, Hydrogen and Qwen. Mistral Small now reads those mails too (the reading has its own
field descriptions since 2026-12-07), but in the conversation it confirms the wrong things and says an appointment is
entered that is not; For "only the first", Mira now lists the waiting appointments in the
mail's order (2026-12-07): Haiku, Hydrogen and Luna take the right one (Hydrogen enters it, the other two ask once
more), Mistral still takes the last. Qwen uses up the 4096 tokens of a structured answer before it
writes one.
