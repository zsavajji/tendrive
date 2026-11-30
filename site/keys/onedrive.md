# OneDrive

You register the app in Microsoft Azure (Microsoft Entra ID) with a Microsoft account. Registering an app is free,
but Microsoft asks for an Azure account first.

| | |
| --- | --- |
| **Where** | [portal.azure.com](https://portal.azure.com/), **App registrations** |
| **Time** | about 15 minutes, more the first time if you need an Azure account |
| **Redirect URL** | `http://localhost:53682/`, platform **Web** |
| **You get** | an Application (client) ID like `1a2b3c4d-…` (36 characters), and a secret Value of about 40 characters |

## 1. An Azure account

Open [portal.azure.com](https://portal.azure.com/) and sign in with your Microsoft account (the one of your OneDrive
is simplest). If the portal opens, go on to step 2.

If it asks you to sign up, create a [free Azure account](https://azure.microsoft.com/free/) with the same Microsoft
account. Microsoft verifies who you are with a phone number, an address and a credit card; app registrations are
free and nothing is charged for them.

## 2. Register the app

1. In the portal's search bar type `App registrations` and open it (or open
   [App registrations](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade) directly).
2. Tap **New registration**.
3. **Name:** `Tendrive`.
4. **Supported account types:** *Accounts in any organizational directory (Any Microsoft Entra ID tenant -
   Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)*. This is the one that lets a personal OneDrive
   sign in; the wording may differ slightly, but it is the choice that names *personal Microsoft accounts*.
5. **Redirect URI:** in the first box choose **Web**; in the second type `http://localhost:53682/`. Type it rather
   than paste it, so no space comes along.
6. Tap **Register**.

The app's **Overview** opens. Copy the **Application (client) ID**: that is the Client ID. (Not the *Directory
(tenant) ID* or the *Object ID* under it.)

## 3. Make a client secret

1. In the app's left menu open **Certificates & secrets**, the **Client secrets** tab, and tap
   **New client secret**.
2. **Description:** `Tendrive`. **Expires:** the longest offered (24 months). Tap **Add**.
3. The new row has a **Value** and a **Secret ID**. Copy the **Value** now: it is the Client secret, and the portal
   hides it as soon as you leave the page.

::: warning The Value, not the Secret ID
Both look alike. The Secret ID is the wrong one: the sign-in then fails with `AADSTS7000215`.
:::

## 4. Give it access to your files

1. In the left menu open **API permissions** and tap **Add a permission**.
2. Choose **Microsoft Graph**, then **Delegated permissions**.
3. Use the search box to find and tick each of these:
   `Files.Read`, `Files.ReadWrite`, `Files.Read.All`, `Files.ReadWrite.All`, `Sites.Read.All`, `offline_access`,
   `User.Read` (already there in a new app).
4. Tap **Add permissions**. The list shows them all with the type *Delegated*.

## 5. In Tendrive

1. Swipe down, **Settings → OAuth keys → OneDrive**. Paste the Client ID and the secret's Value, **Save**.
2. **Add service → OneDrive**. The File Manager refuses a source whose name starts with "OneDrive", so Tendrive
   suggests `MyOneDrive`. Tap **Add**.
3. Sign in with your Microsoft account. Microsoft lists what *Tendrive* asks for, with your app marked
   *unverified*: it is your own app. Tap **Accept**.
4. The page says **Signed in**. Go back to Tendrive.

## Keeping it working

The secret expires after the period you chose (at most 24 months). When it does, sign-ins fail with
`AADSTS7000222`. Make a new secret (step 3), save it in Tendrive, and choose **Sign in again** on each OneDrive
account.

## Troubleshooting

| You see | Do this |
| --- | --- |
| `AADSTS7000215` (invalid client secret) | You copied the Secret ID, or a part of the Value. Make a new secret and copy its **Value**. |
| `AADSTS50011` (redirect URI mismatch) | Under **Authentication**, the **Web** platform must have exactly `http://localhost:53682/`. |
| `AADSTS700025` (public client) | The redirect URL was added under *Mobile and desktop applications*. Either remove it there and add it under **Web**, or clear the secret in Tendrive and save only the Client ID. |
| `userAudience` or *not enabled for consumers*, or `AADSTS50020` | The supported account types exclude personal accounts. Make a new registration with the choice in step 2.4. |
| *Need admin approval* | A work or school account whose organization blocks unverified apps. Ask its administrator to approve the app, or register it in that organization's own directory. |
| `AADSTS7000222` (expired secret) | See *Keeping it working* above. |
