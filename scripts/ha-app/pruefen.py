#!/usr/bin/env python3
"""A bare Home Assistant OS, from its first start to a display in a room.

Drives the virtual machine that .github/workflows/ha-app.yml starts, as a
stranger would: the first person, the app from this branch, a display, a lamp,
a second person who is no admin, a restart, a backup and its way back. Every
step says what it saw; a step that fails does not hide the ones after it.
Only throwaway accounts of a machine that is gone afterwards.
"""
import http.client, io, json, os, socket, struct, subprocess, sys, tarfile, time, traceback, urllib.error, urllib.parse, urllib.request, zlib

import websocket  # websocket-client

HA, DISPLAY = "http://127.0.0.1:8123", "http://127.0.0.1:8650"
REPO = os.environ["REPO"]
AUS = os.environ.get("AUS", "aus")
WER = {"anna": "ein-Versuch-1", "ben": "ein-Versuch-2"}
os.makedirs(AUS, exist_ok=True)
ergebnis, start = [], time.time()


def sagt(*a):
    print(f"[{time.time() - start:6.0f} s]", *a, flush=True)


def hole(art, url, daten=None, kopf=None, form=False, frist=60):
    kopf = dict(kopf or {})
    if daten is not None:
        daten = urllib.parse.urlencode(daten).encode() if form else json.dumps(daten).encode()
        kopf.setdefault("Content-Type", "application/x-www-form-urlencoded" if form else "application/json")
    try:
        with urllib.request.urlopen(urllib.request.Request(url, daten, kopf, method=art), timeout=frist) as a:
            return a.status, a.read(), a.headers
    except urllib.error.HTTPError as e:
        return e.code, e.read(), e.headers


def lebt():
    try:
        os.kill(int(open("/tmp/haos.pid").read()), 0)
        return True
    except Exception:
        return False


def drinnen(*befehle):
    """What the machine itself says, on its console as root."""
    if not lebt():
        print("the machine is gone")
        print(subprocess.run("sudo dmesg | tail -15; free -m; df -h /", shell=True, capture_output=True, text=True).stdout)
        return
    s = socket.socket(socket.AF_UNIX)
    s.connect("/tmp/haos.sock")
    s.settimeout(8)
    for b in ("", "root", *befehle):
        s.sendall(b.encode() + b"\n")
        out = b""
        try:
            while True:
                out += s.recv(65536)
        except TimeoutError:
            pass
        print(out.decode(errors="replace").replace("\r", "")[-3500:], flush=True)
    s.close()


def im_haus(befehl, frist=120):
    """One command on the machine's console, and what it wrote."""
    s = socket.socket(socket.AF_UNIX)
    s.connect("/tmp/haos.sock")
    s.settimeout(5)
    nr = time.time_ns()
    anfang, marke = f"ANFANG{nr}", f"FERTIG{nr}"
    befehl = f"echo ANF''ANG{nr}; {befehl}; echo FER''TIG{nr}\n"  # as typed it is no mark
    s.sendall(b"\n")
    time.sleep(1)
    s.sendall(b"root\n")
    time.sleep(2)
    for i in range(0, len(befehl), 200):  # the console swallows long bursts
        s.sendall(befehl[i:i + 200].encode())
        time.sleep(0.05)
    out, ende = b"", time.time() + frist
    while marke.encode() not in out and time.time() < ende:
        try:
            out += s.recv(65536)
        except TimeoutError:
            pass
    s.close()
    t = out.decode(errors="replace").replace("\r", "")
    assert marke in t, ("no end on the console", t[-600:])
    return t.split(marke)[0].split(anfang)[-1].strip()


def warte(was, fn, frist, alle=5):
    ende, letzt = time.time() + frist, None
    while time.time() < ende:
        if not lebt():
            break
        try:
            if (x := fn()):
                return x
        except Exception as e:  # not there yet
            letzt = e
        time.sleep(alle)
    raise TimeoutError(f"{was}: not within {frist} s ({letzt!r})")


class HAss:
    """One signed-in person."""

    def __init__(self, token):
        self.token, self.nr = token, 0

    def kopf(self):
        return {"Authorization": "Bearer " + self.token}

    def rest(self, art, pfad, daten=None, frist=60):
        c, b, _ = hole(art, HA + pfad, daten, self.kopf(), frist=frist)
        if c >= 400:
            raise RuntimeError(f"{art} {pfad}: {c} {b[:300]!r}")
        return json.loads(b) if b else None

    def ws(self, frist=60, **was):
        w = websocket.create_connection(HA.replace("http", "ws") + "/api/websocket", timeout=frist)
        try:
            w.recv()
            w.send(json.dumps({"type": "auth", "access_token": self.token}))
            if json.loads(w.recv())["type"] != "auth_ok":
                raise RuntimeError("not signed in")
            w.send(json.dumps({"id": 1, **was}))
            while (a := json.loads(w.recv())).get("type") != "result":
                pass
            if not a["success"]:
                raise RuntimeError(f"{was.get('type')} {was.get('endpoint', '')}: {a['error']}")
            return a["result"]
        finally:
            w.close()

    def sup(self, art, pfad, daten=None, frist=60):
        m = {"type": "supervisor/api", "endpoint": pfad, "method": art, "timeout": frist}
        if daten is not None:
            m["data"] = daten
        return self.ws(frist=frist + 30, **m)

    def zustand(self, e):
        return self.rest("GET", "/api/states/" + e)["state"]


def anmelden(code):
    c, b, _ = hole("POST", HA + "/auth/token", {"grant_type": "authorization_code", "code": code, "client_id": HA + "/"}, form=True)
    if c != 200:
        raise RuntimeError(f"token: {c} {b!r}")
    h = HAss(json.loads(b)["access_token"])
    h.refresh = json.loads(b)["refresh_token"]
    return h


def mit_passwort(wer):
    _, b, _ = hole("POST", HA + "/auth/login_flow", {"client_id": HA + "/", "handler": ["homeassistant", None], "redirect_uri": HA + "/"})
    _, b, _ = hole("POST", HA + "/auth/login_flow/" + json.loads(b)["flow_id"], {"client_id": HA + "/", "username": wer, "password": WER[wer]})
    return anmelden(json.loads(b)["result"])


class Panel:
    """Homes in Home Assistant's menu, as the browser of a person asks it."""

    def __init__(self, h, *eingang):
        self.sitzung = h.ws(type="supervisor/ingress/session", slug=eingang[0])["session"]
        eingang = h.ws(type="supervisor/ingress/info", slug=eingang[0])["ingress_url"]
        self.url = HA + eingang

    def frag(self, pfad="", daten=None, herkunft=HA):
        kopf = {"Cookie": "ingress_session=" + self.sitzung}
        if daten is not None:
            kopf["Origin"] = herkunft
        return hole("POST" if daten is not None else "GET", self.url + pfad, daten, kopf)


def png(b):
    """Width, height and how many different greys a picture has."""
    assert b[:8] == b"\x89PNG\r\n\x1a\n", b[:80]
    w, h = struct.unpack(">II", b[16:24])
    i, roh = 8, b""
    while i < len(b):
        n = struct.unpack(">I", b[i:i + 4])[0]
        if b[i + 4:i + 8] == b"IDAT":
            roh += b[i + 8:i + 8 + n]
        i += 12 + n
    return w, h, len(set(zlib.decompress(roh)))


class Lauf:
    def __init__(self):
        self.key = {}

    def display(self, art, pfad="", daten=None, key=None):
        return hole(art, DISPLAY + "/napi/anzeige" + pfad, daten, {"Authorization": "Bearer " + (key or self.key.get("token", ""))})

    def erster_start(self):
        """Home Assistant starts and its first person is made"""
        t = time.time()
        warte("onboarding", lambda: hole("GET", HA + "/api/onboarding", frist=10)[0] == 200, 420)
        c, b, _ = hole("POST", HA + "/api/onboarding/users", {"client_id": HA + "/", "name": "Anna", "username": "anna", "password": WER["anna"], "language": "de"})
        assert c == 200, (c, b)
        self.anna = anmelden(json.loads(b)["auth_code"])
        for s in ("core_config", "analytics", "integration"):
            hole("POST", HA + "/api/onboarding/" + s, {"client_id": HA + "/", "redirect_uri": HA + "/"}, self.anna.kopf())
        self.anna.token = self.anna.ws(type="auth/long_lived_access_token", client_name="Pruefung", lifespan=1)
        i = warte("the Supervisor", lambda: self.anna.sup("get", "/info"), 600)
        return {"seconds": round(time.time() - t), "supervisor": i.get("supervisor"), "core": i.get("homeassistant"), "os": i.get("hassos")}

    def haus(self):
        """a house with a kitchen, a lamp in it and a shopping list"""
        drinnen("grep -q ^demo: /mnt/data/supervisor/homeassistant/configuration.yaml || printf '\\ndemo:\\n' >> /mnt/data/supervisor/homeassistant/configuration.yaml")
        # Homes' integration, as HACS would put it there
        import http.server, threading
        os.makedirs("/tmp/bote", exist_ok=True)
        with tarfile.open("/tmp/bote/i.tar", "w") as t:
            t.add(os.path.join(os.path.dirname(__file__), "../../custom_components"), "custom_components")
        class Still(http.server.SimpleHTTPRequestHandler):
            def __init__(self, *a):
                super().__init__(*a, directory="/tmp/bote")
            def log_message(self, *a):
                pass
        threading.Thread(target=http.server.HTTPServer(("0.0.0.0", 8899), Still).serve_forever, daemon=True).start()
        da = im_haus("docker exec homeassistant sh -c 'curl -fsS http://10.0.2.2:8899/i.tar | tar x -C /config'; docker exec homeassistant ls /config/custom_components/homes")
        assert "manifest.json" in da, da[-400:]
        f = self.anna.rest("POST", "/api/config/config_entries/flow", {"handler": "local_todo"}, 120)
        f = self.anna.rest("POST", "/api/config/config_entries/flow/" + f["flow_id"], {"todo_list_name": "Einkauf"}, 120)
        assert f["type"] == "create_entry", f
        try:
            self.anna.sup("post", "/core/restart", None, 300)
        except Exception as e:  # it takes the socket with it
            sagt("restart said", repr(e)[:200])
        lampen = warte("the demo's lamps", lambda: [s["entity_id"] for s in self.anna.rest("GET", "/api/states") if s["entity_id"].startswith("light.") and s["state"] in ("on", "off")], 300)
        self.lampe = lampen[0]
        self.raum = self.anna.ws(type="config/area_registry/create", name="Testküche")["area_id"]
        geraet = self.anna.ws(type="config/entity_registry/get", entity_id=self.lampe)["device_id"]
        self.anna.ws(type="config/device_registry/update", device_id=geraet, area_id=self.raum)
        self.liste = "todo.einkauf"
        def da():
            l = [s["entity_id"] for s in self.anna.rest("GET", "/api/states") if s["entity_id"].startswith(("todo.", "calendar.")) and s["state"] != "unavailable"]
            return self.liste in l and "todo.shopping_list" in l and any(x.startswith("calendar.") for x in l) and l
        listen = [x for x in warte("the lists and calendars", da, 180) if x.startswith("todo.")]
        return {"lamp": self.lampe, "lists": listen}

    def einbauen(self):
        """the app comes from the branch and is built on the machine"""
        t = time.time()
        self.anna.sup("post", "/store/repositories", {"repository": REPO}, 300)
        def finden():
            for pfad, wort in (("/store/apps", "apps"), ("/store/addons", "addons"), ("/store", "addons")):
                try:
                    d = self.anna.sup("get", pfad)
                except RuntimeError:
                    continue
                for a in d if isinstance(d, list) else d.get(wort, []):
                    if a["slug"].endswith("_homes"):
                        return a["slug"]
        self.app = warte("the app in the store", finden, 120)
        sagt("found", self.app, "- building")
        try:
            self.anna.sup("post", f"/store/addons/{self.app}/install", None, 2400)
        except Exception as e:  # the socket may give up before the build does
            sagt("install said", repr(e)[:300])
            if "building" in str(e) or "to build" in str(e):
                raise
        self.info = warte("the installed app", lambda: (i := self.anna.sup("get", f"/addons/{self.app}/info")).get("version") and i.get("state") != "unknown" and i, 2400, 15)
        return {"seconds": round(time.time() - t), "version": self.info["version"], "rating": self.info.get("rating")}

    def starten(self):
        """it starts without Laib and without a setting but its place in the menu"""
        self.anna.sup("post", f"/addons/{self.app}/options", {"ingress_panel": True})
        t = time.time()
        self.anna.sup("post", f"/addons/{self.app}/start", None, 300)
        warte("the displays' door", lambda: hole("GET", DISPLAY + "/healthz")[0] == 200, 180, 1)
        return {"seconds": round(time.time() - t)}

    def koppeln(self):
        """an admin lets a display in and says its room"""
        self.panel = Panel(self.anna, self.app)
        c, b, _ = self.panel.frag("anzeigen")
        assert c == 200 and "Neues Display" in b.decode(), (c, b[:300])
        c, b, _ = self.panel.frag("displays", {"tun": "neu"})
        assert c == 200, (c, b)
        l = json.loads(b)
        c, b, _ = self.display("POST", "/koppeln", {"code": l["zahl"]})
        assert c == 200, (c, b)
        self.key = json.loads(b)
        assert "Testküche" in l["raeume"], l["raeume"]
        c, b, _ = self.panel.frag("displays", {"tun": "raum", "id": self.key["id"], "name": "Testküche"})
        assert c == 200, (c, b)
        return {"rooms": len(l["raeume"])}

    def bild(self):
        """the display shows its room"""
        c, b, _ = self.display("GET", "/bild.png")
        assert c == 200, (c, b[:300])
        open(AUS + "/display.png", "wb").write(b)
        w, h, grau = png(b)
        assert (w, h) == (600, 800) and grau > 2, (w, h, grau)
        c, b, _ = self.display("GET")
        d = json.loads(b)
        assert c == 200 and d["raum"] == "Testküche" and not d.get("stumm"), d
        return {"weather": bool(d.get("wetter")), "devices": len(d.get("geraete") or [])}

    def schalten(self):
        """a tap on it switches the lamp in Home Assistant"""
        war = self.anna.zustand(self.lampe)
        c, b, _ = self.display("POST", "", {"tun": "schalten", "id": self.lampe})
        assert c == 200, (c, b)
        jetzt = warte("the lamp", lambda: (z := self.anna.zustand(self.lampe)) != war and z, 20, 1)
        fremd = next(s["entity_id"] for s in self.anna.rest("GET", "/api/states") if s["entity_id"].startswith("light.") and s["entity_id"] != self.lampe)
        c, _, _ = self.display("POST", "", {"tun": "schalten", "id": fremd})
        assert c >= 400, "it switched a lamp of another room"
        return {"was": war, "is": jetzt}

    def einkaufen(self):
        """Home Assistant's own shopping list, ticked off on the display"""
        self.anna.rest("POST", "/api/services/todo/add_item", {"entity_id": self.liste, "item": "Hafermilch"})
        def da():
            return [x for x in json.loads(self.display("GET")[1])["einkauf"] if x["text"] == "Hafermilch"]
        ding = warte("the line on the display", da, 40, 2)[0]
        c, b, _ = self.display("POST", "", {"tun": "haken", "id": ding["id"]})
        assert c == 200, (c, b)
        warte("the line gone", lambda: not da(), 40, 2)
        r = self.anna.rest("POST", "/api/services/todo/get_items?return_response", {"entity_id": self.liste, "status": ["completed"]})
        assert "Hafermilch" in json.dumps(r, ensure_ascii=False), r
        return {"list": self.liste}

    def timer(self):
        """a timer runs on it"""
        c, b, _ = self.display("POST", "", {"tun": "timer", "name": "Nudeln", "sekunden": 300})
        assert c == 200 and json.loads(b)["timer"][0]["name"] == "Nudeln", (c, b)

    def kein_admin(self):
        """a second person, no admin, has the everyday pages and neither guests nor displays"""
        u = self.anna.ws(type="config/auth/create", name="Ben", group_ids=["system-users"])["user"]["id"]
        self.anna.ws(type="config/auth_provider/homeassistant/create", user_id=u, username="ben", password=WER["ben"])
        p = Panel(mit_passwort("ben"), self.app)
        c, b, _ = p.frag()
        assert c == 200 and "Einkauf" in b.decode() and "Displays" not in b.decode() and "#gaeste" not in b.decode(), (c, b[:300])
        c, b, _ = p.frag("displays", {"tun": "neu"})
        assert "zahl" not in b.decode(), (c, b)
        return {"refused with": c}

    def alltag(self):
        """the everyday pages: shopping list, note, who is there, tags, podcasts, speakers"""
        def frag(pfad, daten=None):
            c, b, _ = self.panel.frag(pfad, daten)
            assert c == 200, (pfad, c, b[:400])
            return json.loads(b)
        li = frag("napi/einkauf")["listen"][0]
        j = frag("napi/einkauf", {"aenderungen": [{"id": "pruefung-0001", "liste": li["id"], "was": "dazu", "zeile": "zeile-0001", "text": "Zimt"}]})
        assert "Zimt" in [z["text"] for z in j["listen"][0]["zeilen"]], j
        n = frag("napi/notizen", {"tun": "neu", "titel": "Probe", "text": "Steht in **share**."})
        assert "<strong>share</strong>" in frag("napi/notizen?name=" + n["name"])["html"]
        wer = frag("wer")["leute"]
        assert wer, "nobody is there"
        self.anna.ws(type="tag/create", tag_id="probe-tag", name="Probe")
        warte("the tag", lambda: "probe-tag" in [t["tag"] for t in frag("napi/ausloeser/tags")["tags"]], 30, 2)
        frag("napi/ausloeser/tag", {"tag": "probe-tag", "name": "Werkbank"})
        assert "Werkbank" in json.dumps(self.anna.ws(type="tag/list")), "Home Assistant has the old name"
        c, b, _ = self.panel.frag("napi/einkauf", {"aenderungen": []}, herkunft="http://boese.test")
        assert c == 403, ("another site changed something", c, b[:200])
        c, _, _ = self.panel.frag("napi/kann")
        assert c == 404, ("more than the pages need", c)
        ls = frag("napi/hoeren/lautsprecher")["lautsprecher"]
        try:  # the internet's: said, and no reason to fail
            suche = len(frag("napi/hoeren/podcasts/suche?q=radiolab")["treffer"])
        except AssertionError as e:
            suche = str(e)[:120]
        return {"persons": len(wer), "speakers": len(ls), "podcasts found": suche}

    def gast(self):
        """a guest's link opens in the house and names nobody else's things"""
        c, b, _ = self.panel.frag("napi/gaeste")
        assert c == 200, (c, b[:300])
        raum = json.loads(b)["raeume"][0]
        c, b, _ = self.panel.frag("napi/gaeste", {"tun": "neu", "name": "Lena", "raum": [raum["wert"]], "geraet": [], "musik": [], "liste": [], "bis": ""})
        link = json.loads(b).get("link", "")
        assert c == 200 and ":8650/gast/" in link, (c, b[:300])
        c, b, _ = hole("GET", DISPLAY + "/gast/" + link.split("/gast/")[1])
        assert c == 200 and "Willkommen" in b.decode(), (c, b[:300])
        c, b, _ = hole("GET", DISPLAY + "/gast/falsch")
        assert "Willkommen" not in b.decode() and c >= 400, c
        return {"room": raum["name"]}

    def rechte(self):
        """who may switch what: the family the house, a child its room, a link of its own opens at home"""
        def geht(p, id, tun="light.turn_on"):
            return p("raeume", {"id": id, "tun": tun})[0]
        fremd = next(s["entity_id"] for s in self.anna.rest("GET", "/api/states") if s["entity_id"].startswith("light.") and s["entity_id"] != self.lampe and s["state"] in ("on", "off"))
        ben = Panel(mit_passwort("ben"), self.app).frag
        c, b, _ = ben("raeume")
        assert c == 200 and json.loads(b)["daheim"], ("not at home in the house's network", c, b[:200])
        assert geht(ben, self.lampe) == 200 and geht(ben, fremd) == 200, "the family does not switch the house"
        tuer = next((s["entity_id"] for s in self.anna.rest("GET", "/api/states") if s["entity_id"].startswith("lock.")), "lock.x")
        assert geht(ben, tuer, "lock.unlock") >= 400, "a lock opened"
        c, b, _ = self.panel.frag("personen")
        leute = {m.get("konto"): m["art"] for m in json.loads(b)["leute"]}
        assert c == 200 and leute == {"anna": "admin", "ben": "familie"}, leute
        c, b, _ = self.panel.frag("personen", {"tun": "setzen", "konto": "ben", "art": "kind", "raeume": ["Testküche"]})
        assert c == 200, (c, b[:200])
        seine = [geht(ben, self.lampe), geht(ben, fremd), ben("wer")[0], ben("napi/einkauf")[0]]
        assert seine == [200, 403, 403, 200], ("ben as a child", seine)
        self.panel.frag("personen", {"tun": "setzen", "konto": "ben", "art": "familie", "raeume": []})
        assert geht(ben, fremd) == 200, "the family again, and still held"
        assert ben("personen", {"tun": "neu", "name": "X", "art": "familie", "wo": "x"})[0] == 403, "no admin let somebody in"
        c, b, _ = self.panel.frag("personen", {"tun": "neu", "name": "Mia", "art": "kind", "raeume": ["Testküche"], "wo": "127.0.0.1"})
        link = json.loads(b)["link"].split(":8650")[1]
        v = http.client.HTTPConnection("127.0.0.1", 8650, timeout=30)
        v.request("GET", link)
        a = v.getresponse()
        a.read()
        keks = a.headers["Set-Cookie"].split(";")[0]
        assert a.status == 303, a.status
        def mia(pfad, daten=None):
            return hole("POST" if daten else "GET", DISPLAY + "/ich/" + pfad, daten, {"Cookie": keks, "Origin": DISPLAY})
        c, b, _ = mia("")
        assert c == 200 and 'href="#raeume"' in b.decode() and 'href="#wer"' not in b.decode() and 'href="#notizen"' not in b.decode(), (c, b[:200])
        ihre = [geht(mia, self.lampe), geht(mia, fremd), mia("wer")[0], mia("napi/einkauf")[0]]
        assert ihre == [200, 403, 403, 200], ("mia", ihre)
        c, b, _ = self.panel.frag("personen")
        id = next(m["id"] for m in json.loads(b)["leute"] if m["name"] == "Mia")
        self.panel.frag("personen", {"tun": "weg", "id": id})
        assert mia("raeume")[0] == 401, "removed, and still in"
        return {"a child, own lamp / other lamp / who is there / shopping": ihre}

    def verbinde(self, id, **was):
        """One service in the panel, until Homes is back with it."""
        c, b, _ = self.panel.frag("dienste", {"tun": "verbinden", "id": id, "name": "anna", "passwort": WER["anna"], **was})
        assert c == 200, (id, c, b[:300])
        time.sleep(3)
        def da():
            c, b, _ = self.panel.frag("dienste")
            return c == 200 and [d for d in json.loads(b)["dienste"] if d["id"] == id and d["da"]]
        warte("Homes back with " + id, da, 90, 2)

    def dienste_falsch(self):
        """a wrong password and a wrong address are refused in words, and nothing restarts"""
        warte("Radicale", lambda: hole("GET", "http://127.0.0.1:5232/.web/")[0] == 200, 120)
        c, b, _ = self.panel.frag("dienste", {"tun": "verbinden", "id": "radicale", "adresse": "http://10.0.2.2:5232", "name": "anna", "passwort": "falsch"})
        assert c == 400 and "Passwort" in b.decode(), (c, b[:300])
        c, b2, _ = self.panel.frag("dienste", {"tun": "verbinden", "id": "radicale", "adresse": "http://10.0.2.2:9", "name": "anna", "passwort": "x"})
        assert c == 400 and "antwortet" in b2.decode(), (c, b2[:300])
        return json.loads(b)["fehler"]

    def kontakte(self):
        """a Radicale beside it: a contact put there shows in the menu; the list stays Home Assistant's"""
        import base64
        kopf = {"Authorization": "Basic " + base64.b64encode(("anna:" + WER["anna"]).encode()).decode()}
        self.verbinde("radicale", adresse="http://10.0.2.2:5232")
        c, b, _ = self.panel.frag("napi/kontakte")
        assert c == 200, (c, b[:300])
        def dav(art, pfad, text="", **k):
            r = urllib.request.Request("http://127.0.0.1:5232" + pfad, text.encode(), {**kopf, **k}, method=art)
            try:
                return urllib.request.urlopen(r, timeout=20).status
            except urllib.error.HTTPError as e:
                return e.code
        dav("MKCOL", "/anna/probebuch/", '<?xml version="1.0"?><create xmlns="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav"><set><prop><resourcetype><collection/><C:addressbook/></resourcetype><displayname>Familie</displayname></prop></set></create>')
        s = dav("PUT", "/anna/probebuch/probe.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:probe-1\r\nFN:Clara Probe\r\nN:Probe;Clara;;;\r\nTEL;TYPE=CELL:+49 30 1234567\r\nEND:VCARD\r\n", **{"Content-Type": "text/vcard"})
        assert s in (201, 204), s
        warte("the contact", lambda: "Clara Probe" in self.panel.frag("napi/kontakte")[1].decode(), 60, 3)
        c, b, _ = self.panel.frag("napi/einkauf")
        assert c == 200 and ("Zimt" in b.decode() or "Lauch" in b.decode()), (c, b[:300])

    def dokumente(self):
        """a Paperless beside it: a document filed there is found in the menu"""
        P = "http://127.0.0.1:8000"
        warte("Paperless", lambda: hole("GET", P + "/api/")[0] in (200, 401, 403), 300)
        c, b, _ = hole("POST", P + "/api/token/", {"username": "anna", "password": WER["anna"]})
        kopf = {"Authorization": "Token " + json.loads(b)["token"], "Accept": "application/json"}
        teil = b"--x\r\nContent-Disposition: form-data; name=\"title\"\r\n\r\nHeizungsrechnung Probe\r\n--x\r\nContent-Disposition: form-data; name=\"document\"; filename=\"r.txt\"\r\nContent-Type: text/plain\r\n\r\nRechnung ueber die Wartung der Heizung\r\n--x--\r\n"
        with urllib.request.urlopen(urllib.request.Request(P + "/api/documents/post_document/", teil, {**kopf, "Content-Type": "multipart/form-data; boundary=x"}), timeout=60) as a:
            assert a.status == 200
        self.verbinde("paperless", adresse="http://10.0.2.2:8000", web="http://127.0.0.1:8000")
        def da():
            c, b, _ = self.panel.frag("napi/dokumente?q=Heizung")
            j = json.loads(b)
            return c == 200 and [d for d in j.get("dokumente", []) if "Heizungsrechnung" in d["titel"]]
        return {"found": warte("the document", da, 180, 4)[0]}

    def musik(self):
        """Jellyfin as an app of the same Home Assistant: found by itself, a song heard through the menu"""
        with open("/tmp/probelied.mp3", "rb") as f:
            lied = f.read()
        teil = b"--x\r\nContent-Disposition: form-data; name=\"media_content_id\"\r\n\r\nmedia-source://media_source/local/.\r\n--x\r\nContent-Disposition: form-data; name=\"file\"; filename=\"probelied.mp3\"\r\nContent-Type: audio/mpeg\r\n\r\n" + lied + b"\r\n--x--\r\n"
        with urllib.request.urlopen(urllib.request.Request(HA + "/api/media_source/local_source/upload", teil, {**self.anna.kopf(), "Content-Type": "multipart/form-data; boundary=x"}), timeout=60) as a:
            assert a.status == 200
        im_haus("cd /mnt/data/supervisor/media && mkdir -p musik/Probeband/Probealbum && mv probelied.mp3 musik/Probeband/Probealbum/")
        t = time.time()
        self.anna.sup("post", "/store/repositories", {"repository": "https://github.com/alexbelgium/hassio-addons"}, 600)
        slug = "db21ed7f_jellyfin"
        try:
            self.anna.sup("post", f"/store/addons/{slug}/install", None, 900)
        except Exception as e:
            sagt("install said", repr(e)[:300])
        warte("Jellyfin installed", lambda: self.anna.sup("get", f"/addons/{slug}/info").get("version"), 900, 10)
        self.anna.sup("post", f"/addons/{slug}/start", None, 300)
        def gefunden():
            c, b, _ = self.panel.frag("dienste")
            return [d for d in json.loads(b)["dienste"] if d["id"] == "jellyfin" and d.get("gefunden")]
        port = warte("Homes finding it", gefunden, 420, 5)[0]["gefunden"]
        einbau = round(time.time() - t)
        J, wer = "http://127.0.0.1:8096", 'MediaBrowser Client="probe", Device="probe", DeviceId="probe", Version="1"'
        def jf(art, pfad, daten=None, token=""):
            c, b, _ = hole(art, J + pfad, daten if daten is not None or art == "GET" else {}, {"Authorization": wer + (f', Token="{token}"' if token else "")})
            assert c < 300, (art, pfad, c, b[:300])
            return json.loads(b) if b else None
        warte("its first page", lambda: jf("GET", "/Startup/User") is not None, 240, 5)
        jf("POST", "/Startup/Configuration", {"UICulture": "de", "MetadataCountryCode": "DE", "PreferredMetadataLanguage": "de"})
        jf("POST", "/Startup/User", {"Name": "anna", "Password": WER["anna"]})
        jf("POST", "/Startup/Complete")
        tok = jf("POST", "/Users/AuthenticateByName", {"Username": "anna", "Pw": WER["anna"]})["AccessToken"]
        jf("POST", "/Library/VirtualFolders?name=Musik&collectionType=music&paths=%2Fmedia%2Fmusik&refreshLibrary=false", {}, tok)
        jf("POST", "/Library/Refresh", None, tok)
        try:
            warte("the song in Jellyfin", lambda: jf("GET", "/Items?Recursive=true&IncludeItemTypes=Audio", None, tok)["TotalRecordCount"], 240, 5)
        except TimeoutError:
            sagt("Jellyfin has", jf("GET", "/Library/VirtualFolders", None, tok), jf("GET", "/Items/Counts", None, tok), im_haus(f"docker exec app_{slug} find /media | head; docker logs app_{slug} 2>&1 | tail -30"))
            raise
        self.verbinde("jellyfin", port=port, web=J)
        import gzip
        def lieder():
            c, b, h = self.panel.frag("napi/hoeren/musik")
            b = gzip.decompress(b) if b[:2] == b"\x1f\x8b" else b
            assert c == 200, (c, b[:200])
            return json.loads(b)["lieder"]
        l = warte("the song in the menu", lieder, 240, 5)[0]
        c, b, h = self.panel.frag("napi/hoeren/musik/lied/" + l["id"])
        assert c == 200 and len(b) > 100000, (c, len(b))
        return {"seconds to install and find": einbau, "song": l["titel"], "bytes": len(b)}

    def faehigkeiten(self):
        """Home Assistant finds by itself what an assistant can do with Homes, and takes it at an admin's yes"""
        def da():
            return [f for f in self.anna.ws(type="config_entries/flow/progress") if f["handler"] == "mcp"]
        f = warte("the discovery", da, 120, 3)[0]
        r = self.anna.rest("POST", "/api/config/config_entries/flow/" + f["flow_id"], {})
        assert r["type"] == "create_entry", r
        return {"offered as": f["context"].get("title_placeholders"), "entry": r["title"]}

    def menue(self):
        """Homes' parts as entries of Home Assistant's own menu, in one look, at one yes of an admin"""
        f = warte("the discovery", lambda: [f for f in self.anna.ws(type="config_entries/flow/progress") if f["handler"] == "homes"], 120, 3)[0]
        r = self.anna.rest("POST", "/api/config/config_entries/flow/" + f["flow_id"], {"aussehen": True})
        assert r["type"] == "create_entry" and "token" not in json.dumps(r.get("result", {})), r
        da = warte("the entries", lambda: (p := self.anna.ws(type="get_panels")) and "hoeren" in p and p, 60, 2)
        assert "laib" not in da, "Laib in a house without it"
        assert da["einkauf-rezepte"]["title"] == "Einkauf & Rezepte" and self.anna.ws(type="frontend/get_themes")["default_theme"] == "Homes", da["einkauf-rezepte"]
        def rein(h):
            c, _, k = hole("POST", HA + "/api/homes/sitzung", {}, h.kopf())
            assert c == 204 and "HttpOnly" in k["Set-Cookie"] and "samesite=strict" in k["Set-Cookie"].lower(), (c, k.get("Set-Cookie", "")[-90:])
            keks = k["Set-Cookie"].split(";")[0]
            return lambda pfad, daten=None, **mehr: hole("POST" if daten else "GET", HA + "/api/homes/p/" + pfad, daten, {"Cookie": keks, "Origin": HA, **mehr})
        anna = rein(self.anna)
        seite, liste = anna("?teile=einkauf,rezepte"), anna("napi/einkauf")
        assert seite[0] == 200 and 'href="#personen"' in seite[1].decode() and liste[0] == 200, (seite[0], liste[0], liste[1][:200])
        ohne = [hole("GET", HA + "/api/homes/p/napi/einkauf", kopf=k)[0] for k in ({}, {"Cookie": "homes_sitzung=falsch"}, {"X-Remote-User-Name": "anna", "X-Homes-Schluessel": "x"})]
        assert ohne == [401] * 3 and hole("POST", HA + "/api/homes/sitzung", {})[0] == 401, ohne
        ben = mit_passwort("ben")
        b = rein(ben)
        s = b("", **{"X-Remote-User-Name": "anna", "X-Remote-User-Groups": "system-admin", "Remote-User": "anna"})
        assert s[0] == 200 and 'href="#personen"' not in s[1].decode() and b("personen")[0] in (403, 404), ("ben passed as an admin", s[0])
        fremd = next(s["entity_id"] for s in self.anna.rest("GET", "/api/states") if s["entity_id"].startswith("light.") and s["entity_id"] != self.lampe and s["state"] in ("on", "off"))
        self.panel.frag("personen", {"tun": "setzen", "konto": "ben", "art": "kind", "raeume": ["Testküche"]})
        kind = [b("raeume", {"id": x, "tun": "light.turn_on"})[0] for x in (self.lampe, fremd)]
        self.panel.frag("personen", {"tun": "setzen", "konto": "ben", "art": "familie", "raeume": []})
        assert kind == [200, 403], ("ben as a child", kind)
        assert b("raeume", {"id": self.lampe, "tun": "light.turn_on"}, Origin="http://boese.test")[0] == 403, "another site switched"
        hole("POST", HA + "/auth/revoke", {"token": ben.refresh}, form=True)
        assert b("napi/einkauf")[0] == 401, "signed out, and still in"
        for p in ("media-browser", "todo"):  # what Homes' entries do is not there twice
            if p in da:
                self.anna.ws(type="frontend/update_panel", url_path=p, show_in_sidebar=False)
        return {"without the cookie": ohne, "a child, own lamp / other lamp": kind, "the menu": [x["title"] for x in da.values() if x.get("title") and x.get("show_in_sidebar", True)]}

    def fragen(self):
        """a sentence in the menu reaches the house's own assistant and switches"""
        c, b, _ = self.panel.frag("fragen")
        name = json.loads(b)["name"]
        assert c == 200 and name, (c, b[:300])
        # the household speaks German, and so does its assistant
        p = self.anna.ws(type="assist_pipeline/pipeline/list")
        p = next(x for x in p["pipelines"] if x["id"] == p["preferred_pipeline"])
        self.anna.ws(type="assist_pipeline/pipeline/update", pipeline_id=p.pop("id"), **{**p, "language": "de", "conversation_language": "de"})
        an = self.anna.zustand(self.lampe) == "on"
        wort = self.anna.rest("GET", "/api/states/" + self.lampe)["attributes"]["friendly_name"]
        c, b, _ = self.panel.frag("fragen", {"text": f"Schalte {wort} {'aus' if an else 'ein'}"})
        assert c == 200, (c, b[:300])
        try:
            warte("the lamp", lambda: (self.anna.zustand(self.lampe) == "on") != an, 20, 1)
        except TimeoutError:
            raise AssertionError(("no change, and the answer was", b[:300]))
        return {"assistant": name, "answer": json.loads(b)["antwort"]}

    def modell(self):
        """a small model at home, chosen in Home Assistant, finds a note through Homes"""
        O = "http://127.0.0.1:11434"
        warte("the model", lambda: "qwen3:1.7b" in hole("GET", O + "/api/tags")[1].decode(), 420, 5)
        n = json.loads(self.panel.frag("napi/notizen", {"tun": "neu", "titel": "Gartenhaus", "text": "Der Ersatzschluessel haengt hinter der blauen Giesskanne."})[1])
        r = self.anna.rest("POST", "/api/config/config_entries/flow", {"handler": "ollama"})
        r = self.anna.rest("POST", "/api/config/config_entries/flow/" + r["flow_id"], {"url": "http://10.0.2.2:11434"})
        assert r["type"] == "create_entry", r
        eintrag = r["result"]["entry_id"]
        r = self.anna.rest("POST", "/api/config/config_entries/subentries/flow", {"handler": [eintrag, "conversation"]})
        feld = next(f for f in r["data_schema"] if f["name"] == "llm_hass_api")
        apis = [o["value"] for o in feld["selector"]["select"]["options"]]
        unser = [a for a in apis if a.startswith("mcp")]
        assert unser, apis
        r = self.anna.rest("POST", "/api/config/config_entries/subentries/flow/" + r["flow_id"], {"name": "Klein", "model": "qwen3:1.7b", "llm_hass_api": unser,
            "prompt": "Du hilfst einem Haushalt. Suche mit den Werkzeugen in den Notizen, bevor du antwortest. Antworte kurz auf Deutsch.", "num_ctx": 8192, "max_history": 10, "keep_alive": -1})
        assert r["type"] == "create_entry", r
        agent = warte("the agent", lambda: [a["id"] for a in self.anna.ws(type="conversation/agent/list")["agents"] if "klein" in a["id"].lower() or a["name"] == "Klein"], 60, 2)[0]
        pl = self.anna.ws(type="assist_pipeline/pipeline/list")
        p = next(x for x in pl["pipelines"] if x["id"] == pl["preferred_pipeline"])
        self.anna.ws(type="assist_pipeline/pipeline/update", pipeline_id=p.pop("id"), **{**p, "conversation_engine": agent, "conversation_language": "de"})
        t, antworten = time.time(), []
        for frage in ("Lies die Notiz Gartenhaus. Wo haengt der Ersatzschluessel?", "Suche in den Notizen nach Ersatzschluessel und sag mir, wo er haengt."):
            c, b, _ = hole("POST", self.panel.url + "fragen", {"text": frage}, {"Cookie": "ingress_session=" + self.panel.sitzung, "Origin": HA}, frist=200)
            antworten.append((c, b.decode()[:300]))
            if c == 200 and "kanne" in b.decode().lower():
                return {"seconds": round(time.time() - t), "tools from": unser, "answer": json.loads(b)["antwort"][:200], "tries": len(antworten)}
        raise AssertionError(antworten)

    def archiv(self):
        """the archive as an app of its own: a vault per person, which only their password opens"""
        t = time.time()
        slug = self.app + "_archiv"
        try:
            self.anna.sup("post", f"/store/addons/{slug}/install", None, 1500)
        except Exception as e:
            sagt("install said", repr(e)[:300])
        i = warte("the archive installed", lambda: (i := self.anna.sup("get", f"/addons/{slug}/info")).get("version") and i, 1500, 10)
        einbau = round(time.time() - t)
        self.anna.sup("post", f"/addons/{slug}/options", {"ingress_panel": True})
        self.anna.sup("post", f"/addons/{slug}/start", None, 300)
        p, q = Panel(self.anna, slug), Panel(mit_passwort("ben"), slug)
        def form(wer, pfad, **was):
            return hole("POST", wer.url + pfad, was, {"Cookie": "ingress_session=" + wer.sitzung, "Origin": HA}, form=True, frist=120)
        stand = lambda wer: json.loads(wer.frag("tresor/stand")[1])
        warte("the vault's page", lambda: p.frag()[0] == 200, 120, 3)
        assert stand(p)["zustand"] == "uneingerichtet", stand(p)
        wort = "Integration-Passwort-42"
        c, b, _ = form(p, "tresor/anlegen", passwort=wort, wiederholung=wort)
        assert c == 200, (c, b[:300])
        warte("the vault open", lambda: stand(p)["zustand"] == "offen" and stand(p)["bereit"], 240, 3)
        # a message as a phone's backup has it, read in by the archive's own program
        import base64
        sms = '<?xml version="1.0" encoding="UTF-8" standalone="yes" ?><smses count="1"><sms protocol="0" address="+4915112345678" date="1700000000000" type="1" subject="null" body="Treffpunkt Leuchtturm" toa="null" sc_toa="null" service_center="null" read="1" status="-1" locked="0" date_sent="1700000000000" readable_date="" contact_name="Clara Probe" /></smses>'
        dose = f"docker exec app_{slug}"
        im_haus(f"echo {base64.b64encode(sms.encode()).decode()} | base64 -d > /tmp/a.xml; docker cp /tmp/a.xml app_{slug}:/tmp/a.xml")
        mnt = next(m for m in im_haus(f"for t in $({dose} ls /run/tresor); do {dose} test -d /run/tresor/$t/msgvault && echo $t; done").split() if len(m) == 32)
        im_haus(f"{dose} env MSGVAULT_HOME=/run/tresor/{mnt}/msgvault HOME=/run/tresor/{mnt}/msgvault MSGVAULT_TELEMETRY_ENABLED=0 msgvault import-synctech-sms /tmp/a.xml --owner-phone +4917000000000; {dose} rm /tmp/a.xml")
        zahl = lambda wer: hole("GET", wer.url + "api/v1/stats", kopf={"Cookie": "ingress_session=" + wer.sitzung})
        c, b, _ = zahl(p)
        assert c == 200 and json.loads(b)["total_messages"] == 1, (c, b[:300])
        # the other person: an archive of their own, empty, and none of this
        assert stand(q)["zustand"] == "uneingerichtet", stand(q)
        c, b, _ = zahl(q)
        assert b"total_messages" not in b, (c, b[:200])
        klar = im_haus(f"{dose} grep -rl Leuchtturm /data; echo suche-zu-ende")
        assert "/data/" not in klar, ("readable outside the vault", klar[:300])
        form(p, "tresor/abschliessen")
        warte("the vault closed", lambda: stand(p)["zustand"] == "verschlossen", 120, 3)
        c, b, _ = zahl(p)
        assert b"total_messages" not in b, (c, b[:200])
        form(p, "tresor/oeffnen", passwort="falsch-falsch-1")
        assert stand(p)["zustand"] == "verschlossen", "a wrong password opened it"
        self.anna.sup("post", f"/addons/{slug}/restart", None, 300)
        warte("the page again", lambda: stand(p)["zustand"] == "verschlossen", 180, 3)
        form(p, "tresor/oeffnen", passwort=wort)
        warte("open again", lambda: stand(p)["zustand"] == "offen" and stand(p)["bereit"], 240, 3)
        c, b, _ = zahl(p)
        assert json.loads(b)["total_messages"] == 1, (c, b[:300])
        s = self.anna.sup("get", f"/addons/{slug}/stats")
        self.archivapp = slug
        return {"seconds to install": einbau, "rating": i.get("rating"), "memory MB": round(s["memory_usage"] / 1e6)}

    def setup(self):
        """Homes Setup: a device gets name and room, Home Assistant brings the music at one tap; only for an admin"""
        t = time.time()
        slug = self.app + "_setup"
        try:
            self.anna.sup("post", f"/store/addons/{slug}/install", None, 1500)
        except Exception as e:
            sagt("install said", repr(e)[:300])
        i = warte("Homes Setup installed", lambda: (i := self.anna.sup("get", f"/addons/{slug}/info")).get("version") and i, 1500, 10)
        einbau = round(time.time() - t)
        self.anna.sup("post", f"/addons/{slug}/options", {"ingress_panel": True})
        self.anna.sup("post", f"/addons/{slug}/start", None, 300)
        p = Panel(self.anna, slug)
        warte("its page", lambda: p.frag()[0] == 200, 120, 3)
        try:
            Panel(mit_passwort("ben"), slug)
        except RuntimeError as e:  # Home Assistant itself keeps who is no admin out
            assert "nauthorized" in str(e), e
        else:
            raise AssertionError("somebody who is no admin has the page")
        def stand():
            c, b, _ = p.frag("stand")
            assert c == 200, (c, b[:300])
            return json.loads(b)
        def tun(**was):
            c, b, _ = p.frag("tun", was)
            assert c == 200, (was, c, b[:300])
            return json.loads(b)
        g = stand()["geraete"]
        if g:
            j = tun(tun="raum", id=g[0]["id"], name="Probelampe", neu="Dachboden")
            assert g[0]["id"] not in [x["id"] for x in j["geraete"]], j["geraete"][:3]
            d = next(d for d in self.anna.ws(type="config/device_registry/list") if d["id"] == g[0]["id"])
            r = {r["area_id"]: r["name"] for r in self.anna.ws(type="config/area_registry/list")}
            assert (d["name_by_user"], r.get(d["area_id"])) == ("Probelampe", "Dachboden"), d
        m = tun(tun="musik")["musik"]
        assert m["stand"] == "laeuft", m
        t, gesehen = time.time(), []
        def dran():
            m = stand()["musik"]
            if m["satz"] not in gesehen:
                gesehen.append(m["satz"])
                sagt("music:", m["stand"], m["satz"])
            assert m["stand"] != "fehler" or not sagt("broken off"), m
            return m["stand"] in ("du", "fehler") and m
        m = warte("the person's turn", dran, 1500, 10)
        assert m["stand"] == "du" and m["link"].startswith("/app/"), m
        dauer = round(time.time() - t)
        ma = Panel(self.anna, m["link"].split("/app/")[1])  # what its first page does at the end
        w = websocket.create_connection(ma.url.replace("http", "ws") + "ws", timeout=60, cookie="ingress_session=" + ma.sitzung)
        w.recv()
        w.send(json.dumps({"message_id": "1", "command": "config/onboard_complete", "args": {}}))
        while "message_id" not in (a := json.loads(w.recv())):
            pass
        w.close()
        assert "error_code" not in a, a
        warte("the music there", lambda: stand()["musik"]["stand"] == "da", 120, 3)
        s = self.anna.sup("get", f"/addons/{slug}/stats")
        self.setupapp = slug
        return {"seconds to install": einbau, "rating": i.get("rating"), "memory MB": round(s["memory_usage"] / 1e6), "devices without a room": len(g), "music after s": dauer}

    def trennen(self):
        """a service taken away: Homes is back without it"""
        c, b, _ = self.panel.frag("dienste", {"tun": "trennen", "id": "paperless"})
        assert c == 200, (c, b[:200])
        time.sleep(3)
        warte("Homes without it", lambda: self.panel.frag("napi/dokumente")[0] == 404, 60, 2)

    def zu(self):
        """nobody gets in beside the two doors"""
        out = {}
        for pfad in ("/", "/ha-app", "/ha-app/displays", "/napi/anzeigen", "/napi/kann", "/mcp/haushalt", "/start"):
            c, b, _ = hole("GET", DISPLAY + pfad, kopf={"Remote-User": "anna", "Remote-Groups": "admins", "X-Remote-User-Name": "anna", "X-Remote-User-Groups": "system-admin"})
            out[pfad] = c
            assert c == 404, (pfad, c, b[:200])
        c, b, _ = self.display("GET", key="homes_display_falsch")
        assert c == 401, (c, b)
        c, b, _ = self.panel.frag("displays", {"tun": "neu"}, "http://boese.test")
        assert c == 403, ("another site", c, b)
        return out

    def einstellen(self):
        """the calendars and the list chosen in the panel, without a restart"""
        d = json.loads(self.display("GET")[1])
        assert not d["heute"] and not d["morgen"], "it shows dates nobody chose"
        kal = sorted(s["entity_id"] for s in self.anna.rest("GET", "/api/states") if s["entity_id"].startswith("calendar."))
        c, b, _ = self.panel.frag("wahl", {"kalender": kal, "einkaufsliste": "todo.shopping_list"})
        assert c == 200, (c, b)
        self.anna.rest("POST", "/api/services/todo/add_item", {"entity_id": "todo.shopping_list", "item": "Lauch"})
        warte("the other list", lambda: "Lauch" in [x["text"] for x in json.loads(self.display("GET")[1])["einkauf"]], 40, 2)
        c, b, _ = self.panel.frag("wahl", {"kalender": ["light.bed_light"], "einkaufsliste": ""})
        assert c == 400, ("no calendar, and taken", c, b)
        d = warte("a date", lambda: (x := json.loads(self.display("GET")[1]))["heute"] + x["morgen"] and x, 60, 2)
        return {"calendars": kal, "dates": len(d["heute"]) + len(d["morgen"])}

    def kobo(self):
        """the file for an e-reader, with this house's address in it"""
        c, b, _ = hole("GET", DISPLAY + "/gast/kobo/KoboRoot.tgz")
        assert c == 200, (c, b[:200])
        t = tarfile.open(fileobj=io.BytesIO(b))
        adr = [t.extractfile(m).read().decode().strip() for m in t.getmembers() if m.name.endswith("server.txt")]
        assert adr == [DISPLAY], adr
        return {"MB": round(len(b) / 1e6, 1)}

    def neustart(self):
        """after a restart the display is still in"""
        self.anna.sup("post", f"/addons/{self.app}/restart", None, 300)
        warte("the door again", lambda: hole("GET", DISPLAY + "/healthz")[0] == 200, 180, 1)
        d = warte("its room", lambda: (x := json.loads(self.display("GET")[1])).get("raum") == "Testküche" and not x.get("stumm") and x, 60, 2)
        assert d["timer"], "the timer is gone"

    def sichern(self):
        """a backup brings the display back"""
        b = self.anna.sup("post", "/backups/new/partial", {"name": "homes", "addons": [self.app], "homeassistant": False}, 900)["slug"]
        self.anna.sup("post", f"/addons/{self.app}/uninstall", None, 300)
        c = 0
        try:
            c = hole("GET", DISPLAY + "/healthz", frist=5)[0]
        except Exception:
            pass
        assert c != 200, "it still answers after it was removed"
        t = time.time()
        self.anna.sup("post", f"/backups/{b}/restore/partial", {"addons": [self.app]}, 2400)
        warte("the door after the restore", lambda: hole("GET", DISPLAY + "/healthz")[0] == 200, 600, 5)
        warte("its room", lambda: json.loads(self.display("GET")[1]).get("raum") == "Testküche", 60, 2)
        return {"seconds": round(time.time() - t)}

    def messen(self):
        """what it takes"""
        time.sleep(30)
        s = self.anna.sup("get", f"/addons/{self.app}/stats")
        return {"memory MB": round(s["memory_usage"] / 1e6), "cpu %": s["cpu_percent"]}

    def protokoll(self):
        """its log"""
        c, b, _ = hole("GET", HA + f"/api/hassio/addons/{self.app}/logs?lines=400", kopf={**self.anna.kopf(), "Accept": "text/plain"})
        open(AUS + "/homes.log", "wb").write(b)
        z = b.decode(errors="replace").split("\n")
        schlimm = [x for x in z if "panic" in x or "Fatal" in x]
        assert c == 200 and not schlimm, (c, schlimm[:5])
        return {"lines": len(z)}


def main():
    l = Lauf()
    noetig = [l.erster_start, l.haus, l.einbauen, l.starten, l.koppeln]
    rest = [l.bild, l.schalten, l.einkaufen, l.alltag, l.gast, l.timer, l.kein_admin, l.rechte, l.zu, l.einstellen, l.kobo, l.dienste_falsch, l.kontakte, l.dokumente, l.musik, l.fragen, l.faehigkeiten, l.menue, l.modell, l.archiv, l.setup, l.trennen, l.neustart, l.messen, l.sichern, l.protokoll]
    for f in noetig + rest:
        name = f.__doc__
        try:
            r = f()
            ergebnis.append((name, True, r))
            sagt("OK  ", name, r or "")
        except Exception as e:
            ergebnis.append((name, False, repr(e)[:600]))
            sagt("NOT ", name, repr(e)[:1500])
            traceback.print_exc()
            if f in noetig:
                drinnen("ip -br a", "docker ps -a", "ha supervisor info", "ha core info", "ha supervisor logs | tail -60", "df -h /mnt/data")
                try:
                    l.protokoll()
                except Exception:
                    pass
                break
    json.dump({"token": getattr(getattr(l, "anna", None), "token", ""), "app": getattr(l, "app", ""), "archiv": getattr(l, "archivapp", ""), "setup": getattr(l, "setupapp", "")}, open("/tmp/lauf.json", "w"))
    with open(AUS + "/ergebnis.md", "w") as f:
        f.write("| Step | | Seen |\n|---|---|---|\n")
        for n, ok, r in ergebnis:
            f.write(f"| {n} | {'yes' if ok else '**no**'} | {str(r or '').replace('|', '/')[:400]} |\n")
        offen = len(noetig) + len(rest) - len(ergebnis)
        if offen:
            f.write(f"\n{offen} steps not run.\n")
    print(open(AUS + "/ergebnis.md").read())
    sys.exit(0 if len(ergebnis) == len(noetig) + len(rest) and all(ok for _, ok, _ in ergebnis) else 1)


main()
