*As of 2026-12-07, Mira 0.47.0, five cloud models measured on the same day with the same 84 scenarios.*

**Claude Haiku 5.5 is the best model for Mira today**: 77 of 84 scenarios, 9 of 10 core scenarios, and quick
answers (median 3.3 s). **Gemini 4 Hydrogen** (74) and **GPT-6 Luna** (71) follow closely, but each misses four core
scenarios, and Hydrogen answers about twice as slowly. **Qwen3.7 Flash** (58) is too slow for voice: median 7.3 s, and
many steps go over the 15 seconds a satellite waits; asking it to reason little changed nothing. **Mistral Small 2603**
answers fast (median 2.9 s) but passes only 48.

What the day changed in Mira itself, found through these runs: the schemas a model fills are now exact (each kind of
item and each blueprint with its own fields), Mira checks every answer against them, a structured answer gets room
enough, and Anthropic's own server gets the form it requires. Claude Haiku went from failing every mail scenario to
passing most of them.

Where every model failed, the cause was Mira's: when several things from one mail waited and the user answered
"yes, both", Mira handed the answer to only one of them. Fixed on 2026-12-07 (the answer now stays where the question
was): `postfach-termin-frist` passes 3 of 3 with Haiku. Two causes remain, both Mira's too: GPT-6 Luna writes a mail's
date proposals as a list where Mira expects one per line, and the mail stays unread; and for "only the first" Mira
shows the waiting appointments newest first, so the models take the last one of the mail. Qwen fails earlier: it uses
up the 4096 tokens of a structured answer before it writes one.
