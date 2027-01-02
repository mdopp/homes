"""Homes in Home Assistant's own menu (homes#702): an experiment.

Each entry is one area of everyday life, the page behind it is Homes', shown
as the person who is signed in here. The same way for Homes as an app and for
Homes beside Home Assistant.
"""

from datetime import timedelta
from pathlib import Path

from homeassistant.components import frontend, panel_custom
from homeassistant.components.http import StaticPathConfig
from homeassistant.exceptions import ConfigEntryNotReady
from homeassistant.helpers.aiohttp_client import async_get_clientsession
from homeassistant.helpers.event import async_track_time_interval
from homeassistant.loader import async_get_integration

from .aufraeumen import aufraeumen, zurueck
from .aussehen import NAME, THEMA
from .bruecke import Anmelden, Seiten, Sitzungen, menue


async def async_setup_entry(hass, entry) -> bool:
    """Put the entries into the menu."""
    wo = hass.data.setdefault("homes", {})
    wo.update(entry.data)

    async def holen():
        return await menue(async_get_clientsession(hass), wo["url"], wo["token"])

    if (punkte := await holen()) is None:
        raise ConfigEntryNotReady("Homes antwortet nicht")
    if "sitzungen" not in wo:  # views and files stay for the life of Home Assistant
        s = wo["sitzungen"] = Sitzungen(hass)
        hass.http.register_view(Anmelden(s))
        hass.http.register_view(Seiten(s, wo))
        await hass.http.async_register_static_paths([StaticPathConfig("/homes_static", str(Path(__file__).parent / "www"), True)])
    version = (await async_get_integration(hass, "homes")).version
    wo["da"] = []
    for p in punkte:
        if p["pfad"] in hass.data[frontend.DATA_PANELS]:
            continue  # somebody else's entry stays
        await panel_custom.async_register_panel(
            hass,
            p["pfad"],
            "homes-teil",
            sidebar_title=p["name"],
            sidebar_icon=p["bild"],
            module_url=f"/homes_static/teil.js?v={version}",
            require_admin=p.get("admin", False),
            config={k: p[k] for k in ("name", "teile", "link", "text", "direkt") if k in p},
        )
        wo["da"].append(p["pfad"])
    hass.data[frontend.DATA_THEMES][NAME] = THEMA  # offered under „Profil“ to everybody
    hass.bus.async_fire("themes_updated")
    if entry.data.get("aussehen"):
        await hass.services.async_call("frontend", "set_theme", {"name": NAME, "name_dark": NAME}, blocking=True)

    if entry.data.get("aufraeumen"):
        aufraeumen(hass, entry, wo["da"])

    async def nachsehen(_jetzt):
        """A service came or went: the menu follows. Homes away for a moment changes nothing."""
        if (neu := await holen()) is not None and neu != punkte:
            hass.config_entries.async_schedule_reload(entry.entry_id)

    entry.async_on_unload(async_track_time_interval(hass, nachsehen, timedelta(minutes=2)))
    return True


async def async_unload_entry(hass, entry) -> bool:
    """Take everything back out."""
    for pfad in hass.data["homes"].pop("da", []):
        frontend.async_remove_panel(hass, pfad)
    return True


async def async_remove_entry(hass, entry) -> None:
    """Gone for good: the look too, and Home Assistant's own entries are back."""
    zurueck(hass, entry)
    if hass.data[frontend.DATA_THEMES].pop(NAME, None) and entry.data.get("aussehen"):
        await hass.services.async_call("frontend", "set_theme", {"name": "default", "name_dark": "default"}, blocking=True)
    hass.bus.async_fire("themes_updated")
