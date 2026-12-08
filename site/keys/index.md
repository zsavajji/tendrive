# Your own keys

Google Drive, OneDrive, Dropbox, Box and Yandex Disk sign in with OAuth: you approve access in a browser, and the
service hands a token to the app that asked. Each service wants to know which app is asking, so the app needs a
registration, made of a **Client ID** and, for most services, a **Client secret**.

The Client ID is always needed. The secret is not, for Dropbox and Yandex Disk: Tendrive signs in to them with PKCE,
a one-time code made for each sign-in that does without the secret. Leave **Client secret** empty for those two.
Google Drive, OneDrive and Box still want it.

Tendrive does not ship a shared registration: a key built into the app could be pulled out of it and abused, and
then the service would block it for everyone. You create your own instead, once per service. It is free, it is
yours alone, and nobody else's use can slow it down or get it blocked.

MEGA, WebDAV, FTP, SFTP, SMB and S3 need no key: they sign in with their own user name and password or key file.

## Before you start

- **Time:** 5 to 15 minutes per service, once.
- **The account** you will use with Tendrive (your Google, Microsoft, Dropbox, Box or Yandex account).
- **A browser.** A computer is the most comfortable, but the phone's browser works too.
- **Somewhere to keep the values** until they are in Tendrive: some consoles show the secret only once.

## The steps, for every service

1. **Register the app** at the service, following its page:
   [Google Drive](./drive) · [OneDrive](./onedrive) · [Dropbox](./dropbox) · [Box](./box) · [Yandex Disk](./yandex).
2. **Register the redirect URL** the page gives. Tendrive shows the same URL on the service's page under
   **Settings → OAuth keys**. It must match exactly: `http`, not `https`; `localhost` or `127.0.0.1` as given; the
   port `53682`; the slash at the end.
3. **Put the keys in Tendrive.** Swipe down from the top of the screen, open **Settings → OAuth keys** and tap the
   service. Paste the Client ID, and the Client secret if the service needs one, and tap **Save**. The line at the
   top now says **Your key**.
4. **Add the account.** On the main screen choose **Add service**, then the service. The form says
   **Uses your own key**. Tap **Add**. A browser opens on the service's sign-in page: sign in and allow access. When
   the page says **Signed in**, go back to Tendrive. The account appears in the list and in the File Manager.

If you add a service that has no key yet, the form asks for the Client ID and Client secret itself: fill them (the
secret only if the service needs one) and tap **Add**. Tendrive keeps them as the service's key, as if you had saved
them in **Settings → OAuth keys**.

## Getting the keys onto the phone

A Client ID is 15 to 80 characters long; nobody wants to type it. Pick one:

- **Do it all on the phone.** Open the console in the phone's browser, press and hold on the value, choose
  **Copy**, switch to Tendrive, press and hold in the field and choose **Paste**.
- **From a computer.** Send the values to yourself (an e-mail, a note that syncs, a message) and copy them from
  it on the phone. Delete that message afterwards: the secret is a password.

## Changing or removing a key

The key in **Settings → OAuth keys** is the one every new account of that service uses. Save a new key there, then
open each account that uses it and choose **Sign in again**: the account switches to the new key. **Clear** removes
the key; accounts keep working, but the next **Sign in again** needs a key.

## A key for one account only

An account can also have a key of its own, for example a second Google account (each Google account needs its own
app). When you add the account, turn on **Use a different key for this account** and fill
**Client ID for this account only** and **Client secret for this account only**; on an existing account, use
**Edit**, then **Sign in again**. Its **Details** say
**This account's own key**. Empty that Client ID to go back to the key in Settings.

## When the sign-in fails

Tendrive shows **Sign-in failed** with a hint and the service's own message. Each service's page has its own list;
the most common causes are:

| The message mentions | What it means |
| --- | --- |
| `redirect_uri_mismatch`, `AADSTS50011`, `invalid redirect_uri` | The redirect URL registered at the service differs from the one Tendrive shows. Check `http`, the host, the port and the final slash. |
| `invalid_client`, `unauthorized_client` | The Client ID or secret is wrong, or belongs to another service. Paste both again. |
| `access_denied` | Access was declined in the browser. Sign in again and allow it. |
| `code has expired` | The sign-in took too long. Start again and finish within a few minutes. |
