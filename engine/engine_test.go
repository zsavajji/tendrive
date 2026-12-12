package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config"
)

// The tests run the test binary itself as the engine, a process of its own on a temp data folder.
func TestMain(m *testing.M) {
	fs.GetConfig(context.Background()).AskPassword = false // as service() does: readConf refuses otherwise
	if os.Getenv("TENDRIVE_TEST_ENGINE") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

type proc struct {
	t    *testing.T
	cmd  *exec.Cmd
	data string
	port int
	tok  string
}

// startEngine runs the engine on data, in dir (the root of a local remote), with the arguments the
// navigator adds, which it must ignore.
func startEngine(t *testing.T, data, dir string) *proc {
	t.Helper()
	os.Remove(filepath.Join(data, "engine.json"))
	// Tendrive is on unless a test says otherwise (settings.ini is the app's; the master switch is in it).
	if _, err := os.Stat(filepath.Join(data, "settings.ini")); err != nil {
		setMaster(t, data, true)
	}
	cmd := exec.Command(os.Args[0], "--data", data, "sys.tendrive", "invoke://localhost")
	cmd.Env = append(os.Environ(), "TENDRIVE_TEST_ENGINE=1")
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	p := &proc{t: t, cmd: cmd, data: data}
	t.Cleanup(func() { p.cmd.Process.Kill(); p.cmd.Wait() })
	for i := 0; i < 200; i++ {
		var info struct {
			Port  int    `json:"port"`
			Token string `json:"token"`
		}
		if b, err := os.ReadFile(filepath.Join(data, "engine.json")); err == nil && json.Unmarshal(b, &info) == nil {
			p.port, p.tok = info.Port, info.Token
			return p
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("no engine.json")
	return nil
}

// setMaster writes the app's settings.ini with the master switch ("Enabled") on or off.
func setMaster(t *testing.T, data string, master bool) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(data, "settings.ini"), []byte("[General]\nmaster="+strconv.FormatBool(master)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// stop sends SIGTERM, as NAVIGATOR_EXIT does, and checks the engine leaves cleanly.
func (p *proc) stop() {
	p.t.Helper()
	p.cmd.Process.Signal(syscall.SIGTERM)
	if err := p.cmd.Wait(); err != nil {
		p.t.Fatalf("engine exit: %v", err)
	}
	if _, err := os.Stat(filepath.Join(p.data, "engine.json")); !os.IsNotExist(err) {
		p.t.Fatalf("engine.json left behind: %v", err)
	}
}

type msg map[string]any

type link struct {
	t      *testing.T
	conn   net.Conn
	sc     *bufio.Scanner
	id     int
	events []msg
}

func (p *proc) dial() *link {
	p.t.Helper()
	conn, err := net.Dial("tcp", "127.0.0.1:"+strconv.Itoa(p.port))
	if err != nil {
		p.t.Fatal(err)
	}
	p.t.Cleanup(func() { conn.Close() })
	sc := bufio.NewScanner(conn)
	sc.Buffer(nil, 1<<20)
	return &link{t: p.t, conn: conn, sc: sc}
}

// connect is a link past hello.
func (p *proc) connect() *link {
	l := p.dial()
	if r := l.call("hello", msg{"token": p.tok, "proto": 1}); r["ok"] != true {
		p.t.Fatalf("hello: %v", r)
	}
	return l
}

func (l *link) send(m msg) {
	l.t.Helper()
	b, _ := json.Marshal(m)
	if _, err := l.conn.Write(append(b, '\n')); err != nil {
		l.t.Fatal(err)
	}
}

// next reads one line, nil at the end of the connection.
func (l *link) next(timeout time.Duration) msg {
	l.t.Helper()
	l.conn.SetReadDeadline(time.Now().Add(timeout))
	if !l.sc.Scan() {
		if err, ok := l.sc.Err().(net.Error); ok && err.Timeout() {
			l.t.Fatal("nothing from the engine in time")
		}
		return nil
	}
	var m msg
	if err := json.Unmarshal(l.sc.Bytes(), &m); err != nil {
		l.t.Fatalf("bad line %q: %v", l.sc.Text(), err)
	}
	return m
}

// start sends a request and returns its id; wait reads until its reply, keeping the events.
func (l *link) start(cmd string, fields msg) string {
	l.id++
	m := msg{"@": strconv.Itoa(l.id), "cmd": cmd}
	for k, v := range fields {
		m[k] = v
	}
	l.send(m)
	return m["@"].(string)
}

func (l *link) wait(id string, timeout time.Duration) msg {
	l.t.Helper()
	for {
		m := l.next(timeout)
		if m == nil {
			l.t.Fatalf("connection closed waiting for reply %s", id)
		}
		if _, ev := m["ev"]; ev {
			l.events = append(l.events, m)
			continue
		}
		if m["@"] == id {
			return m
		}
	}
}

func (l *link) call(cmd string, fields msg) msg {
	l.t.Helper()
	return l.wait(l.start(cmd, fields), 30*time.Second)
}

// ok calls cmd and returns its result, failing the test on an error reply.
func (l *link) ok(cmd string, fields msg) msg {
	l.t.Helper()
	r := l.call(cmd, fields)
	if r["ok"] != true {
		l.t.Fatalf("%s %v: %v", cmd, fields, r["error"])
	}
	res, _ := r["result"].(map[string]any)
	return res
}

// fails calls cmd and checks it fails with code.
func (l *link) fails(code, cmd string, fields msg) {
	l.t.Helper()
	r := l.call(cmd, fields)
	if e, _ := r["error"].(map[string]any); r["ok"] != false || e["code"] != code {
		l.t.Fatalf("%s %v: want %s, got %v", cmd, fields, code, r)
	}
}

// event waits for an event that match accepts, kept ones first.
func (l *link) event(timeout time.Duration, match func(msg) bool) msg {
	l.t.Helper()
	for i, m := range l.events {
		if match(m) {
			l.events = append(l.events[:i], l.events[i+1:]...)
			return m
		}
	}
	end := time.Now().Add(timeout)
	for time.Now().Before(end) {
		m := l.next(time.Until(end))
		if m == nil {
			l.t.Fatal("connection closed waiting for an event")
		}
		if _, ev := m["ev"]; ev && match(m) {
			return m
		}
	}
	l.t.Fatal("no such event in time")
	return nil
}

// remote finds name in a list of Remote.
func remote(list any, name string) map[string]any {
	rs, _ := list.([]any)
	for _, r := range rs {
		if r := r.(map[string]any); r["name"] == name {
			return r
		}
	}
	return nil
}

// serving waits for a remotes event where name's serving is want.
func (l *link) serving(name string, want bool) {
	l.t.Helper()
	l.event(20*time.Second, func(m msg) bool {
		r := remote(m["remotes"], name)
		return m["ev"] == "remotes" && r != nil && r["serving"] == want
	})
}

func propfind(t *testing.T, port int, pass, dir string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest("PROPFIND", fmt.Sprintf("http://127.0.0.1:%d/%s", port, dir), nil)
	req.Header.Set("Depth", "1")
	req.SetBasicAuth("u", pass)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func closed(port int) bool {
	c, err := net.DialTimeout("tcp", "127.0.0.1:"+strconv.Itoa(port), time.Second)
	if err == nil {
		c.Close()
	}
	return err != nil
}

// confText is rclone.conf as plain text: decrypted with the data folder's vault.key (device mode).
func confText(t *testing.T, data string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(data, "rclone.conf"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if !isEncrypted(b) {
		return b
	}
	key, err := os.ReadFile(filepath.Join(data, keyFile))
	if err != nil {
		t.Fatal(err)
	}
	if b, err = readConf(b, key); err != nil {
		t.Fatal(err)
	}
	return b
}

// writeConfText replaces rclone.conf with plain text, encrypted with the device key.
func writeConfText(t *testing.T, data string, plain []byte) {
	t.Helper()
	key, err := os.ReadFile(filepath.Join(data, keyFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := config.SetConfigPassword(hex.EncodeToString(key)); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := config.Encrypt(bytes.NewReader(plain), &out); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "rclone.conf"), out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

// section is the text of [name] in rclone.conf, "" if there is none.
func section(t *testing.T, data, name string) string {
	t.Helper()
	b := confText(t, data)
	m := regexp.MustCompile(`(?ms)^\[` + regexp.QuoteMeta(name) + `\]\n(.*?)(^\[|\z)`).FindSubmatch(b)
	if m == nil {
		return ""
	}
	return "[" + name + "]\n" + string(m[1])
}

func TestService(t *testing.T) {
	data, root, src := t.TempDir(), t.TempDir(), t.TempDir()
	for _, d := range []string{"Photos", "Documents"} {
		os.Mkdir(filepath.Join(root, d), 0o755)
	}
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(data, "verbose"), nil, 0o644) // INFO: more lines for the log checks
	p := startEngine(t, data, root)

	// The link: a wrong token, another first command or another proto closes the connection.
	for _, c := range []struct {
		hello msg
		code  string
	}{
		{msg{"cmd": "hello", "token": strings.Repeat("0", 32), "proto": 1}, "auth"},
		{msg{"cmd": "status"}, "auth"},
		{msg{"cmd": "hello", "token": p.tok, "proto": 2}, "proto"},
	} {
		l := p.dial()
		l.send(c.hello)
		if r := l.next(5 * time.Second); r["ok"] != false || r["error"].(map[string]any)["code"] != c.code {
			t.Fatalf("%v: %v", c.hello, r)
		}
		if l.next(5*time.Second) != nil {
			t.Fatalf("%v: still open", c.hello)
		}
	}

	l := p.dial()
	if h := l.ok("hello", msg{"token": p.tok, "proto": 1}); h["version"] != version || h["rclone"] != "v1.76.0" || h["memMB"] != float64(0) {
		t.Fatalf("hello: %v", h)
	}
	st := l.ok("status", nil)
	secret, _ := st["secret"].(string)
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(secret) || st["signin"] != nil || len(st["remotes"].([]any)) != 0 {
		t.Fatalf("status: %v", st)
	}
	l.fails("unknown_cmd", "nope", nil)

	// Accounts: a bad name, a failed create leaves nothing, a local one served on the first port.
	l.fails("bad_name", "remote.create", msg{"name": "bad name", "type": "local", "params": msg{}})
	l.fails("bad_request", "remote.create", msg{"name": "x", "type": "nfs", "params": msg{}})
	l.fails("rclone", "remote.create", msg{"name": "broken", "type": "local", "params": msg{"x": "a\nb"}})
	if s := section(t, data, "broken"); s != "" {
		t.Fatalf("a failed create left %q", s)
	}
	step := l.ok("remote.create", msg{"name": "t", "type": "local", "params": msg{}})
	r := step["remote"].(map[string]any)
	port := int(r["port"].(float64))
	if step["done"] != true || r["name"] != "t" || r["enabled"] != true || port != firstPort {
		t.Fatalf("create: %v", step)
	}
	l.serving("t", true)
	l.fails("exists", "remote.create", msg{"name": "t", "type": "local", "params": msg{}})

	if code, body := propfind(t, port, secret, ""); code != 207 || !strings.Contains(body, "Documents") {
		t.Fatalf("PROPFIND: %d %s", code, body)
	}
	if code, _ := propfind(t, port, "wrong", ""); code != 401 {
		t.Fatalf("PROPFIND with a wrong password: %d", code)
	}

	// list: folders only, sorted.
	if res := l.ok("list", msg{"name": "t", "path": ""}); fmt.Sprint(res["dirs"]) != "[Documents Photos]" {
		t.Fatalf("list: %v", res)
	}
	if res := l.ok("list", msg{"name": "t", "path": "Photos"}); len(res["dirs"].([]any)) != 0 {
		t.Fatalf("list Photos: %v", res)
	}
	l.fails("not_found", "list", msg{"name": "t", "path": "nope"})
	l.fails("bad_request", "list", msg{"name": "t", "path": "../x"})
	l.fails("not_found", "list", msg{"name": "nobody", "path": ""})

	// upload: a file into Documents, which the server then lists at once (its cache dropped).
	if _, body := propfind(t, port, secret, "Documents/"); strings.Contains(body, "photo.jpg") {
		t.Fatal("photo.jpg before the upload")
	}
	file := filepath.Join(src, "photo.jpg")
	content := bytes.Repeat([]byte("tendrive"), 1<<17) // 1 MiB
	os.WriteFile(file, content, 0o644)
	ids := l.ok("upload", msg{"name": "t", "dir": "Documents", "files": []string{file}})["ids"].([]any)
	if len(ids) != 1 {
		t.Fatalf("upload ids: %v", ids)
	}
	isUpload := func(state string) func(msg) bool {
		return func(m msg) bool { return m["ev"] == "upload" && m["id"] == ids[0] && m["state"] == state }
	}
	l.event(10*time.Second, isUpload("running"))
	if u := l.event(30*time.Second, isUpload("done")); u["bytes"] != float64(len(content)) || u["file"] != "photo.jpg" || u["name"] != "t" {
		t.Fatalf("upload done: %v", u)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "Documents", "photo.jpg")); !bytes.Equal(b, content) {
		t.Fatal("uploaded file differs")
	}
	if _, body := propfind(t, port, secret, "Documents/"); !strings.Contains(body, "photo.jpg") {
		t.Fatal("photo.jpg not listed after the upload")
	}
	if ups := l.ok("status", nil)["uploads"].([]any); len(ups) != 1 || ups[0].(map[string]any)["state"] != "done" {
		t.Fatalf("status uploads: %v", ups)
	}
	l.fails("io", "upload", msg{"name": "t", "dir": "", "files": []string{filepath.Join(src, "missing")}})
	l.fails("not_found", "upload.cancel", msg{"id": "99"})

	// A port in use: that account's error says why, and on again retries.
	taken, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(firstPort+1))
	if err != nil {
		t.Fatal(err)
	}
	l.ok("remote.create", msg{"name": "w", "type": "local", "params": msg{}})
	l.event(20*time.Second, func(m msg) bool {
		w := remote(m["remotes"], "w")
		return m["ev"] == "remotes" && w != nil && strings.Contains(w["error"].(string), "address already in use")
	})
	taken.Close()
	l.ok("remote.set", msg{"name": "w", "enabled": true})
	l.serving("w", true)
	l.ok("remote.delete", msg{"name": "w"})

	// An account whose server never answers holds up neither the link nor the others. Its
	// password is kept obscured.
	silent, err := net.Listen("tcp", "127.0.0.1:0") // the kernel accepts, nothing answers
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	l.ok("remote.create", msg{"name": "slow", "type": "sftp", "params": msg{"host": "127.0.0.1",
		"port": strconv.Itoa(silent.Addr().(*net.TCPAddr).Port), "user": "x", "pass": "plain"}})
	began := time.Now()
	slow := remote(l.ok("status", nil)["remotes"], "slow")
	if time.Since(began) > time.Second || slow["serving"] != false || slow["error"] != "" {
		t.Fatalf("status with a slow account: %v after %v", slow, time.Since(began))
	}
	if code, _ := propfind(t, port, secret, ""); code != 207 {
		t.Fatalf("PROPFIND beside a slow account: %d", code)
	}
	if s := section(t, data, "slow"); !strings.Contains(s, "pass = ") || strings.Contains(s, "plain") {
		t.Fatalf("sftp password not obscured:\n%s", s)
	}
	// Its uploads: the first one runs (stuck), the second waits and is cancelled.
	ids = l.ok("upload", msg{"name": "slow", "dir": "", "files": []string{file, file}})["ids"].([]any)
	isUpload = func(state string) func(msg) bool {
		return func(m msg) bool { return m["ev"] == "upload" && m["id"] == ids[0] && m["state"] == state }
	}
	l.event(10*time.Second, isUpload("running"))
	l.ok("upload.cancel", msg{"id": ids[1]})
	l.event(10*time.Second, func(m msg) bool { return m["ev"] == "upload" && m["id"] == ids[1] && m["state"] == "cancelled" })
	l.ok("upload.cancel", msg{"id": ids[0]}) // running: it ends when rclone gives up on the remote
	l.ok("remote.delete", msg{"name": "slow"})

	// Sign-in: the signin event, status meanwhile, busy, and cancel. An OAuth type needs the user's
	// key, then goes straight to the sign-in.
	l.fails("no_key", "remote.create", msg{"name": "g", "type": "drive", "params": msg{}})
	l.ok("clients.set", msg{"type": "drive", "id": "test-id", "secret": "test-secret"})
	create := l.start("remote.create", msg{"name": "g", "type": "drive", "params": msg{}})
	ev := l.event(20*time.Second, func(m msg) bool { return m["ev"] == "signin" })
	if url, _ := ev["url"].(string); ev["name"] != "g" || !strings.HasPrefix(url, "http://127.0.0.1:53682/auth?state=") {
		t.Fatalf("signin event: %v", ev)
	}
	if s := l.ok("status", nil)["signin"].(map[string]any); s["name"] != "g" || s["url"] != ev["url"] {
		t.Fatalf("status during the sign-in: %v", s)
	}
	if s := section(t, data, "g"); !strings.Contains(s, "scope = drive") || !strings.Contains(s, "export_formats = docx,xlsx,pptx") {
		t.Fatalf("drive presets: %q", s)
	}
	l.fails("busy", "remote.create", msg{"name": "g2", "type": "drive", "params": msg{}})
	l.ok("signin.cancel", nil)
	if r := l.wait(create, 20*time.Second); r["error"].(map[string]any)["code"] != "cancelled" {
		t.Fatalf("cancelled sign-in: %v", r)
	}
	if s := section(t, data, "g"); s != "" || l.ok("status", nil)["signin"] != nil {
		t.Fatalf("a cancelled create left %q", s)
	}

	// Off closes the port, keeps the keys through rclone's own save (remote.signin of a local
	// remote is a config update with no question), and survives a restart.
	if res := l.ok("remote.set", msg{"name": "t", "enabled": false}); res["enabled"] != false || res["serving"] != false {
		t.Fatalf("remote.set: %v", res)
	}
	if !closed(port) {
		t.Fatal("port still open when off")
	}
	if step := l.ok("remote.signin", msg{"name": "t"}); step["done"] != true {
		t.Fatalf("remote.signin: %v", step)
	}
	keys := regexp.MustCompile(`(?m)^tendrive_port = 47811\n(?s:.*)^tendrive_off = true$|^tendrive_off = true\n(?s:.*)^tendrive_port = 47811$`)
	if s := section(t, data, "t"); !keys.MatchString(s) || !strings.Contains(s, "type = local") {
		t.Fatalf("rclone.conf [t] after rclone's save:\n%s", s)
	} else {
		t.Logf("rclone.conf after rclone's save:\n%s", s)
	}
	p.stop()

	// A Drive account (off: no network here) without its hidden combine remote gets one at the
	// start; a combine remote with no account goes, and so does a create left half way (no port:
	// the engine was killed at its sign-in; a stop cancels it and removes it itself).
	writeConfText(t, data, append(confText(t, data), "\n[d]\ntype = drive\ntendrive_port = 47813\ntendrive_off = true\n\n[gone.all]\ntype = combine\n\n[h]\ntype = drive\nscope = drive\n"...))
	p = startEngine(t, data, root)
	l = p.connect()
	rs := l.ok("status", nil)["remotes"].([]any)
	if len(rs) != 2 || fmt.Sprint(remote(rs, "t")) != fmt.Sprint(map[string]any{"name": "t", "type": "local", "enabled": false,
		"port": float64(port), "serving": false, "error": "", "pins": []any{}}) {
		t.Fatalf("after a restart: %v", rs)
	}
	if s := section(t, data, "d.all"); !strings.Contains(s, `upstreams = "My Drive=d:" "Shared with me=d,shared_with_me:"`) || section(t, data, "gone.all") != "" {
		t.Fatalf("combine remotes:\n%s", s)
	}
	l.ok("remote.delete", msg{"name": "d"})
	if section(t, data, "d") != "" || section(t, data, "d.all") != "" {
		t.Fatal("remote.delete of a Drive account left a section")
	}
	if !closed(port) || !keys.MatchString(section(t, data, "t")) || section(t, data, "h") != "" {
		t.Fatalf("after a restart: port open, keys lost, or the half-made h kept:\n%s", section(t, data, "t"))
	}
	l.fails("not_found", "remote.answer", msg{"name": "h", "state": "x", "result": "true"})
	l.ok("remote.set", msg{"name": "t", "enabled": true})
	l.serving("t", true)
	if code, _ := propfind(t, port, secret, ""); code != 207 {
		t.Fatalf("PROPFIND after on: %d", code)
	}

	l.ok("remote.delete", msg{"name": "t"})
	if !closed(port) || section(t, data, "t") != "" || len(l.ok("status", nil)["remotes"].([]any)) != 0 {
		t.Fatal("remote.delete left the server or the section")
	}
	l.fails("not_found", "remote.delete", msg{"name": "t"})
	p.stop()

	// The log: no warning about our keys, no secret, the start lines.
	b, _ := os.ReadFile(filepath.Join(data, "logs", "tendrived.log"))
	log := string(b)
	for _, line := range strings.Split(log, "\n") {
		if strings.Contains(line, "tendrive_") || strings.Contains(line, secret) {
			t.Errorf("log line: %s", line)
		}
	}
	for _, want := range []string{"tendrived " + version, `"invoke://localhost"`, "rlimit DATA", `removing "h"`} {
		if !strings.Contains(log, want) {
			t.Errorf("log has no %q", want)
		}
	}
	if t.Failed() || testing.Verbose() {
		t.Logf("log:\n%s", log)
	}
}

func TestKeyPEM(t *testing.T) {
	dir := t.TempDir()
	key := "-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1rZXktdjEAAAAA\\x\"y\r\n-----END OPENSSH PRIVATE KEY-----\n"
	file := filepath.Join(dir, "id")
	os.WriteFile(file, []byte(key), 0o600)
	pem, err := keyPEM(file)
	if err != nil {
		t.Fatal(err)
	}
	// rclone's sftp backend reads key_pem back with strconv.Unquote, and its config refuses line ends.
	if strings.ContainsAny(pem, "\n\r") || !strings.Contains(pem, `KEY-----\nb3Bl`) {
		t.Fatalf("key_pem %q", pem)
	}
	if back, err := strconv.Unquote(`"` + pem + `"`); err != nil || back != key {
		t.Fatalf("back %q, %v", back, err)
	}
	os.WriteFile(file, make([]byte, maxKey+1), 0o600)
	if _, err := keyPEM(file); err == nil || err.(*Error).Code != "io" {
		t.Fatalf("a 64 KB+1 file: %v", err)
	}
	if _, err := keyPEM(filepath.Join(dir, "none")); err == nil || err.(*Error).Code != "io" {
		t.Fatalf("a missing file: %v", err)
	}
}

// remote.about: a local account reports its disk (this host is Linux: statfs), an unknown one is not_found.
func TestAboutLocal(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	p := startEngine(t, data, root)
	l := p.connect()
	l.ok("remote.create", msg{"name": "t", "type": "local", "params": msg{}})
	l.serving("t", true)
	res := l.ok("remote.about", msg{"name": "t"})
	total, _ := res["total"].(float64)
	used, hasUsed := res["used"].(float64)
	free, hasFree := res["free"].(float64)
	if res["supported"] != true || total <= 0 || !hasFree || free <= 0 || free > total || (hasUsed && used < 0) {
		t.Fatalf("about: %v", res)
	}
	t.Logf("local about: %v", res)
	l.fails("not_found", "remote.about", msg{"name": "nope"})
	l.fails("bad_request", "remote.about", msg{})
}

// With the master switch off nothing is served and uploads are refused; master.apply follows the
// switch; an engine off and unused leaves by itself, cleanly.
func TestMasterSwitch(t *testing.T) {
	data, root := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0o644)
	setMaster(t, data, true)
	p := startEngine(t, data, root)
	l := p.connect()
	l.ok("remote.create", msg{"name": "t", "type": "local", "params": msg{}})
	l.serving("t", true)
	p.stop()

	setMaster(t, data, false)
	p = startEngine(t, data, root)
	l = p.connect()
	file := filepath.Join(root, "a.txt")
	l.fails("disabled", "upload", msg{"name": "t", "dir": "", "files": []string{file}})
	rs := l.ok("status", nil)["remotes"].([]any)
	if r := remote(rs, "t"); r == nil || r["enabled"] != true || r["serving"] != false {
		t.Fatalf("with the switch off: %v", rs)
	}
	l.ok("remote.set", msg{"name": "t", "enabled": true}) // a start is refused too
	if r := remote(l.ok("status", nil)["remotes"].([]any), "t"); r["serving"] != false {
		t.Fatalf("remote.set served with the switch off: %v", r)
	}

	setMaster(t, data, true)
	l.ok("master.apply", nil)
	l.serving("t", true)

	setMaster(t, data, false)
	l.events = nil // older remotes events say "not serving" too
	l.ok("master.apply", nil)
	l.serving("t", false)
	l.fails("disabled", "upload", msg{"name": "t", "dir": "", "files": []string{file}})

	// The last UI leaves: the engine goes by itself (2 s in a test), as a SIGTERM would take it.
	l.conn.Close()
	done := make(chan error, 1)
	go func() { done <- p.cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("engine exit: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the engine did not leave after the last UI went with the switch off")
	}
	if _, err := os.Stat(filepath.Join(data, "engine.json")); !os.IsNotExist(err) {
		t.Fatalf("engine.json left behind: %v", err)
	}

	// With the switch on it stays.
	setMaster(t, data, true)
	p = startEngine(t, data, root)
	p.connect().conn.Close()
	time.Sleep(4 * time.Second)
	p.connect().ok("status", nil)
	p.stop()
}
