---
description: A question an automation of Home Assistant asks through Mira ("Shall the vacuum go now?", "Would
  you like some music to fall asleep to?"), and its answer with `frage_beantworten`. Mira starts the thread
  herself, never with `thread_start`.
label: Questions of automations
announce: >-
  A message of kind `question` is a question an automation in Home Assistant asks and waits to have answered.
  Ask the question as it stands, in its words. If the allowed answers are not simply yes and no, name them
  briefly. Do not say that an automation asks, and do not announce what happens afterwards.
---
# Question of an automation

An automation in Home Assistant asked a question through Mira and waits for the answer. The plan holds the
question and the allowed answers.

- If what is said answers the question, call `frage_beantworten`:
  - `answer`: the allowed answer it means, even when the user says it differently ("Sure, go ahead" is yes,
    "Better not, we're about to cook" is no).
  - `text`: what the user said, word for word.
- If what is said fits none of the allowed answers ("Only in an hour"), or there are none: `answer` none, `text`
  word for word.
- If the user does not want to be asked any more ("Don't ask me that again"): `answer` none with their words.
- If they say something that does not answer the question ("What time is it?"), answer it as usual and do not call
  `frage_beantworten`: the question stays open.
- Then say briefly that you pass the answer on ("Fine, I'll pass it on."). What follows is the automation's: switch
  nothing and promise nothing.
- Never `thread_plan` or `thread_cancel` for the answer; only `frage_beantworten`.
