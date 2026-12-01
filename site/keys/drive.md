# Google Drive

You register the app in the Google Cloud console with your Google account, in Google's **Personal** mode: an app
for your own account only. It is free, Google does not review it, and the sign-in does not expire.

| | |
| --- | --- |
| **Where** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (Google Cloud console) |
| **Time** | about 5 minutes |
| **Redirect URL** | none for a **Desktop app** client (preferred); `http://127.0.0.1:53682/` for a **Web application** client |
| **You get** | a Client ID ending in `.apps.googleusercontent.com`, and a Client secret starting with `GOCSPX-` |

::: info One app per Google account
A Personal app lets in only the Google account that created it; any other is refused with `client_user_mismatch`.
Create it while signed in with the account whose Drive you want in Tendrive. For more Google accounts, see
[More Google accounts](#_4-more-google-accounts).
:::

## 1. Create the app

1. Open [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal),
   Google's onboarding page for Personal mode, and sign in with the Google account whose Drive you want in Tendrive.
   Accept the terms if it is your first visit.
2. Fill in what it asks (the app name `Tendrive`, your e-mail) and confirm. It creates the project, sets up the app
   and creates the OAuth client in one go.
3. Copy the **Client ID** and the **Client secret** it shows, now: Google shows the secret **only this once** and
   afterwards keeps only its last four characters.
4. Check the client's type: open [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients)
   and read the **Type** column.
   - **Desktop app**: nothing more to do. This is the type to prefer: Google accepts Tendrive's redirect without
     registering it.
   - **Web application**: open the client, under **Authorized redirect URIs** tap **Add URI**, enter exactly
     `http://127.0.0.1:53682/` (`http`, `127.0.0.1`, not `localhost`, the slash at the end) and **Save**. Without
     it Google refuses the sign-in. The change can take a few minutes to apply.

   If you make a client yourself with **Create client**, choose **Desktop app** as the Application type.

## 2. Turn on the Google Drive API

1. Open the [Google Drive API page](https://console.cloud.google.com/apis/library/drive.googleapis.com).
2. Check that the project named at the top is the one Personal mode just created (open the project picker to
   change it).
3. Tap **Enable**. The page changes to the API's details, with a **Disable API** button: that means it is on.

## 3. In Tendrive

1. Swipe down, **Settings → OAuth keys → Google Drive**. Paste the Client ID and the Client secret, **Save**.
2. **Add service → Google Drive → Add**. The browser opens Google's sign-in.
3. Choose the account that created the app.
4. Google lists what Tendrive asks for: allow access to your Google Drive files and tap **Continue**.
5. The page says **Signed in**. Go back to Tendrive: the account shows **My Drive** and **Shared with me**.

::: tip Lost the secret?
Open [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients) in the app's project, open the
client, tap **Add secret**, copy the new one and save it in Tendrive. Then disable and delete the old one.
:::

## 4. More Google accounts

Each Google account needs its own Personal app, and Tendrive can give each account its own key.

1. In the browser, sign in to Google with the **other** account (or use a private window), and do steps 1 and 2
   again with it: you get a second app, in a second project, with its own Client ID and secret.
2. In Tendrive, **Add service → Google Drive**. Leave the key in Settings as it is: it belongs to your first account.
3. Turn on **Use a different key for this account**, fill **Client ID for this account only** and
   **Client secret for this account only** with the second app's values, then tap **Add**.
4. Sign in with the second account.

The account's **Details** then say **This account's own key**. To go back to the key in Settings, open the account,
choose **Edit**, empty the Client ID for this account, **Save**, then **Sign in again**.

## Troubleshooting

| You see | Do this |
| --- | --- |
| `client_user_mismatch` | You signed in with another Google account than the one that created the app. Choose that account at sign-in, or give this account the key of its own app (step 4). |
| *Access blocked: … request is invalid*, `Error 400: redirect_uri_mismatch` | The client is a Web application without Tendrive's redirect URL. Add `http://127.0.0.1:53682/` to its Authorized redirect URIs (step 1.4), or create a Desktop app client and paste its keys in Tendrive. |
| `invalid_client` | The Client ID or secret was pasted wrong, or the secret was deleted. Make a new secret (tip above). |
| `Google Drive API has not been used in project … or it is disabled` | The API is not on in the app's project. Do step 2 with that project selected. |
| Personal mode is not offered, or the page asks for an organization | The account belongs to a Google Workspace organization whose administrator restricts apps. Ask them, or use a personal Google account. |
