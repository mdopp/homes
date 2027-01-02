"""One yes of an admin connects Home Assistant's menu with Homes."""

from typing import Any

import voluptuous as vol

from homeassistant.config_entries import ConfigFlow, ConfigFlowResult
from homeassistant.helpers.aiohttp_client import async_get_clientsession

from .bruecke import menue

AUSSEHEN = "aussehen"
AUFRAEUMEN = "aufraeumen"
WAHL = {vol.Required(AUSSEHEN, default=False): bool, vol.Optional(AUFRAEUMEN, default=False): bool}


class HomesFlow(ConfigFlow, domain="homes"):
    """Homes as an app tells where it is; elsewhere the address and key are typed."""

    _wo: dict[str, Any]

    async def async_step_hassio(self, discovery_info) -> ConfigFlowResult:
        """Homes runs as an app and has said so."""
        await self.async_set_unique_id("homes")
        c = discovery_info.config
        self._wo = {"url": c["url"], "token": c["token"]}
        self._abort_if_unique_id_configured(updates=self._wo)
        return await self.async_step_ja()

    async def async_step_ja(self, user_input=None) -> ConfigFlowResult:
        """Ask whether, whether Home Assistant shall look like Homes, and lose its own entries for the same."""
        if user_input is not None:
            return self.async_create_entry(title="Homes", data={**self._wo, **user_input})
        return self.async_show_form(step_id="ja", data_schema=vol.Schema(WAHL))

    async def async_step_user(self, user_input=None) -> ConfigFlowResult:
        """Homes runs beside Home Assistant."""
        fehler = {}
        if user_input is not None:
            await self.async_set_unique_id("homes")
            self._abort_if_unique_id_configured()
            if await menue(async_get_clientsession(self.hass), user_input["url"], user_input["token"]) is not None:
                return self.async_create_entry(title="Homes", data=user_input)
            fehler["base"] = "cannot_connect"
        return self.async_show_form(
            step_id="user",
            errors=fehler,
            data_schema=vol.Schema({vol.Required("url"): str, vol.Required("token"): str, **WAHL}),
        )
