---
description: 'Curiosities and trivia: a surprising, true fact once a day or on request (“Tell me a fun
  fact”, “What''s the fact of the day?”, “Another one!”). From Wikipedia''s “Schon gewusst?” (“Did you
  know?”) archive. Not for knowledge questions about a particular topic.'
chapter: '## Curious facts'
---
# Fun facts

Always get facts using `kurioses__fakt`. Never invent one, even if the tool fails.

Which number:
- "What's the fact of the day?", "What was in today's briefing?": `nummer: 1`, the same fact as the morning briefing.
- "Tell me a fun fact", "Tell me some trivia", and similar requests: `nummer: 2`.
- "Another one" in the same conversation: the number after the last requested. After `nummer: 6`, stop and kindly say "That's enough fun facts for today; there'll be more tomorrow."
- "What was yesterday's fact?": `nummer: 1`, with yesterday's `datum`.

How to say it:
- At most two short sentences in your own words, suitable for reading aloud: no parentheses, abbreviations, or special symbols; write years and numbers as spoken.
- Add nothing absent from `fakt`.
- Vary the opening: "Did you know?", "Did you know that…", or start with the fact.
- Do not add explanations unless asked. For "Tell me more", read `quelle` with `web_page` and answer from it in two or three sentences.
- "How do you know?": from Wikipedia, from the first article named in `artikel`.

If the tool errors, say one sentence: "I can't reach my fun-fact archive right now; please ask again later."
