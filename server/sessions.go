package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// endedSessions refuses the tokens that were issued before the password of their user changed.
// File Browser itself accepts them until they expire (GHSA-v7vv-5wj2-gfcj).
type endedSessions struct {
	mu     sync.RWMutex
	file   string
	before map[uint]int64 // user ID (everyone: 0) -> Unix time
}

const everyone = 0

func openEnded(dir string) (*endedSessions, error) {
	e := &endedSessions{file: filepath.Join(dir, "sessions.json"), before: map[uint]int64{}}
	data, err := os.ReadFile(e.file)
	if errors.Is(err, os.ErrNotExist) {
		return e, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &e.before)
	}
	return e, err
}

func (e *endedSessions) end(user uint) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	next := maps.Clone(e.before)
	if next == nil {
		next = map[uint]int64{}
	}
	next[user] = time.Now().Unix()
	e.before = next // in force even if it cannot be saved
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	return writeFile(e.file, data)
}

// requestToken finds the token the same way as File Browser does.
func requestToken(r *http.Request) string {
	if t := r.Header.Get("X-Auth"); strings.Count(t, ".") == 2 {
		return t
	}
	if c, err := r.Cookie("auth"); err == nil && r.Method == http.MethodGet && strings.Count(c.Value, ".") == 2 {
		return c.Value
	}
	return ""
}

// refuses only reads the claims: a token with forged ones is refused by File Browser for its signature.
func (e *endedSessions) refuses(r *http.Request) bool {
	token := requestToken(r)
	if token == "" {
		return false
	}
	var claims struct {
		User struct {
			ID uint `json:"id"`
		} `json:"user"`
		IssuedAt float64 `json:"iat"`
	}
	data, err := base64.RawURLEncoding.DecodeString(strings.Split(token, ".")[1])
	if err != nil || json.Unmarshal(data, &claims) != nil {
		return true
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	return int64(claims.IssuedAt) < max(e.before[claims.User.ID], e.before[everyone])
}

// putUser passes a user change on and ends the user's sessions if the password has changed.
func (a *app) putUser(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
		return
	}
	r.Body, r.ContentLength, r.TransferEncoding = io.NopCloser(bytes.NewReader(body)), int64(len(body)), nil
	var change struct {
		Data struct {
			ID       uint   `json:"id"`
			Password string `json:"password"`
		} `json:"data"`
	}
	// File Browser decodes the first JSON value as well, and refuses an ID that differs from the one in the path
	known := json.NewDecoder(bytes.NewReader(body)).Decode(&change) == nil
	s := &statusWriter{ResponseWriter: w}
	a.proxy.ServeHTTP(s, r)
	if known && change.Data.Password != "" && s.code == http.StatusOK {
		if err := a.ended.end(change.Data.ID); err != nil {
			log.Print("sessions: ", err)
		}
	}
}
