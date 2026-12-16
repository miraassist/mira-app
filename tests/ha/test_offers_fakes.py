"""The offer sensors of testenv/lidl_fake and testenv/aldi_fake (docs/spec/fake-devices.md, step 18; FG-50 and
FG-51), mounted under the integrations' domains: the unique ids of the real integrations, and Lidl's days following
the week."""

from __future__ import annotations

from datetime import datetime
from pathlib import Path

import pytest
from homeassistant.core import HomeAssistant
from homeassistant.helpers import entity_registry as er
from homeassistant.setup import async_setup_component
from homeassistant.util import dt as dt_util
from pytest_homeassistant_custom_component.common import async_fire_time_changed

import custom_components
from tests.ha.settle import settle

TESTENV = Path(__file__).resolve().parents[2] / "testenv"


@pytest.fixture
async def offers(hass: HomeAssistant, tmp_path, monkeypatch, freezer):
    # A Wednesday: this week is 14 to 20 December.
    freezer.move_to(dt_util.as_utc(datetime(2026, 12, 16, 9, 0, tzinfo=dt_util.get_default_time_zone())))
    custom = tmp_path / "custom"
    custom.mkdir()
    (custom / "lidl").symlink_to(TESTENV / "lidl_fake")
    (custom / "aldi").symlink_to(TESTENV / "aldi_fake")
    monkeypatch.setattr(custom_components, "__path__", [*custom_components.__path__, str(custom)])
    hass.data.pop("custom_components", None)
    assert await async_setup_component(hass, "lidl", {"lidl": {}})
    assert await async_setup_component(hass, "aldi", {"aldi": {}})
    await hass.async_block_till_done()
    await settle(hass)


def by_unique_id(hass: HomeAssistant, platform: str) -> dict[str, list]:
    reg = er.async_get(hass)
    out = {}
    for e in reg.entities.values():
        if e.platform == platform:
            out[e.unique_id] = hass.states.get(e.entity_id).attributes.get("discounts")
    return out


async def test_FG50_the_offer_sensors_have_the_unique_ids_of_the_real_integrations(hass, offers):
    lidl = by_unique_id(hass, "lidl")
    assert set(lidl) == {"lidl_DE0001", "lidl_DE0001_preview", "lidl_DE_available_coupons"}
    assert [(d["title"], d["start_date"], d["end_date"]) for d in lidl["lidl_DE0001"]] == [
        ("Lavazza Ganze Bohnen", "2026-12-16", "2026-12-19"),
        ("Milka I Love Milka", "2026-12-14", "2026-12-19"),
    ]
    assert [(d["title"], d["start_date"]) for d in lidl["lidl_DE0001_preview"]] == [
        ("Danone Actimel", "2026-12-17"),
        ("Jacobs Krönung", "2026-12-21"),
    ]
    aldi = by_unique_id(hass, "aldi")
    assert set(aldi) == {
        "aldi_sued_both_current",
        "aldi_sued_both_next",
        "aldi_sued_both_preview",
        "aldi_nord_both_current",
    }
    assert [d["product"] for d in aldi["aldi_sued_both_next"]] == ["Bananen", "Äpfel Braeburn", "MOREEN Kaffeepads"]
    assert aldi["aldi_sued_both_preview"] == []


async def test_FG51_lidls_days_follow_the_week(hass, offers, freezer):
    # Next Monday just after midnight the sensor is written anew with that week's days.
    freezer.move_to(dt_util.as_utc(datetime(2026, 12, 21, 0, 0, 5, tzinfo=dt_util.get_default_time_zone())))
    async_fire_time_changed(hass)
    await settle(hass)
    lidl = by_unique_id(hass, "lidl")
    assert [d["start_date"] for d in lidl["lidl_DE0001"]] == ["2026-12-23", "2026-12-21"]
    assert [d["start_date"] for d in lidl["lidl_DE0001_preview"]] == ["2026-12-24", "2026-12-28"]
