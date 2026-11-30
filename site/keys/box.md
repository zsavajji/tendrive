# Box

You register the app in the Box Developer Console with your Box account. It is free.

| | |
| --- | --- |
| **Where** | [app.box.com/developers/console](https://app.box.com/developers/console) |
| **Time** | about 5 minutes |
| **Redirect URL** | `http://127.0.0.1:53682/` |
| **You get** | a Client ID and a Client Secret, 32 characters each |

## 1. Create the app

1. Open the [Developer Console](https://app.box.com/developers/console) and sign in with your Box account. The first
   visit may ask you to accept the developer terms.
2. Tap **Create New App** (or **New App**, or **My Apps → Create New App**, depending on the console's version).
3. The app type: **Custom App** (called **User** on newer consoles).
4. **App name:** `Tendrive`. If it asks for a **Purpose**, choose **Automation**. **Next**.
5. **Authentication method:** **User Authentication (OAuth 2.0)**. Not *Server Authentication* (JWT or Client
   Credentials): those give no lasting sign-in, and the choice cannot be changed later.
6. Tap **Create App**. The app opens on the **Configuration** tab.

## 2. Configure it

On the **Configuration** tab:

1. **OAuth 2.0 Credentials:** the **Client ID** is shown; for the **Client Secret** tap **Fetch Client Secret** (or
   the copy button next to it). Keep both.
2. **OAuth 2.0 Redirect URI:** `http://127.0.0.1:53682/`. Plain `http` is allowed for this address; keep the final
   slash, and keep only this one URI.
3. **Application Scopes:** tick **Read all files and folders stored in Box** and
   **Write all files and folders stored in Box**.
4. Tap **Save Changes** at the top right.

## 3. In Tendrive

1. Swipe down, **Settings → OAuth keys → Box**. Paste the Client ID and the Client Secret, **Save**.
2. **Add service → Box**. The File Manager refuses a source whose name starts with "Box", so Tendrive suggests
   `MyBox`. Tap **Add**.
3. Sign in to Box. It asks you to **Grant access to Box**: tap it.
4. The page says **Signed in**. Go back to Tendrive.

## Troubleshooting

| You see | Do this |
| --- | --- |
| `redirect_uri_mismatch` or `insecure_redirect_uri` | The redirect URI must be exactly `http://127.0.0.1:53682/`: not `https`, not `localhost`. Fix it and **Save Changes**. |
| `redirect_uri_missing` | More than one redirect URI is configured. Keep only `http://127.0.0.1:53682/`. |
| `invalid_client` | Client ID or secret pasted wrong. Copy them again from **Configuration**. |
| *This app is not authorized by your enterprise* | A business Box account whose administrator restricts apps. Ask them to enable it in the Admin Console. |
| Uploads fail with a permission error | **Write all files and folders** was not ticked or not saved. Tick it, **Save Changes**, then **Sign in again**. |
