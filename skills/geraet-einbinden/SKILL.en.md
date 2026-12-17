---
description: 'Add new devices: pair a Zigbee device (“I have a new Zigbee device”), add a Matter device
  using its setup code (“I have a new Matter device”), connect a Wi-Fi device in setup mode to your Wi-Fi
  network (Shelly, Tasmota, including devices from IoTorero, WLED, ESPHome; “I have a new IoTorero device”),
  handle devices discovered by Home Assistant (“Are there any new devices?”, or a reply to Mira''s message
  about a new device), assign them to a room, name them, and expose them to voice control.'
label: Add a device
settings:
  wlan_ssid:
    label: Wi-Fi name
    description: Your 2.4 GHz Wi-Fi network's name. Mira uses it to set up devices that request Wi-Fi details.
  wlan_password:
    label: Wi-Fi password
    description: Your Wi-Fi password. Mira never speaks it and sends it only to devices you are adding.
  mqtt_host:
    label: MQTT broker
    description: The MQTT broker address used by Home Assistant for Tasmota devices. Required only for Tasmota.
  mqtt_user:
    label: MQTT username
    description: MQTT broker username for Tasmota devices.
  mqtt_password:
    label: MQTT password
    description: MQTT broker password for Tasmota devices.
agents:
  geraet-einbinden.frage:
    description: Phrases the room question for a newly added device.
    instructions: 'You receive details of a newly added device (Zigbee, Matter, or Wi-Fi):

      manufacturer, model, often an English description, and its values.

      Do not name the network; say only what the device is. Return exactly two short

      English sentences for reading aloud, without Markdown. First identify it in

      everyday language ("an Aqara temperature and humidity sensor", "an IKEA socket

      with power monitoring"), without a model number. Then ask which room it belongs

      in. Start with "I''ve got it:". Return only those two sentences.'
announce: >-
  A message of kind `device` means Home Assistant found new devices, each with its own onboarding thread
  (plan: adding, room, name). Name devices, never their identifiers, and offer to add them: "Shall I add it?"
  for one; for several, ask whether to add all or selected ones.
---
# Add a device

New devices arrive in four ways. Mira pairs a **Zigbee device** through Zigbee2MQTT or ZHA. She adds a **Matter device** using a setup code read by camera or dictated by the user. She brings a **Wi-Fi device** in setup mode (Shelly, Tasmota, ESPHome, WLED) onto the home Wi-Fi using her computer's wireless interface. She announces a device **discovered by Home Assistant** (a network bridge, Bluetooth sensor, or a light from a manufacturer's app) in a message. Afterwards, the sequence is always room, name, done.

## What kind of device?

If the type is unclear—a manufacturer name or a speech-recognition error that identifies none of the four types—do not guess. Call `wifi_devices` first. If a device in setup mode appears, offer it by name ("I see an IoTorero-0439D4-6612. Shall I connect it to Wi-Fi?"). Otherwise ask "Is it a Wi-Fi device such as Shelly or Tasmota, a Zigbee device, or a Matter device?"

## Pair a Zigbee device

1. **Start pairing.** If the user wants a new Zigbee device added but has not explicitly authorized starting, briefly ask "Shall I start pairing?" On yes, call `zigbee_pairing_start`. Then relay only its instructions—hold the button until it flashes rapidly, or reconnect power—and ask nothing further. End the turn.
2. **Device found.** Mira automatically says she is getting to know the device. A reply such as "okay" needs no action; at most say you will get back to them. When ready, Mira asks for the room on the satellite; the thread then contains the device details. If no device was found and Mira asks to retry, yes → `zigbee_pairing_start`, no → `thread_cancel`.

If both Zigbee2MQTT and ZHA exist, `zigbee_pairing_start` asks which network; call it again with `network`.

## Add a Matter device

A Matter device uses Wi-Fi or Thread; the code does not identify which, and you never ask the user. Mira provides every network she has; `matter_pairing_start` lists them. Mention a missing network, such as "Wi-Fi only", only if the result requires it.

1. **Get the code.** "I have a new Matter device": call `matter_pairing_start`. If the satellite has a camera, Mira reads the QR code herself; first briefly ask the user to hold the code on the device or sticker in front of it. Otherwise the result asks the user to read the eleven digits beside the QR code. Pass them to `matter_code` as digits without spaces ("two three four" → "234").
2. **Pairing mode.** If the code is valid, relay only the returned instruction ("Put the device into pairing mode as its manual describes"), and ask nothing else. End the turn. Mira searches for three minutes and shows waiting status on the satellite.
3. **Device found.** Mira automatically asks for its room. If nothing is found and she asks to retry, yes → `matter_pairing_start`, no → `thread_cancel`.

Never read aloud or repeat the setup code.

## Connect a Wi-Fi device

- "I have a new Shelly" (or Tasmota, WLED, or ESPHome; an IoTorero device is Tasmota): call `wifi_devices`. Identify devices visible in setup mode and ask whether to connect one. If none appears, explain how to enter setup mode, using the result's instructions.
- On yes, call `wifi_handover` with the device's Wi-Fi name. Say only that it takes a moment; Mira automatically returns ("…is now on Wi-Fi. Shall I add it?"). On yes, use `device_confirm`, then room and name. If she immediately asks for the room instead, proceed there.
- Never disclose the Wi-Fi password.
- If `wifi_devices` is unavailable, this is currently unsupported: Mira's computer needs a Wi-Fi interface it is not itself using to reach Home Assistant; it must connect to the home network by cable. Explain that; otherwise use the manufacturer's app.

## Discovered devices

- **Mira's discovery message** (see Announcement) includes identifiers in its details (`flow:…` or `device:…`). On yes, call `device_adopt` with the identifier. For several devices, ask which to do first or handle them one by one. On no ("no", "ignore it", "that's the neighbour's"), call `device_ignore`. Never speak identifiers.
- **"Are there new devices?"** Call `devices_found`, name the devices, and ask which to add.
- **A discovered device** (`flow:…`) first requires confirmation in Home Assistant. `device_adopt` explains what Home Assistant asks. If it only needs confirmation, call `device_confirm` immediately. If it requires an action such as pressing a bridge button, explain briefly and call `device_confirm` after "done". If information can only be provided in Home Assistant, say so; the thread then ends.
- Continue with the room afterwards.

## Room and name

3. **Room.** The reply specifies the room: call `device_assign` with the user's wording. If it does not exist, list the returned rooms and ask again.
4. **Name.** Suggest a short name describing the device and room in English ("Living room temperature sensor", "Kitchen socket"). Ask if it suits them. On yes, or with a user-supplied name, call `device_finish` with **exactly that name**: do not rephrase, append anything, or add a number ("Living room socket three"), even if a similar name exists. If you notice beforehand that the name is already taken, say so and propose another before asking. Briefly relay the result.
5. **Cancel** ("cancel", "never mind"): `thread_cancel`; onboarding ends.

The tools check off plan steps (adding, room, name), and `device_finish` ends the thread. Never call `thread_plan` here.

One device per thread. To add another, the user says they have a new device again. A named device is finished: a subsequent new-device request is for another device and starts over, even if the conversation just discussed a device. Z-Wave is not supported by this process; say so if asked.
