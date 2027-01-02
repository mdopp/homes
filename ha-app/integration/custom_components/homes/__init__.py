"""Homes in Home Assistant's own menu (homes#702): an experiment.

Each entry is one area of everyday life, the page behind it is Homes', shown
as the person who is signed in here. The same way for Homes as an app and for
Homes beside Home Assistant.
"""

from pathlib import Path

from homeassistant.components import frontend, panel_custom
from homeassistant.components.http import StaticPathConfig

from .aussehen import NAME, THEMA
from .bruecke import Anmelden, Seiten, Sitzungen, erreichbar
from homeassistant.exceptions import ConfigEntryNotReady
from homeassistant.helpers.aiohttp_client import async_get_clientsession

# address in the browser, name, picture, Homes' parts behind it
MENUE = [
    ("einkauf-rezepte", "Einkauf & Rezepte", "mdi:basket-outline", "einkauf,rezepte"),
    ("hoeren", "Hören", "mdi:headphones", "hoeren,musik"),
]


async def async_setup_entry(hass, entry) -> bool:
    """Put the entries into the menu."""
    wo = hass.data.setdefault("homes", {})
    wo.update(entry.data)
    if not await erreichbar(async_get_clientsession(hass), wo["url"], wo["token"]):
        raise ConfigEntryNotReady("Homes antwortet nicht")
    if "sitzungen" not in wo:  # views and files stay for the life of Home Assistant
        s = wo["sitzungen"] = Sitzungen(hass)
        hass.http.register_view(Anmelden(s))
        hass.http.register_view(Seiten(s, wo))
        await hass.http.async_register_static_paths([StaticPathConfig("/homes_static", str(Path(__file__).parent / "www"), True)])
    for pfad, name, bild, teile in MENUE:
        await panel_custom.async_register_panel(
            hass, pfad, "homes-teil", sidebar_title=name, sidebar_icon=bild, module_url="/homes_static/teil.js?v=" + entry.entry_id[:6] + "1", config={"teile": teile, "name": name}
        )
    hass.data[frontend.DATA_THEMES][NAME] = THEMA  # offered under „Profil“ to everybody
    hass.bus.async_fire("themes_updated")
    if entry.data.get("aussehen"):
        await hass.services.async_call("frontend", "set_theme", {"name": NAME, "name_dark": NAME}, blocking=True)
    return True


async def async_unload_entry(hass, entry) -> bool:
    """Take everything back out."""
    for pfad, *_ in MENUE:
        frontend.async_remove_panel(hass, pfad)
    if entry.data.get("aussehen"):
        await hass.services.async_call("frontend", "set_theme", {"name": "default", "name_dark": "default"}, blocking=True)
    hass.data[frontend.DATA_THEMES].pop(NAME, None)
    hass.bus.async_fire("themes_updated")
    return True
