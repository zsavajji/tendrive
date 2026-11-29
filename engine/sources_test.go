package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func writeSettings(t *testing.T, body string) string {
	p := filepath.Join(t.TempDir(), "settings.ini")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSourcesWanted(t *testing.T) {
	on := writeSettings(t, "[General]\nboot=true\nmaster=true\nprevious=A, B\n")
	off := writeSettings(t, "[General]\nmaster=false\n")
	other := writeSettings(t, "[Other]\nmaster=true\n[General]\nboot=true\n")
	remote := t.TempDir()
	if err := os.WriteFile(filepath.Join(remote, "A"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	names := []string{"A", "B"} // B has no record
	for _, c := range []struct {
		what     string
		locked   bool
		settings string
		names    []string
		want     bool
	}{
		{"one record missing", false, on, names, true},
		{"locked", true, on, names, false},
		{"master off", false, off, names, false},
		{"no settings.ini", false, filepath.Join(remote, "none.ini"), names, false},
		{"master in another section", false, other, names, false},
		{"all records present", false, on, []string{"A"}, false},
		{"no accounts", false, on, nil, false},
	} {
		if got := sourcesWanted(c.locked, c.settings, remote, c.names); got != c.want {
			t.Errorf("%s: got %v, want %v", c.what, got, c.want)
		}
	}
}

func TestOtherServers(t *testing.T) {
	status := "servers:json:[ {\"server_name\":\"Other\", \"note\":\"a\\\\b é\", \"port\":1}, " +
		"{\"server_name\":\"Mine\",\"port\":2}]\nother:n:1\n"
	got, err := otherServers(status, map[string]bool{"Mine": true})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{`{"server_name":"Other","note":"a\\b \u00e9","port":1}`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, err := otherServers("other:n:1\n", nil); err != nil || got != nil {
		t.Errorf("no line: got %q, %v", got, err)
	}
	for _, bad := range []string{"servers:json:{", "servers:json:[1]", "servers:json:[{\"x\":1}]", "servers:json:[null]"} {
		if _, err := otherServers(bad, nil); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
}

func TestServersList(t *testing.T) {
	got := serversList([]string{`{"server_name":"Other","port":1}`}, testSecret, []sourceAcct{{"A", 47811}, {"B", 47812}})
	want := `{"server_name":"Other","port":1},` +
		`{"server_name":"A","server_addr":"http://u:` + testSecret + `@127.0.0.1","username":"u","password":"` + testSecret + `","port":47811},` +
		`{"server_name":"B","server_addr":"http://u:` + testSecret + `@127.0.0.1","username":"u","password":"` + testSecret + `","port":47812}`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// A fake helper: nothing runs as root here.
func TestRegisterSources(t *testing.T) {
	var scripts, lists []string
	run := func(script, list string) (string, error) {
		scripts, lists = append(scripts, script), append(lists, list)
		if len(scripts) == 1 {
			return "servers:json:[{\"server_name\":\"Foreign\",\"port\":9}]\nmaybe:x:1\n" + statusMark + "\ntaken C\nhave A\n", nil
		}
		return "ok A\nok B\ntodtm running\n", nil
	}
	res, err := registerSources(run, testSecret, []sourceAcct{{"A", 47811}, {"B", 47812}, {"C", 47813}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res.Registered, []string{"A", "B"}) || !reflect.DeepEqual(res.Taken, []string{"C"}) ||
		len(res.Failed) != 0 || res.ServersFailed || !res.Todtm {
		t.Errorf("result %+v", res)
	}
	if len(scripts) != 2 || lists[0] != "" {
		t.Fatalf("%d runs, first list %q", len(scripts), lists[0])
	}
	for _, s := range []string{"cat /pps/system/cfs/webdav/status", `"/accounts/1000/shared/C"`, `grep -q "app_name::sys.cfs.webdav.todtm"`} {
		if !strings.Contains(scripts[0], s) {
			t.Errorf("read script lacks %q", s)
		}
	}
	for _, s := range []string{"servers:json:[$TD_LIST]", "ln -s \"$APP/fs/mounts/B\" \"$S/B\"", "name::A\n", "app_name::${APP##*/}\n",
		"public::/accounts/1000/shared/B\n"} {
		if !strings.Contains(scripts[1], s) {
			t.Errorf("write script lacks %q", s)
		}
	}
	if strings.Contains(scripts[1], "name::C") || strings.Contains(scripts[1], testSecret) {
		t.Errorf("write script holds a taken name or the secret")
	}
	if !strings.HasPrefix(lists[1], `{"server_name":"Foreign","port":9},{"server_name":"A",`) || !strings.Contains(lists[1], `"port":47812}`) ||
		strings.Contains(lists[1], `"C"`) {
		t.Errorf("list %s", lists[1])
	}
	t.Logf("write script:\n%s\nTD_LIST=%s", scripts[1], lists[1])
}

func TestRegisterSourcesErrors(t *testing.T) {
	never := func(string, string) (string, error) { t.Fatal("the helper ran"); return "", nil }
	for _, c := range []struct {
		secret string
		accts  []sourceAcct
	}{
		{"short", []sourceAcct{{"A", 47811}}},
		{testSecret, []sourceAcct{{"a;rm", 47811}}},
		{testSecret, []sourceAcct{{"A", 80}}},
	} {
		if _, err := registerSources(never, c.secret, c.accts); err == nil {
			t.Errorf("%v: no error", c)
		}
	}
	// no mark: the helper said nothing useful
	_, err := registerSources(func(string, string) (string, error) { return "sh: not found\n", nil }, testSecret, []sourceAcct{{"A", 47811}})
	if err == nil {
		t.Error("no mark: no error")
	}
	// an unreadable servers list: no second run
	runs := 0
	_, err = registerSources(func(string, string) (string, error) {
		runs++
		return "servers:json:[oops\n" + statusMark + "\n", nil
	}, testSecret, []sourceAcct{{"A", 47811}})
	if err == nil || runs != 1 {
		t.Errorf("bad list: %v, %d runs", err, runs)
	}
	// every name taken: the servers list is not written
	runs = 0
	res, err := registerSources(func(string, string) (string, error) { runs++; return statusMark + "\ntaken A\n", nil },
		testSecret, []sourceAcct{{"A", 47811}})
	if err != nil || runs != 1 || !reflect.DeepEqual(res.Taken, []string{"A"}) {
		t.Errorf("all taken: %+v %v %d", res, err, runs)
	}
	// a script that did not say ok did not do it
	i := 0
	res, _ = registerSources(func(string, string) (string, error) {
		if i++; i == 1 {
			return statusMark + "\n", nil
		}
		return "fail A\nfail servers\n", nil
	}, testSecret, []sourceAcct{{"A", 47811}})
	if !reflect.DeepEqual(res.Failed, []string{"A"}) || !res.ServersFailed || len(res.Registered) != 0 {
		t.Errorf("fail: %+v", res)
	}
}
