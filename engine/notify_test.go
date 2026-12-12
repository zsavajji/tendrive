package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The text comes from the file the UI writes; a missing or short one falls back to English.
func TestNoteText(t *testing.T) {
	dir := t.TempDir()
	if title, body := noteText(dir); title != "Conflicts" || body == "" {
		t.Errorf("no file: %q, %q", title, body)
	}
	os.WriteFile(filepath.Join(dir, "conflict-note.txt"), []byte("Konflikte\n%1: Dateien haben sich geändert.\n"), 0o600)
	if title, body := noteText(dir); title != "Konflikte" || body != "%1: Dateien haben sich geändert." {
		t.Errorf("file: %q, %q", title, body)
	}
}
