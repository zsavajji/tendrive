package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// sshServer serves SFTP on addr (password u/p) with a new host key each time.
func sshServer(t *testing.T, addr string) net.Listener {
	t.Helper()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		if c.User() == "u" && string(p) == "p" {
			return nil, nil
		}
		return nil, fmt.Errorf("wrong password")
	}}
	cfg.AddHostKey(signer)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go serveSSH(c, cfg)
		}
	}()
	return ln
}

func serveSSH(c net.Conn, cfg *ssh.ServerConfig) {
	_, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		if nc.ChannelType() != "session" {
			nc.Reject(ssh.UnknownChannelType, "")
			continue
		}
		ch, in, err := nc.Accept()
		if err != nil {
			continue
		}
		go func() {
			for r := range in { // only the sftp subsystem: exec (rclone's shell probes) is refused
				ok := r.Type == "subsystem" && len(r.Payload) > 4 && string(r.Payload[4:]) == "sftp"
				r.Reply(ok, nil)
				if ok {
					go func() {
						if s, err := sftp.NewServer(ch); err == nil {
							s.Serve()
						}
						ch.Close()
					}()
				}
			}
		}()
	}
}

// waitRemote polls status until ok accepts the account s.
func waitRemote(t *testing.T, l *link, what string, ok func(map[string]any) bool) {
	t.Helper()
	for i := 0; ; i++ {
		r := remote(l.ok("status", nil)["remotes"], "s")
		if r != nil && ok(r) {
			return
		}
		if i == 200 {
			t.Fatalf("%s: %v", what, r)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// An SFTP account pins the server's key at its first connection, then refuses another key.
func TestSFTPPin(t *testing.T) {
	data := t.TempDir()
	ln := sshServer(t, "127.0.0.1:0")
	addr := ln.Addr().String()
	pinned := func(what string) {
		t.Helper()
		if s := section(t, data, "s"); !strings.Contains(s, "host_keys = ssh-ed25519 ") || strings.Contains(s, "pin_host_key") {
			t.Fatalf("%s:\n%s", what, s)
		}
	}
	serving := func(r map[string]any) bool { return r["serving"] == true }

	p := startEngine(t, data, t.TempDir())
	l := p.connect()
	l.ok("remote.create", msg{"name": "s", "type": "sftp", "params": msg{"host": "127.0.0.1",
		"port": strconv.Itoa(ln.Addr().(*net.TCPAddr).Port), "user": "u", "pass": "p"}})
	waitRemote(t, l, "a new account", serving)
	pinned("a new account")
	p.stop()

	// An account from 0.1.0.6, without host_keys, pins at its next start.
	writeConfText(t, data, regexp.MustCompile(`(?m)^host_keys = .*\n`).ReplaceAll(confText(t, data), nil))
	p = startEngine(t, data, t.TempDir())
	waitRemote(t, p.connect(), "an old account", serving)
	pinned("an old account")
	p.stop()

	// Another key on the same address is refused.
	ln.Close()
	sshServer(t, addr)
	p = startEngine(t, data, t.TempDir())
	waitRemote(t, p.connect(), "another server key", func(r map[string]any) bool {
		return r["serving"] == false && strings.Contains(fmt.Sprint(r["error"]), "host key mismatch")
	})
}

// remote.update of an SFTP account: a password is kept obscured and never given back, and a new
// host or port pins its server again.
func TestSFTPUpdate(t *testing.T) {
	data := t.TempDir()
	ln := sshServer(t, "127.0.0.1:0")
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	serving := func(r map[string]any) bool { return r["serving"] == true }

	p := startEngine(t, data, t.TempDir())
	l := p.connect()
	l.ok("remote.create", msg{"name": "s", "type": "sftp", "params": msg{"host": "127.0.0.1", "port": port, "user": "u", "pass": "p"}})
	waitRemote(t, l, "a new account", serving)
	before := regexp.MustCompile(`(?m)^pass = .*$`).FindString(section(t, data, "s"))

	l.ok("remote.update", msg{"name": "s", "params": msg{"pass": "p"}})
	waitRemote(t, l, "a new password", serving)
	s := section(t, data, "s")
	if now := regexp.MustCompile(`(?m)^pass = .*$`).FindString(s); now == "" || now == before || now == "pass = p" {
		t.Fatalf("pass %q (was %q):\n%s", now, before, s)
	}
	res := l.ok("remote.get", msg{"name": "s"})
	params := res["params"].(map[string]any)
	if fmt.Sprint(res["saved"]) != "[pass]" || params["pass"] != nil || params["host"] != "127.0.0.1" || params["port"] != port || params["user"] != "u" {
		t.Fatalf("get: %v", res)
	}

	// The same host again keeps the pinned key; a new host name pins again.
	l.ok("remote.update", msg{"name": "s", "params": msg{"host": "127.0.0.1"}})
	waitRemote(t, l, "the same host", serving)
	l.ok("remote.update", msg{"name": "s", "params": msg{"host": "localhost"}})
	waitRemote(t, l, "a new host", serving)
	if s := section(t, data, "s"); !strings.Contains(s, "host_keys = ssh-ed25519 ") || strings.Contains(s, "pin_host_key") || !strings.Contains(s, "host = localhost") {
		t.Fatalf("a new host:\n%s", s)
	}
	// A server with another key on another port: only a pin made again lets it through.
	ln2 := sshServer(t, "127.0.0.1:0")
	l.ok("remote.update", msg{"name": "s", "params": msg{"port": strconv.Itoa(ln2.Addr().(*net.TCPAddr).Port)}})
	waitRemote(t, l, "a new port", serving)
	if s := section(t, data, "s"); !strings.Contains(s, "host_keys = ssh-ed25519 ") || strings.Contains(s, "pin_host_key") {
		t.Fatalf("a new port:\n%s", s)
	}
}

// remote.get gives an SFTP account's pinned host key as a fingerprint (what ssh-keygen -l shows), and
// remote.about asks the server for its disk (statvfs).
func TestSFTPAboutAndHostKey(t *testing.T) {
	data := t.TempDir()
	ln := sshServer(t, "127.0.0.1:0")
	p := startEngine(t, data, t.TempDir())
	l := p.connect()
	l.ok("remote.create", msg{"name": "s", "type": "sftp", "params": msg{"host": "127.0.0.1",
		"port": strconv.Itoa(ln.Addr().(*net.TCPAddr).Port), "user": "u", "pass": "p"}})
	waitRemote(t, l, "a new account", func(r map[string]any) bool { return r["serving"] == true })
	key, _ := l.ok("remote.get", msg{"name": "s"})["hostKey"].(string)
	if !regexp.MustCompile(`^ssh-ed25519 SHA256:[A-Za-z0-9+/]{43}$`).MatchString(key) {
		t.Fatalf("hostKey %q", key)
	}
	// host_keys is the engine's, not a param.
	if _, ok := l.ok("remote.get", msg{"name": "s"})["params"].(map[string]any)["host_keys"]; ok {
		t.Fatal("host_keys in params")
	}
	// The test server (pkg/sftp's) answers the statvfs@openssh.com extension, which rclone's sftp About
	// uses first (df over exec is its fallback), so it reports the test host's disk. A real OpenSSH
	// server does the same; one with neither gets an error ("rclone") or supported:false.
	res := l.ok("remote.about", msg{"name": "s"})
	if total, _ := res["total"].(float64); res["supported"] != true || total <= 0 {
		t.Fatalf("about: %v", res)
	}
	if l.ok("status", nil)["remotes"] == nil { // the engine still answers
		t.Fatal("status")
	}
}
