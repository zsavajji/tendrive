# Tendrive — plan

Google Drive as a source in the BlackBerry 10 File Manager: folders are listed when opened, files are
downloaded when tapped (no local mirror), and uploads, renames, deletes and new folders go back to Drive.

Written 2026-11-26. Gate results so far are in section 3. Every claim marked *gate* is unproven on the phone.

References:
- `../libs/bb-fme` — how a File Manager source is registered (the mechanism is undocumented; its README
  is the only source).
- `../base-bb10-standalone` — the rules for any BB10 app (`AGENT_CONTEXT.md` is the short form).
- `../bbmusic` — Google sign-in in a Cascades `WebView`; C++20 engine with libcurl.
- [Basket](https://github.com/doctorrokter/basket) — 2018 standalone Dropbox client: its OAuth paste flow
  and `bb.action.SHARE` target.

## 1. Design

```
File Manager ──► sys.cfs.webdav.todtm ──WebDAV──► bridge on 127.0.0.1 ──HTTPS──► Google Drive API
 (phone)          (phone's own resmgr)              (tendrive's headless engine)
```

### Why WebDAV

The File Manager accepts two kinds of source (bb-fme):

| | Method 1: local folder | Method 2: WebDAV via `todtm` |
|---|---|---|
| Who serves the files | a real folder on the phone | the phone's `todtm` resource manager, fetching over WebDAV |
| On demand | no: files must already be there (a sync) | yes: a folder is listed when opened, a file fetched when tapped |

On-demand needs something that catches "the File Manager opened folder X" as it happens. On QNX that is a
resource manager; an app cannot register one (it needs pathspace rights; root cannot run an installed
app's binaries), and QNX has no FUSE and no inotify. `todtm` is the only resource manager we can borrow,
and it only speaks WebDAV. So the bridge must be a WebDAV server that talks to Drive.

### Registration

bb-fme's `src/WebDavProvider.cpp` and `src/RootShell.cpp`, nearly unchanged, run as root through
`/bin/__root`:

1. Merge `{"server_name":"GoogleDrive","server_addr":"http://127.0.0.1/<random token>","username":"u","password":"p","port":<fixed>}`
   (the secret is the path, not the password: section 3, "A secret path") into the `servers` array of `/pps/system/cfs/webdav/status`, keeping other entries (BlackBerry Link's).
2. Publish `/pps/system/filesystem/remote/GoogleDrive` and the symlink `/accounts/1000/shared/GoogleDrive`
   pointing at `todtm`'s sandbox `fs/mounts/GoogleDrive`. Add `display_label::Google Drive` (*gate*: not
   tried on a WebDAV record).
3. Poke `/pps/services/webdav/control`.

Changes from bb-fme: fixed values (name, `127.0.0.1`, a fixed port, a random password generated at first
run and kept in `data/`); drop `LocalCopyProvider` and `SourceProvider`. The password is only for loopback
(any app can reach `127.0.0.1`), never a Google credential; it sits in plain text in the `status` PPS object.

### Engine (the bridge)

- A headless entry point: `_sys_run_headless`, `_sys_headless_nostop`, `_sys_headless_xlarge`; the
  `<id>.START` invoke target; reaches the navigator within 6 s; ignores the navigator's arguments; logs to
  a file.
- Started at boot by a recurring `bb.action.system.TIMER_FIRED` invoke every 6 minutes (not `STARTED`,
  which also fires after every install). The source is empty until the engine is up after a reboot.
- Plain HTTP on loopback: avoids the TLS 1.3 problem in bb-fme's README.
- Mozilla `cacert.pem` shipped as an asset (the phone's CA store is too old).
- Reads stream from Drive to the socket; uploads are written to a temp file in `data/` and then uploaded
  (resumable), so a failed upload can be retried.

### Sign-in

The phone's browser cannot complete Google's OAuth. Use Basket's flow (`assets/pages/AuthFlowPage.qml`),
adapted for Google:

1. A Google Cloud OAuth client of type **Desktop app**. The client id is compiled in with `-D`, never in
   a tracked file. Which client, to decide after gate 0.4. Google's rules, read on its pages 2026-11-27:
   - The Drive API costs nothing on the standard tier ("never produces charges"); over quota it answers
     403 or 429.
   - `drive` is a *restricted* scope (`drive.file` and `drive.appdata` are non-sensitive).
   - *Testing* status: at most 100 listed test users, and a consent expires 7 days after it is given.
     Fine for the gates only.
   - *In production, unverified*: tokens last, users see the unverified-app warning, and 100 new users
     in total over the project's lifetime (it cannot be reset).
   - Verification of a restricted scope is needed past that. The paid yearly security assessment is
     required when the app can reach the data "from or through a third-party server"; Tendrive keeps it
     on the phone, so by that wording it would not apply (Google's help page states it without the
     condition: ask before relying on it). Personal use and apps "used by only a few users, all known
     personally" need no verification.
   So for a release: one shared unverified client (100 users), or each user enters a client of their
   own in Tendrive's settings (what rclone recommends).
2. Authorization code + PKCE, redirect `http://127.0.0.1:<port>`, full `drive` scope. (The device-code
   flow allows only `drive.file` and `drive.appdata`; the implicit flow Basket uses is not allowed for
   installed apps.)
3. The user opens the URL in any modern browser. The redirect fails to load there, but its address holds
   `code=…`; the user pastes that URL into Tendrive, which exchanges it for a refresh token.
4. Try first (the owner, 2026-11-27: some browsers on the phone work and are fast enough): a browser on
   the phone itself. The redirect to `http://127.0.0.1:<port>` then reaches the engine, which is
   listening there, so nothing is pasted. `scripts/gate-signin.sh` tries this with rclone's own flow.
5. Then: the same flow in a Cascades `WebView` (bbmusic showed Google sign-in completes there; OAuth may
   still answer `disallowed_useragent`).

### UI

One page: sign in, register or unregister the source, engine status (an `OPTIONS` request to the port
answers "is it up"). All browsing happens in the File Manager. A "Share → Google Drive" target
(`bb.action.SHARE`, any MIME type) is optional, and required if `todtm` turns out not to send uploads.

## 2. The bridge: two candidate stacks

Both fill the same slot; gates 0.3 and 0.4 decide.

| | Go + rclone | C++20 |
|---|---|---|
| Drive client | rclone `backend/drive` | libcloudstorage (VideoLAN, LGPL-2.1, maintenance unverified) or our own on libcurl + OpenSSL (`armcap` patch) |
| WebDAV server | rclone `serve/webdav` | ours: handlers for the subset gate 0.1 logs, optionally on libmicrohttpd |
| Code to write | a Go `main`: base's `navigator_qnx.go` and `memlimit.go`, rclone embedded | the WebDAV server, plus the Drive client if libcloudstorage does not build |
| Memory | Go heap; likely needs the 128 MiB rlimit patch | `malloc` heap; likely fits the standard 30 MiB cap |
| Binary | tens of MB even trimmed | a few MB (bbmusic's probe: 2.4 MB stripped) |
| Risk | rclone's dependencies under go-qnx | our own WebDAV edge cases |

rclone command (trimmed build: the drive backend and `serve webdav` only, not `backend/all`):

```
rclone serve webdav gdrive: --addr 127.0.0.1:<port> --user u --pass <random> \
  --vfs-cache-mode writes --cache-dir <data>/vfs-cache --vfs-cache-max-age 1h
```

`writes`: reads stream from Drive, only uploads are buffered on the phone. Not `off` (fails on writes that
are not sequential), not `full` (caches reads: a mirror).

There is no C++ port of rclone. librclone (a C API over rclone) is still Go inside, with its runtime and
heap. A middle option: Go with `golang.org/x/net/webdav` (it speaks the protocol) and our own `FileSystem`
over the Drive REST API.

C++ engine modules, if chosen: `net` (HTTP/1.1 on loopback; `Content-Length`, chunked bodies,
`Expect: 100-continue`; a thread per connection), `dav` (OPTIONS, PROPFIND depth 0 and 1 with generated
`multistatus` XML, GET and HEAD with Range forwarded to Drive, PUT, MKCOL, MOVE, DELETE, LOCK only if
`todtm` sends it), `drive` (OAuth refresh, `files.list` by parent with paging, `alt=media`, resumable
upload, `files.update` for rename and move, trash, a path-to-id cache), `main` (from base's
`samples/engine-cxx20/main-headless.cpp`). Fuzz the HTTP parser and the Drive JSON handling.

Drive allows two files with the same name in one folder; a path cannot. Pick one rule (e.g. list the
extras as `name (2)`). Google Docs, Sheets and Slides have no file: hide them first
(`--drive-skip-gdocs`), export them later if missed.

## 3. Phase 0 gates

Cheapest first. A failed gate changes the plan, not the code.

| # | Gate | How | Pass |
|---|---|---|---|
| 0.1 | Does the File Manager work with Drive over WebDAV? | On the Mac: `rclone config` (a `drive` remote), then `rclone serve webdav gdrive: --addr 0.0.0.0:8081 --user u --pass p --vfs-cache-mode writes -vv`. Register it with **bb-fme unchanged** (WebDAV, HTTP). | Browse, folder of ~1000 files, open a PDF and a photo, a file over 50 MB, re-open (cached or fetched again?), copy a file out to Documents, paste/save into the source, rename, delete, new folder, `FilePicker` (CloudOnly) shows the source. **Log every request `todtm` sends** (methods, headers, PROPFIND properties) and keep it as a test fixture. |
| 0.2 | Does `todtm` mount a loopback server? | A WebDAV server on the phone (0.3's binary on a local folder, run over `ssh bb10rootx` after `pathtrust !`), registered as `http://127.0.0.1:<port>`. | The source mounts. If not, the bridge cannot live on the phone: see plan B. |
| 0.3 | Does rclone build for QNX? | Trimmed rclone in a Go `main`, go-qnx, base's `build-engine.sh` with its import check. | Runs on the phone; record size and peak memory while browsing a large folder and streaming 100 MB. |
| 0.4 | Headless under the cap? | The same binary as a headless entry point with `navigator_qnx.go` and `memlimit.go`. | Survives browsing; note whether it needs the 128 MiB patch. |
| 0.5 | Can the phone get a refresh token? | The paste flow of section 1; then the `WebView` variant. | A refresh token in `data/`. |

### Results (2026-11-27, Q10, 10.3.3)

**0.3, first half: rclone builds and runs.** rclone v1.76.0 with the `drive` and `local` backends,
`serve webdav` and `config`: `scripts/build-engine.sh` gives `build/tendrived`, 24.2 MB stripped, cgo on,
every import present in the phone's libraries. Nothing in go-qnx had to change for it to build. The patches
(`engine/patches/rclone/`, applied by `scripts/rclone-work.sh`):

- `qnx.patch`: nine build lines in rclone, so qnx takes the plain variants of the local backend (no
  lchmod, lchtimes, xattr, disk usage). Three more build lines in `adrg/xdg` are edited by the script.
- `www-authenticate.patch`, `destination.patch`: for `todtm` (see 0.2 below).
- `vfs-exists.patch`: `vfscache.Cache.Exists` answers from the cache's index instead of making an item
  and calling `stat`. A PROPFIND opens every file it lists, and a `stat` of a missing path costs about
  0.4 ms on the phone: it was half of a listing's CPU time.

Measured on the Q10 serving a folder of the phone (not Drive yet), through an ssh tunnel:

| | Value |
|---|---|
| Start (`help`) | 0.5 s |
| Idle | 7 MB of data |
| PROPFIND of 1000 files, first / again | 0.72 s / 0.49 s (3.7 s / 1.2 s before `vfs-exists.patch`) |
| 100 MB download | 13 s, bound by the tunnel's sshd; the engine used 13 % of a core |
| Memory, `--buffer-size 16Mi` (rclone's default) | 24 to 27 MB after one download |
| Memory, `--buffer-size 8Mi` | 16 to 19 MB after one download and a 30 MB upload; 24 MB with two downloads at once |
| Memory, `--buffer-size 0` | 8 MB throughout, same speed in this test |

So: 8 MiB buffers under the 128 MiB cap (the owner, 2026-11-27). The engine must read `RLIMIT_DATA` at
start and use a small buffer when it finds 30 MiB (a boot where it started before the memory patch):
three downloads at once with 8 MiB buffers would not fit there.

**0.2 passes: `todtm` mounts the engine on loopback** (Q10, engine serving `/root/tendrive/d` on
`127.0.0.1:8081`, registered by `scripts/gate-register.sh`). Through `/accounts/1000/shared/GoogleDrive`
from a root shell: list, read, write, new folder, rename and delete all reach the server. Not tried yet
in the File Manager itself. What `todtm` does (`slog2info`, its strings, and a `tcpdump` of `lo0`):

- **Started on demand** when the mount path is touched (bslauncher, entry point `CFSresmgr`); stops
  itself after 60 s idle. It reads the `servers` entry at start. The five `control` attributes bb-fme
  writes are logged as "Unrecognized PPS attribute" (it wants `msg` and `dat`): the poke only wakes it.
- **Offline without a network.** While the phone's status was `ip_ok::error_no_ip_gateway` it sent
  nothing and listed "offline and no entries" (`ls`: "Bad file descriptor"), although the server is on
  loopback. With the phone online it connected at the next listing. So the source is empty when the
  phone has no network at all.
- **Requests:** `OPTIONS /` before a listing; `PROPFIND` with no body (all properties), `Depth: 1` for a
  folder and `0` for a file, `Accept-Encoding: deflate, gzip`; `GET`; `PUT` with `Content-Length` and
  `Save-copy-on-error: true` (no chunks, no `Expect`); `MKCOL`; `MOVE`; `DELETE`. No `LOCK`.
- **Password:** it sends credentials only if the reply to `OPTIONS` contains the text
  `WWW-Authenticate: Basic` (or `Digest`) in that exact case. Go writes `Www-Authenticate`:
  `www-authenticate.patch`.
- **Rename:** its `Destination` header has no port (`http://127.0.0.1/sub/x`), which the webdav handler
  answers with 502: `destination.patch` keeps the path only.
- **Open:** it logs "No permissions received from webdav server" for every entry (a property it looks
  for; the name is not in its strings). Files show as `rw-r--r--`. Check in the File Manager whether
  paste, rename and delete are offered.
- **Speed through the mount:** listing 1000 files 6.9 s (0.7 s of it the engine); reading 100 MB 21 s.

TLS: Go finds no CA store on BB10, so the token request failed until `engine/roots.go` (Mozilla's
roots, as in base-bb10's Go sample).

**Drive end to end, first run** (Q10, signed in with `scripts/gate-signin.sh` through the Mac's browser,
then `scripts/gate-serve.sh gdrive:`). The File Manager shows the Drive root and the owner opened a file
from it (2026-11-27). From a root shell a 9 MB file read through the mount in 22 s, nearly all of it
waiting (next point).

- **Google's quota on rclone's shared client id:** calls come back `403 ... rateLimitExceeded` and
  rclone retries after 2, 4, 9 s: 15 to 45 s before a file's first byte. Not the engine. Every further
  Drive test needs the app's own client id (section 1, Sign-in); rclone also warns the shared one
  "will stop working during 2026".
  **With the owner's own client** (`.google-client`, a Desktop-app client in testing status; signed in
  again 2026-11-27): no rate-limit line in the log. Engine start to listening within a second; root listing
  through the mount 1.0 s; first byte of a file 1.1 s (9 MB) and 3.5 s (28 MB), whole files 3.3 s and
  9.9 s through the test tunnel; a file `todtm` already holds re-opens in 0.9 s.
- **TLS cipher:** Go had no assembly for AES-GCM on 32-bit ARM, and Google chooses AES-GCM whenever it
  is offered: it was 71 % of the engine's CPU time in a download. Fixed in the toolchain: go-qnx
  **1.27.4-1** has AES-GCM on NEON (now the pinned image in `docker/Dockerfile`). On the Q10,
  `scripts/bench-aead.sh`: AES-128-GCM 51.4 MB/s (4.7 before), ChaCha20-Poly1305 27.0. The 28 MB
  download through the test tunnel:

  | Engine build | CPU time (user) | Transfer after the first byte |
  |---|---|---|
  | go-qnx 1.27.4 | 7.2 s | 11.3 s |
  | 1.27.4, ChaCha20 only for TLS 1.3 (an `engine/tls.go`, since removed) | 2.3 s | 6.7 s |
  | go-qnx 1.27.4-1 | 1.5 s | 6.9 s |

  In the last profile decryption is 0.2 s of 1.66 s (`bsaesEncrypt8`, `gcmGhashNEON`); the socket calls
  are 0.76 s. The transfer is now bound by the tunnel or the network, not the engine.
- **`todtm` keeps a copy of every file it opens**, in its own sandbox:
  `/accounts/1000/appdata/sys.cfs.webdav.todtm.*/data/cfs/GoogleDrive/cache/<path>`, with its etag in
  `cache/.cfs/<path>/cfsmeta`. So "no local mirror" holds for folders, not for opened files. Its strings
  show a size limit (`CFS_CACHE_SIZE`) and entries being removed; the default size and when it evicts
  are not known. The File Manager has no way to drop one copy (deleting there deletes on Drive). Open:
  a "Free up space" action in Tendrive that removes that folder as root while `todtm` is stopped
  (*gate*: does `todtm` then fetch again cleanly?).
- **`GETURL`:** when a video is opened `todtm` logs "requesting GETURL", and a second client then asks
  the engine for the file with no credentials (401) before `todtm` fetches it itself. Probably the
  player being handed `http://127.0.0.1:8081/...`. Open: let it in (a token in the path?) or leave it.
- Engine memory: 11 to 14 MB of data with 8 MiB buffers while serving Drive.
- **Writes to Drive work** (root shell through the mount, the owner's go-ahead, 2026-11-27): new folder,
  a file written (uploaded 7 s after the copy: rclone's 5 s write-back), read back, renamed (a
  server-side move; 34 s, the quota again), file and folder deleted (to Drive's trash, rclone's default).
- A video opened from the File Manager plays (the owner), despite the 401 below.

**Second evening on the phone (2026-11-27, late), with the owner in the File Manager:**

- **Google documents and "Shared with me".** The owner wants them. The engine now serves the remote
  `all:`, rclone's `combine` of `gdrive:` ("My Drive") and `gdrive,shared_with_me:` ("Shared with me"),
  with `--drive-export-formats docx,xlsx,pptx` and no `--drive-skip-gdocs` (`scripts/gate-serve.sh`).
  A document has no size until it is exported: the listing says 0 and the webdav handler then sent 0
  bytes. `unknown-size.patch` streams the export instead. Two shared Sheets now arrive through the
  mount as Excel files of 13 and 6 KB, and `todtm` lists their real size once it holds a copy. Not seen
  yet: `todtm` as the first reader of a document it has never fetched (a reply with no
  `Content-Length`), and opening one in Docs To Go. Until first opened a document shows 0 B.
- **Cancel does nothing.** The progress service lists each transfer with `"cancel":1`, but with a watch
  on `/pps/services/progress/control` during a 28 MB download nothing was ever written there, and the
  owner could not press the dialog's Cancel. `todtm`'s "invalid progress control message" lines are
  its own updates. So the tap is lost in the File Manager (a Cascades app, probably blocked reading
  the file); nothing the engine can change.
- **Clearing `todtm`'s cache works.** With `todtm` stopped, its copy of a file and the file's
  `cache/.cfs/<name>` folder were removed as root; at the next open it fetched the file again. This is
  the "Free up space" action.
- **A slow first byte is per file and Google's:** 7 to 15 s for the .apk (inside Drive's download
  request), 1 s for the video. The File Manager shows "processing" meanwhile.
- **Video:** with a password the player's own request to the engine is refused (401, see `GETURL`
  above) and it plays `todtm`'s copy. With no password (one test) the player fetched the file itself in
  four GETs and `todtm` downloaded nothing: that is real streaming. What the owner calls strange (a
  screenshot): the portrait video is drawn over the File Manager's list, with no black background and
  no controls. It looks the same with and without the password, so the 401 is not the cause, and the
  player's "Failed to attach input. url=true" line comes before `GETURL` in both. Not known: whether
  the same file opened from the phone's own storage looks the same (then it is the previewer, not us).
- **A secret path instead of a password** (the owner's go-ahead, 2026-11-27): `todtm` takes a path in
  `server_addr`. `scripts/gate-register.sh` now registers `http://127.0.0.1/<32 hex digits>` and
  `scripts/gate-serve.sh` serves with `--baseurl /<token>` and no password. Through the mount: list,
  read, write, rename (201) and delete against the test folder, then Drive listed. Without the token
  the engine answers 404. The token is in the `status` PPS object, as the password was. Not seen yet:
  the media player streaming through the address `todtm` hands it. `www-authenticate.patch` is not
  needed in this form; kept for the password form.

Not done yet: the rest of 0.1 (paste, rename and delete from the File Manager's own menus, a large
folder, `FilePicker`), 0.4, 0.5 on the phone's own browser (the owner: later). The source is still registered:
`scripts/gate-register.sh off` removes it.

If 0.3 or 0.4 fails: the C++ stack. If 0.1 shows `todtm` sends no uploads: read-only source plus the
Share target.

## 4. Build steps (after the gates)

1. Repo layout as in base-bb10 (`02-architecture.md`): `app/`, `engine/`, `docker/Dockerfile`,
   `scripts/`, `build/` (git-ignored). Go engine: hyperberry's shape; C++ engine: phoenix's.
2. `docker/Dockerfile`: a pinned `bb10-cxx20` plus go-qnx or the C++ libraries, pinned by sha256.
3. Engine: host build and tests first (replay gate 0.1's request log), then the cross build.
4. UI: a `.so` with a `Qnx/Cascades` entry point (`docs/14-cascades-launcher.md`); before each build the
   QML checks (lupdate, `readonly property`, `check-qml-handlers.py`, `cascades-qmllint.sh`).
5. `bar-descriptor.xml`: a fixed `<id>`, `-buildIdFile`, every ELF `Qnx/Elf`; permissions `run_native`,
   `access_internet`, `access_shared`, the headless ones; the START and TIMER_FIRED invoke targets;
   bundle `headless-mem.zip` if the engine needs the 128 MiB patch.
6. Package, check `Package-Version` in the manifest. Install on the phone only when asked, each time.

## 5. Plan B: placeholders (only if gate 0.2 fails)

bb-fme Method 1 with a folder of 0-byte files mirroring the whole Drive tree, plus an invoke target whose
filter has `uris` = `file:///accounts/1000/shared/<folder>/` (`InvokeTargetFilter` accepts path prefixes).
A tap reaches Tendrive, which downloads the file over the placeholder and invokes the real viewer.

Gate 0.2b (about an hour): a registered folder holding a 0-byte `test.pdf`, a tiny app with that target
for `bb.action.OPEN` and `bb.action.VIEW`, MIME `*`. Tap it: does Tendrive get the invoke, or the PDF
viewer? Fallback: a custom extension (`report.pdf.gdrive`) so Tendrive is the only handler.

Costs against WebDAV: the whole tree mirrored and kept current by polling Drive changes (Basket's cursor
pattern); 0-byte sizes and no thumbnails; apps that index `shared/` may show broken placeholders
(unverified); uploads and deletes found by rescanning, where a bad scan can delete real files;
downloaded files stay on the phone.

## 6. Offline folders (planned, 2026-12-03)

A folder of an account that the user picks ("Keep offline") is kept as real files on the phone and synced
both ways with rclone bisync. The account's source stays on demand; this is the one exception to "no
local mirror", and the README and site must say so.

### Why a separate local folder

The source cannot show offline copies: with no network `todtm` lists it as empty without asking the
engine (section 3, "Offline without a network"). So the copy is a normal folder in `shared/`, next to the
account's entry:

```
Shared/
  Work           → the source (online only)
  Work offline   → real files: the pinned folders, one subfolder each
```

Merging both into one tree would be plan B (section 5) and is not worth it.

### Why bisync, not a one-way copy

Edits made offline must go back up. rclone v1.76 has bisync as an rc call (`sync/bisync`,
`cmd/bisync/rc.go`), the way the engine already calls `serve/start`: one more import, no new code to copy
files.

The rc parameter names are camelCase (`cmd/bisync/rc.go`):

- `conflictResolve: newer`, `conflictLoser: num`: the newer side keeps the name, the other is kept as
  `<file>.conflict1`. A wrong phone clock picks the wrong winner but loses nothing.
- `maxDelete: 50`, always passed: over rc the limit is the global `MaxDelete` (unlimited), not the
  CLI's 50 %. It stops a run that would delete more than half of either side (a wiped folder, a
  missing card).
- `resilient` and `recover`: a failed or cut run is retried next time instead of needing a resync.
- Drive: Google Docs have no size or hash; the pinned remote is `<name>,skip_gdocs=true:<path>` (a
  connection-string override, the account's own config untouched). They stay online only. A Drive
  account is served through `<name>.all` (combine); a pin goes to the drive remote under it, with
  `shared_with_me=true` added for a folder under "Shared with me".
- `workdir`: `<data>/bisync/`; its lock files and listings go with the account like the VFS cache.

### Engine

- Store: `tendrive_pinned` in the account's rclone.conf section, the pinned folders joined with `|`
  (paths below the account's served folder). Each pin's state in `<data>/bisync/state.json`: last run,
  last error, conflicts found, `needsResync`.
- Rules: only a subfolder, never the account's root (both sides are listed in full on every run). One
  run at a time across all accounts. A new pin runs with `resync` (cloud → phone, the local folder is
  empty); a run that ends needing a resync (rclone's exit code 7 case) sets `needsResync` and stops that
  pin until the user asks for it.
- When: at the start, when the network comes back (the `netCh` key going from "" to an interface), and
  every hour while the engine runs. No polling of the service in between (same rule as
  `poll_interval: 0`). An idle engine must still be allowed to stop: a running sync counts like
  `uploading` in `check`.
- Local folder: `/accounts/1000/shared/<name> offline/<last path element>` (two pins with the same last
  element get ` 2`). The space keeps it from clashing with another account's name (names match
  `^[A-Za-z0-9][A-Za-z0-9_-]{0,31}$`).
- Account changes, where the VFS cache is already handled: deleting an account asks whether to delete
  its offline folder too (it may hold edits not uploaded yet); a rename renames the folder and the
  workdir entries; a change of `tendrive_folder` (ftp, sftp, smb) unpins everything.
- Protocol (`docs/protocol.md`): `pin.add {name, path}`, `pin.remove {name, path, deleteLocal}`,
  `pin.sync {name, path?, resync?}`, and a `pins` list per `Remote` with the state above; an event when a
  run ends.

### UI

- On the account page: "Offline folders", a list with each one's last sync and conflict count, "Add"
  (a folder picker listing the account through the engine: `operations/list`), and per row "Sync now",
  "Remove" (keep or delete the local copy).
- A pin that needs a resync says so and offers it, with the warning that the cloud side wins.
- New strings into every translation.

### Gates

- 6.1 bisync on QNX: the lock file (it holds a PID), modtimes of files in `shared/` (precision, kept
  after a copy), memory of a run over a few thousand files under the 30 MiB cap.
- 6.2 Each service with `compare: size,modtime`: Drive, Dropbox, OneDrive, Box, MEGA, S3, WebDAV, FTP,
  SFTP, SMB. The bisync docs list known issues with Yandex. A service that fails gets `compare: size`
  or cannot be pinned.
- 6.3 A file edited on both sides, a file deleted on one side and edited on the other, a run cut by
  the network dropping, a pin of a folder later deleted in the cloud.
- 6.4 The media indexer and apps that scan `shared/`: do they hold files open or slow down a run?
- 6.5 Wi-Fi only: whether the interface name in the `netCh` key tells Wi-Fi from mobile data. If it
  does, add a "Wi-Fi only" setting; if not, leave it out.

### Decided while building (2026-12-08)

- bisync is called as a function (`bisync.Bisync`), not through `sync/bisync`: the rc wrapper sends
  every log line of the whole engine to a memory buffer for the run, then points the log away from
  our log file.
- The pins and their state are one file per account, `<data>/bisync/<name>/pins.json`, not
  `tendrive_pinned` in rclone.conf: one store is simpler, and bisync's listings hold the file names in
  plain text anyway.
- The copies are in `shared/Tendrive/<name>/`, not `shared/<name> offline/`: on the Q10 an app cannot
  make a folder in `shared/` itself (group `1000_shared` has `r-x` there; mkdir: permission denied). The
  root helper makes `Tendrive` once (root:1000_shared, 2770, like `documents/`); the engine makes the rest,
  so renames and removals need no root. `Tendrive` is reserved as an account name. No File Manager
  record for it (tried for an icon, 2026-12-08): the File Manager then took the folder for a cloud source,
  asked each file's sync state (`Inappropriate I/O control operation`) and offered no Paste.
- Gate 6.4 on the Q10 (the owner, 2026-12-08): the media indexer works with the offline folders in `shared/Tendrive`.
- Choosing a folder: the system FilePicker in SaverMultiple mode, opened in the account's File Manager folder; it
  returns `/accounts/1000/shared/<name>/<path>`. Its "New folder" cannot be hidden (no API for it).
- Gate 6.5 settled on the Q10: the default interface's PPS object says `type::cellular` (msm0) or `type::wifi`
  (bcm0), so "Wi-Fi only" is a setting; it holds the automatic runs only, not the ones the user asks for.
- Conflicts: the newer still wins at once, but the loser is named after its side (`<file>.cloud<n>`,
  `<file>.phone<n>`) and the app lets the user keep either version (`pin.conflicts`, `pin.resolve`).
- Lock files left in the workdirs are removed at the engine's start: only the engine uses them, so a
  lock there is from a process that died, and its listings are intact. That settles the lock-file part
  of gate 6.1.
