"""Fixtures for the tests of the fake devices in testenv, in a Home Assistant
of pytest-homeassistant (docs/spec/fake-devices.md)."""

from pathlib import Path

import pytest
from homeassistant.setup import async_setup_component


@pytest.fixture(autouse=True)
async def setup_core(hass):
    """Load the core; custom_components/ (the fakes are linked in by the tests) is
    enabled by pytest-homeassistant's hass fixture."""
    # The config dir (tests/testing_config) does not come with the plugin; text to speech writes its cache there.
    Path(hass.config.config_dir).mkdir(exist_ok=True)
    assert await async_setup_component(hass, "homeassistant", {})
    yield
