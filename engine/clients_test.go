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

// The chain: user beats builtin, clearing falls back, and with neither it is rclone's own client.
// This runs on a config of its own in the test process.
func TestClientChain(t *testing.T) {
	config.ClearConfigPassword()
	if err := config.SetConfigPath(filepath.Join(t.TempDir(), "rclone.conf")); err != nil {
		t.Fatal(err)
	}
	configfile.Install()
	defer func(id, secret string) { googleClientID, googleClientSecret = id, secret }(googleClientID, googleClientSecret)
	e := &engine{}
	chain := func(typ string) string {
		id, secret, source := clientFor(typ)
		return fmt.Sprint(source, " ", id, " ", secret)
	}

	if got := chain("drive"); got != "rclone  " {
		t.Fatalf("no client: %q", got)
	}
	googleClientID, googleClientSecret = "built-id", "built-secret"
	if got := chain("drive"); got != "builtin built-id built-secret" {
		t.Fatalf("builtin: %q", got)
	}
	if got := chain("onedrive"); got != "rclone  " { // the built-in client is Google's only
		t.Fatalf("builtin for onedrive: %q", got)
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
		t.Fatalf("user beats builtin: %q", got)
	}
	if got := chain("onedrive"); got != "user od-id " {
		t.Fatalf("user without a secret: %q", got)
	}
	set("drive", "user-id2", "") // the saved secret stays
	if got := chain("drive"); got != "user user-id2 user-secret" {
		t.Fatalf("secret kept: %q", got)
	}
	set("drive", "", "")
	if got := chain("drive"); got != "builtin built-id built-secret" {
		t.Fatalf("cleared falls back to builtin: %q", got)
	}
	if hasValue(clientsSection, "drive_secret") {
		t.Fatal("cleared client kept its secret")
	}
	if _, err := e.clientsSet([]byte(`{"type":"mega","id":"x"}`)); err == nil || err.(*Error).Code != "bad_request" {
		t.Fatalf("unknown type: %v", err)
	}

	// The accounts' presets and the section of the clients are not accounts.
	if p := presets("drive"); p["client_id"] != "built-id" || p["scope"] != "drive" {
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
		if c["type"] != want.typ || c["redirect"] != want.redirect || c["source"] != "rclone" || c["id"] != nil || c["hasSecret"] != nil {
			t.Fatalf("client %d: %v", i, c)
		}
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

	// Cleared: rclone's own client, so the keys go from the account.
	l.ok("clients.set", msg{"type": "drive", "id": ""})
	if c := get()[0].(map[string]any); c["source"] != "rclone" || section(t, data, clientsSection) != "" {
		t.Fatalf("cleared: %v\n%s", c, section(t, data, clientsSection))
	}
	signin = l.start("remote.signin", msg{"name": "d"})
	l.wait(signin, 20*time.Second) // rclone asks about its shared client: a question, not a sign-in
	if s := section(t, data, "d"); strings.Contains(s, "client_id") || strings.Contains(s, "client_secret") {
		t.Fatalf("[d] with rclone's client:\n%s", s)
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
