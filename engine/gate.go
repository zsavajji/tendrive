package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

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

// The offline folders' sync interval (pins.go, syncTimer), in minutes: one of syncChoices.
var (
	syncChoices = []int{15, 30, 60, 180, 360, 720, 1440}
	syncMinutes atomic.Int32
	syncReset   = make(chan struct{}, 1) // a new interval starts the wait again
)

func init() { syncMinutes.Store(60) }

// wifiOnly holds the automatic runs of the offline folders while on mobile data (pins.go, onMobile).
var wifiOnly atomic.Bool

// syncOnChange runs an offline folder's sync soon after its files change on the phone (pins.go,
// watchPins); on unless the setting says "false".
var syncOnChange atomic.Bool

// liveSync follows the cloud closely while the File Manager is open and the screen on (live.go); on unless the
// setting says "false".
var liveSync atomic.Bool

func init() {
	syncOnChange.Store(true)
	liveSync.Store(true)
}

// conflictMode is what a sync does with a file changed on both sides (pins.go, bisync): "ask" keeps the
// other version as a copy and the app asks, "keep" keeps the copy without asking, "local" and "remote"
// keep only the phone's or the cloud's version.
var (
	conflictModes = []string{"ask", "keep", "local", "remote"}
	conflictMode  atomic.Value
)

func init() { conflictMode.Store("ask") }

func syncInterval() time.Duration { return time.Duration(syncMinutes.Load()) * time.Minute }

func setSyncMinutes(n int) {
	syncMinutes.Store(int32(n))
	select {
	case syncReset <- struct{}{}:
	default:
	}
}

// loadSettings applies the saved settings; called once the config is readable (start, unlock).
func loadSettings() {
	v, _ := config.FileGetValue(settingsSection, "max_transfers")
	if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= maxTransfersCap {
		transfers.setLimit(n)
	}
	v, _ = config.FileGetValue(settingsSection, "wifi_only")
	wifiOnly.Store(v == "true")
	v, _ = config.FileGetValue(settingsSection, "sync_minutes")
	if n, err := strconv.Atoi(v); err == nil && slices.Contains(syncChoices, n) && n != int(syncMinutes.Load()) {
		setSyncMinutes(n)
	}
	v, _ = config.FileGetValue(settingsSection, "sync_on_change")
	syncOnChange.Store(v != "false")
	v, _ = config.FileGetValue(settingsSection, "live_sync")
	liveSync.Store(v != "false")
	v, _ = config.FileGetValue(settingsSection, "conflict_mode")
	if !slices.Contains(conflictModes, v) {
		v = "ask"
	}
	conflictMode.Store(v)
}

func (e *engine) settingsGet(json.RawMessage) (any, error) {
	return map[string]any{"maxTransfers": transfers.getLimit(), "syncMinutes": int(syncMinutes.Load()), "wifiOnly": wifiOnly.Load(),
		"syncOnChange": syncOnChange.Load(), "liveSync": liveSync.Load(), "conflictMode": conflictMode.Load()}, nil
}

// settingsSet saves and applies what it is given, at once: transfers already running are not cut, and
// a new interval counts from now.
func (e *engine) settingsSet(req json.RawMessage) (any, error) {
	var r struct {
		MaxTransfers *int    `json:"maxTransfers"`
		SyncMinutes  *int    `json:"syncMinutes"`
		WifiOnly     *bool   `json:"wifiOnly"`
		SyncOnChange *bool   `json:"syncOnChange"`
		LiveSync     *bool   `json:"liveSync"`
		ConflictMode *string `json:"conflictMode"`
	}
	if json.Unmarshal(req, &r) != nil ||
		r.MaxTransfers == nil && r.SyncMinutes == nil && r.WifiOnly == nil && r.SyncOnChange == nil && r.LiveSync == nil && r.ConflictMode == nil ||
		r.MaxTransfers != nil && (*r.MaxTransfers < 1 || *r.MaxTransfers > maxTransfersCap) ||
		r.SyncMinutes != nil && !slices.Contains(syncChoices, *r.SyncMinutes) ||
		r.ConflictMode != nil && !slices.Contains(conflictModes, *r.ConflictMode) {
		return nil, badRequest("settings.set needs maxTransfers (1 to " + strconv.Itoa(maxTransfersCap) +
			"), syncMinutes (15, 30, 60, 180, 360, 720 or 1440), wifiOnly, syncOnChange or liveSync (true or false), " +
			"or conflictMode (ask, keep, local or remote)")
	}
	if r.MaxTransfers != nil {
		config.FileSetValue(settingsSection, "max_transfers", strconv.Itoa(*r.MaxTransfers))
	}
	if r.SyncMinutes != nil {
		config.FileSetValue(settingsSection, "sync_minutes", strconv.Itoa(*r.SyncMinutes))
	}
	if r.WifiOnly != nil {
		config.FileSetValue(settingsSection, "wifi_only", strconv.FormatBool(*r.WifiOnly))
	}
	if r.SyncOnChange != nil {
		config.FileSetValue(settingsSection, "sync_on_change", strconv.FormatBool(*r.SyncOnChange))
	}
	if r.LiveSync != nil {
		config.FileSetValue(settingsSection, "live_sync", strconv.FormatBool(*r.LiveSync))
	}
	if r.ConflictMode != nil {
		config.FileSetValue(settingsSection, "conflict_mode", *r.ConflictMode)
	}
	if err := config.LoadedData().Save(); err != nil {
		return nil, err
	}
	if r.MaxTransfers != nil {
		transfers.setLimit(*r.MaxTransfers)
	}
	if r.SyncMinutes != nil {
		setSyncMinutes(*r.SyncMinutes)
	}
	if r.WifiOnly != nil {
		wifiOnly.Store(*r.WifiOnly)
	}
	if r.SyncOnChange != nil {
		syncOnChange.Store(*r.SyncOnChange)
	}
	if r.LiveSync != nil {
		liveSync.Store(*r.LiveSync)
	}
	if r.ConflictMode != nil {
		conflictMode.Store(*r.ConflictMode)
	}
	return e.settingsGet(nil)
}
