package main

// Live sync (the setting liveSync): while the File Manager is open and the screen on, the offline folders follow the
// cloud closely. Every pin runs when it opens; then a pin runs when its account's change feed
// (rclone's ChangeNotify: Dropbox's long-poll, the change lists of Drive, OneDrive and Box) reports a
// change in it, or every liveEvery for an account with no feed. Changes on the phone are syncOnChange's.
// The File Manager sources follow the same feeds: a served account forgets its listings when it opens,
// then the folder a change is in (followSource).
// No real push: the services' webhooks need an address on the internet, which a phone has not.

import (
	"context"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/cache"
	"github.com/rclone/rclone/fs/rc"
	"github.com/rclone/rclone/fs/walk"
)

const (
	fmLook    = 3 * time.Second  // how often the navigator's state is read
	feedEvery = 10 * time.Second // a change feed's poll interval (Dropbox waits on its long-poll in each)
	liveEvery = time.Minute      // runs of a pin whose account has no change feed
)

// fmOpen says the File Manager (sys.perimeterbrowser) is running and the screen is on and unlocked, from
// the navigator's world-readable objects in navDir. Not "on screen": through launches, cards, active
// frames and app switches on the Passport (10.3.3), state's curr_window and fullscreen and the File
// Manager's own window_state each went stale in some session, against the system log's "pid N has the
// foreground". What held: the screen (idleMode::idle and isDeviceLocked::screenLocked with it off), and
// the File Manager's rundata_sys.perimeterbrowser.<id>, there while it runs (pooled once closed). That
// object appears a minute or so after a launch; until then a curr_window naming it counts.
func fmOpen(navDir string) bool {
	state := filepath.Join(navDir, "state")
	if ppsValue(state, "idleMode") != "not idle" || ppsValue(state, "isDeviceLocked") != "notLocked" {
		return false
	}
	if strings.HasPrefix(ppsValue(state, "curr_window"), "sys.perimeterbrowser.") {
		return true
	}
	m, _ := filepath.Glob(filepath.Join(navDir, "rundata_sys.perimeterbrowser.*"))
	return len(m) > 0 && ppsValue(m[0], "pooled") != "true"
}

// liveLoop starts the feeds of the pins and the sources when the File Manager is open with the screen on, and
// stops them after. A change of what they follow (a pin added or removed, an account turned on or off, the vault
// unlocked) starts them again.
func (e *engine) liveLoop() {
	var stop context.CancelFunc
	var running string // what the feeds follow (liveSet)
	var lastAll time.Time
	for range time.Tick(fmLook) {
		set := ""
		if liveSync.Load() {
			set = e.liveSet()
		}
		on := set != "" && fmOpen(e.navDir)
		if !on {
			set = ""
		}
		if stop != nil && set != running {
			stop()
			stop = nil
			fs.Logf(nil, "live sync: off")
		}
		if !on || stop != nil {
			continue
		}
		if time.Since(lastAll) >= liveEvery { // back and forth between apps runs them once a minute at most
			lastAll = time.Now()
			e.syncAll()
		}
		stop, running = e.startFeeds(), set
		fs.Logf(nil, "live sync: on, the File Manager is open")
	}
}

// startFeeds follows every served account's source and every pin of the enabled accounts until the
// function it gives is called.
func (e *engine) startFeeds() context.CancelFunc {
	ctx, cancel := context.WithCancel(context.Background())
	e.mu.Lock()
	for _, a := range e.accounts {
		if a.Serving {
			go followSource(ctx, a.Name, served(a))
		}
		if a.Enabled {
			for _, q := range a.pins {
				go e.follow(ctx, *a, q.Path)
			}
		}
	}
	e.mu.Unlock()
	return cancel
}

// liveSet names what the feeds follow, sorted: the served accounts ("account>" and the server's id, so a
// server started again is followed anew) and the pins of the enabled accounts ("account|path"); "" with none.
func (e *engine) liveSet() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	var ps []string
	for n, a := range e.accounts {
		if a.Serving {
			ps = append(ps, n+">"+a.serveID)
		}
		if a.Enabled {
			for _, q := range a.pins {
				ps = append(ps, n+"|"+q.Path)
			}
		}
	}
	sort.Strings(ps)
	return strings.Join(ps, "\n")
}

// follow makes the pin at p due whenever its account's change feed reports a change in it, or every
// liveEvery without a feed, until ctx ends. ponytail: a run's own uploads come back through the feed and
// run the pin once more (it finds nothing to do); and Drive misses a file deleted for good (not trashed)
// in a folder: the next timer's run or the next opening takes it.
func (e *engine) follow(ctx context.Context, a account, p string) {
	var notify func(context.Context, func(string, fs.EntryType), <-chan time.Duration)
	remote, err := pinRemote(&a, p)
	var f fs.Fs
	if err == nil {
		f, err = fs.NewFs(context.Background(), remote) // not ctx: the remote keeps it for its token refreshes
	}
	if err == nil {
		notify = f.Features().ChangeNotify
	} else {
		fs.Errorf(nil, "account %q: %q: live sync without a change feed: %v", a.Name, p, err)
	}
	if notify == nil {
		t := time.NewTicker(liveEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				e.markDue(a.Name, p)
			}
		}
	}
	// Drive and Box find a change's path from the folders they listed: list them all first, and a new
	// folder when the feed reports it, so a change in it is found too.
	listDirs := func(dir string) {
		_ = walk.ListR(ctx, f, dir, true, -1, walk.ListDirs, func(fs.DirEntries) error { return nil })
	}
	listDirs("")
	poll := make(chan time.Duration, 1)
	poll <- feedEvery
	notify(ctx, func(changed string, t fs.EntryType) {
		if t == fs.EntryDirectory {
			listDirs(changed)
		}
		fs.Debugf(nil, "account %q: %q: changed in the cloud: %q", a.Name, p, changed)
		e.markDue(a.Name, p)
	}, poll)
	<-ctx.Done()
	close(poll) // ends the feed
}

// followSource keeps the listings of an account's File Manager source (the WebDAV server of remote) up to
// date until ctx ends. It forgets them all first, for what changed while nobody looked; then the account's
// change feed makes it forget the folder a change is in, as rclone's own poll_interval would (off in
// engine.go: that one cannot be stopped at once, Dropbox holds its long-poll for minutes). The feed is on
// the server's own remote, so Drive and Box know the folders the File Manager listed. An account with no
// feed lists a folder again after a minute instead (dir_cache_time, engine.go).
func followSource(ctx context.Context, name, remote string) {
	forget := func(p rc.Params) {
		p["fs"] = remote
		if _, err := rc.Calls.Get("vfs/forget").Fn(context.Background(), p); err != nil {
			fs.Debugf(nil, "account %q: listings not forgotten: %v", name, err)
		}
	}
	forget(rc.Params{})
	f, err := cache.Get(context.Background(), remote) // not ctx: the remote keeps it for its token refreshes
	if err != nil || f.Features().ChangeNotify == nil {
		return
	}
	poll := make(chan time.Duration, 1)
	poll <- feedEvery
	f.Features().ChangeNotify(ctx, func(changed string, t fs.EntryType) {
		fs.Debugf(nil, "account %q: changed in the cloud: %q", name, changed)
		if t == fs.EntryDirectory {
			forget(rc.Params{"dir": changed})
		} else {
			forget(rc.Params{"file": changed})
		}
	}, poll)
	<-ctx.Done()
	close(poll) // ends the feed
}
