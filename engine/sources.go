package main

// The File Manager's sources after a reboot. PPS is in memory: /pps/system/filesystem/remote/<name> and
// todtm's servers list (/pps/system/cfs/webdav/status) are empty after a boot, and the app only puts them
// back when it runs (app/src/Source.cpp). Without a passphrase the engine starts unlocked at boot, headless,
// so it does the same registration itself, once, with Source's script text and rules (the names here
// follow Source::maybeSync, readFinished and the Writing script). With a passphrase the engine starts
// locked and nothing happens here: the app syncs after the unlock. The app's settings.ini bookkeeping
// (`previous`, `signature`) is not touched: the app's first sync finds everything as it would write it.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/rclone/rclone/fs"
)

const (
	ppsRemote   = "/pps/system/filesystem/remote"
	statusMark  = "@@TENDRIVE@@"
	sourcesWait = 60 * time.Second // how long the servers get to come up before the registration goes on
	rootTimeout = 30 * time.Second // as Source's watchdog
)

var secretRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

// AutoRoot v4 ships __root (setuid and setgid root); older setups have only u_root.
var rootHelpers = []string{"/base/bin/__root", "/base/bin/u_root"}

// sourceAcct is an account as the registration needs it.
type sourceAcct struct {
	Name string
	Port int
}

// rootRunner runs a script as root (stdin of the helper), with list in the environment variable TD_LIST,
// and gives the helper's output.
type rootRunner func(script, list string) (string, error)

// masterOn says whether the app's settings.ini (QSettings INI, the key `master` in [General]) has the
// master switch on, the app's "Enabled" switch.
func masterOn(settings string) bool {
	f, err := os.Open(settings)
	if err != nil {
		return false
	}
	defer f.Close()
	section := "General" // QSettings writes the keys with no group there
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			section = l[1 : len(l)-1]
		} else if k, v, ok := strings.Cut(l, "="); ok && section == "General" && strings.TrimSpace(k) == "master" {
			return strings.TrimSpace(v) == "true"
		}
	}
	return false
}

// sourcesWanted says whether the engine should register the sources: the vault is unlocked, the master
// switch is on, and an account has no source record (after a reboot; otherwise the app is in charge).
func sourcesWanted(locked bool, settings, remoteDir string, names []string) bool {
	if locked || !masterOn(settings) {
		return false
	}
	for _, n := range names {
		if _, err := os.Lstat(filepath.Join(remoteDir, n)); err != nil {
			return true
		}
	}
	return false
}

// readScript reads the servers list as root and, for each account, says whether the name is taken (Shared
// has a real file or folder of that name, or the File Manager has a source of that name that is not
// todtm's: neither is ours to replace) or already set up. Source::maybeSync.
func readScript(accts []sourceAcct) string {
	script := "cat /pps/system/cfs/webdav/status 2>&1\necho " + statusMark + "\n"
	for _, a := range accts {
		s := `"/accounts/1000/shared/` + a.Name + `"`
		r := `"/pps/system/filesystem/remote/` + a.Name + `"`
		script += "if [ -e " + s + " ] && [ ! -L " + s + " ]; then echo \"taken " + a.Name + "\"\n" +
			"elif [ -e " + r + " ] && ! grep -q \"app_name::sys.cfs.webdav.todtm\" " + r + "; then echo \"taken " +
			a.Name + "\"\n" +
			"elif [ -L " + s + " ] && [ -e " + r + " ]; then chmod 666 " + r + "; echo \"have " + a.Name + "\"; fi\n"
	}
	return script
}

// takenNames are the names the read script called taken, from the text after the mark.
func takenNames(after string) []string {
	var taken []string
	for _, l := range strings.Split(after, "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "taken ") {
			taken = append(taken, l[6:])
		}
	}
	return taken
}

// otherServers are the entries of the servers list (the "servers:json:" line of the status text) that
// are not ours, each compact, with non-ASCII as \uXXXX (the list goes to the root shell in an environment
// variable, which the helper may not take as UTF-8). An entry of ours (a name in mine) is dropped: it is
// written again. A list that does not parse is an error: it is not touched.
func otherServers(status string, mine map[string]bool) ([]string, error) {
	line := ""
	for _, l := range strings.Split(status, "\n") {
		if strings.HasPrefix(l, "servers:json:") {
			line = strings.TrimSpace(l[13:])
		}
	}
	if line == "" {
		return nil, nil // no list at all is an empty one
	}
	var items []json.RawMessage
	if err := json.Unmarshal([]byte(line), &items); err != nil {
		return nil, errors.New("the File Manager's list of servers could not be read, so nothing was changed")
	}
	var others []string
	for _, it := range items {
		var o struct {
			Name *string `json:"server_name"`
		}
		if json.Unmarshal(it, &o) != nil || o.Name == nil {
			return nil, errors.New("the File Manager's list of servers could not be read, so nothing was changed")
		}
		if mine[*o.Name] {
			continue
		}
		others = append(others, ascii(it))
	}
	return others, nil
}

// ascii is the entry without white space outside its strings and with every non-ASCII character as \uXXXX.
func ascii(raw json.RawMessage) string {
	var sb strings.Builder
	inString, escaped := false, false
	for _, r := range string(raw) {
		switch {
		case inString && r > 127:
			for _, u := range utf16.Encode([]rune{r}) {
				fmt.Fprintf(&sb, `\u%04x`, u)
			}
			continue
		case inString:
			if escaped {
				escaped = false
			} else if r == '\\' {
				escaped = true
			} else if r == '"' {
				inString = false
			}
		case r == '"':
			inString = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			continue
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// serversList is the text between the brackets of the servers line: the others' entries, then ours, as
// Source writes them.
func serversList(others []string, secret string, accts []sourceAcct) string {
	list := append([]string(nil), others...)
	for _, a := range accts {
		list = append(list, fmt.Sprintf(`{"server_name":"%s","server_addr":"http://u:%s@127.0.0.1","username":"u",`+
			`"password":"%s","port":%d}`, a.Name, secret, secret, a.Port))
	}
	return strings.Join(list, ",")
}

// writeScript writes the servers list (TD_LIST, in the environment) and sets up each account's link and
// record. A here-document, not echo: ksh's echo reads backslashes, and another app's entry may hold some.
func writeScript(accts []sourceAcct) string {
	script := "S=/accounts/1000/shared\nR=/pps/system/filesystem/remote\n" +
		"cat >> /pps/system/cfs/webdav/status <<TD_EOF || echo \"fail servers\"\n" +
		"servers:json:[$TD_LIST]\n" +
		"TD_EOF\n" +
		"APP=$(echo /accounts/1000/appserv/sys.cfs.webdav.todtm.*)\n"
	for _, a := range accts {
		n := a.Name
		script += "if [ ! -d \"$APP\" ]; then echo \"fail " + n + "\"\n" +
			"elif [ -e \"$S/" + n + "\" ] && [ ! -L \"$S/" + n + "\" ]; then echo \"taken " + n + "\"\n" +
			"else\n" +
			"rm -f \"$S/" + n + "\"\n" +
			"if ln -s \"$APP/fs/mounts/" + n + "\" \"$S/" + n + "\" && cat > \"$R/" + n + "\" <<PPS_EOF\n" +
			"name::" + n + "\n" +
			"app_name::${APP##*/}\n" +
			"_SERVICEPATH::$APP/fs/mounts\n" +
			"mount::$APP/fs/mounts/" + n + "\n" +
			"public::/accounts/1000/shared/" + n + "\n" +
			"online::true\n" +
			"perimeter::personal\n" +
			"pausable::false\n" +
			"pinnable::false\n" +
			"supports_extended_provider_data::false\n" +
			"PPS_EOF\n" +
			"then chmod 666 \"$R/" + n + "\"; echo \"ok " + n + "\"; else echo \"fail " + n + "\"; fi\n" +
			"fi\n"
	}
	return script + "if pidin arg | grep \"sys.cfs.webdav.todtm\" | grep -v grep >/dev/null; then echo \"todtm running\"; " +
		"else echo \"todtm stopped\"; fi\n"
}

// sourcesResult is what the registration did, from the lines the scripts printed.
type sourcesResult struct {
	Registered, Taken, Failed []string
	ServersFailed, Todtm      bool
}

// registerSources is Source's Reading and Writing steps in one go. The names and the secret go into a
// root script, so they are checked first.
func registerSources(run rootRunner, secret string, accts []sourceAcct) (sourcesResult, error) {
	var res sourcesResult
	if !secretRe.MatchString(secret) {
		return res, errors.New("the engine's secret is not usable; nothing was changed")
	}
	for _, a := range accts {
		if !nameRe.MatchString(a.Name) || a.Port < 1024 || a.Port > 65535 {
			return res, fmt.Errorf("the account name %q cannot be shown in the File Manager", a.Name)
		}
	}
	out, err := run(readScript(accts), "")
	if err != nil {
		return res, err
	}
	mark := strings.Index(out, statusMark)
	if mark < 0 {
		return res, errors.New("the root helper gave no answer (is root enabled in AutoRoot?)")
	}
	res.Taken = takenNames(out[mark:])
	var free []sourceAcct
	names := map[string]bool{}
	for _, a := range accts {
		if !contains(res.Taken, a.Name) { // a taken name is left alone entirely
			free = append(free, a)
			names[a.Name] = true
		}
	}
	if len(free) == 0 {
		return res, nil
	}
	others, err := otherServers(out[:mark], names)
	if err != nil {
		return res, err
	}
	out, err = run(writeScript(free), serversList(others, secret, free))
	if err != nil {
		return res, err
	}
	var ok []string
	for _, l := range strings.Split(out, "\n") {
		switch l = strings.TrimSpace(l); {
		case strings.HasPrefix(l, "ok "):
			ok = append(ok, l[3:])
		case strings.HasPrefix(l, "taken "):
			res.Taken = append(res.Taken, l[6:])
		case l == "fail servers":
			res.ServersFailed = true
		case l == "todtm running":
			res.Todtm = true
		}
	}
	// Only what the script said it did counts.
	for _, a := range free {
		if contains(ok, a.Name) {
			res.Registered = append(res.Registered, a.Name)
		} else if !contains(res.Taken, a.Name) {
			res.Failed = append(res.Failed, a.Name)
		}
	}
	return res, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// rootHelper is the first helper that exists, or "".
func rootHelper() string {
	for _, h := range rootHelpers {
		if _, err := os.Stat(h); err == nil {
			return h
		}
	}
	return ""
}

// helperRunner runs the helper as Source::startRoot does: a minimal environment, the script on stdin,
// 30 s.
func helperRunner(helper string) rootRunner {
	return func(script, list string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), rootTimeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, helper)
		cmd.Env = []string{"PATH=/proc/boot:/bin:/usr/bin:/sbin:/usr/sbin:/base/bin", "HOME=/root", "TD_LIST=" + list}
		cmd.Stdin = strings.NewReader("cd /\n" + script + "exit\n")
		cmd.WaitDelay = 2 * time.Second // a shell the kill left behind may hold the pipe
		out, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			return string(out), fmt.Errorf("the root helper %s gave no end after %v", helper, rootTimeout)
		}
		if err != nil && len(out) == 0 {
			return "", fmt.Errorf("could not run the root helper %s: %v", helper, err)
		}
		return string(out), nil // what it printed says what it did; the exit status says little
	}
}

// restoreSources runs once at start, beside everything else, and only for an unlocked engine. The File
// Manager's todtm probes a source as soon as it is registered and keeps a dead one broken, so it waits
// until every enabled account is serving or has an error (at most sourcesWait) and registers the ones
// that serve; a one that is down is left to the app (ponytail: not retried when the network comes back).
func (e *engine) restoreSources() {
	settings := filepath.Join(e.data, "settings.ini")
	if e.locked() || !masterOn(settings) || os.Getenv("TENDRIVE_TEST_ENGINE") == "1" { // a test never runs the root helper
		return
	}
	var accts []sourceAcct
	for deadline := time.Now().Add(sourcesWait); ; time.Sleep(500 * time.Millisecond) {
		ready := true
		accts = accts[:0]
		e.mu.Lock()
		for _, r := range e.remotesLocked() {
			if !r.Enabled {
				continue
			}
			if r.Serving {
				accts = append(accts, sourceAcct{r.Name, r.Port})
			} else if r.Error == "" {
				ready = false
			}
		}
		e.mu.Unlock()
		if ready || time.Now().After(deadline) {
			break
		}
	}
	names := make([]string, len(accts))
	for i, a := range accts {
		names[i] = a.Name
	}
	if !sourcesWanted(e.locked(), settings, ppsRemote, names) {
		return
	}
	helper := rootHelper()
	if helper == "" {
		fs.Logf(nil, "sources: no root helper")
		return
	}
	res, err := registerSources(helperRunner(helper), e.secret, accts)
	if err != nil {
		fs.Logf(nil, "sources: %v", err)
		return
	}
	if len(res.Registered) > 0 {
		fs.Logf(nil, "sources: registered %s", strings.Join(res.Registered, ", "))
		e.applyIcons()
	}
	if len(res.Taken) > 0 {
		fs.Logf(nil, "sources: taken %s", strings.Join(res.Taken, ", "))
	}
	if len(res.Failed) > 0 {
		fs.Logf(nil, "sources: could not set up %s", strings.Join(res.Failed, ", "))
	}
	if res.ServersFailed {
		fs.Logf(nil, "sources: could not write the File Manager's list of servers")
	}
	if res.Todtm && len(res.Registered) > 0 {
		fs.Logf(nil, "sources: todtm is running and reads the list only at its start")
	}
}
