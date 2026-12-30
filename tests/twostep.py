"""Two-step sign-in for the browser tests."""
import base64
import hashlib
import hmac
import json
import struct
import time

RECOVERY = {}  # username -> unused recovery codes


def totp(secret):
    key = base64.b32decode(secret.replace(" ", ""))
    mac = hmac.new(key, struct.pack(">Q", int(time.time()) // 30), hashlib.sha1).digest()
    n = struct.unpack(">I", mac[mac[19] & 15:][:4])[0] & 0x7FFFFFFF
    return f"{n % 1000000:06d}"


def token(api, user, pw):
    """Signs in through the API; sets the second step up at the first time."""
    status, text = api("POST", "/api/login", body=json.dumps({"username": user, "password": pw}))
    if status != 428:
        return text
    step = json.loads(text)
    code = totp(step["secret"]) if step["step"] == "setup" else RECOVERY[user].pop()
    status, text = api("POST", "/_km/2fa", body=json.dumps({"ticket": step["ticket"], "code": code}))
    out = json.loads(text)
    if out.get("recovery"):
        RECOVERY[user] = out["recovery"]
    return out.get("token", "")


def login(page, url, user, pw, shot=None):
    page.goto(url + "/login")
    page.fill("#login input[type=text]", user)
    page.fill("#login input[type=password]", pw)
    page.click("#login input[type=submit]")
    page.wait_for_selector(".km-otp")
    if page.locator(".km-key").count():
        if shot:
            page.wait_for_timeout(300)
            page.screenshot(path=shot)
        page.fill(".km-otp", "000000")
        page.click("#km-panel button[type=submit]")
        page.locator(".km-msg.km-bad").wait_for()
        page.fill(".km-otp", totp(page.inner_text(".km-key")))
        page.click("#km-panel button[type=submit]")
        RECOVERY[user] = page.inner_text(".km-codes").split()
        page.locator("#km-panel .km-main").click()
    else:
        page.fill(".km-otp", RECOVERY[user].pop())
        page.click("#km-panel button[type=submit]")
    page.wait_for_selector("#listing")
