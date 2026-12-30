package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed web
var webFS embed.FS

const (
	userTries = 10 // wrong passwords per address and account (or share) in the window
	addrTries = 60 // wrong passwords per address in the window
	tryWindow = 15 * time.Minute
)

type app struct {
	o       options
	look    *lookStore
	proxy   *httputil.ReverseProxy
	backend *http.Client
	limit   *limiter
	ended   *endedSessions
	gate    *gateStore
	factors *factorStore
	tickets tickets
	mux     *http.ServeMux
}

func newApp(o options) (*app, error) {
	store, err := openLook(o.config)
	if err != nil {
		return nil, err
	}
	ended, err := openEnded(o.config)
	if err != nil {
		return nil, err
	}
	factors, err := openFactors(o.config)
	if err != nil {
		return nil, err
	}
	gate, err := openGate(o.root, o.config)
	if err != nil {
		return nil, err
	}
	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", o.socket)
	}
	tr := &http.Transport{DialContext: dial, MaxIdleConnsPerHost: 32, IdleConnTimeout: 90 * time.Second, DisableCompression: true}
	a := &app{o: o, look: store, limit: newLimiter(tryWindow), ended: ended, gate: gate, factors: factors, mux: http.NewServeMux(),
		backend: &http.Client{Transport: tr, Timeout: 10 * time.Second}}
	a.proxy = &httputil.ReverseProxy{
		Transport:     tr,
		FlushInterval: -1,
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(&url.URL{Scheme: "http", Host: "filebrowser"})
			r.Out.Host = r.In.Host
			r.Out.Header.Set("X-Real-Ip", a.clientAddr(r.In)) // for the log; the client's own value could be forged
			r.Out.URL.RawQuery = r.In.URL.RawQuery            // unchanged, whatever the file name contains
			if isPage(r.In.URL.Path) {
				r.Out.Header.Del("Accept-Encoding") // the page is modified below
			}
		},
		ModifyResponse: a.modifyPage,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if r.Context().Err() == nil {
				log.Printf("%s: %v", r.Method, err)
			}
			w.WriteHeader(http.StatusBadGateway)
		},
	}

	a.mux.HandleFunc("GET /_km/health", a.health)
	a.mux.HandleFunc("GET /_km/kmshare.css", a.asset("kmshare.css"))
	a.mux.HandleFunc("GET /_km/kmshare.js", a.asset("kmshare.js"))
	a.mux.HandleFunc("GET /_km/custom.css", func(w http.ResponseWriter, r *http.Request) {
		send(w, r, "text/css; charset=utf-8", []byte(a.look.get().CustomCSS))
	})
	// the syntax highlighting of the editor (File Browser would load it from a public CDN)
	a.mux.Handle("GET /_km/ace/", http.StripPrefix("/_km/ace/", http.FileServerFS(filesOnly{os.DirFS(o.ace)})))
	a.mux.HandleFunc("POST /_km/2fa", a.postCode)
	a.mux.HandleFunc("GET /_km/2fa", a.signedIn(a.getFactor))
	a.mux.HandleFunc("POST /_km/2fa/start", a.signedIn(a.startFactor))
	a.mux.HandleFunc("POST /_km/2fa/reset", a.signedIn(a.resetFactor))
	a.mux.HandleFunc("PUT /_km/2fa/required", a.signedIn(a.requireFactor))
	a.mux.HandleFunc("GET /_km/drives", a.admin(a.getDrives))
	a.mux.HandleFunc("PUT /_km/drives", a.admin(a.putDrives))
	a.mux.HandleFunc("GET /_km/folders", a.admin(a.getFolders))
	a.mux.HandleFunc("PUT /_km/look", a.admin(a.putLook))
	for _, kind := range imageKinds {
		a.mux.HandleFunc("GET /_km/"+kind, func(w http.ResponseWriter, r *http.Request) {
			l := a.look.get()
			if name, _ := l.image(kind); !a.sendImage(w, r, *name) {
				http.NotFound(w, r)
			}
		})
		a.mux.HandleFunc("PUT /_km/"+kind, a.admin(a.putImage(kind)))
		a.mux.HandleFunc("DELETE /_km/"+kind, a.admin(func(w http.ResponseWriter, r *http.Request) {
			l, err := a.look.setImage(kind, nil)
			reply(w, l, err)
		}))
	}
	a.mux.HandleFunc("/_km/", http.NotFound)
	a.mux.HandleFunc("GET /static/img/logo.svg", a.logo)
	a.mux.HandleFunc("GET /static/img/icons/{name}", a.icon)
	a.mux.HandleFunc("POST /api/login", a.login)
	a.mux.HandleFunc("/api/login", func(w http.ResponseWriter, _ *http.Request) { // File Browser would accept any method
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})
	a.mux.HandleFunc("GET /api/public/", a.public)
	a.mux.Handle("/", a.proxy)
	return a, nil
}

func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "SAMEORIGIN")
	h.Set("Referrer-Policy", "same-origin") // share links must not leak to other sites
	// File Browser cleans the paths itself and file names may contain anything (for example "//"),
	// so everything that is not ours bypasses the redirects of ServeMux.
	p := r.URL.Path
	// (the sign-in itself has to work in a browser that still sends the token of an ended session)
	signIn := p == "/api/login" || p == "/_km/2fa" && r.Method == http.MethodPost
	if !signIn && !strings.HasPrefix(p, "/api/public/") && a.ended.refuses(r) {
		if strings.HasPrefix(p, "/api") || strings.HasPrefix(p, "/_km/") && r.Header.Get("X-Auth") != "" {
			http.Error(w, "The password has changed, sign in again", http.StatusUnauthorized)
			return
		}
	}
	if r.Method == http.MethodPut && strings.HasPrefix(p, "/api/users/") {
		a.putUser(w, r)
		return
	}
	if strings.HasPrefix(p, "/_km/") || strings.HasPrefix(p, "/static/img/") || p == "/api/login" {
		a.mux.ServeHTTP(w, r)
	} else if strings.HasPrefix(p, "/api/public/") {
		a.public(w, r)
	} else if a.harden(w, r) {
		a.proxy.ServeHTTP(w, r)
	}
}

const (
	maxPlainUpload = 1 << 20 // POST /api/resources; the interface uploads files through /api/tus, without a limit
	maxSubtitle    = 10 << 20
)

// harden closes the known holes of File Browser 2.63.23, which will not be fixed upstream any more.
// It reports whether the request may continue.
func (a *app) harden(w http.ResponseWriter, r *http.Request) bool {
	p := r.URL.Path
	switch {
	case path.Clean("/"+p) == "/api/login":
		// only a.login may ask for a token, everything else would go around the second step
		http.NotFound(w, r)
		return false

	case strings.HasPrefix(p, "/api/command"):
		// GHSA-39cx-23x9-5c8p: memory exhaustion; running commands is disabled anyway
		http.NotFound(w, r)
		return false

	case r.Method == http.MethodPost && strings.HasPrefix(p, "/api/resources"):
		// GHSA-c4fr-5f24-4wrj: a failed upload deletes its target, even a whole folder and without the
		// right to delete. Without "override" File Browser refuses existing targets, and with the complete
		// body at hand a client cannot break the upload halfway.
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPlainUpload))
		if err != nil {
			http.Error(w, "Use /api/tus for large files", http.StatusRequestEntityTooLarge)
			return false
		}
		r.Body, r.ContentLength, r.TransferEncoding = io.NopCloser(bytes.NewReader(body)), int64(len(body)), nil
		r.URL.RawQuery = ""

	case strings.HasPrefix(p, "/api/subtitle"):
		// GHSA-448h-jr2h-3vhp: subtitles are read into memory, whatever their size is
		u := url.URL{Path: "/api/raw" + strings.TrimPrefix(p, "/api/subtitle")}
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "http://filebrowser"+u.EscapedPath(), nil)
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return false
		}
		for _, h := range []string{"X-Auth", "Cookie"} {
			req.Header[h] = r.Header[h]
		}
		req.Header.Set("Range", "bytes=0-0")
		res, err := a.backend.Do(req)
		if err != nil {
			http.Error(w, "Bad gateway", http.StatusBadGateway)
			return false
		}
		res.Body.Close()
		_, total, _ := strings.Cut(res.Header.Get("Content-Range"), "/")
		if size, err := strconv.ParseInt(total, 10, 64); res.StatusCode != http.StatusPartialContent || err != nil || size > maxSubtitle {
			http.Error(w, "Subtitle not available", http.StatusUnprocessableEntity)
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- pages

// isPage reports whether File Browser answers the path with its single page. Files and API answers
// (which may well be somebody's HTML file) are never modified.
func isPage(p string) bool {
	return !strings.HasPrefix(p, "/api") && !strings.HasPrefix(p, "/static") && p != "/health"
}

func (a *app) modifyPage(res *http.Response) error {
	// our own values are already set, the duplicates of File Browser are not needed
	res.Header.Del("X-Content-Type-Options")
	if res.Request.Method != http.MethodGet || !isPage(res.Request.URL.Path) || res.StatusCode != http.StatusOK ||
		!strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		return nil
	}
	page, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	res.Body.Close()
	if err != nil {
		return err
	}
	nonce := rand.Text()
	page = a.inject(page, nonce)
	res.Body = io.NopCloser(bytes.NewReader(page))
	res.ContentLength = int64(len(page))
	res.Header.Set("Content-Length", strconv.Itoa(len(page)))
	res.Header.Set("Cache-Control", "no-store")
	res.Header.Set("Content-Security-Policy", fmt.Sprintf(pagePolicy, nonce))
	return nil
}

// pagePolicy allows only our own scripts: script smuggled into a page (XSS) does not run and cannot send data out.
const pagePolicy = "default-src 'self'; script-src 'self' 'nonce-%s'; style-src 'self' 'unsafe-inline' blob:; " +
	"img-src 'self' data: blob:; media-src 'self' blob:; font-src 'self' data: blob:; worker-src 'self' blob:; " +
	"frame-src 'self' blob:; manifest-src 'self' blob:; object-src 'self' blob:; base-uri 'self'; form-action 'self'; frame-ancestors 'self'"

func (a *app) inject(page []byte, nonce string) []byte {
	page = bytes.ReplaceAll(page, []byte("<script"), []byte(`<script nonce="`+nonce+`"`))
	l := a.look.get()
	pub := l
	pub.CustomCSS = ""                                                       // loaded as a style sheet
	conf, _ := json.Marshal(map[string]any{"version": Version, "look": pub}) // escapes < > & as well
	v := url.QueryEscape(fmt.Sprintf("%s-%d", Version, l.Rev))
	var b strings.Builder
	fmt.Fprintf(&b, `<link rel="stylesheet" href="/_km/kmshare.css?v=%s">`, v)
	if strings.TrimSpace(l.CustomCSS) != "" {
		fmt.Fprintf(&b, `<link rel="stylesheet" href="/_km/custom.css?v=%s">`, v)
	}
	fmt.Fprintf(&b, `<script nonce="%s">window.KMShare=%s</script><script src="/_km/kmshare.js?v=%s"></script></head>`, nonce, conf, v)
	page = bytes.Replace(page, []byte("</head>"), []byte(b.String()), 1)
	return bytes.Replace(page, []byte(`content="File Browser"`), []byte(`content="KMShare"`), 1)
}

// ---------------------------------------------------------------- static files

func send(w http.ResponseWriter, r *http.Request, ctype string, data []byte) {
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(data))[:20]+`"`)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
}

func (a *app) asset(name string) http.HandlerFunc {
	data, err := webFS.ReadFile("web/" + name)
	if err != nil {
		panic(err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		send(w, r, mime.TypeByExtension(filepath.Ext(name)), data)
	}
}

func (a *app) sendImage(w http.ResponseWriter, r *http.Request, name string) bool {
	if name == "" {
		return false
	}
	f, err := os.OpenInRoot(a.o.config, name)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return false
	}
	for ctype, ext := range imageTypes { // set at the upload from the content, never by the client
		if ext == filepath.Ext(name) {
			w.Header().Set("Content-Type", ctype)
		}
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", fmt.Sprintf(`"%x-%x"`, info.ModTime().UnixNano(), info.Size()))
	http.ServeContent(w, r, "", time.Time{}, f)
	return true
}

// filesOnly hides the folder listings.
type filesOnly struct{ fs.FS }

func (f filesOnly) Open(name string) (fs.File, error) {
	file, err := f.FS.Open(name)
	if err != nil {
		return nil, err
	}
	if info, err := file.Stat(); err != nil || info.IsDir() {
		file.Close()
		return nil, fs.ErrNotExist
	}
	return file, nil
}

func (a *app) logo(w http.ResponseWriter, r *http.Request) {
	l := a.look.get()
	if a.sendImage(w, r, l.Logo) {
		return
	}
	svg, _ := webFS.ReadFile("web/logo.svg")
	s := strings.NewReplacer("#4f6ef7", l.Accent, "#ffffff", onAccent(l.Accent)).Replace(string(svg))
	send(w, r, "image/svg+xml", []byte(s))
}

func (a *app) icon(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "favicon.svg" {
		a.logo(w, r)
		return
	}
	if a.sendImage(w, r, a.look.get().Logo) {
		return
	}
	file := map[string]string{"favicon.ico": "icon-192.png", "apple-touch-icon.png": "icon-192.png",
		"android-chrome-192x192.png": "icon-192.png", "android-chrome-512x512.png": "icon-512.png"}[name]
	data, err := webFS.ReadFile("web/" + file)
	if file == "" || err != nil {
		http.NotFound(w, r)
		return
	}
	send(w, r, "image/png", data)
}

// ---------------------------------------------------------------- personalization API

func (a *app) call(ctx context.Context, method, path, token string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, "http://filebrowser"+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("X-Auth", token)
	}
	return a.backend.Do(req)
}

func (a *app) health(w http.ResponseWriter, r *http.Request) {
	res, err := a.call(r.Context(), http.MethodGet, "/health", "", nil)
	if err != nil {
		http.Error(w, "starting", http.StatusServiceUnavailable)
		return
	}
	res.Body.Close()
	w.WriteHeader(res.StatusCode)
}

// admin lets the request through only if File Browser accepts its token as an administrator's.
// The token has to be in the X-Auth header: a foreign site cannot send that (CSRF).
func (a *app) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Auth")
		if token == "" {
			fail(w, http.StatusUnauthorized, "sign in first")
			return
		}
		res, err := a.call(r.Context(), http.MethodGet, "/api/settings", token, nil)
		if err != nil {
			fail(w, http.StatusBadGateway, "File Browser is not available")
			return
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			fail(w, http.StatusForbidden, "administrators only")
			return
		}
		next(w, r)
	}
}

func fail(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func reply(w http.ResponseWriter, l look, err error) {
	var bad badRequest
	if errors.As(err, &bad) {
		fail(w, http.StatusBadRequest, bad.Error())
		return
	}
	if err != nil {
		log.Print("appearance: ", err)
		fail(w, http.StatusInternalServerError, "cannot save the settings")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(l)
}

func (a *app) putLook(w http.ResponseWriter, r *http.Request) {
	var in struct {
		look
		Name string `json:"name"`
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&in); err != nil {
		fail(w, http.StatusBadRequest, "invalid data")
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 40 || !validMode(in.Mode) {
		fail(w, http.StatusBadRequest, "the name (1-40 characters) or the mode is invalid")
		return
	}
	l, err := a.look.update(in.look)
	if err == nil {
		err = a.setBranding(r.Context(), r.Header.Get("X-Auth"), in.Name, in.Mode, l.Accent)
	}
	reply(w, l, err)
}

// setBranding changes only the branding in File Browser's settings and sends the rest back untouched.
func (a *app) setBranding(ctx context.Context, token, name, mode, color string) error {
	res, err := a.call(ctx, http.MethodGet, "/api/settings", token, nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var all, branding map[string]json.RawMessage
	if err := json.NewDecoder(res.Body).Decode(&all); err != nil {
		return err
	}
	if err := json.Unmarshal(all["branding"], &branding); err != nil {
		return err
	}
	for k, v := range map[string]string{"name": name, "theme": fbTheme(mode), "color": color} {
		branding[k], _ = json.Marshal(v)
	}
	if all["branding"], err = json.Marshal(branding); err != nil {
		return err
	}
	body, err := json.Marshal(all)
	if err != nil {
		return err
	}
	put, err := a.call(ctx, http.MethodPut, "/api/settings", token, body)
	if err != nil {
		return err
	}
	put.Body.Close()
	if put.StatusCode != http.StatusOK {
		return fmt.Errorf("File Browser settings: %s", put.Status)
	}
	return nil
}

func (a *app) putImage(kind string) http.HandlerFunc {
	limit := int64(2 << 20)
	if strings.HasSuffix(kind, "wallpaper") {
		limit = 10 << 20
	}
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
		if err != nil {
			fail(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("the image can be at most %d MB", limit>>20))
			return
		}
		l, err := a.look.setImage(kind, append([]byte{}, data...))
		reply(w, l, err)
	}
}

// ---------------------------------------------------------------- password guessing

func (a *app) clientAddr(r *http.Request) string {
	if a.o.trustProxy {
		// the last entry was added by our own reverse proxy, the ones before it can be forged
		list := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if ip := net.ParseIP(strings.TrimSpace(list[len(list)-1])); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limitAddr is the address as the limiter counts it: one IPv6 subscriber has a whole /64.
func limitAddr(addr string) string {
	if ip, err := netip.ParseAddr(addr); err == nil && ip.Is6() && !ip.Is4In6() {
		if net, err := ip.WithZone("").Prefix(64); err == nil {
			return net.String()
		}
	}
	return addr
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (s *statusWriter) WriteHeader(code int) {
	if s.code == 0 {
		s.code = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (a *app) limitKeys(addr, target string) (key, addrKey string) {
	addrKey = limitAddr(addr)
	return fmt.Sprintf("%s|%x", addrKey, sha256.Sum256([]byte(target))), addrKey // the size must not depend on the client
}

func (a *app) guarded(w http.ResponseWriter, r *http.Request, target string, wrong int) {
	key, addr := a.limitKeys(a.clientAddr(r), target)
	if a.limit.blocked(key, userTries) || a.limit.blocked(addr, addrTries) {
		w.Header().Set("Retry-After", strconv.Itoa(int(tryWindow.Seconds())))
		http.Error(w, "Too many wrong passwords. Try again in 15 minutes.", http.StatusTooManyRequests)
		return
	}
	s := &statusWriter{ResponseWriter: w}
	a.proxy.ServeHTTP(s, r)
	switch {
	case s.code == wrong:
		a.limit.fail(key, addr)
		log.Printf("Wrong password from %s", addr)
	case s.code == 0 || s.code < 300:
		a.limit.reset(key)
	}
}

func (a *app) public(w http.ResponseWriter, r *http.Request) {
	parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/api/public/"), "/", 3)
	if r.Header.Get("X-Share-Password") == "" || len(parts) < 2 {
		a.proxy.ServeHTTP(w, r)
		return
	}
	a.guarded(w, r, "share:"+parts[1], http.StatusUnauthorized)
}
