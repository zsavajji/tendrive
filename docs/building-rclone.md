# Building rclone: the engine `tendrived`

Tendrive's engine, `tendrived`, is rclone built for BlackBerry 10. It is not a stock rclone binary. `engine/` is a Go
program that imports rclone v1.76.0 as a library, trimmed to the backends Tendrive uses and the WebDAV server. It is
cross-compiled for QNX 6.6 on ARMv7 with [go-qnx](https://github.com/zsavajji/go-qnx), with a few patches to rclone and
to two of its dependencies. This page explains how that build works, how to run it, and how to change it: a new rclone
version, a new backend, a new patch.

The short version:

```sh
scripts/test-engine.sh    # go vet + go test -race, on the PC (Linux, in Docker)
scripts/build-engine.sh   # build/tendrived for the phone, then the import check
```

## What gets built

- **Only what Tendrive uses.** `engine/main.go` imports 13 backends (`box`, `combine`, `drive`, `dropbox`, `ftp`,
  `local`, `mega`, `onedrive`, `s3`, `sftp`, `smb`, `webdav`, `yandex`), plus `cmd/config` and `cmd/serve/webdav`.
  Nothing else of rclone is linked: no `backend/all` and no `cmd/all`. The stripped binary is about 38 MB. With
  `drive` and `local` alone it was 24 MB (`PLAN.md`, gate 0.3).
- **Plain rclone inside.** `tendrived rclone ARGS...` runs rclone's own command line (`cmd.Main`) with those parts,
  for example `tendrived rclone serve webdav ...` or `tendrived rclone config`. The trimmed build has no `version` and
  no `listremotes` command. `tendrived rclone -h` is the cheap check that the binary runs.
- **The service.** Any other argument starts the headless service that the app talks to (`docs/protocol.md`).

## Requirements

- **Docker**, on x86-64 or ARM64. Every step runs in a container, so the host needs no Go and no SDK. On an Apple
  Silicon Mac, Docker Desktop, OrbStack and Colima run the images natively.
- **The local image `bb10-cxx20:19.1.7-7`.** `docker/Dockerfile` starts `FROM` that local name, and Docker won't
  fetch it by itself. Get it one of two ways:

  ```sh
  # From the registry, then give it the local name:
  docker pull ghcr.io/zsavajji/bb10-cxx20:v19.1.7-7
  docker tag ghcr.io/zsavajji/bb10-cxx20:v19.1.7-7 bb10-cxx20:19.1.7-7

  # Or from a checkout of bb10-cxx20. This unpacks the release tarball (checked by sha256) and compiles nothing:
  cd ../bb10-cxx20 && docker build -f Dockerfile.release -t bb10-cxx20:19.1.7-7 .
  ```

- **Network access for the first build**, to fetch the go-qnx image and the Go modules. After that, everything comes
  from the cache in `~/.cache/tendrive-go` (about 3.5 GB).

## The build image

`docker/Dockerfile` makes the image `tendrive-build` from three pieces:

| Piece | Comes from | Why it's there |
| --- | --- | --- |
| go-qnx 1.27.4-2 | `ghcr.io/zsavajji/go-qnx`, pinned by digest | Go with `GOOS=qnx GOARCH=arm`; stock Go has no QNX port. 1.27.4-1 added AES-GCM on NEON, which took TLS from 4.7 to 51 MB/s on a Q10. 1.27.4-2 adds NEON for ChaCha20-Poly1305, AES-CBC decryption, SHA-256 and SHA-512. |
| bb10-cxx20 19.1.7-7 | the local image above | clang 19 for QNX 6.6/ARMv7, run as `bb10-clang`, and the BB10 SDK's target at `/opt/bb10-sdk/target/qnx6` (`$QNX_TARGET`). cgo needs both. |
| `patch` | Debian's package | Applies `engine/patches` (see below). |

`GOTOOLCHAIN=local` is set, so `go` never downloads another toolchain, even though `engine/go.mod` says `go 1.27.2`.

`scripts/image.sh` is sourced by both build scripts. It rebuilds the image (quietly; Docker's cache makes this
instant when nothing changed) and sets two variables:

- `IMAGE=tendrive-build`
- `CACHE=${XDG_CACHE_HOME:-$HOME/.cache}/tendrive-go`, which is mounted as `/cache`. It holds the module cache
  (`GOPATH=/cache/gopath`) and the build cache (`GOCACHE=/cache/build`). It is kept apart from stock Go's caches
  because go-qnx prints the same version string as upstream go1.27.4 but builds different bytes (go-qnx README).

To try another go-qnx build, run `GO_QNX=<image> scripts/build-engine.sh`. It gets its own image tag
(`tendrive-build:<first 8 hex of the name's sha256>`) and its own cache (`tendrive-go-<same 8 hex>`), because go-qnx
builds share a version string.

### Why cgo is on

`engine/navigator_qnx.go` reads the navigator's and the network's events through BPS (`#cgo LDFLAGS: -lbps`). So the
phone build runs with `CGO_ENABLED=1` and `CC=bb10-clang`. The rest of the engine, and all of rclone, is pure Go.

`golang.org/x/sys` has no QNX support upstream. The `replace` line in `engine/go.mod` swaps in
`github.com/XIAZY/go-sys-qnx`, which needs no cgo.

## What `build-engine.sh` does

1. It sources `scripts/image.sh`, which builds the image and sets `IMAGE` and `CACHE`.
2. It runs the image with the repo at `/src`, the cache at `/cache` and `/src/engine` as the working folder, and with
   `GOOS=qnx GOARCH=arm GOARM=7 CGO_ENABLED=1 CC=bb10-clang`.
3. It runs `sh /src/scripts/rclone-work.sh`. That makes the patched copies and prints the path of a `go.work`, which
   is exported as `GOWORK` (next section).
4. It builds with `go build -trimpath -ldflags="-s -w" -o /src/build/tendrived .`. `-trimpath` keeps host paths out of
   the binary, and `-s -w` drop the symbol table and DWARF.
5. **The import check.** It collects every symbol defined by the phone's `libc.so.3`, `libm.so.2`, `libsocket.so.3` and
   `libbps.so.3` (under `$QNX_TARGET/armle-v7`). It then lists the symbols `tendrived` imports, and fails with
   `not on BB10: <symbols>` if any of them has no definition. A missing symbol links fine here and fails only on the
   phone, so this check catches it on the PC. If you link another C library, add it to the list in the script.
6. It prints `ls -l build/tendrived`.

`scripts/build-app.sh` packages whatever `build/tendrived` is there, so build the engine first.

## The patched modules: `rclone-work.sh`

Modules in Go's module cache are read-only, and `go build -overlay` refuses to replace files there. So
`scripts/rclone-work.sh` makes writable copies of the modules that need changes and points Go at them with a
`go.work`:

1. **`copy MODULE NAME`** runs `go mod download MODULE`, then copies the version `engine/go.mod` requires into
   `/tmp/tendrive-work/NAME` and makes it writable. It applies `engine/patches/NAME/*.patch` with
   `patch -p1 --fuzz=0`, and records `replace MODULE => /tmp/tendrive-work/NAME`.
2. **`qnx FILE...`** adds `|| qnx` after `linux` in each file's `//go:build` line, for files whose Linux variant also
   works on QNX. It fails if the line doesn't name `linux`.
3. **The `go.work`.** The script writes `/tmp/tendrive-work/go.work` with the main module's `go` version,
   `use /src/engine` and the `replace` lines, then prints the file's path.

The generated file looks like this:

```
go 1.27.2
use /src/engine
replace github.com/rclone/rclone => /tmp/tendrive-work/rclone
replace github.com/adrg/xdg => /tmp/tendrive-work/xdg
replace github.com/pkg/sftp => /tmp/tendrive-work/sftp
```

Some properties of this setup:

- **Nothing durable changes.** The work folder is the container's `/tmp`. It is rebuilt from scratch at every build
  and goes away with the container. The repo and the module cache are never modified.
- **The versions are still pinned.** Each copy is the version that `engine/go.mod` and `go.sum` pin, and `go mod
  download` checks it against `go.sum`.
- **A patch that no longer fits stops the build.** With `--fuzz=0`, a patch whose context has changed fails with
  `Hunk #1 FAILED` instead of landing in the wrong place, or quietly losing the fix after an upgrade.
- **Patches apply in alphabetical order** (the shell's glob order). Three of them change the same function,
  `ServeHTTP` in `cmd/serve/webdav/webdav.go`: `destination`, `transfer-gate` and `unknown-size`. Each one's context is
  the file as the ones before it left it.

### What is changed, and why

The changes are of two kinds: some make the code compile for QNX at all, and the others change behaviour for BB10's
WebDAV client (`todtm`) or for Tendrive.

| Module | Change | Files | Why |
| --- | --- | --- | --- |
| rclone | `qnx.patch` | 9 build lines: `backend/local/` (`lchmod`, `lchtimes`, `metadata_other`, `xattr`), `fs/log/redirect_stderr.go`, `lib/diskusage/diskusage_unsupported.go` | QNX takes the plain variants: no lchmod, no lchtimes, no xattr, no disk usage, no stderr redirect. Without this the local backend does not compile for QNX. |
| rclone | `destination.patch` | `cmd/serve/webdav/webdav.go` | `todtm` leaves the port out of the `Destination` header (`http://127.0.0.1/x` for a server on `:8081`). The handler answered 502 to every rename. The patch keeps the path only. |
| rclone | `oauth-reply.patch` | `lib/oauthutil/oauthutil.go` | After an OAuth sign-in the browser got an empty response, because `server.Close` cut the reply in flight. The patch uses `Shutdown` with a 2 s timeout instead. |
| rclone | `transfer-gate.patch` | `cmd/serve/webdav/webdav.go` | Adds the `webdav.TransferGate` hook. `engine/gate.go` sets it to limit how many files are sent or fetched at once (GET of a file, PUT). The server answers 503 when the client leaves while waiting. |
| rclone | `unknown-size.patch` | `cmd/serve/webdav/webdav.go` | A Google document has no size until it is exported, so the handler sent the listing's 0 bytes. The patch streams the export, without a `Content-Length`. |
| rclone | `vfs-exists.patch` | `vfs/vfscache/cache.go` | `Cache.Exists` answers from the cache's index instead of making an item and calling `stat`. A PROPFIND of 1000 files went from 3.7 s to 0.72 s on a Q10. |
| rclone | `www-authenticate.patch` | `lib/http/middleware.go` | `todtm` sends credentials only if the reply contains the exact text `WWW-Authenticate: Basic`, and Go writes `Www-Authenticate`. The patch sets the header with that exact case. |
| pkg/sftp | `sftp/qnx.patch` | `attrs_stubs.go`, `ls_stub.go` | QNX takes the stubs that Windows and Android use. The Unix files read uid and gid from `Stat_t` as `uint32`, and QNX has them as `int32`. rclone's `sftp` backend needs this. |
| adrg/xdg | `qnx` in the script | `paths_unix.go`, `internal/pathutil/pathutil_unix.go`, `internal/userdirs/config_unix.go` | QNX takes the Linux variants. There is no patch file. |

There is more on each change in `PLAN.md` (gate 0.3 and the results after it) and in `docs/TESTING.md`.

## Tests

`scripts/test-engine.sh [go test arguments]` uses the same image and the same `go.work`, so the patches apply here
too. It builds for the container's own system (Linux, `CC=cc`, the host's architecture) and runs
`go vet . && go test -race .`. For example:

```sh
scripts/test-engine.sh -run TestService -v
```

The PC can't test the `*_qnx.go` files or how the engine behaves on the phone. Those need the phone build and the
tests in `docs/TESTING.md`.

## Running the build on a phone

```sh
scripts/push.sh build/tendrived > build/phone-bin   # copy, trust with pathtrust, check `rclone -h`, print its path
scripts/gate-serve.sh /root/tendrive/d              # plain rclone serve webdav of a phone folder on 127.0.0.1:8081
```

`push.sh` uses `PHONE=bb10rootx` and `DIR=/root/tendrive` by default. BB10 runs a new file only after
`/proc/boot/pathtrust` trusts it, so every version gets a fresh name. The comment at the top of the script explains
why.

## A shell in the build image

To run the steps by hand, open a shell with the same setup as `build-engine.sh`:

```sh
docker build -t tendrive-build docker
docker run --rm -it -v "$PWD:/src" -v "$HOME/.cache/tendrive-go:/cache" -w /src/engine \
	-e GOPATH=/cache/gopath -e GOCACHE=/cache/build \
	-e CGO_ENABLED=1 -e CC=bb10-clang -e GOOS=qnx -e GOARCH=arm -e GOARM=7 \
	tendrive-build sh
```

Then, inside the container:

```sh
export GOWORK=$(sh /src/scripts/rclone-work.sh)
go list -m github.com/rclone/rclone                  # github.com/rclone/rclone v1.76.0 => /tmp/tendrive-work/rclone
go build -trimpath -ldflags="-s -w" -o /tmp/tendrived .
```

The image has no `git`, but it has `diff`, `patch`, `nm` and `comm`.

## Changing the build

### Adding a patch

1. **Copy the patched tree to the host.** In the shell above, run:

   ```sh
   export GOWORK=$(sh /src/scripts/rclone-work.sh)
   rm -rf /src/build/a && cp -r /tmp/tendrive-work/rclone /src/build/a
   ```

   `build/` is git-ignored. On a Linux host, the copy belongs to root.
2. **Make the change.** On the host, run `cp -r build/a build/b` and edit the file in `build/b`. Add a comment in the
   code that says why, as the existing patches do.
3. **Write the patch:**

   ```sh
   cd build && diff -u a/lib/http/middleware.go b/lib/http/middleware.go > ../engine/patches/rclone/<name>.patch
   ```

   Make one patch per change.
4. **Mind the order.** `build/a` already has every existing patch applied. If the new patch touches a file that
   another patch changes, give it a name that sorts after that patch. Otherwise its context won't match on the next
   run.
5. **Check it.** Run `scripts/build-engine.sh` and `scripts/test-engine.sh`; both apply the new patch.

To patch another dependency, add a `copy MODULE NAME` line to `rclone-work.sh` and put its patches in
`engine/patches/NAME/`. If QNX only needs to take a Linux file, call `qnx FILE...` after the copy instead of writing a
patch.

### Upgrading rclone

1. **Bump the version.** In the shell above, without `GOWORK`, so that `go` edits `engine/go.mod` itself:

   ```sh
   unset GOWORK
   go get github.com/rclone/rclone@vX.Y.Z && go mod tidy
   ```

   `pkg/sftp` and `adrg/xdg` move to whatever versions the new rclone requires. The `golang.org/x/sys` replace stays.
   If the new code needs an `x/sys` API that go-sys-qnx lacks for QNX, the build fails there, and you need a newer
   go-sys-qnx commit.
   Bump `golang.org/x/crypto/x509roots/fallback` along with rclone; it holds the engine's CA roots (`engine/roots.go`).
2. **Run `scripts/build-engine.sh`.** Each patch either applies or stops the build, with the file name and
   `Hunk #N FAILED`. For each failure, first check whether upstream fixed the problem (a `qnx` already in the build
   line, a fixed header, and so on); if so, delete the patch. If not, write the patch again against the new version,
   as above. The comment in the old patch says what it must do.
3. **Fix new QNX gaps.** A file in the new version may have no QNX variant. The symptom is `undefined: ...` or
   `build constraints exclude all Go files` in some package for qnx. Find the `//go:build` line that leaves QNX out,
   and add the file to `qnx.patch` or to a `qnx` call in `rclone-work.sh`.
4. **Test.** Run `scripts/test-engine.sh`, the build with its import check, and then the phone tests in
   `docs/TESTING.md`. Several patches change what `todtm` sees, so on the phone check at least listing, rename,
   upload, an OAuth sign-in and a Google document.

### Adding a backend

1. Add `_ "github.com/rclone/rclone/backend/<name>"` to `engine/main.go`.
2. Build. A dependency that fails to compile for QNX needs a patch, or a `qnx` call, as above. `not on BB10: ...` means
   that some cgo code calls a function the phone lacks.
3. Watch the size. Each backend brings its provider's SDK: the nine backends after `drive` took the binary from 24 to
   37 MB.

## Troubleshooting

| Symptom | Cause |
| --- | --- |
| `pull access denied for bb10-cxx20` | The base image doesn't have its local name: see "Requirements". |
| `Hunk #N FAILED` and the build stops | A patch's context no longer matches. Either the module changed (after an upgrade), or a new patch sorts before a patch it was made on top of. |
| `rclone-work: no linux in the build line of FILE` | Upstream changed that file's `//go:build` line. Check whether the `qnx` edit is still needed. |
| `not on BB10: <symbols>` | The binary imports C symbols that the phone's libraries don't define. It would fail to load on the phone. |
| `build constraints exclude all Go files` / `undefined: ...` for qnx | A file has no QNX variant: add it to `qnx.patch` or to a `qnx` call. |
| Odd compile or link errors after switching go-qnx by hand | The builds share a version string, so they share cached objects. Use `GO_QNX=`, which gives each image its own cache, or delete `~/.cache/tendrive-go/build`. |
| `x509: certificate signed by unknown authority` on the phone | BB10 has no CA store where Go looks. `engine/roots.go` embeds Mozilla's roots; any other `main` built this way needs the same import. |
