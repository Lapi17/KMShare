package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// look is the site-wide appearance, stored in <config>/look.json. The site name and the light/dark
// mode live in File Browser's own settings, so its settings page and KMShare never disagree.
type look struct {
	Accent     string `json:"accent"`
	Background string `json:"background"` // plain, gradient or image
	Radius     int    `json:"radius"`     // px
	Density    string `json:"density"`    // comfortable or compact
	Font       string `json:"font"`       // system, rounded, serif or mono
	FontSize   int    `json:"fontSize"`   // px
	LoginText  string `json:"loginText"`
	CustomCSS  string `json:"customCss"`
	Logo       string `json:"logo"`      // stored file name, empty: built-in logo
	Wallpaper  string `json:"wallpaper"` // stored file name, empty: none
	Rev        int    `json:"rev"`

	// the sign-in page
	LoginTitle      string `json:"loginTitle"`      // empty: the site name
	LoginShowTitle  bool   `json:"loginShowTitle"`  //
	LoginShowLogo   bool   `json:"loginShowLogo"`   //
	LoginLogoSize   int    `json:"loginLogoSize"`   // px
	LoginLayout     string `json:"loginLayout"`     // center, left or right
	LoginCard       string `json:"loginCard"`       // solid, glass or none
	LoginAccent     string `json:"loginAccent"`     // empty: the accent color of the site
	LoginMode       string `json:"loginMode"`       // site, auto, light or dark
	LoginBackground string `json:"loginBackground"` // site, plain, gradient or image
	LoginLogo       string `json:"loginLogo"`       // stored file name, empty: the logo of the site
	LoginWallpaper  string `json:"loginWallpaper"`  // stored file name, empty: none
}

var (
	colorRe     = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	backgrounds = []string{"plain", "gradient", "image"}
	densities   = []string{"comfortable", "compact"}
	layouts     = []string{"center", "left", "right"}
	cards       = []string{"solid", "glass", "none"}
	fonts       = []string{"system", "rounded", "serif", "mono"}
	imageTypes  = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp", "image/gif": ".gif"}
)

func defaultLook() look {
	return look{Accent: "#4f6ef7", Background: "gradient", Radius: 12, Density: "comfortable", Font: "system", FontSize: 15,
		LoginShowTitle: true, LoginShowLogo: true, LoginLogoSize: 64, LoginLayout: "center", LoginCard: "solid", LoginMode: "site", LoginBackground: "site"}
}

var imageKinds = []string{"logo", "wallpaper", "login-logo", "login-wallpaper"}

// image returns the stored file name of an image and, for wallpapers, the setting that shows it.
func (l *look) image(kind string) (name, background *string) {
	switch kind {
	case "logo":
		return &l.Logo, nil
	case "wallpaper":
		return &l.Wallpaper, &l.Background
	case "login-logo":
		return &l.LoginLogo, nil
	default:
		return &l.LoginWallpaper, &l.LoginBackground
	}
}

func (l *look) validate() error {
	l.Accent = strings.ToLower(l.Accent)
	l.LoginAccent = strings.ToLower(l.LoginAccent)
	l.LoginText, l.LoginTitle = strings.TrimSpace(l.LoginText), strings.TrimSpace(l.LoginTitle)
	switch {
	case !colorRe.MatchString(l.Accent):
		return errors.New("accent must be a #rrggbb color")
	case !slices.Contains(backgrounds, l.Background):
		return errors.New("unknown background")
	case !slices.Contains(densities, l.Density):
		return errors.New("unknown density")
	case !slices.Contains(fonts, l.Font):
		return errors.New("unknown font")
	case l.Radius < 0 || l.Radius > 24:
		return errors.New("radius must be between 0 and 24")
	case l.FontSize < 13 || l.FontSize > 19:
		return errors.New("font size must be between 13 and 19")
	case utf8.RuneCountInString(l.LoginText) > 300:
		return errors.New("the welcome text is too long")
	case utf8.RuneCountInString(l.LoginTitle) > 60:
		return errors.New("the title of the sign-in page is too long")
	case l.LoginAccent != "" && !colorRe.MatchString(l.LoginAccent):
		return errors.New("the accent of the sign-in page must be a #rrggbb color")
	case l.LoginLogoSize < 32 || l.LoginLogoSize > 200:
		return errors.New("the logo size must be between 32 and 200")
	case !slices.Contains(layouts, l.LoginLayout):
		return errors.New("unknown layout")
	case !slices.Contains(cards, l.LoginCard):
		return errors.New("unknown card style")
	case l.LoginMode != "site" && !validMode(l.LoginMode):
		return errors.New("unknown theme of the sign-in page")
	case l.LoginBackground != "site" && !slices.Contains(backgrounds, l.LoginBackground):
		return errors.New("unknown background of the sign-in page")
	case len(l.CustomCSS) > 64<<10:
		return errors.New("the custom CSS is too long")
	}
	return nil
}

func validMode(m string) bool { return m == "auto" || m == "light" || m == "dark" }

func fbTheme(mode string) string {
	if mode == "auto" {
		return ""
	}
	return mode
}

// onAccent returns the readable text color on the accent color.
func onAccent(hex string) string {
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil {
		return "#ffffff"
	}
	if 299*(n>>16&255)+587*(n>>8&255)+114*(n&255) > 165000 {
		return "#16181d"
	}
	return "#ffffff"
}

type lookStore struct {
	mu  sync.RWMutex
	dir string
	cur look
}

func openLook(dir string) (*lookStore, error) {
	s := &lookStore{dir: dir, cur: defaultLook()}
	data, err := os.ReadFile(s.file())
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	l := defaultLook()
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("%s: %w", s.file(), err)
	}
	if err := l.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", s.file(), err)
	}
	// the names come from this program; a hand-edited file must not point elsewhere
	for _, kind := range imageKinds {
		name, _ := l.image(kind)
		*name = safeName(*name)
	}
	s.cur = l
	return s, nil
}

func safeName(n string) string {
	if n == "" || filepath.Base(n) != n || n == "." || n == ".." {
		return ""
	}
	return n
}

func (s *lookStore) file() string { return filepath.Join(s.dir, "look.json") }

func (s *lookStore) get() look {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cur
}

func (s *lookStore) save(l look) error { // the caller holds the lock
	l.Rev = s.cur.Rev + 1
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(s.file(), data); err != nil {
		return err
	}
	s.cur = l
	return nil
}

// update replaces the settings; the images are managed separately.
func (s *lookStore) update(l look) (look, error) {
	if err := l.validate(); err != nil {
		return look{}, badRequest{err}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, kind := range imageKinds {
		name, background := l.image(kind)
		current, _ := s.cur.image(kind)
		*name = *current
		if background != nil && *background == "image" && *name == "" {
			return look{}, badRequest{errors.New("upload a background image first")}
		}
	}
	err := s.save(l)
	return s.cur, err
}

// setImage stores (or, with no data, removes) an image.
func (s *lookStore) setImage(kind string, data []byte) (look, error) {
	name := ""
	if data != nil {
		ext, ok := imageTypes[http.DetectContentType(data)]
		if !ok {
			return look{}, badRequest{errors.New("only PNG, JPEG, WebP and GIF images are accepted")}
		}
		name = kind + ext
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.cur
	target, background := l.image(kind)
	old := *target
	if name != "" {
		if err := writeFile(filepath.Join(s.dir, name), data); err != nil {
			return look{}, err
		}
	}
	*target = name
	if background != nil {
		if name != "" {
			*background = "image"
		} else if *background == "image" {
			*background = map[string]string{"wallpaper": "gradient", "login-wallpaper": "site"}[kind]
		}
	}
	if err := s.save(l); err != nil {
		return look{}, err
	}
	if old != "" && old != name {
		os.Remove(filepath.Join(s.dir, old))
	}
	return s.cur, nil
}

// writeFile replaces a file atomically: a power cut cannot leave a half-written one.
func writeFile(name string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(name), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(f.Name(), name)
	}
	return err
}

type badRequest struct{ error }
