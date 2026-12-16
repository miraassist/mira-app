"""Lidl's offer sensors as Lidl Weekly Offers 1.3.1 makes them (unique ids `lidl_<store>` and
`lidl_<store>_preview`, the offers in the attribute `discounts`), with fixed offers whose days follow the week:
this week Lavazza (Wednesday to Saturday) and Milka (Monday to Saturday); in the preview Actimel (Thursday to
Saturday) and Jacobs Krönung (next Monday to Saturday). A coupon sensor of the account, which the skill must not
read, holds a coffee too. The days are worked out on each read, and the state is written anew every midnight."""

from __future__ import annotations

from datetime import date, datetime, timedelta
from typing import Any

from homeassistant.components.sensor import SensorEntity
from homeassistant.config_entries import ConfigEntry
from homeassistant.core import HomeAssistant, callback
from homeassistant.helpers.entity_platform import AddConfigEntryEntitiesCallback
from homeassistant.helpers.event import async_track_time_change
from homeassistant.util import dt as dt_util

STORE = "DE0001"


def _offer(oid: str, title: str, brand: str | None, price: str, old: str, normal: str, unit: str, packaging: str,
           start: date, end: date) -> dict[str, Any]:
    return {"id": oid, "title": title, "brand": brand, "category": "Store", "image_url": "", "start_date": start.isoformat(),
            "end_date": end.isoformat(), "price": price, "old_price": old, "discount": "-30%¹⁾",
            "packaging": f"{packaging}\nNormalpreis: {normal}\n{unit}", "price_per_unit": unit}


def offers(today: date, preview: bool) -> list[dict[str, Any]]:
    mon = today - timedelta(days=today.weekday())
    if preview:
        return [
            _offer("fake-actimel", "Danone Actimel", None, "2.99 €", "5.89 €", "3.33", "1 kg = 2.49", "Je 12x 100 g",
                   mon + timedelta(days=3), mon + timedelta(days=5)),
            _offer("fake-jacobs", "Jacobs Krönung", "JACOBS", "4.99 €", "7.49 €", "6.99", "1 kg = 9.98", "Je 500 g",
                   mon + timedelta(days=7), mon + timedelta(days=12)),
        ]
    return [
        _offer("fake-lavazza", "Lavazza Ganze Bohnen", "LAVAZZA", "9.89 €", "19.99 €", "12.88", "1 kg = 9.89", "Je 1 kg",
               mon + timedelta(days=2), mon + timedelta(days=5)),
        _offer("fake-milka", "Milka I Love Milka", None, "1.39 €", "3.69 €", "1.49", "1 kg = 12.19", "Je 114 g",
               mon, mon + timedelta(days=5)),
    ]


async def async_setup_entry(hass: HomeAssistant, entry: ConfigEntry, add: AddConfigEntryEntitiesCallback) -> None:
    add([Offers(False), Offers(True), Coupons()])


class Offers(SensorEntity):
    _attr_has_entity_name = False
    _attr_should_poll = False
    _attr_native_unit_of_measurement = "items"
    _attr_icon = "mdi:cart-percent"

    def __init__(self, preview: bool) -> None:
        self.preview = preview
        self._attr_name = "Lidl Fake Offers Preview" if preview else "Lidl Fake Offers"
        self._attr_unique_id = f"lidl_{STORE}_preview" if preview else f"lidl_{STORE}"

    async def async_added_to_hass(self) -> None:
        self.async_on_remove(async_track_time_change(self.hass, self._midnight, hour=0, minute=0, second=5))

    @callback
    def _midnight(self, _now: datetime) -> None:
        self.async_write_ha_state()

    @property
    def native_value(self) -> int:
        return len(offers(dt_util.now().date(), self.preview))

    @property
    def extra_state_attributes(self) -> dict[str, Any]:
        return {"store_key": STORE, "store_name": "Fake", "store_city": "Teststadt", "store_country": "DE",
                "discounts": offers(dt_util.now().date(), self.preview), "attribution": "Fake Lidl offers"}


class Coupons(SensorEntity):
    """An account sensor of Lidl Plus: not an offer sensor."""

    _attr_has_entity_name = False
    _attr_should_poll = False
    _attr_name = "Lidl Fake Available Coupons"
    _attr_unique_id = "lidl_DE_available_coupons"
    _attr_native_value = 1
    _attr_extra_state_attributes = {"discounts": [{"id": "fake-coupon", "title": "Kaffee Gutschein", "price": "0.00 €"}]}
