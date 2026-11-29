//go:build qnx

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/rclone/rclone/fs"
)

// PPS: opening an object with ?wait makes a read block until the object changes (bb::PpsObject, "Appending
// \"?wait\" to the file system path defaults to blocking mode"); ?delta makes a read return only the attributes
// that changed since the last read, the first read giving the whole object (`cat "/pps/services/led/status?wait,delta"`
// in base-bb10-standalone docs/10-phone-access-and-install.md; QNX's PPS manual describes both). The reads are plain
// syscalls: a blocked one holds an OS thread, which Go's runtime tolerates. What a wake-up carries is not parsed:
// applyIcon reads the record, so a wake-up costs one small read and, only when icon_path is wrong, one write.
// Our own write wakes the watcher once more and finds nothing to do.

// watchIcon starts the watcher of an account's record, unless one runs. It ends when the object is gone or the
// account no longer wants an icon (disabled, renamed, removed, or `system`); applyIcon starts it again.
func (e *engine) watchIcon(name string) {
	e.iconMu.Lock()
	if e.iconWatch[name] {
		e.iconMu.Unlock()
		return
	}
	if e.iconWatch == nil {
		e.iconWatch = map[string]bool{}
	}
	e.iconWatch[name] = true
	e.iconMu.Unlock()
	go func() {
		e.iconLoop(name)
		e.iconMu.Lock()
		delete(e.iconWatch, name)
		e.iconMu.Unlock()
	}()
}

func (e *engine) iconLoop(name string) {
	rec := filepath.Join(e.recordsDir, name)
	var guard iconGuard
	for {
		fd, err := syscall.Open(rec+"?wait,delta", syscall.O_RDONLY, 0)
		if err != nil {
			return // no record: the next registration starts a watcher again
		}
		buf := make([]byte, 4096)
		for {
			n, err := syscall.Read(fd, buf)
			if err == syscall.EINTR {
				continue
			}
			if err != nil || n == 0 {
				break
			}
			if want, _ := e.iconWanted(name); want == "" {
				syscall.Close(fd)
				return
			}
			if e.applyIcon(name) && guard.fixed(time.Now()) {
				fs.Logf(nil, "icons: %s keeps being rewritten; waiting a minute", name)
				time.Sleep(iconWindow)
			}
		}
		syscall.Close(fd)
		if _, err := os.Lstat(rec); err != nil {
			return // the source is gone (removed, or a reboot)
		}
		time.Sleep(5 * time.Second) // a read that fails with the object there: do not spin
	}
}

// watchRecords wakes on a record appearing or going (?deltadir on the folder of the records: a read returns the
// names created and removed) and applies the icons: the app registers a source some time after the engine made the
// account, and a reboot empties the folder.
func (e *engine) watchRecords() {
	go func() {
		for {
			fd, err := syscall.Open(e.recordsDir+"?wait,deltadir", syscall.O_RDONLY, 0)
			if err != nil {
				fs.Logf(nil, "icons: cannot watch %s: %v", e.recordsDir, err)
				return
			}
			buf := make([]byte, 4096)
			for {
				n, err := syscall.Read(fd, buf)
				if err == syscall.EINTR {
					continue
				}
				if err != nil || n == 0 {
					break
				}
				e.applyIcons()
				time.Sleep(time.Second) // at most one pass a second, whatever the folder does
			}
			syscall.Close(fd)
			time.Sleep(5 * time.Second)
		}
	}()
}
