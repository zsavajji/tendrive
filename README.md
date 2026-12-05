<p align="center">
  <img src="app/assets/images/icon-144.png" width="120" alt="Tendrive icon">
</p>

<h1 align="center">Tendrive</h1>

<p align="center">
  <b>Your cloud storage in the BlackBerry 10 File Manager</b><br>
  Made for the Q10. Works on the Classic, Passport and the rest of the BB10 family.
</p>

<p align="center">
  <img alt="Version" src="https://img.shields.io/badge/version-1.0.1-0098F0">
  <img alt="Platform" src="https://img.shields.io/badge/platform-BlackBerry%2010.3-222222">
  <img alt="UI" src="https://img.shields.io/badge/UI-Cascades%20%2F%20Qt%204.8-41CD52">
  <img alt="Engine" src="https://img.shields.io/badge/engine-Go%20%2B%20rclone-00ADD8">
  <img alt="Root" src="https://img.shields.io/badge/needs-root-B22222">
  <img alt="License" src="https://img.shields.io/badge/license-MIT-blue">
</p>

<p align="center">
  <a href="https://zsavajji.github.io/tendrive/"><b>Guide</b></a> ·
  <a href="https://zsavajji.github.io/tendrive/keys/">Service setup</a>
</p>

---

Tendrive puts Google Drive, OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP, SMB and S3
accounts in the BlackBerry 10 File Manager, next to the phone's own storage. A folder is listed when
you open it and a file is fetched when you tap it; what you copy in, rename or delete goes back to the
service. Nothing is mirrored on the phone, and every app that opens files through the File Manager
can use your cloud.

> [!NOTE]
> Tendrive is an independent project. It is not affiliated with or endorsed by Google, Microsoft,
> Dropbox, Box, Yandex, MEGA or BlackBerry. It needs a **rooted** phone: registering File Manager
> sources writes system objects only root may write. Use it at your own risk.

## Guide

**[zsavajji.github.io/tendrive](https://zsavajji.github.io/tendrive/)**: what Tendrive is, and how to set up
each service, with step-by-step pages for creating your own sign-in keys for Google Drive, OneDrive, Dropbox, Box
and Yandex Disk. In English, Italian, French, Polish, Russian, Ukrainian, Vietnamese, Hindi and Indonesian; the
app's **Guide** menu opens it in the phone's language. Its source is in [`site/`](site/) (VitePress).

## Features

**Accounts**
- Google Drive (My Drive and Shared with me), OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV,
  FTP, SFTP (password or private key), SMB (Windows shares) and S3-compatible storage
- Sign in through the browser you pick on the phone; Tendrive's page tells you when you can go back
- Edit an account's login details, rename it, reorder the list, switch it on and off
- An FTP, SFTP or SMB account can serve a folder of the server instead of its root (for SMB, a share or a folder in it)
- Account details: the connection, the storage used and free, the SFTP server's key, the File
  Manager's cache

**File Manager**
- Each account is a source, on demand: no sync, no copy on the phone
- Free up the File Manager's cache, for one account or all
- Share files into an account from any app; the upload goes on after you close Tendrive
- A limit to parallel transfers (2 by default) keeps memory in check

**Security**
- The account file is always encrypted
- Optional passphrase, never stored: with it, nothing can be read off the phone's disk
- Your own OAuth client keys for each service, kept in the encrypted file
- SFTP server keys are pinned the first time you connect

**BlackBerry 10 integration**
- The engine starts at boot, and your sources come back by themselves after a restart
- Settings, the guide and About in the swipe-down menu; dialogs that wait for you when you come back from the browser
- English, German, French, Hindi, Indonesian, Italian, Polish, Russian, Ukrainian, Vietnamese

## How it works

```
             one .bar, one sandbox
 ┌─────────────────────────┐            ┌──────────────────────────┐
 │ Tendrive   (UI)         │  loopback  │ tendrived   (engine)     │
 │ Cascades · Qt 4.8 · C++ │◄──────────►│ Go · rclone · headless   │◄──► the services
 │                         │  TCP+token │                          │
 └───────────┬─────────────┘            └────────────┬─────────────┘
             │ registers (root)        WebDAV per account (127.0.0.1)
             ▼                                       ▲
     File Manager sources ──► sys.cfs.webdav.todtm ──┘
```

Tendrive ships as one `.bar` with two processes:

- **`tendrived`, the engine**, written in Go and cross-compiled for BB10 (QNX on ARMv7) with
  [go-qnx](https://github.com/zsavajji/go-qnx). It runs [rclone](https://rclone.org), with a few patches
  for QNX and for the File Manager's WebDAV client, and serves each account over WebDAV on loopback.
  It runs as a BB10 headless service, so the sources keep working after the UI closes.
- **`Tendrive`, the UI**, a native Cascades app (Qt 4.8, C++ and QML). It talks to the engine over a
  token-protected loopback socket as NDJSON, and registers each account with the phone's own WebDAV
  resource manager (`sys.cfs.webdav.todtm`) as root, which is how the File Manager sees it.

The File Manager has its own rules, found the hard way and handled for you: a source name must not
start with OneDrive (nor, to be safe, Dropbox or Box); there is no display name apart from the source
name; the File Manager orders the sources itself; and its WebDAV service reads the list of sources only
when it starts, so Tendrive offers to restart it after you add or rename an account.
[`docs/TESTING.md`](docs/TESTING.md) has the details.

## Requirements

- BlackBerry 10.3.3, rooted with AutoRoot v4 (`/base/bin/__root`)
- The `headless-mem` addon, which raises BB10's 30 MB memory cap for background services to 128 MB.
  Tendrive offers to install it from the About page
- A modern browser on the phone for OAuth sign-ins: Google refuses the built-in one
- For OAuth services, your own client keys (swipe down → Settings → OAuth keys), created as the
  [Service setup](https://zsavajji.github.io/tendrive/keys/) guide shows. Each service's page in the app
  shows the redirect URL to register with the provider

## Building

You need Docker and the local image `yamsergey/bb10-ndk:0.6`.

```sh
./scripts/test-engine.sh     # the engine's tests, on the PC
./scripts/build-engine.sh    # build/tendrived for BB10
./scripts/build-app.sh       # build/tendrive.bar: engine + UI, unsigned
```

The engine is rclone cross-built for BB10 with patches; [`docs/building-rclone.md`](docs/building-rclone.md)
explains that build, its extra image (`bb10-cxx20:19.1.7-7`) and how to upgrade rclone or add a patch.

`build-app.sh` also needs [authman-rlimit](https://github.com/zsavajji/authman-rlimit) cloned beside this
repo as `../rlimit-patch`: the app bundles its `headless-mem` addon.
The resulting `.bar` is unsigned: install it on a rooted BB10 phone ([`docs/TESTING.md`](docs/TESTING.md),
section 6).

## License

Copyright © 2026 Andrea Faggin.

Tendrive is free software under the [MIT License](LICENSE).

The engine is built on [rclone](https://github.com/rclone/rclone) (MIT). Its other libraries are under
Apache-2.0, BSD, ISC and MIT licenses, and two of HashiCorp's (go-cleanhttp, go-retryablehttp) under the
Mozilla Public License 2.0, which applies to their own files only. The way a File Manager source is
registered was first documented by [bb-fme](https://github.com/JBraddockm/bb-fme).
