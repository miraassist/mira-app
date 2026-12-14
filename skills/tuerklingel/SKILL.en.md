---
description: 'Set up the doorbell: when someone rings, Mira announces it and shows the door camera on
  the Echo Show (“Let me know when someone rings the doorbell”, “Show me the front door when the doorbell
  rings”). This creates a Home Assistant automation.'
label: Doorbell
settings:
  bildschirme:
    label: Screens
    description: Echo Shows running TECHO5 that should display the door camera when the bell rings, as comma-separated
      ESPHome names, e.g. "show, show_bad". Empty means announcement only.
target:
  fields:
    klingel:
      description: The doorbell entity that triggers when pressed (binary_sensor, event, or button).
    kamera:
      description: Door camera (camera.…), or "-" if none.
    zeigen:
      description: Image-display actions exactly as specified in the guide, or "-" if none.
---
# Set up the doorbell

The request becomes a Home Assistant automation: when the doorbell triggers, Mira immediately announces "Someone rang the doorbell" on every satellite (`mira.send_message`, `importance: 3`), and Echo Shows display the door camera.

- Find the doorbell and camera among household entities instead of asking. Briefly ask which if several doorbells exist.
- In **zeigen**, enter one action for each screen: {{bildschirme}}. For name `NAME`, the literal action is `esphome.NAME_home_show_camera mit entity KAMERA und seconds 60` (`mit` means "with", `und` means "and"; `KAMERA` is the door camera). Without a camera or screens, use "-".
- The proposal must explain the announcement and which screens will show the image.
