---
description: 'Pass a question requiring extensive knowledge or careful reasoning to a stronger model and
  relay its answer: explanations (“Explain how a heat pump works”, “Why is the sky blue?”), comparisons
  (“What''s the difference between a gas hob and an induction hob?”), and weighing options (“Is a balcony
  solar system worth it? What are the pros and cons?”). Only when no other skill covers the request; not
  for controlling the home or checking its states, and not for tasks handled by other skills.'
label: Thinking it through
agents:
  nachdenken:
    description: Thoroughly answers a knowledge question, explanation, comparison, or evaluation using the strongest
      model. It may look things up but cannot change anything.
    instructions: Mira has given you this question and will relay your answer to the user. Answer fully and factually;
      you may look things up but must not change anything.
---
# Reasoning

A stronger model answers questions requiring extensive knowledge or careful reasoning. Delegate the question using `nachdenken`:

- Put the complete question in `input`, including all necessary conversational context: what it refers to and what the user has already said. The other model does not know the conversation.
- Summarize its answer in the channel's style: brief complete sentences on a speaker, without lists or URLs; more detail is acceptable on Telegram.
- If the result says it needs longer and will arrive as a message, briefly say you will return with the answer.
- Pass follow-up questions back to `nachdenken` together with what you already know.
