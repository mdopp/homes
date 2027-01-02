"""Home Assistant's own entries that Homes' make double leave the menu.

Only out of the menu, for everybody, and only once: what an admin shows again
under „Einstellungen“ stays shown. Their pages stay where they are, and the
entries come back when Homes' go for good.
"""

from homeassistant.components import frontend

# the entry: Homes' that takes its place, "" for one that only a technician needs
DOPPELT = {"media-browser": "hoeren", "todo": "einkauf-rezepte", "history": "", "logbook": ""}


def _zeigen(hass, pfade, ja: bool) -> list[str]:
    """Show the entries again or hide them; those that changed."""
    if (c := hass.data.get(getattr(frontend, "DATA_PANELS_CONFIG", None))) is None:
        return []  # a Home Assistant that cannot hide any
    anders = [p for p in pfade if (c.get(p, {}).get("show_in_sidebar") is False) == ja and (ja or "show_in_sidebar" not in c.get(p, {}))]
    for p in anders:
        neu = {k: v for k, v in c.get(p, {}).items() if k != "show_in_sidebar"}
        if not ja:
            neu["show_in_sidebar"] = False
        if neu:
            c[p] = neu
        else:
            c.pop(p)
    if anders:
        hass.data[frontend.DATA_PANELS_STORE].async_delay_save(lambda: hass.data[frontend.DATA_PANELS_CONFIG], frontend.PANELS_SAVE_DELAY)
        hass.bus.async_fire(frontend.EVENT_PANELS_UPDATED)
    return anders


def aufraeumen(hass, entry, da: list[str]) -> None:
    """Hide what Homes' entries da make double, each once."""
    war = entry.data.get("versteckt", [])
    faellig = [p for p, statt in DOPPELT.items() if p not in war and (not statt or statt in da)]
    if faellig:
        _zeigen(hass, faellig, False)
        hass.config_entries.async_update_entry(entry, data={**entry.data, "versteckt": [*war, *faellig]})


def zurueck(hass, entry) -> None:
    """Show them again."""
    _zeigen(hass, entry.data.get("versteckt", []), True)
