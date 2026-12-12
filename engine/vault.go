package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/scrypt"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config"
)

// The vault: rclone.conf is always encrypted, with rclone's own scheme (config.SetConfigPassword; the
// file starts RCLONE_ENCRYPT_V0). The engine gives rclone hex(key) for a 32-byte key of its own, from
// one of the keySources below, before the config is loaded. See docs/protocol.md, "The vault".
//
// rclone prompts for a password when its key is missing or wrong (config.Decrypt, getConfigPassword),
// and loading a config it cannot decrypt is fatal (config.LoadedData). The engine never reaches either:
// it sets fs.Config.AskPassword to false, and opens() checks a key against the file before the
// config is loaded.

const (
	keyFile    = "vault.key"
	saltFile   = "vault.salt"
	confMarker = "RCLONE_ENCRYPT_V0:"
)

// A keySource is a way to get the key. found says the data folder is set up for it; key gives the
// key (pass is the user's passphrase, for a source with asks). A system-wide source (a key the
// platform keeps outside the data folder) is one more keySource, put first: found says it is there.
type keySource struct {
	mode  string
	asks  bool // needs the user's passphrase: the engine starts locked
	found func(data string) bool
	key   func(data, pass string) ([]byte, error)
}

var keySources = []keySource{deviceKey, passphraseKey}

// deviceKey: 32 random bytes in vault.key, made at the first start. It protects copies and backups of
// the data folder, not the phone against root.
var deviceKey = keySource{"device", false,
	func(data string) bool { _, err := readDeviceKey(data); return err == nil },
	func(data, _ string) ([]byte, error) { return readDeviceKey(data) }}

func readDeviceKey(data string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(data, keyFile))
	if err == nil && len(b) != 32 {
		err = errors.New(keyFile + " is not 32 bytes")
	}
	return b, err
}

// passphraseKey: scrypt of the user's passphrase and the salt in vault.salt. Nothing derived from the
// passphrase is on disk. N=1<<14, r=8 take 16 MiB, which fits under the 30 MiB cap of an unpatched phone.
var passphraseKey = keySource{"passphrase", true,
	func(data string) bool {
		b, err := os.ReadFile(filepath.Join(data, saltFile))
		return err == nil && len(b) == 16
	},
	func(data, pass string) ([]byte, error) {
		salt, err := os.ReadFile(filepath.Join(data, saltFile))
		if err != nil {
			return nil, err
		}
		return scrypt.Key([]byte(pass), salt, 1<<14, 8, 1, 32)
	}}

// isEncrypted says rclone.conf's bytes are an encrypted config: the first line that is not blank
// or a comment is the marker (as rclone's Decrypt reads it).
func isEncrypted(b []byte) bool {
	for len(b) > 0 {
		line, rest, _ := bytes.Cut(b, []byte("\n"))
		l := bytes.TrimSpace(line)
		if len(l) == 0 || l[0] == '#' || l[0] == ';' {
			b = rest
			continue
		}
		return string(l) == confMarker
	}
	return false
}

// readConf decrypts the bytes of an encrypted rclone.conf with key, through rclone's own Decrypt, and
// leaves key as rclone's config password when it fits. A key that does not fit is an error, never a
// prompt: with AskPassword off Decrypt gives up where it would ask. service() turns it off at the start
// (it is only read here, other goroutines read it too); a caller that has it on is refused.
func readConf(b, key []byte) ([]byte, error) {
	if fs.GetConfig(context.Background()).AskPassword {
		return nil, errors.New("rclone would ask for the password")
	}
	if err := config.SetConfigPassword(hex.EncodeToString(key)); err != nil {
		return nil, err
	}
	r, err := config.Decrypt(bytes.NewReader(b))
	if err != nil {
		config.ClearConfigPassword()
		return nil, err
	}
	return io.ReadAll(r)
}

// opens says key opens rclone.conf's bytes (a plain or missing file has nothing to open). When it
// does, it is rclone's config password afterwards.
func opens(b, key []byte) bool {
	if !isEncrypted(b) {
		return config.SetConfigPassword(hex.EncodeToString(key)) == nil
	}
	_, err := readConf(b, key)
	return err == nil
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		fs.Fatalf(nil, "random: %v", err)
	}
	return b
}

// vault is the engine's key state. Its fields are read by status and hello while unlock waits.
type vault struct {
	data   string
	mu     sync.Mutex // one unlock or set at a time, and the wait after a wrong passphrase
	key    []byte     // the current key; nil while locked
	locked atomic.Bool
	pass   atomic.Bool // passphrase mode
}

func (v *vault) conf() string { return filepath.Join(v.data, "rclone.conf") }

func (v *vault) mode() string {
	if v.pass.Load() {
		return "passphrase"
	}
	return "device"
}

func (v *vault) state() map[string]any {
	return map[string]any{"mode": v.mode(), "locked": v.locked.Load()}
}

// openVault finds the key before the config is loaded, at the start. The first source that is set up
// and opens rclone.conf wins; a passphrase source cannot be tried yet, so the engine starts locked.
// With none, this is the first start or an upgrade from a plain config: a device key is made.
func openVault(data string) *vault {
	v := &vault{data: data}
	conf, _ := os.ReadFile(v.conf())
	for _, s := range keySources {
		if !s.found(data) {
			continue
		}
		if s.asks {
			v.pass.Store(true)
			v.locked.Store(true)
			return v
		}
		if key, err := s.key(data, ""); err == nil && opens(conf, key) {
			v.key = key
			return v
		}
	}
	key, err := readDeviceKey(data)
	if err != nil {
		key = randomBytes(32)
		if err := writeFileAtomic(filepath.Join(data, keyFile), key); err != nil {
			fs.Fatalf(nil, "vault: %v", err)
		}
		fs.Logf(nil, "vault: new device key")
	}
	if !opens(conf, key) {
		// Encrypted with a key this engine does not have (a copy from another phone, a lost key):
		// loading it would end the engine, and saving over it would destroy it.
		aside := v.conf() + ".undecryptable"
		fs.Errorf(nil, "vault: rclone.conf cannot be decrypted; moved to %s, starting with no accounts", aside)
		if err := os.Rename(v.conf(), aside); err != nil {
			fs.Fatalf(nil, "vault: %v", err)
		}
		opens(nil, key)
	}
	v.key = key
	return v
}

// migrate encrypts a plain rclone.conf (written by 0.1.0.6 and 0.1.0.7) with the key now set.
func (v *vault) migrate() {
	if b, _ := os.ReadFile(v.conf()); len(bytes.TrimSpace(b)) == 0 || isEncrypted(b) {
		return
	}
	if err := config.LoadedData().Save(); err != nil {
		fs.Errorf(nil, "vault: cannot encrypt rclone.conf: %v", err)
		return
	}
	fs.Logf(nil, "vault: rclone.conf was plain, now encrypted with the device key")
}

func (e *engine) locked() bool { return e.vault.locked.Load() }

// gate refuses a command while the engine is locked.
func (e *engine) gate(h Handler) Handler {
	return func(req json.RawMessage) (any, error) {
		if e.locked() {
			return nil, &Error{"locked", "the engine is locked: vault.unlock first"}
		}
		return h(req)
	}
}

func (e *engine) vaultGet(json.RawMessage) (any, error) { return e.vault.state(), nil }

// vaultUnlock opens a passphrase vault: a wrong passphrase waits a second before it is answered,
// and one try at a time, so guessing is slow.
func (e *engine) vaultUnlock(req json.RawMessage) (any, error) {
	var r struct {
		Passphrase string `json:"passphrase"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("vault.unlock needs passphrase")
	}
	v := e.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.locked.Load() {
		return v.state(), nil
	}
	key, err := passphraseKey.key(v.data, r.Passphrase)
	if err != nil {
		return nil, &Error{"io", err.Error()}
	}
	b, _ := os.ReadFile(v.conf())
	if !opens(b, key) {
		time.Sleep(time.Second)
		return nil, &Error{"bad_passphrase", "wrong passphrase"}
	}
	v.key = key
	e.load()
	v.locked.Store(false)
	fs.Logf(nil, "vault: unlocked")
	// The vault event first: the UI must not sync the File Manager's sources from the empty list it
	// had while locked, and every remotes event after this one has the accounts.
	e.srv.Emit("vault", v.state())
	e.emitRemotes()
	e.startAll()
	e.syncAll()
	go e.applyIcons()
	return v.state(), nil
}

// vaultSet moves the config to a passphrase (non-empty), or back to a device key (""). The new key
// is in place before the old one's file goes, and a start that finds both files uses the one that
// opens rclone.conf (openVault), so a crash in between loses nothing. A changed passphrase keeps
// the salt: a new one would overwrite the only copy of the old key's salt before the file is saved.
func (e *engine) vaultSet(req json.RawMessage) (any, error) {
	var r struct {
		Passphrase *string `json:"passphrase"`
	}
	if json.Unmarshal(req, &r) != nil || r.Passphrase == nil {
		return nil, badRequest("vault.set needs passphrase")
	}
	pass := *r.Passphrase
	v := e.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	e.opMu.Lock()
	defer e.opMu.Unlock()
	if !e.cfgMu.TryLock() {
		return nil, &Error{"busy", "another account is being set up"}
	}
	defer e.cfgMu.Unlock()
	if pass == "" && !v.pass.Load() {
		return v.state(), nil // already a device key
	}

	var key []byte
	var drop string // the old source's file, deleted once rclone.conf is saved with the new key
	if pass != "" {
		if !v.pass.Load() {
			if err := writeFileAtomic(filepath.Join(v.data, saltFile), randomBytes(16)); err != nil {
				return nil, &Error{"io", err.Error()}
			}
			drop = keyFile
		}
		var err error
		if key, err = passphraseKey.key(v.data, pass); err != nil {
			return nil, &Error{"io", err.Error()}
		}
	} else {
		key = randomBytes(32)
		if err := writeFileAtomic(filepath.Join(v.data, keyFile), key); err != nil {
			return nil, &Error{"io", err.Error()}
		}
		drop = saltFile
	}
	err := config.SetConfigPassword(hex.EncodeToString(key))
	if err == nil {
		err = config.LoadedData().Save()
	}
	if err == nil { // a save that raced with this one may have used the old key: look
		var b []byte
		if b, err = os.ReadFile(v.conf()); err == nil {
			_, err = readConf(b, key)
		}
	}
	if err != nil {
		config.SetConfigPassword(hex.EncodeToString(v.key))
		config.LoadedData().Save()
		return nil, fmt.Errorf("vault.set: %w", err)
	}
	if drop != "" {
		os.Remove(filepath.Join(v.data, drop))
	}
	v.key = key
	v.pass.Store(pass != "")
	fs.Logf(nil, "vault: now %s", v.mode())
	e.srv.Emit("vault", v.state())
	return v.state(), nil
}

// rcloneVault is for "tendrived rclone ARGS": it gives plain rclone the key of the engine's config,
// found next to the file named by --config or RCLONE_CONFIG. A config with no vault files beside it
// is left to rclone (its own RCLONE_CONFIG_PASS and prompt).
func rcloneVault(args []string) {
	fs.GetConfig(context.Background()).AskPassword = false // before rclone's flags set it again; the key is checked below
	conf := os.Getenv("RCLONE_CONFIG")
	for i, a := range args {
		if a == "--config" && i+1 < len(args) {
			conf = args[i+1]
		} else if v, ok := strings.CutPrefix(a, "--config="); ok {
			conf = v
		}
	}
	if conf == "" {
		return
	}
	data := filepath.Dir(conf)
	b, _ := os.ReadFile(conf)
	die := func(msg string) {
		fmt.Fprintln(os.Stderr, "tendrived:", msg)
		os.Exit(1)
	}
	for _, s := range keySources {
		if !s.found(data) {
			continue
		}
		pass := os.Getenv("RCLONE_CONFIG_PASS")
		if s.asks && pass == "" {
			die(conf + " is locked with a passphrase: set RCLONE_CONFIG_PASS to it")
		}
		if key, err := s.key(data, pass); err == nil && opens(b, key) {
			return
		}
		if s.asks {
			die("RCLONE_CONFIG_PASS is not the passphrase of " + conf)
		}
	}
}
