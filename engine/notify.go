package main

import (
	"os"
	"path/filepath"
	"strings"
)

// noteConflicts posts the Hub notification of a pin's conflicts when a run found new ones with the setting Ask and
// no UI connected (an open app asks itself, main.qml's checkConflicts), and deletes it once none are left.
func (e *engine) noteConflicts(name, p string, before, after int) {
	id := name + "|" + p
	switch {
	case after == 0 && before > 0:
		hubDelete(id)
	case after > before && conflictMode.Load() == "ask" && (e.srv == nil || e.srv.Clients() == 0):
		title, body := noteText(e.data)
		hubNotify(id, title, strings.ReplaceAll(body, "%1", p), name+"\n"+p)
	}
}

// noteText is the notification's title and text, in the phone's language: the UI writes them to
// conflict-note.txt in the data folder (the engine has no translations), title first, then the text with %1 for
// the folder.
func noteText(dir string) (title, body string) {
	var lines []string
	if b, err := os.ReadFile(filepath.Join(dir, "conflict-note.txt")); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				lines = append(lines, l)
			}
		}
	}
	if len(lines) < 2 {
		return "Conflicts", "%1: some files changed both on the phone and in the cloud. Resolve now?"
	}
	return lines[0], lines[1]
}
