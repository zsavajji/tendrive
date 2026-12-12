# Tendrive: handoff and test guide for agents

Written 2026-11-28 at the end of the first build session. Read this before touching the app or the phone.
It says what exists, what is verified, what is not, and how to test the rest. Everything marked
**unverified** has never run on a phone: the first package, 0.1.0.6, was installed on the Passport
(10.3.3.3216) on 2026-11-28 (`result::success`); T0 passed. The owner confirmed an SFTP account works (key auth); the engine
log shows `rlimit DATA: soft 134217728` (patched) and the engine at idle with that one account used 17M data
(`pidin mem`). Other tests not yet run.

**Q10, 2026-11-29 (0.1.0.9 to 0.1.0.11):** T0 to T3 pass (128 MiB patched; idle engine 7.9 MB data; rclone.conf
encrypted with a device key from the first start). T5 passes with 0.1.0.11: the picker opened Chromeberry
(`io.github.zsavajji.chromeberry`), Google accepted it with the owner's own Desktop client, the browser showed
the engine's "Signed in" page, rclone's Shared Drive question was answered in the app, and `GoogleDrive` was
created on port 47811 and registered in the File Manager. T7 passes for Drive: the File Manager lists "My Drive" and "Shared with me" with their files. A loopback capture showed the browser's extra request
(a favicon) a second later getting a reset from the stopped sign-in server: harmless. With 0.1.0.10 the
browser showed `ERR_EMPTY_RESPONSE` though the code arrived; the old in-app WebView failed at Google (the error
text was not recorded). T17: the app keeps the order (SFTP above GoogleDrive after a move), the servers list is written in that order, but
the File Manager does not follow it (it most likely sorts sources by name). An SFTP account made at 10:51 was
registered before its server answered (rclone took 9 s to connect): todtm probed it at once, logged
`invalid moffset ... for SFTP` and "No permissions received from webdav server", and kept the source broken
although the server then answered PROPFIND 207. Fixed in 0.1.0.15: a new source is registered only once serving
(one registered before stays while down).
On 0.1.0.20 (2026-11-29) the owner confirmed T3, T4, T5, T7, T8 and T9 pass on the Q10. The swipe-down menu
needed `app.setMenuEnabled(!asCard)` in main.cpp (it had been turned off before there was a menu). The boot timer's
re-register logs "already registered, registering it again" then "registered again". Not yet run on the Q10:
T6, T11, T13 to T16, T18 to T20 (T17: the File Manager does not keep the app's order).
T10 (Share): passes to SFTP; to a Drive account's top level it failed in 0.1.0.20 ("combine ... directory not
found": the top level holds only My Drive and Shared with me); 0.1.0.21 sends it to My Drive: passes (owner saw the uploads in Drive).
T6 for OneDrive passes (0.1.0.21 to 0.1.0.26): the owner's own Entra app (Web platform, secret Value, audience
AzureADandPersonalMicrosoftAccount), sign-in through Chromeberry to `localhost:53682`, and a File Manager upload
into `Documenti` reached OneDrive (vfsMeta `Dirty: false`). The source mounts only under a name that does not start
with "OneDrive" (now `TD-OneDrive`). Dropbox, Box and Yandex not yet tried.
T20 (account details) passes for GoogleDrive, TD-OneDrive and SFTP on 0.1.0.26, owner-confirmed. T13 at idle:
the engine used 11 MB data with 3 accounts right after a start (7.9 MB with none that morning), 15 MB after some
browsing. Under load (downloads through 4 connections at once, 128 MiB patched, 8 MiB buffers): 27 to 37 MB data,
no error, the engine stayed up. Not yet measured on an unpatched phone (30 MiB cap, buffers 0). But at the start
of the downloads the engine logged `bps_get_event failed` and its navigator loop ended for good (no more
NAVIGATOR_EXIT, network or invoke events): most likely EINTR from Go's preemption signal. 0.1.0.27 waits again
on EINTR and logs the errno otherwise. Re-run on 0.1.0.27 (14:20): 10 to 14 connections at once, up to 84 MB data,
no error and no `bps_get_event` line. Memory follows the open files (8 MiB read buffer each): about 15 at once
would near the 128 MiB limit. 0.1.0.28 uses 4 MiB buffers (owner's choice; not re-measured). T13 passes on the Q10 (patched), owner's call. T18 (own OAuth keys from Settings → OAuth keys) passes, owner-confirmed (Google and OneDrive keys in use). T23 (File Manager icons) on 0.1.0.34: the three sources show their service glyph in grey (owner: fine after making them 5 px smaller); after a todtm restart (SIGTERM, then the File Manager opened the sources) the icons stayed, owner-confirmed: T23 passes. T22 (parallel transfer limit, default 2) passes on 0.1.0.36: several
File Manager downloads at once, the engine peaked at 29 MB (84 MB before the limit and the 4 MiB buffers), todtm kept
only 1 to 3 connections open (it seems to wait for its own transfers rather than queue requests), every file
finished, no error in the log. T21 (restart dialog after a source change) passes, owner-confirmed. The File Manager's active frame is white and draws the
`81x81-color-*` files (the system's Device icon is purple there), the sources list the `81x81-grayscale-*` ones: our
light grey glyphs barely show on the frame. Since then the colour files hold the glyph in dark grey (80, 80, 80; the
owner's choice, no service colours); the grayscale ones stay light grey. Not yet seen on the phone.
T19 on 0.1.0.28: the boot timer started the engine locked (14:30, "vault: locked (passphrase)"); the unlock in the
app worked (14:40, 3 accounts) and the sources work after it. But from the reboot until the unlock there were NO
sources: PPS (`/pps/system/filesystem/remote/*`, the webdav `servers` list) is empty after a reboot and only the
app's once-per-run sync puts the sources back, which it skips while locked. Without a passphrase the sources also
came back only when the app was opened. Now an engine that starts unlocked registers them itself
(`engine/sources.go`, log lines `sources: ...`); with a passphrase they still wait for the unlock. Verified on
0.1.0.30: no passphrase, reboot at 14:58 without opening the app; the boot timer started the engine at 15:06:02 (the
15:00 fire did nothing, likely too soon after the boot), the servers were up by 15:06:28, and at 15:06:31 the engine
logged `sources: registered SFTP, GoogleDrive, TD-OneDrive` (records and links back, the UI never ran). todtm was
already running, so it knew none of them until its next start.
Cancelling many File Manager transfers left the File Manager stuck about 3 minutes while the engine was idle
(todtm still holding half-closed connections, CLOSE_WAIT): most likely todtm's own request timeouts.
T12 (per account Free up space and the cache size in Details) passes on 0.1.0.21, owner-confirmed, once todtm had
stopped: it stayed up from 11:25 to 12:06 despite its 60 s idle timer (the navigator then sent it SIGTERM and it
exited cleanly). 0.1.0.22 adds the stop-and-clear dialog after three refusals (not yet run).

Related: `PLAN.md` (the design and the gate results, written before the app), `docs/protocol.md` (the UI and
engine contract, the source of truth for the link), and the platform rules in
`../base-bb10-standalone/AGENT_CONTEXT.md` (read it; the rules below are its short form).

## 1. What Tendrive is

A BlackBerry 10 app (Cascades UI + headless Go engine, one `.bar`) that shows cloud storage accounts in the
phone's File Manager. Each account is an rclone remote served as its own WebDAV server on loopback; the
phone's own `todtm` resource manager mounts it as a File Manager source. The UI configures accounts
(sign-in, enable/disable, remove), registers the sources, and is a Share target.

```
File Manager --todtm--WebDAV--> 127.0.0.1:<port per account> (tendrived, headless) --HTTPS--> cloud
Cascades UI (libtendrive.so) <--NDJSON over loopback TCP + token--> tendrived
```

Decisions made with the owner (do not re-open without asking):

- One File Manager source **per enabled account**, named like the account (`/accounts/1000/shared/<name>`).
  Ports 47811 to 47842, assigned by the engine at creation, fixed afterwards: at most 32 accounts.
- Package id `com.zsavajji.tendrive` (never changes: a new id is another app, and uninstalling deletes data).
- Services: Google Drive, OneDrive, Dropbox, Box, Yandex Disk, Mega, WebDAV, FTP, SFTP (with key file), SMB, S3.
  Every OAuth service needs the user's own client key (Settings → OAuth keys; guide: `site/`, published at https://zsavajji.github.io/tendrive/keys/): without one
  an account cannot be added or signed in again (`no_key`). Accounts made with rclone's shared client keep working.
- Boot start: a 6-minute recurring timer, registered by its own setting, Settings (application menu) → "Start at boot" (`boot` in settings.ini; an install from before the setting existed takes the "Enabled" switch's value as the default). The "Enabled" switch off removes the timer, and on puts it back when "Start at boot" is on (T26).
- A Share target (card) uploads files into a chosen account and folder; SFTP key files are picked with a
  file picker and copied into the account.
- The memory patch (`headless-mem` addon, 30 MiB cap to 128 MiB) is offered only on the About page.
- gcc 4.8.3 with `-std=gnu++11`, UI as a `.so` started by the Cascades launcher (`Qnx/Cascades`).

## 2. Repository map

| Path | What |
|---|---|
| `engine/` | Go engine. `engine.go` (accounts, config steps, serving, list), `clients.go` (OAuth client keys), `gate.go` (the transfer limit, `settings.*`), `vault.go` (encrypted `rclone.conf`, passphrase), `upload.go`, `server.go` (NDJSON link), `navigator_qnx.go` (BPS: exit, network, invoke events), `icons.go` + `icons_qnx.go` (File Manager source icons, PPS watchers), `memlimit.go`, `main.go` (`tendrived rclone ARGS` = plain rclone, anything else = the service), `engine_test.go`, `patches/` (rclone, sftp) |
| `app/src/` | C++: `main.cpp`, `EngineLink` (link + engine start), `Source` (root registration of File Manager sources, the "Start at boot" timer, free-up-space), `Share` (the card), `MemoryPatch` |
| `app/public/icons/` | the File Manager's source icons, one folder per service type and `tendrive`, four PNGs each (generated by `gen-icons.py`; packed as public assets, `engine/icons.go` points the records at them) |
| `app/assets/` | QML pages (`main.qml` holds the application menu: Settings and About; `SettingsPage` (Start at boot, passphrase, the OAuth services), `ServiceKeyPage` + `KeyEntry` (one service's own key), `AccountPage` with `DetailRow` (account details)), `hub.js` (shared state, reply routing by id), `services.js` (the service table), `errors.js`, `images/` (icons; generated, see below) |
| `app/helper/td-install-patcher.c` | root helper for the memory patch (copied from the template) |
| `app/translations/` | `tendrive_<lang>.ts` for it, fr, de, pl, ru, uk, hi, vi, id (the strings of the app, 255 each) |
| `art/services/` | the owner's service logos as SVG (kept out of `assets/`: everything there is packed into the `.bar`) |
| `scripts/` | `build-engine.sh`, `build-app.sh`, `test-engine.sh`, `gen-icons.py`, `push.sh`, `gate-*.sh`, QML lint scripts |
| `docs/protocol.md` | the UI/engine contract |
| `build/` | git-ignored output: `tendrived`, `tendrive.bar`, `app-buildid.txt`, `icon-preview/` |

Secrets: `.google-client` (client id line 1, secret line 2) is git-ignored and only read by `scripts/gate-signin.sh`. Never
print it, log it or copy it into a tracked file. The engine's WebDAV secret lives in `data/webdav.secret` and
in the phone's `webdav/status` PPS object; never paste it in notes (scripts mask it with `sed`).

## 3. Rules for any agent working on the phone

These come from the template and the owner; they are not negotiable.

- **Say "builds", not "works", until a phone confirms.** State what was verified, on which phone and build.
- **The phone is read-only** except the scratch folder `/root/tendrive`. **Ask the owner before every
  install** of a `.bar` or addon and before any change outside that folder, each time (approval does not
  carry over). Never restart a system process (restarting `authman` broke every app launch until a reboot).
  Ask before a reboot. The one exception: the app may stop the File Manager's WebDAV service `todtm` (SIGTERM to its
  pids only, never by name, never SIGKILL) in two places: the "Free up space" dialog (stop and clear) and the "Restart the
  File Manager's cloud service?" dialog after a source was added, removed or renamed (stop only, no cache touched); the owner
  approved both on 2026-11-29. It is the only system process the app may stop.
- `ssh bb10rootx` reaches whichever phone is on the USB cable. Check which: `grep modelname
  /pps/services/deviceproperties`. Phones seen: the Classic, the Passport (0.1.0.6, SFTP
  account) and the Q10 (0.1.0.9 installed 2026-11-29; its old gate source `GoogleDrive` was removed then
  with `scripts/gate-register.sh off`, the servers list holding only that entry).
- The phone has no `head`, `tr`, `uniq`, `printf`, `diff`, `sqlite3`, `grep -A`. Copy files off and filter on
  the Mac.
- **Every build handed over needs a new build id** (`build-app.sh` does it through `-buildIdFile`); the
  installer keeps the old app when the version is unchanged. Check `Package-Version` in the manifest.
- Never remove a workaround the phone proved because it looks redundant.
- No signing, no debug tokens, no OS-version checks, no "without root" fallbacks: every phone is rooted and
  runs 10.3.3.
- Never run `tendrived` bare from a root shell (it is the service, takes `$HOME` as its data folder and does
  not exit). For a test run use `--data DIR`, or `tendrived rclone ...`. `scripts/push.sh` checks a binary
  with `rclone -h` for that reason.
- Sub-agents: one at a time, brief with exact files and a definition of done, review their diff.

## 4. Build and test commands (host, Docker needed)

```sh
scripts/test-engine.sh                # go vet + go test -race in the build image; ~4 s when cached
scripts/build-engine.sh               # build/tendrived for qnx/arm + the check that every import exists on the phone
scripts/build-app.sh                  # QML checks, UI .so, build/tendrive.bar; prints Package-Version
uv run --script scripts/gen-icons.py  # regenerates app/assets/images (needs uv, Pillow, ImageMagick `magick`)
```

Order: engine first (`build-app.sh` packages whatever `build/tendrived` is there). Last known state
(2026-11-28): engine tests pass; `build-app.sh` reports `10 documents, 37 handlers, 0 problems`, package
0.1.0.6 (13.0 MB), `tendrived` 37 MB.

The engine tests (`engine/engine_test.go`) run the test binary as the engine on a temp `--data` and cover:
wrong token refused, a `local` account created and served (PROPFIND with the secret OK, wrong password
refused), `remote.set` off closes the port and survives a restart, `list`, `upload` with events,
`remote.delete`, bad name, SFTP key conversion, the `tendrive_*` config keys surviving rclone's save and
reload, port in use, an account that never answers while `status` still answers, password obscuring,
unfinished creates removed at start, the hidden `<name>.all` combine remote; the OAuth client chain and
`clients.get/set` (`clients_test.go`); the vault (`vault_test.go`): encrypted file, migration of a plain one, a lost key,
passphrase mode (locked after a restart, `locked` and `bad_passphrase`, change, back to a device key) and
`tendrived rclone` reading the config. The tests read `rclone.conf` through `confText`/`writeConfText` (engine_test.go),
which decrypt with the data folder's `vault.key`.

## 5. Phone paths and logs (verify each; marked where a path is a guess)

| What | Where |
|---|---|
| Engine log | `<data>/logs/tendrived.log` (previous kept once it passes 1 MB; panics and out-of-memory traces are appended to it). A file `<data>/verbose` raises rclone's level from NOTICE to INFO |
| UI log | `<data>/logs/ui.log`; `qDebug`/`qWarning`, QML errors included |
| QML self check | a file `<data>/check-qml` makes the app compile every QML document at start and log `check-qml: <file> ok/FAILED` |
| Link file | `<data>/engine.json` (`port`, `token`, mode 0600; removed on a clean stop) |
| Config | `<data>/rclone.conf`; per-account keys `tendrive_port`, `tendrive_off` |
| Secret | `<data>/webdav.secret` |
| VFS cache (pending uploads) | `<data>/cache/` |
| The "Enabled" switch (`master`) and sync state | `<data>/settings.ini` (`master`, `previous`, `signature`) |
| `<data>` | the app sandbox's `data/`, i.e. `$HOME` of the app. **Unverified path:** look for `/accounts/1000/appdata/com.zsavajji.tendrive*/data` (and `.../appserv/...`) as root before assuming |
| Memory patch report | `/accounts/1000/shared/documents/tendrive-memory-patch.txt` |
| Patch addon | `/var/addons/headless-mem/` (present on the Classic already); log lines `[HMEM]` in `/var/log/installer.log` |
| File Manager source objects | `/pps/system/filesystem/remote/<name>`, symlink `/accounts/1000/shared/<name>`, servers list in `/pps/system/cfs/webdav/status` (line `servers:json:[...]`) |
| todtm | process `sys.cfs.webdav.todtm.*`; sandbox under `/accounts/1000/appserv/` and `/accounts/1000/appdata/`; its file cache `.../data/cfs/<name>/cache/<path>` |
| Navigator log | `slog2info | grep navigator` (headless launch problems show only there) |

Before reading any log, check its time and that it comes from the build in question.

## 6. Installing a build (only with the owner's go-ahead, every time)

Use the installer's PPS job (AGENT_CONTEXT.md section 9, script form
`../base-bb10-standalone/samples/phone/install-phone.sh`):

```sh
scp build/tendrive.bar bb10rootx:/var/rootdata/tendrive.bar
ssh bb10rootx '
  chmod 644 /var/rootdata/tendrive.bar
  J=/pps/system/installer/upd/current/job.tendrive.bar
  (umask 000; touch $J; chmod 666 $J)
  echo "action::install"                          >> $J
  echo "package_location::/var/rootdata/tendrive.bar" >> $J
  echo "extras::"                                 >> $J
  i=0; while [ $i -lt 60 ]; do grep -q "result::" $J && break; sleep 2; i=$((i+1)); done
  grep -E "result::|actual_version::" $J
  rm -f /var/rootdata/tendrive.bar $J'
```

Pass: `result::success` and `actual_version::` equal to the manifest's `Package-Version` (it must have gone
up). An install closes the app and its engine; data survives an upgrade.

## 7. Test matrix for the first phone run

Do these in order; stop at the first failure and report it with the log lines. Each test says what to look
at and what counts as a pass. Nothing here has been run yet.

**T0. Preconditions.** Which phone and OS build (`deviceproperties`). `/var/addons/headless-mem` present?
Gate source `GoogleDrive` absent from `/pps/system/filesystem/remote/` and from the servers list (else it
collides with a default account name). Network up (todtm shows an empty source with no network).

**T1. Install and first launch.** Install; tap the icon. Pass: the app opens within a few seconds (it starts
through the Cascades launcher: `ui.log` should show `main` within about 0.2 s of launch) with the cloud
icon, dark theme in the app's blue, and no quit. If it quits at start or a page never opens, it is a QML
error: create `<data>/check-qml`, relaunch, read `ui.log`.

**T2. Engine starts headless.** Main page line reads "Engine 1.0.4, rclone v1.76.0" and not "The engine is
not running". On the phone: `pidin arg | grep tendrived`; `tendrived.log` shows the version line, the
`rlimit DATA: soft ..., hard ...` line (**expect 134217728 on the Classic with the addon**; 31457280 means
not patched), `buffer size`, `N accounts`. The navigator must have been reached within 6 s (no "slain" in
`slog2info | grep navigator`). Record the engine's real memory (`pidin -p <pid> mem` or similar) at idle.

**T3. Link and token.** `engine.json` exists mode 0600; a wrong token is refused (covered on the host; only
spot-check). About page shows the engine's `memMB`. Pass if it shows 128 on a patched phone and, on an
unpatched one, the "Install the memory patch" offer appears (see T11).

**T4. Add a WebDAV or local-style account (no OAuth).** Add service, WebDAV, fill url/user/pass for a server
you control, name it. Pass: the account appears in the list enabled; `tendrived.log` shows `created, port
47811` and the server started; PROPFIND against `127.0.0.1:47811` with user `u` and the secret answers 207
(the secret is in `webdav/status` or `data/webdav.secret`; do not print it).

**T5. Google sign-in in a browser (the key unknown).** The sign-in page has no WebView (the system WebKit is too old
for Google): it shows a text and an "Open in browser" button (also an action), and lists the apps that open http
links by itself when it opens and again when the sign-in URL changes (`bb.action.OPEN` query by URI, target types
application and card; one app opens at once; none falls back to `sys.browser`; `sys.browser` is dropped from the
list when another app is there; the last choice is preselected). Add service, Google Drive. Record which apps
are listed (Android browsers? the phone's Browser?), whether the chosen one reaches
`http://127.0.0.1:53682/auth?state=...` (the engine's sign-in server on the phone's loopback), whether Google
accepts it (`disallowed_useragent` is the failure to watch for), and which browser completes the sign-in. Pass:
the page closes by itself, a `Google Drive` account appears, `rclone.conf` has a token (do not print it). Also
test **Back** during sign-in: it must cancel (`signin.cancel`) and leave no account. After the first start of
this build, `cookieCollection.db*`, `hsts.db` and `WebpageIcons.db` must be gone from the app's `data/` (the
old WebView's files; `certificates/` was left alone, it may be the WebView's too).

**T6. Other OAuth services** (OneDrive, Dropbox, Box, Yandex): same as T5 with your own client key for each service.
Dropbox and Yandex sign in with PKCE: save the key with the Client ID only (secret empty), add the account and sign in; then save
the same key with its secret and Sign in again. Record which of the two each service accepts, and for Dropbox whether turning the
app's Allow public clients to Disallow makes the sign-in fail, with the exact message.
Record which services work, which are rate limited. The engine answers rclone's obvious setup questions itself (log lines
`account "x": answered config_type = onedrive`): OneDrive `config_type` (OneDrive Personal or Business), `config_driveid` (its own
default, the user's main drive) and `config_drive_ok`; Google `config_change_team_drive` (no). The phone must show none of them: after the
browser says "Signed in" the account is just created. With the **Advanced setup** switch on in the form (Drive and OneDrive only, default
off, with a grey line saying what it allows) those questions do come, on the plain-text `QuestionPage`: no rclone value (ids such as
`Bundles_...`) as a row title, the first line of rclone's help as the title and the rest as the description, no leading blank
lines, and for a question with a list and free text (Drive's Shared Drive, OneDrive's drive) the list first, then "Or type it:" and a field
(Next only for that field); tapping a row answers at once. Also T5/T6: a **failed sign-in** (a wrong OneDrive secret, an expired code, a
declined access, a wrong client id; Back is not a failure) shows the dialog "Sign-in failed" with a plain hint when
one matches (`signinHint` in `errors.js`: AADSTS7000215, AADSTS700025, AADSTS70000 or "code has expired", userAudience or
AADSTS50020, redirect_uri_mismatch or AADSTS50011, invalid_client, access_denied, `timeout`) and then "Details: <engine text>", one OK
button. Check it is still there after the app was in the background (the browser) while the failure came: **unverified**, the docs
say only that a SystemDialog is application-modal, so it should belong to the app's window.

**T7. File Manager source.** Turn on "Enabled" (main page). Pass: `/accounts/1000/shared/<name>` is a symlink,
`/pps/system/filesystem/remote/<name>` exists, the servers list holds one entry per enabled account (and
other apps' entries untouched), and the message "The File Manager shows the change about a minute after it
was closed" appears if `todtm` was running. Close the File Manager for a minute, open it: the source
appears; open a folder, open a file, rename, delete, new folder, copy a file into it. **Add a second
account and check both sources show and work at once**: whether `todtm` accepts several servers is the
biggest unproven part of the one-source-per-service design.

**T8. Enable/disable.** Switch an account off: its port closes (the source stays in the list but empty or
failing: note what the File Manager shows), `rclone.conf` has `tendrive_off = true`; survives an engine
restart. Switch on: it serves again. Remove (with the confirmation): account, its `<name>.all`, VFS cache
folders and, after a sync, its source and symlink are gone. A real folder in Shared with the same name must
be left alone and reported ("The name is already used...").

**T9. Start at boot and restarts.** Swipe down from the top: the menu has Settings and About. Settings, "Start at boot" is
its own setting (`boot` in `settings.ini`; default the "Enabled" switch's value on an install from before). On: `ui.log` shows
`boot timer: registered`; **every later start of the app** must show `boot timer: already registered, registering it again`
then `boot timer: registered again` (the registration is refused with BadRequest, `2 12292`, while the timer stands; the app
removes it and registers once more) and no `failed` line. Off: `boot timer: removed`, and the next start of the app logs
nothing about the timer. "Start at boot" on, "Enabled" off: the timer is removed (T26). Swipe the app away: the engine
keeps running. Kill the engine (`slay tendrived` from the root shell is acceptable, it is our own process): the next timer
fire (up to 6 minutes) starts it. Reboot only with the owner's approval; expect the engine up about 4 to 6
minutes into the boot (an unsigned app cannot run before root is up) and, without a passphrase, the sources back a few
minutes after that, **before the app is opened**: `tendrived.log` has `sources: registered A, B` (after the accounts
serve, up to 60 s), `/pps/system/filesystem/remote/<name>` and `webdav/status` are filled again, the symlinks exist, and
the File Manager lists them. Needs "Enabled" on and the root helper; with a passphrase see T19.
The log says `sources: taken X` for a name something else on the phone uses, `sources: no root helper` without AutoRoot. Then
open the app: its first sync must change nothing (no toast, no restart dialog). With the setting off, the engine
stays down after a reboot until the app is opened.

**T10. Share target.** From another app (Documents, a photo) Share. Pass: Tendrive is in the list (the
descriptor uses `card.composer`; if it is missing, try `card.picker` first), the card shows enabled
accounts, a folder page lists folders, "Upload here" starts an upload, progress shows, closing the card
does not stop it, and a second share after the card was pooled is clean. Test one file and several files.
The file shows up in the cloud account.

**T11. Memory patch (only on an unpatched phone, or if `memMB` is under 100).** About page offers the patch;
install (needs root helper `__root`); success text, `[HMEM]` lines, report file in Documents. Then "Close
Tendrive": the UI quits itself and `tendrived` is slain by a detached root command about 3 s later. Reopen:
`rlimit DATA` is 134217728. Check no other Cascades app was closed (the design avoids `slay` by the name
`cascades`).

**T12. Free up space.** With `todtm` stopped (File Manager closed a minute), the home page's action clears
every account's cache folder under todtm's data; the account page's overflow action "Free up space" clears
only that account's folder (the others keep theirs). With `todtm` running both must say so and do nothing.
On the 1st and 2nd refusal in a row the toast says so; on the 3rd (and later) there is no toast and a dialog
asks "Stop the File Manager's cloud service?" (it warns that files saved to the sources in the File Manager that
have not finished uploading will be lost). Cancel does nothing (the counter stays at 3, so the next try asks again).
"Stop and clear" runs a root script that sends SIGTERM to todtm's pids (found with `pidin -f an`, never by name),
waits up to 10 s for them to go (no SIGKILL, ever), and only then clears the caches of the accounts asked about;
if todtm is still there the toast says the service did not stop and nothing is cleared. The counter is in memory
and resets after any clear that ran and after a stop-and-clear. How to check: `slog2info` shows todtm's "Exiting
from signal: software termination signal" (a clean exit), the cache folder under
`/accounts/1000/appdata/sys.cfs.webdav.todtm.*/data/cfs/<name>/cache` is gone, and todtm starts again by itself
when a source is opened in the File Manager (files still open or uploading there were lost: say so to the owner).
Next open of a file fetches it again cleanly. The account page's Details has "File Manager cache": "Loading…"
then the size when the page opens (compare with `du -sk` of
`/accounts/1000/appdata/sys.cfs.webdav.todtm.*/data/cfs/<name>/cache` as root: KB x 1024, shown as KB/MB), "Empty"
when the folder is absent or after clearing (no reopen needed), "Not available right now" without root or while a
sync or clear runs. Measuring shows no toast and leaves the page's and home page's actions enabled again.

**T13. Limits.** Memory with several accounts under the 30 MiB cap if you can test an unpatched phone: three
simultaneous downloads must not kill the engine (buffers are 0 under 100 MiB, 4 MiB at 100 or more; 8 MiB until 0.1.0.27). Idle
CPU and radio: the engine must not poll (Drive change polling is off but with live sync, while the File Manager is open
and the screen on; the fs cache check is hourly).

**T14. Languages.** Set the phone language to each of it, fr, de, pl, ru, uk, hi, vi, id and open the pages: no
missing glyphs (Devanagari, Cyrillic), no layout overflow in long languages on the 720x720 screens. Strings
in `.js` files (service names, error texts) are translated through `qsTr` in those documents; whether that
works at run time is unverified. The translations are machine-made: only the Italian was read through.

**T15. Screens.** Check on 720x720 (Q10, Classic) and, if a phone exists, a tall one (Z10, Z30). The Passport
is untested: say "builds; not tried on a Passport".

**T16. Edit an account.** Add an SFTP account, open it in Tendrive and choose Edit.
The form holds its host, port and user; the password says "Saved — leave empty to keep". Rename it:
File Manager shows the new name and no longer the old one. Change the
password and save: the account serves again (the log has `account "..." updated`). Change the host or
port to another server: the log has `server key pinned` again. Check an empty password keeps the old one
and a wrong new name or a taken one shows an error and changes nothing.

**T17. Reorder accounts.** With two or three accounts, long-press a row: "Move up" and "Move down" appear
(nothing happens at the ends). Move one up and one down: the app list follows at once, and it keeps
the order after closing the app and after killing and restarting the engine. With "Enabled"
on, wait for the sync message and close the File Manager for a minute: does it show the sources in the
same order, or does it sort them itself (by name)? Unknown: record which. A new account comes last; a
renamed one keeps its place.

**T18. Own OAuth keys.** Swipe down, Settings, OAuth keys: the five services are listed, each saying where its key comes from ("Your key" or "No key"); the rows are disabled and say "Locked" while the engine is locked. Tap one: its page shows the redirect URL to register (Google, Box, Yandex
`http://127.0.0.1:53682/`; OneDrive, Dropbox `http://localhost:53682/`; the text can be selected and copied). Dropbox's page, and the Add service form of Dropbox without a key, also say to set the app's OAuth 2 → Allow public clients to Allow; no other service shows that line. Enter your own
Google client id and secret, Save: the line says "Your key", and going back to the list shows "Your key" on that row and the secret field says "Saved — leave empty to keep". Add
service, Google Drive: it says "Uses your own key". Add the account and sign in. Read the config on the phone with
`tendrived rclone config show --config <data>/rclone.conf` (it finds `vault.key` next to the file; mask the secrets when
you paste output) and check `[GoogleDrive]` has your `client_id`, and `[tendrive.clients]` has `drive_id` and an
obscured `drive_secret`. Change the key, Save, open the account, Sign in again: the new id is in `[GoogleDrive]` afterwards.
Clear: the line goes back to "No key"; Add service, Google Drive, says it needs your own key and Add stays disabled; Sign in again on an account answers that it needs your key and leaves its `client_id`.
Pass if the Google consent page shows your app's name, with a "Desktop app" client (no redirect registered) and with a
"Web application" client that has `http://127.0.0.1:53682/` in its Authorized redirect URIs. A Web application client
without it must stop at Google's "Access blocked: … request is invalid" (`redirect_uri_mismatch`), as the guide says.
A key saved here is the service's default: an account can use its own instead (T24), and "Sign in again" on such an account does not take this key.

**T19. Encrypted config and passphrase.** (a) Upgrade from 0.1.0.6 or 0.1.0.7 with an SFTP account: after the first start
`rclone.conf` has the line `RCLONE_ENCRYPT_V0:` (second non-blank line, after a `#` comment), no readable `host` or `user`,
`vault.key` exists (32 bytes, 0600), the log says `vault: rclone.conf was plain, now encrypted with the device key`, and the
SFTP account serves as before (no change in File Manager). (b) Settings, Passphrase, set one of 8 or more characters: the page
says "A passphrase is set.", `vault.key` is gone and `vault.salt` exists. Reboot (with the owner's go-ahead): the app shows
"Tendrive is locked" and Unlock; the app removes no File Manager source while locked (it has not run a sync; after a reboot
`webdav/status` and `/pps/system/filesystem/remote/` are empty anyway, see section 8); the Share card says it is locked. Unlock with a wrong
passphrase: the toast says "Wrong passphrase" after about a second; with the right one: the accounts list fills in, the
sources work (the app syncs them after the unlock: with a passphrase the engine registers nothing by itself, and after
the reboot there are NO sources until then, PPS being empty), the log has `vault: unlocked`. Check `status` was not synced from the empty list: no `source` removal line in
`ui.log` while locked. (c) Settings, Passphrase, Remove passphrase: confirm; `vault.key` is back, `vault.salt` is gone, a restart is
unlocked. (d) Note how long the unlock takes (scrypt 16 MiB) and the engine's memory (`pidin mem`) while it runs on an
unpatched phone.

**T21. New source while the File Manager runs.** Open the File Manager (so `todtm` runs), switch to Tendrive, add an account (with
"Enabled" on). After the sync the dialog "Restart the File Manager's cloud service?" comes, naming the new source;
"Later" does nothing (the source stays broken in the File Manager: "Invalid argument", `invalid moffset ... for <name>` in todtm's
log, until it restarts); "Restart" runs the stop script (SIGTERM to todtm's pids, up to 10 s, never SIGKILL), the toast says
"Restarted the File Manager's cloud service. Open the source again." (or "did not stop" if todtm outlived the wait), and the
navigator log shows todtm "stopped". Open the File Manager again: the source opens. Also check: removing or renaming an account asks the
same; switching an account on or off asks (a source appears or goes); a port or secret rewrite or a reorder alone does not; with
the File Manager closed for a minute no dialog comes. No cache is cleared by the restart.

**T20. Account details.** Open each kind of account (Drive, one more OAuth service, SFTP, WebDAV, S3). Under "Details": Service,
State, Local port, "File Manager folder" (`/accounts/1000/shared/<name>`, only while "Enabled" is on and the account is
on). Then the connection: the fields of the service's form with their labels (a choice shows its text, a switch Yes or No, a
password and the key file never; empty ones are left out); an OAuth account adds "Sign-in key" (Your key or No key; an old account keeps the client it signed in with until Sign in again). Storage: Drive (and Dropbox, OneDrive, Box,
Mega, Yandex) shows "Used: X of Y", "Free", and "Trash" where given, after a short "Loading…"; WebDAV or FTP show "Not reported by
this service" or the error text; an account that is off shows no storage; the numbers are asked once when the page opens (check
`tendrived.log` and the radio: no repeated requests). SFTP: "Server key" is `ssh-ed25519 SHA256:...` (select and copy it) and equals
the `Pinned ... SHA256:...` line of the engine's log (`ssh-keygen -l -f` on the server's host key gives the same text); storage
comes from the server's `statvfs@openssh.com` or `df` (a server with neither: an error or "Not reported"). Long values (a
URL, the key) wrap and nothing is cut at 720x720. Check the page under a long language (de, ru).

**T22. Parallel transfer limit.** (a) Settings, "Parallel transfers" shows 2 (the default); it is disabled and loads nothing while the
engine is locked, and shows the right value after the unlock. (b) With 2, open many files at once in the File Manager (select 10 or
more photos or documents of a Tendrive source and open or copy them): the engine's memory (`pidin mem`, or the `RLIMIT_DATA`
headroom) stays near its idle level plus two read buffers (about 8 MiB) instead of growing with the number of files (84 MB
at 10 to 14 files with 8 MiB buffers before this); the files come one or two after the other, and all of them arrive. While they
run, browsing folders of the same or another source stays responsive (listings are not held). (c) Change it to 4 in Settings
while a long copy runs: it applies at once (two more files start) with no restart; change it again to 1: the running ones
finish, the next start one at a time. Kill and start the engine (or reboot): the value is still there. (d) Unknown to check:
whether `todtm` gives up on a GET that waits long for its turn (many large files at limit 1) and shows an error in the File
Manager, and whether it retries; note the longest wait that still works. (e) A PUT (copy into the source) waits its turn the
same way; check a copy of 10 small files into the source at limit 2 finishes. The log shows nothing per request.

**T23. File Manager icons.** (a) Open an account's Edit page: "Icon in the File Manager" shows "Service logo" (the default). Save with
each choice in turn: the File Manager's sources list shows the service's glyph in light grey on transparent, like the File Manager's own icons (the active frame: the
same glyph in dark grey), the Tendrive cloud icon, and, for "BlackBerry default", nothing changes until todtm restarts (then the computer icon). The engine log has
`icons: <name> → service` (or `tendrive`) once per change, and `cat /pps/system/filesystem/remote/<name>` shows
`icon_path::/accounts/1000/appdata/com.zsavajji.tendrive.../app/public/icons/<type>/`; `ls` there shows four PNGs per folder, readable
by other users. (b) Switching is live: with the File Manager open on the sources list, change the choice in the app and the icon
changes at once, with no restart. (c) todtm restart: stop todtm (the dialog of T21, or SIGTERM), open the File Manager: the icon is
still the chosen one (the engine undid todtm's rewrite: one `icons: ...` line, no flood; `ls` the record again). (d) Reboot without
opening the app (no passphrase): after the engine registers the sources (`sources: registered ...`) the icons are the chosen ones;
with a passphrase, after the unlock. (e) Rename an account and add a new one: the new source gets its icon after the app registers
it (the records watcher), and the choice survives the rename. (f) Check the engine does not poll: at idle the log has no icon lines,
and `pidin` shows no CPU use from the watchers. (g) If something else keeps rewriting `icon_path`, the engine backs off after 5
corrections in a minute (`keeps being rewritten; waiting a minute`): check by pushing the wrong value in a loop from a root shell.

**T24. One key per account.** (Q10; needs two Google accounts, A and B. Google's "Personal" apps admit only the account that created them,
so A and B need two apps.) (a) Settings, OAuth keys, Google Drive: save A's Personal-app client id and secret (the default).
Add service, Google Drive, name it `GoogleA`: under the name, a grey line says to enter a different key here to use one for this
account, and the two fields "Client ID for this account only (optional)" and "Client secret for this account only (optional)"
are empty; leave them empty, Add, sign in with account A. (b) Add service, Google Drive again, name `GoogleB`: enter B's Personal-app
client id and secret in those two fields, Add, sign in with account B (the consent page shows B's app name). Both accounts list
their files in the File Manager. (c) Open GoogleA, Details: "Sign-in key" says "Your key" and no Client ID row is listed; open GoogleB:
"Sign-in key" says "This account's own key". (d) Sign in again on GoogleB (its consent page still shows B's app): the key is B's, not
the default. Read `tendrived rclone config show --config <data>/rclone.conf` (mask the secrets before you paste): `[GoogleB]` has B's
`client_id`, `client_secret` and `tendrive_ownkey = true`; `[GoogleA]` has the default's `client_id`, `client_secret` and no
`tendrive_ownkey`. (e) Edit GoogleB: the Client ID shows B's id and the secret field says "Saved — leave empty to keep". Change only the
name, Save: the toast is "GoogleB2 is saved." (no sign-in hint) and `tendrive_ownkey` is still there under the new name. (f) Edit
it again, clear the Client ID, Save: the toast says "... is saved. Sign in again to use the new key." and `[GoogleB2]` has no
`client_id`, `client_secret` or `tendrive_ownkey` (the token is still there; the account keeps working until it is signed in again).
Sign in again: the consent page now shows A's app (the default) and `[GoogleB2]` has the default's `client_id` and `client_secret`.
(g) Edit GoogleA, type a new Client ID with no secret, Save: the toast asks to sign in again; `[GoogleA]` has the new id, `tendrive_ownkey = true`
and no `client_secret` (the default's secret does not stay with another id). (h) With no default key (Settings, Clear): Add service,
Google Drive still asks for the default key and Add stays disabled, and the own-key fields are hidden; save a default again and they come
back. (i) Log (`tendrived.log`): `account "GoogleB" (drive): creating`, `account "GoogleB": signing in again`; no client secret anywhere in
it. Pass if each account signs in with its own key, the Details say which, clearing the Client ID returns an account to the default
at its next sign-in, and no secret appears in the log or in `remote.get`.

**T25. Folder of an FTP/SFTP account.** (Q10 and Classic; needs an SFTP server and, if possible, an FTP one, each with a folder that
holds a few files and one subfolder, and a different folder beside it, e.g. `/srv/files` and `/srv/other`.) (a) Add service, SFTP: the form has
"Folder (optional)" after the key fields, with the grey hint `/srv/files`. Fill in the login, type ` /srv/files/ ` (spaces and a trailing
slash), Add. Open the File Manager source: it shows the content of `/srv/files`, not the login's home. `tendrived rclone config show --config <data>/rclone.conf`
(mask the secrets) shows `tendrive_folder = /srv/files` in the account's section (no space, no trailing `/`). (b) Details lists
"Folder (optional)" with `/srv/files`; an account with no folder has no such row. (c) Share a file from another app into the account:
the Share card lists the subfolders of `/srv/files` (not of the root), and the uploaded file appears in the chosen subfolder on the server.
(d) Edit the account, change the folder to `/srv/other`, Save: the File Manager source (close it and open it again) shows `/srv/other` at once; clear the
field, Save: the source shows the login's home again, Details has no folder row, and `tendrive_folder` is gone from the section.
A relative value (`files/phone`) is read from the login's home (SFTP) or the server's start folder (FTP). (e) Rename the account:
the folder stays. Kill and start the engine: it stays. (f) Type `../x` as the folder, Add (or Save when editing): the toast says
the engine did not accept the request, and no account is added (or changed). (g) Details, "Free up space" and the cache size work as
for any account. (h) Repeat (a) and (d) with an FTP account. Pass if the source, the Share card and the uploads work inside the folder
and nowhere else, the folder can be changed, cleared and renamed with the account, and a `..` is refused. Not covered by the engine
tests, which use a test SFTP server on the host: a real FTP server, and a real phone's File Manager.

**T26. The "Enabled" switch.** (Needs the root helper, one account that serves, `Start at boot` on.) (a) The main page has "Enabled" (on)
with the grey line of the engine's version. Turn it off: the sources go from the File Manager (after the sync, as in T7), every account
reads "Off" in the list and in its Details, the account's own "Enabled" switch is still usable, the grey line reads "Off: your accounts
are not in the File Manager, and nothing runs in the background once you close Tendrive.", `tendrived.log` has no server of ours
listening (`netstat` shows no local port of the accounts), and `ui.log` has `boot timer: removed`. (b) Share a file from another app into
an account: the Share card lists it, and the upload fails with "Tendrive is off. Turn it on in the app." (c) Close the app (swipe it
away): `pidin | grep tendrived` shows the engine gone about 30 s later and `<data>/engine.json` removed, and the log ends with `stopped`;
the boot timer does not start it again (wait 12 minutes, check `pidin`). Open the app with the switch off: the engine starts, the accounts
read "Off", and it leaves 30 s after you close the app again. (d) Turn "Enabled" on: the accounts go "Starting" then "On", the sources come
back (a sync message, a File Manager restart if `todtm` runs), uploads work, `ui.log` has `boot timer: registered`. With "Start at boot"
off, the timer stays unregistered when "Enabled" goes on. (e) With "Enabled" off, turn "Start at boot" on and off: no timer line in
`ui.log`. Reboot (with the owner's approval) with "Enabled" off: the engine may come up from the boot timer's last fire, but no source is
registered and it leaves by itself. Pass if all of this holds. The engine side is covered by `TestMasterSwitch`; the boot timer, the
card and the File Manager are not.

**T27. SMB account.** (Q10 and Classic; needs an SMB server on the LAN, e.g. Samba or a Windows PC, with a share holding a few files and a
subfolder.) (a) Add service, SMB: the form has Host, Port (445), User name, Password, Domain (WORKGROUP) and "Share (optional)" with the grey
hint `share/folder`. Fill in the host and login, no folder, Add. The File Manager source lists the server's shares (no `IPC$`, no `ADMIN$`):
open one, open a file, copy a file in, rename it, delete it; each shows on the server. (b) Edit the account, Share `share/sub`, Save: the
source (close the File Manager and open it again) shows that folder only, not the share list, and the Share card lists the subfolders of
`share/sub` and uploads there. Clear the field, Save: the shares come back. (c) Account details: with a folder, "Used" and "Free" show the
share's disk; with no folder (the share list) there are no size rows and no error. (d) Wrong password: the account shows an error, and
`tendrived.log` has no loop of retries. (e) A guest share: empty user name and password, Add: the share opens. Pass if the shares, the
folder, the Share card and the sizes work as above and a wrong password stays one error. Not covered by the engine tests, which have no SMB
server (`TestSMBFolder` only checks that the folder is stored, cleaned and refused with a `..`): everything on the phone.

**T28. Hub notification of conflicts.** (Q10 and Classic; needs an offline folder, conflict mode "ask".) (a) Close the app (swipe it
away). Change the same file on the phone and in the cloud, and wait for the folder's run: the BlackBerry Hub gets an item
"Conflicts" (in the phone's language) saying "<folder>: some files changed both on the phone and in the cloud. Resolve now?".
(b) Tap it with the app closed: Tendrive opens on that folder's conflicts sheet (after the vault unlock if it is locked). Close the
app again, make a conflict once more, and tap it with the app running in the background: the sheet opens as well. (c) Resolve every
conflict: the Hub item is gone. (d) With the app open, make a conflict: no Hub item, the in-app "Resolve now?" dialog instead, and
none while the conflicts sheet is open. (e) Set the conflict mode to "Keep both" and make a conflict with the app closed: no item.
`tendrived.log` has no `hub notification` error.

**T29. Live sync of the sources.** (Q10 or Classic; "Live sync in the File Manager" on; a Drive, Dropbox, OneDrive or Box account and,
if possible, one with no change feed such as SFTP; no offline folder needed.) (a) Open a folder of the source in the File Manager, then
add, rename and delete a file in it from a computer. Leave the folder and enter it again after about 15 s: the change shows
(`tendrived.log`, with debug logging, has `changed in the cloud`). Note whether the folder on screen updates by itself: that is
todtm's doing and unknown. (b) Close the File Manager, change the folder from the computer, open the File Manager and the folder:
the change shows at once. (c) The account with no feed: the change shows within about a minute of leaving and entering the folder.
(d) Screen off, or the File Manager closed, for a few minutes: `tendrived.log` says `live sync: off` and the engine makes no requests
(T13). (e) The setting off: (a) takes up to 5 minutes, as before.

**T30. Sources offline without the engine.** (Passport, Q10 or Classic; one account that serves.) (a) Open the File Manager inside
the source, then install a build over the running app (a new build id): the source shows "(offline)" and cannot be opened; note what
the File Manager does with the folder that was open (stays with an error, or goes back). `cat /pps/system/filesystem/remote/<name>`
says `online::false` and `tendrived.log` has `sources: <name> online: false`. (b) Open the app: `online::true` once the server runs,
and the source opens. (c) "Enabled" off: the source disappears (the app removes its record; seen on the Passport, 2026-12-12), and
comes back with "Enabled" on. (d) After (a), before opening the app, close the File Manager for a minute and open it (todtm starts
and attaches the sources): does the record still say `online::false`? If todtm writes `true` back, the I/O error returns. (e) An
account whose server fails to start (a wrong password): "(offline)", not an I/O error.
(a) passes on the Passport (1.0.4.101 over 1.0.4.100, 2026-12-12, owner-confirmed): with the File Manager inside Drive the
install set both records to `online::false`, still so 20 s later, and the File Manager said "disconnected" instead of an I/O
error. (b) and (c) seen the same day. (d) partly (1.0.4.103, same day): with the engine down, todtm started by the File Manager
wrote `online::true` and its own `icon_path` into both records within 6 s of starting; the source then opens and shows empty
folders (no "(offline)", no I/O error) until Tendrive is opened. (e) not run (owner: not needed).

## 8. Known open points and risks (unverified unless said)

- **PPS is empty after a reboot** (`/pps/system/filesystem/remote/*`, the `servers` list of `/pps/system/cfs/webdav/status`):
  no source exists until something registers it. Without a passphrase the engine does it at its start (`engine/sources.go`:
  "Enabled" (`master`) on in the app's `settings.ini`, root helper present, an enabled account that serves and has no record; waits
  up to 60 s for the servers; the script is Source.cpp's), without touching the app's `previous` and `signature`. With a
  passphrase the engine is locked and the app registers after the unlock. Unverified on the phone: `os/exec` of the root
  helper from the engine (fork and exec under go-qnx, the helper's use from a headless process with no tty), and todtm
  already running at that moment (it reads the list only at its start: the log says so, and the File Manager then shows the
  sources after todtm restarts). An account that is down at that moment is not registered (todtm keeps a dead source broken):
  the app does it when it runs, and the engine does not retry when the network returns.

- **Transfer gate (T22).** `engine/patches/rclone/transfer-gate.patch` adds `webdav.TransferGate` to rclone's
  `cmd/serve/webdav/webdav.go` (`ServeHTTP`): for a PUT and the GET of a file (not a path ending in `/`) it calls the hook, holds
  the release until the handler returns, and answers 503 when the hook says the client went away. `engine/gate.go` sets the hook.
  It sits at the top of `ServeHTTP`, so `unknown-size.patch` (which comes after it in the glob order) still applies; both patch
  the same function, and `patch --fuzz=0` stops the build if rclone changes it. A PUT whose client leaves while it waits is
  only noticed when its body is read (Go's server does not watch the connection until the body is read), so it takes a slot
  late and frees it at once. Waiters are not served in order. Unverified on the phone: `todtm`'s timeout for a waiting GET.

- **What the encrypted `rclone.conf` protects (T19).** The file is always encrypted (rclone's scheme, key from the engine). In
  device mode the key is `vault.key` in the same folder, so it protects a copy or backup of `rclone.conf` taken without
  `vault.key`, not the phone against root. In passphrase mode nothing derived from the passphrase is on disk, so root cannot
  read the accounts from a powered-off or rebooted phone; but root can read the key and the tokens from the memory of a
  running, unlocked engine, can replace the app or the engine to capture the passphrase at the next unlock, and can read the
  WebDAV secret and the File Manager's own copies of opened files (`todtm`'s cache) either way. A short passphrase is only as
  strong as scrypt N=2^14 against an offline guess (the file is the verifier). Upgrading from 0.1.0.6 or 0.1.0.7 leaves the
  old plain file's blocks on the flash until they are overwritten (no secure erase). With a passphrase, the unlock needs 16 MiB
  of scrypt memory, close to the 30 MiB cap of an unpatched phone: unverified there.
- `todtm` with **several servers** at once (T7). If it takes only one, the fallback is one `combine` source
  with a folder per service (the owner chose per-service sources; ask before changing).
- **SFTP host keys were not checked** in 0.1.0.6 (`tendrived.log`: "No host key validation is being
  performed"). Fixed in 0.1.0.7 (host only, `TestSFTPPin`): the key is pinned at the first connection
  (`pin_host_key`, then `host_keys`, and the engine turns `pin_host_key` off and reconnects); accounts made
  before pin at their next start. On the phone, check the log has `server key pinned` and `rclone.conf` has
  `host_keys` and no `pin_host_key`.
- **SFTP private key left in shared storage**: the engine already keeps the key's text in `rclone.conf`
  (`key_pem`, mode 0600) and not the path, but the picked file
  (`/accounts/1000/shared/misc/id_rsa_personal`) stays where it was, readable by any app with
  `access_shared`. The user can delete it once the account works; the app does not say so yet.
- All sources go in **one line** of `webdav/status` (`servers:json:[...]`, about 140 bytes each, 32
  accounts maximum). The PPS attribute size limit is unknown.
- Which third-party browser (if any) Google accepts for the sign-in (T5). Fallback: pasting the redirect URL
  from another device (not built).
- No shared client ids are used: each user registers their own app for each OAuth service (guide: `site/keys/`, https://zsavajji.github.io/tendrive/keys/;
  Settings → OAuth keys; the owner's decision).
- Share card type `card.composer` vs `card.picker` (T10); `sys.browser` invoke target; the
  `application.headless` filter for `TIMER_FIRED`.
- A sign-in left pending when the UI closes: reopening does not show it (only the `signin` event opens the
  page). The `status.signin` field exists but the UI ignores it.
- The root helper for source registration has a 30 s watchdog; the `__root` environment handling (`TD_LIST`)
  and the here-document write to the PPS status object are unverified.
- ToggleButtons in list rows must not send a stray `remote.set` when the list refills (check the log for
  unexpected `enabled:` lines).
- Navigator code (6 s rule, `NAVIGATOR_EXIT` leading to a clean stop in under 3 s, network and invoke events
  triggering a retry) compiles and links but has never run.
- OAuth in rclone: its sign-in server uses fixed port 53682 on loopback; only one config step at a time
  (`busy` otherwise). The sign-in URL (with a one-time `state`) is logged at NOTICE.
- The cloud-icon tile is inset (3 % margin); the splash is black on every phone, which may jump to the
  `#181818` page colour on LCD phones (Classic, Passport). Both need a screen to judge.
- `todtm` keeps a copy of every opened file (`CFS_CACHE_SIZE`, eviction unknown); the "no local mirror"
  claim holds for folders only. Offline phone: sources list as empty.
- Translations: machine-made, unreviewed beyond Italian. "File Manager" is kept in English in it, pl, ru, uk,
  hi, vi, id because the stock app's localized name is unknown.
- **File Manager icons (Q10, 10.3.3, 2026-11-29; T23).** The File Manager draws a source's icon from the `icon_path::<dir>/`
  attribute of `/pps/system/filesystem/remote/<name>`. The folder holds four files by fixed name: `81x81-color-transparent.png`,
  `81x81-color-transparent-etched.png`, `81x81-grayscale-transparent.png`, `81x81-grayscale-transparent-balance.png`. The sources
  list used the grayscale-named file, and when it held a colour image it showed colour, so the same colour image goes under all
  four names. todtm rewrites `icon_path` to its own folder (a BlackBerry Link icon that looks like a computer) in the record AND in
  its own `data/cfs/<name>/PROPS.ini` every time it attaches a source (each todtm start, after a reboot); editing PROPS.ini does not
  help. The records are world-writable (`-rw-rw-rw- root nto`), so the engine writes `icon_path::...` without root (append the line;
  PPS updates the attribute), and the File Manager updates the icon live when the attribute changes, even after todtm attached the
  source. The engine does this (`engine/icons.go`, `docs/protocol.md` section 11). Unverified on the phone: that the package's public
  assets land in `<sandbox>/app/public/icons/` (todtm's own are in `/accounts/1000/appdata/<todtm>/app/public/icons/`; the
  descriptor says `public="true"`, the `.bar` has `public/icons/...`), that the File Manager (another user and process) may read
  that folder, that a blocked `syscall.Read` on `...?wait,delta` from the Go engine wakes on todtm's rewrite and that the folder
  watch (`?wait,deltadir`) reports a record's creation; and the "BlackBerry default" choice only takes effect when todtm next
  attaches the source.

## 9. Things that surprised the first session (keep them in mind)

- `todtm` reads the servers list (`/pps/system/cfs/webdav/status`) only when it starts. A source added, renamed or removed while it
  runs is broken in the File Manager ("Invalid argument", `invalid moffset ... for <name>` in its log) until it restarts. The app
  offers the restart after such a sync (`restartOffered`, T21).
- rclone 1.76: a non-interactive config create saves the half-made section after its first question, so
  unfinished creates must be removed (done at start and when the next create begins).
- rclone's HTTP server installs its own SIGINT/SIGTERM handler that exits the process; the engine turns it
  off (`atexit.IgnoreSignals`) so `engine.json` is removed on a clean stop.
- rclone's remote cache shuts down a remote it considers unused, even when something still uses it (Dropbox
  then refuses uploads): served remotes are pinned by the VFS, uploads to a disabled account pin theirs;
  the cache check interval is raised to one hour.
- `serve/start` holds a global lock while it creates the remote; the engine creates it first, outside the
  lock, so a slow Drive does not block other accounts.
- The trimmed build has no `rclone version` or `listremotes`; `tendrived rclone -h` is the cheap check.
- The cross-built engine is 37 MB (the nine extra backends), not the 24 MB in `PLAN.md`.
- A page's QML error quits the app silently: the build script runs `lupdate`, `cascades-qmllint.sh` and
  `check-qml-handlers.py` first; a handler for a signal that does not exist quits the app.
- A new source whose name starts with "OneDrive" never mounts: todtm's first-mount broadcast gets `errno=22`
  ("webdav mount failed: Invalid argument", the File Manager shows "Invalid argument"), with any PROPS.ini.
  Seen for "OneDrive" and "OneDrive-TD"; the same account as `MSOneDriveNEW` or `od-test` mounted at once
  (Q10, 2026-11-29). The engine and the form refuse names starting with OneDrive, and with Dropbox and Box on
  suspicion (BB10's own cloud integrations), ignoring case; default names are MyOneDrive etc.
- No display name for todtm (WebDAV) sources: `display_label::` in `/pps/system/filesystem/remote/<name>` is
  ignored (the File Manager showed the `name` after a restart; bb-fme uses it only for local-folder sources),
  and `display_label:` in todtm's `data/cfs/<name>/PROPS.ini`, even before the source's first mount, is not
  passed on (todtm's mount message carries only the keys it knows). The shown name is the source name, which
  is also the mount folder and the `shared/` link; only patching todtm or the File Manager could change it.
- In a ListItemComponent only the root node of the item visual has `ListItem` (`ListItem.view` etc.): a
  child's `x.ListItem.view` is null on the phone. Wrapping a row in a new Container broke the account switches
  from 0.1.0.9 to 0.1.0.15. `scripts/check-listitem-root.py` (run by `build-app.sh`) refuses it.
- Pages are destroyed on pop while objects such as `memoryPatch` and `source` live on: never connect a signal
  from a long-lived object into a page; bind to properties instead.

## 10. Reporting

For each test: the phone model, the build (`Package-Version`), the time, what you did, what you saw, and the
log lines that prove it (secrets masked). Pass/fail per test. Anything unexpected goes in a new bullet in
section 8 with its evidence. Update this file when a test settles an open point, and fix `docs/protocol.md`
whenever the link changes.
