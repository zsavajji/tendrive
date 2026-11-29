package main

import (
	"bytes"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const passphrase = "correct horse battery"

// encryptedOnDisk checks rclone.conf holds the marker and none of its content in the clear.
func encryptedOnDisk(t *testing.T, data string, clear ...string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(data, "rclone.conf"))
	if err != nil {
		t.Fatal(err)
	}
	if !isEncrypted(b) || !bytes.Contains(b, []byte("\nRCLONE_ENCRYPT_V0:\n")) {
		t.Fatalf("rclone.conf is not encrypted:\n%.200s", b)
	}
	for _, s := range append(clear, "type = ", "tendrive_port", "[") {
		if bytes.Contains(b[bytes.Index(b, []byte(confMarker)):], []byte(s)) {
			t.Fatalf("rclone.conf has %q in the clear", s)
		}
	}
	if fi, _ := os.Stat(filepath.Join(data, "rclone.conf")); fi.Mode().Perm() != 0o600 {
		t.Fatalf("rclone.conf mode %v", fi.Mode())
	}
}

// The file is encrypted from the first account on, with a device key made at the first start.
func TestVaultDevice(t *testing.T) {
	data := t.TempDir()
	silent := t.TempDir()
	p := startEngine(t, data, silent)
	l := p.connect()
	if h := l.ok("vault.get", nil); h["mode"] != "device" || h["locked"] != false {
		t.Fatalf("vault.get: %v", h)
	}
	l.ok("remote.create", msg{"name": "s", "type": "sftp", "params": msg{"host": "127.0.0.1", "port": "1", "user": "plainuser", "pass": "plainpw"}})
	l.ok("clients.set", msg{"type": "box", "id": "boxid", "secret": "boxsecret"})
	p.stop()

	encryptedOnDisk(t, data, "plainpw", "plainuser", "boxsecret", "boxid")
	key, err := os.ReadFile(filepath.Join(data, keyFile))
	if err != nil || len(key) != 32 {
		t.Fatalf("vault.key: %d bytes, %v", len(key), err)
	}
	if fi, _ := os.Stat(filepath.Join(data, keyFile)); fi.Mode().Perm() != 0o600 {
		t.Fatalf("vault.key mode %v", fi.Mode())
	}
	if s := section(t, data, "s"); !strings.Contains(s, "user = plainuser") || strings.Contains(s, "plainpw") {
		t.Fatalf("[s]:\n%s", s)
	}
	if _, err := os.Stat(filepath.Join(data, saltFile)); err == nil {
		t.Fatal("a salt in device mode")
	}

	// A restart reads it with the same key; the plain form of `tendrived rclone` reads it too.
	p = startEngine(t, data, silent)
	if rs := p.connect().ok("status", nil)["remotes"].([]any); remote(rs, "s") == nil {
		t.Fatalf("after a restart: %v", rs)
	}
	p.stop()
	cmd := exec.Command(os.Args[0], "rclone", "config", "dump", "--config", filepath.Join(data, "rclone.conf"))
	cmd.Env = append(os.Environ(), "TENDRIVE_TEST_ENGINE=1")
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), `"s"`) {
		t.Fatalf("tendrived rclone config dump: %v\n%s", err, out)
	}
}

// A plain rclone.conf (0.1.0.6 and 0.1.0.7) is encrypted at the first start, and the account serves.
func TestVaultMigrate(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	plain := "[t]\ntype = local\ntendrive_port = 47811\nsecretish = hunter2\n"
	os.WriteFile(filepath.Join(data, "rclone.conf"), []byte(plain), 0o600)
	p := startEngine(t, data, root)
	l := p.connect()
	l.serving("t", true)
	p.stop()
	encryptedOnDisk(t, data, "hunter2")
	if s := section(t, data, "t"); !strings.Contains(s, "secretish = hunter2") || !strings.Contains(s, "tendrive_port = 47811") {
		t.Fatalf("[t] after the migration:\n%s", s)
	}
	if m, _ := filepath.Glob(filepath.Join(data, "rclone.conf.old*")); len(m) != 0 {
		t.Fatalf("a plain copy was left: %v", m)
	}
	if b, _ := os.ReadFile(filepath.Join(data, "logs", "tendrived.log")); !strings.Contains(string(b), "rclone.conf was plain, now encrypted") {
		t.Fatalf("the log does not say it:\n%s", b)
	}
}

// A config this engine has no key for is kept aside, not loaded and not overwritten.
func TestVaultLostKey(t *testing.T) {
	data := t.TempDir()
	p := startEngine(t, data, t.TempDir())
	p.connect().ok("remote.create", msg{"name": "t", "type": "local", "params": msg{}})
	p.stop()
	before, _ := os.ReadFile(filepath.Join(data, "rclone.conf"))
	os.Remove(filepath.Join(data, keyFile))
	p = startEngine(t, data, t.TempDir())
	if rs := p.connect().ok("status", nil)["remotes"].([]any); len(rs) != 0 {
		t.Fatalf("remotes without a key: %v", rs)
	}
	p.stop()
	if after, _ := os.ReadFile(filepath.Join(data, "rclone.conf.undecryptable")); !bytes.Equal(before, after) {
		t.Fatal("the unreadable config was not kept")
	}
}

// Passphrase mode: set, restart locked, wrong and right passphrase, change, and back to a device key.
func TestVaultPassphrase(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	p := startEngine(t, data, root)
	l := p.connect()
	l.ok("remote.create", msg{"name": "t", "type": "local", "params": msg{}})
	l.serving("t", true)
	l.ok("settings.set", msg{"maxTransfers": 5}) // read back after the unlock
	port := firstPort
	l.fails("bad_request", "vault.set", msg{})

	res := l.ok("vault.set", msg{"passphrase": passphrase})
	if res["mode"] != "passphrase" || res["locked"] != false {
		t.Fatalf("vault.set: %v", res)
	}
	l.event(5*time.Second, func(m msg) bool { return m["ev"] == "vault" && m["mode"] == "passphrase" && m["locked"] == false })
	if _, err := os.Stat(filepath.Join(data, keyFile)); err == nil {
		t.Fatal("vault.key kept in passphrase mode")
	}
	if b, err := os.ReadFile(filepath.Join(data, saltFile)); err != nil || len(b) != 16 {
		t.Fatalf("vault.salt: %d bytes, %v", len(b), err)
	}
	encryptedOnDisk(t, data)
	if code, _ := propfindOK(t, port, l); code != 207 {
		t.Fatalf("serving after vault.set: %d", code)
	}
	p.stop()
	// Nothing derived from the passphrase is on disk: the key opens the file, no file holds it.
	b, _ := os.ReadFile(filepath.Join(data, "rclone.conf"))
	key, _ := passphraseKey.key(data, passphrase)
	if plain, err := readConf(b, key); err != nil || !strings.Contains(string(plain), "[t]") {
		t.Fatalf("the passphrase key does not open the file: %v", err)
	}
	files, _ := filepath.Glob(filepath.Join(data, "*"))
	for _, f := range files {
		if c, _ := os.ReadFile(f); bytes.Contains(c, key) || bytes.Contains(c, []byte(hex.EncodeToString(key))) || bytes.Contains(c, []byte(passphrase)) {
			t.Fatalf("%s holds the key or the passphrase", f)
		}
	}

	// Restart: locked. Nothing served, no accounts, every account command says locked.
	p = startEngine(t, data, root)
	l = p.dial()
	if h := l.ok("hello", msg{"token": p.tok, "proto": 1}); h["locked"] != true {
		t.Fatalf("hello: %v", h)
	}
	if st := l.ok("status", nil); st["locked"] != true || len(st["remotes"].([]any)) != 0 {
		t.Fatalf("status: %v", st)
	}
	if h := l.ok("vault.get", nil); h["mode"] != "passphrase" || h["locked"] != true {
		t.Fatalf("vault.get: %v", h)
	}
	for cmd, f := range map[string]msg{"remote.create": {"name": "x", "type": "local", "params": msg{}}, "remote.get": {"name": "t"},
		"remote.set": {"name": "t", "enabled": true}, "remote.about": {"name": "t"}, "remote.delete": {"name": "t"}, "remote.update": {"name": "t"},
		"remote.order": {"names": []string{"t"}}, "remote.signin": {"name": "t"}, "remote.answer": {"name": "t", "state": "x", "result": ""},
		"list": {"name": "t", "path": ""}, "upload": {"name": "t", "dir": "", "files": []string{"/x"}},
		"clients.get": nil, "clients.set": {"type": "drive", "id": "x"}, "settings.get": nil, "settings.set": {"maxTransfers": 3}, "vault.set": {"passphrase": "x"}} {
		l.fails("locked", cmd, f)
	}
	if !closed(port) {
		t.Fatal("a server runs while locked")
	}
	l.fails("bad_passphrase", "vault.unlock", msg{"passphrase": "wrong"}) // the wait is checked below
	began := time.Now()
	l.fails("bad_passphrase", "vault.unlock", msg{"passphrase": ""})
	if time.Since(began) < time.Second {
		t.Fatalf("a wrong passphrase was answered after %v", time.Since(began))
	}
	if !closed(port) || l.ok("status", nil)["locked"] != true {
		t.Fatal("a wrong passphrase unlocked")
	}
	if res := l.ok("vault.unlock", msg{"passphrase": passphrase}); res["locked"] != false || res["mode"] != "passphrase" {
		t.Fatalf("vault.unlock: %v", res)
	}
	l.event(5*time.Second, func(m msg) bool { return m["ev"] == "vault" && m["locked"] == false && m["mode"] == "passphrase" })
	l.serving("t", true)
	if st := l.ok("status", nil); st["locked"] != false || remote(st["remotes"], "t") == nil {
		t.Fatalf("status after unlock: %v", st)
	}
	if code, _ := propfindOK(t, port, l); code != 207 {
		t.Fatalf("serving after unlock: %d", code)
	}
	if got := l.ok("settings.get", nil)["maxTransfers"]; got != float64(5) {
		t.Fatalf("settings after unlock: %v", got)
	}
	l.ok("vault.unlock", msg{"passphrase": "anything"}) // already open: nothing to check
	l.ok("remote.create", msg{"name": "u", "type": "local", "params": msg{}})

	// Another passphrase: the old one stops working at the next start.
	l.ok("vault.set", msg{"passphrase": "another passphrase"})
	p.stop()
	p = startEngine(t, data, root)
	l = p.connect()
	l.fails("bad_passphrase", "vault.unlock", msg{"passphrase": passphrase})
	l.ok("vault.unlock", msg{"passphrase": "another passphrase"})
	l.serving("u", true)

	// Back to a device key: unlocked at the next start.
	if res := l.ok("vault.set", msg{"passphrase": ""}); res["mode"] != "device" || res["locked"] != false {
		t.Fatalf("vault.set empty: %v", res)
	}
	l.event(5*time.Second, func(m msg) bool { return m["ev"] == "vault" && m["mode"] == "device" })
	if _, err := os.Stat(filepath.Join(data, saltFile)); err == nil {
		t.Fatal("vault.salt kept in device mode")
	}
	if k, err := os.ReadFile(filepath.Join(data, keyFile)); err != nil || len(k) != 32 {
		t.Fatalf("vault.key: %v", err)
	}
	p.stop()
	encryptedOnDisk(t, data)
	p = startEngine(t, data, root)
	l = p.dial()
	if h := l.ok("hello", msg{"token": p.tok, "proto": 1}); h["locked"] != false {
		t.Fatalf("hello: %v", h)
	}
	l.serving("t", true)
	if rs := l.ok("status", nil)["remotes"].([]any); remote(rs, "u") == nil {
		t.Fatalf("after the device key: %v", rs)
	}
	p.stop()

	// `tendrived rclone` in passphrase mode takes the passphrase from RCLONE_CONFIG_PASS, or fails.
	p = startEngine(t, data, root)
	p.connect().ok("vault.set", msg{"passphrase": passphrase})
	p.stop()
	run := func(env string) (string, error) {
		cmd := exec.Command(os.Args[0], "rclone", "config", "dump", "--config", filepath.Join(data, "rclone.conf"))
		cmd.Env = append(os.Environ(), "TENDRIVE_TEST_ENGINE=1", env)
		cmd.Stdin = nil
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := run("RCLONE_CONFIG_PASS="); err == nil || !strings.Contains(out, "RCLONE_CONFIG_PASS") {
		t.Fatalf("no passphrase: %v\n%s", err, out)
	}
	if out, err := run("RCLONE_CONFIG_PASS=wrong"); err == nil || !strings.Contains(out, "not the passphrase") {
		t.Fatalf("wrong passphrase: %v\n%s", err, out)
	}
	if out, err := run("RCLONE_CONFIG_PASS=" + passphrase); err != nil || !strings.Contains(out, `"t"`) {
		t.Fatalf("right passphrase: %v\n%s", err, out)
	}
}

// propfindOK reads the first account's folder with the secret of the engine behind l.
func propfindOK(t *testing.T, port int, l *link) (int, string) {
	t.Helper()
	secret := l.ok("status", nil)["secret"].(string)
	return propfind(t, port, secret, "")
}
