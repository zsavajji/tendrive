package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// iconsFolder makes a root with a folder per name, as app/public/icons.
func iconsFolder(t *testing.T, names ...string) string {
	root := t.TempDir()
	for _, n := range names {
		if err := os.MkdirAll(filepath.Join(root, n), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestDesiredIcon(t *testing.T) {
	root := iconsFolder(t, "drive", "sftp", "tendrive")
	for _, c := range []struct{ typ, choice, want string }{
		{"drive", "service", root + "/drive/"},
		{"sftp", "service", root + "/sftp/"},
		{"drive", "tendrive", root + "/tendrive/"},
		{"sftp", "tendrive", root + "/tendrive/"},
		{"drive", "system", ""},
		{"onedrive", "service", ""}, // no such folder: left alone
		{"local", "service", ""},
		{"drive", "", root + "/drive/"}, // an empty choice is the default, via iconChoice
	} {
		if got := desiredIcon(root, c.typ, iconChoice(c.choice)); got != c.want {
			t.Errorf("%s %q: got %q, want %q", c.typ, c.choice, got, c.want)
		}
	}
	if desiredIcon(t.TempDir(), "drive", "tendrive") != "" {
		t.Error("an icons folder that is missing must leave the record alone")
	}
	if iconChoice("bogus") != "service" || !validIcon("system") || validIcon("") || validIcon("bogus") {
		t.Error("validIcon, iconChoice")
	}
}

func TestApplyIcon(t *testing.T) {
	root, recs := iconsFolder(t, "drive", "tendrive"), t.TempDir()
	e := &engine{iconRoot: root, recordsDir: recs, accounts: map[string]*account{
		"A": {Remote: Remote{Name: "A", Type: "drive", Enabled: true}},
		"B": {Remote: Remote{Name: "B", Type: "drive", Enabled: true}, icon: iconSystem},
		"C": {Remote: Remote{Name: "C", Type: "drive", Enabled: false}},
		"D": {Remote: Remote{Name: "D", Type: "drive", Enabled: true}, icon: iconTendrive},
		"E": {Remote: Remote{Name: "E", Type: "drive", Enabled: true}}, // no record
	}}
	const todtm = "/accounts/1000/appdata/todtm/app/public/icons/"
	body := "name::X\napp_name::sys.cfs.webdav.todtm\nicon_path::" + todtm + "\nonline::true\n"
	for _, n := range []string{"A", "B", "C", "D"} {
		if err := os.WriteFile(filepath.Join(recs, n), []byte(strings.Replace(body, "X", n, 1)), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	read := func(n string) string {
		b, err := os.ReadFile(filepath.Join(recs, n))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	if !e.applyIcon("A") {
		t.Fatal("A: not written")
	}
	if got := recAttr(read("A"), iconAttr); got != root+"/drive/" {
		t.Fatalf("A: icon_path %q", got)
	}
	if !strings.Contains(read("A"), "online::true") || !strings.Contains(read("A"), "name::A") {
		t.Fatalf("A: other attributes lost:\n%s", read("A"))
	}
	if e.applyIcon("A") {
		t.Fatal("A: written again though right")
	}
	// todtm rewrites it (a new line for the attribute): it is undone, once.
	if err := os.WriteFile(filepath.Join(recs, "A"), []byte(read("A")+"icon_path::"+todtm+"\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if !e.applyIcon("A") || recAttr(read("A"), iconAttr) != root+"/drive/" {
		t.Fatalf("A after todtm:\n%s", read("A"))
	}

	e.applyIcons()
	if recAttr(read("B"), iconAttr) != todtm || recAttr(read("C"), iconAttr) != todtm { // system, and disabled: untouched
		t.Fatal("B or C was touched")
	}
	if recAttr(read("D"), iconAttr) != root+"/tendrive/" {
		t.Fatalf("D: %q", recAttr(read("D"), iconAttr))
	}
	if _, err := os.Lstat(filepath.Join(recs, "E")); err == nil {
		t.Fatal("E: a record was made")
	}
	if e.applyIcon("nobody") {
		t.Fatal("an unknown account")
	}
}

func TestIconGuard(t *testing.T) {
	var g iconGuard
	t0 := time.Now()
	for i := 0; i < iconFixes; i++ {
		if g.fixed(t0.Add(time.Duration(i) * time.Second)) {
			t.Fatalf("backed off after %d", i+1)
		}
	}
	if !g.fixed(t0.Add(10 * time.Second)) {
		t.Fatal("no back-off after more than the limit within a minute")
	}
	if g.fixed(t0.Add(10 * time.Minute)) { // slow corrections are fine, and the count started over
		t.Fatal("backed off on a slow one")
	}
}

// remote.update takes icon, remote.get gives it; it is kept in rclone.conf, survives a rename and a restart.
func TestIconField(t *testing.T) {
	data := t.TempDir()
	p := startEngine(t, data, t.TempDir())
	l := p.connect()
	l.ok("remote.create", msg{"name": "t", "type": "local", "params": msg{}})
	if res := l.ok("remote.get", msg{"name": "t"}); res["icon"] != "service" {
		t.Fatalf("default: %v", res)
	}
	for _, bad := range []any{"", "Service", "blackberry", 3, true} {
		l.fails("bad_request", "remote.update", msg{"name": "t", "icon": bad})
	}
	l.ok("remote.update", msg{"name": "t", "icon": "tendrive"})
	if res := l.ok("remote.get", msg{"name": "t"}); res["icon"] != "tendrive" {
		t.Fatalf("tendrive: %v", res)
	}
	if res := l.ok("remote.get", msg{"name": "t"}); strings.Contains(fmt.Sprint(res["params"]), "tendrive_icon") {
		t.Fatalf("the key leaks into params: %v", res)
	}
	if s := section(t, data, "t"); !strings.Contains(s, "tendrive_icon = tendrive") {
		t.Fatalf("not stored:\n%s", s)
	}
	l.ok("remote.update", msg{"name": "t", "newName": "u", "icon": "system"})
	if res := l.ok("remote.get", msg{"name": "u"}); res["icon"] != "system" {
		t.Fatalf("after the rename: %v", res)
	}
	l.ok("remote.update", msg{"name": "u", "params": msg{"copy_links": "true"}}) // no icon: unchanged
	if res := l.ok("remote.get", msg{"name": "u"}); res["icon"] != "system" {
		t.Fatalf("an update without icon changed it: %v", res)
	}
	p.stop()

	p = startEngine(t, data, t.TempDir())
	l = p.connect()
	if res := l.ok("remote.get", msg{"name": "u"}); res["icon"] != "system" {
		t.Fatalf("after a restart: %v", res)
	}
	l.ok("remote.update", msg{"name": "u", "icon": "service"})
	if s := section(t, data, "u"); strings.Contains(s, "tendrive_icon") {
		t.Fatalf("the default is stored:\n%s", s)
	}
	if res := l.ok("remote.get", msg{"name": "u"}); res["icon"] != "service" {
		t.Fatalf("service: %v", res)
	}
	p.stop()
}

// The record's online follows the account's server: false when it does not run, true again when it does, and a
// record that is not there is never made.
func TestApplyOnline(t *testing.T) {
	recs := t.TempDir()
	rec := filepath.Join(recs, "A")
	if err := os.WriteFile(rec, []byte("name::A\nonline::true\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	a := &account{Remote: Remote{Name: "A", Type: "drive", Enabled: true, Serving: true}}
	e := &engine{recordsDir: recs, accounts: map[string]*account{"A": a, "B": {Remote: Remote{Name: "B"}}}}
	online := func() string {
		b, _ := os.ReadFile(rec)
		if !strings.Contains(string(b), "name::A") {
			t.Fatalf("the record lost its name: %q", b)
		}
		return recAttr(string(b), onlineAttr)
	}
	e.applyOnline("A")
	if b, _ := os.ReadFile(rec); string(b) != "name::A\nonline::true\n" {
		t.Fatalf("serving and online already: written anyway: %q", b)
	}
	a.Serving = false
	e.applyOnline("A")
	if online() != "false" {
		t.Fatalf("not serving: online %q", online())
	}
	a.Serving = true
	e.applyOnline("A")
	if online() != "true" {
		t.Fatalf("serving again: online %q", online())
	}
	e.setOnline("A", false) // the engine's stop
	if online() != "false" {
		t.Fatalf("at the stop: online %q", online())
	}
	e.applyOnline("B")
	e.applyOnline("nobody")
	if m, _ := filepath.Glob(filepath.Join(recs, "*")); len(m) != 1 {
		t.Fatalf("a record was made: %v", m)
	}
}
