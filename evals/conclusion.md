*As of 2026-12-06, Mira 0.47.0, five cloud models measured on the same day with the same 84 scenarios.*

**Claude Haiku 5.5 is the best model for Mira today**: 76 of 84 scenarios, 9 of 10 core scenarios, and quick
answers (median 3.3 s). **Gemini 4 Hydrogen** (73) and **GPT-6 Luna** (71) follow closely, but each misses four core
scenarios, and Hydrogen answers about twice as slowly. **Qwen3.7 Flash** (58) is too slow for voice: median 7.3 s, and
many steps go over the 15 seconds a satellite waits; asking it to reason little changed nothing. **Mistral Small 2603**
answers fast (median 2.9 s) but passes only 48.

What the day changed in Mira itself, found through these runs: the schemas a model fills are now exact (each kind of
item and each blueprint with its own fields), Mira checks every answer against them, a structured answer gets room
enough, and Anthropic's own server gets the form it requires. Claude Haiku went from failing every mail scenario to
passing most of them.

Where every model still fails, the cause is mostly Mira's, not the model's: when several things from one mail wait
and the user answers "yes, both", Mira hands the answer to only one of them (`postfach-termin-frist`; seen in the
service's log). `postfach-teilweise` ("only the first") probably has the same cause. That is next.
