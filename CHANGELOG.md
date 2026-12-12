# Changelog

## 1.0.4 — 2026-12-12

### NEW
- Offline folders: keep a folder of an account as real files on the phone, synced both ways and usable without
  a network. "Keep a folder offline" on the account page picks the folder; the copy is in `Tendrive/<account>`
  in the phone's storage. Each folder has Sync now, Full sync and Stop keeping offline. A Google Drive folder
  must be inside My Drive or Shared with me, and Google Docs stay online only.
- When offline folders sync: when the engine starts, when the network comes back, on a timer (every 15 minutes
  to once a day; every hour by default), and a few seconds after you add, change or delete a file on the phone
  ("Sync on change").
- Live sync in the File Manager: while the File Manager is open and the screen is on, offline folders follow
  the cloud, at once with Dropbox, within seconds with Google Drive, OneDrive and Box, and every minute with
  the other services. The accounts shown in the File Manager follow the same way: a change made elsewhere
  shows when you next open the folder, with no wait for the listing to expire.
- Wi-Fi only: the automatic syncs wait for Wi-Fi. Sync now and adding a folder run on any network.
- Conflicts: a file changed both on the phone and in the cloud keeps both versions, the newer under its name
  and the other beside it as `<file>.cloud1` or `<file>.phone1`. "Resolve conflicts" lists them with each
  version's size and date; choose Phone or Cloud for each file, then Apply. The Conflicts setting chooses
  between Ask, Keep both, Always the phone's and Always the cloud's.
- A BlackBerry Hub notification when a sync finds conflicts while the app is closed. A tap opens the app on
  that folder's conflicts, and the notification goes when they are resolved.
- A sync that would delete more than half of a folder's files (more than 10) deletes nothing and asks first.
- Removing an account, or an offline folder, asks whether to delete the copy on the phone too.
- "Restart File Manager service" in the swipe-down menu, for when the offer after adding, renaming or removing
  an account was put off.

### IMPROVED
- Google Drive sign-in always shows Google's account chooser, so a key made by another Google account than
  the one the browser remembers can sign in.
- Yandex Disk, MEGA, WebDAV, FTP, SFTP, SMB and S3 accounts list a folder again after one minute, not five.
- While Tendrive is being updated, or when an account's server cannot start, the account shows as "(offline)" in
  the File Manager and does not open, where it opened and gave an I/O error.
- "Tendrive" is refused as an account name: the offline folders are kept under it.
- The note of an empty folder sits in the middle of the page.

## 1.0.2 — 2026-12-08

### IMPROVED
- Google Drive, OneDrive, Dropbox and Yandex Disk sign in with PKCE: a sign-in code caught on its way back to
  the phone is useless without a one-time value that never leaves Tendrive. Box does not support it.
- Dropbox and Yandex Disk need only the Client ID: leave Client secret empty. The key screens say so, and the
  guides for both services, in every language, no longer ask for the secret.
- Dropbox: the key screens and the guide say to set the app's OAuth 2 → Allow public clients to Allow. With
  Disallow, Dropbox refuses the sign-in. Accounts already signed in keep working; set it before you next tap
  Sign in again.

### FIXED
- Strings with →, — or … showed in English in every language: the Dropbox note, "Saved — leave empty to keep"
  and "Loading…". They are translated now.

## 1.0.1 — 2026-12-02

### NEW
- SMB accounts: Windows and Samba shares, with host, port, user, password and domain. The top level lists the
  server's shares (no `IPC$`, no `ADMIN$`). The optional field takes a share or a folder in it (`share/folder`).
  The account has its own File Manager icon.
- Memory patch documentation (`docs/memory-patch.md`): how the optional root addon raises the engine's memory
  cap from 30 to 128 MiB, how Tendrive installs it, and how to undo it.

### IMPROVED
- "Show in File Manager" is now "Enabled", on the main page and on each account. Turned off, it stops the
  engine too: no account is served, uploads are refused, the start-at-boot timer is removed, and the engine
  exits 30 s after the app closes. Turned back on, everything starts again.
- Account details ask for the size of the account's folder, not its root. An SMB share shows its disk's used
  and free space; the share list shows none.
- Google Drive guide: covers both client types. A Desktop app client needs nothing registered; a Web application
  client needs `http://127.0.0.1:53682/` in its redirect URIs. The troubleshooting table names Google's
  "Access blocked: request is invalid" error, in every language.
- The app's log shows the engine's error message, not only its code.

### FIXED
- SMB form: the optional field is labelled "Share (optional)", since its first part names the share.

## 1.0.0 — 2026-12-01

The first release.

### NEW
- Cloud storage as sources in the BlackBerry 10 File Manager, on demand: no sync, no copy on the phone.
- Accounts: Google Drive (My Drive and Shared with me), OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV,
  FTP, SFTP (password or private key) and S3-compatible storage.
- An FTP or SFTP account can serve a folder of the server instead of its root.
- Sign in through the browser you pick, with your own OAuth client keys for each service, or one per account.
- Edit, rename, reorder and switch accounts on and off. Account details show the connection, the storage
  used and free, the SFTP server's key and the File Manager's cache.
- A File Manager icon for each account.
- Share files into an account from any app. The upload goes on after you close Tendrive.
- A limit on parallel transfers (2 by default).
- The account file is always encrypted, with an optional passphrase that is never stored. SFTP server keys
  are pinned the first time you connect.
- The engine starts at boot, and the sources come back by themselves after a restart.
- An optional memory patch for rooted phones, from the About page.
- A guide in nine languages (the Guide entry in the swipe-down menu), with step-by-step pages for creating
  your own keys.
- The app in English, German, French, Hindi, Indonesian, Italian, Polish, Russian, Ukrainian and Vietnamese.

### IMPROVED
- Add service shows the key fields only when Settings has no key for that service. "How to create your key"
  is a button, and the key pages use bigger text.
- The sign-in page shows a spinner after you come back from the browser.
- Move up and Move down use arrow icons.
- Links open in the app you choose. About links to the author's website.

### FIXED
- A Client ID pasted with `http://` in front of it works.
- File Manager icons appear on every phone.
