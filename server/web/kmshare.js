/* KMShare interface: applies the appearance and adds the personalization panel to File Browser.
   Loaded in <head>, before the application starts, so there is no flash of another theme. */
(() => {
  "use strict";
  const root = document.documentElement;
  const KM = window.KMShare;
  const FB = window.FileBrowser;
  let site = KM.look;
  let siteMode = FB.Theme || "auto";

  // ------------------------------------------------------------ language
  const HU = {
    "Personalize": "Testreszabás", "Shares": "Megosztások", "My view": "Saját nézet", "For everyone": "Mindenkinek",
    "Only in this browser, saved immediately.": "Csak ebben a böngészőben, azonnal mentve.",
    "Default look for every user and for the shared pages.": "Alapértelmezett megjelenés minden felhasználónak és a megosztott oldalakon.",
    "Theme": "Téma", "Automatic": "Automatikus", "Light": "Világos", "Dark": "Sötét", "Accent color": "Kiemelőszín",
    "Custom color": "Egyéni szín", "Background": "Háttér", "Plain": "Egyszínű", "Gradient": "Színátmenet", "Image": "Kép",
    "Rounding": "Lekerekítés", "Spacing": "Sorköz", "Comfortable": "Kényelmes", "Compact": "Tömör", "Font": "Betűtípus",
    "System": "Rendszer", "Rounded": "Kerekített", "Serif": "Talpas", "Monospace": "Írógép", "Text size": "Betűméret",
    "Restore the default look": "Alapértelmezett megjelenés visszaállítása", "Name": "Név", "Logo": "Logó",
    "Background image": "Háttérkép", "Upload": "Feltöltés", "Remove": "Törlés", "PNG, JPEG, WebP or GIF, at most {} MB": "PNG, JPEG, WebP vagy GIF, legfeljebb {} MB",
    "Welcome text on the sign-in page": "Üdvözlő szöveg a belépőoldalon", "Custom CSS": "Egyéni CSS", "Save": "Mentés",
    "Saved.": "Mentve.", "Saving failed: {}": "Nem sikerült menteni: {}", "The image is too large.": "A kép túl nagy.",
    "Close": "Bezárás", "Built on File Browser (Apache 2.0)": "A File Browserre épül (Apache 2.0)",
    "The name cannot be empty.": "A név nem lehet üres.", "Upload a background image first.": "Előbb tölts fel egy háttérképet.",
    "Sign-in page": "Belépőoldal", "How the sign-in page looks for everyone.": "Így látja mindenki a belépőoldalt.",
    "Title": "Cím", "Show the title": "Cím megjelenítése", "Show the logo": "Logó megjelenítése", "Logo size": "Logó mérete",
    "Own logo for the sign-in page": "Külön logó a belépőoldalra", "Own background image for the sign-in page": "Külön háttérkép a belépőoldalra",
    "Position": "Elhelyezés", "Left": "Bal", "Center": "Közép", "Right": "Jobb", "Box": "Doboz", "Solid": "Tömör", "Glass": "Üveg", "None": "Nincs",
    "As the site": "Mint az oldal", "Same color as the site": "Az oldal színével egyezik", "Preview": "Előnézet", "Sign in": "Belépés",
    "Drives and folders": "Meghajtók és mappák", "Tick the drives or folders to share. Everything else stays hidden from everybody, including you.": "Pipáld ki a megosztandó meghajtókat vagy mappákat. Minden más rejtve marad mindenki elől, előled is.",
    "Shared now": "Most megosztva", "Nothing is shared yet.": "Még semmi nincs megosztva.", "{} free": "{} szabad", "read only": "csak olvasható", "no access": "nincs hozzáférés",
    "No drive is attached to KMShare.": "Nincs meghajtó a KMShare-hez csatolva.", "The access of the users within these is set at Users.": "Hogy ezen belül ki mihez fér hozzá, azt a Felhasználóknál állíthatod be.",
    "Everything": "Minden", "part of a drive": "egy meghajtó mappája",
    "Share more drives or folders...": "További meghajtó vagy mappa megosztása...", "Only the shared folders are listed here.": "Itt csak a már megosztott mappák látszanak.",
    "Two-step sign-in": "Kétlépcsős azonosítás", "Two-step sign-in is required": "Kétlépcsős azonosítás kötelező",
    "Enter the 6-digit code of your authenticator app.": "Írd be a hitelesítő alkalmazásodban látható 6 számjegyű kódot.",
    "Lost your phone? Enter one of your recovery codes here.": "Elveszett a telefonod? Ide az egyik tartalékkódodat is beírhatod.",
    "Your account needs a second step besides the password. It takes a minute.": "A fiókodhoz a jelszó mellé egy második lépés is kell. Egy perc az egész.",
    "1. Install an authenticator app on your phone (Google Authenticator, Aegis, 2FAS...).": "1. Telepíts egy hitelesítő alkalmazást a telefonodra (Google Authenticator, Aegis, 2FAS...).",
    "2. Scan this code with it, or type the key in:": "2. Olvasd be vele ezt a kódot, vagy írd be a kulcsot:",
    "3. Enter the 6-digit code that the app shows:": "3. Írd be az alkalmazásban megjelenő 6 számjegyű kódot:",
    "Open in the authenticator app of this device": "Megnyitás az eszköz hitelesítő alkalmazásában", "Code": "Kód", "Next": "Tovább", "Cancel": "Mégse",
    "Save your recovery codes": "Mentsd el a tartalékkódjaidat", "If you lose your phone, each of these lets you in once. They are not shown again.": "Ha elveszik a telefonod, ezekkel léphetsz be, mindegyikkel egyszer. Többször nem jelennek meg.",
    "Copy": "Másolás", "Copied.": "Másolva.", "I have saved them": "Elmentettem", "Wrong code.": "Hibás kód.", "Too many wrong attempts, try again in 15 minutes.": "Túl sok hibás próbálkozás, próbáld újra 15 perc múlva.",
    "Time is up, sign in again.": "Lejárt az idő, lépj be újra.", "It is on.": "Be van kapcsolva.", "It is off.": "Ki van kapcsolva.", "Unused recovery codes: {}": "Felhasználatlan tartalékkódok: {}",
    "The administrator requires it for your account.": "Az adminisztrátor kötelezővé tette a fiókodhoz.", "Turn on": "Bekapcsolás", "Turn off": "Kikapcsolás", "Your password": "A jelszavad",
    "Set up again (new phone, new recovery codes)": "Beállítás újra (új telefon, új tartalékkódok)", "You will have to sign in again.": "Utána újra be kell lépned.", "Wrong password.": "Hibás jelszó.",
    "on": "bekapcsolva", "not set up yet": "még nincs beállítva", "off": "kikapcsolva", "Reset (lost phone)": "Visszaállítás (elveszett telefon)", "They can set it up again at the next sign-in.": "A következő belépéskor újra beállíthatja.", "There are no folders in it.": "Nincs benne mappa.",
    "Users": "Felhasználók", "New user": "Új felhasználó", "Edit": "Szerkesztés", "Back": "Vissza", "Create user": "Felhasználó létrehozása",
    "Delete user": "Felhasználó törlése", "Really delete? Click again.": "Biztosan törlöd? Kattints újra.",
    "The user's files are kept.": "A felhasználó fájljai megmaradnak.",
    "Administrator": "Adminisztrátor", "(you)": "(te)", "All folders": "Minden mappa", "Only the selected folders": "Csak a kiválasztott mappák",
    "Username": "Felhasználónév", "Password": "Jelszó", "New password (empty: unchanged)": "Új jelszó (üresen: nem változik)",
    "At least {} characters": "Legalább {} karakter", "Generate": "Generálás",
    "Can do everything and manage the users": "Mindent megtehet, és kezeli a felhasználókat",
    "Permissions": "Jogosultságok", "Quick choice": "Gyors választás", "Read only": "Csak olvasás", "Uploader": "Feltöltő", "Full access": "Teljes hozzáférés",
    "Open and download files": "Fájlok megnyitása és letöltése (olvasás)", "Upload, create files and folders": "Feltöltés, mappa és fájl létrehozása",
    "Edit and overwrite files": "Fájlok szerkesztése és felülírása", "Rename and move": "Átnevezés és áthelyezés", "Delete files and folders": "Fájlok és mappák törlése",
    "Share with a link": "Megosztás hivatkozással", "Change the own password": "Saját jelszó módosítása",
    "Without the first permission only the file names are visible.": "Az első jog nélkül csak a fájlnevek látszanak.",
    "Accessible folders": "Elérhető mappák", "There are no folders yet.": "Még nincsenek mappák.", "Select at least one folder.": "Válassz ki legalább egy mappát.",
    "This user has custom rules. They are kept until you change the folders.": "Ennek a felhasználónak egyéni szabályai vannak. Megmaradnak, amíg nem módosítod a mappákat.",
    "Your own password (confirmation)": "A saját jelszavad (megerősítés)", "Enter your own password to confirm.": "A megerősítéshez írd be a saját jelszavadat.",
    "Your own password is wrong.": "A saját jelszavad hibás.", "Enter a username.": "Írj be egy felhasználónevet.", "This username is already taken.": "Ez a felhasználónév már foglalt.",
    "The password is too short.": "A jelszó túl rövid.", "No access": "Nincs hozzáférés", "Folder names only": "Csak a nevek látszanak",
    "Leave without saving the changes?": "Elveted a nem mentett módosításokat?",
  };
  const user = () => {
    try {
      const part = localStorage.getItem("jwt").split(".")[1].replace(/-/g, "+").replace(/_/g, "/");
      return JSON.parse(new TextDecoder().decode(Uint8Array.from(atob(part), (c) => c.charCodeAt(0)))).user || null;
    } catch { return null; }
  };
  const t = (text, value) => {
    const lang = root.lang && document.body && document.querySelector("#app > *") ? root.lang : (user()?.locale || navigator.language);
    return ((/^hu/i.test(lang) && HU[text]) || text).replace("{}", value ?? "");
  };

  // ------------------------------------------------------------ appearance
  const KEY = "kmshare.view";
  const FONTS = {
    system: 'system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif',
    rounded: 'ui-rounded, "SF Pro Rounded", "Nunito", "Quicksand", "Varela Round", "Comfortaa", system-ui, sans-serif',
    serif: 'ui-serif, "Iowan Old Style", Charter, Georgia, "Times New Roman", serif',
    mono: 'ui-monospace, "SF Mono", "Cascadia Code", Menlo, Consolas, "DejaVu Sans Mono", monospace',
  };
  const ALLOWED = {
    accent: (v) => /^#[0-9a-f]{6}$/i.test(v), mode: (v) => ["auto", "light", "dark"].includes(v),
    background: (v) => ["plain", "gradient", "image"].includes(v), density: (v) => ["comfortable", "compact"].includes(v),
    font: (v) => Object.hasOwn(FONTS, v), radius: (v) => Number.isInteger(v) && v >= 0 && v <= 24,
    fontSize: (v) => Number.isInteger(v) && v >= 13 && v <= 19,
  };
  const readMine = () => {
    const out = {};
    try {
      const saved = JSON.parse(localStorage.getItem(KEY)) || {};
      for (const k in ALLOWED) if (k in saved && ALLOWED[k](saved[k])) out[k] = saved[k];
    } catch { /* damaged or missing: the site's look applies */ }
    return out;
  };
  let mine = readMine();
  let draft = null; // the administrator's unsaved changes

  const onAccent = (hex) => {
    const n = parseInt(hex.slice(1), 16);
    return 299 * (n >> 16) + 587 * ((n >> 8) & 255) + 114 * (n & 255) > 165000 ? "#16181d" : "#ffffff";
  };
  const darkQuery = matchMedia("(prefers-color-scheme: dark)");
  const current = () => (draft ? { ...site, ...draft } : { ...site, mode: siteMode, ...mine });
  const onLogin = () => location.pathname === "/login";
  const loginLook = (v) => ({ ...v, accent: v.loginAccent || v.accent, mode: v.loginMode === "site" ? v.mode : v.loginMode,
    background: v.loginBackground === "site" ? v.background : v.loginBackground,
    picture: v.loginBackground === "image" ? "login-wallpaper" : "wallpaper" });
  const apply = () => {
    const v = onLogin() ? loginLook(current()) : current();
    const mode = v.mode === "auto" ? (darkQuery.matches ? "dark" : "light") : v.mode;
    if (root.className !== mode) root.className = mode; // File Browser keeps the theme in the class
    const picture = v.picture || "wallpaper";
    const bg = v.background === "image" && !site[picture === "wallpaper" ? "wallpaper" : "loginWallpaper"] ? "gradient" : v.background;
    root.dataset.kmBg = bg;
    root.dataset.kmDensity = v.density;
    const set = (k, val) => root.style.setProperty(k, val);
    set("--km-accent", v.accent);
    set("--km-on-accent", onAccent(v.accent));
    set("--km-radius", v.radius + "px");
    set("--km-font", FONTS[v.font]);
    set("--km-size", v.fontSize + "px");
    set("--km-wallpaper", bg === "image" ? `url("/_km/${picture}?v=${site.rev}")` : "none");
    set("--km-version", JSON.stringify(`KMShare ${KM.version}`));
    document.querySelector('meta[name="theme-color"]')?.setAttribute("content", v.accent);
  };
  apply();
  darkQuery.addEventListener("change", apply);
  window.addEventListener("storage", (e) => { if (e.key === KEY) { mine = readMine(); apply(); } });

  // ------------------------------------------------------------ small helpers
  const el = (tag, props = {}, ...kids) => {
    const n = document.createElement(tag);
    for (const [k, v] of Object.entries(props)) {
      if (k.startsWith("on")) n.addEventListener(k.slice(2), v);
      else if (k === "class") n.className = v;
      else if (k in n && k !== "list") n[k] = v;
      else n.setAttribute(k, v);
    }
    n.append(...kids.filter((x) => x != null));
    return n;
  };
  const icon = (name) => el("i", { class: "material-icons", ariaHidden: "true" }, name);

  // ------------------------------------------------------------ personalization panel
  const SWATCHES = ["#4f6ef7", "#2196f3", "#0d9488", "#16a34a", "#d97706", "#e11d48", "#9333ea", "#475569"];
  let panel = null;
  let tab = "mine";

  const seg = (label, options, value, pick) => {
    const row = el("div", { class: "km-seg", role: "group", ariaLabel: label });
    for (const [id, text] of options) {
      row.append(el("button", { type: "button", ariaPressed: String(id === value), onclick: (e) => {
        if (pick(id) === false) return;
        row.querySelectorAll("button").forEach((b) => (b.ariaPressed = String(b === e.currentTarget)));
      } }, t(text)));
    }
    return field(label, row);
  };
  const field = (label, ...kids) => el("div", { class: "km-field" }, el("div", { class: "km-label" }, t(label)), ...kids);
  const range = (label, min, max, value, pick) => {
    const out = el("output", {}, value + " px");
    return field(label, el("div", { class: "km-range" }, el("input", { type: "range", min, max, value, ariaLabel: t(label),
      oninput: (e) => { out.textContent = e.target.value + " px"; pick(Number(e.target.value)); } }), out));
  };
  const colors = (value, pick) => {
    const row = el("div", { class: "km-colors" });
    const mark = (c) => row.querySelectorAll("button").forEach((b) => (b.ariaPressed = String(b.dataset.color === c)));
    for (const c of SWATCHES) {
      const b = el("button", { type: "button", title: c, ariaLabel: c, onclick: () => { pick(c); mark(c); custom.value = c; } });
      b.dataset.color = c;
      b.style.background = c;
      row.append(b);
    }
    const custom = el("input", { type: "color", value, title: t("Custom color"), ariaLabel: t("Custom color"),
      oninput: (e) => { pick(e.target.value); mark(e.target.value); } });
    row.append(custom);
    mark(value);
    return field("Accent color", row);
  };
  const flag = (label, value, pick) => el("label", { class: "km-check" }, el("input", { type: "checkbox", checked: value, onchange: (e) => pick(e.target.checked) }), el("span", {}, t(label)));
  // the controls that both tabs share
  const lookFields = (v, set) => [
    seg("Theme", [["auto", "Automatic"], ["light", "Light"], ["dark", "Dark"]], v.mode, (x) => set("mode", x)),
    colors(v.accent, (x) => set("accent", x)),
    seg("Background", [["plain", "Plain"], ["gradient", "Gradient"], ...(site.wallpaper || draft ? [["image", "Image"]] : [])], v.background, (x) => {
      if (x === "image" && !site.wallpaper) { say(t("Upload a background image first."), true); return false; }
      return set("background", x);
    }),
    range("Rounding", 0, 24, v.radius, (x) => set("radius", x)),
    range("Text size", 13, 19, v.fontSize, (x) => set("fontSize", x)),
    seg("Spacing", [["comfortable", "Comfortable"], ["compact", "Compact"]], v.density, (x) => set("density", x)),
    seg("Font", [["system", "System"], ["rounded", "Rounded"], ["serif", "Serif"], ["mono", "Monospace"]], v.font, (x) => set("font", x)),
  ];

  const say = (text, bad) => {
    const m = panel?.querySelector(".km-msg");
    if (!m) return;
    m.textContent = text;
    m.classList.toggle("km-bad", !!bad);
  };
  const send = async (method, path, body) => {
    const res = await fetch("/_km/" + path, { method, body, headers: { "X-Auth": localStorage.getItem("jwt") || "" } });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || res.status);
    site = data;
    return data;
  };

  const image = (label, path, key, mb) => {
    const input = el("input", { type: "file", accept: "image/png,image/jpeg,image/webp,image/gif", hidden: true, onchange: async () => {
      const f = input.files[0];
      input.value = "";
      if (!f) return;
      if (f.size > mb << 20) return say(t("The image is too large."), true);
      await change("PUT", f);
    } });
    const change = async (method, body) => {
      try {
        await send(method, path, body);
        if (key === "wallpaper") draft.background = site.background;
        if (key === "loginWallpaper") draft.loginBackground = site.loginBackground;
        if (key === "logo") document.querySelectorAll("header img, #login img").forEach((i) => (i.src = "/static/img/logo.svg?v=" + site.rev));
        apply();
        draw();
        say(t("Saved."));
      } catch (e) { say(t("Saving failed: {}", e.message), true); }
    };
    return field(label, el("div", { class: "km-row" },
      el("button", { type: "button", class: "km-btn", onclick: () => input.click() }, t("Upload")),
      site[key] ? el("button", { type: "button", class: "km-btn km-quiet", onclick: () => change("DELETE") }, t("Remove")) : null, input),
    el("small", {}, t("PNG, JPEG, WebP or GIF, at most {} MB", mb)));
  };

  const draw = () => {
    const body = panel.querySelector(".km-body");
    body.replaceChildren();
    panel.querySelectorAll("[data-tab]").forEach((b) => (b.ariaPressed = String(b.dataset.tab === tab)));
    say("");
    if (tab === "mine") {
      const set = (k, v) => { mine[k] = v; localStorage.setItem(KEY, JSON.stringify(mine)); apply(); };
      body.append(el("p", {}, t("Only in this browser, saved immediately.")), ...lookFields(current(), set),
        el("button", { type: "button", class: "km-btn km-quiet", onclick: () => { mine = {}; localStorage.removeItem(KEY); apply(); draw(); } }, t("Restore the default look")));
      return;
    }
    const refresh = () => { apply(); preview?.update(); };
    const set = (k, v) => { draft[k] = v; draft.dirty = true; refresh(); };
    const text = (tag, key, props) => el(tag, { class: "km-input", value: draft[key], oninput: (e) => set(key, e.target.value), ...props });
    const done = el("button", { type: "button", class: "km-btn km-main", onclick: save }, t("Save"));
    let preview = null;
    if (tab === "login") {
      preview = loginPreview();
      const same = flag("Same color as the site", !draft.loginAccent, (on) => { set("loginAccent", on ? "" : draft.accent); draw(); });
      body.append(el("p", {}, t("How the sign-in page looks for everyone.")), field("Preview", preview.node),
        el("div", { class: "km-field km-checks" }, flag("Show the logo", draft.loginShowLogo, (x) => set("loginShowLogo", x)), flag("Show the title", draft.loginShowTitle, (x) => set("loginShowTitle", x))),
        image("Own logo for the sign-in page", "login-logo", "loginLogo", 2),
        range("Logo size", 32, 200, draft.loginLogoSize, (x) => set("loginLogoSize", x)),
        field("Title", text("input", "loginTitle", { maxLength: 60, placeholder: draft.name, ariaLabel: t("Title") })),
        field("Welcome text on the sign-in page", text("textarea", "loginText", { maxLength: 300, rows: 2, ariaLabel: t("Welcome text on the sign-in page") })),
        seg("Position", [["left", "Left"], ["center", "Center"], ["right", "Right"]], draft.loginLayout, (x) => set("loginLayout", x)),
        seg("Box", [["solid", "Solid"], ["glass", "Glass"], ["none", "None"]], draft.loginCard, (x) => set("loginCard", x)),
        seg("Theme", [["site", "As the site"], ["auto", "Automatic"], ["light", "Light"], ["dark", "Dark"]], draft.loginMode, (x) => set("loginMode", x)),
        same, draft.loginAccent ? colors(draft.loginAccent, (x) => set("loginAccent", x)) : el("div", { class: "km-field" }),
        seg("Background", [["site", "As the site"], ["plain", "Plain"], ["gradient", "Gradient"], ["image", "Image"]], draft.loginBackground, (x) => {
          if (x === "image" && !site.loginWallpaper) { say(t("Upload a background image first."), true); return false; }
          return set("loginBackground", x);
        }),
        image("Own background image for the sign-in page", "login-wallpaper", "loginWallpaper", 10), done);
      preview.update();
      return;
    }
    body.append(el("p", {}, t("Default look for every user and for the shared pages.")),
      field("Name", text("input", "name", { maxLength: 40, ariaLabel: t("Name") })),
      image("Logo", "logo", "logo", 2), ...lookFields(draft, set), image("Background image", "wallpaper", "wallpaper", 10),
      field("Custom CSS", text("textarea", "customCss", { rows: 5, spellcheck: false, class: "km-input km-code", ariaLabel: t("Custom CSS") })), done);
  };

  // a small sign-in page that follows the unsaved changes
  const loginPreview = () => {
    const logo = el("img", { alt: "" }), title = el("b"), welcome = el("p");
    const box = el("div", { class: "km-pv-box" }, logo, title, welcome, el("i"), el("i"), el("span", {}, t("Sign in")));
    const node = el("div", { class: "km-pv" }, box);
    const update = () => {
      const v = loginLook(draft);
      const mode = v.mode === "auto" ? (darkQuery.matches ? "dark" : "light") : v.mode;
      const bg = v.background === "image" && !(v.picture === "wallpaper" ? site.wallpaper : site.loginWallpaper) ? "gradient" : v.background;
      Object.assign(node.dataset, { mode, bg, layout: draft.loginLayout, card: draft.loginCard });
      node.style.setProperty("--pv-accent", v.accent);
      node.style.setProperty("--pv-on", onAccent(v.accent));
      node.style.setProperty("--pv-image", `url("/_km/${v.picture}?v=${site.rev}")`);
      logo.src = (site.loginLogo ? "/_km/login-logo" : "/static/img/logo.svg") + "?v=" + site.rev;
      logo.hidden = !draft.loginShowLogo;
      logo.style.height = draft.loginLogoSize / 2.4 + "px";
      title.textContent = draft.loginTitle.trim() || draft.name;
      title.hidden = !draft.loginShowTitle;
      welcome.textContent = draft.loginText.trim();
      welcome.hidden = !draft.loginText.trim();
    };
    return { node, update };
  };

  const startDraft = async () => {
    let css = "";
    try { const r = await fetch("/_km/custom.css", { cache: "no-store" }); if (!r.ok) throw new Error(r.status); css = await r.text(); }
    catch (e) { say(t("Saving failed: {}", e.message), true); return false; } // never overwrite CSS that could not be read
    draft = { ...site, customCss: css, name: FB.Name || "KMShare", mode: siteMode, dirty: false };
    return true;
  };
  const save = async () => {
    draft.name = draft.name.trim();
    if (!draft.name) return say(t("The name cannot be empty."), true);
    const { dirty, ...data } = draft;
    try {
      await send("PUT", "look", JSON.stringify(data));
      siteMode = draft.mode;
      FB.Name = draft.name;
      draft.dirty = false;
      let link = document.querySelector('link[href^="/_km/custom.css"]');
      if (!link) document.head.append((link = el("link", { rel: "stylesheet" })));
      link.href = "/_km/custom.css?v=" + site.rev;
      apply();
      say(t("Saved."));
    } catch (e) { say(t("Saving failed: {}", e.message), true); }
  };
  const leaveDraft = () => {
    if (draft?.dirty && !confirm(t("Leave without saving the changes?"))) return false;
    draft = null;
    apply();
    return true;
  };

  let leave = null; // asked before closing; false keeps the panel open
  const close = () => {
    if (!panel || (leave && !leave())) return;
    panel.remove();
    panel = leave = null;
    document.removeEventListener("keydown", keys, true);
  };
  // File Browser has global shortcuts (Delete, Ctrl+A...): they must not reach the files behind the panel
  const keys = (e) => {
    if (e.key === "Escape") { e.preventDefault(); close(); }
    e.stopPropagation();
  };
  const shell = (title, tabs, beforeClose) => {
    leave = beforeClose;
    panel = el("div", { id: "km-panel", onpointerdown: (e) => { if (e.target === panel) close(); } },
      el("section", { role: "dialog", ariaModal: "true", ariaLabel: t(title) },
        el("div", { class: "km-head" }, el("h2", {}, t(title)),
          el("button", { type: "button", class: "action", ariaLabel: t("Close"), title: t("Close"), onclick: close }, icon("close"))),
        tabs, el("div", { class: "km-body" }), el("div", { class: "km-msg", role: "status" }),
        el("div", { class: "km-foot" }, `KMShare ${KM.version} · ` + t("Built on File Browser (Apache 2.0)"))));
    document.body.append(panel);
    document.addEventListener("keydown", keys, true);
    panel.querySelector(".km-head button").focus();
  };
  const open = () => {
    if (panel) return;
    tab = "mine";
    const tabs = user()?.perm?.admin ? el("div", { class: "km-seg km-tabs" }, ...[["mine", "My view"], ["site", "For everyone"], ["login", "Sign-in page"]].map(([id, text]) => {
      const b = el("button", { type: "button", onclick: async () => {
        if (id === tab || (id === "mine" ? !leaveDraft() : !draft && !(await startDraft()))) return;
        if (!panel) { draft = null; return; }
        tab = id;
        apply();
        draw();
      } }, t(text));
      b.dataset.tab = id;
      return b;
    })) : null;
    shell("Personalize", tabs, leaveDraft);
    draw();
  };

  // ------------------------------------------------------------ users (administrators)
  // Everything here is stored and enforced by File Browser; this is only a simpler editor for it.
  const PERMS = [["download", "Open and download files"], ["create", "Upload, create files and folders"], ["modify", "Edit and overwrite files"],
    ["rename", "Rename and move"], ["delete", "Delete files and folders"], ["share", "Share with a link"]];
  const PRESETS = [["Read only", ["download"]], ["Uploader", ["download", "create"]], ["Full access", PERMS.map((p) => p[0])]];
  const fb = async (method, path, body) => {
    const res = await fetch("/api/" + path, { method, body: body && JSON.stringify(body), headers: { "X-Auth": localStorage.getItem("jwt") || "" } });
    const text = await res.text();
    if (res.status === 401) location.assign("/login"); // the session has ended, for example by changing the own password
    if (!res.ok) throw new Error(text.trim() || res.status);
    try { return JSON.parse(text); } catch { return null; }
  };

  const km = async (method, path, data) => {
    const signIn = method === "POST" && path === "2fa"; // here the stored token may be an old, ended one
    const res = await fetch("/_km/" + path, { method, body: data && JSON.stringify(data), headers: signIn ? {} : { "X-Auth": localStorage.getItem("jwt") || "" } });
    if (res.status === 401 && !signIn) location.assign("/login");
    const text = await res.text();
    let out = {};
    try { out = JSON.parse(text); } catch { /* File Browser answers with plain text */ }
    if (!res.ok) throw Object.assign(new Error(out.error || text.trim() || res.status), { status: res.status, data: out });
    return out;
  };

  // ------------------------------------------------------------ two-step sign-in
  const codeError = (e) => t(e.status === 403 ? "Wrong code." : e.status === 429 ? "Too many wrong attempts, try again in 15 minutes." : e.status === 410 ? "Time is up, sign in again." : e.message);
  const codeInput = () => el("input", { class: "km-input km-otp", autocomplete: "one-time-code", autocapitalize: "off", spellcheck: false, maxLength: 20, ariaLabel: t("Code") });
  // draws the second step into body and calls done(token) when it is complete
  const secondStep = (body, msg, data, done) => {
    const input = codeInput();
    const next = el("button", { type: "submit", class: "km-btn km-main" }, t("Next"));
    const show = (text, bad) => { msg.textContent = text; msg.classList.toggle("km-bad", !!bad); };
    const form = el("form", { onsubmit: async (e) => {
      e.preventDefault();
      next.disabled = true;
      show("");
      try {
        const out = await km("POST", "2fa", { ticket: data.ticket, code: input.value });
        if (out.recovery) recovery(out.recovery, () => done(out.token)); else done(out.token);
      } catch (err) {
        show(codeError(err), true);
        input.select();
        if (err.status === 410) setTimeout(() => location.assign("/login"), 2000);
      }
      next.disabled = false;
    } });
    const recovery = (codes, finish) => {
      const list = el("pre", { class: "km-codes" }, codes.join("\n"));
      body.replaceChildren(el("h3", {}, t("Save your recovery codes")), el("p", {}, t("If you lose your phone, each of these lets you in once. They are not shown again.")), list,
        el("button", { type: "button", class: "km-btn", onclick: async () => {
          try { await navigator.clipboard.writeText(codes.join("\n")); } catch { // no clipboard API without HTTPS
            getSelection().selectAllChildren(list);
            document.execCommand("copy");
          }
          show(t("Copied."));
        } }, t("Copy")), el("p"), el("button", { type: "button", class: "km-btn km-main", onclick: finish }, t("I have saved them")));
    };
    if (data.step === "setup") {
      form.append(el("p", {}, t("Your account needs a second step besides the password. It takes a minute.")),
        el("p", {}, t("1. Install an authenticator app on your phone (Google Authenticator, Aegis, 2FAS...).")),
        el("p", {}, t("2. Scan this code with it, or type the key in:")), el("img", { class: "km-qr", src: data.qr, alt: "QR" }),
        el("code", { class: "km-key" }, data.secret.match(/.{1,4}/g).join(" ")),
        el("a", { class: "km-link", href: data.uri }, t("Open in the authenticator app of this device")),
        el("p", {}, t("3. Enter the 6-digit code that the app shows:")), input, next);
    } else {
      form.append(el("p", {}, t("Enter the 6-digit code of your authenticator app.")), input, next, el("small", {}, t("Lost your phone? Enter one of your recovery codes here.")));
    }
    body.replaceChildren(form);
    input.focus();
  };

  // The sign-in form of File Browser knows only the password. When the server wants a second step (428), it is asked
  // here, and the form gets its answer after that.
  const plainFetch = window.fetch.bind(window);
  window.fetch = async (input, init) => {
    if (typeof input !== "string" || !input.endsWith("/api/login")) return plainFetch(input, init);
    const res = await plainFetch(input + "?step=1", init); // tells the server that this page knows the second step
    if (res.status !== 428) return res;
    const data = await res.json();
    return new Promise((resolve) => {
      const body = el("div", { class: "km-body" }), msg = el("div", { class: "km-msg", role: "status" });
      const box = el("div", { id: "km-panel", class: "km-center" }, el("section", { role: "dialog", ariaModal: "true", ariaLabel: t("Two-step sign-in") },
        el("div", { class: "km-head" }, el("h2", {}, t("Two-step sign-in"))), body, msg,
        el("button", { type: "button", class: "km-btn km-quiet", onclick: () => location.reload() }, t("Cancel"))));
      document.body.append(box);
      secondStep(body, msg, data, (token) => { box.remove(); resolve(new Response(token, { status: 200 })); });
    });
  };

  const openFactor = async () => {
    if (panel) return;
    shell("Two-step sign-in", null, null);
    const body = panel.querySelector(".km-body");
    try {
      const s = await km("GET", "2fa");
      const pass = el("input", { class: "km-input", type: "password", autocomplete: "current-password", ariaLabel: t("Your password") });
      if (!s.on) {
        body.replaceChildren(el("p", {}, t("It is off.")), field("Your password", pass), el("button", { type: "button", class: "km-btn km-main", onclick: async () => {
          say("");
          try { await km("POST", "2fa/start", { password: pass.value }); } catch (e) {
            if (e.status !== 428) return say(t(e.status === 403 ? "Wrong password." : e.message), true);
            secondStep(body, panel.querySelector(".km-msg"), e.data, () => { close(); openFactor(); });
          }
        } }, t("Turn on")));
        return;
      }
      const code = codeInput();
      body.replaceChildren(el("p", {}, t("It is on.") + " " + t("Unused recovery codes: {}", s.recovery)),
        s.required ? el("p", {}, t("The administrator requires it for your account.")) : "",
        field("Your password", pass), field("Code", code),
        el("button", { type: "button", class: "km-btn km-main", onclick: async () => {
          try { await km("POST", "2fa/reset", { id: user().id, password: pass.value, code: code.value }); location.assign("/login"); } catch (e) {
            say(e.status === 403 ? t(e.message === "wrong code" ? "Wrong code." : "Wrong password.") : codeError(e), true);
          }
        } }, t(s.required ? "Set up again (new phone, new recovery codes)" : "Turn off")), el("small", {}, t("You will have to sign in again.")));
    } catch (e) { say(e.message, true); }
  };

  // Folder access as rules (the last matching one wins): nothing, except the way to the folders and the folders themselves.
  const quote = (s) => s.replace(/[\\.+*?()|[\]{}^$]/g, "\\$&");
  const toRules = (folders) => {
    const way = new Set(["/"]);
    for (const f of folders) for (let i = f.indexOf("/", 1); i > 0; i = f.indexOf("/", i + 1)) way.add(f.slice(0, i));
    const rule = (allow, path, raw) => ({ regex: raw !== undefined, allow, path, regexp: { raw: raw ?? "" } });
    return [rule(false, "/"), rule(true, "", "^(" + [...way].sort().map(quote).join("|") + ")$"), ...folders.map((f) => rule(true, f))];
  };
  const minimal = (folders) => [...new Set(folders)].sort().filter((f, _, all) => !all.some((o) => o !== f && (o === "/" || f.startsWith(o + "/"))));
  // null: every folder; undefined: hand-made rules that this editor does not understand
  const fromUser = (u) => {
    const scope = "/" + (u.scope || "").replace(/^[./]+|\/+$/g, "");
    const rules = u.rules || [];
    if (!rules.length) return scope === "/" ? null : [scope];
    const folders = rules.slice(2).map((r) => r.path);
    const same = (a, b) => a.length === b.length && a.every((r, i) => !!r.regex === b[i].regex && !!r.allow === b[i].allow &&
      (r.regex ? r.regexp?.raw === b[i].regexp.raw : r.path === b[i].path));
    return scope === "/" && folders.length && same(rules, toRules(folders)) ? folders : undefined;
  };

  // both pickers show a lazily loaded tree; load(path) gives [{ name, note?, off? }]
  const folderPicker = (chosen, changed, source, start) => {
    source ||= async (path) => ((await fb("GET", "resources" + path.split("/").map(encodeURIComponent).join("/") + "/"))?.items || []).filter((i) => i.isDir);
    const chips = el("div", { class: "km-chips" });
    const tree = el("div", { class: "km-tree" });
    const covered = (p) => [...chosen].some((c) => p.startsWith(c + "/"));
    const refresh = () => {
      chips.replaceChildren(...[...chosen].sort().map((p) => el("button", { type: "button", title: t("Remove"), onclick: () => { chosen.delete(p); refresh(); changed(); } }, (p === "/" ? t("Everything") : p) + " ×")));
      tree.querySelectorAll("input").forEach((i) => { i.disabled = covered(i.value) || chosen.has("/"); i.checked = i.disabled || chosen.has(i.value); });
    };
    const load = async (path, into, given) => {
      const dirs = given || (await source(path)).sort((a, b) => a.name.localeCompare(b.name));
      for (const d of dirs) {
        const p = d.path || (path === "/" ? "" : path) + "/" + d.name;
        const kids = el("div", { class: "km-kids", hidden: true });
        let loaded = false;
        const more = el("button", { type: "button", class: "km-more", ariaExpanded: "false", ariaLabel: d.name, onclick: async () => {
          kids.hidden = !kids.hidden;
          more.ariaExpanded = String(!kids.hidden);
          if (loaded) return;
          loaded = true;
          try { await load(p, kids); } catch (e) { loaded = false; say(e.message, true); }
        } }, icon("chevron_right"));
        into.append(el("div", { class: "km-dir" }, more, el("label", {}, el("input", { type: "checkbox", value: p, onchange: (e) => {
          if (e.target.checked) { [...chosen].filter((c) => c.startsWith(p + "/")).forEach((c) => chosen.delete(c)); chosen.add(p); } else chosen.delete(p);
          refresh();
          changed();
        } }), icon(d.icon || "folder"), el("span", {}, d.name, d.note ? el("small", {}, d.note) : null))), kids);
        if (d.off) into.lastChild.previousSibling.classList.add("km-off");
      }
      if (!dirs.length) into.append(el("small", {}, t(path ? "There are no folders in it." : "There are no folders yet.")));
      refresh();
    };
    load("", tree, start).catch((e) => say(e.message, true));
    refresh();
    return el("div", {}, chips, tree);
  };

  const check = (label, checked, onchange, disabled) => el("label", { class: "km-check" }, el("input", { type: "checkbox", checked, disabled: !!disabled, onchange }), el("span", {}, t(label)));
  let dirtyUser = false;
  const leaveUser = () => {
    if (dirtyUser && !confirm(t("Leave without saving the changes?"))) return false;
    dirtyUser = false;
    return true;
  };

  const openDrives = async () => {
    if (panel) return;
    shell("Drives and folders", null, leaveUser);
    const here = panel, body = panel.querySelector(".km-body");
    const size = (n) => { let u = 0; while (n >= 1024 && u < 4) { n /= 1024; u++; } return n.toFixed(n < 10 && u ? 1 : 0) + " " + ["B", "KB", "MB", "GB", "TB"][u]; };
    const rights = (d) => (!d.read ? t("no access") : !d.write ? t("read only") : "");
    try {
      const { paths, drives } = await km("GET", "drives");
      if (panel !== here) return;
      const chosen = new Set(paths);
      const start = drives.map((d) => ({ name: d.path === "/" ? t("Everything") : d.path, path: d.path, icon: "storage", off: !d.read,
        note: [t("{} free", size(d.free)) + " / " + size(d.total), d.part ? t("part of a drive") : "", rights(d)].filter(Boolean).join(" · ") }));
      const source = async (path) => (await km("GET", "folders?path=" + encodeURIComponent(path || "/"))).map((f) => ({ name: f.name, note: rights(f), off: !f.read }));
      const none = el("small", { hidden: chosen.size > 0 }, t("Nothing is shared yet."));
      const picker = folderPicker(chosen, () => { dirtyUser = true; none.hidden = chosen.size > 0; say(""); }, source, start);
      const save = el("button", { type: "button", class: "km-btn km-main", onclick: async () => {
        save.disabled = true;
        try { await km("PUT", "drives", { paths: minimal(chosen) }); dirtyUser = false; close(); location.assign("/files/"); }
        catch (e) { say(t("Saving failed: {}", e.message), true); }
        save.disabled = false;
      } }, t("Save"));
      body.replaceChildren(el("p", {}, t("Tick the drives or folders to share. Everything else stays hidden from everybody, including you.")),
        ...(drives.length ? [] : [el("p", {}, t("No drive is attached to KMShare."))]),
        field("Shared now", none, picker, el("small", {}, t("The access of the users within these is set at Users."))), save);
      picker.querySelector(".km-tree").classList.add("km-tall");
    } catch (e) { say(e.message, true); }
  };

  const openUsers = async () => {
    if (panel) return;
    shell("Users", null, leaveUser);
    await listUsers();
  };
  const listUsers = async (message) => {
    dirtyUser = false;
    const here = panel, body = panel.querySelector(".km-body");
    try {
      const [users, settings, second] = await Promise.all([fb("GET", "users"), fb("GET", "settings"), km("GET", "2fa")]);
      if (panel !== here) return;
      const names = users.map((u) => u.username.toLowerCase());
      body.replaceChildren(
        el("button", { type: "button", class: "km-btn km-main", onclick: () => editUser(null, settings, names, second) }, t("New user")),
        el("div", { class: "km-users" }, ...users.map((u) => {
          const folders = u.perm.admin ? null : fromUser(u);
          const what = u.perm.admin ? t("Administrator") : PRESETS.find(([, p]) => PERMS.every(([k]) => u.perm[k] === p.includes(k)))?.[0];
          const text = [u.perm.admin ? what : what ? t(what) : PERMS.filter(([k]) => u.perm[k]).map(([, l]) => t(l)).join(", ") || t("Folder names only"),
            folders === null ? t("All folders") : (folders || [u.scope]).join(", "),
            t("Two-step sign-in") + ": " + t(second.users[u.id] ? "on" : second.needed[u.id] ? "not set up yet" : "off")].join(" · ");
          return el("button", { type: "button", class: "km-user", title: t("Edit"), onclick: () => editUser(u, settings, names, second) },
            icon(u.perm.admin ? "admin_panel_settings" : "person"),
            el("span", {}, el("b", {}, u.username + (u.id === user()?.id ? " " + t("(you)") : "")), el("small", {}, text)), icon("chevron_right"));
        })));
      say(message || "");
    } catch (e) { say(e.message, true); }
  };

  const editUser = (old, settings, names, second) => {
    const wasRequired = !!old && !!second.needed[old.id];
    let required = wasRequired;
    const body = panel.querySelector(".km-body");
    const self = old?.id === user()?.id;
    const min = settings.minimumPasswordLength;
    const perm = { ...(old ? old.perm : { admin: false, execute: false, create: false, rename: false, modify: false, delete: false, share: false, download: true }) };
    const before = old ? fromUser(old) : null;
    const chosen = new Set(before || []);
    let all = !before, foldersTouched = !old, lock = old ? old.lockPassword : false;
    const touch = () => { dirtyUser = true; say(""); };
    const name = el("input", { class: "km-input", value: old?.username || "", autocomplete: "off", autocapitalize: "off", maxLength: 60, ariaLabel: t("Username"), oninput: touch });
    const pass = el("input", { class: "km-input", type: "password", autocomplete: "new-password", ariaLabel: t("Password"), oninput: touch });
    const mine = el("input", { class: "km-input", type: "password", autocomplete: "current-password", ariaLabel: t("Your own password (confirmation)") });
    const generate = () => {
      const abc = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789";
      let out = "";
      while (out.length < Math.max(min, 14)) { const n = crypto.getRandomValues(new Uint8Array(1))[0]; if (n < 224) out += abc[n % 56]; }
      pass.type = "text";
      pass.value = out;
      touch();
    };
    const rights = el("div");
    const drawRights = () => {
      rights.replaceChildren();
      if (perm.admin) return;
      const list = el("div", { class: "km-checks" });
      const redraw = () => { touch(); drawRights(); };
      for (const [k, label] of PERMS) {
        list.append(check(label, perm[k], (e) => {
          perm[k] = e.target.checked;
          if (k === "share" && perm.share) perm.download = true; // sharing needs reading
          if (k === "download" && !perm.download) perm.share = false;
          redraw();
        }));
      }
      const where = el("div");
      const drawWhere = () => {
        where.replaceChildren(seg("Accessible folders", [["all", "All folders"], ["some", "Only the selected folders"]], all ? "all" : "some",
          (x) => { all = x === "all"; foldersTouched = true; touch(); drawWhere(); }));
        if (before === undefined && !foldersTouched) where.append(el("small", {}, t("This user has custom rules. They are kept until you change the folders.")));
        else if (!all) {
          where.append(folderPicker(chosen, () => { foldersTouched = true; touch(); }), el("div", { class: "km-field" },
            el("small", {}, t("Only the shared folders are listed here.")),
            el("button", { type: "button", class: "km-btn", onclick: () => { close(); if (!panel) openDrives(); } }, t("Share more drives or folders..."))));
        }
      };
      drawWhere();
      rights.append(field("Quick choice", el("div", { class: "km-row" }, ...PRESETS.map(([label, on]) => el("button", { type: "button", class: "km-btn", onclick: () => {
        for (const [k] of PERMS) perm[k] = on.includes(k);
        redraw();
      } }, t(label))))),
      field("Permissions", list, el("small", {}, t("Without the first permission only the file names are visible."))), where);
    };
    drawRights();

    const explain = (e) => /current password/i.test(e.message) || e.status === 403 ? t("Your own password is wrong.") : e.message;
    const confirmed = () => { if (mine.value) return true; say(t("Enter your own password to confirm."), true); mine.focus(); return false; };
    const submit = async () => {
      const username = name.value.trim();
      if (!username) return say(t("Enter a username."), true);
      if (username.toLowerCase() !== old?.username.toLowerCase() && names.includes(username.toLowerCase())) return say(t("This username is already taken."), true);
      if ((!old || pass.value) && pass.value.length < min) return say(t("The password is too short."), true);
      const folders = minimal(chosen);
      if (!perm.admin && !all && foldersTouched && !folders.length) return say(t("Select at least one folder."), true);
      if (!confirmed()) return;
      if (perm.admin) { for (const [k] of PERMS) perm[k] = true; }
      const data = old ? { ...old } : { ...settings.defaults, id: 0, rules: [], commands: [] };
      Object.assign(data, { username, password: pass.value, perm, lockPassword: lock });
      if (perm.admin && !old?.perm.admin) Object.assign(data, { scope: "/", rules: [] });
      else if (!perm.admin && foldersTouched) Object.assign(data, { scope: "/", rules: all ? [] : toRules(folders) });
      save.disabled = true;
      try {
        const pwd = mine.value;
        if (old && required !== wasRequired) await km("PUT", "2fa/required", { id: old.id, required, password: pwd });
        await fb(old ? "PUT" : "POST", old ? "users/" + old.id : "users", { what: "user", which: old ? ["all"] : [], current_password: mine.value, data });
        if (!old && required) {
          const made = (await fb("GET", "users")).find((u) => u.username === username);
          await km("PUT", "2fa/required", { id: made.id, required, password: pwd });
        }
        await listUsers(t("Saved."));
      } catch (e) { say(t("Saving failed: {}", explain(e)), true); }
      save.disabled = false;
    };
    const save = el("button", { type: "button", class: "km-btn km-main", onclick: submit }, t(old ? "Save" : "Create user"));
    let sure = false;
    const remove = old && old.id !== 1 && !self ? el("button", { type: "button", class: "km-btn km-danger", onclick: async () => {
      if (!confirmed()) return;
      if (!sure) { sure = true; remove.textContent = t("Really delete? Click again."); say(t("The user's files are kept.")); return; }
      try { await fb("DELETE", "users/" + old.id, { current_password: mine.value }); await listUsers(); } catch (e) { say(explain(e), true); }
    } }, t("Delete user")) : null;

    body.replaceChildren(
      el("button", { type: "button", class: "km-btn km-quiet km-back", onclick: () => { if (leaveUser()) listUsers(); } }, "← " + t("Back")),
      field("Username", name),
      field(old ? "New password (empty: unchanged)" : "Password", el("div", { class: "km-row" }, pass, el("button", { type: "button", class: "km-btn", onclick: generate }, t("Generate"))),
        el("small", {}, t("At least {} characters", min))),
      el("div", { class: "km-field km-checks" },
        check("Can do everything and manage the users", perm.admin, (e) => { perm.admin = e.target.checked; touch(); drawRights(); }, self || old?.id === 1),
        check("Change the own password", !lock, (e) => { lock = !e.target.checked; touch(); }),
        check("Two-step sign-in is required", required, (e) => { required = e.target.checked; touch(); }),
        old && second.users[old.id] && !self ? el("button", { type: "button", class: "km-btn", onclick: async () => {
          if (!confirmed()) return;
          try { await km("POST", "2fa/reset", { id: old.id, password: mine.value }); await listUsers(t("They can set it up again at the next sign-in.")); } catch (e) { say(explain(e), true); }
        } }, t("Reset (lost phone)")) : null),
      rights, field("Your own password (confirmation)", mine), save, ...(remove ? [remove] : []));
    body.scrollTop = 0;
    say("");
  };

  // ------------------------------------------------------------ additions to the application
  const button = (id, ic, text, action) => el("button", { id, class: "action", type: "button", title: t(text), ariaLabel: t(text), onclick: action },
    icon(ic), el("span", {}, t(text)));
  let wasLogin = onLogin();
  const extend = () => {
    const nav = document.querySelector("#app nav");
    const me = nav && nav.querySelector("#logout, .action") && !location.pathname.startsWith("/share/") ? user() : null;
    let box = document.getElementById("km-nav");
    if (box && (!me || box.dataset.lang !== root.lang)) { box.remove(); box = null; }
    if (me && !box) {
      box = el("div", { id: "km-nav" },
        me.perm?.share ? button("km-shares", "share", "Shares", () => location.assign("/settings/shares")) : null,
        me.perm?.admin ? button("km-drives", "storage", "Drives and folders", openDrives) : null,
        me.perm?.admin ? button("km-users", "group", "Users", openUsers) : null,
        button("km-factor", "phonelink_lock", "Two-step sign-in", openFactor),
        button("km-open", "palette", "Personalize", open));
      box.dataset.lang = root.lang;
      nav.insertBefore(box, nav.querySelector(":scope > .credits"));
    }
    if (onLogin() !== wasLogin) { wasLogin = onLogin(); apply(); }
    const login = document.getElementById("login");
    if (login && !login.dataset.kmCard) {
      Object.assign(login.dataset, { kmCard: site.loginCard, kmLayout: site.loginLayout });
      const title = login.querySelector("h1"), logo = login.querySelector("form img");
      if (title) {
        if (site.loginTitle) title.textContent = site.loginTitle;
        title.hidden = !site.loginShowTitle;
        if (site.loginText) title.after(el("div", { id: "km-welcome" }, site.loginText));
      }
      if (logo) {
        logo.alt = FB.Name || "KMShare";
        logo.hidden = !site.loginShowLogo;
        if (site.loginLogo) logo.src = "/_km/login-logo?v=" + site.rev;
        logo.style.height = site.loginLogoSize + "px";
      }
    }
  };
  document.addEventListener("DOMContentLoaded", () => {
    let queued = false;
    new MutationObserver(() => {
      if (queued) return;
      queued = true;
      requestAnimationFrame(() => { queued = false; extend(); });
    }).observe(document.body, { childList: true, subtree: true });
    new MutationObserver(extend).observe(root, { attributes: true, attributeFilter: ["lang"] });
    // File Browser's own theme switches (its settings page) must not undo the visitor's choice
    new MutationObserver(apply).observe(root, { attributes: true, attributeFilter: ["class"] });
    extend();
  });
})();
