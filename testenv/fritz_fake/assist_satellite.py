"""The phone line as Mira FRITZ!Box 0.6.0's: an assist satellite of the device "Phone for Assist", without
announcing or starting conversations (its supported_features stay 0, as the real line's). It hears nothing itself:
a test sends the callee's words to Mira's conversation API with the call's conversation_id and this device's id."""

from __future__ import annotations

from typing import Any

from homeassistant.components.assist_satellite import AssistSatelliteConfiguration, AssistSatelliteEntity
from homeassistant.config_entries import ConfigEntry
from homeassistant.core import HomeAssistant
from homeassistant.helpers.entity_platform import AddConfigEntryEntitiesCallback

from .line import LINE_DEVICE


async def async_setup_entry(hass: HomeAssistant, entry: ConfigEntry, add: AddConfigEntryEntitiesCallback) -> None:
    add([FakeLine(entry)])


class FakeLine(AssistSatelliteEntity):
    _attr_has_entity_name = True
    _attr_name = None
    _attr_device_info = LINE_DEVICE

    def __init__(self, entry: ConfigEntry) -> None:
        self._attr_unique_id = f"{entry.entry_id}_line"

    def async_get_configuration(self) -> AssistSatelliteConfiguration:
        return AssistSatelliteConfiguration(available_wake_words=[], active_wake_words=[], max_active_wake_words=1)

    async def async_set_configuration(self, config: AssistSatelliteConfiguration) -> None:
        return None

    def on_pipeline_event(self, event: Any) -> None:
        return None
