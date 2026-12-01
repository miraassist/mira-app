"""Mira FRITZ!Box's answering machine, faked for the test Home Assistant (never for a real house).

docs/spec/fake-devices.md, "The answering machine". Mounted as `custom_components/mira_fritz`
(`mira_fritz:` in the configuration), because the Mira service knows the answering machine by
that domain. Two sensors as Mira FRITZ!Box's (new messages, missed calls) and the actions the
Mira service calls (`get_messages`, `get_calls`, `mark_heard`, `mark_calls_seen`,
`delete_messages`, `get_phonebook`, `call`), with the same fields and answers. Test actions:
`mira_fritz.fake_add` adds new recordings dated now, all at once (`recordings`: their callers'
names; `minutes`); `mira_fritz.fake_reset` empties the box. Everything lives in memory.

The phone line as Mira FRITZ!Box 0.6.0's (docs/spec/urgent-calls.md): an entry made from
configuration.yaml holds the device "Phone for Assist" with the line's assist satellite and the event
entity "Calls". `call` dials nothing: it answers `dialing` with a `call_id` and a `conversation_id`,
or `line_busy` while a call is on the line or when `mira_fritz.fake_line` set it for the number;
`not_reached` set for a number ends the call at once with `call_ended`; an answered call ends when a
test calls `mira_fritz.fake_end_call` (`reason`, `seconds`). `mira_fritz.fake_calls` gives the calls
made. The phone book is `CONTACTS` unless `fake_line` sets `contacts`.
"""

from __future__ import annotations

import secrets
import uuid
from dataclasses import dataclass, field

import voluptuous as vol
from homeassistant.config_entries import ConfigEntry
from homeassistant.const import Platform
from homeassistant.core import HomeAssistant, ServiceCall, ServiceResponse, SupportsResponse, callback
from homeassistant.helpers import config_validation as cv
from homeassistant.helpers.discovery import async_load_platform
from homeassistant.helpers.typing import ConfigType
from homeassistant.util import dt as dt_util

DOMAIN = "mira_fritz"
CONFIG_SCHEMA = cv.empty_config_schema(DOMAIN)
MACHINE = "Anrufbeantworter"
MEDIA = "/local/fake/two-seconds.wav"
# The phone book: the test HA's persons Anna and Ben, a contact of no person;
# Admin and Martin have none.
CONTACTS = [
    {"name": "Anna Fake", "numbers": [{"number": "+49 151 00000001", "type": "mobile", "main": False}]},
    {
        "name": "Ben Fake",
        "numbers": [
            {"number": "030 1111", "type": "home", "main": True},
            {"number": "+49 151 00000002", "type": "mobile", "main": False},
        ],
    },
    {"name": "Oma", "numbers": [{"number": "030 2222", "type": "home", "main": True}]},
]


def _dialed(number: str) -> str:
    """A number as dialed: its digits, a leading + kept."""
    number = number.strip()
    return ("+" if number.startswith("+") else "") + "".join(ch for ch in number if ch.isdigit())


@dataclass
class Box:
    """The answering machine's recordings and the missed calls; the sensors listen."""

    messages: list[dict] = field(default_factory=list)
    calls: list[dict] = field(default_factory=list)
    listeners: list = field(default_factory=list)
    next_index: int = 1
    # The line: what call answers per number, the calls made, the phone book.
    answers: dict[str, str] = field(default_factory=dict)
    out_calls: list[dict] = field(default_factory=list)
    contacts: list[dict] = field(default_factory=lambda: [dict(c) for c in CONTACTS])
    # The call on the line (its call_id), and the event entity that tells a call's end.
    on_line: str | None = None
    calls_entity: object | None = None

    @callback
    def changed(self) -> None:
        for listener in self.listeners:
            listener()

    def new_messages(self) -> int:
        return sum(1 for m in self.messages if m["new"])

    def missed(self) -> int:
        return sum(1 for c in self.calls if c["new"])


async def async_setup(hass: HomeAssistant, config: ConfigType) -> bool:
    if DOMAIN not in config:
        return True
    box = hass.data[DOMAIN] = Box()
    if not hass.config_entries.async_entries(DOMAIN):
        hass.async_create_task(hass.config_entries.flow.async_init(DOMAIN, context={"source": "import"}, data={}))

    async def get_messages(call: ServiceCall) -> ServiceResponse:
        new_only = call.data.get("new_only", False)
        return {"messages": [dict(m) for m in box.messages if m["new"] or not new_only]}

    async def get_calls(call: ServiceCall) -> ServiceResponse:
        new_only = call.data.get("new_only", False)
        kind = call.data.get("kind")
        return {"calls": [dict(c) for c in box.calls if (c["new"] or not new_only) and (not kind or c["kind"] == kind)]}

    async def mark_heard(call: ServiceCall) -> None:
        for m in box.messages:
            if m["id"] in call.data["message_ids"]:
                m["new"] = False
        box.changed()

    async def mark_calls_seen(call: ServiceCall) -> None:
        for c in box.calls:
            c["new"] = False
        box.changed()

    async def delete_messages(call: ServiceCall) -> None:
        box.messages = [m for m in box.messages if m["id"] not in call.data["message_ids"]]
        box.changed()

    async def get_phonebook(call: ServiceCall) -> ServiceResponse:
        return {"books": ["Telefonbuch"], "url": "", "contacts": [dict(c) for c in box.contacts]}

    async def call_out(call: ServiceCall) -> ServiceResponse:
        number = call.data["number"]
        # Numbers compare as dialed: digits and a leading +, as the box does.
        outcome = {_dialed(k): v for k, v in box.answers.items()}.get(_dialed(number), "answered")
        record = {
            "number": number,
            "message": call.data["message"],
            "conversation": call.data.get("conversation", False),
            "at": dt_util.now().isoformat(),
        }
        if box.on_line is not None or outcome == "line_busy":
            box.out_calls.append({**record, "result": "line_busy"})
            return {"result": "line_busy"}
        call_id, conversation_id = secrets.token_hex(16), uuid.uuid4().hex
        box.out_calls.append({**record, "result": "dialing", "call_id": call_id, "conversation_id": conversation_id})
        if outcome == "not_reached":
            # Its end comes after the response, as the real line's.
            hass.loop.call_soon(box.calls_entity.ended, call_id, "out", "not_reached", 0)
        else:
            box.on_line = call_id
        return {"result": "dialing", "call_id": call_id, "conversation_id": conversation_id}

    async def fake_end_call(call: ServiceCall) -> None:
        if box.on_line is None:
            return
        call_id, box.on_line = box.on_line, None
        box.calls_entity.ended(call_id, "out", call.data["reason"], call.data["seconds"])

    async def fake_line(call: ServiceCall) -> None:
        box.answers = dict(call.data.get("answers", {}))
        if "contacts" in call.data:
            box.contacts = list(call.data["contacts"])
        box.out_calls, box.on_line = [], None

    async def fake_calls(call: ServiceCall) -> ServiceResponse:
        return {"calls": list(box.out_calls)}

    async def fake_add(call: ServiceCall) -> None:
        now = dt_util.now().replace(microsecond=0).isoformat()
        for name in call.data["recordings"]:
            box.messages.append(
                {
                    "id": f"0:{box.next_index}",
                    "name": name,
                    "date": now,
                    "minutes": call.data["minutes"],
                    "new": True,
                    "media_content_id": MEDIA,
                    "answering_machine_name": MACHINE,
                }
            )
            box.next_index += 1
        box.changed()

    async def fake_reset(call: ServiceCall) -> None:
        box.messages, box.calls = [], []
        box.answers, box.out_calls, box.contacts, box.on_line = {}, [], [dict(c) for c in CONTACTS], None
        box.changed()

    ids = vol.Schema({vol.Required("message_ids"): vol.All(cv.ensure_list, [cv.string])})
    hass.services.async_register(
        DOMAIN,
        "get_messages",
        get_messages,
        vol.Schema({vol.Optional("new_only"): cv.boolean}),
        supports_response=SupportsResponse.ONLY,
    )
    hass.services.async_register(
        DOMAIN,
        "get_calls",
        get_calls,
        vol.Schema({vol.Optional("kind"): cv.string, vol.Optional("new_only"): cv.boolean}),
        supports_response=SupportsResponse.ONLY,
    )
    hass.services.async_register(DOMAIN, "mark_heard", mark_heard, ids)
    hass.services.async_register(DOMAIN, "mark_calls_seen", mark_calls_seen, vol.Schema({}))
    hass.services.async_register(DOMAIN, "delete_messages", delete_messages, ids)
    hass.services.async_register(
        DOMAIN, "get_phonebook", get_phonebook, vol.Schema({}), supports_response=SupportsResponse.ONLY
    )
    hass.services.async_register(
        DOMAIN,
        "fake_add",
        fake_add,
        vol.Schema(
            {
                vol.Required("recordings"): vol.All(cv.ensure_list, [cv.string]),
                vol.Optional("minutes", default=1): vol.Coerce(int),
            }
        ),
    )
    hass.services.async_register(
        DOMAIN,
        "call",
        call_out,
        vol.Schema(
            {
                vol.Optional("config_entry_id"): cv.string,
                vol.Required("number"): cv.string,
                vol.Required("message"): cv.string,
                vol.Optional("conversation", default=False): cv.boolean,
            }
        ),
        supports_response=SupportsResponse.ONLY,
    )
    hass.services.async_register(
        DOMAIN,
        "fake_line",
        fake_line,
        vol.Schema(
            {
                vol.Optional("answers", default={}): {cv.string: vol.In(["answered", "not_reached", "line_busy"])},
                vol.Optional("contacts"): list,
            }
        ),
    )
    hass.services.async_register(
        DOMAIN, "fake_calls", fake_calls, vol.Schema({}), supports_response=SupportsResponse.ONLY
    )
    hass.services.async_register(
        DOMAIN,
        "fake_end_call",
        fake_end_call,
        vol.Schema(
            {
                vol.Optional("reason", default="hung_up"): vol.In(["hung_up", "silence", "done", "failed", "stopped"]),
                vol.Optional("seconds", default=30): vol.Coerce(int),
            }
        ),
    )
    hass.services.async_register(DOMAIN, "fake_reset", fake_reset, vol.Schema({}))
    hass.async_create_task(async_load_platform(hass, "sensor", DOMAIN, {}, config))
    return True


async def async_setup_entry(hass: HomeAssistant, entry: ConfigEntry) -> bool:
    """The entry holds the phone line's device."""
    await hass.config_entries.async_forward_entry_setups(entry, [Platform.ASSIST_SATELLITE, Platform.EVENT])
    return True


async def async_unload_entry(hass: HomeAssistant, entry: ConfigEntry) -> bool:
    return await hass.config_entries.async_unload_platforms(entry, [Platform.ASSIST_SATELLITE, Platform.EVENT])
