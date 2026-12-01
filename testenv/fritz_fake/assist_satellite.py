"""The phone line as Mira FRITZ!Box's: an assist satellite of its own device
("Telefonleitung"), without announcing or starting conversations (its
supported_features stay 0, as the real line's). It hears nothing itself: a
test sends the callee's words to Mira's conversation API with this device's
id, as the line would after mira_fritz.call answered."""

from __future__ import annotations

from typing import Any

from homeassistant.components.assist_satellite import AssistSatelliteConfiguration, AssistSatelliteEntity
from homeassistant.config_entries import ConfigEntry
from homeassistant.core import HomeAssistant
from homeassistant.helpers.device_registry import DeviceInfo
from homeassistant.helpers.entity_platform import AddConfigEntryEntitiesCallback

DOMAIN = "mira_fritz"


async def async_setup_entry(hass: HomeAssistant, entry: ConfigEntry, add: AddConfigEntryEntitiesCallback) -> None:
    add([FakeLine()])


class FakeLine(AssistSatelliteEntity):
    _attr_has_entity_name = True
    _attr_name = None
    _attr_unique_id = "fake_line"
    _attr_device_info = DeviceInfo(
        identifiers={(DOMAIN, "line")}, name="Telefonleitung", manufacturer="Mira (fake)", model="Phone line (fake)"
    )

    def async_get_configuration(self) -> AssistSatelliteConfiguration:
        return AssistSatelliteConfiguration(available_wake_words=[], active_wake_words=[], max_active_wake_words=1)

    async def async_set_configuration(self, config: AssistSatelliteConfiguration) -> None:
        return None

    def on_pipeline_event(self, event: Any) -> None:
        return None
