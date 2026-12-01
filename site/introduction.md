# Tendrive

Tendrive puts your cloud storage in the BlackBerry 10 **File Manager**, next to the phone's own storage: Google
Drive, OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP, SMB and S3. Each account is a folder you open
like any other. A folder is listed when you open it and a file is fetched when you tap it; what you copy in,
rename or delete goes back to the service. Nothing is mirrored on the phone, and every app that opens files
through the File Manager can use your cloud.

::: warning A rooted phone
Tendrive needs a **rooted** BlackBerry 10.3.3 phone: adding a source to the File Manager writes system settings
that only root may write. It is an independent project, not affiliated with Google, Microsoft, Dropbox, Box,
Yandex, MEGA or BlackBerry. Use it at your own risk.
:::

## What it does

**Accounts**
- Google Drive (My Drive and Shared with me), OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP
  (password or private key), SMB (Windows shares) and S3-compatible storage.
- Sign in through the browser you choose on the phone; Tendrive's page tells you when to go back.
- Rename an account, change its login details, reorder the list, switch it on and off.
- Account details: the connection, the storage used and free, the SFTP server's key, the File Manager's cache.

**In the File Manager**
- Each account is a source, on demand: no sync, no copy on the phone.
- Free up the File Manager's cache, for one account or all.
- Share files into an account from any app; the upload goes on after you close Tendrive.
- A limit to parallel transfers (2 by default) keeps memory in check.

**Security**
- The file that holds your accounts is always encrypted.
- An optional passphrase, never stored: with it, nothing can be read off the phone's storage.
- Your own sign-in keys for each service, kept in that encrypted file. See [Service setup](./keys/).
- SFTP server keys are pinned the first time you connect.

**On BlackBerry 10**
- The engine starts at boot, and your sources come back by themselves after a restart.
- Settings in the swipe-down menu.
- English, German, French, Hindi, Indonesian, Italian, Polish, Russian, Ukrainian and Vietnamese.

## How it works

Tendrive is two programs in one package:

- **The engine** (`tendrived`) runs in the background, also when the app is closed. It talks to your services
  with [rclone](https://rclone.org) and serves each account to the phone itself, on an address only the phone
  can reach.
- **The app** is where you add and manage accounts. It registers each account with the File Manager's own
  service for network folders, which is how the File Manager shows it.

### Built on

- **[rclone](https://rclone.org)** ([source](https://github.com/rclone/rclone), MIT license) is the base of the
  engine: every service Tendrive supports, the sign-ins and the network folders it serves come from rclone, with a
  few changes for BlackBerry 10 and for the File Manager.
- **[bb-fme](https://github.com/JBraddockm/bb-fme)** first documented how a folder is added to the BlackBerry 10
  File Manager as a source. Tendrive registers its accounts the same way.

## What you need

- A BlackBerry 10.3.3 phone, rooted.
- The memory patch for background services (the *headless-mem* addon), which raises their limit from 30 MB to
  128 MB. Tendrive offers to install it from its **About** page.
- A modern browser on the phone for the sign-ins: Google refuses the phone's built-in one.
- For Google Drive, OneDrive, Dropbox, Box and Yandex Disk, your own sign-in key for each service:
  [Service setup](./keys/) shows how, step by step.

## Getting started

1. Install Tendrive and open it. If the **About** page offers the memory patch, install it.
2. For a service that signs in with OAuth (Google Drive, OneDrive, Dropbox, Box, Yandex Disk), create your key
   first: follow its page under [Service setup](./keys/).
3. Choose **Add service**, pick the service, and sign in.
4. Open the File Manager: the account is there, next to the phone's storage.

The File Manager has rules of its own that Tendrive handles for you. A source's name must not start with
OneDrive, Dropbox or Box, so Tendrive suggests names like `MyOneDrive`. The File Manager sorts the sources by
itself. And it reads the list of sources only when its network service starts, so Tendrive offers to restart that
service after you add or rename an account.
