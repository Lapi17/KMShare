"""Browser test of "Drives and folders". Usage: drives_e2e.py <url> <admin password> <screenshot folder>
Expects a fresh container with /srv/KMShare/f.txt, /srv/mnt/a/{Filmek/f.txt,Titkos/f.txt}, /srv/mnt/b/f.txt,
/srv/home/anna/{f.txt,.ssh/f.txt} and the settings in /srv/mnt/a/conf; language: hu."""
import json
import sys
import urllib.error
import urllib.parse
import urllib.request

import twostep
from playwright.sync_api import sync_playwright

URL, PW, SHOTS = sys.argv[1:4]
errors = []


def ok(name, cond, info=""):
    print("OK  " if cond else "FAIL", name, "" if cond else info)
    if not cond:
        errors.append(name)


def api(method, path, token="", body=None):
    req = urllib.request.Request(URL + urllib.parse.quote(path, safe="/?=&%"), method=method, data=body.encode() if body is not None else None, headers={"X-Auth": token})
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, r.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "replace")


t = twostep.token(api, "admin", PW)
code = lambda path, tok=None: api("GET", path, tok or t)[0]
names = lambda path, tok=None: sorted(i["name"] for i in json.loads(api("GET", path, tok or t)[1]).get("items", []))
ok("only the default folder at first", names("/api/resources/") == ["KMShare"] and code("/api/raw/mnt/b/f.txt") == 403, names("/api/resources/"))

with sync_playwright() as p:
    b = p.chromium.launch(executable_path="/usr/bin/google-chrome")
    page = b.new_context(locale="hu-HU", viewport={"width": 1280, "height": 800}).new_page()
    page.on("pageerror", lambda e: errors.append(str(e)) or print("JS ERROR", e))
    twostep.login(page, URL, "admin", PW)
    page.click("#km-drives")
    page.wait_for_selector(".km-dir")
    drives = page.locator(".km-tree > .km-dir label > span").evaluate_all("e => e.map(x => x.firstChild.textContent)")
    ok("drives", drives == ["/KMShare", "/home", "/mnt/a", "/mnt/b"], drives)
    page.locator(".km-dir", has_text="/mnt/a").locator(".km-more").click()
    page.get_by_text("Filmek", exact=True).wait_for()
    ok("the settings are not offered", page.locator(".km-tree").get_by_text("conf", exact=True).count() == 0)
    page.get_by_text("Filmek", exact=True).click()
    page.screenshot(path=SHOTS + "/12-drives.png")
    page.get_by_text("Mentés", exact=True).click()
    page.wait_for_selector("#listing .item[aria-label=mnt]")
    ok("folder shared", code("/api/raw/mnt/a/Filmek/f.txt") == 200 and names("/api/resources/mnt/") == ["a"] and names("/api/resources/mnt/a/") == ["Filmek"])
    ok("the rest is hidden", code("/api/raw/mnt/a/Titkos/f.txt") == 403 and code("/api/raw/mnt/b/f.txt") == 403)
    r = api("GET", "/api/search/?query=f.txt", t)[1]
    ok("search", "Filmek" in r and "Titkos" not in r and "/b/" not in r, r)
    ok("shared folder is fixed", api("DELETE", "/api/resources/mnt/a/Filmek", t)[0] == 403 and api("DELETE", "/api/resources/mnt/a", t)[0] == 403
       and api("PATCH", "/api/resources/mnt/a/Filmek?action=rename&destination=/mnt/a/Filmek2", t)[0] == 403)
    ok("work inside", api("POST", "/api/resources/mnt/a/Filmek/uj/", t, "")[0] == 200 and api("DELETE", "/api/resources/mnt/a/Filmek/uj", t)[0] == 204)
    ok("not next to it", api("POST", "/api/resources/mnt/a/uj/", t, "")[0] == 403 and api("POST", "/api/resources/uj/", t, "")[0] == 403)
    h = json.loads(api("POST", "/api/share/mnt/a/Filmek", t, "{}")[1])["hash"]
    ok("link works", api("GET", "/api/public/share/" + h)[0] == 200)

    # the whole drives, then back
    page.click("#km-drives")
    page.wait_for_selector(".km-dir")
    page.locator(".km-tree").get_by_text("/mnt/a").click()
    page.locator(".km-tree").get_by_text("/mnt/b").click()
    page.get_by_text("Mentés", exact=True).click()
    page.locator("#km-panel").wait_for(state="detached")
    page.wait_for_selector("#listing")
    ok("whole drives", code("/api/raw/mnt/b/f.txt") == 200 and code("/api/raw/mnt/a/Titkos/f.txt") == 200)
    ok("the settings of KMShare stay closed", code("/api/raw/mnt/a/conf/kmshare.db") == 403 and code("/api/resources/mnt/a/conf/") == 403
       and "conf" not in names("/api/resources/mnt/a/") and api("PUT", "/api/resources/mnt/a/conf/folders.json", t, "{}")[0] == 403
       and api("DELETE", "/api/resources/mnt/a/conf", t)[0] == 403)
    ok("nor in an archive", "kmshare.db" not in api("GET", "/api/raw/mnt/a/?algo=tar", t)[1])

    # a user with the right to everything still sees only what is shared
    d = json.loads(api("GET", "/api/settings", t)[1])["defaults"]
    d.update(username="bela", password="BelaJelszo1234", scope="/", rules=[], commands=[])
    ok("user", api("POST", "/api/users", t, json.dumps({"what": "user", "which": [], "current_password": PW, "data": d}))[0] == 201)
    u = twostep.token(api, "bela", "BelaJelszo1234")
    ok("user cannot choose", api("GET", "/_km/drives", u)[0] == 403 and api("PUT", "/_km/drives", u, '{"paths":[]}')[0] == 403)
    ok("choice", api("PUT", "/_km/drives", t, '{"paths":["/mnt/b"]}')[0] == 200)
    ok("takes effect at once, also for users and links", code("/api/raw/mnt/b/f.txt", u) == 200 and code("/api/raw/mnt/a/Filmek/f.txt", u) == 403
       and api("GET", "/api/public/share/" + h)[0] == 403 and names("/api/resources/", u) == ["mnt"])
    for bad in ('{"paths":["/"]}', '{"paths":["/mnt/a/conf"]}', '{"paths":["/mnt/../etc"]}', '{"paths":["/nincs"]}', "{}"):
        ok("refused " + bad, api("PUT", "/_km/drives", t, bad)[0] == 400)
    ok("home", api("PUT", "/_km/drives", t, '{"paths":["/home","/mnt/a"]}')[0] == 200 and code("/api/raw/home/anna/f.txt") == 200)
    ok("the keys stay closed", code("/api/raw/home/anna/.ssh/f.txt") == 403 and names("/api/resources/home/anna/") == ["f.txt"]
       and api("DELETE", "/api/resources/home/anna", t)[0] == 403)
    ok("two-step secrets stay closed", code("/api/raw/mnt/a/conf/twofactor.json") == 403)
    page.goto(URL + "/files/")
    page.click("#km-users")
    page.locator(".km-user", has_text="bela").click()
    page.get_by_text("Csak a kiválasztott mappák").click()
    page.on("dialog", lambda d: d.accept())
    page.get_by_text("További meghajtó vagy mappa megosztása...").click()
    page.locator(".km-tree").get_by_text("/mnt/b").wait_for()
    ok("drives from the user editor", True)
    b.close()
print("FAILED:" if errors else "ALL OK", *errors)
sys.exit(bool(errors))
