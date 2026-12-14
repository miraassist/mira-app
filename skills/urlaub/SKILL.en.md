---
description: 'Simulate someone being home while everyone is away: lights switch on and off at different
  times in the evening (“Make it look like someone''s home while we''re away”, “Set up vacation mode”).
  This creates a Home Assistant automation.'
label: Holiday mode
target:
  fields:
    lichter:
      description: Lights to switch on/off, using household entities (ID or name); two to five in rooms visible
        from outside.
    zeitfenster:
      description: Evening operating window, e.g. 18:00–23:00.
    abwesend:
      description: How to detect nobody home, e.g. all people away or a vacation-switch entity.
---
# Set up vacation mode

The request becomes a Home Assistant automation: during the evening time window, while nobody is home, a random light switches on/off about every 30 minutes with a random pause of a few minutes. All lights turn off at the end. No messages are sent.

- Suggest two or three externally visible lights—living room, kitchen, hall—from household entities instead of asking. The user may change them.
- If no window is given, use 18:00–23:00 and state it in the proposal.
- The automation checks absence itself: all people away, or an existing vacation switch explicitly named by the user.
- State which lights will switch and when in the proposal.
