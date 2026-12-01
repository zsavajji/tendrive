package main

import (
	"context"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"time"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/accounting"
	"github.com/rclone/rclone/fs/cache"
	"github.com/rclone/rclone/fs/operations"
	"github.com/rclone/rclone/fs/rc"
)

const (
	maxQueued    = 1000 // uploads not finished
	keepFinished = 20
)

// Upload is one file of an upload request (docs/protocol.md, section 4).
type Upload struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	File  string `json:"file"`
	State string `json:"state"`
	Bytes int64  `json:"bytes"`
	Size  int64  `json:"size"`
	Error string `json:"error"`

	path, dir string
	cancel    context.CancelFunc
}

func (e *engine) upload(req json.RawMessage) (any, error) {
	var r struct {
		Name  string   `json:"name"`
		Dir   string   `json:"dir"`
		Files []string `json:"files"`
	}
	if json.Unmarshal(req, &r) != nil || len(r.Files) == 0 {
		return nil, badRequest("upload needs name, dir and files")
	}
	if !masterOn(filepath.Join(e.data, "settings.ini")) {
		return nil, &Error{"disabled", "Tendrive is off: turn it on in the app"}
	}
	dir, ok := cleanPath(r.Dir)
	if !ok {
		return nil, badRequest("bad dir")
	}
	a, ok := e.account(r.Name)
	if !ok {
		return nil, notFound(r.Name)
	}
	// A Drive account's top level holds only "My Drive" and "Shared with me" (a combine remote, which
	// takes no files): a share to it goes into My Drive.
	if a.Type == "drive" && dir == "" {
		dir = "My Drive"
	}
	us := make([]*Upload, 0, len(r.Files))
	for _, f := range r.Files {
		if !filepath.IsAbs(f) {
			return nil, badRequest("not an absolute path: " + f)
		}
		st, err := os.Stat(f)
		if err != nil {
			return nil, &Error{"io", err.Error()}
		}
		if !st.Mode().IsRegular() {
			return nil, &Error{"io", f + ": not a file"}
		}
		us = append(us, &Upload{Name: r.Name, File: filepath.Base(f), State: "queued", Size: st.Size(), path: f, dir: dir})
	}
	e.mu.Lock()
	if len(e.queue)+len(us) > maxQueued {
		e.mu.Unlock()
		return nil, &Error{"busy", strconv.Itoa(maxQueued) + " uploads waiting already"}
	}
	ids := make([]string, len(us))
	for i, u := range us {
		e.nextID++
		u.ID = strconv.Itoa(e.nextID)
		ids[i] = u.ID
	}
	e.queue = append(e.queue, us...)
	run := !e.uploading
	e.uploading = true
	e.mu.Unlock()
	fs.Infof(nil, "upload %v to %q", ids, r.Name)
	if run {
		go e.runUploads()
	}
	return map[string]any{"ids": ids}, nil
}

// runUploads sends the queue one file at a time, and ends when it is empty.
func (e *engine) runUploads() {
	for {
		e.mu.Lock()
		if len(e.queue) == 0 {
			e.uploading = false
			e.mu.Unlock()
			if e.idle != nil { // with Tendrive off and no UI, the engine waited for these uploads
				e.idle()
			}
			return
		}
		u := e.queue[0]
		ctx, cancel := context.WithCancel(context.Background())
		u.State, u.cancel = "running", cancel
		snap := *u
		e.mu.Unlock()
		e.srv.Emit("upload", snap)

		err := e.send(ctx, u)
		cancelled := ctx.Err() != nil
		cancel()

		e.mu.Lock()
		switch {
		case err == nil:
			u.State, u.Bytes = "done", u.Size
		case cancelled:
			u.State = "cancelled"
		default:
			u.State, u.Error = "failed", err.Error()
		}
		u.cancel = nil
		e.queue = e.queue[1:]
		e.finishLocked(u)
		snap = *u
		e.mu.Unlock()
		switch {
		case err == nil:
			fs.Logf(nil, "upload %s %q to %q: done", u.ID, u.File, u.Name)
		case cancelled:
			fs.Logf(nil, "upload %s %q to %q: cancelled (%v)", u.ID, u.File, u.Name, err)
		default:
			fs.Errorf(nil, "upload %s %q to %q: %v", u.ID, u.File, u.Name, err)
		}
		e.srv.Emit("upload", snap)
	}
}

// finishLocked keeps u among the last finished uploads; call it with mu held.
func (e *engine) finishLocked(u *Upload) {
	e.finished = append(e.finished, u)
	if n := len(e.finished) - keepFinished; n > 0 {
		e.finished = append(e.finished[:0:0], e.finished[n:]...)
	}
}

// send copies u's file into its account, with an upload event at most twice a second.
func (e *engine) send(ctx context.Context, u *Upload) error {
	a, ok := e.account(u.Name)
	if !ok {
		return notFound(u.Name)
	}
	remote := served(&a)
	fdst, err := cache.Get(context.Background(), remote) // not ctx: the cache keeps the remote
	if err != nil {
		return err
	}
	// A remote that drops out of the cache is shut down (Dropbox's then refuses uploads). The
	// server's VFS pins its own; an account that is off has none.
	cache.Pin(fdst)
	defer cache.Unpin(fdst)
	fsrc, err := fs.NewFs(context.Background(), filepath.Dir(u.path))
	if err != nil {
		return err
	}
	group := "upload-" + u.ID
	ctx = accounting.WithStatsGroup(ctx, group)
	stats := accounting.StatsGroup(ctx, group)
	defer func() { _, _ = rc.Calls.Get("core/stats-delete").Fn(context.Background(), rc.Params{"group": group}) }()
	done := make(chan error, 1)
	go func() { done <- operations.CopyFile(ctx, fdst, fsrc, path.Join(u.dir, u.File), u.File) }()
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			if err == nil {
				// The server's directory cache would show the file only when it expires.
				_, _ = rc.Calls.Get("vfs/forget").Fn(context.Background(), rc.Params{"fs": remote, "dir": u.dir})
			}
			return err
		case <-tick.C:
			n := min(stats.GetBytes(), u.Size)
			e.mu.Lock()
			changed := n != u.Bytes
			u.Bytes = n
			snap := *u
			e.mu.Unlock()
			if changed {
				e.srv.Emit("upload", snap)
			}
		}
	}
}

func (e *engine) cancelUpload(req json.RawMessage) (any, error) {
	var r struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(req, &r) != nil {
		return nil, badRequest("upload.cancel needs id")
	}
	e.mu.Lock()
	for i, u := range e.queue {
		if u.ID != r.ID {
			continue
		}
		if u.cancel != nil { // running: runUploads finishes it
			u.cancel()
			e.mu.Unlock()
			return nil, nil
		}
		u.State = "cancelled"
		e.queue = append(e.queue[:i], e.queue[i+1:]...)
		e.finishLocked(u)
		snap := *u
		e.mu.Unlock()
		e.srv.Emit("upload", snap)
		return nil, nil
	}
	for _, u := range e.finished {
		if u.ID == r.ID {
			e.mu.Unlock()
			return nil, nil
		}
	}
	e.mu.Unlock()
	return nil, &Error{"not_found", "no upload " + strconv.Quote(r.ID)}
}
