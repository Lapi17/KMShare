"""Browser test against a fresh KMShare. Usage: e2e.py <url> <admin password> <screenshot folder>
The served folder has to contain Dokumentumok/{Közös,Titkos}, Képek and Zene, each with an f.txt; language: hu."""
import json
import sys
import urllib.error
import urllib.parse
import urllib.request

from playwright.sync_api import sync_playwright

URL, PW, SHOTS = sys.argv[1:4]
errors = []


def ok(name, cond, info=""):
    print("OK  " if cond else "FAIL", name, "" if cond else info)
    if not cond:
        errors.append(name)


def api(method, path, token="", body=None, head=None):
    req = urllib.request.Request(URL + urllib.parse.quote(path, safe="/?=&%"), method=method,
                                 data=body.encode() if body is not None else None, headers={"X-Auth": token, **(head or {})})
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, r.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "replace")


def token(user, pw):
    return api("POST", "/api/login", body=json.dumps({"username": user, "password": pw}))[1]


def login(page, user, pw):
    page.goto(URL + "/login")
    page.fill("#login input[type=text]", user)
    page.fill("#login input[type=password]", pw)
    page.click("#login input[type=submit]")
    page.wait_for_selector("#listing")


with sync_playwright() as p:
    b = p.chromium.launch(executable_path="/usr/bin/google-chrome")
    ctx = b.new_context(locale="hu-HU", viewport={"width": 1280, "height": 800})
    page = ctx.new_page()
    page.on("pageerror", lambda e: errors.append(str(e)) or print("JS ERROR", e))
    shot = lambda n: (page.wait_for_timeout(350), page.screenshot(path=f"{SHOTS}/{n}.png"))
    page.goto(URL)
    page.wait_for_selector("#login")
    ok("title", page.title() == "KMShare" or "KMShare" in page.title(), page.title())
    shot("1-login")
    login(page, "admin", PW)
    page.wait_for_selector("#km-open")
    ok("sidebar buttons", page.locator("#km-nav button").count() == 3)
    shot("2-files")

    # folder and upload as the first administrator, through the interface
    page.get_by_role("button", name="Új mappa").click()
    page.fill(".card.floating input", "Próba mappa")
    page.locator(".card.floating button[type=submit], .card.floating .card-action button").last.click()
    page.wait_for_selector("#listing .item[aria-label='Próba mappa']")
    page.goto(URL + "/files/" + urllib.parse.quote("Próba mappa") + "/")
    page.wait_for_selector("#upload-button")
    open(SHOTS + "/feltöltés #1.txt", "w").write("tartalom")
    page.wait_for_timeout(400)
    page.locator("#upload-button").click()
    with page.expect_file_chooser() as fc:
        page.locator(".card.floating .action", has_text="Fájl").first.click()
    fc.value.set_files(SHOTS + "/feltöltés #1.txt")
    page.wait_for_selector("#listing .item[aria-label='feltöltés #1.txt']", timeout=8000)
    t = token("admin", PW)
    ok("folder and upload", api("GET", "/api/raw/Próba mappa/feltöltés %231.txt", t) == (200, "tartalom"))
    ok("delete folder", api("DELETE", "/api/resources/Próba mappa", t)[0] == 204)
    page.goto(URL + "/files/")
    page.wait_for_selector("#km-users")

    # users
    page.click("#km-users")
    page.wait_for_selector(".km-user")
    page.get_by_text("Új felhasználó").click()
    form = page.locator(".km-body")
    form.get_by_label("Felhasználónév").fill("anna")
    form.locator("input[autocomplete=new-password]").fill("AnnaJelszo1234")
    form.get_by_text("Feltöltő", exact=True).click()
    form.get_by_text("Csak a kiválasztott mappák").click()
    page.wait_for_selector(".km-dir")
    form.locator(".km-dir", has_text="Dokumentumok").locator(".km-more").click()
    form.get_by_text("Közös", exact=True).click()
    form.get_by_text("Zene", exact=True).click()
    ok("chips", form.locator(".km-chips button").count() == 2)
    shot("3-new-user")
    ok("no stray text", "null" not in form.inner_text())
    form.get_by_text("Felhasználó létrehozása").click()
    ok("asks for confirmation", "saját jelszavadat" in page.locator(".km-msg").inner_text())
    form.locator("input[autocomplete=current-password]").fill(PW)
    form.get_by_text("Felhasználó létrehozása").click()
    page.wait_for_selector(".km-user >> text=anna", timeout=5000)
    ok("list text", "/Dokumentumok/Közös, /Zene" in page.locator(".km-user", has_text="anna").inner_text(), page.locator(".km-users").inner_text())
    shot("4-users")

    a = token("anna", "AnnaJelszo1234")
    names = lambda r: sorted(i["name"] for i in json.loads(r[1]).get("items", []))
    ok("root shows only the way", names(api("GET", "/api/resources/", a)) == ["Dokumentumok", "Zene"], api("GET", "/api/resources/", a))
    ok("parent shows only the allowed", names(api("GET", "/api/resources/Dokumentumok/", a)) == ["Közös"])
    ok("read allowed", api("GET", "/api/raw/Zene/f.txt", a) == (200, "Zene\n"))
    for path in ("/api/raw/Képek/f.txt", "/api/raw/Dokumentumok/Titkos/f.txt", "/api/resources/Dokumentumok/Titkos/", "/api/raw/olvass.md",
                 "/api/resources/Zene/../Képek/", "/api/raw/Zene/..%2FKépek/f.txt", "/api/raw/Zene/%2E%2E/Képek/f.txt"):
        r = api("GET", path, a)
        ok("denied " + path, r[0] in (403, 404), r)
    r = api("GET", "/api/search/?query=f.txt", a)
    ok("search is limited", "Titkos" not in r[1] and "pek" not in r[1] and "Zene" in r[1], r)
    r = api("GET", "/api/raw/Dokumentumok/?algo=zip", a)
    ok("zip is limited", "Titkos" not in r[1] and "f.txt" in r[1])
    ok("upload allowed", api("POST", "/api/resources/Zene/uj.txt", a, "x")[0] == 200)
    ok("mkdir allowed", api("POST", "/api/resources/Zene/Mappa/", a, "")[0] == 200)
    ok("upload elsewhere denied", api("POST", "/api/resources/Képek/uj.txt", a, "x")[0] == 403)
    ok("mkdir in the root denied", api("POST", "/api/resources/Uj/", a, "")[0] == 403)
    ok("overwrite denied", api("POST", "/api/resources/Zene/uj.txt?override=true", a, "y")[0] in (403, 409))
    ok("edit denied", api("PUT", "/api/resources/Zene/uj.txt", a, "y")[0] == 403)
    ok("delete denied", api("DELETE", "/api/resources/Zene/uj.txt", a)[0] == 403)
    ok("rename denied", api("PATCH", "/api/resources/Zene/uj.txt?action=rename&destination=/Zene/b.txt", a)[0] == 403)
    ok("share denied", api("POST", "/api/share/Zene/uj.txt", a, "{}")[0] == 403)
    ok("users denied", api("GET", "/api/users", a)[0] == 403)
    ok("self promotion denied", api("PUT", "/api/users/2", a, json.dumps({"what": "user", "which": ["perm"], "current_password": "AnnaJelszo1234", "data": {"id": 2, "perm": {"admin": True}}}))[0] == 403)
    ok("look denied", api("PUT", "/_km/look", a, "{}")[0] == 403)

    # GHSA-c4fr-5f24-4wrj: Create + Modify must not be enough to delete a folder
    t = token("admin", PW)
    u = json.loads(api("GET", "/api/users/2", t)[1])
    u["perm"].update(create=True, modify=True, delete=False)
    api("PUT", "/api/users/2", t, json.dumps({"what": "user", "which": ["perm"], "current_password": PW, "data": u}))
    for d in ("Zene", "Dokumentumok"):
        r = api("POST", f"/api/resources/{d}?override=true", a, "x")
        ok("upload cannot delete the folder " + d, r[0] == 409 and api("GET", f"/api/resources/{d}/", t)[0] == 200, r)
    ok("the rest is intact", api("GET", "/api/raw/Dokumentumok/Titkos/f.txt", t)[0] == 200)
    ok("editing allowed", api("PUT", "/api/resources/Zene/uj.txt", a, "y")[0] == 200)

    # edit: more rights, all folders; applies to the running session too
    page.locator(".km-user", has_text="anna").click()
    page.wait_for_selector(".km-dir")
    ok("folders are loaded back", form.locator(".km-chips button").count() == 2)
    form.get_by_text("Teljes hozzáférés").click()
    form.get_by_text("Minden mappa").click()
    form.locator("input[autocomplete=current-password]").fill("rossz")
    form.get_by_text("Mentés", exact=True).click()
    page.wait_for_function("document.querySelector('.km-msg').textContent.includes('hibás')")
    form.locator("input[autocomplete=current-password]").fill(PW)
    form.get_by_text("Mentés", exact=True).click()
    page.wait_for_selector(".km-user >> text=Minden mappa")
    ok("new rights", api("DELETE", "/api/resources/Zene/uj.txt", a)[0] == 204 and api("GET", "/api/raw/Képek/f.txt", a)[0] == 200)
    ok("password kept", token("anna", "AnnaJelszo1234").count(".") == 2)
    page.locator(".km-user", has_text="admin").first.click()
    ok("first admin is protected", form.get_by_text("Felhasználó törlése").count() == 0 and form.locator("input[type=checkbox]").first.is_disabled())
    page.keyboard.press("Escape")
    ok("closed", page.locator("#km-panel").count() == 0)

    # appearance
    page.click("#km-open")
    page.get_by_text("Sötét", exact=True).click()
    page.locator(".km-colors button").nth(3).click()
    ok("dark", page.evaluate("document.documentElement.className") == "dark")
    shot("5-personalize")
    page.keyboard.press("Escape")
    page.reload()
    page.wait_for_selector("#listing")
    ok("kept after reload", page.evaluate("document.documentElement.className") == "dark")
    page.click("#km-open")
    page.get_by_text("Alapértelmezett megjelenés visszaállítása").click()
    page.get_by_text("Mindenkinek").click()
    page.locator("#km-panel input[maxlength='40']").fill("Családi KMShare")
    page.locator("#km-panel textarea").first.fill("Üdv nálunk!")
    page.locator("#km-panel .km-code").fill("/* saját */")
    with page.expect_file_chooser() as fc:
        page.get_by_text("Feltöltés", exact=True).last.click()
    fc.value.set_files(SHOTS + "/2-files.png")
    page.wait_for_function("document.documentElement.dataset.kmBg === 'image'")
    ok("upload keeps the unsaved fields", page.locator("#km-panel input[maxlength='40']").input_value() == "Családi KMShare")
    page.locator("#km-panel .km-seg button", has_text="Színátmenet").click()
    page.get_by_text("Mentés", exact=True).click()
    page.wait_for_function("document.querySelector('.km-msg').textContent.includes('Mentve')")
    page.keyboard.press("Escape")
    page.goto(URL + "/settings/users")
    page.wait_for_selector("table")
    shot("6-settings")
    page.goto(URL + "/settings/shares")
    page.wait_for_timeout(500)

    # sharing
    t = token("admin", PW)
    h = json.loads(api("POST", "/api/share/Képek", t, json.dumps({"password": "titok", "expires": "1", "unit": "hours"}))[1])["hash"]
    ok("share needs its password", api("GET", "/api/public/share/" + h)[0] == 401 and api("GET", "/api/public/share/" + h, head={"X-SHARE-PASSWORD": "titok"})[0] == 200)
    h2 = json.loads(api("POST", "/api/share/Képek", t, "{}")[1])["hash"]
    guest = b.new_context(locale="hu-HU", viewport={"width": 1280, "height": 800}).new_page()
    guest.goto(f"{URL}/share/{h2}")
    guest.wait_for_selector(".share")
    guest.wait_for_timeout(400)
    ok("guest has no menu", guest.locator("#km-nav").count() == 0)
    guest.screenshot(path=SHOTS + "/7-share.png")
    guest.goto(URL + "/login")
    guest.wait_for_selector("#km-welcome")
    ok("site name and text", "Családi" in guest.title() and guest.inner_text("#km-welcome") == "Üdv nálunk!")

    mob = b.new_context(**{**p.devices["iPhone 13"], "locale": "hu-HU"}).new_page()
    login(mob, "admin", PW)
    mob.wait_for_timeout(300)
    mob.screenshot(path=SHOTS + "/8-mobile.png")
    mob.click(".menu-button")
    mob.wait_for_timeout(400)
    mob.click("#km-users")
    mob.wait_for_selector(".km-user")
    mob.wait_for_timeout(300)
    mob.screenshot(path=SHOTS + "/9-mobile-users.png")

    page.click("#km-users")
    page.locator(".km-user", has_text="anna").click()
    form.locator("input[autocomplete=current-password]").fill(PW)
    form.get_by_text("Felhasználó törlése").click()
    form.get_by_text("Biztosan törlöd").click()
    page.wait_for_function("document.querySelectorAll('.km-user').length === 1")
    ok("deleted user is locked out", api("GET", "/api/resources/", a)[0] >= 400)
    b.close()
print("FAILED:" if errors else "ALL OK", *errors)
sys.exit(bool(errors))
