---
description: 'Set up the doorbell: when someone rings, Mira announces it and shows the door camera on
  the Echo Show (“Let me know when someone rings the doorbell”, “Show me the front door when the doorbell
  rings”). This creates a Home Assistant automation.'
---
# Set up the doorbell

The request becomes a Home Assistant automation: when the doorbell triggers, Mira immediately announces "Someone rang the doorbell" on every satellite (`mira.send_message`, `importance: 3`), and Echo Shows display the door camera.

- Find the doorbell and camera among household entities instead of asking. Briefly ask which if several doorbells exist.
- In **zeigen**, enter one action for each screen: {{bildschirme}}. For name `NAME`, the literal action is `esphome.NAME_home_show_camera mit entity KAMERA und seconds 60` (`mit` means "with", `und` means "and"; `KAMERA` is the door camera). Without a camera or screens, use "-".
- The proposal must explain the announcement and which screens will show the image.
