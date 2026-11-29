package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rclone/rclone/fs"
)

// remote.get and remote.update on local accounts: a rename keeps the port and serves again, and
// the refusals leave the account as it was.
func TestUpdate(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	p := startEngine(t, data, root)
	l := p.connect()
	secret := l.ok("status", nil)["secret"].(string)

	port := int(l.ok("remote.create", msg{"name": "t", "type": "local", "params": msg{}})["remote"].(map[string]any)["port"].(float64))
	l.serving("t", true)
	l.ok("remote.create", msg{"name": "v", "type": "local", "params": msg{}})

	// get: the params, none of the engine's keys.
	l.fails("not_found", "remote.get", msg{"name": "nobody"})
	if res := l.ok("remote.get", msg{"name": "t"}); fmt.Sprint(res["params"]) != "map[]" || fmt.Sprint(res["saved"]) != "[]" || res["name"] != "t" {
		t.Fatalf("get: %v", res)
	}

	// The refusals.
	l.fails("not_found", "remote.update", msg{"name": "nobody", "newName": "x"})
	l.fails("exists", "remote.update", msg{"name": "t", "newName": "v"})
	l.fails("bad_name", "remote.update", msg{"name": "t", "newName": "bad name"})
	for _, k := range []string{"token", "type", "key_pem", "host_keys", "pin_host_key", "tendrive_port", "config_x"} {
		l.fails("bad_request", "remote.update", msg{"name": "t", "params": msg{k: "x"}})
	}
	l.fails("bad_request", "remote.update", msg{"name": "t", "params": msg{"nonsense": "x"}})
	l.fails("bad_request", "remote.update", msg{"name": "t", "params": msg{"key_file": "x"}}) // sftp only
	l.fails("bad_request", "remote.update", msg{"name": "t", "params": "x"})
	if s := section(t, data, "t"); strings.Contains(s, "nonsense") {
		t.Fatalf("a refused update changed the account:\n%s", s)
	}

	// Params alone: set, then cleared with "". The account serves again.
	l.ok("remote.update", msg{"name": "t", "params": msg{"copy_links": "true"}})
	if res := l.ok("remote.get", msg{"name": "t"}); fmt.Sprint(res["params"]) != "map[copy_links:true]" {
		t.Fatalf("get after update: %v", res)
	}
	l.serving("t", true)
	l.ok("remote.update", msg{"name": "t", "newName": "t", "params": msg{"copy_links": ""}})
	if s := section(t, data, "t"); strings.Contains(s, "copy_links") {
		t.Fatalf("cleared param kept:\n%s", s)
	}
	l.serving("t", true)

	// A rename: same port, serving again, the old section gone.
	res := l.ok("remote.update", msg{"name": "t", "newName": "u", "params": msg{"copy_links": "true"}})
	if res["name"] != "u" || res["type"] != "local" || res["port"] != float64(port) || res["enabled"] != true {
		t.Fatalf("rename: %v", res)
	}
	l.serving("u", true)
	if code, body := propfind(t, port, secret, ""); code != 207 || body == "" {
		t.Fatalf("PROPFIND after the rename: %d", code)
	}
	if s := section(t, data, "t"); s != "" {
		t.Fatalf("old section kept:\n%s", s)
	}
	if s := section(t, data, "u"); !strings.Contains(s, "copy_links = true") || !strings.Contains(s, "tendrive_port = ") || !strings.Contains(s, "type = local") {
		t.Fatalf("new section:\n%s", s)
	}
	if r := remote(l.ok("status", nil)["remotes"], "t"); r != nil {
		t.Fatalf("status still lists t: %v", r)
	}
	l.fails("not_found", "remote.get", msg{"name": "t"})
	l.ok("remote.update", msg{"name": "u", "newName": "t"}) // the old name is free again
	l.serving("t", true)
	p.stop()
}

// names lists the accounts of a remotes list, in the order given.
func names(list any) string {
	var out []string
	for _, r := range list.([]any) {
		out = append(out, r.(map[string]any)["name"].(string))
	}
	return strings.Join(out, ",")
}

// remote.order: the order is kept in rclone.conf, survives a restart and a rename, and a new
// account comes last.
func TestOrder(t *testing.T) {
	data := t.TempDir()
	p := startEngine(t, data, t.TempDir())
	l := p.connect()
	for _, n := range []string{"a", "b", "c"} {
		l.ok("remote.create", msg{"name": n, "type": "local", "params": msg{}})
	}
	if got := names(l.ok("status", nil)["remotes"]); got != "a,b,c" {
		t.Fatalf("created: %s", got)
	}

	for _, bad := range [][]string{{"c", "a"}, {"c", "a", "a"}, {"c", "a", "x"}, {"a", "b", "c", "d"}, nil} {
		l.fails("bad_request", "remote.order", msg{"names": bad})
	}
	l.fails("bad_request", "remote.order", msg{"names": "a"})
	if got := names(l.ok("status", nil)["remotes"]); got != "a,b,c" {
		t.Fatalf("a refused order changed the list: %s", got)
	}

	if got := names(l.ok("remote.order", msg{"names": []string{"c", "a", "b"}})["remotes"]); got != "c,a,b" {
		t.Fatalf("reply: %s", got)
	}
	if got := names(l.ok("status", nil)["remotes"]); got != "c,a,b" {
		t.Fatalf("status: %s", got)
	}
	if s := section(t, data, "c"); !strings.Contains(s, "tendrive_order = 0") {
		t.Fatalf("c:\n%s", s)
	}
	p.stop()

	p = startEngine(t, data, t.TempDir())
	l = p.connect()
	if got := names(l.ok("status", nil)["remotes"]); got != "c,a,b" {
		t.Fatalf("after a restart: %s", got)
	}
	l.ok("remote.create", msg{"name": "d", "type": "local", "params": msg{}})
	if got := names(l.ok("status", nil)["remotes"]); got != "c,a,b,d" {
		t.Fatalf("new account: %s", got)
	}
	l.ok("remote.update", msg{"name": "a", "newName": "z"})
	if got := names(l.ok("status", nil)["remotes"]); got != "c,z,b,d" {
		t.Fatalf("after a rename: %s", got)
	}
	if s := section(t, data, "z"); !strings.Contains(s, "tendrive_order = 1") {
		t.Fatalf("z:\n%s", s)
	}
	p.stop()
}

// autoAnswer: the questions the engine answers itself, and none with advanced setup.
func TestAutoAnswer(t *testing.T) {
	for _, c := range []struct {
		typ, name, def, want string
		advanced, ok         bool
	}{
		{"onedrive", "config_type", "onedrive", "onedrive", false, true},
		{"onedrive", "config_driveid", "b!abc", "b!abc", false, true},
		{"onedrive", "config_driveid", "", "", false, false},
		{"onedrive", "config_drive_ok", "true", "true", false, true},
		{"drive", "config_change_team_drive", "false", "false", false, true},
		{"drive", "config_team_drive", "x", "", false, false},
		{"dropbox", "config_type", "onedrive", "", false, false},
		{"onedrive", "config_site", "x", "", false, false},
		{"onedrive", "config_type", "onedrive", "", true, false},
		{"onedrive", "config_driveid", "b!abc", "", true, false},
		{"drive", "config_change_team_drive", "false", "", true, false},
	} {
		got, ok := autoAnswer(c.typ, c.name, c.def, nil, c.advanced)
		if got != c.want || ok != c.ok {
			t.Errorf("autoAnswer(%q, %q, %q, %v) = %q, %v; want %q, %v", c.typ, c.name, c.def, c.advanced, got, ok, c.want, c.ok)
		}
	}
}

// The drive list rclone gave on the Q10: internal containers first, the user's OneDrive last.
func TestAutoAnswerDrive(t *testing.T) {
	choices := fs.OptionExamples{
		{Value: "43FDE1D5C4B94F4A", Help: "Bundles_b896e2bb7ca3447691823a4"},
		{Value: "b!3nD8j3FC", Help: "AEEE102E-CFF8-4E2A-89C6-03841FF"},
		{Value: "b!3nD8j3FD", Help: "ODCMetadataArchive (personal)"},
		{Value: "43FDE1D5C4B94F4B", Help: "OneDrive (personal)"},
	}
	if got, ok := autoAnswer("onedrive", "config_driveid", "43FDE1D5C4B94F4A", choices, false); got != "43FDE1D5C4B94F4B" || !ok {
		t.Fatalf("drive: %q %v", got, ok)
	}
	if got, ok := autoAnswer("onedrive", "config_driveid", "b!x", choices[:2], false); got != "b!x" || !ok {
		t.Fatalf("no OneDrive row, the default: %q %v", got, ok)
	}
}

// The names the File Manager keeps for its own cloud services are refused, on create and on rename.
func TestReservedNames(t *testing.T) {
	data := t.TempDir()
	p := startEngine(t, data, t.TempDir())
	l := p.connect()
	l.fails("bad_name", "remote.create", msg{"name": "OneDrive", "type": "local", "params": msg{}})
	l.fails("bad_name", "remote.create", msg{"name": "dropbox", "type": "local", "params": msg{}})
	l.fails("bad_name", "remote.create", msg{"name": "OneDrive-TD", "type": "local", "params": msg{}}) // seen on the Q10
	l.ok("remote.create", msg{"name": "MyOneDrive", "type": "local", "params": msg{}})                 // contains it: mounted
	l.fails("bad_name", "remote.update", msg{"name": "MyOneDrive", "newName": "Box"})
	l.fails("bad_name", "remote.update", msg{"name": "MyOneDrive", "newName": "boxes2"})
}
