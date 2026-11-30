# Google Drive

Vous enregistrez l'application dans la console Google Cloud avec votre compte Google, dans le mode **Personal** de
Google : une application pour votre seul compte. C'est gratuit, Google ne la vérifie pas et la connexion n'expire
pas.

| | |
| --- | --- |
| **Où** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (console Google Cloud) |
| **Durée** | environ 5 minutes |
| **URL de redirection** | rien à enregistrer |
| **Vous obtenez** | un Client ID qui se termine par `.apps.googleusercontent.com`, et un Client secret qui commence par `GOCSPX-` |

::: info Un seul compte Google
Une application Personal ne laisse entrer que le compte Google qui l'a créée ; tout autre est refusé avec
`client_user_mismatch`. Créez-la en étant connecté avec le compte dont vous voulez le Drive dans Tendrive.
:::

## 1. Créer l'application

1. Ouvrez [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal),
   la page d'accueil de Google pour le mode Personal, et connectez-vous avec le compte Google dont vous voulez le
   Drive dans Tendrive. Acceptez les conditions si c'est votre première visite.
2. Remplissez ce qu'elle demande (le nom de l'application `Tendrive`, votre e-mail) et confirmez. Elle crée le
   projet, configure l'application et crée le client OAuth en une seule fois.
3. Copiez tout de suite le **Client ID** et le **Client secret** qu'elle affiche : Google n'affiche le secret
   **qu'une seule fois**, puis n'en garde que les quatre derniers caractères.

## 2. Activer l'API Google Drive

1. Ouvrez la [page de l'API Google Drive](https://console.cloud.google.com/apis/library/drive.googleapis.com).
2. Vérifiez que le projet indiqué en haut est celui que le mode Personal vient de créer (ouvrez le sélecteur de
   projet pour en changer).
3. Touchez **Enable**. La page passe aux détails de l'API, avec un bouton **Disable API** : cela veut dire qu'elle
   est activée.

## 3. Dans Tendrive

1. Balayez vers le bas, **Réglages → Clés OAuth → Google Drive**. Collez l'identifiant client et le secret client,
   **Enregistrer**.
2. **Ajouter un service → Google Drive → Ajouter**. Le navigateur ouvre la connexion Google.
3. Choisissez le compte qui a créé l'application.
4. Google liste ce que Tendrive demande : autorisez l'accès à vos fichiers Google Drive et touchez **Continue**.
5. La page indique **Signed in**. Revenez dans Tendrive : le compte affiche **My Drive** et **Shared with me**.

::: tip Secret perdu ?
Ouvrez [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients) dans le projet de
l'application, ouvrez le client, touchez **Add secret**, copiez le nouveau et enregistrez-le dans Tendrive. Puis
désactivez et supprimez l'ancien.
:::

## Dépannage

| Vous voyez | Que faire |
| --- | --- |
| `client_user_mismatch` | Vous vous êtes connecté avec un autre compte Google que celui qui a créé l'application. Choisissez ce compte à la connexion. |
| `invalid_client` | L'identifiant client ou le secret a été mal collé, ou le secret a été supprimé. Créez un nouveau secret (astuce plus haut). |
| `Google Drive API has not been used in project … or it is disabled` | L'API n'est pas activée dans le projet de l'application. Faites l'étape 2 en ayant ce projet sélectionné. |
| Le mode Personal n'est pas proposé, ou la page demande une organisation | Le compte appartient à une organisation Google Workspace dont l'administrateur restreint les applications. Demandez-lui, ou utilisez un compte Google personnel. |
