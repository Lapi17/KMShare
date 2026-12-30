package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
)

// defaultFolder is shared on a fresh installation; the drives next to it wait for the administrator's choice.
const defaultFolder = "/KMShare"

// gate is what File Browser may serve; it reads the file at every request (filebrowser/kmshare.patch).
type gate struct {
	All     bool     `json:"all"`
	Paths   []string `json:"paths"`
	Private []string `json:"private"`
	Homes   []string `json:"homes"` // <home>/<user>/.<name> holds keys and passwords, it is never served
}

// homeFolder is where docker-compose.yml attaches /home of the machine.
const homeFolder = "/home"

// closed reports whether the folder may never be shared.
func (g gate) closed(p string) bool {
	for _, private := range g.Private {
		if within(p, private) {
			return true
		}
	}
	for _, h := range g.Homes {
		if rest, ok := strings.CutPrefix(p, h+"/"); ok {
			parts := strings.Split(rest, "/")
			return strings.HasPrefix(parts[0], ".") || len(parts) > 1 && strings.HasPrefix(parts[1], ".")
		}
	}
	return false
}

type gateStore struct {
	mu         sync.Mutex
	file, root string
	cur        gate
}

func gateFile(config string) string { return filepath.Join(config, "folders.json") }

type mount struct{ dev, source, target string }

// parseMounts reads /proc/self/mountinfo: major:minor, the folder within that filesystem and the mount point.
func parseMounts(data string) []mount {
	var list []mount
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	for _, line := range strings.Split(data, "\n") {
		if f := strings.Fields(line); len(f) > 5 {
			list = append(list, mount{f[2], unescape.Replace(f[3]), unescape.Replace(f[4])})
		}
	}
	return list
}

func mounts() []mount {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		log.Print("mounts: ", err)
	}
	return parseMounts(string(data))
}

func within(p, dir string) bool {
	return p == dir || dir == "/" || strings.HasPrefix(p, dir+"/")
}

// privatePaths finds the settings folder of KMShare on the drives: whoever could write it would be the administrator.
func privatePaths(list []mount, root, config string) []string {
	out := []string{}
	if within(config, root) {
		out = append(out, "/"+strings.TrimPrefix(strings.TrimPrefix(config, root), "/"))
	}
	var own *mount
	for i := range list { // the last matching mount is the visible one
		if within(config, list[i].target) && (own == nil || len(list[i].target) >= len(own.target)) {
			own = &list[i]
		}
	}
	if own == nil {
		return out
	}
	real := path.Join(own.source, strings.TrimPrefix(config, own.target))
	for _, m := range list {
		if m.dev == own.dev && within(m.target, root) && within(real, m.source) {
			p := path.Join(m.target, strings.TrimPrefix(real, strings.TrimSuffix(m.source, "/")))
			out = append(out, path.Join("/", strings.TrimPrefix(p, root)))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func openGate(root, config string) (*gateStore, error) {
	s := &gateStore{file: gateFile(config), root: root}
	list := mounts()
	data, err := os.ReadFile(s.file)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, &s.cur); err != nil {
			return nil, fmt.Errorf("%s: %w", s.file, err)
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	case slices.ContainsFunc(list, func(m mount) bool { return m.target == root }):
		s.cur.All = true // one folder at /srv, as before 1.2: all of it is meant to be shared
	default:
		if info, err := os.Stat(filepath.Join(root, defaultFolder)); err == nil && info.IsDir() {
			s.cur.Paths = []string{defaultFolder}
		}
	}
	s.cur.Private = privatePaths(list, root, config)
	s.cur.Homes = []string{homeFolder}
	return s, s.save(s.cur)
}

func (s *gateStore) save(g gate) error {
	if g.Paths == nil {
		g.Paths = []string{}
	}
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(s.file, data); err != nil {
		return err
	}
	s.cur = g
	return nil
}

func (s *gateStore) get() gate {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cur
}

// real checks a folder name that came from the browser: it has to be an existing folder, not reached through
// a symbolic link and not a private one.
func (s *gateStore) real(p string) (string, error) {
	bad := badRequest{fmt.Errorf("this folder cannot be used: %s", p)}
	if !strings.HasPrefix(p, "/") || path.Clean(p) != p || strings.ContainsRune(p, 0) {
		return "", bad
	}
	full := filepath.Join(s.root, p)
	if real, err := filepath.EvalSymlinks(full); err != nil || real != full {
		return "", bad
	}
	if info, err := os.Stat(full); err != nil || !info.IsDir() {
		return "", bad
	}
	if s.get().closed(p) {
		return "", bad
	}
	return full, nil
}

// choose stores the folders to share. A folder that is not there now (an unplugged drive) can stay, but not be added.
func (s *gateStore) choose(paths []string) error {
	if len(paths) > 500 {
		return badRequest{errors.New("too many folders")}
	}
	old := s.get()
	for _, p := range paths {
		if p == "/" && !old.All {
			return badRequest{errors.New("choose drives or folders")}
		}
		if _, err := s.real(p); err != nil && !slices.Contains(old.Paths, p) {
			return err
		}
	}
	keep := []string{}
	for _, p := range paths { // a folder within another chosen one is not needed
		if !slices.ContainsFunc(paths, func(o string) bool { return o != p && within(p, o) }) {
			keep = append(keep, p)
		}
	}
	slices.Sort(keep)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.save(gate{All: slices.Contains(keep, "/"), Paths: slices.Compact(keep), Private: s.cur.Private, Homes: s.cur.Homes})
}

type drive struct {
	Part  bool   `json:"part"` // only a folder of the drive is attached
	Path  string `json:"path"`
	Total uint64 `json:"total"`
	Free  uint64 `json:"free"`
	Write bool   `json:"write"`
	Read  bool   `json:"read"`
}

type folder struct {
	Name  string `json:"name"`
	Write bool   `json:"write"`
	Read  bool   `json:"read"`
}

func access(p string, mode uint32) bool { return syscall.Access(p, mode) == nil }

const (
	canRead  = 4 | 1 // list and enter
	canWrite = 2
)

// drives lists what is mounted under the root. A folder that only holds other mounts (/mnt) is not a drive.
func (s *gateStore) drives() []drive {
	targets, part := []string{}, map[string]bool{}
	for _, m := range mounts() {
		if within(m.target, s.root) {
			targets = append(targets, m.target)
			part[m.target] = m.source != "/"
		}
	}
	slices.Sort(targets)
	out := []drive{}
	for _, t := range slices.Compact(targets) {
		entries, err := os.ReadDir(t)
		holder := err == nil && slices.ContainsFunc(targets, func(o string) bool { return o != t && within(o, t) })
		for _, e := range entries {
			full := filepath.Join(t, e.Name())
			if !slices.ContainsFunc(targets, func(o string) bool { return within(o, full) }) {
				holder = false
			}
		}
		empty := err == nil && len(entries) == 0 && t != s.root+defaultFolder && t != s.root && !strings.Contains(strings.TrimPrefix(t, s.root+"/"), "/")
		if holder || empty { // empty: /media without a drive
			continue
		}
		d := drive{Path: path.Join("/", strings.TrimPrefix(t, s.root)), Part: part[t], Read: access(t, canRead), Write: access(t, canWrite)}
		var st syscall.Statfs_t
		if syscall.Statfs(t, &st) == nil {
			d.Total, d.Free = st.Blocks*uint64(st.Bsize), st.Bavail*uint64(st.Bsize)
		}
		out = append(out, d)
	}
	return out
}

func (s *gateStore) folders(p string) ([]folder, error) {
	full, err := s.real(p)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(full)
	if errors.Is(err, fs.ErrPermission) {
		return nil, badRequest{errors.New("KMShare has no permission to open this folder")}
	}
	if err != nil {
		return nil, err
	}
	out := []folder{}
	for _, e := range entries {
		sub := filepath.Join(full, e.Name())
		if !e.IsDir() || s.get().closed(path.Join(p, e.Name())) {
			continue
		}
		out = append(out, folder{Name: e.Name(), Read: access(sub, canRead), Write: access(sub, canWrite)})
	}
	return out, nil
}

// ---------------------------------------------------------------- API (administrators)

func answer(w http.ResponseWriter, v any, err error) {
	var bad badRequest
	switch {
	case errors.As(err, &bad):
		fail(w, http.StatusBadRequest, bad.Error())
	case err != nil:
		log.Print("folders: ", err)
		fail(w, http.StatusInternalServerError, "cannot read or save the folders")
	default:
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(v)
	}
}

func (a *app) getDrives(w http.ResponseWriter, _ *http.Request) {
	g := a.gate.get()
	paths := g.Paths
	if g.All {
		paths = []string{"/"}
	}
	answer(w, map[string]any{"paths": paths, "drives": a.gate.drives()}, nil)
}

func (a *app) getFolders(w http.ResponseWriter, r *http.Request) {
	list, err := a.gate.folders(r.URL.Query().Get("path"))
	answer(w, list, err)
}

func (a *app) putDrives(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Paths []string `json:"paths"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil || in.Paths == nil {
		fail(w, http.StatusBadRequest, "invalid data")
		return
	}
	err := a.gate.choose(in.Paths)
	if err == nil {
		log.Printf("Shared folders: %q", a.gate.get().Paths)
	}
	answer(w, map[string]any{"paths": in.Paths}, err)
}
