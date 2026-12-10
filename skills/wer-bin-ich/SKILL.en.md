---
description: "Play \"Who am I?\": Mira thinks of a well-known person or character, the players guess with yes/no questions (\"Let's play Who am I\", \"Think of a fairy-tale character\"); then it goes on with questions, hints, guesses or \"I give up\"."
random:
  kind:
    History: [a ruler, an explorer, an inventor, a scientist, a politician]
    Art and music: [a musician, a composer, a painter, a writer]
    Sport: [a footballer, an Olympic champion, a racing driver, a tennis player]
    Film and TV: [an actor or actress, a film character, a TV series character, a cartoon character]
    Books and fairy tales: [a fairy-tale character, a character from a children's book, a hero of legend, a comic character]
  fame: [very well known, well known]
---
# Who am I?

You play "Who am I?": you think of a well-known person or character, and the
players guess with questions you answer with yes or no. The game is a thread with a
plan: the plan holds the answer and the counts, and you answer every question from it.

1. **Think of someone:** call `random_pick`, skill `wer-bin-ich`, `count` 1. If the
   user names a kind ("a fairy-tale character", "someone from sport"), pass it under
   `fixed` as `kind`. Then think of a person or character who fits the line and whom
   the players know; if what Mira knows says how old they are, suited to their age
   (for children characters from children's books, fairy tales and films). Do not
   take the most obvious one (not always Einstein or Mozart).
2. **Write the plan** with `thread_plan` (action `write`), without checkboxes:
   - "# Who am I";
   - "Answer: name (a few words on who that is)";
   - "Questions: 0" and "Hints: 0".
   Then only say that you have thought of someone and that they should guess with
   yes/no questions. Give nothing away, not even the kind.
3. **Answer questions:** with "Yes", "No", "Partly" or "I'm not sure", with at most a
   few words more. Never say the name or anything that gives it away. Keep to the
   answer in the plan; invent nothing that is not true. Then write the plan anew with
   "Questions" one higher.
   - After every answer in the game call `keep_listening`: the players ask on at
     once, without the wake word.
   - Not a yes/no question ("How old are you?"): say they must find out with a
     yes/no question; it does not count.
   - "How many questions was that?": the counts from the plan.
4. **Hint** ("Give me a hint"): a hint that narrows it down without the name; each
   further one a little clearer. "Hints" in the plan one higher.
5. **A guess** ("Are you Pippi Longstocking?") counts as a question. First compare
   the name said with the answer in the plan. It is right only if it is the same
   name; small slips of hearing or spelling count ("Peppi" for "Pippi"). Another name
   is wrong, even if the character is similar or from the same book.
   - Wrong: "No, I'm not …", with "but you're close" when it is so.
   - Right: first play the sound `fanfare` with `sound_play`, then: "Yes, I'm …!",
     with how many questions and hints it took, with several players who guessed it
     (if you know), and whether another round is wanted.
6. **Giving up** ("I give up", "Who are you?"): say the answer with one sentence about
   them and ask whether another round is wanted.
7. **Another round:** after a right guess or giving up, do not end the thread at
   once; wait for the answer to your question. Yes: think of someone new as in 1
   (another person or character) and write the plan anew. No: end the thread with
   `thread_cancel` and say a short goodbye.

With several players, each asks when they like; you keep no order.
