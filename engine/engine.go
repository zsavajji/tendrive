package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/accounting"
	"github.com/rclone/rclone/fs/cache"
	"github.com/rclone/rclone/fs/config"
	"github.com/rclone/rclone/fs/config/configfile"
	"github.com/rclone/rclone/fs/config/obscure"
	fslog "github.com/rclone/rclone/fs/log"
	"github.com/rclone/rclone/fs/rc"
	"github.com/rclone/rclone/lib/atexit"
	"github.com/rclone/rclone/lib/oauthutil"
)

const version = "1.0.4"

const (
	firstPort     = 47811
	maxAccounts   = 32 // ports 47811 to 47842
	signinTimeout = 10 * time.Minute
	maxKey        = 64 << 10
)

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,31}$`)

// reservedName is a source name the File Manager refuses for a new source: on the Q10 "OneDrive" and
// "OneDrive-TD" never mounted (todtm: "Received response errno=22", "webdav mount failed: Invalid
// argument") while "MSOneDriveNEW" and "od-test", the same account, did: a name that starts with it.
// ponytail: Dropbox and Box are reserved on suspicion (BB10's own cloud integrations), not tested;
// case-insensitive on suspicion too.
func reservedName(n string) bool {
	l := strings.ToLower(n)
	if l == strings.ToLower(offlineName) { // the folder of the offline copies (pins.go)
		return true
	}
	for _, p := range []string{"onedrive", "dropbox", "box"} {
		if strings.HasPrefix(l, p) {
			return true
		}
	}
	return false
}

var errNoKey = &Error{"no_key", "this service needs your own OAuth key: Settings, OAuth keys"}

var errReserved = &Error{"bad_name", "the File Manager refuses names that start with OneDrive, Dropbox or Box, and Tendrive holds the offline folders: choose another"}

// The types the UI offers, and local for the tests.
var types = map[string]bool{"drive": true, "onedrive": true, "dropbox": true, "box": true, "yandex": true,
	"mega": true, "webdav": true, "ftp": true, "sftp": true, "smb": true, "s3": true, "local": true}

// Remote is an account as replies and events give it.
type Remote struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
	Port    int    `json:"port"`
	Serving bool   `json:"serving"`
	Error   string `json:"error"`
	Pins    []Pin  `json:"pins"` // filled in copies only: the account's own are in pins
}

type account struct {
	Remote
	order    int    // the user's order (tendrive_order); not in the JSON
	icon     string // the File Manager icon (tendrive_icon): iconService (or ""), iconTendrive or iconSystem
	folder   string // the folder of an ftp, sftp or smb server the account serves (tendrive_folder), "" for its root
	serveID  string // rclone's id of the running WebDAV server
	starting bool
	gen      int   // bumped by every stop, so a start that ends after it is dropped
	pins     []Pin // the folders kept offline (pins.go); under mu
}

type signinInfo struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type engine struct {
	data, secret string
	memMB        int
	srv          *Server
	vault        *vault
	iconRoot     string            // the folder of the app's public icons (icons.go)
	recordsDir   string            // the File Manager's source records (ppsRemote; a temp folder in tests)
	sharedDir    string            // where the offline folders go (pins.go)
	netDir       string            // the phone's network state in PPS, for Wi-Fi only (pins.go)
	navDir       string            // the navigator's objects in PPS: what is on screen (live.go)
	iconErrs     map[string]string // the last icon write error per account, logged once (icons.go; under mu)

	iconMu    sync.Mutex
	iconWatch map[string]bool // the accounts whose record has a watcher (icons_qnx.go)

	mu        sync.Mutex
	accounts  map[string]*account
	signin    *signinInfo
	cfgName   string             // the remote of the running config step
	cfgCancel context.CancelFunc // ends the running config step
	queue     []*Upload          // not finished, the running one first
	finished  []*Upload          // the last 20 finished
	nextID    int
	uploading bool

	cfgMu    sync.Mutex // one config step at a time: rclone's sign-in server has one port
	pending  string     // a remote.create waiting for an answer, not an account yet; with cfgMu held
	advanced bool       // that create asked for advanced setup: rclone's questions all reach the UI; with cfgMu held
	opMu     sync.Mutex // one remote.set, remote.delete or new account at a time
	serveMu  sync.Mutex // orders serve/start and serve/stop; taken before mu

	syncMu     sync.Mutex         // held by the runner through one pin's run; after opMu, before mu (pins.go)
	kick       chan struct{}      // wakes the runner
	syncCancel context.CancelFunc // ends the running pin's run; under mu
	syncing    bool               // a pin's run is going; under mu
	halting    int                // haltSync callers waiting for syncMu: the runner starts nothing; under mu

	idle func() // arms the check that ends an engine nobody uses while Tendrive is off (service)
}

// service is the headless engine of docs/protocol.md, section 7.
func service(args []string) {
	// The navigator first: it slays a headless process that has not reached it within 6 s.
	stop := make(chan os.Signal, 1)
	netCh := make(chan string, 1)
	connectNavigator(stop, func(key string) { // the latest network state (or invoke) wins
		select {
		case <-netCh:
		default:
		}
		netCh <- key
	})
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	// The navigator adds the package name and invoke://localhost: logged and ignored.
	data := os.Getenv("HOME")
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--data" {
			data = args[i+1]
		}
	}
	if data == "" {
		data = "."
	}
	data, _ = filepath.Abs(data)

	// The log file: a headless process's stderr goes nowhere.
	if err := fs.GlobalOptionsInit(); err != nil {
		fmt.Fprintln(os.Stderr, "options:", err)
		os.Exit(1)
	}
	logFile := filepath.Join(data, "logs", "tendrived.log")
	if err := os.MkdirAll(filepath.Dir(logFile), 0o700); err != nil {
		fmt.Fprintln(os.Stderr, "log:", err)
		os.Exit(1)
	}
	fslog.Opt.File = logFile
	fslog.Opt.MaxSize = fs.SizeSuffix(1 << 20) // the previous one is kept once it passes 1 MB
	fslog.Opt.MaxBackups = 1
	fslog.InitLogging()
	ci := fs.GetConfig(context.Background())
	ci.AskPassword = false // the engine has no terminal: rclone must never ask for the config password
	ci.LogLevel = fs.LogLevelNotice
	if _, err := os.Stat(filepath.Join(data, "verbose")); err == nil {
		ci.LogLevel = fs.LogLevelInfo
	}
	fslog.Handler.SetLevel(fs.LogLevelToSlog(ci.LogLevel))
	// A panic or a fatal error (out of memory among them) goes to stderr: the log keeps a copy.
	if f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		_ = debug.SetCrashOutput(f, debug.CrashOptions{})
		f.Close()
	}
	fs.Logf(nil, "tendrived %s, rclone %s, arguments %q", version, fs.VersionTag, args)
	memMB := readMemMB()
	debug.SetMemoryLimit(goMemLimit(memMB))

	// rclone as cmd.Main sets it up, without its rc server.
	atexit.IgnoreSignals() // the stop below runs rclone's exit handlers, after engine.json is gone
	if err := config.SetConfigPath(filepath.Join(data, "rclone.conf")); err != nil {
		fs.Fatalf(nil, "config: %v", err)
	}
	configfile.Install()
	if err := config.SetCacheDir(filepath.Join(data, "cache")); err != nil {
		fs.Fatalf(nil, "cache: %v", err)
	}
	ctx := context.Background()
	accounting.Start(ctx)
	// Three downloads with 8 MiB buffers do not fit under 30 MiB (PLAN.md, section 3).
	ci.BufferSize = 0
	// One buffer per open file: 10 to 14 files at once took 84 MB with 8 MiB on the Q10 (128 MiB cap).
	if memMB == 0 || memMB >= 100 {
		ci.BufferSize = 4 << 20
	}
	fs.Logf(nil, "buffer size %v", ci.BufferSize)
	// rclone's cache of remotes looks for unused ones every minute while it holds any, and a VFS
	// pins its remote there for good: an idle engine would wake every minute for it.
	ci.FsCacheExpireInterval = fs.Duration(time.Hour)

	secret, err := readSecret(filepath.Join(data, "webdav.secret"))
	if err != nil {
		fs.Fatalf(nil, "secret: %v", err)
	}
	// The key before anything reads the config. A passphrase vault starts locked: no accounts, no
	// servers, until vault.unlock.
	sharedDir, netDir, navDir := "/accounts/1000/shared", "/pps/services/networking/all", "/pps/services/navigator"
	if os.Getenv("TENDRIVE_TEST_ENGINE") == "1" {
		sharedDir, netDir, navDir = filepath.Join(data, "shared"), filepath.Join(data, "net"), filepath.Join(data, "nav")
	}
	e := &engine{data: data, secret: secret, memMB: memMB, accounts: map[string]*account{}, vault: openVault(data),
		iconRoot: iconsRoot(data), recordsDir: ppsRemote, sharedDir: sharedDir, netDir: netDir, navDir: navDir, kick: make(chan struct{}, 1)}
	removeStaleLocks(data)
	oauthutil.OpenURL = e.openURL
	usePKCE()
	if e.locked() {
		fs.Logf(nil, "vault: locked (passphrase), no accounts loaded")
	} else {
		e.vault.migrate()
		e.load()
	}
	e.srv, err = NewServer(data, e.hello)
	if err != nil {
		fs.Fatalf(nil, "control server: %v", err)
	}
	idleWait := 30 * time.Second
	if os.Getenv("TENDRIVE_TEST_ENGINE") == "1" {
		idleWait = 2 * time.Second
	}
	// With Tendrive off the engine serves nothing: it leaves once no UI is connected. A one-shot timer,
	// armed by the last disconnect, by master.apply and at the start: an idle engine never polls.
	check := func() {
		e.mu.Lock()
		busy := e.uploading || e.syncing // runUploads and runner arm the check again when done
		e.mu.Unlock()
		if !busy && !masterOn(filepath.Join(data, "settings.ini")) && e.srv.Clients() == 0 {
			select {
			case stop <- syscall.SIGTERM:
			default:
			}
		}
	}
	e.idle = func() { time.AfterFunc(idleWait, check) }
	e.srv.OnIdle = e.idle
	e.handlers()
	go func() {
		if err := e.srv.Serve(); err != nil {
			fs.Errorf(nil, "control server: %v", err)
		}
	}()
	e.startAll()
	go e.runner()
	e.syncAll()
	go e.syncTimer()
	go e.watchPins()
	go e.liveLoop()
	// A start nobody connects to (the boot timer's) ends by itself when Tendrive is off.
	e.idle()
	e.watchRecords()      // a record that appears gets its icon (icons.go)
	go e.applyIcons()     // the records of a running File Manager
	go e.restoreSources() // after a reboot PPS is empty; the app is not running (sources.go)
	go func() {
		prev, first := "", true
		for key := range netCh {
			if key != "" {
				e.retry()
			}
			if key == "invoke" { // the boot timer, not the network
				continue
			}
			// The network back or changed (mobile data to Wi-Fi among them): the pins sync. The first
			// report is the state at the start, which synced.
			if !first && key != prev && key != "" {
				e.syncAll()
			}
			prev, first = key, false
		}
	}()

	sig := <-stop
	fs.Logf(nil, "stopping (%v)", sig)
	e.mu.Lock()
	names := make([]string, 0, len(e.accounts))
	for n := range e.accounts {
		names = append(names, n)
	}
	e.mu.Unlock()
	for _, n := range names { // no server from here on: the File Manager shows the sources as offline
		e.setOnline(n, false)
	}
	if err := e.srv.Close(); err != nil {
		fs.Errorf(nil, "engine.json: %v", err)
	}
	e.mu.Lock()
	if e.cfgCancel != nil {
		e.cfgCancel()
	}
	if e.syncCancel != nil {
		e.syncCancel()
	}
	e.mu.Unlock()
	done := make(chan struct{})
	go func() {
		_, _ = rc.Calls.Get("serve/stopall").Fn(ctx, rc.Params{})
		atexit.Run()
		close(done)
	}()
	select { // NAVIGATOR_EXIT gives 3 s
	case <-done:
	case <-time.After(2 * time.Second):
		fs.Logf(nil, "servers still stopping: exiting anyway")
	}
	fs.Logf(nil, "stopped")
}

// startAll starts the server of every enabled account.
func (e *engine) startAll() {
	e.mu.Lock()
	names := make([]string, 0, len(e.accounts))
	for n := range e.accounts {
		names = append(names, n)
	}
	e.mu.Unlock()
	for _, n := range names {
		e.start(n)
	}
}

// readSecret reads the WebDAV password, or makes one at the first start.
func readSecret(file string) (string, error) {
	b, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	s := strings.TrimSpace(string(b))
	if _, herr := hex.DecodeString(s); err == nil && herr == nil && len(s) == 32 {
		return s, nil
	}
	tok := make([]byte, 16)
	if _, err := rand.Read(tok); err != nil {
		return "", err
	}
	s = hex.EncodeToString(tok)
	return s, writeFileAtomic(file, []byte(s))
}

// load reads the accounts from rclone.conf. A section with an account's name and no tendrive_port
// is a remote.create that never finished (the engine stopped meanwhile): it is removed, with the
// hidden combine remotes left without their account.
func (e *engine) load() {
	loadSettings()
	sections := config.FileSections()
	changed := false
	for _, s := range sections {
		if !nameRe.MatchString(s) {
			continue
		}
		v, _ := config.FileGetValue(s, "tendrive_port")
		port, err := strconv.Atoi(v)
		if err != nil {
			fs.Logf(nil, "removing %q: its creation never finished", s)
			config.LoadedData().DeleteSection(s)
			changed = true
			continue
		}
		typ, _ := config.FileGetValue(s, "type")
		off, _ := config.FileGetValue(s, "tendrive_off")
		ov, _ := config.FileGetValue(s, "tendrive_order")
		order, err := strconv.Atoi(ov)
		if err != nil || order < 0 {
			order = unordered // after every ordered account; ties by name
		}
		pins := e.loadPins(s)
		e.mu.Lock() // unlock runs beside status
		ic, _ := config.FileGetValue(s, "tendrive_icon")
		folder, _ := config.FileGetValue(s, "tendrive_folder")
		e.accounts[s] = &account{Remote: Remote{Name: s, Type: typ, Enabled: off != "true", Port: port}, order: order, icon: iconChoice(ic), folder: folder,
			pins: pins}
		e.mu.Unlock()
		if typ == "drive" && !config.LoadedData().HasSection(s+".all") {
			addCombine(s)
			changed = true
		}
		// SFTP accounts made before host keys were pinned (0.1.0.6) pin at their next connection.
		if typ == "sftp" && !hasValue(s, "host_keys") && !hasValue(s, "known_hosts_file") && !hasValue(s, "pin_host_key") {
			config.FileSetValue(s, "pin_host_key", "true")
			changed = true
		}
	}
	for _, s := range sections {
		if base, ok := strings.CutSuffix(s, ".all"); ok && nameRe.MatchString(base) && e.accounts[base] == nil {
			config.LoadedData().DeleteSection(s)
			changed = true
		}
	}
	if changed {
		config.SaveConfig()
	}
	e.mu.Lock()
	fs.Logf(nil, "%d accounts", len(e.accounts))
	e.mu.Unlock()
}

// addCombine makes the hidden remote that serves a Drive account as "My Drive" and "Shared with me".
func addCombine(name string) {
	config.FileSetValue(name+".all", "type", "combine")
	config.FileSetValue(name+".all", "upstreams",
		fmt.Sprintf(`"My Drive=%s:" "Shared with me=%s,shared_with_me:"`, name, name))
}

func hostKeys(section string) string {
	v, _ := config.FileGetValue(section, "host_keys")
	return v
}

func hasValue(section, key string) bool {
	v, _ := config.FileGetValue(section, key)
	return v != ""
}

// unpin ends trust on first use once rclone has saved an SFTP server's key (host_keys): while
// pin_host_key is on, rclone also accepts a key of an algorithm not pinned yet, so a server that
// changes algorithm would pass unchecked. It drops the cached remote, so the next one only checks.
func unpin(name string) bool {
	if v, _ := config.FileGetValue(name, "pin_host_key"); v != "true" || !hasValue(name, "host_keys") {
		return false
	}
	config.FileDeleteKey(name, "pin_host_key")
	config.SaveConfig()
	cache.ClearConfig(name)
	fs.Logf(nil, "account %q: server key pinned", name)
	return true
}

// served is the rclone remote an account's WebDAV server serves, listings and uploads work in: the
// account's folder (ftp, sftp and smb) or its root.
func served(a *account) string {
	if a.Type == "drive" {
		return a.Name + ".all:"
	}
	return a.Name + ":" + a.folder
}

// vfsName is the name of the account's folders in rclone's VFS cache (<data>/cache/vfs/<name>/<root>
// and vfsMeta): the remote's name, whatever folder it serves, because rclone puts the root below it.
func vfsName(a *account) string {
	if a.Type == "drive" {
		return a.Name + ".all"
	}
	return a.Name
}

// cleanFolder checks the folder of an ftp, sftp or smb account: spaces trimmed, a trailing / dropped
// (but not a lone one); a line break or a .. element is refused. "" is no folder.
func cleanFolder(v string) (string, error) {
	v = strings.TrimSpace(v)
	if strings.ContainsAny(v, "\r\n") {
		return "", badRequest("folder cannot hold a line break")
	}
	for len(v) > 1 && strings.HasSuffix(v, "/") {
		v = v[:len(v)-1]
	}
	for _, el := range strings.Split(v, "/") {
		if el == ".." {
			return "", badRequest("folder cannot hold ..")
		}
	}
	return v, nil
}

// folderType says which account types can serve a folder.
// An smb root lists the shares, so its folder is share[/path].
func folderType(typ string) bool { return typ == "ftp" || typ == "sftp" || typ == "smb" }

func (e *engine) handlers() {
	s := e.srv
	g := e.gate // every account command says "locked" while the vault is
	s.Handle("status", e.status)
	s.HandleAsync("remote.create", g(e.create))
	s.HandleAsync("remote.answer", g(e.answer))
	s.HandleAsync("remote.signin", g(e.signinAgain))
	s.Handle("signin.cancel", e.cancelSignin)
	s.HandleAsync("remote.set", g(e.set)) // these two wait for a server to stop: up to 10 s in a transfer
	s.HandleAsync("remote.delete", g(e.remove))
	s.Handle("remote.get", g(e.get))
	s.HandleAsync("remote.about", g(e.about))   // asks the service: up to 30 s
	s.HandleAsync("remote.update", g(e.update)) // stops the account's server first
	s.HandleAsync("remote.order", g(e.reorder)) // takes opMu, which may wait on a stopping server
	s.HandleAsync("list", g(e.list))
	s.HandleAsync("upload", g(e.upload))
	s.HandleAsync("pin.add", g(e.pinAdd))       // takes opMu
	s.HandleAsync("pin.remove", g(e.pinRemove)) // waits for that pin's run to stop
	s.Handle("pin.sync", g(e.pinSync))
	s.HandleAsync("pin.conflicts", g(e.pinConflicts)) // walks the folder
	s.HandleAsync("pin.resolve", g(e.pinResolve))     // waits for that pin's run to stop
	s.Handle("upload.cancel", e.cancelUpload)
	s.HandleAsync("master.apply", e.masterApply) // stops the servers: up to 10 s each in a transfer
	s.Handle("clients.get", g(e.clientsGet))
	s.Handle("clients.set", g(e.clientsSet))
	s.Handle("settings.get", g(e.settingsGet))
	s.Handle("settings.set", g(e.settingsSet))
	s.Handle("vault.get", e.vaultGet)
	s.HandleAsync("vault.unlock", e.vaultUnlock) // a wrong passphrase waits a second
	s.HandleAsync("vault.set", g(e.vaultSet))
}

func badRequest(msg string) error { return &Error{"bad_request", msg} }
func notFound(name string) error  { return &Error{"not_found", "no account " + strconv.Quote(name)} }

func (e *engine) hello() any {
	return map[string]any{"version": version, "rclone": fs.VersionTag, "memMB": e.memMB, "locked": e.locked()}
}

func (e *engine) status(json.RawMessage) (any, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	ups := make([]Upload, 0, len(e.queue)+len(e.finished))
	for _, u := range append(e.queue[:len(e.queue):len(e.queue)], e.finished...) {
		ups = append(ups, *u)
	}
	return map[string]any{"version": version, "rclone": fs.VersionTag, "memMB": e.memMB, "secret": e.secret,
		"remotes": e.remotesLocked(), "uploads": ups, "signin": e.signin, "locked": e.locked()}, nil
}

// unordered is the order of an account whose rclone.conf has no tendrive_order.
const unordered = 1 << 30

// remotesLocked is the account list in the user's order, then by name; call it with mu held.
func (e *engine) remotesLocked() []Remote {
	as := make([]*account, 0, len(e.accounts))
	for _, a := range e.accounts {
		as = append(as, a)
	}
	sort.Slice(as, func(i, j int) bool {
		if as[i].order != as[j].order {
			return as[i].order < as[j].order
		}
		return as[i].Name < as[j].Name
	})
	list := make([]Remote, len(as))
	for i, a := range as {
		list[i] = a.Remote
		list[i].Pins = clonePins(a.pins)
	}
	return list
}

// reorder sets the order of the accounts: names lists every one of them once.
func (e *engine) reorder(req json.RawMessage) (any, error) {
	var r struct {
		Names []string `json:"names"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("remote.order needs names")
	}
	e.opMu.Lock()
	defer e.opMu.Unlock()
	e.mu.Lock()
	seen := map[string]bool{}
	for _, n := range r.Names {
		seen[n] = true
	}
	ok := len(seen) == len(r.Names) && len(seen) == len(e.accounts)
	for n := range seen {
		ok = ok && e.accounts[n] != nil
	}
	e.mu.Unlock()
	if !ok {
		return nil, badRequest("names must list every account once")
	}
	for i, n := range r.Names {
		config.FileSetValue(n, "tendrive_order", strconv.Itoa(i))
	}
	config.SaveConfig()
	e.mu.Lock()
	for i, n := range r.Names {
		e.accounts[n].order = i
	}
	list := e.remotesLocked()
	e.mu.Unlock()
	e.srv.Emit("remotes", map[string]any{"remotes": list})
	return map[string]any{"remotes": list}, nil
}

func (e *engine) emitRemotes() {
	e.mu.Lock()
	list := e.remotesLocked()
	e.mu.Unlock()
	e.srv.Emit("remotes", map[string]any{"remotes": list})
}

// account gives a copy of the account's state, its pins in Remote too, and false when there is none.
func (e *engine) account(name string) (account, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	a := e.accounts[name]
	if a == nil {
		return account{}, false
	}
	c := *a
	c.pins = clonePins(a.pins)
	c.Pins = c.pins
	return c, true
}

// start brings an enabled account's WebDAV server up, beside the caller: making the remote may
// wait on the network (Drive looks up its root folder), and nothing else waits for it.
func (e *engine) start(name string) {
	if !masterOn(filepath.Join(e.data, "settings.ini")) { // Tendrive is off: nothing is served
		return
	}
	e.mu.Lock()
	a := e.accounts[name]
	if a == nil || !a.Enabled || a.Serving || a.starting {
		e.mu.Unlock()
		return
	}
	a.starting = true
	gen, remote, port, was := a.gen, served(a), a.Port, a.Name
	e.mu.Unlock()
	go e.run(a, gen, remote, port, was)
}

// run starts the server; was is the account's name when it began (remote.update renames a stopped
// account, and a start that ends after that is stale).
func (e *engine) run(a *account, gen int, remote string, port int, was string) {
	ctx := context.Background() // not a cancelled one: the remote keeps it for its token refreshes
	f, err := cache.Get(ctx, remote)
	if err == nil && unpin(was) {
		f, err = cache.Get(ctx, remote) // again, now only checking the pinned key
	}
	// With a change feed, live.go forgets what changed while the File Manager is open, so rclone's 5 minutes
	// do; with none, a folder is listed again after a minute. Only a listing asks: no cost while idle.
	dirCache := "5m"
	if err == nil && f.Features().ChangeNotify == nil {
		dirCache = "1m"
	}
	e.serveMu.Lock()
	defer e.serveMu.Unlock()
	e.mu.Lock()
	name := a.Name
	stale := e.accounts[name] != a || a.gen != gen
	e.mu.Unlock()
	if stale { // stopped, or deleted (and maybe made again) meanwhile
		return
	}
	id := ""
	if err == nil {
		var out rc.Params
		// serve/start finds the remote in rclone's cache, so it does not wait under its own lock.
		out, err = rc.Calls.Get("serve/start").Fn(ctx, rc.Params{
			"type": "webdav", "fs": remote,
			"addr": "127.0.0.1:" + strconv.Itoa(port), "user": "u", "pass": e.secret,
			"vfs_cache_mode": "writes", "vfs_cache_max_age": "1h", "vfs_cache_poll_interval": "10m",
			// No polling for changes: an always-on engine must not wake the radio every minute per
			// account. A change made elsewhere shows when the directory cache expires, or at once
			// while the File Manager is open (live.go).
			"poll_interval": "0", "dir_cache_time": dirCache,
		})
		if err == nil {
			id, _ = out["id"].(string)
		}
	}
	e.mu.Lock()
	a.starting, a.serveID, a.Serving, a.Error = false, id, err == nil, ""
	if err != nil {
		a.Error = err.Error()
	}
	e.mu.Unlock()
	if err != nil {
		fs.Errorf(nil, "account %q not served: %v", name, err)
	}
	e.applyOnline(name)
	e.emitRemotes()
}

// stop takes an account's WebDAV server down and waits for it.
func (e *engine) stop(name string) {
	e.serveMu.Lock()
	defer e.serveMu.Unlock()
	e.mu.Lock()
	a := e.accounts[name]
	if a == nil {
		e.mu.Unlock()
		return
	}
	a.gen++
	id := a.serveID
	a.starting, a.serveID, a.Serving, a.Error = false, "", false, ""
	e.mu.Unlock()
	e.applyOnline(name) // before the server goes: the File Manager stops asking it
	if id != "" {
		if _, err := rc.Calls.Get("serve/stop").Fn(context.Background(), rc.Params{"id": id}); err != nil {
			fs.Errorf(nil, "account %q: stop: %v", name, err)
		}
	}
}

// masterApply follows the app's "Enabled" switch, which it has just written to settings.ini: on, the
// enabled accounts are served; off, none is, and the engine leaves when no UI is connected.
func (e *engine) masterApply(json.RawMessage) (any, error) {
	if masterOn(filepath.Join(e.data, "settings.ini")) {
		e.startAll()
		e.syncAll()
		return nil, nil
	}
	e.mu.Lock()
	names := make([]string, 0, len(e.accounts))
	for n := range e.accounts {
		names = append(names, n)
	}
	e.mu.Unlock()
	for _, n := range names {
		e.stop(n)
	}
	e.emitRemotes()
	if e.idle != nil {
		e.idle()
	}
	return nil, nil
}

// retry starts the enabled accounts that are not serving: the network is back.
func (e *engine) retry() {
	e.mu.Lock()
	var names []string
	for n, a := range e.accounts {
		if a.Enabled && !a.Serving && !a.starting {
			names = append(names, n)
		}
	}
	e.mu.Unlock()
	for _, n := range names {
		fs.Infof(nil, "network up: starting %q again", n)
		e.start(n)
	}
}

func (e *engine) set(req json.RawMessage) (any, error) {
	var r struct {
		Name    string `json:"name"`
		Enabled *bool  `json:"enabled"`
	}
	if json.Unmarshal(req, &r) != nil || r.Enabled == nil {
		return nil, badRequest("remote.set needs name and enabled")
	}
	e.opMu.Lock()
	defer e.opMu.Unlock()
	if _, ok := e.account(r.Name); !ok {
		return nil, notFound(r.Name)
	}
	if *r.Enabled {
		config.FileDeleteKey(r.Name, "tendrive_off")
	} else {
		config.FileSetValue(r.Name, "tendrive_off", "true")
	}
	config.SaveConfig()
	e.mu.Lock()
	e.accounts[r.Name].Enabled = *r.Enabled
	e.mu.Unlock()
	if *r.Enabled {
		e.start(r.Name) // also a retry when it is on and not serving
		e.applyIcon(r.Name)
		e.syncAll() // its pins waited while it was off
	} else {
		e.stop(r.Name)
	}
	fs.Logf(nil, "account %q enabled: %v", r.Name, *r.Enabled)
	e.emitRemotes()
	a, _ := e.account(r.Name)
	return a.Remote, nil
}

func (e *engine) remove(req json.RawMessage) (any, error) {
	var r struct {
		Name        string `json:"name"`
		DeleteLocal bool   `json:"deleteLocal"` // its offline folders too: they may hold edits not synced yet
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("remote.delete needs name")
	}
	e.opMu.Lock()
	defer e.opMu.Unlock()
	a, ok := e.account(r.Name)
	if !ok {
		return nil, notFound(r.Name)
	}
	e.haltSync(r.Name, "")
	defer e.resumeSync()
	e.stop(r.Name)
	e.mu.Lock()
	delete(e.accounts, r.Name)
	e.mu.Unlock()
	config.LoadedData().DeleteSection(r.Name)
	config.LoadedData().DeleteSection(r.Name + ".all")
	config.SaveConfig()
	cache.ClearConfig(r.Name)
	cache.ClearConfig(r.Name + ".all")
	// The VFS cache of the remote it served: uploads still waiting there are lost with the account.
	for _, d := range []string{"vfs", "vfsMeta"} {
		if err := os.RemoveAll(filepath.Join(e.data, "cache", d, vfsName(&a))); err != nil {
			fs.Errorf(nil, "account %q: %v", r.Name, err)
		}
	}
	if err := os.RemoveAll(e.bisyncDir(r.Name)); err != nil {
		fs.Errorf(nil, "account %q: %v", r.Name, err)
	}
	if r.DeleteLocal {
		e.removeLocal(r.Name, e.offlineRoot(r.Name))
	}
	fs.Logf(nil, "account %q deleted (offline folders deleted: %v)", r.Name, r.DeleteLocal)
	e.emitRemotes()
	return nil, nil
}

// reservedKey says an account's key is the engine's or rclone's own: remote.get does not show it
// and remote.update does not take it.
func reservedKey(k string) bool {
	switch k {
	case "type", "token", "key_pem", "host_keys", "pin_host_key":
		return true
	}
	return strings.HasPrefix(k, "tendrive_") || strings.HasPrefix(k, "config_")
}

// backendOptions are the options of an account type, by name.
func backendOptions(typ string) map[string]fs.Option {
	opts := map[string]fs.Option{}
	if info, err := fs.Find(typ); err == nil {
		for _, o := range info.Options {
			opts[o.Name] = o
		}
	}
	return opts
}

// get gives an account's login details for the edit form, without its secrets: the passwords and
// the key are only said to be saved (the key under the UI's field name, key_file).
func (e *engine) get(req json.RawMessage) (any, error) {
	var r struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("remote.get needs name")
	}
	a, ok := e.account(r.Name)
	if !ok {
		return nil, notFound(r.Name)
	}
	opts := backendOptions(a.Type)
	own := hasOwnKey(r.Name)
	params, saved := map[string]string{}, []string{}
	for _, k := range config.LoadedData().GetKeyList(r.Name) {
		v, _ := config.FileGetValue(r.Name, k)
		switch {
		case k == "key_pem":
			if v != "" {
				saved = append(saved, "key_file")
			}
		case k == "tendrive_folder":
			params["folder"] = v
		case reservedKey(k):
		case isOAuth(a.Type) && (k == "client_id" || k == "client_secret") && !own:
			// the default's key is Settings', not the account's
		case isOAuth(a.Type) && k == "client_id":
			params[k] = v
		case isOAuth(a.Type) && k == "client_secret":
			if v != "" { // never given back
				saved = append(saved, k)
			}
		case opts[k].IsPassword:
			if v != "" {
				saved = append(saved, k)
			}
		default:
			params[k] = v
		}
	}
	res := map[string]any{"name": r.Name, "params": params, "saved": saved, "icon": iconChoice(a.icon)}
	if isOAuth(a.Type) {
		res["ownKey"] = own
	}
	if a.Type == "sftp" {
		if k := hostKeyFingerprints(hostKeys(r.Name)); k != "" {
			res["hostKey"] = k
		}
	}
	return res, nil
}

// hostKeyFingerprints turns rclone's host_keys ("<algo> <base64>", comma separated) into
// "<algo> SHA256:...", joined with ", ": what ssh-keygen -l shows. An entry that does not parse is skipped.
func hostKeyFingerprints(keys string) string {
	var out []string
	for _, entry := range strings.Split(keys, ",") {
		f := strings.Fields(entry)
		if len(f) != 2 {
			continue
		}
		blob, err := base64.StdEncoding.DecodeString(f[1])
		if err != nil {
			continue
		}
		pk, err := ssh.ParsePublicKey(blob)
		if err != nil {
			continue
		}
		out = append(out, f[0]+" "+ssh.FingerprintSHA256(pk))
	}
	return strings.Join(out, ", ")
}

// about asks the account's service for its quota: {"supported":true,"total":n,"used":n,"free":n,"trashed":n}
// (a number the service does not give is left out), or {"supported":false}. It asks the account's own
// remote, not the Drive combine (which would add "My Drive" and "Shared with me" up).
func (e *engine) about(req json.RawMessage) (any, error) {
	var r struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(req, &r) != nil || r.Name == "" {
		return nil, badRequest("remote.about needs name")
	}
	a, ok := e.account(r.Name)
	if !ok {
		return nil, notFound(r.Name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// The account's folder: an smb root is the list of shares, which has no size; df on sftp gives the folder's disk.
	f, err := cache.Get(ctx, a.Name+":"+a.folder)
	if err != nil {
		return nil, err
	}
	about := f.Features().About
	if about == nil {
		return map[string]any{"supported": false}, nil
	}
	u, err := about(ctx)
	if errors.Is(err, fs.ErrorNotImplemented) {
		return map[string]any{"supported": false}, nil
	} else if err != nil {
		return nil, err
	}
	res := map[string]any{"supported": true}
	for k, v := range map[string]*int64{"total": u.Total, "used": u.Used, "free": u.Free, "trashed": u.Trashed} {
		if v != nil {
			res[k] = *v
		}
	}
	return res, nil
}

// update renames an account and changes its login details (docs/protocol.md, "What remote.update
// takes"). Everything is checked before anything changes.
func (e *engine) update(req json.RawMessage) (any, error) {
	var r struct {
		Name    string            `json:"name"`
		NewName string            `json:"newName"`
		Params  map[string]string `json:"params"`
		Icon    *string           `json:"icon"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("remote.update needs name, newName and params (strings)")
	}
	if r.Icon != nil && !validIcon(*r.Icon) {
		return nil, badRequest("icon is service, tendrive or system")
	}
	old, ok := e.account(r.Name)
	if !ok {
		return nil, notFound(r.Name)
	}
	name, newName := r.Name, r.NewName
	if newName == "" {
		newName = name
	}
	if newName != name {
		if !nameRe.MatchString(newName) {
			return nil, &Error{"bad_name", "a name is 1 to 32 letters, digits, _ and -, starting with a letter or digit"}
		}
		if reservedName(newName) {
			return nil, errReserved
		}
		if _, taken := e.account(newName); taken {
			return nil, &Error{"exists", "there is already an account " + strconv.Quote(newName)}
		}
	}
	opts := backendOptions(old.Type)
	pem, folder := "", ""
	_, folderGiven := r.Params["folder"]
	for k, v := range r.Params {
		switch {
		case k == "key_file" && old.Type == "sftp":
			if v != "" {
				var err error
				if pem, err = keyPEM(v); err != nil {
					return nil, err
				}
			}
		case k == "folder":
			if !folderType(old.Type) {
				return nil, badRequest("folder is for ftp, sftp and smb accounts")
			}
			var err error
			if folder, err = cleanFolder(v); err != nil {
				return nil, err
			}
		case reservedKey(k):
			return nil, badRequest("params cannot set " + k)
		default:
			if _, ok := opts[k]; !ok {
				return nil, badRequest("unknown option " + strconv.Quote(k))
			}
		}
	}

	e.opMu.Lock()
	defer e.opMu.Unlock()
	if !e.cfgMu.TryLock() {
		return nil, &Error{"busy", "another account is being set up"}
	}
	defer e.cfgMu.Unlock()
	e.mu.Lock()
	uploading := false
	for _, u := range e.queue {
		uploading = uploading || u.Name == name
	}
	e.mu.Unlock()
	if uploading {
		return nil, &Error{"busy", "uploads are running for this account"}
	}
	if old, ok = e.account(name); !ok { // removed while this waited for opMu
		return nil, notFound(name)
	}
	// A create the UI left at a question holds a section; it goes, as at the next create.
	if newName != name && e.pending == newName {
		config.DeleteRemote(newName)
		cache.ClearConfig(newName)
		e.pending = ""
	}
	if newName != name && config.LoadedData().HasSection(newName) {
		return nil, &Error{"exists", "there is already an account " + strconv.Quote(newName)}
	}

	// A rename moves the offline folders and a new folder drops the pins: no run meanwhile.
	if newName != name || folderGiven && folder != old.folder {
		e.haltSync(name, "")
		defer e.resumeSync()
	}
	e.stop(name)
	// A new server is pinned again at its next connection.
	repin := false
	for _, k := range []string{"host", "port"} {
		if v, given := r.Params[k]; given && old.Type == "sftp" {
			if was, _ := config.FileGetValue(name, k); was != v {
				repin = true
			}
		}
	}
	if isOAuth(old.Type) {
		updateOwnKey(name, r.Params)
		delete(r.Params, "client_id")
		delete(r.Params, "client_secret")
	}
	if folderGiven {
		if folder != old.folder { // the cache of the old folder is of no use to the new one, nor are its pins
			for _, d := range []string{"vfs", "vfsMeta"} {
				if err := os.RemoveAll(filepath.Join(e.data, "cache", d, vfsName(&old))); err != nil {
					fs.Errorf(nil, "account %q: %v", name, err)
				}
			}
			e.dropPins(name)
		}
		if folder == "" {
			config.FileDeleteKey(name, "tendrive_folder")
		} else {
			config.FileSetValue(name, "tendrive_folder", folder)
		}
		e.mu.Lock()
		e.accounts[name].folder = folder
		e.mu.Unlock()
	}
	for k, v := range r.Params {
		switch {
		case k == "folder":
		case k == "key_file":
			if pem != "" {
				config.FileSetValue(name, "key_pem", pem)
			} else if v == "" {
				config.FileDeleteKey(name, "key_pem")
			}
		case v == "":
			config.FileDeleteKey(name, k)
		case opts[k].IsPassword:
			config.FileSetValue(name, k, obscure.MustObscure(v))
		default:
			config.FileSetValue(name, k, v)
		}
	}
	if r.Icon != nil {
		if *r.Icon == iconService {
			config.FileDeleteKey(name, "tendrive_icon")
		} else {
			config.FileSetValue(name, "tendrive_icon", *r.Icon)
		}
		e.mu.Lock()
		e.accounts[name].icon = *r.Icon
		e.mu.Unlock()
	}
	if repin {
		config.FileDeleteKey(name, "host_keys")
		config.FileSetValue(name, "pin_host_key", "true")
	}
	if newName != name {
		for _, k := range config.LoadedData().GetKeyList(name) {
			v, _ := config.FileGetValue(name, k)
			config.FileSetValue(newName, k, v)
		}
		config.LoadedData().DeleteSection(name)
		if old.Type == "drive" {
			config.LoadedData().DeleteSection(name + ".all")
			addCombine(newName)
		}
		moved := old
		moved.Name = newName
		from, to := vfsName(&old), vfsName(&moved)
		for _, d := range []string{"vfs", "vfsMeta"} {
			if err := os.Rename(filepath.Join(e.data, "cache", d, from), filepath.Join(e.data, "cache", d, to)); err != nil && !os.IsNotExist(err) {
				fs.Errorf(nil, "account %q: %v", name, err)
			}
		}
		e.mu.Lock()
		a := e.accounts[name]
		delete(e.accounts, name)
		a.Name = newName
		e.accounts[newName] = a
		e.mu.Unlock()
		e.renamePins(name, newName)
	}
	config.SaveConfig()
	cache.ClearConfig(name)
	cache.ClearConfig(name + ".all")
	if a, _ := e.account(newName); a.Enabled {
		e.start(newName)
		e.applyIcon(newName) // a rename has no record yet: the records watcher finds the new one
	}
	e.emitRemotes()
	if newName != name {
		fs.Logf(nil, "account %q renamed to %q", name, newName)
	}
	fs.Logf(nil, "account %q updated", newName)
	a, _ := e.account(newName)
	return a.Remote, nil
}

// Step is the answer to remote.create, remote.answer and remote.signin.
type Step struct {
	Done     bool      `json:"done"`
	Remote   *Remote   `json:"remote,omitempty"`
	Question *question `json:"question,omitempty"`
}

type question struct {
	State     string   `json:"state"`
	Name      string   `json:"name"`
	Help      string   `json:"help"`
	Type      string   `json:"type"`
	Default   string   `json:"default"`
	Required  bool     `json:"required"`
	Password  bool     `json:"password"`
	Exclusive bool     `json:"exclusive"`
	Choices   []choice `json:"choices"`
}

type choice struct {
	Value string `json:"value"`
	Help  string `json:"help"`
}

// presets are what the phone needs, before the UI's own params: the OAuth client of the chain
// (clients.go; an OAuth type has one, remote.create checks), and the settings of a few types.
func presets(typ string) rc.Params {
	p := rc.Params{}
	switch typ {
	case "drive":
		p["scope"], p["export_formats"] = "drive", "docx,xlsx,pptx"
	case "dropbox":
		p["chunk_size"] = "4Mi"
	case "sftp":
		p["pin_host_key"] = "true" // trust on first use; unpin ends it
	}
	if isOAuth(typ) {
		if id, secret, source := clientFor(typ); source == "user" {
			p["client_id"] = id
			if secret != "" {
				p["client_secret"] = secret
			}
		}
	}
	return p
}

// withAuto adds the answers to the questions whose answer is always the same here: the browser is
// on this phone, and signing in again replaces the token. rclone takes a key named as a question
// as its answer, and keeps no config_ key in the file.
func withAuto(kv rc.Params) rc.Params {
	kv["config_is_local"] = "true"
	kv["config_refresh_token"] = "true"
	kv["config_template"] = signinPage
	return kv
}

// signinPage is what the browser shows when the sign-in comes back to the engine (rclone's
// config_template; its default says "go back to rclone"). Patched rclone lets it reach the browser
// before the sign-in server stops (engine/patches/rclone/oauth-reply.patch).
// ponytail: English only; pass the phone's language with the command if users ask.
// rclone refuses a value with a line end, so the page is one line.
const signinPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">` +
	`<meta name="viewport" content="width=device-width, initial-scale=1">` +
	`<title>{{ if .OK }}Signed in{{ else }}Sign-in failed{{ end }}</title>` +
	`<style>body{font-family:sans-serif;margin:2em 1.2em;line-height:1.4}h1{font-size:1.5em}</style></head><body>` +
	`{{ if .OK }}<h1>Signed in</h1><p>You can close this page and go back to Tendrive.</p>` +
	`{{ else }}<h1>Sign-in failed</h1><p>{{ .Name }}{{ if .Description }}: {{ .Description }}{{ end }}</p>` +
	`<p>Go back to Tendrive and try again.</p>{{ end }}</body></html>`

func (e *engine) create(req json.RawMessage) (any, error) {
	var r struct {
		Name     string            `json:"name"`
		Type     string            `json:"type"`
		Params   map[string]string `json:"params"`
		Advanced bool              `json:"advanced"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("remote.create needs name, type and params (strings)")
	}
	if !nameRe.MatchString(r.Name) {
		return nil, &Error{"bad_name", "a name is 1 to 32 letters, digits, _ and -, starting with a letter or digit"}
	}
	if reservedName(r.Name) {
		return nil, errReserved
	}
	if !types[r.Type] {
		return nil, badRequest("unknown type " + strconv.Quote(r.Type))
	}
	folder, hasFolder := r.Params["folder"]
	if hasFolder {
		if !folderType(r.Type) {
			return nil, badRequest("folder is for ftp, sftp and smb accounts")
		}
		var err error
		if folder, err = cleanFolder(folder); err != nil {
			return nil, err
		}
	}
	// An OAuth account may bring its own key (client_id, and a client_secret that goes with it).
	if isOAuth(r.Type) {
		if v, ok := r.Params["client_id"]; ok {
			r.Params["client_id"] = cleanID(v)
		}
		if v, ok := r.Params["client_secret"]; ok {
			r.Params["client_secret"] = cleanKey(v)
		}
	}
	own := isOAuth(r.Type) && r.Params["client_id"] != ""
	if !own {
		if err := needKey(r.Type); err != nil {
			return nil, err
		}
	}
	kv := presets(r.Type)
	if folder != "" {
		kv["tendrive_folder"] = folder
	}
	if own {
		delete(kv, "client_secret") // the default's secret does not go with this id
		kv["tendrive_ownkey"] = "true"
	}
	for k, v := range r.Params {
		if k == "type" || strings.HasPrefix(k, "tendrive_") {
			return nil, badRequest("params cannot set " + k)
		}
		if k == "folder" {
			continue
		}
		if isOAuth(r.Type) && !own && (k == "client_id" || k == "client_secret") {
			continue // a secret with no id: the default key is used
		}
		kv[k] = v
	}
	if file, ok := kv["key_file"].(string); ok && r.Type == "sftp" && file != "" {
		pem, err := keyPEM(file)
		if err != nil {
			return nil, err
		}
		kv["key_pem"] = pem
		delete(kv, "key_file")
	}
	if !e.cfgMu.TryLock() {
		return nil, &Error{"busy", "another account is being set up"}
	}
	defer e.cfgMu.Unlock()
	e.mu.Lock()
	_, exists := e.accounts[r.Name]
	n := len(e.accounts)
	e.mu.Unlock()
	if exists {
		return nil, &Error{"exists", "there is already an account " + strconv.Quote(r.Name)}
	}
	if n >= maxAccounts {
		return nil, &Error{"no_port", "32 accounts already"}
	}
	// A create the UI left at a question (the user went back) goes when the next one starts.
	if p := e.pending; p != "" && p != r.Name {
		config.DeleteRemote(p)
		cache.ClearConfig(p)
	}
	e.pending = ""
	e.advanced = r.Advanced
	fs.Logf(nil, "account %q (%s): creating", r.Name, r.Type)
	return e.runStep(r.Name, true, r.Advanced, func(ctx context.Context) (*fs.ConfigOut, error) {
		return config.CreateRemote(ctx, r.Name, r.Type, withAuto(kv),
			config.UpdateRemoteOpt{Obscure: true, NonInteractive: true}) // passwords come plain
	})
}

func (e *engine) answer(req json.RawMessage) (any, error) {
	var r struct {
		Name   string `json:"name"`
		State  string `json:"state"`
		Result string `json:"result"`
	}
	if json.Unmarshal(req, &r) != nil || r.State == "" {
		return nil, badRequest("remote.answer needs name, state and result")
	}
	if !e.cfgMu.TryLock() {
		return nil, &Error{"busy", "another account is being set up"}
	}
	defer e.cfgMu.Unlock()
	if !nameRe.MatchString(r.Name) || !config.LoadedData().HasSection(r.Name) {
		return nil, notFound(r.Name)
	}
	_, isAccount := e.account(r.Name)
	return e.runStep(r.Name, !isAccount, !isAccount && e.advanced, func(ctx context.Context) (*fs.ConfigOut, error) {
		return cont(ctx, r.Name, r.State, r.Result)
	})
}

func cont(ctx context.Context, name, state, result string) (*fs.ConfigOut, error) {
	return config.UpdateRemote(ctx, name, withAuto(rc.Params{}),
		config.UpdateRemoteOpt{NonInteractive: true, Continue: true, State: state, Result: result})
}

func (e *engine) signinAgain(req json.RawMessage) (any, error) {
	var r struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("remote.signin needs name")
	}
	if !e.cfgMu.TryLock() {
		return nil, &Error{"busy", "another account is being set up"}
	}
	defer e.cfgMu.Unlock()
	if _, ok := e.account(r.Name); !ok {
		return nil, notFound(r.Name)
	}
	// A changed key applies here: the account takes the chain's client; with none it is left as it is.
	// An account with its own key keeps it.
	if a, _ := e.account(r.Name); isOAuth(a.Type) && !hasOwnKey(r.Name) {
		if err := needKey(a.Type); err != nil {
			return nil, err
		}
		applyClient(r.Name, a.Type)
		config.SaveConfig()
	}
	fs.Logf(nil, "account %q: signing in again", r.Name)
	return e.runStep(r.Name, false, false, func(ctx context.Context) (*fs.ConfigOut, error) {
		return config.UpdateRemote(ctx, r.Name, withAuto(rc.Params{}), config.UpdateRemoteOpt{NonInteractive: true})
	})
}

func (e *engine) cancelSignin(json.RawMessage) (any, error) {
	e.mu.Lock()
	c := e.cfgCancel
	e.mu.Unlock()
	if c != nil {
		c()
	}
	return nil, nil
}

// openURL is rclone's hook for opening the browser at a sign-in: the UI does it.
func (e *engine) openURL(url string) error {
	e.mu.Lock()
	s := &signinInfo{Name: e.cfgName, URL: url}
	e.signin = s
	e.mu.Unlock()
	e.srv.Emit("signin", s)
	return nil
}

// runStep runs one step of rclone's config state machine, with cfgMu held. creating says the
// remote is not an account yet: then it becomes one when rclone is done, and it is removed when
// the step fails or is cancelled. advanced turns off autoAnswer for the step.
func (e *engine) runStep(name string, creating, advanced bool, step func(context.Context) (*fs.ConfigOut, error)) (any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), signinTimeout)
	defer cancel()
	e.mu.Lock()
	e.cfgName, e.cfgCancel = name, cancel
	e.mu.Unlock()
	out, err := step(ctx)
	shown := ""
	// ponytail: 10 hops at most; no rclone config chains more than a few auto answers.
	for i := 0; i < 10 && err == nil && out != nil && out.State != ""; i++ {
		if out.Option == nil {
			if out.Error == "" {
				break
			}
			// rclone shows an error and goes on at State, where it asks again: show it with that question.
			shown = out.Error
			out, err = cont(ctx, name, out.State, out.Result)
			continue
		}
		typ, _ := config.FileGetValue(name, "type")
		def := ""
		if out.Option.Default != nil && !out.Option.IsPassword {
			def = fmt.Sprint(out.Option.Default)
		}
		ans, ok := autoAnswer(typ, out.Option.Name, def, out.Option.Examples, advanced)
		if !ok {
			break
		}
		fs.Logf(nil, "account %q: answered %s = %s", name, out.Option.Name, ans)
		shown = ""
		out, err = cont(ctx, name, out.State, ans)
	}
	if err == nil && out != nil && out.State != "" && out.Option == nil {
		err = errors.New(strings.TrimSpace(out.Error + " (rclone asked nothing)"))
	}
	e.mu.Lock()
	e.cfgName, e.cfgCancel, e.signin = "", nil, nil
	e.mu.Unlock()
	if err != nil {
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			err = &Error{"timeout", "no sign-in within 10 minutes"}
		case errors.Is(ctx.Err(), context.Canceled):
			err = &Error{"cancelled", "cancelled"}
		}
		if creating {
			config.DeleteRemote(name)
			cache.ClearConfig(name)
			e.pending = ""
		}
		fs.Logf(nil, "account %q: %v", name, err)
		return nil, err
	}
	if out != nil && out.State != "" {
		if creating {
			e.pending = name
		}
		return Step{Question: toQuestion(out, shown)}, nil
	}
	if creating {
		e.pending = ""
		return e.addAccount(name)
	}
	// A new token: the server starts again with it, on remotes made afresh.
	e.stop(name)
	cache.ClearConfig(name)
	cache.ClearConfig(name + ".all")
	e.start(name)
	a, ok := e.account(name)
	if !ok {
		return nil, notFound(name)
	}
	fs.Logf(nil, "account %q: set up again", name)
	return Step{Done: true, Remote: &a.Remote}, nil
}

// autoAnswer is the answer to a question of rclone's that is always the same here, so the UI is
// not asked (docs/protocol.md, "Step"). def is the question's own default. With advanced (the
// create asked for it) there are none.
func autoAnswer(typ, name, def string, choices fs.OptionExamples, advanced bool) (string, bool) {
	if advanced {
		return "", false
	}
	switch typ + " " + name {
	case "onedrive config_type": // OneDrive Personal or Business
		return "onedrive", true
	case "onedrive config_driveid":
		// rclone's default is only the first drive of its list (which also holds internal containers and
		// SharePoint libraries): the user's own is the one rclone names "OneDrive (personal)" or "(business)".
		for _, c := range choices {
			if strings.HasPrefix(c.Help, "OneDrive (") {
				return c.Value, true
			}
		}
		return def, def != ""
	case "onedrive config_drive_ok":
		return "true", true
	case "drive config_change_team_drive": // Tendrive serves My Drive and Shared with me
		return "false", true
	}
	return "", false
}

func toQuestion(out *fs.ConfigOut, shown string) *question {
	o := out.Option
	q := &question{State: out.State, Name: o.Name, Help: o.Help, Type: "string", Required: o.Required,
		Password: o.IsPassword, Exclusive: o.Exclusive, Choices: []choice{}}
	if shown != "" {
		q.Help = shown + "\n\n" + q.Help
	}
	if t := o.Type(); t == "bool" || t == "int" {
		q.Type = t
	}
	if o.Default != nil && !o.IsPassword {
		q.Default = fmt.Sprint(o.Default)
	}
	for _, x := range o.Examples {
		q.Choices = append(q.Choices, choice{x.Value, x.Help})
	}
	return q
}

// addAccount makes the remote rclone has just set up an account, on the lowest free port.
func (e *engine) addAccount(name string) (any, error) {
	e.opMu.Lock()
	defer e.opMu.Unlock()
	used := map[int]bool{}
	e.mu.Lock()
	for _, a := range e.accounts {
		used[a.Port] = true
	}
	e.mu.Unlock()
	port := firstPort
	for used[port] {
		port++
	}
	if port >= firstPort+maxAccounts {
		config.DeleteRemote(name)
		return nil, &Error{"no_port", "32 accounts already"}
	}
	typ, _ := config.FileGetValue(name, "type")
	config.FileSetValue(name, "tendrive_port", strconv.Itoa(port))
	e.mu.Lock()
	order := 0
	for _, a := range e.accounts {
		order = max(order, a.order+1)
	}
	e.mu.Unlock()
	config.FileSetValue(name, "tendrive_order", strconv.Itoa(order))
	if typ == "drive" {
		addCombine(name)
	}
	config.SaveConfig()
	folder, _ := config.FileGetValue(name, "tendrive_folder")
	a := &account{Remote: Remote{Name: name, Type: typ, Enabled: true, Port: port}, order: order, folder: folder}
	e.mu.Lock()
	e.accounts[name] = a
	r := a.Remote
	r.Pins = []Pin{}
	e.mu.Unlock()
	fs.Logf(nil, "account %q (%s): created, port %d", name, typ, port)
	e.emitRemotes()
	e.start(name)
	return Step{Done: true, Remote: &r}, nil
}

// keyPEM reads an SSH private key into rclone's key_pem form: one line, with \n for the line ends
// (rclone reads it back with strconv.Unquote).
func keyPEM(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", &Error{"io", err.Error()}
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxKey+1))
	if err != nil {
		return "", &Error{"io", err.Error()}
	}
	if len(b) > maxKey {
		return "", &Error{"io", file + ": over 64 KB, not a key"}
	}
	q := strconv.Quote(string(b))
	return q[1 : len(q)-1], nil
}

// cleanPath checks a path inside an account: "" is the root; no empty, "." or ".." element.
func cleanPath(p string) (string, bool) {
	p = strings.Trim(p, "/")
	if p == "" {
		return "", true
	}
	for _, el := range strings.Split(p, "/") {
		if el == "" || el == "." || el == ".." {
			return "", false
		}
	}
	return p, true
}

func (e *engine) list(req json.RawMessage) (any, error) {
	var r struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("list needs name and path")
	}
	dir, ok := cleanPath(r.Path)
	if !ok {
		return nil, badRequest("bad path")
	}
	a, ok := e.account(r.Name)
	if !ok {
		return nil, notFound(r.Name)
	}
	ctx := context.Background()
	f, err := cache.Get(ctx, served(&a))
	if err != nil {
		return nil, err
	}
	entries, err := f.List(ctx, dir)
	if errors.Is(err, fs.ErrorDirNotFound) {
		return nil, &Error{"not_found", "no folder " + strconv.Quote(dir)}
	} else if err != nil {
		return nil, err
	}
	dirs := []string{}
	for _, en := range entries {
		if d, ok := en.(fs.Directory); ok {
			dirs = append(dirs, path.Base(d.Remote()))
		}
	}
	sort.Strings(dirs)
	return map[string]any{"dirs": dirs}, nil
}
