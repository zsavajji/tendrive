package main

// Offline folders (PLAN.md, section 6): a folder of an account the user pins is kept as real files in
// <sharedDir>/Tendrive/<name>/ and synced both ways with rclone's bisync, one run at a time.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/rclone/rclone/cmd/bisync"
	"github.com/rclone/rclone/cmd/bisync/bilib"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/accounting"
	"github.com/rclone/rclone/fs/cache"
	"github.com/rclone/rclone/fs/rc"
	"github.com/rclone/rclone/fs/walk"
)

// Pin is a folder of an account kept offline (docs/protocol.md, "Offline folders").
type Pin struct {
	Path        string `json:"path"`              // below the account's served folder, e.g. "My Drive/Work"
	Local       string `json:"local"`             // the absolute local folder
	LastRun     string `json:"lastRun"`           // RFC 3339 of the last successful run, "" if none yet
	Error       string `json:"error"`             // the last run's error, "" after a success
	Conflicts   int    `json:"conflicts"`         // files in Local named <file>.conflict<n>, counted after each run
	NeedsResync bool   `json:"needsResync"`       // bisync cannot go on from its listings: only a resync runs it
	Running     bool   `json:"running"`           // never saved as true
	Session     string `json:"session,omitempty"` // bisync's name for the pair, the prefix of its files in the workdir
	Deletes     int    `json:"deletes"`           // files deleted on one side that the last run would not delete on the other (over the limit), 0 if none
	DeletesSide string `json:"deletesSide"`       // where they were deleted: "phone" or "cloud" ("" with no deletes)

	due    bool   // waiting for a run
	resync bool   // the user asked for a resync
	asked  bool   // the user asked for this run (pin.add, pin.sync): it runs on mobile data too
	force  bool   // the user confirmed the deletes over the limit (pin.sync force)
	synced uint64 // fingerprint of Local after the last run (watchPins)
	seen   uint64 // fingerprint of Local at watchPins' last look
}

// conflictRe is the copy bisync keeps of the version that lost a conflict: <file>.cloud<n> or
// <file>.phone<n>, named after the side it came from (path1 the cloud, path2 the phone).
var conflictRe = regexp.MustCompile(`^(.+)\.(cloud|phone)[0-9]+$`)

func clonePins(ps []Pin) []Pin { return append([]Pin{}, ps...) }

func pinIndex(ps []Pin, p string) int {
	return slices.IndexFunc(ps, func(q Pin) bool { return q.Path == p })
}

// offlineBase holds every account's offline folders. Apps cannot make a folder in shared/ itself (its
// group 1000_shared has r-x), so the root helper makes this one, as root:1000_shared 2770 like
// documents/, and the engine makes everything below it.
func (e *engine) offlineBase() string { return filepath.Join(e.sharedDir, offlineName) }

const offlineName = "Tendrive" // reservedName keeps it from an account's source link

// offlineRoot holds one account's offline folders.
func (e *engine) offlineRoot(name string) string { return filepath.Join(e.offlineBase(), name) }

var safePathRe = regexp.MustCompile(`^[A-Za-z0-9/._-]+$`)

// baseScript makes the offline base as root, or says why not: a link there is an account's source. dir
// goes into a root script: only plain path characters. No File Manager record for it: with one (bb-fme's
// on-device source, for an icon) the File Manager took the folder for a cloud source, asked each file's
// sync state (Inappropriate I/O control operation) and offered no Paste.
func baseScript(dir string) string {
	if !safePathRe.MatchString(dir) {
		return "echo fail\n"
	}
	return `D="` + dir + `"
if [ -L "$D" ] || { [ -e "$D" ] && [ ! -d "$D" ]; }; then echo taken
elif [ -d "$D" ] || { mkdir "$D" && chgrp 1000_shared "$D" && chmod 2770 "$D"; }; then echo ok
else echo fail; fi
`
}

// ensureBase makes sure the offline base is a real folder (never a source's link into a mount).
func (e *engine) ensureBase() error {
	base := e.offlineBase()
	if fi, err := os.Lstat(base); err == nil {
		if !fi.IsDir() {
			return fmt.Errorf("%s is not a folder (an account named %s?)", base, offlineName)
		}
		return nil
	}
	if os.Getenv("TENDRIVE_TEST_ENGINE") == "1" { // a test never runs the root helper
		return os.MkdirAll(base, 0o770)
	}
	helper := rootHelper()
	if helper == "" {
		return fmt.Errorf("no root helper to make %s", base)
	}
	out, err := helperRunner(helper)(baseScript(base), "")
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != "ok" {
		return fmt.Errorf("the root helper could not make %s: %s", base, strings.TrimSpace(out))
	}
	fs.Logf(nil, "offline folders: made %s", base)
	return nil
}

func (e *engine) bisyncDir(name string) string { return filepath.Join(e.data, "bisync", name) }

// workdir holds bisync's listings and lock of one pin.
func (e *engine) workdir(name, local string) string {
	return filepath.Join(e.bisyncDir(name), filepath.Base(local))
}

// pinRemote is the rclone remote of a pin at p. Drive goes to the drive remote below the combine one,
// with Google Docs left out: they have no size or modtime bisync could compare, and stay online only.
func pinRemote(a *account, p string) (string, error) {
	p, ok := cleanPath(p)
	if !ok || p == "" {
		return "", badRequest("a pin is a folder below the account's root")
	}
	if a.Type != "drive" {
		return a.Name + ":" + path.Join(a.folder, p), nil
	}
	top, rest, _ := strings.Cut(p, "/")
	switch {
	case rest == "":
	case top == "My Drive":
		return a.Name + ",skip_gdocs=true:" + rest, nil
	case top == "Shared with me":
		return a.Name + ",skip_gdocs=true,shared_with_me=true:" + rest, nil
	}
	return "", badRequest(`a Drive pin is a folder inside "My Drive" or "Shared with me"`)
}

// pinLocal is the local folder of a new pin named base: <root>/<base>, or "<base> 2", "<base> 3"... when
// another pin has it or it exists (it may hold a removed pin's kept files: never merge into them).
func pinLocal(root, base string, pins []Pin) string {
	for i := 1; ; i++ {
		l := filepath.Join(root, base)
		if i > 1 {
			l += " " + strconv.Itoa(i)
		}
		_, err := os.Lstat(l)
		if pinIndexLocal(pins, l) < 0 && os.IsNotExist(err) {
			return l
		}
	}
}

func pinIndexLocal(ps []Pin, l string) int {
	return slices.IndexFunc(ps, func(q Pin) bool { return q.Local == l })
}

// overlaps says p is, holds or lies in one of the pins: two pins would sync the same files twice.
func overlaps(pins []Pin, p string) bool {
	for _, q := range pins {
		if p == q.Path || strings.HasPrefix(p, q.Path+"/") || strings.HasPrefix(q.Path, p+"/") {
			return true
		}
	}
	return false
}

// removable says dir may go with everything in it: only the account's offline root or a folder
// right in it. Every RemoveAll of a local folder asks it first.
func (e *engine) removable(name, dir string) bool {
	root := e.offlineRoot(name)
	if dir != filepath.Clean(dir) {
		return false
	}
	base := filepath.Base(dir)
	return dir == root || filepath.Dir(dir) == root && base != "." && base != ".." && base != "" && base != string(filepath.Separator)
}

// removeLocal removes a local folder of the account's, if removable allows it.
func (e *engine) removeLocal(name, dir string) {
	if !e.removable(name, dir) {
		fs.Errorf(nil, "account %q: not removing %q: not an offline folder", name, dir)
		return
	}
	if err := os.RemoveAll(dir); err != nil {
		fs.Errorf(nil, "account %q: %v", name, err)
	}
}

func canon(x string) string { return bilib.StripHexString(bilib.CanonicalPath(x)) }

// renamedSession is a pin's bisync session name once its account went from oldName to newName and its
// local folder from oldLocal to newLocal (bilib.SessionName: "<path1>..<path2>", path1 starting with
// the remote's name); false when old does not have that shape.
func renamedSession(old, oldName, newName, oldLocal, newLocal string) (string, bool) {
	p1, ok := strings.CutSuffix(old, ".."+canon(oldLocal))
	if !ok {
		return "", false
	}
	rest, ok := strings.CutPrefix(p1, oldName)
	if !ok {
		return "", false
	}
	return newName + rest + ".." + canon(newLocal), true
}

func (e *engine) loadPins(name string) []Pin {
	var ps []Pin
	b, err := os.ReadFile(filepath.Join(e.bisyncDir(name), "pins.json"))
	if err == nil {
		err = json.Unmarshal(b, &ps)
	}
	if err != nil {
		if !os.IsNotExist(err) {
			fs.Errorf(nil, "account %q: pins.json: %v", name, err)
		}
		return nil
	}
	for i := range ps {
		ps[i].Running = false
	}
	return ps
}

// savePinsLocked writes a's pins; call it with mu held, so the writes keep the order of the changes.
func (e *engine) savePinsLocked(a *account) {
	ps := clonePins(a.pins)
	for i := range ps {
		ps[i].Running = false
	}
	b, _ := json.Marshal(ps)
	dir := e.bisyncDir(a.Name)
	err := os.MkdirAll(dir, 0o700)
	if err == nil {
		err = writeFileAtomic(filepath.Join(dir, "pins.json"), b)
	}
	if err != nil {
		fs.Errorf(nil, "account %q: pins.json: %v", a.Name, err)
	}
}

// removeStaleLocks removes the lock files of bisync left by an engine that died in a run. Only this
// process uses the workdirs and their listings are intact, so nothing is lost; with no maximum lock
// age bisync would refuse every later run.
func removeStaleLocks(data string) {
	locks, _ := filepath.Glob(filepath.Join(data, "bisync", "*", "*", "*.lck"))
	for _, l := range locks {
		if err := os.Remove(l); err != nil {
			fs.Errorf(nil, "stale lock: %v", err)
		} else {
			fs.Logf(nil, "removed a stale lock: %s", l)
		}
	}
}

func (e *engine) pinAdd(req json.RawMessage) (any, error) {
	var r struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("pin.add needs name and path")
	}
	p, ok := cleanPath(r.Path)
	if !ok || p == "" {
		return nil, badRequest("a pin is a folder below the account's root")
	}
	e.opMu.Lock()
	defer e.opMu.Unlock()
	a, ok := e.account(r.Name)
	if !ok {
		return nil, notFound(r.Name)
	}
	if _, err := pinRemote(&a, p); err != nil {
		return nil, err
	}
	if overlaps(a.pins, p) {
		return nil, &Error{"exists", "this folder is, holds or lies in a folder kept offline already"}
	}
	// a.pins is current: pins are only added and removed under opMu.
	pin := Pin{Path: p, Local: pinLocal(e.offlineRoot(r.Name), path.Base(p), a.pins), due: true, asked: true}
	e.mu.Lock()
	acc := e.accounts[r.Name]
	acc.pins = append(acc.pins, pin)
	e.savePinsLocked(acc)
	ps := clonePins(acc.pins)
	e.mu.Unlock()
	fs.Logf(nil, "account %q: %q kept offline in %q", r.Name, p, pin.Local)
	e.emitRemotes()
	e.kickSync()
	return map[string]any{"pins": ps}, nil
}

func (e *engine) pinRemove(req json.RawMessage) (any, error) {
	var r struct {
		Name        string `json:"name"`
		Path        string `json:"path"`
		DeleteLocal bool   `json:"deleteLocal"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("pin.remove needs name and path")
	}
	p, _ := cleanPath(r.Path)
	e.opMu.Lock()
	defer e.opMu.Unlock()
	if _, ok := e.account(r.Name); !ok {
		return nil, notFound(r.Name)
	}
	e.haltSync(r.Name, p)
	defer e.resumeSync()
	e.mu.Lock()
	a := e.accounts[r.Name]
	i := pinIndex(a.pins, p)
	if i < 0 {
		e.mu.Unlock()
		return nil, &Error{"not_found", "no folder kept offline at " + strconv.Quote(r.Path)}
	}
	pin := a.pins[i]
	a.pins = slices.Delete(a.pins, i, i+1)
	e.savePinsLocked(a)
	ps := clonePins(a.pins)
	e.mu.Unlock()
	if err := os.RemoveAll(e.workdir(r.Name, pin.Local)); err != nil {
		fs.Errorf(nil, "account %q: %v", r.Name, err)
	}
	if r.DeleteLocal {
		e.removeLocal(r.Name, pin.Local)
	}
	_ = os.Remove(e.offlineRoot(r.Name)) // only when empty
	fs.Logf(nil, "account %q: %q no longer kept offline (local copy deleted: %v)", r.Name, p, r.DeleteLocal)
	e.emitRemotes()
	return map[string]any{"pins": ps}, nil
}

func (e *engine) pinSync(req json.RawMessage) (any, error) {
	var r struct {
		Name   string  `json:"name"`
		Path   *string `json:"path"`
		Resync bool    `json:"resync"`
		Force  bool    `json:"force"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("pin.sync needs name")
	}
	if r.Resync && r.Path == nil {
		return nil, badRequest("resync needs path")
	}
	p := ""
	if r.Path != nil {
		p, _ = cleanPath(*r.Path)
	}
	e.mu.Lock()
	a := e.accounts[r.Name]
	if a == nil {
		e.mu.Unlock()
		return nil, notFound(r.Name)
	}
	found := false
	for i := range a.pins {
		if q := &a.pins[i]; r.Path == nil || q.Path == p {
			q.due, q.resync, q.asked, q.force, found = true, q.resync || r.Resync, true, q.force || r.Force, true
		}
	}
	e.mu.Unlock()
	if r.Path != nil && !found {
		return nil, &Error{"not_found", "no folder kept offline at " + strconv.Quote(*r.Path)}
	}
	e.kickSync()
	return map[string]any{}, nil
}

func (e *engine) kickSync() {
	select {
	case e.kick <- struct{}{}:
	default:
	}
}

// syncAll makes every pin due: at the start, every hour, and when the network comes back.
func (e *engine) syncAll() {
	e.mu.Lock()
	for _, a := range e.accounts {
		for i := range a.pins {
			a.pins[i].due = true
		}
	}
	e.mu.Unlock()
	e.kickSync()
}

// onMobile says the phone's default connection is mobile data: its interface's object in netDir
// (/pps/services/networking/all) says type::cellular (msm0 on the Q10; Wi-Fi's bcm0 says wifi). Anything
// else, or nothing to read, is not mobile: a USB link or no network at all.
func onMobile(netDir string) bool {
	iface := ppsValue(filepath.Join(netDir, "status_public"), "default_interface")
	return iface != "" && !strings.ContainsAny(iface, "/.") &&
		ppsValue(filepath.Join(netDir, "interfaces", iface), "type") == "cellular"
}

// ppsValue is attribute key of a PPS object read as text ("key::value", "key:n:value" with a type, and
// either after a quality flag such as "[n]"), "" when absent.
func ppsValue(file, key string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "[") {
			_, l, _ = strings.Cut(l, "]")
		}
		if rest, ok := strings.CutPrefix(l, key+":"); ok {
			if _, v, ok := strings.Cut(rest, ":"); ok {
				return strings.TrimSpace(v)
			}
		}
	}
	return ""
}

// syncTimer makes every pin due once per interval (the setting syncMinutes); a new interval starts the
// wait again. ponytail: no catch-up after the phone slept; the next wake-up of the timer runs it.
func (e *engine) syncTimer() {
	for {
		t := time.NewTimer(syncInterval())
		select {
		case <-t.C:
			e.syncAll()
		case <-syncReset:
			t.Stop()
		}
	}
}

// watchEvery is how often watchPins looks at the offline folders.
const watchEvery = 10 * time.Second

// watchPins makes a pin due when its local folder changed since its last run and then held still for
// one look, so a file still being copied in waits for the next. ponytail: polls with a walk of every
// folder; inotify (in QNX's libc, needs fsevmgr) if the walks show in the battery or folders get big.
func (e *engine) watchPins() {
	for range time.Tick(watchEvery) {
		if syncOnChange.Load() && e.checkPins() {
			e.kickSync()
		}
	}
}

// markDue makes the account's pin at p due and wakes the runner (an automatic run).
func (e *engine) markDue(name, p string) {
	e.mu.Lock()
	if a := e.accounts[name]; a != nil {
		if i := pinIndex(a.pins, p); i >= 0 {
			a.pins[i].due = true
		}
	}
	e.mu.Unlock()
	e.kickSync()
}

// checkPins is one look of watchPins; it says whether it made a pin due. A change made while a pin
// runs is taken as the run's own: the next timer's run takes it.
func (e *engine) checkPins() bool {
	type watched struct{ name, path, local string }
	var ws []watched
	e.mu.Lock()
	for n, a := range e.accounts {
		for _, q := range a.pins {
			if a.Enabled && !q.due && !q.Running {
				ws = append(ws, watched{n, q.Path, q.Local})
			}
		}
	}
	e.mu.Unlock()
	made := false
	for _, w := range ws {
		fp := fingerprint(w.local) // outside mu: a walk
		e.mu.Lock()
		if a := e.accounts[w.name]; a != nil {
			if i := pinIndex(a.pins, w.path); i >= 0 && !a.pins[i].Running && fp != a.pins[i].synced {
				q := &a.pins[i]
				if fp == q.seen {
					q.due, made = true, true
				}
				q.seen = fp
			}
		}
		e.mu.Unlock()
	}
	return made
}

// fingerprint sums the names, sizes and times of everything below dir: a change anywhere changes it.
func fingerprint(dir string) uint64 {
	h := fnv.New64a()
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if info, err := d.Info(); err == nil {
			fmt.Fprintf(h, "%s\x00%d\x00%d\x00%d\n", p, info.Size(), info.ModTime().UnixNano(), d.Type())
		}
		return nil
	})
	return h.Sum64()
}

// haltSync ends a run of the account's pin at p ("" for any of its pins) and keeps the runner from
// starting another until resumeSync: the caller changes that account's pins or folders meanwhile.
// Lock order: opMu, syncMu, mu.
func (e *engine) haltSync(name, p string) {
	e.mu.Lock()
	e.halting++ // a runner that holds syncMu and has not picked a pin yet picks none
	if a := e.accounts[name]; a != nil && e.syncCancel != nil {
		for _, q := range a.pins {
			if q.Running && (p == "" || q.Path == p) {
				e.syncCancel()
			}
		}
	}
	e.mu.Unlock()
	e.syncMu.Lock()
	e.mu.Lock()
	e.halting--
	e.mu.Unlock()
}

// resumeSync ends a haltSync; the pins it kept waiting run now.
func (e *engine) resumeSync() {
	e.syncMu.Unlock()
	e.kickSync()
}

// runner runs the due pins one at a time, across all accounts.
func (e *engine) runner() {
	for range e.kick {
		ran := false
		for e.runNext() {
			ran = true
		}
		if ran && e.idle != nil { // with Tendrive off and no UI, the engine waited for these runs
			e.idle()
		}
	}
}

// runNext runs the first due pin that may run, and says whether there was one. A pin waits while the
// vault is locked, Tendrive is off, its account is off, or it needs a resync nobody asked for.
func (e *engine) runNext() bool {
	e.syncMu.Lock()
	defer e.syncMu.Unlock()
	master := masterOn(filepath.Join(e.data, "settings.ini"))
	mobile := wifiOnly.Load() && onMobile(e.netDir) // Wi-Fi only: the automatic runs wait
	e.mu.Lock()
	var a *account
	i := -1
	if master && e.halting == 0 && !e.locked() {
		names := make([]string, 0, len(e.accounts))
		for n := range e.accounts {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if acc := e.accounts[n]; acc.Enabled {
				if i = slices.IndexFunc(acc.pins, func(q Pin) bool { return q.due && (!q.NeedsResync || q.resync) && (!mobile || q.asked) }); i >= 0 {
					a = acc
					break
				}
			}
		}
	}
	if a == nil {
		e.mu.Unlock()
		return false
	}
	q := &a.pins[i]
	// bisync refuses to go on from an empty listing; with nothing listed a resync loses nothing.
	resync := q.resync || q.LastRun == "" || q.Session != "" && emptyListing(filepath.Join(e.workdir(a.Name, q.Local), q.Session))
	force := q.force
	q.due, q.resync, q.asked, q.force, q.Running = false, false, false, false, true
	ctx, cancel := context.WithCancel(context.Background())
	e.syncCancel, e.syncing = cancel, true
	acc, pin := *a, *q
	e.mu.Unlock()
	e.emitRemotes()

	session, del, err := e.bisync(ctx, &acc, pin, resync, force)
	cancel()
	if session == "" {
		session = pin.Session
	}
	stuck := err != nil && pin.LastRun != "" && session != "" && !recoverable(filepath.Join(e.workdir(acc.Name, pin.Local), session))
	conflicts := countConflicts(pin.Local)
	fp := fingerprint(pin.Local)

	e.mu.Lock()
	e.syncCancel, e.syncing = nil, false
	// Found again: pin.add may have moved the slice. Renames and removals wait for syncMu.
	if a := e.accounts[acc.Name]; a != nil {
		if i := pinIndex(a.pins, pin.Path); i >= 0 {
			q := &a.pins[i]
			q.Running, q.Session, q.Conflicts = false, session, conflicts
			q.synced, q.seen = fp, fp
			q.Deletes, q.DeletesSide = del.n, del.side
			if err == nil {
				q.LastRun, q.Error, q.NeedsResync = time.Now().UTC().Format(time.RFC3339), "", false
			} else {
				q.Error, q.NeedsResync = err.Error(), stuck
			}
			e.savePinsLocked(a)
		}
	}
	e.mu.Unlock()
	if err == nil {
		fs.Logf(nil, "account %q: %q synced (resync: %v, conflicts: %d)", acc.Name, pin.Path, resync, conflicts)
	} else {
		fs.Errorf(nil, "account %q: %q not synced (resync: %v, needs a resync: %v): %v", acc.Name, pin.Path, resync, stuck, err)
	}
	e.emitRemotes()
	e.noteConflicts(acc.Name, pin.Path, pin.Conflicts, conflicts)
	return true
}

// bisync runs one sync of a pin: path1 the cloud folder, path2 the local one, so a resync keeps the
// cloud's version. session is bisync's name for the pair, "" when the remotes could not be made.
func (e *engine) bisync(ctx context.Context, a *account, p Pin, resync, force bool) (string, deletes, error) {
	remote, err := pinRemote(a, p.Path)
	if err != nil {
		return "", deletes{}, err
	}
	// A new remote each run, not rclone's cache: cache.ClearConfig(name) misses a connection string's
	// entry ("name{hash}:"), so after a new sign-in a cached one would go on with the old token.
	f1, err := fs.NewFs(context.Background(), remote) // not ctx: the remote keeps it for its token refreshes
	if err != nil {
		return "", deletes{}, err
	}
	// bisync lists both sides; a local folder that is not there yet is empty, not missing.
	if err := e.ensureBase(); err != nil {
		return "", deletes{}, err
	}
	if err := os.MkdirAll(p.Local, 0o775); err != nil {
		return "", deletes{}, err
	}
	f2, err := cache.Get(context.Background(), p.Local)
	if err != nil {
		return "", deletes{}, err
	}
	// Its own stats: bisync gives up when the stats hold an error, and the global ones hold the servers'.
	ctx = accounting.WithStatsGroup(ctx, "bisync")
	defer func() {
		_, _ = rc.Calls.Get("core/stats-delete").Fn(context.Background(), rc.Params{"group": "bisync"})
	}()
	// The setting conflictMode: the newer version keeps the name and the other is kept as a copy (the user
	// may choose it, pin.resolve), or one side always wins and the other's version is gone.
	resolve, loser := bisync.PreferNewer, bisync.ConflictLoserNumber
	switch conflictMode.Load() {
	case "local":
		resolve, loser = bisync.PreferPath2, bisync.ConflictLoserDelete
	case "remote":
		resolve, loser = bisync.PreferPath1, bisync.ConflictLoserDelete
	}
	run := func(resync, force bool) error {
		return bisync.Bisync(ctx, f1, f2, &bisync.Options{
			Resync:             resync,
			Force:              force, // past the 50 % delete limit: a few files, or the user said so
			Workdir:            e.workdir(a.Name, p.Local),
			Resilient:          true, // a run that fails on a retryable error runs again next time, no resync
			Recover:            true, // a run cut short goes back to the listings of the last good one
			ConflictResolve:    resolve,
			ConflictLoser:      loser,
			ConflictSuffixFlag: "cloud,phone",
		})
	}
	session := bilib.SessionName(f1, f2)
	base := filepath.Join(e.workdir(a.Name, p.Local), session)
	err = run(resync, force)
	// The limit stops a run that would delete more than half of either side: right for a wiped folder,
	// wrong for 2 files of 3. A few deletes go through; more wait for the user (deletes, pin.sync force).
	if err != nil && err.Error() == "too many deletes" && !force {
		del := countDeletes(ctx, base, f1, p.Local)
		if del.n > fewDeletes {
			return session, del, err
		}
		fs.Logf(nil, "account %q: %q: %d files deleted on the %s side: a few, deleted on the other too", a.Name, p.Path, del.n, del.side)
		err = run(resync, true)
	}
	// bisync never syncs a side that is now empty (every file deleted there), limit or not. The engine
	// deletes on the other side the files of bisync's last listing, then a resync of the two empty sides
	// loses nothing. Over fewDeletes it waits for the user, as above.
	if err != nil && !resync {
		if del := emptied(ctx, base, f1, p.Local); del.n > 0 {
			if del.n > fewDeletes && !force {
				return session, del, errors.New("too many deletes")
			}
			fs.Logf(nil, "account %q: %q: every file deleted on the %s side (%d): deleting them on the other", a.Name, p.Path, del.side, del.n)
			if derr := deleteListed(ctx, base, del.side, f1, p.Local); derr != nil {
				return session, deletes{}, derr
			}
			err = run(true, false)
		}
	}
	return session, deletes{}, err
}

// listed gives the file names of a bisync listing ("-" flags: files, not the header or folders).
func listed(listing string) []string {
	b, err := os.ReadFile(listing)
	if err != nil {
		return nil
	}
	var names []string
	for _, l := range strings.Split(string(b), "\n") {
		q := strings.Index(l, `"`)
		if !strings.HasPrefix(l, "- ") || q < 0 {
			continue
		}
		if name, err := strconv.Unquote(l[q:]); err == nil {
			names = append(names, name)
		}
	}
	return names
}

// localFiles says whether the folder holds a regular file anywhere below it.
func localFiles(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// emptied finds a side that had files at the last run and has none now: n of them deleted there.
func emptied(ctx context.Context, base string, cloud fs.Fs, local string) deletes {
	if n := len(listed(base + ".path2.lst")); n > 0 && !localFiles(local) {
		return deletes{n, "phone"}
	}
	if n := len(listed(base + ".path1.lst")); n > 0 {
		any := false
		err := walk.ListR(ctx, cloud, "", true, -1, walk.ListObjects, func(entries fs.DirEntries) error {
			any = any || len(entries) > 0
			return nil
		})
		if err == nil && !any {
			return deletes{n, "cloud"}
		}
	}
	return deletes{}
}

// deleteListed deletes on the other side the files bisync's last listing had on the side where they
// were all deleted. Names come from bisync's own listing, and must be clean paths below the folder.
func deleteListed(ctx context.Context, base, side string, cloud fs.Fs, local string) error {
	if side == "phone" { // gone from the phone: delete them in the cloud
		for _, name := range listed(base + ".path1.lst") {
			o, err := cloud.NewObject(ctx, name)
			if errors.Is(err, fs.ErrorObjectNotFound) {
				continue
			} else if err != nil {
				return err
			}
			if err := o.Remove(ctx); err != nil {
				return err
			}
		}
		return nil
	}
	for _, name := range listed(base + ".path2.lst") { // gone from the cloud: delete them on the phone
		rel, ok := cleanPath(name)
		if !ok || rel == "" {
			continue
		}
		if err := os.Remove(filepath.Join(local, filepath.FromSlash(rel))); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// fewDeletes is how many deleted files go through the 50 % limit without asking (the owner's choice).
const fewDeletes = 10

// deletes is what a run stopped by the delete limit would have deleted: n files gone on side.
type deletes struct {
	n    int
	side string
}

// countDeletes counts the files of bisync's last listings at base gone from each side now, and gives the
// larger: the phone's by looking at the folder, the cloud's by listing it (only when the limit stopped a run).
func countDeletes(ctx context.Context, base string, cloud fs.Fs, local string) deletes {
	gone := func(listing string, there func(name string) bool) int {
		n := 0
		for _, name := range listed(listing) {
			if !there(name) {
				n++
			}
		}
		return n
	}
	phone := gone(base+".path2.lst", func(name string) bool {
		_, err := os.Stat(filepath.Join(local, filepath.FromSlash(name)))
		return err == nil
	})
	inCloud := map[string]bool{}
	cerr := walk.ListR(ctx, cloud, "", true, -1, walk.ListObjects, func(entries fs.DirEntries) error {
		for _, en := range entries {
			inCloud[en.Remote()] = true
		}
		return nil
	})
	c := 0
	if cerr == nil {
		c = gone(base+".path1.lst", func(name string) bool { return inCloud[name] })
	}
	if c > phone {
		return deletes{c, "cloud"}
	}
	return deletes{phone, "phone"}
}

// recoverable says the next run can go on from bisync's listings at base (its workdir and session):
// the current pair, or the previous pair --recover goes back to.
func recoverable(base string) bool {
	both := func(s string) bool {
		return bilib.FileExists(base+".path1.lst"+s) && bilib.FileExists(base+".path2.lst"+s)
	}
	return both("") || both("-old")
}

// emptyListing says bisync's last path1 listing at base lists no file (only its header lines).
func emptyListing(base string) bool {
	b, err := os.ReadFile(base + ".path1.lst")
	if err != nil {
		return false
	}
	for _, l := range strings.Split(string(b), "\n") {
		if l != "" && !strings.HasPrefix(l, "#") {
			return false
		}
	}
	return true
}

// renamePins follows a rename of an account, with syncMu held (haltSync): its offline root and
// workdirs move, and bisync's files in them get the new session name, so the next run goes on from
// its listings. Errors are logged: the rename itself is done.
func (e *engine) renamePins(from, to string) {
	newRoot := e.offlineRoot(to)
	if err := os.Rename(e.bisyncDir(from), e.bisyncDir(to)); err != nil && !os.IsNotExist(err) {
		fs.Errorf(nil, "account %q: %v", to, err)
	}
	// Not moved (a "Tendrive/<to>" already there): the pins go on in the old folder, sessions unchanged.
	if err := os.Rename(e.offlineRoot(from), newRoot); err != nil && !os.IsNotExist(err) {
		fs.Errorf(nil, "account %q: offline folders stay in %q: %v", to, e.offlineRoot(from), err)
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	a := e.accounts[to]
	if a == nil || len(a.pins) == 0 {
		return
	}
	for i := range a.pins {
		q := &a.pins[i]
		oldLocal := q.Local
		q.Local = filepath.Join(newRoot, filepath.Base(oldLocal))
		if q.Session == "" {
			continue
		}
		s, ok := renamedSession(q.Session, from, to, oldLocal, q.Local)
		if !ok {
			fs.Errorf(nil, "account %q: %q: session %q not of the expected shape: it needs a resync", to, q.Path, q.Session)
			q.NeedsResync = q.LastRun != ""
			continue
		}
		wd := e.workdir(to, q.Local)
		entries, _ := os.ReadDir(wd)
		for _, en := range entries {
			if rest, ok := strings.CutPrefix(en.Name(), q.Session); ok {
				if err := os.Rename(filepath.Join(wd, en.Name()), filepath.Join(wd, s+rest)); err != nil {
					fs.Errorf(nil, "account %q: %v", to, err)
				}
			}
		}
		q.Session = s
	}
	e.savePinsLocked(a)
}

// dropPins unpins every folder of the account, keeping the local files, with syncMu held (haltSync):
// its served folder changed, so the pins point elsewhere.
func (e *engine) dropPins(name string) {
	e.mu.Lock()
	if a := e.accounts[name]; a != nil {
		a.pins = nil
	}
	e.mu.Unlock()
	if err := os.RemoveAll(e.bisyncDir(name)); err != nil {
		fs.Errorf(nil, "account %q: %v", name, err)
	}
}

// Conflict is a file changed on both sides: the version that has its name now (if any) and the copies
// of the others, newest first.
type Conflict struct {
	File   string    `json:"file"` // below the pin's folder
	Exists bool      `json:"exists"`
	Size   int64     `json:"size"`
	Time   string    `json:"time"` // RFC 3339, UTC
	Copies []Version `json:"copies"`
}

// Version is a kept copy of a conflict.
type Version struct {
	Name string `json:"name"` // below the pin's folder
	Side string `json:"side"` // "cloud" or "phone": where this version came from
	Size int64  `json:"size"`
	Time string `json:"time"`
}

// conflicts lists the conflicts in a pin's local folder, by file name.
func conflicts(local string) []Conflict {
	byFile := map[string]*Conflict{}
	_ = filepath.WalkDir(local, func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		m := conflictRe.FindStringSubmatch(d.Name())
		info, ierr := d.Info()
		if m == nil || ierr != nil {
			return nil
		}
		rel, _ := filepath.Rel(local, p)
		file := filepath.ToSlash(filepath.Join(filepath.Dir(rel), m[1]))
		c := byFile[file]
		if c == nil {
			c = &Conflict{File: file}
			if fi, err := os.Stat(filepath.Join(local, file)); err == nil && fi.Mode().IsRegular() {
				c.Exists, c.Size, c.Time = true, fi.Size(), fi.ModTime().UTC().Format(time.RFC3339)
			}
			byFile[file] = c
		}
		c.Copies = append(c.Copies, Version{Name: filepath.ToSlash(rel), Side: m[2], Size: info.Size(),
			Time: info.ModTime().UTC().Format(time.RFC3339)})
		return nil
	})
	list := make([]Conflict, 0, len(byFile))
	for _, c := range byFile {
		sort.Slice(c.Copies, func(i, j int) bool { return c.Copies[i].Time > c.Copies[j].Time })
		list = append(list, *c)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].File < list[j].File })
	return list
}

// countConflicts counts the files changed on both sides that wait for the user's choice.
func countConflicts(dir string) int { return len(conflicts(dir)) }

// pinOf gives a copy of the account's pin at p.
func (e *engine) pinOf(name, p string) (Pin, error) {
	a, ok := e.account(name)
	if !ok {
		return Pin{}, notFound(name)
	}
	i := pinIndex(a.pins, p)
	if i < 0 {
		return Pin{}, &Error{"not_found", "no folder kept offline at " + strconv.Quote(p)}
	}
	return a.pins[i], nil
}

func (e *engine) pinConflicts(req json.RawMessage) (any, error) {
	var r struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("pin.conflicts needs name and path")
	}
	p, _ := cleanPath(r.Path)
	pin, err := e.pinOf(r.Name, p)
	if err != nil {
		return nil, err
	}
	return map[string]any{"conflicts": conflicts(pin.Local)}, nil
}

// pinResolve settles conflicts on the phone's side, all checked before any is touched, and one run
// (asked for at once) takes the choices to the cloud. For each choice, keep "" keeps the version that
// has the file's name and deletes the copies; keep a copy's name puts that version in its place (its
// own modification time, so the run sees a change) and deletes the other copies.
func (e *engine) pinResolve(req json.RawMessage) (any, error) {
	var r struct {
		Name    string `json:"name"`
		Path    string `json:"path"`
		Choices []struct {
			File string `json:"file"`
			Keep string `json:"keep"`
		} `json:"choices"`
	}
	if json.Unmarshal(req, &r) != nil || len(r.Choices) == 0 {
		return nil, badRequest("pin.resolve needs name, path and choices ({file, keep}, at least one)")
	}
	p, _ := cleanPath(r.Path)
	e.opMu.Lock()
	defer e.opMu.Unlock()
	pin, err := e.pinOf(r.Name, p)
	if err != nil {
		return nil, err
	}
	e.haltSync(r.Name, p)
	defer e.resumeSync() // kicks the runner: the choices go up now
	byFile := map[string]Conflict{}
	for _, c := range conflicts(pin.Local) {
		byFile[c.File] = c
	}
	type step struct {
		c    Conflict
		keep int // the copy put in place, -1 for the file as it is
	}
	var steps []step
	for _, ch := range r.Choices {
		c, ok := byFile[ch.File]
		if !ok {
			return nil, &Error{"not_found", "no conflict for " + strconv.Quote(ch.File)}
		}
		keep := slices.IndexFunc(c.Copies, func(v Version) bool { return v.Name == ch.Keep })
		if keep < 0 && (ch.Keep != "" || !c.Exists) {
			return nil, badRequest("keep is \"\" (the file as it is) or the name of one of its copies")
		}
		delete(byFile, ch.File) // a file twice is not_found the second time
		steps = append(steps, step{c, keep})
	}
	// Names come from conflicts(), found by walking pin.Local: no user path reaches the file system.
	local := func(rel string) string { return filepath.Join(pin.Local, filepath.FromSlash(rel)) }
	for _, st := range steps {
		if st.keep >= 0 && err == nil {
			err = os.Rename(local(st.c.Copies[st.keep].Name), local(st.c.File))
		}
		for i, v := range st.c.Copies {
			if i != st.keep && err == nil {
				err = os.Remove(local(v.Name))
			}
		}
		if err == nil {
			fs.Logf(nil, "account %q: %q: conflict of %q settled", r.Name, p, st.c.File)
		}
	}
	left, found := 0, false
	e.mu.Lock()
	if a := e.accounts[r.Name]; a != nil {
		if i := pinIndex(a.pins, p); i >= 0 {
			left, found = countConflicts(pin.Local), true
			a.pins[i].Conflicts = left
			a.pins[i].due, a.pins[i].asked = true, true
		}
	}
	e.mu.Unlock()
	e.emitRemotes()
	if found {
		e.noteConflicts(r.Name, p, pin.Conflicts, left)
	}
	if err != nil {
		return nil, &Error{"io", err.Error()}
	}
	return map[string]any{"conflicts": conflicts(pin.Local)}, nil
}
