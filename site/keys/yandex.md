# Yandex Disk

You register the app at Yandex OAuth with your Yandex account. It is free and needs no review.

| | |
| --- | --- |
| **Where** | [oauth.yandex.com](https://oauth.yandex.com/) |
| **Time** | about 5 minutes |
| **Redirect URL** | `http://127.0.0.1:53682/` |
| **You get** | a ClientID and a Client secret, 32 characters each |

## 1. Create the app

1. Open [oauth.yandex.com/client/new](https://oauth.yandex.com/client/new) and sign in with the Yandex account of
   your Disk.
2. **Service name:** `Tendrive`. (An icon is optional.)
3. **Platforms:** tick **Web services**. In **Redirect URI** type `http://127.0.0.1:53682/`. (Leave the suggested
   *URL for debugging* out.)
4. **Data access:** find **Yandex.Disk REST API** and tick:
   - **Read all of Yandex Disk** (`cloud_api:disk.read`)
   - **Write anywhere on Yandex Disk** (`cloud_api:disk.write`)
   - **Access information about Yandex Disk** (`cloud_api:disk.info`)

   Not *Access to app folder* alone: Tendrive would then see only one folder.
5. **Email for communication:** your address.
6. Tap **Create app**.

## 2. The keys

The app's page shows **ClientID** (the Client ID) and **Client secret**. You can come back to
[oauth.yandex.com](https://oauth.yandex.com/) to see them again.

## 3. In Tendrive

1. Swipe down, **Settings → OAuth keys → Yandex Disk**. Paste the ClientID and the Client secret, **Save**.
2. **Add service → Yandex Disk → Add**.
3. Sign in to Yandex. It shows your app's name and the access it asks for: tap **Allow**.
4. The page says **Signed in**. Go back to Tendrive.

## Troubleshooting

| You see | Do this |
| --- | --- |
| `redirect_uri does not match` or *invalid redirect_uri* | Edit the app at [oauth.yandex.com](https://oauth.yandex.com/): **Redirect URI** must be exactly `http://127.0.0.1:53682/`. |
| `invalid_client` | ClientID or secret pasted wrong. Copy them again from the app's page. |
| Every folder answers *403 Forbidden* | Only *Access to app folder* was ticked. Edit the app, tick the three permissions of step 1.4, then **Sign in again**. |
