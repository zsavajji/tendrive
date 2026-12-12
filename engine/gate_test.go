package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The gate itself: a waiter leaves when its request is cancelled, and wakes when a slot frees or
// the limit grows.
func TestGate(t *testing.T) {
	g := &gate{limit: 1, wake: make(chan struct{})}
	req := func(ctx context.Context) *http.Request { return httptest.NewRequestWithContext(ctx, "GET", "/x", nil) }
	if !g.acquire(req(context.Background())) {
		t.Fatal("first acquire")
	}
	wait := func(ctx context.Context) chan bool {
		c := make(chan bool, 1)
		go func() { c <- g.acquire(req(ctx)) }()
		return c
	}
	expect := func(c chan bool, want bool, what string) {
		t.Helper()
		select {
		case got := <-c:
			if got != want {
				t.Fatalf("%s: %v", what, got)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("%s: no answer", what)
		}
	}
	none := func(c chan bool, what string) {
		t.Helper()
		select {
		case <-c:
			t.Fatalf("%s: went through", what)
		case <-time.After(500 * time.Millisecond):
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	c := wait(ctx)
	none(c, "waiting at the limit")
	cancel()
	expect(c, false, "cancelled while waiting")
	if g.active != 1 {
		t.Fatalf("active %d after a cancelled wait", g.active)
	}

	c = wait(context.Background())
	none(c, "waiting at the limit")
	g.setLimit(2)
	expect(c, true, "limit raised")
	c = wait(context.Background())
	none(c, "waiting at the new limit")
	g.release()
	expect(c, true, "slot freed")
}

// The gate through a real account's WebDAV server: two GETs of a file at limit 1, a PUT, and the
// methods that are never held. The first transfer is held by not reading it (32 MiB do not fit
// the socket buffers), the engine runs as a process, so the checks are from outside.
func TestTransferGate(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(root, "big.bin"), make([]byte, 32<<20), 0o644)
	os.WriteFile(filepath.Join(root, "small.txt"), []byte("hi"), 0o644)
	p := startEngine(t, data, root)
	l := p.connect()
	if got := l.ok("settings.get", nil)["maxTransfers"]; got != float64(2) {
		t.Fatalf("default: %v", got)
	}
	l.ok("remote.create", msg{"name": "t", "type": "local", "params": msg{}})
	l.serving("t", true)
	secret := l.ok("status", nil)["secret"].(string)
	l.ok("settings.set", msg{"maxTransfers": 1})

	type result struct {
		resp *http.Response
		err  error
	}
	do := func(ctx context.Context, method, path string, body io.Reader) chan result {
		c := make(chan result, 1)
		go func() {
			req, _ := http.NewRequestWithContext(ctx, method, fmt.Sprintf("http://127.0.0.1:%d/%s", firstPort, path), body)
			req.SetBasicAuth("u", secret)
			resp, err := http.DefaultClient.Do(req)
			c <- result{resp, err}
		}()
		return c
	}
	got := func(c chan result, what string) *http.Response {
		t.Helper()
		select {
		case r := <-c:
			if r.err != nil {
				t.Fatalf("%s: %v", what, r.err)
			}
			return r.resp
		case <-time.After(10 * time.Second):
			t.Fatalf("%s: no answer", what)
			return nil
		}
	}
	waits := func(c chan result, what string) {
		t.Helper()
		select {
		case r := <-c:
			t.Fatalf("%s: answered (%v) while the limit is full", what, r.err)
		case <-time.After(1500 * time.Millisecond):
		}
	}
	// quick checks that a held transfer does not delay the rest of the server.
	free := func(method, path string, want int) {
		t.Helper()
		resp := got(do(context.Background(), method, path, nil), method+" "+path)
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s %s: %d, want %d", method, path, resp.StatusCode, want)
		}
	}
	bg := context.Background()

	a := got(do(bg, "GET", "big.bin", nil), "first GET")
	if _, err := io.ReadFull(a.Body, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	ctxB, cancelB := context.WithCancel(bg)
	b := do(ctxB, "GET", "big.bin", nil)
	waits(b, "second GET")
	// Not held: listings, a directory's GET, HEAD, and OPTIONS.
	free("PROPFIND", "", 207)
	free("GET", "", 200)
	free("HEAD", "big.bin", 200)
	free("OPTIONS", "", 200)
	// A bigger limit lets the waiting one through, with the first still held.
	l.ok("settings.set", msg{"maxTransfers": 2})
	rb := got(b, "second GET after the limit grew")
	if _, err := io.ReadFull(rb.Body, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	cancelB()
	rb.Body.Close()

	// Back at 1, a PUT waits for the first transfer, and a GET that leaves while waiting frees nothing.
	l.ok("settings.set", msg{"maxTransfers": 1})
	put := do(bg, "PUT", "new.txt", strings.NewReader("hello"))
	waits(put, "PUT")
	ctxC, cancelC := context.WithCancel(bg)
	c := do(ctxC, "GET", "small.txt", nil)
	waits(c, "third GET")
	cancelC()
	if r := <-c; r.err == nil {
		t.Fatal("a cancelled GET got an answer")
	}
	a.Body.Close() // the first transfer ends: the PUT goes
	resp := got(put, "PUT after the first ended")
	resp.Body.Close()
	if resp.StatusCode != 201 {
		t.Fatalf("PUT: %d", resp.StatusCode)
	}
	resp = got(do(bg, "GET", "small.txt", nil), "GET after everything ended")
	if b, _ := io.ReadAll(resp.Body); string(b) != "hi" {
		t.Fatalf("small.txt: %q", b)
	}
	resp.Body.Close()

	// Bad values; nothing changed.
	for _, f := range []msg{{}, {"maxTransfers": 0}, {"maxTransfers": 9}, {"maxTransfers": -1}, {"maxTransfers": "3"}, {"maxTransfers": 1.5}, {"syncMinutes": 0}, {"syncMinutes": 45}, {"syncMinutes": "60"}, {"maxTransfers": 2, "syncMinutes": 45}, {"wifiOnly": "yes"}, {"wifiOnly": 1}, {"syncOnChange": "no"}, {"liveSync": 1}, {"conflictMode": "newer"}, {"conflictMode": 1}} {
		l.fails("bad_request", "settings.set", f)
	}
	if got := l.ok("settings.get", nil)["maxTransfers"]; got != float64(1) {
		t.Fatalf("after bad values: %v", got)
	}
	if s := section(t, data, settingsSection); s != "[tendrive.settings]\nmax_transfers = 1\n\n" && s != "[tendrive.settings]\nmax_transfers = 1\n" {
		t.Fatalf("[%s]: %q", settingsSection, s)
	}
	if rs := l.ok("status", nil)["remotes"].([]any); len(rs) != 1 {
		t.Fatalf("the settings section is an account: %v", rs)
	}

	// The sync interval alone leaves the limit; both survive a restart.
	if got := l.ok("settings.get", nil)["syncMinutes"]; got != float64(60) {
		t.Fatalf("default syncMinutes: %v", got)
	}
	if got := l.ok("settings.set", msg{"syncMinutes": 15}); got["syncMinutes"] != float64(15) || got["maxTransfers"] != float64(1) {
		t.Fatalf("syncMinutes alone: %v", got)
	}
	l.ok("settings.set", msg{"maxTransfers": 8})
	if got := l.ok("settings.set", msg{"wifiOnly": true}); got["wifiOnly"] != true || got["syncMinutes"] != float64(15) {
		t.Fatalf("wifiOnly alone: %v", got)
	}
	if got := l.ok("settings.get", nil); got["syncOnChange"] != true || got["liveSync"] != true || got["conflictMode"] != "ask" {
		t.Fatalf("defaults: %v", got)
	}
	l.ok("settings.set", msg{"syncOnChange": false, "liveSync": false, "conflictMode": "local"})
	p.stop()
	p = startEngine(t, data, root)
	l = p.connect()
	if got := l.ok("settings.get", nil); got["maxTransfers"] != float64(8) || got["syncMinutes"] != float64(15) || got["wifiOnly"] != true ||
		got["syncOnChange"] != false || got["liveSync"] != false || got["conflictMode"] != "local" {
		t.Fatalf("after restart: %v", got)
	}
}
