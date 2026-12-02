# Memory patch: the RAM root patch and how Tendrive installs it

The memory patch raises the RAM cap of Tendrive's headless engine (`tendrived`) from 30 MiB to 128 MiB. It works on
rooted phones only. Tendrive installs the `headless-mem` root addon from inside the app.

## Why it exists

- **The cap.** The BB10 launcher sets `RLIMIT_DATA` for a headless entry point from its capability class.
  `_sys_headless_xlarge`, the largest class, is 30 MiB. The soft limit equals the hard one, so the app cannot raise it.
- **The class can't be edited.** It lives in `/etc/authman/sys.acl` on the signed, read-only OS image. authman reads
  it once at boot, about 4 minutes before root is up. Editing, linking or overlaying the file doesn't work, and
  restarting authman breaks every app launch until a reboot.
- **What works.** authman stores each limit as the text `rlm RLIMIT_DATA 31457280`, and the launcher parses that
  text at every launch. The addon's `mempatch` tool rewrites it to `rlm RLIMIT_DATA 134217728` in the running authman
  process, through `/proc/<pid>/as`. Nothing restarts, and every launch after that gets 128 MiB.
- **Scope.** The patch is system-wide: every app that asks for `_sys_headless_xlarge` gets 128 MiB, not only
  Tendrive.
- **It's optional.** Tendrive works at 30 MiB with smaller buffers. The app offers the patch only on the About page,
  never at launch, and only when the engine reports `memMB` under 100.

The addon is a separate repo, [authman-rlimit](https://github.com/zsavajji/authman-rlimit), checked out beside
Tendrive as `../rlimit-patch`. Tendrive bundles the zip that repo builds. The repo's `research/findings.md` lists every
approach that was tried and why each one failed.

## Components

### In the repos

| Path | Role |
| --- | --- |
| `app/src/MemoryPatch.h`, `.cpp` | QObject exposed to QML as `memoryPatch` (`main.cpp`). Detects root, runs the install and the close, reports the result. |
| `app/helper/td-install-patcher.c` | A tiny root helper. It spawns a command as a new application in its own session, so the command outlives the UI. |
| `app/assets/AboutPage.qml` | The UI: the offer, the "Install the memory patch" button, the result text, and "Close Tendrive". |
| `app/bar-descriptor.xml` | Packages `td-install-patcher` and `headless-mem.zip` under `app/native/`. Its headless entry point asks for `_sys_headless_xlarge`, which the patch needs. |
| `scripts/build-app.sh` | Builds the helper with `qcc`. Copies `headless-mem.zip` from `$HEADLESS_MEM_ZIP` (default `../rlimit-patch/build/headless-mem.zip`) and fails if it's missing. |
| `engine/memlimit.go` | `readMemMB()` logs `RLIMIT_DATA` and reports it as `memMB` in the `hello` reply. `goMemLimit()` sets Go's soft limit to 4/5 of the cap (24 MiB of 30, 102 of 128). |
| `../rlimit-patch/src/mempatch.c` | The patch tool. It finds a string in a process's memory and overwrites it, but only when the string occurs exactly once. It then reads the write back to check it. |
| `../rlimit-patch/addon/` | The addon: `MANIFEST` (`Package-Id: headless-mem`), `init/start.sh`, `init/perms`, `init/trusted`. `./build.sh` packs it into `build/headless-mem.zip`. The size is `MB=128` at the top of `start.sh`. |

### On the phone

| Path | What it is |
| --- | --- |
| `/base/bin/__root` (or older `/base/bin/u_root`) | AutoRoot v4's root helper. It exists only while `/var/rootdata/use.root` is on. It starts a root `/bin/ksh` that reads commands from stdin, and **always exits 0**. |
| `/var/rootdata/installer` | AutoRoot's addon installer. It prints `Installation completed successfully.` on success. |
| `/var/addons/headless-mem/` | The installed addon. `init/start.sh` runs at install and at every boot once root is up. |
| `/var/log/installer.log` | The addon logs here; its lines start with `[HMEM]`. |
| `/var/tmp/td-install-patcher.<pid>` | A trusted copy of the helper. It exists only during a run. |
| `/var/tmp/td-patch.<pid>[.done]` | The detached commands' output. The file is renamed to `.done` when they finish. |
| `/accounts/1000/shared/documents/tendrive-memory-patch.txt` | The full output of the last install, so the user can read it in Documents. |

## Install flow

1. **Detect root** (constructor). The code uses `/base/bin/__root` if it exists, otherwise `/base/bin/u_root`. If
   neither exists, `rootAvailable` is false and the About page shows the "AutoRoot v4 with root enabled" message.
2. **The user taps "Install the memory patch"**, which calls `memoryPatch.install()`. The app checks that
   `app/native/headless-mem.zip` exists, then calls `runRoot()` with the install commands.
3. **`runRoot()` prepares a clean root process:**
   - It builds a minimal environment from scratch: `PATH`, `HOME=/root`, `TD_ZIP`, `TD_CMD`, `TD_PATCHER`. The app's
     own `LD_LIBRARY_PATH`, `HOME` and `TMPDIR` must not leak into root. The zip path and the commands travel only in
     environment variables, never in the shell text, so no quoting is needed.
   - It sets `FD_CLOEXEC` on every descriptor from 3 up. Cascades leaves navigator, GPU, screen and PPS connections
     open across exec. Without this the root shell inherits them, and the system kills it when the app exits.
   - It starts the root helper and writes a short script to its stdin, then closes stdin so the shell exits at EOF.
4. **The root script detaches the real work:**
   - It copies `td-install-patcher` to `/var/tmp`, `chmod 755`s it and trusts it with `/proc/boot/pathtrust`.
   - Through the helper it runs `sh -c "$TD_CMD"`, with the output going to `$TD_OUT`, which is renamed to
     `$TD_OUT.done` at the end. The helper uses `posix_spawnattr_setxflags` with
     `POSIX_SPAWN_NEWAPP | POSIX_SPAWN_SETSID | POSIX_SPAWN_NOZOMBIE`. Without `NEWAPP` the command would keep the
     app's id, and BB10 kills every process carrying it when the app closes. (Use `setxflags`, not `setflags`: the
     16-bit setter drops `NEWAPP`.)
   - It prints `[spawned]`, waits for `.done`, and `cat`s the file back to the app.
5. **The detached commands (`TD_CMD`) install the addon:**
   - They count the `[HMEM]` lines in `installer.log`.
   - They run `/var/rootdata/installer "$TD_ZIP"`. The installer copies the addon to `/var/addons/headless-mem`,
     trusts `mempatch`, and starts `init/start.sh` **in the background**.
   - They wait up to 20 s for a new `[HMEM]` line, then print the `[HMEM]` lines.
6. **`start.sh` patches authman.** It waits up to 120 s for `/dev/authman` and finds authman's pid with `pidin`. If
   the 128 MiB text is already there, it logs "already". Otherwise it runs
   `mempatch <pid> 'rlm RLIMIT_DATA 31457280' -w 'rlm RLIMIT_DATA 134217728'`.
7. **The app judges the result** (`processFinished`). Because the helper always exits 0, success means the output
   contains `Installation completed successfully.` The output is saved to `tendrive-memory-patch.txt`, `headline`
   is set, and `installed` is re-read from `/var/addons/headless-mem/init/start.sh`.
8. **The user taps "Close Tendrive"**, which calls `closeAll()`. It runs `sleep 3; slay -f tendrived` detached
   through the same path. The UI quits itself as soon as `[spawned]` appears in the output, and the engine is
   killed about 3 s later.
   - Don't `slay` the UI by name: its process is `/bin/cascades`, which every Cascades app shares.
   - The UI must be gone first. While it is alive, `EngineLink` would restart the killed engine.
9. **The user reopens Tendrive.** The engine logs `rlimit DATA: soft 134217728`, and the About page shows 128 MB.

## Lifecycle

- **Why step 8 is needed.** The navigator reads an app's capabilities, the memory limit included, at the app's first
  launch in a boot. It keeps that value until **every** process of the app has ended (confirmed on the phone,
  2026-11-17). Restarting only the engine keeps 30 MiB. Both the UI and the engine must end once.
- **A reboot undoes the patch** until `start.sh` runs again, about 4 minutes into the boot. If the engine started
  before then, it runs at 30 MiB. It raises its soft limit to the hard limit at start (`readMemMB`) and picks small
  buffers.
- **Undo without a reboot:**
  `mempatch <authman pid> 'rlm RLIMIT_DATA 134217728' -w 'rlm RLIMIT_DATA 31457280'`.
- **Remove:** delete `/var/addons/headless-mem` and reboot. The app has no uninstall button.
- **Re-running the install** is safe. `start.sh` sees the patch and logs "already".

## Troubleshooting

| Symptom | Likely cause / where to look |
| --- | --- |
| "Root is not available…" | No `__root`/`u_root`. Root is off in AutoRoot (`/var/rootdata/use.root`). |
| "The root helper gave no output" | The helper started but the root shell did nothing. Usually root is disabled. |
| "The install did not finish" | Read `Documents/tendrive-memory-patch.txt` and the `[HMEM]` lines in `/var/log/installer.log`. |
| "Could not start the commands as a new application" | `td-install-patcher` failed to copy, get trusted (`pathtrust`) or spawn. |
| "headless-mem.zip / td-install-patcher is missing" | The `.bar` was built without them. Check the end of `build-app.sh`'s output, which lists both under `native/`. |
| Still 30 MiB after install | A Tendrive process was still alive (close fully once), or the phone rebooted and `start.sh` hasn't run yet. Check `slog2info \| grep navigator` and the engine log's `rlimit DATA` line. |
| `[HMEM] authman is not running` | `pidin` didn't find `sbin/authman`. Nothing was patched. |

Test case: T11 in `docs/TESTING.md`. Engine log: `<data>/logs/tendrived.log`.

## Reusing it in another app

- **Ask for the class.** The headless entry point must request
  `<permission system="true">_sys_headless_xlarge</permission>`, or the patch does nothing for it.
- **Copy the three pieces.** `MemoryPatch` is self-contained, apart from the zip and helper paths in `app/native/`
  and the result-file name. You also need the helper source and the zip.
- **The same root-run pattern without detaching.** For short root scripts that don't need to outlive the UI,
  `Source::startRoot()` uses the same minimal environment, `FD_CLOEXEC` loop and script-on-stdin approach, plus a 30 s
  watchdog.
