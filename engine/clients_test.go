package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config"
	"github.com/rclone/rclone/fs/config/configfile"
	"github.com/rclone/rclone/fs/config/configmap"
	"github.com/rclone/rclone/lib/oauthutil"
)

// usePKCE: the sign-in of Dropbox and Yandex gets UsePKCE, Box's does not (their Config hands the
// OAuth options out at the first state, with no token yet).
func TestUsePKCE(t *testing.T) {
	usePKCE()
	for typ, want := range map[string]bool{"dropbox": true, "yandex": true, "box": false} {
		ri, err := fs.Find(typ)
		if err != nil {
			t.Fatal(err)
		}
		out, err := ri.Config(context.Background(), "x", configmap.Simple{}, fs.ConfigIn{})
		if err != nil {
			t.Fatal(typ, err)
		}
		opt, ok := out.OAuth.(*oauthutil.Options)
		if !ok || opt.OAuth2Config.UsePKCE != want {
			t.Errorf("%s: UsePKCE want %v, got %+v", typ, want, out.OAuth)
		}
	}
}

// Drive's sign-in gets PKCE and always shows Google's account chooser (its OAuth options come at the
// "oauth" state); Dropbox's does not get the chooser.
func TestDrivePrompt(t *testing.T) {
	usePKCE()
	for typ, want := range map[string]bool{"drive": true, "dropbox": false} {
		ri, err := fs.Find(typ)
		if err != nil {
			t.Fatal(err)
		}
		state := ""
		if typ == "drive" {
			state = "oauth"
		}
		out, err := ri.Config(context.Background(), "x", configmap.Simple{}, fs.ConfigIn{State: state})
		if err != nil {
			t.Fatal(typ, err)
		}
		opt, ok := out.OAuth.(*oauthutil.Options)
		if !ok || !opt.OAuth2Config.UsePKCE {
			t.Fatalf("%s: no PKCE: %+v", typ, out.OAuth)
		}
		u := (&oauth2.Config{Endpoint: oauth2.Endpoint{AuthURL: "https://example.com/auth"}}).AuthCodeURL("s", opt.OAuth2Opts...)
		if got := strings.Contains(u, "prompt=select_account+consent"); got != want {
			t.Errorf("%s: account chooser %v, want %v: %s", typ, got, want, u)
		}
	}
}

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
	set("drive", " user\u200b-id\n", "\ufeffuser-secret ") // a paste's invisible characters go
	if got := chain("drive"); got != "user user-id user-secret" {
		t.Fatalf("cleaned: %q", got)
	}
	set("drive", "HTTP://user-id.apps.googleusercontent.com/", "") // the phone's paste of a link
	if got := chain("drive"); got != "user user-id.apps.googleusercontent.com user-secret" {
		t.Fatalf("scheme dropped: %q", got)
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

// One key per account: an account may have its own client (tendrive_ownkey); the default of the
// service (clients.set) is for the others. create, signin, update and get, and no secret in the log.
func TestOwnKey(t *testing.T) {
	data := t.TempDir()
	p := startEngine(t, data, t.TempDir())
	l := p.connect()
	has := func(name string, want ...string) {
		t.Helper()
		s := section(t, data, name)
		for _, w := range want {
			// "!key = " means no such key at all; otherwise the line "key = value" is there
			bad := !strings.Contains(s, w+"\n")
			if strings.HasPrefix(w, "!") {
				bad = strings.Contains(s, "\n"+strings.TrimSpace(w[1:]))
			}
			if bad {
				t.Fatalf("[%s] and %q:\n%s", name, w, s)
			}
		}
	}
	// signin starts a sign-in again, reads the section while it waits, and cancels.
	signin := func(name string, want ...string) {
		t.Helper()
		id := l.start("remote.signin", msg{"name": name})
		l.event(20*time.Second, func(m msg) bool { return m["ev"] == "signin" })
		has(name, want...)
		l.ok("signin.cancel", nil)
		l.wait(id, 20*time.Second)
	}
	create := func(name string, params msg, want ...string) {
		t.Helper()
		id := l.start("remote.create", msg{"name": name, "type": "drive", "params": params})
		l.event(20*time.Second, func(m msg) bool { return m["ev"] == "signin" })
		has(name, want...)
		l.ok("signin.cancel", nil)
		l.wait(id, 20*time.Second)
	}

	// No default key: an account with its own key is made all the same; one without is not.
	l.fails("no_key", "remote.create", msg{"name": "x", "type": "drive", "params": msg{"client_secret": "only-secret"}})
	create("g1", msg{"client_id": "own1", "client_secret": "own1-secret"},
		"client_id = own1", "client_secret = own1-secret", "tendrive_ownkey = true")

	// With a default: an own id with no secret gets no secret; a secret with no id is ignored.
	l.ok("clients.set", msg{"type": "drive", "id": "def-id", "secret": "def-secret"})
	create("g2", msg{"client_id": "own2"}, "client_id = own2", "!client_secret = ", "tendrive_ownkey = true")
	create("g3", msg{"client_secret": "stray"}, "client_id = def-id", "client_secret = def-secret", "!tendrive_ownkey = ")
	l.fails("bad_request", "remote.create", msg{"name": "g4", "type": "drive", "params": msg{"tendrive_ownkey": "true"}})
	p.stop()

	writeConfText(t, data, append(confText(t, data), "\n[a]\ntype = drive\nclient_id = own-a\nclient_secret = own-a-secret\n"+
		"tendrive_ownkey = true\ntendrive_port = 47811\ntendrive_off = true\n"+
		"\n[b]\ntype = drive\nclient_id = def-id\nclient_secret = def-secret\ntendrive_port = 47812\ntendrive_off = true\n"+
		"\n[c]\ntype = drive\nclient_id = def-id\nclient_secret = def-secret\ntendrive_port = 47813\ntendrive_off = true\n"...))
	p = startEngine(t, data, t.TempDir())
	l = p.connect()
	l.ok("clients.set", msg{"type": "drive", "id": "def-id2", "secret": "def-secret2"})

	// remote.get: the own id is shown, its secret only as saved; the default's key is not shown.
	res := l.ok("remote.get", msg{"name": "a"})
	if pr := res["params"].(map[string]any); pr["client_id"] != "own-a" || pr["client_secret"] != nil || res["ownKey"] != true ||
		fmt.Sprint(res["saved"]) != "[client_secret]" {
		t.Fatalf("get a: %v", res)
	}
	res = l.ok("remote.get", msg{"name": "b"})
	if pr := res["params"].(map[string]any); pr["client_id"] != nil || pr["client_secret"] != nil || res["ownKey"] != false ||
		fmt.Sprint(res["saved"]) != "[]" || strings.Contains(fmt.Sprint(res), "def-") {
		t.Fatalf("get b: %v", res)
	}

	// Signing in again: the own key stays, the default's is renewed.
	signin("a", "client_id = own-a", "client_secret = own-a-secret", "tendrive_ownkey = true")
	signin("b", "client_id = def-id2", "client_secret = def-secret2", "!tendrive_ownkey = ")

	// update: a new id with no secret keeps an own secret; on a default account the default's secret goes.
	l.ok("remote.update", msg{"name": "a", "params": msg{"client_id": "own-a2", "client_secret": ""}})
	has("a", "client_id = own-a2", "client_secret = own-a-secret", "tendrive_ownkey = true")
	l.ok("remote.update", msg{"name": "b", "params": msg{"client_id": "own-b"}})
	has("b", "client_id = own-b", "!client_secret = ", "tendrive_ownkey = true")
	l.ok("remote.update", msg{"name": "b", "params": msg{"client_id": "own-b", "client_secret": "own-b-secret"}})
	has("b", "client_secret = own-b-secret")
	// an empty id on an account with the default key changes nothing; a rename keeps the key
	l.ok("remote.update", msg{"name": "c", "params": msg{"client_id": "", "client_secret": ""}})
	has("c", "client_id = def-id", "client_secret = def-secret", "!tendrive_ownkey = ")
	l.ok("remote.update", msg{"name": "b", "newName": "b2", "params": msg{}})
	has("b2", "client_id = own-b", "client_secret = own-b-secret", "tendrive_ownkey = true")
	if res = l.ok("remote.get", msg{"name": "b2"}); res["ownKey"] != true {
		t.Fatalf("get b2: %v", res)
	}
	l.fails("bad_request", "remote.update", msg{"name": "a", "params": msg{"tendrive_ownkey": "false"}})

	// An empty id drops the key; the default comes at the next sign-in, not before.
	l.ok("remote.update", msg{"name": "a", "params": msg{"client_id": "", "client_secret": ""}})
	has("a", "!client_id = ", "!client_secret = ", "!tendrive_ownkey = ")
	if res = l.ok("remote.get", msg{"name": "a"}); res["ownKey"] != false || fmt.Sprint(res["saved"]) != "[]" {
		t.Fatalf("get a after clearing: %v", res)
	}
	signin("a", "client_id = def-id2", "client_secret = def-secret2", "!tendrive_ownkey = ")
	p.stop()

	b, _ := os.ReadFile(filepath.Join(data, "logs", "tendrived.log"))
	for _, s := range []string{"own1-secret", "own-a-secret", "own-b-secret", "def-secret", "def-secret2", "stray"} {
		if strings.Contains(string(b), s) {
			t.Fatalf("the log has %q", s)
		}
	}
}
