package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"

	"github.com/rclone/rclone/cmd/serve/webdav"
	"github.com/rclone/rclone/fs/config"
)

// The transfer limit (docs/protocol.md, "Settings"): at most maxTransfers GETs of a file and PUTs
// run at once, across all accounts, because each open file holds a read buffer. Listings and the
// other WebDAV methods are never held. The hook is engine/patches/rclone/transfer-gate.patch.

// settingsSection holds the app's settings in rclone.conf. Its name is outside nameRe, so load()
// never takes it for an account.
const settingsSection = "tendrive.settings"

const (
	defaultTransfers = 2
	maxTransfersCap  = 8
)

// gate counts the transfers running and lets the limit change at run time. A waiter sleeps on wake,
// a channel closed and replaced at every release and limit change, so it can also leave when its
// request is cancelled.
// ponytail: waiters race for a freed slot (not first come first served); a queue if starvation shows.
type gate struct {
	mu            sync.Mutex
	limit, active int
	wake          chan struct{}
}

var transfers = &gate{limit: defaultTransfers, wake: make(chan struct{})}

func init() {
	webdav.TransferGate = func(r *http.Request) (func(), bool) {
		if !transfers.acquire(r) {
			return nil, false
		}
		return transfers.release, true
	}
}

// broadcast wakes every waiter; with g.mu held.
func (g *gate) broadcast() {
	close(g.wake)
	g.wake = make(chan struct{})
}

// acquire waits for a free slot; false if the request is cancelled first (the client went away).
func (g *gate) acquire(r *http.Request) bool {
	for {
		g.mu.Lock()
		if g.active < g.limit {
			g.active++
			g.mu.Unlock()
			return true
		}
		wake := g.wake
		g.mu.Unlock()
		select {
		case <-wake:
		case <-r.Context().Done():
			return false
		}
	}
}

func (g *gate) release() {
	g.mu.Lock()
	g.active--
	g.broadcast()
	g.mu.Unlock()
}

func (g *gate) setLimit(n int) {
	g.mu.Lock()
	g.limit = n
	g.broadcast()
	g.mu.Unlock()
}

func (g *gate) getLimit() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.limit
}

// loadSettings applies the saved limit; called once the config is readable (start, unlock).
func loadSettings() {
	v, _ := config.FileGetValue(settingsSection, "max_transfers")
	if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= maxTransfersCap {
		transfers.setLimit(n)
	}
}

func (e *engine) settingsGet(json.RawMessage) (any, error) {
	return map[string]any{"maxTransfers": transfers.getLimit()}, nil
}

// settingsSet saves and applies the limit at once; transfers already running are not cut.
func (e *engine) settingsSet(req json.RawMessage) (any, error) {
	var r struct {
		MaxTransfers *int `json:"maxTransfers"`
	}
	if json.Unmarshal(req, &r) != nil || r.MaxTransfers == nil || *r.MaxTransfers < 1 || *r.MaxTransfers > maxTransfersCap {
		return nil, badRequest("settings.set needs maxTransfers, 1 to " + strconv.Itoa(maxTransfersCap))
	}
	config.FileSetValue(settingsSection, "max_transfers", strconv.Itoa(*r.MaxTransfers))
	if err := config.LoadedData().Save(); err != nil {
		return nil, err
	}
	transfers.setLimit(*r.MaxTransfers)
	return e.settingsGet(nil)
}
