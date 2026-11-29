"""Which assistant and wake word, the sleep timer and the sleep sounds. The
sounds play on the device itself, not on its speaker: a test sees whether
something turned them off."""

from __future__ import annotations

from homeassistant.components.assist_pipeline.select import AssistPipelineSelect
from homeassistant.components.select import SelectEntity
from homeassistant.config_entries import ConfigEntry
from homeassistant.core import HomeAssistant
from homeassistant.helpers.entity_platform import AddConfigEntryEntitiesCallback

from .const import DOMAIN
from .entity import FakeEntity, present

NOISE = ["None", "White", "Pink", "Brown", "Rain", "Ocean", "Brook", "Wind", "Fire", "Crickets", "Fan", "Cabin"]
# "assistent" is Home Assistant's own select of a satellite's pipeline, as an
# ESPHome satellite has it (docs/spec/fake-devices.md, step 14).
SELECTS = {
    "aktivierungswort": ("Aktivierungswort", ["Okay Nabu", "Hey Jarvis", "Alexa"], "Okay Nabu"),
    "sleep_timer": ("Sleep timer", ["Off", "15 minutes", "30 minutes", "45 minutes", "1 hour", "1 hour 30 minutes", "2 hours"], "Off"),
    "playback_white_noise_layer_1": ("playback White noise layer 1", NOISE, "None"),
    "playback_white_noise_layer_2": ("playback White noise layer 2", NOISE, "None"),
}


async def async_setup_entry(hass: HomeAssistant, entry: ConfigEntry, add: AddConfigEntryEntitiesCallback) -> None:
    add(FakeSelect(dev, suffix, *spec) for dev, suffix, spec in present(entry, "select", SELECTS))
    add(FakePipelineSelect(hass, dev) for dev, _, _ in present(entry, "select", {"assistent": None}))


class FakePipelineSelect(FakeEntity, AssistPipelineSelect):
    """The satellite's "Assistant": Home Assistant's pipeline select, its
    options the pipelines, its translation key "pipeline"; the satellite
    runs the pipeline it names."""

    def __init__(self, hass: HomeAssistant, dev) -> None:
        AssistPipelineSelect.__init__(self, hass, DOMAIN, dev.node)
        # The fake's own ids and name, as before.
        FakeEntity.__init__(self, dev, "select", "assistent", "Assistent")

    async def async_added_to_hass(self) -> None:
        # Both: the fake's listener and the pipelines' (FakeEntity does not
        # call on).
        await FakeEntity.async_added_to_hass(self)
        await AssistPipelineSelect.async_added_to_hass(self)

    async def async_select_option(self, option: str) -> None:
        self.dev.record("select", select="assistent", option=option)
        await AssistPipelineSelect.async_select_option(self, option)


class FakeSelect(FakeEntity, SelectEntity):
    def __init__(self, dev, suffix: str, name: str, options: list[str], initial: str) -> None:
        super().__init__(dev, "select", suffix, name)
        self._suffix = suffix
        self._attr_options = options
        self._attr_current_option = initial

    async def async_select_option(self, option: str) -> None:
        self.dev.record("select", select=self._suffix, option=option)
        self._attr_current_option = option
        self.async_write_ha_state()
