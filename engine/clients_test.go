package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rclone/rclone/fs/config"
	"github.com/rclone/rclone/fs/config/configfile"
)

// The chain: the user's own key wins, clearing it leaves none.
// This runs on a config of its own in the test process.
func TestClientChain(t *testing.T) {
	config.ClearConfigPassword()
	if err := config.SetConfigPath(filepath.Join(t.TempDir(), "rclone.conf")); err != nil {
		t.Fatal(err)
	}
	configfile.Install()
	e := &engine{}
	chain := func(typ string) string {
		id, secret, source := clientFor(typ)
		return fmt.Sprint(source, " ", id, " ", secret)
	}

	if got := chain("drive"); got != "none  " {
		t.Fatalf("no client: %q", got)
	}
	if got := chain("onedrive"); got != "none  " {
		t.Fatalf("no client for onedrive: %q", got)
	}
	set := func(typ, id, secret string) {
		t.Helper()
		if _, err := e.clientsSet([]byte(fmt.Sprintf(`{"type":%q,"id":%q,"secret":%q}`, typ, id, secret))); err != nil {
			t.Fatal(err)
		}
	}
	set("drive", "user-id", "user-secret")
	set("onedrive", "od-id", "")
	if got := chain("drive"); got != "user user-id user-secret" {
		t.Fatalf("user: %q", got)
	}
	if got := chain("onedrive"); got != "user od-id " {
		t.Fatalf("user without a secret: %q", got)
	}
	set("drive", "user-id2", "") // the saved secret stays
	if got := chain("drive"); got != "user user-id2 user-secret" {
		t.Fatalf("secret kept: %q", got)
	}
	set("drive", "", "")
	if got := chain("drive"); got != "none  " {
		t.Fatalf("cleared is none: %q", got)
	}
	if hasValue(clientsSection, "drive_secret") {
		t.Fatal("cleared client kept its secret")
	}
	if _, err := e.clientsSet([]byte(`{"type":"mega","id":"x"}`)); err == nil || err.(*Error).Code != "bad_request" {
		t.Fatalf("unknown type: %v", err)
	}

	// The accounts' presets and the section of the clients are not accounts.
	if p := presets("drive"); p["client_id"] != nil || p["scope"] != "drive" {
		t.Fatalf("presets: %v", p)
	}
	if p := presets("onedrive"); p["client_id"] != "od-id" || p["client_secret"] != nil {
		t.Fatalf("presets onedrive: %v", p)
	}
	if p := presets("box"); len(p) != 0 {
		t.Fatalf("presets box: %v", p)
	}
	if nameRe.MatchString(clientsSection) {
		t.Fatal("the clients section would be taken for an account")
	}
}

// clients.get and clients.set over the link: no secret ever comes back, the keys survive a restart,
// a new account takes the client, and "Sign in again" rewrites it.
func TestClients(t *testing.T) {
	data := t.TempDir()
	p := startEngine(t, data, t.TempDir())
	l := p.connect()

	get := func() []any { return l.ok("clients.get", nil)["clients"].([]any) }
	list := get()
	if len(list) != 5 {
		t.Fatalf("clients: %v", list)
	}
	for i, want := range []struct{ typ, redirect string }{
		{"drive", "http://127.0.0.1:53682/"}, {"onedrive", "http://localhost:53682/"}, {"dropbox", "http://localhost:53682/"},
		{"box", "http://127.0.0.1:53682/"}, {"yandex", "http://127.0.0.1:53682/"},
	} {
		c := list[i].(map[string]any)
		if c["type"] != want.typ || c["redirect"] != want.redirect || c["source"] != "none" || c["id"] != nil || c["hasSecret"] != nil {
			t.Fatalf("client %d: %v", i, c)
		}
	}
	l.fails("no_key", "remote.create", msg{"name": "g0", "type": "drive", "params": msg{}}) // no key, no account
	if section(t, data, "g0") != "" {
		t.Fatal("a create with no key left a section")
	}
	l.fails("bad_request", "clients.set", msg{"type": "mega", "id": "x", "secret": "y"})
	l.fails("bad_request", "clients.set", msg{"id": "x"})

	const secret = "S3cr3t-Value"
	res := l.ok("clients.set", msg{"type": "drive", "id": "my-id", "secret": secret})
	if c := res["clients"].([]any)[0].(map[string]any); c["source"] != "user" || c["id"] != "my-id" || c["hasSecret"] != true {
		t.Fatalf("after set: %v", c)
	}
	if strings.Contains(fmt.Sprint(res, get()), secret) {
		t.Fatal("clients.get gave the secret")
	}
	s := section(t, data, clientsSection)
	if !strings.Contains(s, "drive_id = my-id\n") || !strings.Contains(s, "drive_secret = ") || strings.Contains(s, secret) {
		t.Fatalf("[%s]:\n%s", clientsSection, s)
	}
	// An empty secret keeps the saved one; the section is not an account.
	l.ok("clients.set", msg{"type": "drive", "id": "my-id2", "secret": ""})
	if c := get()[0].(map[string]any); c["id"] != "my-id2" || c["hasSecret"] != true {
		t.Fatalf("secret kept: %v", c)
	}
	if rs := l.ok("status", nil)["remotes"].([]any); len(rs) != 0 {
		t.Fatalf("the clients section is an account: %v", rs)
	}
	l.ok("remote.order", msg{"names": []string{}})

	// A new Drive account takes the client; with it set there is no question, straight to sign-in.
	create := l.start("remote.create", msg{"name": "g", "type": "drive", "params": msg{}})
	l.event(20*time.Second, func(m msg) bool { return m["ev"] == "signin" })
	if s := section(t, data, "g"); !strings.Contains(s, "client_id = my-id2\n") || !strings.Contains(s, "client_secret = "+secret+"\n") {
		t.Fatalf("[g] of a new account:\n%s", s)
	}
	l.ok("signin.cancel", nil)
	l.wait(create, 20*time.Second)
	p.stop()

	// An account made before (a Drive account of an old client), and the keys after a restart.
	writeConfText(t, data, append(confText(t, data), "\n[d]\ntype = drive\nclient_id = old-id\nclient_secret = old\ntendrive_port = 47813\ntendrive_off = true\n"...))
	p = startEngine(t, data, t.TempDir())
	l = p.connect()
	if c := get()[0].(map[string]any); c["source"] != "user" || c["id"] != "my-id2" {
		t.Fatalf("after a restart: %v", c)
	}
	l.ok("clients.set", msg{"type": "drive", "id": "newer-id", "secret": "newer-secret"})
	signin := l.start("remote.signin", msg{"name": "d"})
	l.event(20*time.Second, func(m msg) bool { return m["ev"] == "signin" })
	if s := section(t, data, "d"); !strings.Contains(s, "client_id = newer-id\n") || !strings.Contains(s, "client_secret = newer-secret\n") {
		t.Fatalf("[d] after signing in again:\n%s", s)
	}
	l.ok("signin.cancel", nil)
	l.wait(signin, 20*time.Second)

	// Cleared: no key, so no sign-in again; the account is left as it was.
	l.ok("clients.set", msg{"type": "drive", "id": ""})
	if c := get()[0].(map[string]any); c["source"] != "none" || section(t, data, clientsSection) != "" {
		t.Fatalf("cleared: %v\n%s", c, section(t, data, clientsSection))
	}
	l.fails("no_key", "remote.signin", msg{"name": "d"})
	if s := section(t, data, "d"); !strings.Contains(s, "client_id = newer-id\n") {
		t.Fatalf("[d] after a refused sign-in:\n%s", s)
	}
	p.stop()
	if b, _ := os.ReadFile(filepath.Join(data, "logs", "tendrived.log")); strings.Contains(string(b), secret) {
		t.Fatal("the log has the secret")
	}
}

// The browser's return to the sign-in server gets the whole result page, which sends the user back
// to Tendrive (config_template, and oauth-reply.patch: the server used to close before the reply).
func TestSigninPage(t *testing.T) {
	data := t.TempDir()
	p := startEngine(t, data, t.TempDir())
	l := p.connect()
	l.ok("clients.set", msg{"type": "drive", "id": "my-id", "secret": "my-secret"}) // no question
	create := l.start("remote.create", msg{"name": "g", "type": "drive", "params": msg{}})
	ev := l.event(20*time.Second, func(m msg) bool { return m["ev"] == "signin" })
	state := strings.TrimPrefix(ev["url"].(string), "http://127.0.0.1:53682/auth?state=")
	resp, err := http.Get("http://127.0.0.1:53682/?code=fake&state=" + url.QueryEscape(state))
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || resp.StatusCode != 200 || !strings.Contains(string(body), "Signed in") || !strings.Contains(string(body), "go back to Tendrive.") {
		t.Fatalf("result page: %d %v\n%s", resp.StatusCode, err, body)
	}
	l.wait(create, 60*time.Second) // the fake code fails at Google (or offline): no account
	if s := confText(t, data); strings.Contains(string(s), "config_template") {
		t.Fatalf("config_template kept in rclone.conf:\n%s", s)
	}
}
