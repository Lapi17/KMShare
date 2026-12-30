package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const page = `<html><head><meta content="File Browser" /></head><body></body></html>`

// startApp runs KMShare in front of a small imitation of File Browser.
func startApp(t *testing.T) (*httptest.Server, map[string]json.RawMessage) {
	t.Helper()
	dir := t.TempDir()
	o := options{config: dir, root: t.TempDir(), socket: filepath.Join(dir, "s")}
	settings := map[string]json.RawMessage{"signup": json.RawMessage(`false`), "future": json.RawMessage(`{"a":1}`),
		"branding": json.RawMessage(`{"name":"X","theme":"","color":"","disableExternal":true}`)}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {})
	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Auth") != "admin" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPut {
			json.NewDecoder(r.Body).Decode(&settings)
			return
		}
		json.NewEncoder(w).Encode(settings)
	})
	mux.HandleFunc("/api/login", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Username, Password string }
		json.NewDecoder(r.Body).Decode(&in)
		if in.Password != "good" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		io.WriteString(w, testToken(int(in.Username[0]-'a')+1, in.Username))
	})
	mux.HandleFunc("/api/public/share/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Share-Password") != "good" {
			w.WriteHeader(http.StatusUnauthorized)
		}
	})
	mux.HandleFunc("/api/users/", func(w http.ResponseWriter, r *http.Request) {
		if id, name := tokenUser(r.Header.Get("X-Auth")); r.Method == http.MethodGet && name != "" {
			fmt.Fprintf(w, `{"id":%d,"username":%q,"perm":{"admin":%v}}`, id, name, name == "a")
			return
		}
		if b, _ := io.ReadAll(r.Body); strings.Contains(string(b), "refuse") {
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	mux.HandleFunc("POST /api/resources/", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		io.WriteString(w, r.URL.RawQuery+"|"+string(b))
	})
	mux.HandleFunc("GET /api/raw/", func(w http.ResponseWriter, r *http.Request) {
		size := 5
		if strings.HasSuffix(r.URL.Path, "big.srt") {
			size = maxSubtitle + 1
		}
		if strings.HasSuffix(r.URL.Path, ".srt") {
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(make([]byte, size)))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, page)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, page)
	})
	ln, err := net.Listen("unix", o.socket)
	if err != nil {
		t.Fatal(err)
	}
	fb := &http.Server{Handler: mux}
	go fb.Serve(ln)
	a, err := newApp(o)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a)
	t.Cleanup(func() { srv.Close(); fb.Close() })
	return srv, settings
}

func do(t *testing.T, method, url, body string, head ...string) (int, string, http.Header) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	for i := 0; i+1 < len(head); i += 2 {
		req.Header.Set(head[i], head[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b), res.Header
}

func TestOnlyPagesAreModified(t *testing.T) {
	s, _ := startApp(t)
	for path, want := range map[string]bool{"/": true, "/files/a.html": true, "/share/abc": true,
		"/api/raw/a.html": false, "/api/public/dl/abc/a.html": false, "/static/x.html": false} {
		_, body, _ := do(t, "GET", s.URL+path, "")
		if strings.Contains(body, "/_km/kmshare.js") != want {
			t.Errorf("%s: modified = %v", path, !want)
		}
		if !want && body != page {
			t.Errorf("%s: the file has changed", path)
		}
	}
}

func TestLook(t *testing.T) {
	s, settings := startApp(t)
	good := `{"accent":"#112233","background":"plain","radius":4,"density":"compact","font":"mono","fontSize":14,"loginLogoSize":64,"loginLayout":"left","loginCard":"glass","loginMode":"dark","loginBackground":"plain",
		"loginText":"</script><b>","customCss":"a{}","name":"Home","mode":"dark","logo":"../../etc/passwd"}`
	for _, token := range []string{"", "user"} {
		if code, _, _ := do(t, "PUT", s.URL+"/_km/look", good, "X-Auth", token); code != 401 && code != 403 {
			t.Fatalf("token %q: %d", token, code)
		}
	}
	if code, b, _ := do(t, "PUT", s.URL+"/_km/look", good, "X-Auth", "admin"); code != 200 || strings.Contains(b, "passwd") {
		t.Fatal(code, b)
	}
	for _, bad := range []string{strings.Replace(good, "#112233", "red;}", 1), strings.Replace(good, "plain", "image", 1),
		strings.Replace(good, `"mode":"dark"`, `"mode":"x"`, 1), strings.Replace(good, `"loginMode":"dark"`, `"loginMode":"x"`, 1),
		strings.Replace(good, `"loginBackground":"plain"`, `"loginBackground":"image"`, 1), strings.Replace(good, `"left"`, `"up"`, 1), strings.Replace(good, "Home", " ", 1), `{`} {
		if code, _, _ := do(t, "PUT", s.URL+"/_km/look", bad, "X-Auth", "admin"); code != 400 {
			t.Errorf("accepted: %s", bad)
		}
	}
	if string(settings["future"]) != `{"a":1}` || !strings.Contains(string(settings["branding"]), `"disableExternal":true`) ||
		!strings.Contains(string(settings["branding"]), `"name":"Home"`) {
		t.Errorf("settings: %s", settings)
	}
	_, body, _ := do(t, "GET", s.URL+"/", "")
	if strings.Contains(body, "</script><b>") || !strings.Contains(body, "#112233") || !strings.Contains(body, "/_km/custom.css") {
		t.Error(body)
	}
	if _, css, h := do(t, "GET", s.URL+"/_km/custom.css", ""); css != "a{}" || !strings.HasPrefix(h.Get("Content-Type"), "text/css") {
		t.Error(css, h)
	}
}

func TestImages(t *testing.T) {
	s, _ := startApp(t)
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	if code, _, _ := do(t, "PUT", s.URL+"/_km/logo", `<svg onload="x"/>`, "X-Auth", "admin"); code != 400 {
		t.Error("SVG accepted", code)
	}
	if code, _, _ := do(t, "PUT", s.URL+"/_km/logo", "", "X-Auth", "admin"); code != 400 {
		t.Error("empty file accepted", code)
	}
	if code, _, _ := do(t, "PUT", s.URL+"/_km/logo", strings.Repeat("x", 3<<20), "X-Auth", "admin"); code != 413 {
		t.Error("large file", code)
	}
	if code, _, _ := do(t, "PUT", s.URL+"/_km/logo", b.String(), "X-Auth", "user"); code != 403 {
		t.Error("user could upload", code)
	}
	if code, m, _ := do(t, "PUT", s.URL+"/_km/logo", b.String(), "X-Auth", "admin"); code != 200 {
		t.Fatal(code, m)
	}
	for _, p := range []string{"/static/img/logo.svg", "/static/img/icons/favicon.ico"} {
		if _, got, h := do(t, "GET", s.URL+p, ""); got != b.String() || h.Get("Content-Type") != "image/png" {
			t.Error(p, h)
		}
	}
	do(t, "PUT", s.URL+"/_km/wallpaper", b.String(), "X-Auth", "admin")
	if code, m, _ := do(t, "DELETE", s.URL+"/_km/wallpaper", "", "X-Auth", "admin"); code != 200 || !strings.Contains(m, `"gradient"`) {
		t.Error(code, m)
	}
	do(t, "PUT", s.URL+"/_km/login-wallpaper", b.String(), "X-Auth", "admin")
	if code, m, _ := do(t, "PUT", s.URL+"/_km/login-logo", b.String(), "X-Auth", "admin"); code != 200 ||
		!strings.Contains(m, `"loginBackground":"image"`) || !strings.Contains(m, `"loginLogo":"login-logo.png"`) {
		t.Error(code, m)
	}
	if _, got, h := do(t, "GET", s.URL+"/_km/login-logo", ""); got != b.String() || h.Get("Content-Type") != "image/png" {
		t.Error(h)
	}
	if _, m, _ := do(t, "DELETE", s.URL+"/_km/login-wallpaper", "", "X-Auth", "admin"); !strings.Contains(m, `"loginBackground":"site"`) {
		t.Error(m)
	}
	do(t, "DELETE", s.URL+"/_km/logo", "", "X-Auth", "admin")
	if _, got, _ := do(t, "GET", s.URL+"/static/img/logo.svg", ""); !strings.HasPrefix(got, "<svg") {
		t.Error("the built-in logo is missing")
	}
}

func TestPasswordGuessing(t *testing.T) {
	s, _ := startApp(t)
	login := func(user, pass string) int {
		code, _, _ := do(t, "POST", s.URL+"/api/login", `{"username":"`+user+`","password":"`+pass+`"}`)
		return code
	}
	for range userTries - 1 {
		login("a", "bad")
	}
	if login("a", "good") != 200 {
		t.Fatal("blocked too early")
	}
	for range userTries {
		if c := login("a", "bad"); c != 403 {
			t.Fatal(c)
		}
	}
	if login("a", "good") != 429 || login("b", "good") != 200 {
		t.Error("the limit has to apply to the attacked account only")
	}
	for range userTries {
		do(t, "GET", s.URL+"/api/public/share/h", "", "X-Share-Password", "bad")
	}
	if c, _, _ := do(t, "GET", s.URL+"/api/public/share/h", "", "X-Share-Password", "good"); c != 429 {
		t.Error("share", c)
	}
}

func TestLimiterWindow(t *testing.T) {
	now := time.Now()
	l := newLimiter(time.Minute)
	l.now = func() time.Time { return now }
	l.fail("k")
	if !l.blocked("k", 1) {
		t.Error("not blocked")
	}
	now = now.Add(2 * time.Minute)
	if l.blocked("k", 1) || len(l.fails) != 0 {
		t.Error("not forgotten")
	}
}

func TestHarden(t *testing.T) {
	s, _ := startApp(t)
	if c, b, _ := do(t, "POST", s.URL+"/api/resources/dir?override=true", "abc"); c != 200 || b != "|abc" {
		t.Error("override", c, b)
	}
	if c, _, _ := do(t, "POST", s.URL+"/api/resources/f", strings.Repeat("x", maxPlainUpload+1)); c != 413 {
		t.Error("large body", c)
	}
	if c, _, _ := do(t, "GET", s.URL+"/api/command/", ""); c != 404 {
		t.Error("command", c)
	}
	for name, want := range map[string]int{"small.srt": 200, "big.srt": 422, "x.html": 422} {
		if c, _, _ := do(t, "GET", s.URL+"/api/subtitle/"+name, ""); c != want {
			t.Error(name, c)
		}
	}
}

func TestPasswordChangeEndsSessions(t *testing.T) {
	s, _ := startApp(t)
	tok := func(id int, issued time.Time) string {
		c := fmt.Sprintf(`{"user":{"id":%d},"iat":%d}`, id, issued.Unix())
		return "e30." + base64.RawURLEncoding.EncodeToString([]byte(c)) + ".x"
	}
	old, fresh := tok(2, time.Now().Add(-time.Minute)), tok(2, time.Now().Add(time.Second))
	get := func(token string) int {
		c, _, _ := do(t, "GET", s.URL+"/api/users/2", "", "X-Auth", token)
		return c
	}
	for body, want := range map[string]int{`{"data":{"id":2,"password":""}}`: 200, `{"data":{"id":2,"password":"refuse"}}`: 200} {
		do(t, "PUT", s.URL+"/api/users/2", body, "X-Auth", old)
		if c := get(old); c != want {
			t.Error(body, c)
		}
	}
	do(t, "PUT", s.URL+"/api/users/2", `{"data":{"id":2,"password":"new"}}`, "X-Auth", old)
	if get(old) != 401 || get(fresh) != 200 || get(tok(3, time.Now().Add(-time.Minute))) != 200 {
		t.Error("the wrong sessions have ended")
	}
	if c, _, _ := do(t, "GET", s.URL+"/api/users/2", "", "Cookie", "auth="+old); c != 401 {
		t.Error("cookie", c)
	}
	if get("a.!.b") != 401 {
		t.Error("damaged token")
	}
}

func TestPolicy(t *testing.T) {
	s, _ := startApp(t)
	_, body, h := do(t, "GET", s.URL+"/", "")
	csp := h.Get("Content-Security-Policy")
	_, nonce, _ := strings.Cut(csp, "'nonce-")
	nonce, _, _ = strings.Cut(nonce, "'")
	if len(nonce) < 20 || !strings.Contains(body, `<script nonce="`+nonce+`">window.KMShare=`) {
		t.Error(csp, body)
	}
	if _, _, h2 := do(t, "GET", s.URL+"/", ""); h2.Get("Content-Security-Policy") == csp {
		t.Error("the nonce repeats")
	}
}

func TestLimitAddr(t *testing.T) {
	for in, want := range map[string]string{"1.2.3.4": "1.2.3.4", "2001:db8:1:2:3::4": "2001:db8:1:2::/64", "fe80::1%eth0": "fe80::/64", "x": "x"} {
		if got := limitAddr(in); got != want {
			t.Error(in, got)
		}
	}
}

func TestPrivatePaths(t *testing.T) {
	list := parseMounts(`1 0 0:50 / / ro - overlay overlay ro
2 1 8:17 /Dev/KM\040Share/config /config rw - ext4 /dev/sdb1 rw
3 1 8:2 /mnt /srv/mnt rw - ext4 /dev/sda2 rw
4 3 8:17 / /srv/mnt/1tb rw - ext4 /dev/sdb1 rw
5 3 8:33 / /srv/mnt/3tb rw - ext4 /dev/sdc1 rw
6 1 8:17 /Dev /srv/Dev rw - ext4 /dev/sdb1 rw
`)
	got := privatePaths(list, "/srv", "/config")
	if want := []string{"/Dev/KM Share/config", "/mnt/1tb/Dev/KM Share/config"}; !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}

func TestDrives(t *testing.T) {
	root, config := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(root, "KMShare/a/b"), 0o755)
	os.MkdirAll(filepath.Join(root, "mnt/x"), 0o755)
	os.Symlink("/etc", filepath.Join(root, "mnt/etc"))
	s, err := openGate(root, config)
	if err != nil || s.cur.All || !slices.Equal(s.cur.Paths, []string{"/KMShare"}) {
		t.Fatal(err, s.cur)
	}
	for _, bad := range []string{"/", "mnt", "/mnt/../etc", "/mnt/etc", "/mnt/missing", "/mnt/", ""} {
		if s.choose([]string{bad}) == nil {
			t.Errorf("accepted: %q", bad)
		}
		if _, err := s.folders(bad); err == nil && bad != "/" {
			t.Errorf("listed: %q", bad)
		}
	}
	if err := s.choose([]string{"/mnt/x", "/KMShare/a/b", "/KMShare/a"}); err != nil || !slices.Equal(s.cur.Paths, []string{"/KMShare/a", "/mnt/x"}) {
		t.Error(err, s.cur)
	}
	os.Remove(filepath.Join(root, "mnt/x")) // an unplugged drive keeps its place
	if err := s.choose([]string{"/mnt/x"}); err != nil {
		t.Error(err)
	}
	s.cur.Private = []string{"/KMShare/a"}
	if s.choose([]string{"/KMShare/a/b"}) == nil {
		t.Error("the private folder can be chosen")
	}
	if list, err := s.folders("/KMShare"); err != nil || len(list) != 0 {
		t.Error(list, err)
	}
	if again, err := openGate(root, config); err != nil || !slices.Equal(again.cur.Paths, []string{"/mnt/x"}) {
		t.Error("not kept", err)
	}
	os.MkdirAll(filepath.Join(root, "home/anna/.ssh"), 0o755)
	os.MkdirAll(filepath.Join(root, "home/anna/docs"), 0o755)
	if s.choose([]string{"/home/anna/.ssh"}) == nil || s.choose([]string{"/home/anna/docs"}) != nil {
		t.Error("home folders")
	}
	if list, err := s.folders("/home/anna"); err != nil || len(list) != 1 {
		t.Error("the keys are listed", list, err)
	}
	srv, _ := startApp(t)
	for _, p := range []string{"/_km/drives", "/_km/folders?path=/"} {
		if c, _, _ := do(t, "GET", srv.URL+p, "", "X-Auth", "user"); c != 403 {
			t.Error(p, c)
		}
	}
	if c, _, _ := do(t, "PUT", srv.URL+"/_km/drives", `{"paths":[]}`, "X-Auth", "user"); c != 403 {
		t.Error(c)
	}
}

func testToken(id int, name string) string {
	c := fmt.Sprintf(`{"user":{"id":%d,"username":%q},"iat":%d}`, id, name, time.Now().Unix())
	return "e30." + base64.RawURLEncoding.EncodeToString([]byte(c)) + ".x"
}

func TestTOTP(t *testing.T) { // the examples of RFC 6238, shortened to 6 digits
	secret := []byte("12345678901234567890")
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 20000000000: "353130"} {
		if got := totp(secret, at/30); got != want {
			t.Error(at, got)
		}
		now := time.Unix(at, 0)
		if matchStep(secret, want, now.Add(30*time.Second), 0) != at/30 || matchStep(secret, want, now.Add(90*time.Second), 0) != 0 ||
			matchStep(secret, want, now, at/30) != 0 {
			t.Error("window", at)
		}
	}
}

func TestTwoStepSignIn(t *testing.T) {
	s, _ := startApp(t)
	call := func(method, path, body, token string) (int, map[string]any) {
		c, b, _ := do(t, method, s.URL+path, body, "X-Auth", token)
		m := map[string]any{}
		json.Unmarshal([]byte(b), &m)
		m["raw"] = b
		return c, m
	}
	login := func(name string) (int, map[string]any) {
		return call("POST", "/api/login?step=1", `{"username":"`+name+`","password":"good"}`, "")
	}
	finish := func(ticket, code any) (int, map[string]any) {
		return call("POST", "/_km/2fa", fmt.Sprintf(`{"ticket":%q,"code":%q}`, ticket, code), "")
	}
	appCode := func(m map[string]any, shift int64) string {
		secret, _ := b32.DecodeString(m["secret"].(string))
		return totp(secret, time.Now().Unix()/30+shift)
	}
	for _, method := range []string{"GET", "PUT", "PATCH"} {
		if c, _ := call(method, "/api/login", `{"username":"b","password":"good"}`, ""); c != 405 {
			t.Error(method, c)
		}
	}
	for _, p := range []string{"/api//login", "/api/login/", "/api/x/../login"} {
		if c, m := call("POST", p, `{"username":"b","password":"good"}`, ""); strings.Contains(m["raw"].(string), "e30.") {
			t.Error("around the second step:", p, c)
		}
	}

	// nobody needs it until an administrator says so
	admin := testToken(1, "a")
	if c, _ := login("b"); c != 200 {
		t.Error("required without a reason", c)
	}
	if c, _ := call("PUT", "/_km/2fa/required", `{"id":2,"required":true,"password":"good"}`, admin); c != 200 {
		t.Fatal(c)
	}

	// setup
	time.Sleep(1100 * time.Millisecond) // the requirement has ended the sessions of this second
	if c, m := call("POST", "/api/login", `{"username":"b","password":"good"}`, ""); c != 428 || !strings.Contains(m["raw"].(string), "Ctrl+F5") {
		t.Error("old page", c, m)
	}
	c, m := login("b")
	if c != 428 || m["step"] != "setup" || strings.Contains(m["raw"].(string), "e30.") || !strings.HasPrefix(m["qr"].(string), "data:image/png") {
		t.Fatal(c, m)
	}
	if c, _ := finish(m["ticket"], "000000x"); c != 403 {
		t.Error("wrong code", c)
	}
	code := appCode(m, 0)
	// the browser may still send the token of a session that has ended
	c, done := call("POST", "/_km/2fa", fmt.Sprintf(`{"ticket":%q,"code":%q}`, m["ticket"], code),
		"e30."+base64.RawURLEncoding.EncodeToString([]byte(`{"user":{"id":2},"iat":1}`))+".x")
	if c != 200 || len(done["recovery"].([]any)) != 10 || done["token"] == nil {
		t.Fatal(c, done)
	}
	if c, _ := finish(m["ticket"], code); c != 410 {
		t.Error("the ticket works twice", c)
	}
	token := done["token"].(string)

	// sign-in
	c, l := login("b")
	if c != 428 || l["step"] != "code" || l["secret"] != nil {
		t.Fatal(c, l)
	}
	if c, _ := finish(l["ticket"], code); c != 403 {
		t.Error("a code works twice", c)
	}
	if c, _ := finish(l["ticket"], appCode(m, 1)); c != 200 {
		t.Error(c)
	}
	rec := done["recovery"].([]any)[0].(string)
	_, l = login("b")
	if c, _ := finish(l["ticket"], strings.ToUpper(rec)); c != 200 {
		t.Error("recovery", c)
	}
	_, l = login("b")
	if c, _ := finish(l["ticket"], rec); c != 403 {
		t.Error("a recovery code works twice", c)
	}
	for range ticketTries {
		finish(l["ticket"], "1")
	}
	if c, _ := finish(l["ticket"], done["recovery"].([]any)[1]); c != 410 {
		t.Error("unlimited attempts", c)
	}

	// settings
	if c, m := call("GET", "/_km/2fa", "", token); c != 200 || m["on"] != true || m["required"] != true || m["recovery"] != 9.0 || m["users"] != nil {
		t.Error(c, m)
	}
	if c, _ := call("GET", "/_km/2fa", "", ""); c != 401 {
		t.Error(c)
	}
	if c, _ := call("PUT", "/_km/2fa/required", `{"id":2,"required":false,"password":"good"}`, token); c != 403 {
		t.Error("a user can release themselves", c)
	}
	if c, _ := call("POST", "/_km/2fa/reset", `{"id":1,"password":"good"}`, token); c != 403 {
		t.Error("a user can reset others", c)
	}
	if c, _ := call("POST", "/_km/2fa/reset", `{"id":2,"password":"good","code":"1"}`, token); c != 403 {
		t.Error("reset without a code", c)
	}
	if c, _ := call("PUT", "/_km/2fa/required", `{"id":3,"required":true,"password":"bad"}`, admin); c != 403 {
		t.Error("without the password", c)
	}
	c, m = login("c")
	if c != 200 || !strings.HasPrefix(m["raw"].(string), "e30.") {
		t.Error("optional", c, m)
	}
	free := m["raw"].(string)
	if c, m := call("POST", "/_km/2fa/start", `{"password":"good"}`, free); c != 428 || m["step"] != "setup" {
		t.Error("voluntary", c, m)
	}
	time.Sleep(1100 * time.Millisecond)
	call("PUT", "/_km/2fa/required", `{"id":3,"required":true,"password":"good"}`, admin)
	if c, _ := call("GET", "/_km/2fa", "", free); c != 401 {
		t.Error("the session goes on without the required step", c)
	}
	if c, _ := call("POST", "/_km/2fa/reset", `{"id":2,"password":"good"}`, admin); c != 200 {
		t.Error("reset", c)
	}
	if _, m := login("b"); m["step"] != "setup" {
		t.Error("not reset", m)
	}
}

func TestFactorStore(t *testing.T) {
	dir := t.TempDir()
	// the file of 1.3.0, where everybody needed it unless listed: nobody is locked out by it any more
	os.WriteFile(filepath.Join(dir, "twofactor.json"), []byte(`{"users":{},"optional":{"2":true}}`), 0o600)
	if s, err := openFactors(dir); err != nil {
		t.Error(err)
	} else if d, err := s.read(); err != nil || len(d.Required) != 0 {
		t.Error(d, err)
	}
	f := &factorStore{file: filepath.Join(dir, "twofactor.json")}
	if _, err := f.enroll(5, "e", "AAAA", 1); err != nil {
		t.Error(err)
	}
	if _, err := f.enroll(5, "e", "BBBB", 1); err == nil {
		t.Error("the setup was overwritten")
	}
	if f.resetName("x") == nil || f.resetName("e") != nil {
		t.Error("command line reset")
	}
}
