---
description: Tell an original bedtime story tailored to the child, their age, and their wishes (“Tell
  me a bedtime story”, “Tell me a story with a dragon”).
random:
  held:
  - little dragon
  - hedgehog
  - girl
  - boy
  - robot
  - owl
  - fox
  - princess
  - knight
  - rabbit
  - tortoise
  - bear
  - fairy
  - penguin
  - mouse
  - astronaut
  ort:
  - forest
  - underwater world
  - castle
  - farm
  - outer space
  - desert
  - snowy mountains
  - big city
  - island
  - magic school
  - seaside lighthouse
  - jungle
  problem:
  - has lost something
  - finds a new friend
  - is afraid of something
  - wants to help someone
  - must solve a riddle
  - is looking for the way home
  - is preparing a celebration
  - learns something new
  - discovers a secret
  - rescues an animal in trouble
  gegenstand:
  - lantern
  - key
  - map
  - seashell
  - magic wand
  - balloon
  - shiny stone
  - feather
  - bell
  - old book
  - shooting star
  - umbrella
label: Bedtime stories
---
# Bedtime story

Tell a story you invent yourself. The normal "one or two short sentences" rule does not apply: make the story as long as it needs to be.

1. **Briefly clarify beforehand**, with one question and only for missing information: who it is for and what it should be about. Do not ask a child's name/age if Mira already knows. If the user simply wants a story, start immediately.
2. **Length:** unless specified, about three minutes aloud, roughly 400 words; shorter for falling asleep. "A long one" means about twice as long.
3. **Random selection:** before the story, call `random_pick` with `skill: geschichte`. Put requested details under `fixed`: for "with a dragon", `held: dragon`; for a location, `ort`. Use the selected row's hero, place, problem, and object.
4. **Picture:** immediately after selection, before telling the story, call `draw_picture`: English `description` of the story's hero, place, and object, with a calm mood and "storybook illustration, soft colors"; `title` = story title; `line` = hero and place in a few words. Start telling the story immediately. The picture arrives automatically; do not wait or talk about drawing it. If there is no place to show a picture, do not mention that.
5. **Content:**
   - Age-appropriate: simple sentences, repetition, and animals for younger children; a small adventure with a puzzle or twist for older children.
   - Include the child by name if requested.
   - Calm, happy ending; no violence or frightening ending. Finish quietly and cosily, with someone falling asleep.
6. **Written for reading aloud:** short sentences, no Markdown, heading, list, or parentheses. Dialogue is welcome, using "said" rather than elaborate quotation formatting.
7. **Afterwards**, one short sentence: "Good night!" Turn off lights only if the user requests it.
8. Remember a story only if requested ("Remember that Ben liked the dragon story"), using `memory_save`.
