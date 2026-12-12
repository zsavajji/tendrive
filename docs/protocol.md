# Tendrive: the UI and the engine

The contract between the Cascades UI (`app/`) and the headless engine (`engine/`, `tendrived`). When
the code changes, this file changes with it.

## 1. The link

As in base-bb10 (`docs/02-architecture.md`, section 3): loopback TCP with a token.

- The engine binds `127.0.0.1` port 0, makes a 128-bit token (32 hex characters, new at every start)
  and writes `<data>/engine.json`, mode 0600, by rename: `{"port":41234,"token":"…"}`. It removes the
  file on a clean stop.
- One JSON object per line, UTF-8, at most 1 MiB.
- The first line of a connection must be `hello`:
  `{"@":"h","cmd":"hello","token":"<token>","proto":1}`. A wrong token or another first command gets
  the error `auth` and the connection closes; a wrong `proto` gets `proto` and closes.
- Requests carry `"@"` (a string id) and `"cmd"`. Replies echo the id:
  `{"@":"7","ok":true,"result":{…}}` or `{"@":"7","ok":false,"error":{"code":"…","message":"…"}}`.
  Switch on `code`; `message` is English, for logs and as a last resort on screen.
- Events carry `"ev"` and no `"@"`. Every authenticated connection gets every event.
- **Replies can arrive in any order.** Every command but `status`, `signin.cancel` and `upload.cancel`
  runs beside the connection's reader (a sign-in waits for the user, switching an account off waits
  for its server to stop), so those three are answered meanwhile. Match replies by id.
- A connection that has not sent a good `hello` within 10 s is closed.
- A client that stops reading is closed once 256 lines are queued for it. The UI reconnects and sends
  `status`.

## 2. Accounts

An account is an rclone remote in `<data>/rclone.conf`. Its name is also the name of its File
Manager source and of `/accounts/1000/shared/<name>`, so a name must match
`^[A-Za-z0-9][A-Za-z0-9_-]{0,31}$`. Each account has its own WebDAV server on `127.0.0.1`, on a port
the engine assigns at creation (the lowest free one in 47811 to 47842) and never changes. All servers
ask for user `u` and the password `secret` of `status` (32 hex characters, made at the first start,
kept in `<data>/webdav.secret`, mode 0600).

A Google Drive account is served as a folder holding "My Drive" and "Shared with me" (a `combine`
remote `<name>.all` the engine makes and hides).

`Remote`, as every reply and event gives it:

```
{"name":"GoogleDrive","type":"drive","enabled":true,"port":47811,"serving":true,"error":"","pins":[Pin…]}
```

Every list of `Remote` (`status`, the `remotes` event, `remote.order`) comes in the user's order,
kept in `rclone.conf` as `tendrive_order` (0, 1, 2, ...); a new account comes last, a rename keeps the
position, and accounts without the key (made before) come after the ordered ones, by name.

`enabled` is the user's choice and is kept. `serving` says the WebDAV server is up now. `error` is the
reason an enabled account is not serving (English), else empty. `pins` are its offline folders (`[]` when
none; see "Offline folders"). `Pin`:

```
{"path":"My Drive/Work","local":"/accounts/1000/shared/GoogleDrive offline/Work","lastRun":"2026-12-08T10:00:00Z",
 "error":"","conflicts":0,"deletes":0,"deletesSide":"","needsResync":false,"running":false,"session":"…"}
```

`path` is the folder below the account's served folder (for Drive it starts with "My Drive" or "Shared
with me" and goes at least one folder further; never the account's root). `local` is its copy on the
phone: `/accounts/1000/shared/Tendrive/<name>/<last element of path>`, or `<last> 2`, `<last> 3`... when
another pin of the account has that folder or it exists already (a removed pin's kept files are never
merged into). `lastRun` is the end of the last successful run (RFC 3339, UTC), `""` before the first.
`error` is the last run's error (English), `""` after a success. `conflicts` counts the files in `local`
changed on both sides that wait for the user's choice (`pin.conflicts`). `deletes` counts the files deleted on side
`deletesSide` (`phone` or `cloud`) that the last run would not delete on the other side without the user's OK
(`pin.sync` with `force`); 0 and `""` otherwise. `needsResync`: bisync cannot go on from its listings; the pin waits until
`pin.sync` asks for a resync. `running`: a run is going. `session` is bisync's name for the pair (the
prefix of its files in the workdir), for the engine's own use. Drive pins leave Google Docs out: they
have no size or modification time to compare, and stay online only.

## 3. Commands

| `cmd` | Fields | `result` |
|---|---|---|
| `hello` | `token`, `proto` | `{"version":"1.0.4","rclone":"v1.76.0","memMB":128,"locked":false}` |
| `status` | | `{"version":…,"rclone":…,"memMB":…,"secret":"…","remotes":[Remote…],"uploads":[Upload…],"signin":{"name":…,"url":…},"locked":false}` (`signin` is `null` when none is waiting) |
| `remote.create` | `name`, `type`, `params` (an object of strings), `advanced` (optional boolean, not in `params`) | a `Step` |
| `remote.answer` | `name`, `state`, `result` (a string) | a `Step` |
| `remote.signin` | `name` | a `Step`: signs an existing OAuth account in again (with its own key if it has one, else the default's: section 8) |
| `signin.cancel` | | `{}`; the waiting `remote.create`, `remote.answer` or `remote.signin` fails with `cancelled` |
| `remote.set` | `name`, `enabled` | the `Remote` |
| `remote.delete` | `name`, `deleteLocal` (optional boolean, default `false`) | `{}`; with `deleteLocal` its offline folders (`Tendrive/<name>`) go too: they may hold edits not synced yet |
| `remote.get` | `name` | `{"name":"s","params":{"host":"example.com","port":"22"},"saved":["pass"],"icon":"service"}`: the login details for an edit form (see below) and the File Manager icon choice (section 11); an OAuth account adds `"ownKey":true|false` (section 8) |
| `remote.about` | `name` | `{"supported":true,"total":n,"used":n,"free":n,"trashed":n}` (bytes; a number the service does not give is left out) or `{"supported":false}` (see below) |
| `remote.update` | `name`, `newName` (optional), `params` (an object of strings, optional), `icon` (optional: `service`, `tendrive` or `system`) | the `Remote` (under its new name) |
| `remote.order` | `names` (an array: every account's name, once, in the new order) | `{"remotes":[Remote…]}`, in the new order; also sent as a `remotes` event. Any other list of names is `bad_request` |
| `list` | `name`, `path` (`""` is the root) | `{"dirs":["Documents","Photos"]}`: folders only, sorted |
| `upload` | `name`, `dir`, `files` (absolute paths on the phone) | `{"ids":["1","2"]}` |
| `upload.cancel` | `id` | `{}` |
| `pin.add` | `name`, `path` | `{"pins":[Pin…]}` of that account; the first run (a resync) starts at once. A bad path or the root is `bad_request`; a path that is, holds or lies in a pin of the account is `exists` |
| `pin.remove` | `name`, `path`, `deleteLocal` (boolean) | `{"pins":[Pin…]}`; stops the pin's run if one is going. With `deleteLocal` its local folder goes too; `Tendrive/<name>` goes once empty |
| `pin.conflicts` | `name`, `path` | `{"conflicts":[{"file":"a/b.txt","exists":true,"size":n,"time":"…","copies":[{"name":"a/b.txt.cloud1","side":"cloud","size":n,"time":"…"}]}]}`: the files changed on both sides, by name; `exists`, `size` and `time` are the version that has the name now (`exists` false when none has), `copies` the others, newest first (`side`: where the version came from; times RFC 3339 UTC) |
| `pin.resolve` | `name`, `path`, `choices` (an array of `{"file":…,"keep":…}`, at least one; `keep` `""`: the version that has the name, else the `name` of one of its copies) | the same as `pin.conflicts`, after the change; for each choice the other versions are deleted, then one run follows. Every choice is checked first: a `file` with no conflict (or given twice) is `not_found`, any other `keep` `bad_request`, and then nothing is changed |
| `pin.sync` | `name`, `path` (optional), `resync` (optional boolean, needs `path`), `force` (optional boolean: the user's OK for `deletes`) | `{}` at once: that pin (or every pin of the account) runs next, beside the connection; `resync` makes it a resync, `force` lifts the delete limit for that run (section "Offline folders") |
| `master.apply` | | `{}`: the app has written its "Enabled" switch to `settings.ini` (see "Files in the data folder"); the engine reads it. On: it serves the enabled accounts. Off: it stops every server (the `remotes` event follows) and, once no UI is connected, exits |
| `clients.get` | | `{"clients":[Client…]}`: where each OAuth type's client comes from (see "OAuth keys") |
| `clients.set` | `type`, `id`, `secret` | the same as `clients.get`, after the change |
| `settings.get` | | `{"maxTransfers":2,"syncMinutes":60,"wifiOnly":false,"syncOnChange":true,"liveSync":true,"conflictMode":"ask"}`: the app's settings (see "Settings") |
| `settings.set` | any of `maxTransfers` (an integer, 1 to 8), `syncMinutes` (15, 30, 60, 180, 360, 720 or 1440), `wifiOnly`, `syncOnChange` or `liveSync` (a boolean), `conflictMode` (`ask`, `keep`, `local` or `remote`) | the same as `settings.get`, after the change; neither, or anything else, is `bad_request` |
| `vault.get` | | `{"mode":"device"\|"passphrase","locked":false}` |
| `vault.unlock` | `passphrase` | `{"mode":…,"locked":false}`; a wrong one is `bad_passphrase` (answered after 1 s) |
| `vault.set` | `passphrase` | `{"mode":…,"locked":false}`: a non-empty passphrase switches to passphrase mode (or changes it), `""` back to device mode |

`locked` is `true` while the engine has a passphrase and has not been given it (see "The vault"). While it is, `status` lists no
accounts, and every command above that works on accounts (`remote.*`, `list`, `upload`, `pin.*`, `clients.*`, `settings.*`, `vault.set`) fails with
`locked`. `hello`, `status`, `signin.cancel`, `upload.cancel`, `master.apply`, `vault.get` and `vault.unlock` work.

`memMB` is the engine's `RLIMIT_DATA` in MiB (30 without the memory patch, 128 with it; 0 if unlimited).

### Step

```
{"done":true,"remote":Remote}
{"done":false,"question":{"state":"…","name":"config_type","help":"…","type":"string",
  "default":"","required":false,"password":false,"exclusive":true,
  "choices":[{"value":"onedrive","help":"OneDrive Personal or Business"}]}}
```

A question is one of rclone's own (its `help` is rclone's English text). The UI shows it and sends the
answer with `remote.answer` and the question's `state`. `type` is `string`, `bool` or `int`; a `bool`
is answered `"true"` or `"false"`. With `exclusive`, the answer must be one of `choices`.

The engine answers by itself the questions whose answer is always the same here (`config_is_local`:
`true`; `config_refresh_token`: `true`), so the UI never sees them.

After an OAuth sign-in it also answers (`autoAnswer` in `engine/engine.go`; each answer is logged at NOTICE as
`account "x": answered <question> = <answer>`), in `remote.create`, `remote.answer` and `remote.signin` alike:

| Type | Question | Answer |
|---|---|---|
| `onedrive` | `config_type` | `onedrive` (OneDrive Personal or Business) |
| `onedrive` | `config_driveid` | the question's own default (the first drive rclone lists, the user's main one) |
| `onedrive` | `config_drive_ok` | `true` |
| `drive` | `config_change_team_drive` | `false` (Tendrive serves My Drive and Shared with me) |

`remote.create` with `"advanced": true` turns these off: the UI sees those questions (a Shared Drive, a SharePoint
site, another drive). The flag is kept for that pending create, so it also holds for its `remote.answer` steps; it
is not stored in the account, and `remote.signin` never uses it.

During OAuth the command does not return: the engine sends the event `signin`, and the reply comes when
the provider's redirect has reached `http://127.0.0.1:53682/` on the phone (or on `signin.cancel`, or
after 10 minutes: `timeout`). One sign-in at a time: a second gets `busy`.

A `remote.create` that fails or is cancelled leaves no account behind. A new account is enabled.

### What `remote.create` takes

`type` is one of `drive`, `onedrive`, `dropbox`, `box`, `yandex`, `mega`, `webdav`, `ftp`, `sftp`, `smb`, `s3`.
`params` are rclone's own option names for the backend (`url`, `vendor`, `user`, `pass`, `host`,
`port`, `access_key_id`, …). Passwords are sent plain; the engine obscures them as rclone expects.

The engine adds what the phone needs: Drive's `scope` and export formats, Dropbox's chunk size, and for an OAuth
type the default client of the chain in section 8 (`client_id`, `client_secret`). An OAuth `params` with a non-empty
`client_id` (and optionally `client_secret`) gives the account a key of its own instead (section 8).

`sftp` only: `key_file` is a path on the phone (a private key picked by the user). The engine reads the
file once and keeps its text in the account as rclone's `key_pem`; the path is not kept.
`key_file_pass` is the key's passphrase. The engine pins the server's host key at the first connection
(rclone's `host_keys`); a different key later fails the account with "host key mismatch" in its `error`.
To accept a new key, remove the account and add it again.

`ftp`, `sftp` and `smb` only: `folder` (not a rclone option) is a folder of the server the account serves instead of its root:
the File Manager source, `list` and `upload` all work inside it. It is rclone's own `remote:path`, so `/srv/files` is
absolute and `files/phone` is relative to the login's home (SFTP) or the server's start folder (FTP). The engine trims
spaces and a trailing `/` (a lone `/` stays), and refuses a value with a `..` element or a line break; any other type with a
`folder` param, even an empty one, is `bad_request`. It is kept as the engine-owned key `tendrive_folder` in the account's
section; empty means none. For `smb` the root of the remote lists the server's shares, so `folder` is `share` or `share/path`: set, the account serves that share (or a folder in it) instead of the share list.

### What `remote.update` takes

`newName` renames the account; `""` or absent keeps the name. A rename keeps the port, the account's
cache and its `enabled` state; the File Manager source follows the name. `params` are the same option
names as in `remote.create`, and only the ones given change:

- a key that is **omitted** keeps its value; `""` **clears** it;
- passwords are sent plain and the engine obscures them (as in create); `key_file` (sftp) is a path
  on the phone, read once into `key_pem` as in create;
- `type`, `token`, `key_pem`, `host_keys`, `pin_host_key` and keys starting with `tendrive_` or `config_`
  are refused (`bad_request`), as is a name that is not an option of the backend;
- `folder` (ftp, sftp and smb, as in create) sets the folder, or removes `tendrive_folder` when empty; omitted keeps it.
  Any other type is `bad_request`. A changed folder clears the account's VFS cache (the old folder's files are of no use to the new one);
- an sftp change of `host` or `port` to a new value drops the pinned host key and pins the server's key
  again at the next connection. Nothing else re-pins: to accept a changed host key of the same host and
  port, remove the account and add it again;
- an OAuth account's `client_id` and `client_secret` set, replace or drop the account's own key as section 8 says;
- `icon` is the account's File Manager icon (section 11), a field of its own because `tendrive_*` keys are refused in `params`;
  omitted keeps it, anything but the three values is `bad_request`;
- everything is checked before anything changes. `bad_name`, `exists` (the new name is taken),
  `not_found`, and `busy` while a sign-in is waiting or an upload of this account is not finished.

The account's server stops and starts again with the new details; `remote.update` returns when it has
been told to start (the `remotes` event says when it serves).

`remote.about` asks the service for its quota, as rclone's `About`, on the account's own remote (for a Drive account
not the `<name>.all` combine, which would add "My Drive" and "Shared with me" up; and not of the whole server: when the account has a `folder` it asks `name:folder`, so an smb account with a folder gives its share's size, an smb account with no folder (the share list) has no numbers, and sftp's `df` runs on that folder). A service that has no quota
(`supported` false: rclone's `Features().About` is nil or answers "not implemented") is not an error. A failure
(offline, the service refused) is the error `rclone` with the text in `message`; it gives up after 30 s. SFTP asks the
server for `statvfs@openssh.com` and falls back to running `df`; a server with neither gives an `rclone` error or
`supported` false. Unknown account: `not_found`.

`remote.get` gives `params` (every stored option as a string, none of the engine's keys, no secret) and
`saved`, the names of the secrets that are set but never given back: password options (`pass`,
`key_file_pass`, ...), `key_file` when a key is kept, and `client_secret` when an OAuth account has its own key and a secret. The OAuth token is not shown. For `sftp` with a pinned key it also gives `"hostKey"`: the fingerprint
of each pinned key (rclone's `host_keys`, `<algo> <base64>` entries), as `<algo> SHA256:<base64>` (what `ssh-keygen -l`
shows), joined with `, `; absent until the key is pinned. `params.folder` is the stored `tendrive_folder` of an ftp, sftp or smb account
that has one (no key when there is none).

### Offline folders

A pin keeps a folder of an account as real files on the phone, synced both ways with rclone's bisync
(path1 the cloud, path2 the phone; compared by size and modification time). One run at a time across
all accounts. Runs happen at the engine's start, every `syncMinutes` (section 10, default an hour), when the network comes back or
changes, after `pin.add`, `pin.sync` and `pin.resolve`, with `syncOnChange` soon after the local folder changes, and with `liveSync`
while the File Manager is open and the screen on (section 10); otherwise nothing polls the cloud in between. With `wifiOnly` the automatic runs (start, timer, network, change) wait while the default connection is mobile data; the ones the user asks for run on any network. A pin waits while the vault is locked, the
"Enabled" switch is off or its account is off. An engine that runs a pin does not exit while idle.

- A run that would delete more than half of the files on either side stops, deleting nothing (a wiped
  folder, a missing card), unless those are 10 files or fewer: then it runs again without the limit. Over
  10 it sets `deletes` and `deletesSide` and waits for `pin.sync` with `force`. bisync also never syncs a
  side that has no file left; the engine then deletes on the other side the files of bisync's last
  listing (same 10-file rule, same `force`) and runs a resync of the two empty sides.
- Apps cannot make a folder in `/accounts/1000/shared` itself (its group `1000_shared` has `r-x`), so
  the first run makes `shared/Tendrive` through the root helper, as `root:1000_shared` mode 2770 like
  `documents/`; the engine makes everything below it. A link there (an account named Tendrive) is
  refused, and `Tendrive` is not allowed as an account name. It is a plain folder, with no File Manager
  record: with one the File Manager took it for a cloud source and offered no Paste.
- A file changed on both sides (setting `conflictMode` `ask` or `keep`): the newer keeps the name, the other is kept beside it, on both sides,
  as `<file>.cloud<n>` or `<file>.phone<n>` after the side it came from (`conflicts`). A wrong phone clock
  picks the wrong winner but loses nothing: `pin.resolve` lets the user choose. With `local` or `remote` the phone's or
  the cloud's version wins, newer or not, and the other is deleted: no copy, no conflict. It works on the phone's
  copy (the copy put in place keeps its own modification time, so the run sees a change) and asks for a
  run, which takes the choice to the cloud.
- A failed run is tried again at the next one, going back to the last good listings if it must. When
  that cannot work, `needsResync` is set and the pin waits for `pin.sync` with `resync`. A resync
  makes the cloud side win: a file that differs takes the cloud's version (a file only on the phone is
  kept and uploaded).
- A rename of the account moves `Tendrive/<name>` with it; a change of an ftp, sftp or smb account's
  folder removes its pins (the local files stay); `remote.delete` removes them, and with `deleteLocal`
  the local files too.

## 4. Uploads (the Share target)

With the "Enabled" switch off `upload` fails with `disabled`. `upload` copies each file into folder `dir` of the account (for a Drive account, `""` means "My Drive"), one at a time, in the engine, so it goes on
when the UI closes. `Upload`:

```
{"id":"1","name":"GoogleDrive","file":"photo.jpg","state":"running","bytes":1048576,"size":4194304,"error":""}
```

`state` is `queued`, `running`, `done`, `failed` or `cancelled`. `status` lists the uploads not yet
finished and the last 20 finished ones (kept in memory only).

## 5. Events

| `ev` | Fields | When |
|---|---|---|
| `remotes` | `remotes` (the whole list) | an account was added, removed, switched, or its `serving` or `error` changed; a pin was added or removed, or its run started or ended |
| `signin` | `name`, `url` | the user must open `url` (`http://127.0.0.1:53682/auth?state=…`) in a browser on this phone |
| `upload` | an `Upload` | its state changed; while `running`, at most twice a second |
| `vault` | `locked`, `mode` | the vault was unlocked (`{"locked":false,"mode":"passphrase"}`), or `vault.set` changed its mode. After an unlock it comes before the `remotes` event that carries the accounts: a client must not take the empty list of a locked engine for "no accounts" |

## 6. Error codes

`auth`, `proto`, `bad_request` (a field is missing or wrong), `unknown_cmd`, `bad_name` (does not match
the pattern), `exists`, `not_found`, `no_port` (32 accounts already), `busy`, `cancelled`, `timeout`,
`no_key` (an OAuth service with no default key of the user, for an account with no key of its own: `remote.create`, `remote.signin`; see section 8), `rclone` (rclone refused; its text is in `message`), `io` (a local file could not be read), `locked` (the
vault is locked: `vault.unlock` first), `disabled` (`upload` while the app's "Enabled" switch is off), `bad_passphrase` (`vault.unlock` with a wrong passphrase).

## 7. The engine's command line

| Form | Does |
|---|---|
| `tendrived` | the packaged service: data folder from `$HOME`; any argument (the navigator adds the package name and `invoke://localhost`) is logged and ignored |
| `tendrived --data DIR` | the same service on another data folder, for a test run |
| `tendrived rclone ARGS…` | plain rclone, as the gate scripts use it |

Files in the data folder: `engine.json`, `rclone.conf` (always encrypted, see "The vault"; it also holds the sections
`tendrive.clients`, see "OAuth keys", and `tendrive.settings`, see "Settings"), `vault.key` (device mode) or `vault.salt` (passphrase mode), `webdav.secret`,
`cache/` (rclone's VFS cache: uploads waiting to be sent), `bisync/<name>/` (an account's `pins.json`, and one bisync workdir
per pin, named as its local folder: listings and lock), `logs/tendrived.log` (the previous one is kept once it passes
1 MB). A file `verbose` there raises rclone's log level from NOTICE to INFO.

The app also keeps `settings.ini` in the data folder (QSettings INI; `[General]` `master=true` is its "Enabled" switch, Tendrive on or off). While it is off
(or the file has no `master`) the engine serves no account (`start` refuses, so `remote.set`, `remote.create` and a network
retry serve nothing either), `upload` fails with `disabled`, the app has removed the boot timer, and the engine exits by itself 30 s
after the last UI disconnects, or 30 s after it started if none ever connected (one timer, armed by those events: no polling).
`master.apply` makes it re-read the file. The File
Manager's records are in PPS, which is empty after a reboot: an engine that starts unlocked reads the master switch and, when an
enabled account that serves has no `/pps/system/filesystem/remote/<name>`, registers the sources itself (`engine/sources.go`: waits up
to 60 s for the servers, then runs the root helper with the app's script, keeping other apps' entries of the servers list, and logs
`sources: registered A, B`, `sources: taken X`, `sources: no root helper`). A locked engine does nothing: the app syncs after the unlock.

The record's `online` attribute follows the account's server (`applyOnline`, `engine/icons.go`): `true` when it starts, `false` when
it fails or stops and, for every account, when the engine stops (an install, its own exit), logged as
`sources: <name> online: false`. With the "Enabled" switch off the app removes the records, so the sources disappear instead
(Passport, 2026-12-12): "(offline)" is for an engine that goes while its sources stay, as in an update. With `online::false`
the File Manager shows the source as "(offline)" and does not open it; with `online::true` and no server behind it the source
opens and every folder is an I/O error (both seen on the Passport, 2026-12-12).
The records are world-writable, so this needs no root; a record that is not there is never made. An engine that is killed
cannot write it, and leaves `true` behind until the next start. todtm writes `online::true` (and its own `icon_path`) into
every record it attaches, each time it starts: a File Manager closed for a minute and opened again while the engine is down
(after an update, before Tendrive is opened) shows the source as online again, with empty folders, no error (Passport, 2026-12-12).

In the `rclone` form, a config named by `--config` (or `RCLONE_CONFIG`) that has a `vault.key` or `vault.salt` beside it
is read with the engine's key: with `vault.key` nothing more is needed; with `vault.salt` set `RCLONE_CONFIG_PASS` to the
passphrase (the engine derives the key from it; a missing or wrong one stops with a message, never a prompt). A config with
no vault file beside it is left to rclone (its own `RCLONE_CONFIG_PASS`).

## 8. OAuth keys

An account of an OAuth type (`drive`, `onedrive`, `dropbox`, `box`, `yandex`) signs in with a client (an app registration)
chosen by a chain, first hit wins (`engine/clients.go`, `clientSources`):

1. `user`: the keys the user saved with `clients.set`, in the `rclone.conf` section `tendrive.clients` (`<type>_id`,
   `<type>_secret`; the secret obscured like a password). The name is not a valid account name, so it is never an account.
2. (a system-wide source, shared by every app on the phone, would go here: one more `clientSource` before the next)
3. none: `source` is `none`. rclone's shared client ids are never used.

The chain gives the **default** key of a service. An account may have a **key of its own** instead (Google's "Personal" apps
admit only the account that created them, so a second Google account needs its own app). It is marked in the account's section
by the engine-owned key `tendrive_ownkey = true`; the account's `client_id` and `client_secret` are then its own, and the default
is never copied over them. `tendrive_ownkey` is not in `remote.get`'s `params` and `params` cannot set it (like the other
`tendrive_*` keys), and a rename keeps it.

- `remote.create` of an OAuth type with a non-empty `client_id` in `params` makes an account with its own key: that id, the
  `client_secret` of `params` if given (else none: the default's secret is never kept with another id), and `tendrive_ownkey`.
  It needs no default key. A `client_secret` with no `client_id` is ignored. Without a `client_id` the account takes the
  chain's `client_id` and `client_secret`; with source `none` the answer is `no_key` and nothing is made.
- `remote.signin` of an account with its own key keeps its `client_id` and `client_secret` (no `no_key` check). Of any other
  OAuth account it takes the changed default at "Sign in again": the engine rewrites `client_id` and `client_secret` from the chain
  before it signs in; with source `none` it answers `no_key` and leaves the account's config as it is.
- `remote.update` of an OAuth account takes `client_id` and `client_secret` in `params` (the token stays; the UI tells the user to
  sign in again):
  - a non-empty `client_id` sets it and `tendrive_ownkey`. A non-empty `client_secret` replaces the saved one; an empty or absent
    one keeps it, except that if the id changed on an account that was on the default key, the default's secret is deleted;
  - an empty `client_id` on an account with its own key removes `client_id`, `client_secret` and `tendrive_ownkey`: the account takes
    the default at its next `remote.signin` (nothing is applied now);
  - an empty `client_id` on an account without its own key changes nothing about the key.
- `remote.get` of an OAuth account gives `"ownKey": true|false`. `params.client_id` is there only when it has its own key; a
  `client_secret` is never in `params`: it is in `saved` when the account has its own key and a secret. The default's id and secret
  are never given.

Saving or clearing a default key does not touch existing accounts by itself (one made with rclone's shared client keeps working).

`Client`, as `clients.get` lists the five types in this order, always:

```
{"type":"drive","source":"user"|"none","redirect":"http://127.0.0.1:53682/"}
{"type":"drive","source":"user","id":"…","hasSecret":true,"redirect":"…"}   # id and hasSecret only for source "user"
```

A secret is never given back. `clients.set` takes `type` (one of the five, else `bad_request`), `id` (`""` clears that type's
user client, secret too) and `secret` (`""` with a non-empty `id` keeps the saved secret). `redirect` is the URL the user must
register in the OAuth app, the one the backend sends to the provider (rclone `backend/<type>/<type>.go`, `oauthConfig.RedirectURL`;
`lib/oauthutil`): drive, box, yandex `http://127.0.0.1:53682/` (`oauthutil.RedirectURL`); onedrive, dropbox
`http://localhost:53682/` (`oauthutil.RedirectLocalhostURL`). The engine's sign-in server listens on `127.0.0.1:53682`.

PKCE (RFC 7636): drive, onedrive, dropbox and yandex sign in with a `code_challenge` (S256) and send its `code_verifier` at the
token exchange; box does not (its API lists no PKCE parameters). rclone turns PKCE on only for kdrive, so `usePKCE`
(`engine/clients.go`, the `pkce` flag of `oauthTypes`) wraps each backend's `RegInfo.Config` and hands the sign-in a copy of its
`oauthutil.Config` with `UsePKCE` set. PKCE stands in for the secret, never for the id: `client_id` is always sent, and
`clients.set` with an empty `id` clears the key. The secret, as each provider documents it:

| Type | Secret with PKCE |
| --- | --- |
| dropbox | not needed; the app's OAuth 2 setting "Allow public clients" must be Allow, since it also controls PKCE |
| yandex | not needed ("you don't need to pass the secret key" when `code_verifier` is sent) |
| drive | Desktop app client: documented as optional, reported as still required; Web application client: required |
| onedrive | Web platform: required; "Mobile and desktop" (public client): must be absent (`AADSTS700025` otherwise) |
| box | required (no PKCE) |

rclone sends whatever secret is saved together with the verifier.

## 9. The vault

`rclone.conf` is always encrypted with rclone's own scheme (the file holds the lines `# Encrypted rclone configuration File`
and `RCLONE_ENCRYPT_V0:`, then base64 of a nonce and a NaCl secretbox). The engine gives rclone `hex(key)` as the config
password (`config.SetConfigPassword`) for a random 32-byte key of its own, before the config is read. Where the key comes from
is one of the key sources (`engine/vault.go`, `keySources`); the first one set up in the data folder, and able to open
`rclone.conf`, is the mode:

| Mode | Key | Files | After a restart |
|---|---|---|---|
| `device` | 32 random bytes made at the first start | `vault.key`, mode 0600 | unlocked: boot start works |
| `passphrase` | scrypt(passphrase, salt, N=1<<14, r=8, p=1, 32 bytes; 16 MiB) | `vault.salt` (16 random bytes) | locked until `vault.unlock` |

(A system-wide key source, a key kept by the platform outside the data folder, would be one more `keySource` before these.)
Nothing derived from the passphrase is written anywhere. A restart in passphrase mode starts the engine **locked**: the
link, `engine.json`, the navigator and `status` work, but no account is loaded and no server runs, so the File Manager
sources have nothing behind them. The UI must not sync the File Manager sources from the empty list of a locked engine.
`vault.unlock` loads the accounts, starts the servers, sends the `vault` event and then `remotes`. Unlock tries are
serialized and a wrong passphrase is answered after 1 s.

`vault.set` (unlocked only) re-encrypts `rclone.conf` with the new key, checks it reads back, then deletes the old mode's
file. With the key and the salt both on disk (a crash in between), the engine uses the one that opens `rclone.conf`.
Changing a passphrase keeps the salt. `vault.set ""` in device mode does nothing. The engine takes any non-empty
passphrase; the app asks for 8 characters or more.

An engine that finds a plain `rclone.conf` (0.1.0.6 and 0.1.0.7) makes a device key and encrypts it at the first start; the
log says `vault: rclone.conf was plain, now encrypted with the device key`. One that finds an encrypted file it has no key for
moves it to `rclone.conf.undecryptable` and starts with no accounts (loading it would end the engine, saving would destroy it).

The engine never prompts for a password: it sets rclone's `AskPassword` off (rclone's `config.Decrypt` asks when the key is
missing or wrong, and `config.LoadedData` ends the process when the file cannot be read), and checks a key against the file
(`opens`) before anything loads it.

## 10. Settings

`settings.get` and `settings.set` read and write the app's settings, kept in the `rclone.conf` section `tendrive.settings`
(outside `nameRe`, like `tendrive.clients`, so it is never an account). A change applies at once, with no restart, and is read
again at every start (and at `vault.unlock`).

`maxTransfers` (key `max_transfers`, default 2, 1 to 8) limits how many file transfers run at once, across all accounts,
because every open file holds a read buffer (4 MiB) and memory followed the number of files the File Manager opened. It is a
gate in the WebDAV servers (`engine/gate.go`, rclone patch `transfer-gate.patch`):

- the GET of a file and every PUT take a slot and hold it until the request ends; with all slots taken they wait (no reply is
  sent yet), in no particular order, and go on when a transfer ends or the limit grows;
- PROPFIND, OPTIONS, MKCOL, MOVE, COPY, DELETE, HEAD and the GET of a directory (a listing) are never held;
- a request whose client goes away while it waits is dropped (503, nothing served), and takes no slot;
- a lower limit never cuts a transfer that already runs: it only keeps new ones waiting until fewer than the limit run.

The uploads of the Share card (`upload`) are not counted: they are the engine's own, one at a time.

`syncMinutes` (key `sync_minutes`, default 60; 15, 30, 60, 180, 360, 720 or 1440) is how often every offline folder syncs
("Offline folders"). A change starts the wait again: the next run comes a whole interval later.

`wifiOnly` (key `wifi_only`, default false) holds the offline folders' automatic runs while the default connection is mobile
data: the default interface of `/pps/services/networking/all/status_public` has `type::cellular` in its object under
`interfaces/` (`msm0` on the Q10; Wi-Fi's `bcm0` says `wifi`). A run the user asks for (`pin.add`, `pin.sync`, `pin.resolve`) goes
anyway. A change of network (mobile data to Wi-Fi among them) starts a run of every pin.

`syncOnChange` (key `sync_on_change`, default true) runs a pin soon after its local folder changes: every 10 s the engine
walks each pin's folder (one not running or already due, of an enabled account) and sums the names, sizes and modification
times; a sum that differs from the one taken after the pin's last run, and is the same as at the previous look, makes the
pin due (an automatic run: `wifiOnly` holds it). So a change runs 10 to 20 s later, and a file still being copied in waits
until it stops growing. A change made while the pin runs is taken as the run's own and waits for the next timer.

`liveSync` (key `live_sync`, default true) follows the cloud closely while the File Manager is open and the screen on
(`engine/live.go`). Every 3 s the engine reads the navigator's world-readable objects in `/pps/services/navigator`: the
screen is on when `state` has `idleMode::not idle` and `isDeviceLocked::notLocked` (`idle` and `screenLocked` with it off),
and the File Manager is open while its `rundata_sys.perimeterbrowser.<id>` exists and is not `pooled` (that object appears
about a minute after a launch; until then a `curr_window` naming it counts). Not "on screen": checked on the Passport
against the system log's "pid N has the foreground" through launches, cards, active frames and app switches, `state`'s
`curr_window` and `fullscreen` and the File Manager's own `window_state` each went stale in some session. When it opens
every pin runs (once a minute at most), and each pin follows its account's change feed, rclone's `ChangeNotify`: Dropbox's
long-poll, the change lists of Drive, OneDrive and Box checked every 10 s. A change in the pin's folder makes it due (an
automatic run). An account with no feed (Yandex, MEGA, WebDAV, FTP, SFTP, SMB, S3) runs its pins every minute instead.
Drive and Box find a change's path from the folders they listed, so each feed lists the pin's folders first, and a new
folder when it is reported. There is no real push: the services' webhooks need an address on the internet. A run's own
uploads come back through the feed and run the pin once more; Drive misses a file deleted for good (not trashed), which the
next run takes.

The File Manager sources follow the cloud the same way, with or without an offline folder. When the File Manager opens,
every served account forgets its listings (rclone's `vfs/forget`), so the next look at a folder asks the service; then its
change feed, on the server's own remote, makes it forget the folder a change is in. That is what rclone's `poll_interval`
does, which stays off: it cannot be stopped at once (Dropbox holds its long-poll for minutes), and an idle engine must not
poll. An account with no feed lists a folder again after a minute (`dir_cache_time` `1m`; `5m`, rclone's default, with a
feed), File Manager open or not. The engine cannot make the File Manager look again: a folder already on screen shows the
change when todtm next lists it.

`conflictMode` (key `conflict_mode`, default `ask`) is what a run does with a file changed on both sides ("Offline
folders"): `ask` and `keep` keep the other version as a copy, and the app asks whether to resolve them now only with `ask`;
`local` and `remote` keep only the phone's or the cloud's version (bisync's `--conflict-resolve path2`/`path1` with
`--conflict-loser delete`). A resync still makes the cloud side win. With `ask` and no UI connected, a run that finds new
conflicts posts a Hub notification (item id `<name>|<path>`; its title and text come from `conflict-note.txt`, which the UI
writes in the data folder in the phone's language) that opens the app on the folder's conflicts (target
`com.zsavajji.tendrive.app`, action `com.zsavajji.tendrive.CONFLICTS`, `text/plain` payload `<name>\n<path>`); it is
deleted when the folder's conflicts reach 0.

## 11. Icons in the File Manager

The File Manager draws a source's icon from the `icon_path::<folder>/` attribute of its record
`/pps/system/filesystem/remote/<name>`. The folder holds four files by fixed name (`81x81-color-transparent.png`,
`81x81-color-transparent-etched.png`, `81x81-grayscale-transparent.png`, `81x81-grayscale-transparent-balance.png`);
the sources list uses the grayscale-named ones, the white active frame the colour-named ones; ours are the glyph on
transparent, light grey under the grayscale names (like the system's own) and dark grey under the colour names. todtm sets `icon_path`
to its own folder (a computer icon) in the record and in its `data/cfs/<name>/PROPS.ini` each time it attaches a source
(each todtm start, so after a reboot); editing PROPS.ini does not help. The records are world-writable and the File
Manager follows a change of `icon_path` at once.

An account's choice is `tendrive_icon` in its `rclone.conf` section (a key the engine owns, like `tendrive_port`),
set with `remote.update`'s `icon`, given by `remote.get`, kept by a rename:

| `icon` | `icon_path` |
|---|---|
| `service` (default; also when the key is missing) | `<icons>/<type>/` (`drive`, `onedrive`, ..., `s3`): the service's glyph, grey on transparent |
| `tendrive` | `<icons>/tendrive/`: the app's icon |
| `system` | not touched: todtm's own icon, which comes back at todtm's next attach (it does not come back at once) |

`<icons>` is `<sandbox>/app/public/icons`: the package ships `app/public/icons/<choice>/` as public assets
(`<asset path="public/icons" public="true">icons</asset>`, `public/icons/...` in the `.bar`; `scripts/gen-icons.py` makes
them), the sandbox is the parent of the data folder (`<sandbox>/data` is `$HOME`; the engine is
`<sandbox>/app/native/tendrived`, so the folder beside the executable is the fallback). A type with no such folder is left alone.
`engine/icons.go`:

- applies the icon to every enabled account whose record exists: after the engine starts, after `vault.unlock`, after the
  registration of `engine/sources.go`, after `remote.set` enables an account and after `remote.update`; it reads the record
  and appends the line `icon_path::<folder>/` only when it differs (PPS updates that attribute), and logs at NOTICE
  `icons: <name> → <choice>` for each write, never per wake-up;
- on the phone only (`engine/icons_qnx.go`; other systems have a no-op), watches the records so that todtm's rewrite is undone at
  once: per account a goroutine reads `/pps/system/filesystem/remote/<name>?wait,delta` (PPS: `?wait` makes a read block until
  the object changes, `delta` returns only what changed) and applies after each wake-up. It ends when the record is gone
  (removed, or a reboot), or the account is disabled, renamed or removed, or chose `system`; `applyIcon` starts it again.
  One more goroutine reads the folder of the records with `?wait,deltadir` (a read returns the records created and
  removed): a record the app registers a while after the engine made the account, or after a reboot, gets its icon and its
  watcher;
- backs off: more than 5 corrections within a minute (something else keeps rewriting the record) and the watcher logs
  `icons: <name> keeps being rewritten; waiting a minute` and sleeps a minute.

The apply logic takes the icons folder and the records folder as fields of the engine, so the tests use temp folders.

