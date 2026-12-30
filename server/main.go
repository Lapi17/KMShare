// KMShare: a clean, customizable file manager and file sharing server.
//
// This program is the front of the container. It prepares the data folders, starts File Browser
// (see filebrowser/) on a private Unix socket and publishes it with the KMShare
// interface, the personalization API and protection against password guessing.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"
)

// Version is set at build time (-ldflags "-X main.Version=...").
var Version = "dev"

const minPassword = 12

type options struct {
	listen, bin, root, config, socket, ace string
	trustProxy                             bool
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func loadOptions() options {
	trust, _ := strconv.ParseBool(env("KMSHARE_TRUST_PROXY", "false"))
	return options{
		listen:     env("KMSHARE_LISTEN", ":8080"),
		bin:        env("KMSHARE_FILEBROWSER", "/usr/local/bin/filebrowser"),
		root:       env("KMSHARE_ROOT", "/srv"),
		config:     env("KMSHARE_CONFIG", "/config"),
		socket:     env("KMSHARE_SOCKET", "/tmp/kmshare.sock"),
		ace:        "/usr/share/kmshare/ace",
		trustProxy: trust,
	}
}

func (o options) db() string { return filepath.Join(o.config, "kmshare.db") }

func main() {
	log.SetFlags(log.LstdFlags)
	o := loadOptions()
	args := os.Args[1:]
	var err error
	switch {
	case len(args) == 0 || args[0] == "serve":
		err = serve(o)
	case args[0] == "health":
		err = health(o)
	case args[0] == "version":
		fmt.Println("KMShare", Version)
	case args[0] == "passwd" && len(args) == 3:
		if err = dropPrivileges(o); err == nil {
			err = o.filebrowser("users", "update", "--password="+args[2], "--", args[1])
		}
		if err == nil { // the ID is not known here: everybody has to sign in again
			var ended *endedSessions
			if ended, err = openEnded(o.config); err == nil {
				err = ended.end(everyone)
			}
		}
		if err == nil {
			fmt.Println("Password changed.")
		}
	case args[0] == "reset-2fa" && len(args) == 2: // works while the server is running
		if err = dropPrivileges(o); err == nil {
			err = (&factorStore{file: filepath.Join(o.config, "twofactor.json")}).resetName(args[1])
		}
		if err == nil {
			fmt.Println("Done, it can be set up again at the next sign-in.")
		}
	default:
		err = errors.New("usage: kmshare [serve | health | version | passwd <user> <new password> | reset-2fa <user>]")
	}
	if err != nil {
		log.Fatal("KMShare: ", err)
	}
}

func health(o options) error {
	host, port, err := net.SplitHostPort(o.listen)
	if err != nil {
		return err
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	c := http.Client{Timeout: 4 * time.Second}
	res, err := c.Get("http://" + net.JoinHostPort(host, port) + "/_km/health")
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("unhealthy: %s", res.Status)
	}
	return nil
}

// dropPrivileges gives the configuration folder to PUID:PGID and continues as that user.
// When the container already runs as a normal user (docker --user), nothing has to be done.
func dropPrivileges(o options) error {
	if err := os.MkdirAll(o.config, 0o750); err != nil {
		return err
	}
	if os.Geteuid() != 0 {
		return nil
	}
	uid, err1 := strconv.Atoi(env("PUID", "1000"))
	gid, err2 := strconv.Atoi(env("PGID", "1000"))
	if err1 != nil || err2 != nil || uid < 0 || gid < 0 {
		return errors.New("PUID and PGID must be numbers")
	}
	if uid == 0 {
		log.Print("WARNING: PUID=0, KMShare keeps running as root")
		return nil
	}
	root, err := os.OpenRoot(o.config) // confined: a link swapped in meanwhile cannot lead out of the folder
	if err != nil {
		return err
	}
	defer root.Close()
	err = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok && int(st.Uid) == uid && int(st.Gid) == gid {
			return nil
		}
		return root.Lchown(p, uid, gid)
	})
	if err != nil {
		return fmt.Errorf("configuration folder: %w", err)
	}
	// A folder that Docker has just created belongs to root. Folders with content are never touched.
	for _, dir := range []string{o.root, filepath.Join(o.root, defaultFolder)} {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			continue
		}
		if err := os.Chown(dir, uid, gid); err != nil {
			log.Printf("WARNING: cannot change the owner of %s: %v", dir, err)
		}
	}
	if err := syscall.Setgroups([]int{gid}); err != nil {
		return err
	}
	if err := syscall.Setgid(gid); err != nil {
		return err
	}
	return syscall.Setuid(uid)
}

func (o options) command(args ...string) *exec.Cmd {
	cmd := exec.Command(o.bin, args...)
	cmd.Dir = "/"
	// Only the necessary variables: a stray FB_* setting cannot weaken the configuration.
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=/tmp", "TZ=" + os.Getenv("TZ"), "KMSHARE_GATE=" + gateFile(o.config)}
	return cmd
}

func (o options) filebrowser(args ...string) error {
	full := append([]string{args[0], args[1], "--database", o.db()}, args[2:]...)
	out, err := o.command(full...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w\n%s", args[0], args[1], err, out)
	}
	return nil
}

func randomPassword(n int) (string, error) {
	const chars = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	for i := range b {
		k, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			return "", err
		}
		b[i] = chars[k.Int64()]
	}
	return string(b), nil
}

// firstRun creates the database and the administrator. A failure leaves no half-finished database.
func firstRun(o options) error {
	if _, err := os.Stat(o.db()); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	user, pass := env("KMSHARE_ADMIN_USER", "admin"), os.Getenv("KMSHARE_ADMIN_PASSWORD")
	if strings.HasPrefix(user, "-") {
		return errors.New("KMSHARE_ADMIN_USER must not start with a dash")
	}
	generated := pass == ""
	if generated {
		var err error
		if pass, err = randomPassword(16); err != nil {
			return err
		}
	} else if len(pass) < minPassword {
		return fmt.Errorf("KMSHARE_ADMIN_PASSWORD must be at least %d characters long", minPassword)
	}
	mode := env("KMSHARE_THEME", "auto")
	if !validMode(mode) {
		return errors.New("KMSHARE_THEME must be auto, light or dark")
	}
	locale := env("KMSHARE_LOCALE", "en")
	err := o.filebrowser("config", "init", "--root", o.root, "--auth.method", "json",
		"--branding.name", env("KMSHARE_NAME", "KMShare"), "--branding.theme", fbTheme(mode),
		"--branding.disableExternal", "--hideLoginButton", "--perm.execute=false", "--locale", locale,
		"--minimumPasswordLength", strconv.Itoa(minPassword))
	if err == nil {
		err = o.filebrowser("users", "add", "--perm.admin", "--perm.execute=false", "--locale", locale, "--", user, pass)
	}
	if err != nil {
		os.Remove(o.db())
		return fmt.Errorf("first start: %w", err)
	}
	log.Printf("Administrator created: %s", user)
	if generated {
		log.Printf("Generated password (shown only once, change it after signing in): %s", pass)
	}
	return nil
}

func checkWritable(dir string) {
	f, err := os.CreateTemp(dir, ".kmshare-*")
	if err != nil {
		log.Printf("WARNING: %s is not writable for user %d:%d, uploads will fail. Set PUID/PGID to the owner of the folder. (%v)",
			dir, os.Geteuid(), os.Getegid(), err)
		return
	}
	f.Close()
	os.Remove(f.Name())
}

func serve(o options) error {
	log.Printf("KMShare %s", Version)
	if err := dropPrivileges(o); err != nil {
		return err
	}
	if err := firstRun(o); err != nil {
		return err
	}
	if info, err := os.Stat(filepath.Join(o.root, defaultFolder)); err == nil && info.IsDir() {
		checkWritable(filepath.Join(o.root, defaultFolder))
	} else {
		checkWritable(o.root)
	}
	os.Remove(o.socket)

	app, err := newApp(o) // also writes the list of the shared folders, before File Browser starts
	if err != nil {
		return err
	}
	child := o.command("--database", o.db(), "--root", o.root, "--socket", o.socket, "--socketPerm", "384",
		"--cacheDir", filepath.Join(o.config, "cache"), "--disableExec=true",
		"--tokenExpirationTime", env("KMSHARE_SESSION", "12h"))
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	if err := child.Start(); err != nil {
		return err
	}
	exited := make(chan error, 1)
	go func() { exited <- child.Wait() }()

	srv := &http.Server{Addr: o.listen, Handler: app, ReadHeaderTimeout: 20 * time.Second, IdleTimeout: 2 * time.Minute}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Printf("Listening on %s", o.listen)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	select {
	case err := <-exited:
		return fmt.Errorf("File Browser stopped unexpectedly: %v", err)
	case err := <-failed:
		child.Process.Signal(syscall.SIGTERM)
		<-exited
		return err
	case <-stop:
	}
	log.Print("Stopping")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	child.Process.Signal(syscall.SIGTERM)
	select {
	case <-exited:
	case <-time.After(3 * time.Second):
		child.Process.Kill()
	}
	return nil
}
