"""The line's calls, as Mira FRITZ!Box 0.6.0's event entity "Calls" (unique id <entry_id>_line-calls): event type
call_ended with call_id, direction, reason and seconds, exactly once per call dialed or taken."""

from __future__ import annotations

from homeassistant.components.event import EventEntity
from homeassistant.config_entries import ConfigEntry
from homeassistant.core import HomeAssistant, callback
from homeassistant.helpers.entity_platform import AddConfigEntryEntitiesCallback

from .line import DOMAIN, LINE_DEVICE


async def async_setup_entry(hass: HomeAssistant, entry: ConfigEntry, add: AddConfigEntryEntitiesCallback) -> None:
    entity = FakeCalls(entry)
    hass.data[DOMAIN].calls_entity = entity
    add([entity])


class FakeCalls(EventEntity):
    _attr_has_entity_name = True
    _attr_name = "Calls"
    _attr_event_types = ("call_ended",)
    _attr_device_info = LINE_DEVICE

    def __init__(self, entry: ConfigEntry) -> None:
        self._attr_unique_id = f"{entry.entry_id}_line-calls"

    @callback
    def ended(self, call_id: str, direction: str, reason: str, seconds: int) -> None:
        self._trigger_event(
            "call_ended", {"call_id": call_id, "direction": direction, "reason": reason, "seconds": seconds}
        )
        self.async_write_ha_state()
