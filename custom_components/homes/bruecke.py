"""The way from Home Assistant's pages to Homes, as the person signed in here.

A page inside another cannot carry Home Assistant's token. So the panel, which
has it, fetches a cookie that is good for Homes' pages only, never readable by
a script, and ends with the sign-in it came from.
"""

import asyncio
import re
import secrets
import time
from urllib.parse import quote

import aiohttp
from aiohttp import ClientTimeout, web
from yarl import URL

from homeassistant.components.http import KEY_HASS, KEY_HASS_REFRESH_TOKEN_ID, KEY_HASS_USER, HomeAssistantView
from homeassistant.helpers.aiohttp_client import async_get_clientsession

PFAD = "/api/homes/"
KEKS = "homes_sitzung"
GILT = 12 * 3600
SCHLUESSEL = "X-Homes-Schluessel"

# What a browser may say to Homes; who it is, and from where, is said here.
HIN = {"Accept", "Accept-Language", "Content-Type", "If-None-Match", "If-Modified-Since", "If-Range", "Origin", "Range", "Referer", "Sec-Fetch-Site", "User-Agent"}
HER = {"Accept-Ranges", "Cache-Control", "Content-Disposition", "Content-Range", "Content-Security-Policy", "Content-Type", "ETag", "Last-Modified", "Location", "Referrer-Policy", "Retry-After", "X-Content-Type-Options"}


async def menue(session: aiohttp.ClientSession, url: str, token: str) -> list[dict] | None:
    """What Homes has for the menu; None when it does not answer, or not to this key."""
    try:
        async with session.get(URL(url) / "bereit", headers={SCHLUESSEL: token}, timeout=ClientTimeout(total=10), allow_redirects=False) as a:
            if a.status != 200:
                return None
            return [p for p in (await a.json())["menue"] if re.fullmatch(r"[a-z-]{2,40}", p["pfad"]) and (p.get("teile") or URL(p["link"]).scheme in ("http", "https"))]
    except (aiohttp.ClientError, TimeoutError, ValueError, KeyError, TypeError):
        return None


def _rein(t: str) -> str:
    """A name as one line of a header."""
    return "".join(c for c in t if c.isprintable())


class Sitzungen:
    """Who came with which cookie."""

    def __init__(self, hass) -> None:
        """Nobody yet; a restart ends them all, the panel fetches a new one."""
        self._hass, self._da = hass, {}

    def neu(self, user_id: str, refresh_id: str) -> str:
        """A cookie for the person, after dropping those that are over."""
        jetzt = time.monotonic()
        self._da = {k: v for k, v in self._da.items() if v[2] > jetzt}
        k = secrets.token_urlsafe(32)
        self._da[k] = (user_id, refresh_id, jetzt + GILT)
        return k

    async def wer(self, keks: str | None):
        """The person of the cookie, while their sign-in and account last."""
        user_id, refresh_id, bis = self._da.get(keks or "", (None, None, 0))
        if not user_id or bis < time.monotonic() or self._hass.auth.async_get_refresh_token(refresh_id) is None:
            return None
        u = await self._hass.auth.async_get_user(user_id)
        return u if u and u.is_active else None


class Anmelden(HomeAssistantView):
    """The panel's request for the cookie, with Home Assistant's own token."""

    url, name = PFAD + "sitzung", "api:homes:sitzung"

    def __init__(self, sitzungen: Sitzungen) -> None:
        """Hand out from sitzungen."""
        self._s = sitzungen

    async def post(self, request: web.Request) -> web.Response:
        """Set the cookie."""
        if not (refresh := request.get(KEY_HASS_REFRESH_TOKEN_ID)):
            return web.Response(status=403)  # a signed link is no sign-in
        a = web.Response(status=204)
        a.set_cookie(KEKS, self._s.neu(request[KEY_HASS_USER].id, refresh), path=PFAD, max_age=GILT, httponly=True, samesite="Strict", secure=request.secure)
        return a


class Seiten(HomeAssistantView):
    """Homes' pages."""

    url, name = PFAD + "p/{pfad:.*}", "api:homes:seiten"
    requires_auth = False  # the cookie, below

    def __init__(self, sitzungen: Sitzungen, wo: dict[str, str]) -> None:
        """Pass on to wo."""
        self._s, self._wo = sitzungen, wo

    async def _weiter(self, request: web.Request, pfad: str) -> web.StreamResponse:
        u = await self._s.wer(request.cookies.get(KEKS))
        if u is None:
            return web.Response(status=401, text="Bitte lade die Seite neu.")
        if ".." in pfad.split("/"):
            return web.Response(status=400)
        k = {n: v for n, v in request.headers.items() if n.title() in {h.title() for h in HIN}}
        login = next((c.data["username"] for c in u.credentials if c.auth_provider_type == "homeassistant" and "username" in c.data), "")
        nummer = next((c.data["sub"] for c in u.credentials if c.auth_provider_type == "auth_oidc" and isinstance(c.data.get("sub"), str)), "")
        k |= {
            SCHLUESSEL: self._wo["token"],
            "X-Remote-User-Id": u.id,
            "X-Remote-User-Name": _rein(login),
            "X-Remote-User-Nummer": _rein(nummer),  # the household's own sign-in says by it who this is
            "X-Remote-User-Display-Name": _rein(u.name or login or u.id),
            "X-Remote-User-Groups": ",".join(g.id for g in u.groups),
            "X-Forwarded-For": request.remote or "",  # behind a proxy the one Home Assistant was told to trust says it
            "X-Forwarded-Host": request.host,
        }
        ziel = URL(self._wo["url"].rstrip("/") + "/" + quote(pfad), encoded=True).with_query(request.query_string or None)
        da = None
        try:
            async with async_get_clientsession(request.app[KEY_HASS]).request(
                request.method, ziel, headers=k, data=request.content if request.body_exists else None, allow_redirects=False, timeout=ClientTimeout(total=None, sock_connect=10)
            ) as a:
                da = web.StreamResponse(status=a.status, headers={n: v for n, v in a.headers.items() if n.title() in {h.title() for h in HER}})
                if a.content_length is not None and "Content-Encoding" not in a.headers:
                    da.content_length = a.content_length
                await da.prepare(request)
                async for stueck, _ in a.content.iter_chunks():
                    await da.write(stueck)
        except (aiohttp.ClientError, TimeoutError, asyncio.IncompleteReadError, ConnectionError):
            if da is None:
                return web.json_response({"fehler": "Homes antwortet gerade nicht. Versuch es gleich noch einmal."}, status=502)
        return da

    get = post = head = _weiter
