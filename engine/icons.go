package main

// The File Manager's icon of a source (docs/protocol.md, "Icons in the File Manager"). The File Manager draws it
// from the `icon_path` attribute of the source's record /pps/system/filesystem/remote/<name>: a folder holding
// four files by fixed name (the app ships them as public assets, one folder per service type and `tendrive`).
// todtm rewrites `icon_path` to its own folder each time it attaches a source, so the engine writes its own
// value after the registration and, on the phone, watches the record to undo todtm's rewrite (icons_qnx.go).
// The records are world-writable: no root needed.

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/rclone/rclone/fs"
)

// The choices of an account's `tendrive_icon`, `service` when missing.
const (
	iconService  = "service"  // the service's logo
	iconTendrive = "tendrive" // the app's own icon
	iconSystem   = "system"   // the File Manager's (todtm's) own: left alone
)

const (
	iconFixes  = 5             // more corrections than this within iconWindow and the watcher backs off
	iconWindow = time.Minute   // ...and sleeps this long
	iconAttr   = "icon_path::" // the PPS attribute, as a line
)

func validIcon(c string) bool { return c == iconService || c == iconTendrive || c == iconSystem }

// iconChoice is an account's choice, `service` for an empty or unknown one.
func iconChoice(c string) string {
	if validIcon(c) {
		return c
	}
	return iconService
}

// iconsRoot is the folder of the app's public icons: the sandbox is the parent of the data folder (HOME), and the
// package puts public assets in <sandbox>/app/public (the engine itself is <sandbox>/app/native/tendrived).
// The folder beside the executable is the fallback, for a data folder elsewhere.
func iconsRoot(data string) string {
	p := filepath.Join(filepath.Dir(data), "app", "public", "icons")
	if st, err := os.Stat(p); err == nil && st.IsDir() {
		return p
	}
	if exe, err := os.Executable(); err == nil {
		q := filepath.Join(filepath.Dir(filepath.Dir(exe)), "public", "icons")
		if st, err := os.Stat(q); err == nil && st.IsDir() {
			return q
		}
	}
	return p
}

// desiredIcon is the `icon_path` value an account should have: the folder with a trailing slash, or "" to leave
// the record alone (`system`, or no such folder: the engine does not run from a package).
func desiredIcon(root, typ, choice string) string {
	switch choice {
	case iconSystem:
		return ""
	case iconTendrive:
		typ = iconTendrive
	}
	d := filepath.Join(root, typ)
	if st, err := os.Stat(d); err != nil || !st.IsDir() {
		return ""
	}
	return d + "/"
}

// iconPathIn is the last `icon_path` of a record's text (PPS gives each attribute once; the last line of a plain
// file written by appends is the current one).
func iconPathIn(text string) string {
	v := ""
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, iconAttr) {
			v = strings.TrimSpace(l[len(iconAttr):])
		}
	}
	return v
}

// setIcon appends `icon_path::<want>` to the record when its icon_path differs; it says whether it did. PPS
// updates that attribute and keeps the others.
func setIcon(rec, want string) (bool, error) {
	b, err := os.ReadFile(rec)
	if err != nil || iconPathIn(string(b)) == want {
		return false, err
	}
	f, err := os.OpenFile(rec, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return false, err
	}
	_, err = f.WriteString(iconAttr + want + "\n")
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err == nil, err
}

// iconWanted gives the icon_path an enabled account should have now, with its choice, or "" for none.
func (e *engine) iconWanted(name string) (want, choice string) {
	e.mu.Lock()
	a := e.accounts[name]
	if a == nil || !a.Enabled {
		e.mu.Unlock()
		return "", ""
	}
	typ, choice := a.Type, iconChoice(a.icon)
	e.mu.Unlock()
	return desiredIcon(e.iconRoot, typ, choice), choice
}

// applyIcon writes the account's icon_path into its record, when the record exists, and starts watching it. It
// says whether it wrote. Logged once per write; never per wake-up.
func (e *engine) applyIcon(name string) bool {
	want, choice := e.iconWanted(name)
	if want == "" {
		return false
	}
	rec := filepath.Join(e.recordsDir, name)
	if _, err := os.Lstat(rec); err != nil {
		return false
	}
	changed, err := setIcon(rec, want)
	e.mu.Lock()
	logIt := err != nil && e.iconErrs[name] != err.Error()
	if err != nil {
		if e.iconErrs == nil {
			e.iconErrs = map[string]string{}
		}
		e.iconErrs[name] = err.Error()
	} else {
		delete(e.iconErrs, name)
	}
	e.mu.Unlock()
	if logIt { // a record it cannot write stays so: logged once, not at every retry
		fs.Errorf(nil, "icons: %s: %v", name, err)
	}
	if err != nil {
		return false
	}
	if changed {
		fs.Logf(nil, "icons: %s → %s", name, choice)
	}
	e.watchIcon(name)
	return changed
}

// applyIcons applies every account's.
func (e *engine) applyIcons() {
	e.mu.Lock()
	names := make([]string, 0, len(e.accounts))
	for n := range e.accounts {
		names = append(names, n)
	}
	e.mu.Unlock()
	for _, n := range names {
		e.applyIcon(n)
	}
}

// iconGuard stops a fight with whoever rewrites the record: more than iconFixes corrections within iconWindow
// and the watcher sleeps for iconWindow.
type iconGuard struct {
	mu    sync.Mutex
	times []time.Time
}

// fixed notes a correction made at now and says whether the watcher must back off.
func (g *iconGuard) fixed(now time.Time) (backOff bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	keep := g.times[:0]
	for _, t := range g.times {
		if now.Sub(t) < iconWindow {
			keep = append(keep, t)
		}
	}
	g.times = append(keep, now)
	if len(g.times) > iconFixes {
		g.times = nil
		return true
	}
	return false
}
