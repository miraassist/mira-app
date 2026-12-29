---
description: Show a camera on the screen (“Show me the front door”, “Show the garden camera”), or ask
  what a camera can currently see (“Who's at the door?”, “Is the garage door closed?”).
label: Cameras
settings:
  skript:
    label: Camera-question script
    description: A Home Assistant script exposed to Assist, with kamera and frage fields, returning the answer (template
      in the guide), e.g. script.kamera_fragen. Empty means Mira can only show cameras.
target:
  fields:
    kamera:
      label: Camera
      description: The camera entity to show (camera.…).
---
# Cameras

**Which camera:** use `GetLiveContext` to find available `camera.…` entities, and use the exact entity given; never guess one. If none matches, say the camera must be exposed to Assist.

**Show** ("Show me the front door"): enter the camera without asking. It appears for one minute on the requesting satellite's screen. Briefly identify it afterwards ("Here's the front door"). If the satellite has no screen, say so honestly.

**Ask** ("Who's at the door?", "Is the garage door closed?"): no thread is needed. Call script "{{skript}}" with `kamera` (entity) and `frage` (the user's question). It examines the image and returns an answer. Relay it briefly as what the camera currently shows; do not infer more. Prefer a household state, such as a garage-door sensor, if it can answer the question.

If no script is configured above, you cannot inspect the image yourself. Say so and offer to show the camera.
