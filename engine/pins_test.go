package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPinRemote(t *testing.T) {
	g := &account{Remote: Remote{Name: "g", Type: "drive"}}
	srv := &account{Remote: Remote{Name: "s", Type: "sftp"}, folder: "/srv"}
	s := &account{Remote: Remote{Name: "s", Type: "sftp"}}
	l := &account{Remote: Remote{Name: "t", Type: "local"}}
	for _, c := range []struct {
		a    *account
		p    string
		want string // "" for refused
	}{
		{g, "My Drive/x/y", "g,skip_gdocs=true:x/y"},
		{g, "/Shared with me/x/", "g,skip_gdocs=true,shared_with_me=true:x"},
		{g, "", ""},
		{g, "My Drive", ""},
		{g, "Shared with me", ""},
		{g, "Other/x", ""},
		{srv, "x/y", "s:/srv/x/y"},
		{s, "x", "s:x"},
		{l, "Docs/Work", "t:Docs/Work"},
		{l, "Docs/../x", ""},
		{l, "/", ""},
	} {
		got, err := pinRemote(c.a, c.p)
		if c.want == "" && (err == nil || err.(*Error).Code != "bad_request") || c.want != "" && (err != nil || got != c.want) {
			t.Errorf("%s %q: %q, %v; want %q", c.a.Type, c.p, got, err, c.want)
		}
	}
}

func TestPinLocal(t *testing.T) {
	root := t.TempDir()
	if got := pinLocal(root, "Work", nil); got != filepath.Join(root, "Work") {
		t.Fatalf("free: %q", got)
	}
	pins := []Pin{{Path: "a/Work", Local: filepath.Join(root, "Work")}} // not on disk yet: a pin that never ran
	if got := pinLocal(root, "Work", pins); got != filepath.Join(root, "Work 2") {
		t.Fatalf("used by a pin: %q", got)
	}
	os.Mkdir(filepath.Join(root, "Work 2"), 0o755) // a removed pin's kept files
	if got := pinLocal(root, "Work", pins); got != filepath.Join(root, "Work 3") {
		t.Fatalf("on disk: %q", got)
	}
}

func TestPinRemovable(t *testing.T) {
	e := &engine{sharedDir: "/sh"}
	for dir, want := range map[string]bool{
		"/sh/Tendrive/t":                true,
		"/sh/Tendrive/t/Work":           true,
		"/sh/Tendrive/t/Work 2":         true,
		"/sh":                           false,
		"/sh/Tendrive":                  false,
		"/sh/t":                         false,
		"/sh/Tendrive/u":                false,
		"/sh/Tendrive/u/Work":           false,
		"/sh/Tendrive/t/Work/sub":       false,
		"/sh/Tendrive/t/..":             false,
		"/sh/Tendrive/t/../u":           false,
		"/sh/Tendrive/t/./Work":         false,
		"/sh/Tendrive/t/":               false,
		"/":                             false,
		"":                              false,
		"t offline/Work":                false,
		"/other/sh/t offline/Work":      false,
		"/sh/Tendrive/t/Work/../../etc": false,
	} {
		if got := e.removable("t", dir); got != want {
			t.Errorf("%q: %v", dir, got)
		}
	}
}

func TestPinRenamedSession(t *testing.T) {
	// bilib.SessionName of t:/srv/x (path1) and /sh/Tendrive/t/Work (path2).
	old := "t__srv_x..sh_Tendrive_t_Work"
	if s, ok := renamedSession(old, "t", "u", "/sh/Tendrive/t/Work", "/sh/Tendrive/u/Work"); !ok || s != "u__srv_x..sh_Tendrive_u_Work" {
		t.Fatalf("renamed: %q %v", s, ok)
	}
	if _, ok := renamedSession(old, "t", "u", "/sh/Tendrive/t/Other", "/sh/Tendrive/u/Other"); ok {
		t.Fatal("another local folder matched")
	}
	if _, ok := renamedSession(old, "x", "u", "/sh/Tendrive/t/Work", "/sh/Tendrive/u/Work"); ok {
		t.Fatal("another name matched")
	}
}

func TestPinOverlaps(t *testing.T) {
	pins := []Pin{{Path: "Docs/Work"}}
	for p, want := range map[string]bool{"Docs": true, "Docs/Work": true, "Docs/Work/Sub": true, "Docs/Workshop": false, "Other": false, "Doc": false} {
		if overlaps(pins, p) != want {
			t.Errorf("%q: want %v", p, want)
		}
	}
}

// pinOf finds the pin of name at p in a remotes event.
func pinOf(m msg, name, p string) map[string]any {
	if m["ev"] != "remotes" {
		return nil
	}
	r := remote(m["remotes"], name)
	if r == nil {
		return nil
	}
	for _, q := range r["pins"].([]any) {
		if q := q.(map[string]any); q["path"] == p {
			return q
		}
	}
	return nil
}

// ran waits for a run of name's pin at p to start and end, and gives the pin as it ended. Clear
// l.events before the command that starts the run.
func (l *link) ran(name, p string) map[string]any {
	l.t.Helper()
	started := false
	var pin map[string]any
	l.event(3*time.Minute, func(m msg) bool {
		q := pinOf(m, name, p)
		if q == nil {
			return false
		}
		if q["running"] == true {
			started = true
			return false
		}
		pin = q
		return started
	})
	return pin
}

func (l *link) pinSync(name, p string, more msg) map[string]any {
	l.t.Helper()
	l.events = nil
	fields := msg{"name": name, "path": p}
	for k, v := range more {
		fields[k] = v
	}
	l.ok("pin.sync", fields)
	return l.ran(name, p)
}

func write(t *testing.T, file, content string, mod time.Time) {
	t.Helper()
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(file, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(file string) bool {
	_, err := os.Stat(file)
	return err == nil
}

// conflictPair gives the contents of <dir>/<name> and of its one .cloud<n> copy (the cloud's version lost).
func conflictPair(t *testing.T, dir, name string) (winner, loser string) {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(dir, name+".cloud*"))
	if len(m) != 1 {
		t.Fatalf("%s: conflict copies %v", dir, m)
	}
	return read(t, filepath.Join(dir, name)), read(t, m[0])
}

// Offline folders through a real engine: a local account whose root is the test's folder, a pin of
// Docs/Work kept in <data>/shared/t offline/Work.
func TestPins(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	cloud := filepath.Join(root, "Docs", "Work")
	os.MkdirAll(cloud, 0o755)
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	for _, f := range []string{"a.txt", "b.txt", "c.txt", "d.txt"} {
		write(t, filepath.Join(cloud, f), "first "+f, old)
	}
	p := startEngine(t, data, root)
	l := p.connect()
	l.ok("remote.create", msg{"name": "t", "type": "local", "params": msg{}})
	l.serving("t", true)
	if r := remote(l.ok("status", nil)["remotes"], "t"); len(r["pins"].([]any)) != 0 {
		t.Fatalf("pins before any: %v", r)
	}

	// 1. A new pin runs at once (a resync: the cloud's files come down).
	l.events = nil
	pins := l.ok("pin.add", msg{"name": "t", "path": "Docs/Work"})["pins"].([]any)
	local := filepath.Join(data, "shared", "Tendrive", "t", "Work")
	if len(pins) != 1 || pins[0].(map[string]any)["local"] != local {
		t.Fatalf("pin.add: %v", pins)
	}
	if pin := l.ran("t", "Docs/Work"); pin["lastRun"] == "" || pin["error"] != "" || pin["needsResync"] != false {
		t.Fatalf("first run: %v", pin)
	}
	for _, f := range []string{"a.txt", "b.txt", "c.txt", "d.txt"} {
		if got := read(t, filepath.Join(local, f)); got != "first "+f {
			t.Fatalf("%s: %q", f, got)
		}
	}

	// 2. Changes on each side reach the other.
	now := time.Now().Truncate(time.Second)
	write(t, filepath.Join(local, "a.txt"), "second a.txt", now)
	write(t, filepath.Join(local, "e.txt"), "new e.txt", now)
	os.Remove(filepath.Join(cloud, "b.txt"))
	if pin := l.pinSync("t", "Docs/Work", nil); pin["error"] != "" {
		t.Fatalf("second run: %v", pin)
	}
	if read(t, filepath.Join(cloud, "a.txt")) != "second a.txt" || read(t, filepath.Join(cloud, "e.txt")) != "new e.txt" || exists(filepath.Join(local, "b.txt")) {
		t.Fatal("a change did not reach the other side")
	}

	// 3. The same file edited on both sides: the newer (here the local one) keeps the name, the other is
	// kept as c.txt.cloud<n> (the side it came from), on both sides.
	write(t, filepath.Join(cloud, "c.txt"), "cloud c", now.Add(-10*time.Minute))
	write(t, filepath.Join(local, "c.txt"), "local c, longer", now.Add(-5*time.Minute))
	if pin := l.pinSync("t", "Docs/Work", nil); pin["error"] != "" || pin["conflicts"] != float64(1) {
		t.Fatalf("conflict run: %v", pin)
	}
	for _, dir := range []string{cloud, local} {
		if w, lo := conflictPair(t, dir, "c.txt"); w != "local c, longer" || lo != "cloud c" {
			t.Fatalf("%s: c.txt %q, its conflict copy %q", dir, w, lo)
		}
	}
	// The user chooses: for c.txt the cloud's version after all; for d.txt the one that has the name.
	write(t, filepath.Join(cloud, "d.txt"), "cloud d", now.Add(-10*time.Minute))
	write(t, filepath.Join(local, "d.txt"), "local d, longer", now.Add(-5*time.Minute))
	if pin := l.pinSync("t", "Docs/Work", nil); pin["conflicts"] != float64(2) {
		t.Fatalf("second conflict: %v", pin)
	}
	cs := l.ok("pin.conflicts", msg{"name": "t", "path": "Docs/Work"})["conflicts"].([]any)
	c0 := cs[0].(map[string]any)
	cp := c0["copies"].([]any)[0].(map[string]any)
	if len(cs) != 2 || c0["file"] != "c.txt" || c0["exists"] != true || cp["name"] != "c.txt.cloud1" || cp["side"] != "cloud" {
		t.Fatalf("pin.conflicts: %v", cs)
	}
	choose := func(kv ...string) msg {
		cs := []any{}
		for i := 0; i+1 < len(kv); i += 2 {
			cs = append(cs, msg{"file": kv[i], "keep": kv[i+1]})
		}
		return msg{"name": "t", "path": "Docs/Work", "choices": cs}
	}
	l.fails("bad_request", "pin.resolve", choose())
	l.fails("not_found", "pin.resolve", choose("c.txt", "c.txt.cloud1", "x.txt", ""))
	l.fails("bad_request", "pin.resolve", choose("c.txt", "../../etc/passwd"))
	l.fails("not_found", "pin.resolve", choose("c.txt", "", "c.txt", "c.txt.cloud1"))
	if exists(filepath.Join(local, "c.txt.cloud1")) != true { // a refused batch touches nothing
		t.Fatal("a refused pin.resolve changed files")
	}
	l.events = nil
	l.ok("pin.resolve", choose("c.txt", "c.txt.cloud1", "d.txt", ""))
	if pin := l.ran("t", "Docs/Work"); pin["error"] != "" || pin["conflicts"] != float64(0) {
		t.Fatalf("after resolving: %v", pin)
	}
	for _, dir := range []string{cloud, local} {
		m, _ := filepath.Glob(filepath.Join(dir, "*.cloud*"))
		n, _ := filepath.Glob(filepath.Join(dir, "*.phone*"))
		if read(t, filepath.Join(dir, "c.txt")) != "cloud c" || read(t, filepath.Join(dir, "d.txt")) != "local d, longer" || len(m)+len(n) != 0 {
			t.Fatalf("%s after resolving: c.txt %q, d.txt %q, copies %v %v", dir, read(t, filepath.Join(dir, "c.txt")),
				read(t, filepath.Join(dir, "d.txt")), m, n)
		}
	}

	// The setting conflictMode: one side always wins, even the older one, and no copy is kept.
	for i, side := range []string{"remote", "local"} {
		l.ok("settings.set", msg{"conflictMode": side})
		at := now.Add(time.Duration(i+1) * time.Minute)
		write(t, filepath.Join(cloud, "a.txt"), "cloud "+side, at.Add(-20*time.Second))
		write(t, filepath.Join(local, "a.txt"), "local "+side, at.Add(-10*time.Second))
		if side == "local" { // the cloud's is the newer this time
			write(t, filepath.Join(cloud, "a.txt"), "cloud "+side, at)
		}
		if pin := l.pinSync("t", "Docs/Work", nil); pin["error"] != "" || pin["conflicts"] != float64(0) {
			t.Fatalf("conflictMode %s: %v", side, pin)
		}
		want := map[string]string{"remote": "cloud remote", "local": "local local"}[side]
		for _, dir := range []string{cloud, local} {
			m, _ := filepath.Glob(filepath.Join(dir, "a.txt.*"))
			if got := read(t, filepath.Join(dir, "a.txt")); got != want || len(m) != 0 {
				t.Fatalf("conflictMode %s, %s: a.txt %q, copies %v", side, dir, got, m)
			}
		}
	}
	l.ok("settings.set", msg{"conflictMode": "ask"})

	// 4. A rename moves the offline folder and bisync's session: the next run goes on from its listings.
	l.ok("remote.update", msg{"name": "t", "newName": "u", "params": msg{}})
	local = filepath.Join(data, "shared", "Tendrive", "u", "Work")
	if exists(filepath.Join(data, "shared", "Tendrive", "t")) || !exists(filepath.Join(local, "a.txt")) {
		t.Fatal("the offline folder did not move")
	}
	pin := pinOf(msg{"ev": "remotes", "remotes": l.ok("status", nil)["remotes"]}, "u", "Docs/Work")
	if pin["local"] != local || !strings.HasPrefix(pin["session"].(string), "u_") {
		t.Fatalf("after the rename: %v", pin)
	}
	os.Remove(filepath.Join(cloud, "d.txt"))
	if pin := l.pinSync("u", "Docs/Work", nil); pin["error"] != "" || pin["needsResync"] != false {
		t.Fatalf("run after the rename: %v", pin)
	}
	if exists(filepath.Join(local, "d.txt")) {
		t.Fatal("a deletion after the rename did not reach the local side")
	}

	// 5. A lock left by an engine that died is removed at the start.
	session := pin["session"].(string)
	wd := filepath.Join(data, "bisync", "u", "Work")
	p.stop()
	write(t, filepath.Join(wd, session+".lck"), "12345", now)
	p = startEngine(t, data, root)
	l = p.connect()
	if pin := l.pinSync("u", "Docs/Work", nil); pin["error"] != "" {
		t.Fatalf("run after a stale lock: %v", pin)
	}

	// 6. Listings gone, the previous ones too: the pin needs a resync, which runs when asked for.
	for _, f := range []string{".path1.lst", ".path2.lst", ".path1.lst-old", ".path2.lst-old"} {
		if err := os.Remove(filepath.Join(wd, session+f)); err != nil {
			t.Fatal(err)
		}
	}
	if pin := l.pinSync("u", "Docs/Work", nil); pin["error"] == "" || pin["needsResync"] != true {
		t.Fatalf("run without listings: %v", pin)
	}
	if pin := l.pinSync("u", "Docs/Work", msg{"resync": true}); pin["error"] != "" || pin["needsResync"] != false {
		t.Fatalf("resync: %v", pin)
	}

	// 7. No overlapping pins, no root.
	l.fails("exists", "pin.add", msg{"name": "u", "path": "Docs"})
	l.fails("exists", "pin.add", msg{"name": "u", "path": "Docs/Work/Sub"})
	l.fails("bad_request", "pin.add", msg{"name": "u", "path": ""})
	l.fails("bad_request", "pin.add", msg{"name": "u", "path": "../x"})
	l.fails("not_found", "pin.add", msg{"name": "nobody", "path": "Docs"})
	l.fails("bad_request", "pin.sync", msg{"name": "u", "resync": true})
	l.fails("not_found", "pin.sync", msg{"name": "u", "path": "Other"})
	l.fails("not_found", "pin.remove", msg{"name": "u", "path": "Other"})

	// 8. pin.remove with deleteLocal: its folder and workdir go, the cloud's files stay; remote.delete
	// with deleteLocal: the offline root goes.
	if pins := l.ok("pin.remove", msg{"name": "u", "path": "Docs/Work", "deleteLocal": true})["pins"].([]any); len(pins) != 0 {
		t.Fatalf("pin.remove: %v", pins)
	}
	if exists(local) || exists(wd) || exists(filepath.Join(data, "shared", "Tendrive", "u")) || !exists(filepath.Join(cloud, "a.txt")) {
		t.Fatal("pin.remove left the local folder or the workdir, or took the cloud's files")
	}
	l.events = nil
	l.ok("pin.add", msg{"name": "u", "path": "Docs/Work"})
	if pin := l.ran("u", "Docs/Work"); pin["error"] != "" || !exists(filepath.Join(local, "a.txt")) {
		t.Fatalf("pin.add again: %v", pin)
	}
	// 9. An empty folder: bisync refuses to go on from an empty listing, so its runs are resyncs until a
	// file is there; one made on the phone then reaches the cloud.
	empty := filepath.Join(root, "Empty")
	os.MkdirAll(empty, 0o755)
	l.events = nil
	l.ok("pin.add", msg{"name": "u", "path": "Empty"})
	if pin := l.ran("u", "Empty"); pin["error"] != "" {
		t.Fatalf("empty, first run: %v", pin)
	}
	if pin := l.pinSync("u", "Empty", nil); pin["error"] != "" || pin["needsResync"] != false {
		t.Fatalf("empty, second run: %v", pin)
	}
	write(t, filepath.Join(data, "shared", "Tendrive", "u", "Empty", "new.txt"), "new", old)
	if pin := l.pinSync("u", "Empty", nil); pin["error"] != "" || read(t, filepath.Join(empty, "new.txt")) != "new" {
		t.Fatalf("empty, a file made on the phone: %v", pin)
	}

	// 10. The 50 % delete limit: a few deletes (2 of 3) go through; many (12 of 14) wait for pin.sync force.
	many := filepath.Join(root, "Many")
	os.MkdirAll(many, 0o755)
	for i := 0; i < 14; i++ {
		write(t, filepath.Join(many, fmt.Sprintf("f%02d.txt", i)), "x", old)
	}
	l.events = nil
	l.ok("pin.add", msg{"name": "u", "path": "Many"})
	if pin := l.ran("u", "Many"); pin["error"] != "" {
		t.Fatalf("many, first run: %v", pin)
	}
	manyLocal := filepath.Join(data, "shared", "Tendrive", "u", "Many")
	os.Remove(filepath.Join(empty, "new.txt")) // Empty now holds 1 file: deleting it is 100 %, 1 file
	if pin := l.pinSync("u", "Empty", nil); pin["error"] != "" || pin["deletes"] != float64(0) || exists(filepath.Join(data, "shared", "Tendrive", "u", "Empty", "new.txt")) {
		t.Fatalf("one delete of one file: %v", pin)
	}
	for i := 0; i < 12; i++ {
		os.Remove(filepath.Join(manyLocal, fmt.Sprintf("f%02d.txt", i)))
	}
	pin = l.pinSync("u", "Many", nil)
	if pin["error"] != "too many deletes" || pin["deletes"] != float64(12) || pin["deletesSide"] != "phone" || !exists(filepath.Join(many, "f00.txt")) {
		t.Fatalf("12 of 14 deleted on the phone: %v", pin)
	}
	if pin := l.pinSync("u", "Many", msg{"force": true}); pin["error"] != "" || pin["deletes"] != float64(0) || exists(filepath.Join(many, "f00.txt")) || !exists(filepath.Join(many, "f13.txt")) {
		t.Fatalf("force: %v", pin)
	}
	os.Remove(filepath.Join(manyLocal, "f12.txt")) // the last two, on the phone: the folder is empty there
	os.Remove(filepath.Join(manyLocal, "f13.txt"))
	if pin := l.pinSync("u", "Many", nil); pin["error"] != "" || exists(filepath.Join(many, "f12.txt")) || exists(filepath.Join(many, "f13.txt")) {
		t.Fatalf("every file deleted on the phone: %v", pin)
	}

	l.ok("remote.delete", msg{"name": "u", "deleteLocal": true})
	if exists(filepath.Join(data, "shared", "Tendrive", "u")) || exists(filepath.Join(data, "bisync", "u")) || !exists(filepath.Join(cloud, "a.txt")) {
		t.Fatal("remote.delete left the offline root or the workdirs, or took the cloud's files")
	}
	p.stop()
	if testing.Verbose() {
		b, _ := os.ReadFile(filepath.Join(data, "logs", "tendrived.log"))
		t.Logf("log:\n%s", b)
	}
}

// The root script takes only plain paths.
func TestBaseScript(t *testing.T) {
	s := baseScript("/accounts/1000/shared/Tendrive")
	for _, want := range []string{`D="/accounts/1000/shared/Tendrive"`, "chgrp 1000_shared", "chmod 2770"} {
		if !strings.Contains(s, want) {
			t.Errorf("script lacks %q:\n%s", want, s)
		}
	}
	for _, bad := range []string{`/a"; rm -rf /`, "/a\n", "/a$(x)"} {
		if s := baseScript(bad); s != "echo fail\n" {
			t.Errorf("%q: %s", bad, s)
		}
	}
	if out, err := exec.Command("sh", "-n", "-c", s).CombinedOutput(); err != nil {
		t.Errorf("sh -n: %v %s", err, out)
	}
}

// Wi-Fi only reads the default interface's type from PPS objects read as text.
func TestOnMobile(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "interfaces"), 0o755)
	set := func(iface, typ string) {
		os.WriteFile(filepath.Join(dir, "status_public"), []byte("@status_public\ndefault_interface::"+iface+"\nip_ok::yes\n"), 0o644)
		os.WriteFile(filepath.Join(dir, "interfaces", iface), []byte("@"+iface+"\nconnected:b:true\ntype::"+typ+"\n"), 0o644)
	}
	if onMobile(dir) {
		t.Fatal("nothing to read: mobile")
	}
	set("msm0", "cellular")
	if !onMobile(dir) {
		t.Fatal("msm0 cellular: not mobile")
	}
	set("bcm0", "wifi")
	if onMobile(dir) {
		t.Fatal("bcm0 wifi: mobile")
	}
	set("../x", "cellular")
	if onMobile(dir) {
		t.Fatal("a path as interface was read")
	}
}

func TestCheckPins(t *testing.T) {
	dir := t.TempDir()
	e := &engine{accounts: map[string]*account{"a": {Enabled: true, pins: []Pin{{Path: "x", Local: dir}}}}}
	e.accounts["a"].pins[0].synced = fingerprint(dir)
	look := func(want bool, what string) {
		t.Helper()
		if got := e.checkPins(); got != want {
			t.Fatalf("%s: made due %v, want %v", what, got, want)
		}
	}
	look(false, "unchanged")
	if err := os.WriteFile(filepath.Join(dir, "f"), []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	look(false, "changed once: waits for it to hold still")
	look(true, "held still")
	look(false, "already due")
	q := &e.accounts["a"].pins[0]
	q.due, q.synced = false, fingerprint(dir) // as runNext leaves it
	q.Running = true
	_ = os.Remove(filepath.Join(dir, "f"))
	look(false, "running")
	look(false, "running")
	q.Running = false
	look(false, "changed")
	look(true, "held still")
}

func TestFMOpen(t *testing.T) {
	nav := t.TempDir()
	const fmID = "sys.perimeterbrowser.gYABgMgpl40MVrFkZvPEXRuQTGE"
	run := filepath.Join(nav, "rundata_"+fmID)
	for _, c := range []struct {
		what, cw, idle, lock, rundata string // rundata "" for none, else its pooled value
		want                          bool
	}{
		{"running, another app in front", "com.zsavajji.voltedomain.x", "not idle", "notLocked", "false", true},
		{"running, minimized", "none", "not idle", "notLocked", "false", true},
		{"just launched, no rundata yet", fmID, "not idle", "notLocked", "", true},
		{"closed", "none", "not idle", "notLocked", "", false},
		{"closed, pooled", "none", "not idle", "notLocked", "true", false},
		{"screen off", fmID, "idle", "screenLocked", "false", false},
		{"screen locked", fmID, "not idle", "screenLocked", "false", false},
	} {
		st := "@state\n[n]curr_window::" + c.cw + "\n[n]fullscreen::0\n[n]idleMode::" + c.idle + "\n[n]isDeviceLocked::" + c.lock + "\n"
		if err := os.WriteFile(filepath.Join(nav, "state"), []byte(st), 0o644); err != nil {
			t.Fatal(err)
		}
		os.Remove(run)
		if c.rundata != "" {
			os.WriteFile(run, []byte("@rundata_"+fmID+"\n[n]pooled:b:"+c.rundata+"\n[n]process_group:n:111452409\n"), 0o644)
		}
		if got := fmOpen(nav); got != c.want {
			t.Fatalf("%s: %v, want %v", c.what, got, c.want)
		}
	}
	if fmOpen(t.TempDir()) {
		t.Fatal("no objects: open")
	}
	os.WriteFile(run, []byte("[n]process_group:n:111452409\n"), 0o644)
	if v := ppsValue(run, "process_group"); v != "111452409" { // a typed attribute
		t.Fatalf("process_group: %q", v)
	}
}

// The File Manager source of a served account follows the cloud when the File Manager opens: a file made
// behind the server's back is not listed (the directory cache), then is, with no pin at all.
func TestLiveSource(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	p := startEngine(t, data, root)
	l := p.connect()
	port := int(l.ok("remote.create", msg{"name": "t", "type": "local", "params": msg{}})["remote"].(map[string]any)["port"].(float64))
	l.serving("t", true)
	secret := l.ok("status", nil)["secret"].(string)
	listed := func() bool {
		code, body := propfind(t, port, secret, "")
		if code != 207 {
			t.Fatalf("PROPFIND: %d %s", code, body)
		}
		return strings.Contains(body, "new.txt")
	}
	if listed() {
		t.Fatal("listed before it exists")
	}
	write(t, filepath.Join(root, "new.txt"), "x", time.Now())
	time.Sleep(2 * fmLook) // the live loop has looked, and the File Manager is closed
	if listed() {
		t.Fatal("listed with the File Manager closed: the directory cache is not in use")
	}
	nav := filepath.Join(data, "nav")
	os.MkdirAll(nav, 0o755)
	os.WriteFile(filepath.Join(nav, "state"), []byte("@state\n[n]curr_window::sys.perimeterbrowser.x\n[n]idleMode::not idle\n[n]isDeviceLocked::notLocked\n"), 0o644)
	for i := 0; !listed(); i++ {
		if i == 40 {
			t.Fatal("not listed 10 s after the File Manager opened")
		}
		time.Sleep(250 * time.Millisecond)
	}
}
