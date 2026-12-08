# Dropbox

You register the app in the Dropbox App Console with your Dropbox account. It is free and needs no review for your
own use.

| | |
| --- | --- |
| **Where** | [dropbox.com/developers/apps](https://www.dropbox.com/developers/apps) |
| **Time** | about 5 minutes |
| **Redirect URL** | `http://localhost:53682/` |
| **Allow public clients** | Allow |
| **You get** | an App key, 15 characters. (The App secret next to it is not needed.) |

## 1. Create the app

1. Open [dropbox.com/developers/apps/create](https://www.dropbox.com/developers/apps/create) and sign in with your
   Dropbox account.
2. **Choose an API:** **Scoped access** (shown as *Dropbox API* on some versions of the page).
3. **Choose the type of access you need:** **Full Dropbox**. (*App folder* would show Tendrive only one folder.)
4. **Name your app:** names are shared by all of Dropbox, so make it yours: `Tendrive-yourname`. If it is taken,
   add something.
5. Tick the agreement if asked and tap **Create app**. The app's page opens on the **Settings** tab.

## 2. Permissions

Open the **Permissions** tab and tick:

- `account_info.read`
- `files.metadata.write`
- `files.content.write`
- `files.content.read`
- `sharing.write`

Dropbox ticks `files.metadata.read` and `sharing.read` with them. Tap **Submit** at the bottom.

::: warning Before you sign in
Dropbox grants the permissions that were ticked at the moment you sign in. If you change them later, choose
**Sign in again** on the account in Tendrive.
:::

## 3. Redirect URL, public clients and keys

1. Back on the **Settings** tab, find **OAuth 2 → Redirect URIs**. Type `http://localhost:53682/` and tap **Add**.
   It appears in the list above the field.
2. In the same **OAuth 2** section, set **Allow public clients** to **Allow**. Tendrive signs in with PKCE, which
   this switch controls: with **Disallow**, Dropbox refuses the sign-in.
3. On the same tab, **App key** is the Client ID: the only value Tendrive needs. The **App secret** below it can
   stay where it is: with PKCE the sign-in does without it.

## 4. In Tendrive

1. Swipe down, **Settings → OAuth keys → Dropbox**. Paste the App key in **Client ID**, leave **Client secret**
   empty and tap **Save**.
2. **Add service → Dropbox**. The File Manager refuses a source whose name starts with "Dropbox", so Tendrive
   suggests `MyDropbox`. Tap **Add**.
3. Sign in to Dropbox. It shows your app's name and what it asks for: tap **Allow**.
4. The page says **Signed in**. Go back to Tendrive.

## Good to know

A new app is in *development* status, which allows the owner and up to 500 users: you are the only one. Nothing
expires; you do not need to apply for production.

## Troubleshooting

| You see | Do this |
| --- | --- |
| `Invalid redirect_uri` | The Redirect URIs list must have exactly `http://localhost:53682/`, with `http`, `localhost` and the final slash. |
| Dropbox refuses the sign-in and the Redirect URIs list is right | **OAuth 2 → Allow public clients** must be **Allow** (step 3). Change it, then **Sign in again**. |
| `invalid_client` or *Invalid client_id* | The App key was pasted wrong. Copy it again from **Settings**. If you also saved the App secret, it may be the problem: tap **Clear**, then save the App key alone. (An empty secret field keeps a secret already saved.) |
| The account works but uploads or renames fail with `missing_scope` | A permission was not ticked or not submitted. Tick the list in step 2, **Submit**, then **Sign in again**. |
| The account shows only one folder | The app was made with *App folder* access. Make a new app with **Full Dropbox**. |
