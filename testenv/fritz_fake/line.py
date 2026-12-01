"""What the line's entities share: its device, and the calls' event entity once it is added."""

from __future__ import annotations

from homeassistant.helpers.device_registry import DeviceInfo

DOMAIN = "mira_fritz"
LINE_DEVICE = DeviceInfo(
    identifiers={(DOMAIN, "line")}, name="Phone for Assist", manufacturer="Mira (fake)", model="Phone line (fake)"
)
