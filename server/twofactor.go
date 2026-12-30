package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"rsc.io/qr"
)

// Two-step sign-in with the time-based codes of an authenticator app (TOTP, RFC 6238). File Browser knows nothing
// about it: KMShare keeps its session token back until the code is right as well.

const (
	totpPeriod    = 30
	recoveryCodes = 10
	ticketLife    = 10 * time.Minute
	ticketTries   = 5
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func totp(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	binary.Write(mac, binary.BigEndian, step)
	sum := mac.Sum(nil)
	n := binary.BigEndian.Uint32(sum[sum[19]&15:]) & 0x7fffffff
	return fmt.Sprintf("%06d", n%1000000)
}

// matchStep returns the time step of the code, or 0. One step of difference between the clocks is accepted.
func matchStep(secret []byte, code string, now time.Time, last int64) int64 {
	cur, found := now.Unix()/totpPeriod, int64(0)
	for s := cur - 1; s <= cur+1; s++ {
		if subtle.ConstantTimeCompare([]byte(totp(secret, s)), []byte(code)) == 1 && s > last {
			found = s
		}
	}
	return found
}

type factor struct {
	Name     string   `json:"name"` // the username at the setup, for the command line
	Secret   string   `json:"secret"`
	Last     int64    `json:"last"`     // the last used time step: a code works only once
	Recovery []string `json:"recovery"` // SHA-256 of the unused recovery codes
}

type factorData struct {
	Users    map[uint]factor `json:"users"`
	Required map[uint]bool   `json:"required"` // who cannot sign in without it, by the decision of an administrator
}

// factorStore reads the file every time, so a reset from the command line works on the running server too.
type factorStore struct {
	mu   sync.Mutex
	file string
}

func (s *factorStore) read() (factorData, error) {
	d := factorData{}
	data, err := os.ReadFile(s.file)
	if err == nil {
		err = json.Unmarshal(data, &d)
	} else if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if d.Users == nil {
		d.Users = map[uint]factor{}
	}
	if d.Required == nil {
		d.Required = map[uint]bool{}
	}
	return d, err
}

func (s *factorStore) change(f func(*factorData) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := s.read()
	if err != nil {
		return err
	}
	if err := f(&d); err != nil {
		return err
	}
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(s.file, data)
}

func openFactors(config string) (*factorStore, error) {
	s := &factorStore{file: filepath.Join(config, "twofactor.json")}
	_, err := s.read()
	return s, err
}

var errCode = badRequest{errors.New("wrong code")}

func normalCode(c string) string {
	return strings.ToLower(strings.NewReplacer(" ", "", "-", "").Replace(c))
}

func hashCode(c string) string {
	sum := sha256.Sum256([]byte(c))
	return hex.EncodeToString(sum[:])
}

// use checks and uses up a code of the app or a recovery code.
func (s *factorStore) use(id uint, code string) error {
	code = normalCode(code)
	return s.change(func(d *factorData) error {
		f, ok := d.Users[id]
		secret, err := b32.DecodeString(f.Secret)
		if !ok || err != nil || len(secret) == 0 {
			return errCode
		}
		if step := matchStep(secret, code, time.Now(), f.Last); step > 0 {
			f.Last = step
			d.Users[id] = f
			return nil
		}
		hash := hashCode(code)
		for i, h := range f.Recovery {
			if subtle.ConstantTimeCompare([]byte(h), []byte(hash)) == 1 {
				f.Recovery = append(f.Recovery[:i:i], f.Recovery[i+1:]...)
				d.Users[id] = f
				return nil
			}
		}
		return errCode
	})
}

func (s *factorStore) enroll(id uint, name, secret string, step int64) ([]string, error) {
	codes, f := []string{}, factor{Name: name, Secret: secret, Last: step}
	for range recoveryCodes {
		c := strings.ToLower(rand.Text()[:12])
		codes = append(codes, c[:4]+"-"+c[4:8]+"-"+c[8:])
		f.Recovery = append(f.Recovery, hashCode(c))
	}
	return codes, s.change(func(d *factorData) error {
		if _, ok := d.Users[id]; ok { // set up meanwhile, perhaps by the real owner of the account
			return badRequest{errors.New("already set up, sign in again")}
		}
		d.Users[id] = f
		return nil
	})
}

func (s *factorStore) reset(id uint) error {
	return s.change(func(d *factorData) error { delete(d.Users, id); return nil })
}

func (s *factorStore) resetName(name string) error {
	return s.change(func(d *factorData) error {
		for id, f := range d.Users {
			if f.Name == name {
				delete(d.Users, id)
				return nil
			}
		}
		return errors.New("this user has not set up two-step sign-in")
	})
}

// ---------------------------------------------------------------- sign-in

// ticket stands for a right password while the second step is missing.
type ticket struct {
	token, name, secret string // secret: the new one during the setup
	id                  uint
	tries               int
	expires             time.Time
}

type tickets struct {
	mu   sync.Mutex
	open map[string]*ticket
}

func (t *tickets) add(v *ticket) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.open == nil {
		t.open = map[string]*ticket{}
	}
	for k, o := range t.open {
		if time.Now().After(o.expires) || o.id == v.id && len(t.open) > 1000 {
			delete(t.open, k)
		}
	}
	key := rand.Text()
	v.expires = time.Now().Add(ticketLife)
	t.open[key] = v
	return key
}

// try returns the ticket and counts the attempt.
func (t *tickets) try(key string) (ticket, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	v := t.open[key]
	if v == nil || time.Now().After(v.expires) || v.tries >= ticketTries {
		delete(t.open, key)
		return ticket{}, false
	}
	v.tries++
	return *v, true
}

func (t *tickets) take(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, ok := t.open[key]
	delete(t.open, key)
	return ok
}

func tokenUser(token string) (id uint, name string) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, ""
	}
	var claims struct {
		User struct {
			ID       uint   `json:"id"`
			Username string `json:"username"`
		} `json:"user"`
	}
	data, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || json.Unmarshal(data, &claims) != nil {
		return 0, ""
	}
	return claims.User.ID, claims.User.Username
}

func tooMany(w http.ResponseWriter) {
	w.Header().Set("Retry-After", strconv.Itoa(int(tryWindow.Seconds())))
	fail(w, http.StatusTooManyRequests, "too many wrong attempts, try again in 15 minutes")
}

// password asks File Browser about a password. It returns the token, or answers the request itself.
func (a *app) password(w http.ResponseWriter, r *http.Request, name string, body []byte) (string, bool) {
	addr := a.clientAddr(r)
	key, addrKey := a.limitKeys(addr, "login:"+name)
	if a.limit.blocked(key, userTries) || a.limit.blocked(addrKey, addrTries) {
		tooMany(w)
		return "", false
	}
	res, err := a.call(r.Context(), http.MethodPost, "/api/login", "", body)
	if err != nil {
		fail(w, http.StatusBadGateway, "File Browser is not available")
		return "", false
	}
	defer res.Body.Close()
	out, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil || res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusForbidden {
			a.limit.fail(key, addrKey)
			log.Printf("Wrong password from %s", addr)
		}
		w.WriteHeader(max(res.StatusCode, http.StatusBadRequest))
		w.Write(out)
		return "", false
	}
	a.limit.reset(key)
	return string(out), true
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
		return
	}
	var cred struct{ Username string }
	json.Unmarshal(body, &cred)
	token, ok := a.password(w, r, cred.Username, body)
	if !ok {
		return
	}
	id, name := tokenUser(token)
	d, err := a.factors.read()
	if err != nil || id == 0 {
		log.Print("two-step sign-in: ", err)
		fail(w, http.StatusInternalServerError, "two-step sign-in is not available")
		return
	}
	_, has := d.Users[id]
	if (has || d.Required[id]) && r.URL.Query().Get("step") == "" {
		// a page from before an update that is still open, it would show the raw answer as an error
		http.Error(w, "Régi oldal van nyitva: frissítsd (Ctrl+F5), és lépj be újra. / This page is out of date: reload it (Ctrl+F5) and sign in again.",
			http.StatusPreconditionRequired)
		return
	}
	switch {
	case has:
		a.second(w, map[string]any{"step": "code", "ticket": a.tickets.add(&ticket{token: token, id: id, name: name})})
	case !d.Required[id]:
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, token)
	default:
		a.setup(w, token, id, name)
	}
}

// second answers with 428: the password is right, but there is one more step.
func (a *app) second(w http.ResponseWriter, v map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusPreconditionRequired)
	json.NewEncoder(w).Encode(v)
}

func (a *app) setup(w http.ResponseWriter, token string, id uint, name string) {
	raw := make([]byte, 20)
	rand.Read(raw)
	secret := b32.EncodeToString(raw)
	uri := "otpauth://totp/" + url.PathEscape("KMShare:"+name) + "?secret=" + secret + "&issuer=KMShare"
	code, err := qr.Encode(uri, qr.M)
	if err != nil {
		fail(w, http.StatusInternalServerError, "cannot draw the QR code")
		return
	}
	code.Scale = 6
	a.second(w, map[string]any{"step": "setup", "secret": secret, "uri": uri,
		"qr":     "data:image/png;base64," + base64.StdEncoding.EncodeToString(code.PNG()),
		"ticket": a.tickets.add(&ticket{token: token, id: id, name: name, secret: secret})})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(v) != nil {
		fail(w, http.StatusBadRequest, "invalid data")
		return false
	}
	return true
}

// postCode finishes the sign-in, and the setup if there was one.
func (a *app) postCode(w http.ResponseWriter, r *http.Request) {
	var in struct{ Ticket, Code string }
	if !decode(w, r, &in) {
		return
	}
	t, ok := a.tickets.try(in.Ticket)
	if !ok {
		fail(w, http.StatusGone, "sign in again")
		return
	}
	var recovery []string
	var err error
	if t.secret != "" {
		secret, _ := b32.DecodeString(t.secret)
		step := matchStep(secret, normalCode(in.Code), time.Now(), 0)
		if step == 0 {
			fail(w, http.StatusForbidden, errCode.Error())
			return
		}
		if !a.tickets.take(in.Ticket) {
			fail(w, http.StatusGone, "sign in again")
			return
		}
		recovery, err = a.factors.enroll(t.id, t.name, t.secret, step)
	} else {
		if !a.useCode(w, t.id, in.Code) {
			return
		}
		if !a.tickets.take(in.Ticket) {
			fail(w, http.StatusGone, "sign in again")
			return
		}
	}
	answer(w, map[string]any{"token": t.token, "recovery": recovery}, err)
}

// useCode checks a code. The limit counts for the account, wherever the attempts come from.
func (a *app) useCode(w http.ResponseWriter, id uint, code string) bool {
	key := fmt.Sprintf("code|%d", id)
	if a.limit.blocked(key, userTries) {
		tooMany(w)
		return false
	}
	err := a.factors.use(id, code)
	if err == nil {
		a.limit.reset(key)
		return true
	}
	if errors.Is(err, errCode) {
		a.limit.fail(key)
		log.Printf("Wrong sign-in code for user %d", id)
		fail(w, http.StatusForbidden, errCode.Error())
	} else {
		answer(w, nil, err)
	}
	return false
}

// ---------------------------------------------------------------- settings

type person struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Perm     struct {
		Admin bool `json:"admin"`
	} `json:"perm"`
}

// signedIn runs next with the user of the token in the X-Auth header, as File Browser knows them now.
func (a *app) signedIn(next func(http.ResponseWriter, *http.Request, person)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Auth")
		id, _ := tokenUser(token)
		me, err := a.person(r.Context(), token, id)
		if id == 0 || err != nil {
			fail(w, http.StatusUnauthorized, "sign in first")
			return
		}
		next(w, r, me)
	}
}

func (a *app) person(ctx context.Context, token string, id uint) (person, error) {
	var p person
	res, err := a.call(ctx, http.MethodGet, fmt.Sprintf("/api/users/%d", id), token, nil)
	if err != nil {
		return p, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return p, errors.New(res.Status)
	}
	err = json.NewDecoder(res.Body).Decode(&p)
	if err == nil && p.ID != id {
		err = errors.New("unexpected user")
	}
	return p, err
}

func (a *app) getFactor(w http.ResponseWriter, _ *http.Request, me person) {
	d, err := a.factors.read()
	f, on := d.Users[me.ID]
	out := map[string]any{"on": on, "required": d.Required[me.ID], "recovery": len(f.Recovery)}
	if me.Perm.Admin {
		users := map[uint]bool{}
		for id := range d.Users {
			users[id] = true
		}
		out["users"], out["needed"] = users, d.Required
	}
	answer(w, out, err)
}

// myPassword confirms a change with the password of the signed-in user.
func (a *app) myPassword(w http.ResponseWriter, r *http.Request, me person, pass string) (string, bool) {
	body, _ := json.Marshal(map[string]string{"username": me.Username, "password": pass})
	return a.password(w, r, me.Username, body)
}

// startFactor begins the setup for somebody who is signed in and has none yet.
func (a *app) startFactor(w http.ResponseWriter, r *http.Request, me person) {
	var in struct{ Password string }
	if !decode(w, r, &in) {
		return
	}
	if d, err := a.factors.read(); err != nil || d.Users[me.ID].Secret != "" {
		fail(w, http.StatusConflict, "already set up")
		return
	}
	if token, ok := a.myPassword(w, r, me, in.Password); ok {
		a.setup(w, token, me.ID, me.Username)
	}
}

// resetFactor removes the second step: the own one with a code (new phone), somebody else's as an administrator (lost phone).
func (a *app) resetFactor(w http.ResponseWriter, r *http.Request, me person) {
	var in struct {
		ID             uint
		Password, Code string
	}
	if !decode(w, r, &in) {
		return
	}
	if in.ID != me.ID && !me.Perm.Admin {
		fail(w, http.StatusForbidden, "administrators only")
		return
	}
	if _, ok := a.myPassword(w, r, me, in.Password); !ok {
		return
	}
	if in.ID == me.ID && !a.useCode(w, me.ID, in.Code) {
		return
	}
	err := a.factors.reset(in.ID)
	if err == nil {
		err = a.ended.end(in.ID)
	}
	answer(w, map[string]any{}, err)
}

func (a *app) requireFactor(w http.ResponseWriter, r *http.Request, me person) {
	var in struct {
		ID       uint
		Required bool
		Password string
	}
	if !decode(w, r, &in) {
		return
	}
	if !me.Perm.Admin || in.ID == 0 {
		fail(w, http.StatusForbidden, "administrators only")
		return
	}
	if _, ok := a.myPassword(w, r, me, in.Password); !ok {
		return
	}
	missing := false
	err := a.factors.change(func(d *factorData) error {
		missing = in.Required && !d.Required[in.ID] && d.Users[in.ID].Secret == ""
		if in.Required {
			d.Required[in.ID] = true
		} else {
			delete(d.Required, in.ID)
		}
		return nil
	})
	if err == nil && missing { // no more access until it is set up
		err = a.ended.end(in.ID)
	}
	answer(w, map[string]any{}, err)
}
