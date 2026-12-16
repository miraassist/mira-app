"""ALDI's offer sensors as ALDI/Hofer Weekly Offers 1.2.0 makes them with "ALDI SÜD & NORD" (unique ids
`aldi_sued_both_current`, `_next`, `_preview`, `aldi_nord_both_current`; the offers in the attribute `discounts`,
no day per offer), with fixed offers: this week potatoes, oranges and butter, next week bananas, apples and coffee
pads, the week after none (Aldi publishes late). Aldi Nord's sensor holds a coffee at 0.00, as its real data does;
the skill must not read it."""

from __future__ import annotations

from typing import Any

from homeassistant.components.sensor import SensorEntity
from homeassistant.config_entries import ConfigEntry
from homeassistant.core import HomeAssistant
from homeassistant.helpers.entity_platform import AddConfigEntryEntitiesCallback


def _offer(product: str, price: str, base: str, category: str) -> dict[str, Any]:
    return {"product": product, "price": price, "base_price": base, "picture_link": "", "category": category}


OFFERS: dict[str, list[dict[str, Any]]] = {
    "aldi_sued_both_current": [
        _offer("NUR NUR NATUR Bio-Speisekartoffeln, festkochend", "1.69", "Ursprung: Deutschland; 1,5-kg-Netz (orig: 1.99)",
               "Angebote"),
        _offer("Orangen", "1.99", "Ursprung: Spanien; Klasse: I; 2-kg-Netz (orig: 1.99)", "Obst - Zitrusfrüchte"),
        _offer("MILSANI Deutsche Markenbutter", "1.79", "250-g-Packung (orig: 2.19)", "Molkereiprodukte - Butter"),
    ],
    "aldi_sued_both_next": [
        _offer("Bananen", "1.29", "Ursprung: Ecuador; 1-kg-Beutel (orig: 1.49)", "Obst - Bananen"),
        _offer("Äpfel Braeburn", "1.99", "Ursprung: Deutschland; 1,5-kg-Beutel (orig: 2.49)", "Obst - Kernobst"),
        _offer("MOREEN Kaffeepads", "2.29", "36 Stück (orig: 2.79)", "Kaffee - Pads"),
    ],
    "aldi_sued_both_preview": [],
    "aldi_nord_both_current": [_offer("Kaffee", "0.00", "", "Automatic")],
}

NAMES = {
    "aldi_sued_both_current": "ALDI SÜD Fake Offers",
    "aldi_sued_both_next": "ALDI SÜD Fake Offers Next",
    "aldi_sued_both_preview": "ALDI SÜD Fake Offers Preview",
    "aldi_nord_both_current": "ALDI NORD Fake Offers",
}


async def async_setup_entry(hass: HomeAssistant, entry: ConfigEntry, add: AddConfigEntryEntitiesCallback) -> None:
    add([Offers(uid) for uid in OFFERS])


class Offers(SensorEntity):
    _attr_has_entity_name = False
    _attr_should_poll = False
    _attr_native_unit_of_measurement = "items"
    _attr_icon = "mdi:cart-percent"

    def __init__(self, uid: str) -> None:
        self._attr_unique_id = uid
        self._attr_name = NAMES[uid]
        self._attr_native_value = len(OFFERS[uid])
        self._attr_extra_state_attributes = {"discounts": OFFERS[uid], "attribution": "Fake ALDI offers"}
