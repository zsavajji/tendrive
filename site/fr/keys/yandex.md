# Yandex Disk

Vous enregistrez l'application sur Yandex OAuth avec votre compte Yandex. C'est gratuit et sans aucune validation.

| | |
| --- | --- |
| **Où** | [oauth.yandex.com](https://oauth.yandex.com/) |
| **Durée** | environ 5 minutes |
| **URL de redirection** | `http://127.0.0.1:53682/` |
| **Vous obtenez** | un ClientID, de 32 caractères. (Le Client secret à côté n'est pas nécessaire.) |

## 1. Créer l'application

1. Ouvrez [oauth.yandex.com/client/new](https://oauth.yandex.com/client/new) et connectez-vous avec le compte
   Yandex de votre Disk.
2. **Service name :** `Tendrive`. (L'icône est facultative.)
3. **Platforms :** cochez **Web services**. Dans **Redirect URI**, tapez `http://127.0.0.1:53682/`. (Laissez de côté
   l'*URL for debugging* suggérée.)
4. **Data access :** trouvez **Yandex.Disk REST API** et cochez :
   - **Read all of Yandex Disk** (`cloud_api:disk.read`)
   - **Write anywhere on Yandex Disk** (`cloud_api:disk.write`)
   - **Access information about Yandex Disk** (`cloud_api:disk.info`)

   Pas seulement *Access to app folder* : Tendrive ne verrait alors qu'un seul dossier.
5. **Email for communication :** votre adresse.
6. Touchez **Create app**.

## 2. Les clés

La page de l'application affiche **ClientID** (l'identifiant client) et **Client secret**. Tendrive n'a besoin que du
ClientID : il se connecte avec PKCE, qui se passe du secret. Vous pouvez revenir sur
[oauth.yandex.com](https://oauth.yandex.com/) pour le revoir.

## 3. Dans Tendrive

1. Balayez vers le bas, **Réglages → Clés OAuth → Yandex Disk**. Collez le ClientID dans **Identifiant client**,
   laissez **Secret client** vide et touchez **Enregistrer**.
2. **Ajouter un service → Yandex Disk → Ajouter**.
3. Connectez-vous à Yandex. Il affiche le nom de votre application et l'accès demandé : touchez **Allow**.
4. La page indique **Signed in**. Revenez dans Tendrive.

## Dépannage

| Vous voyez | Que faire |
| --- | --- |
| `redirect_uri does not match` ou *invalid redirect_uri* | Modifiez l'application sur [oauth.yandex.com](https://oauth.yandex.com/) : le **Redirect URI** doit être exactement `http://127.0.0.1:53682/`. |
| `invalid_client` | Le ClientID a été mal collé, ou un secret enregistré ne lui correspond pas. Touchez **Effacer**, puis enregistrez le ClientID seul, copié de nouveau depuis la page de l'application. (Un champ de secret vide conserve un secret déjà enregistré.) |
| Chaque dossier répond *403 Forbidden* | Seul *Access to app folder* était coché. Modifiez l'application, cochez les trois autorisations de l'étape 1.4, puis **Se reconnecter**. |
