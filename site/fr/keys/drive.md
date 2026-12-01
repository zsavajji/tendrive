# Google Drive

Vous enregistrez l'application dans la console Google Cloud avec votre compte Google, dans le mode **Personal** de
Google : une application pour votre seul compte. C'est gratuit, Google ne la vérifie pas et la connexion n'expire
pas.

| | |
| --- | --- |
| **Où** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (console Google Cloud) |
| **Durée** | environ 5 minutes |
| **URL de redirection** | aucune pour un client **Desktop app** (préféré) ; `http://127.0.0.1:53682/` pour un client **Web application** |
| **Vous obtenez** | un Client ID qui se termine par `.apps.googleusercontent.com`, et un Client secret qui commence par `GOCSPX-` |

::: info Une application par compte Google
Une application Personal ne laisse entrer que le compte Google qui l'a créée ; tout autre est refusé avec
`client_user_mismatch`. Créez-la en étant connecté avec le compte dont vous voulez le Drive dans Tendrive.
Pour d'autres comptes Google, voir [Plusieurs comptes Google](#more-google-accounts).
:::

## 1. Créer l'application

1. Ouvrez [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal),
   la page d'accueil de Google pour le mode Personal, et connectez-vous avec le compte Google dont vous voulez le
   Drive dans Tendrive. Acceptez les conditions si c'est votre première visite.
2. Remplissez ce qu'elle demande (le nom de l'application `Tendrive`, votre e-mail) et confirmez. Elle crée le
   projet, configure l'application et crée le client OAuth en une seule fois.
3. Copiez tout de suite le **Client ID** et le **Client secret** qu'elle affiche : Google n'affiche le secret
   **qu'une seule fois**, puis n'en garde que les quatre derniers caractères.
4. Vérifiez le type du client : ouvrez [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients)
   et lisez la colonne **Type**.
   - **Desktop app** : rien de plus à faire. C'est le type à préférer : Google accepte la redirection de Tendrive
     sans qu'on l'enregistre.
   - **Web application** : ouvrez le client, sous **Authorized redirect URIs** touchez **Add URI**, saisissez
     exactement `http://127.0.0.1:53682/` (`http`, `127.0.0.1`, pas `localhost`, avec la barre oblique finale) et
     **Save**. Sans elle, Google refuse la connexion. La modification peut mettre quelques minutes à s'appliquer.

   Si vous créez vous-même un client avec **Create client** : choisissez **Desktop app** comme Application type.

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

## 4. Plusieurs comptes Google {#more-google-accounts}

Chaque compte Google a besoin de sa propre application Personal, et Tendrive peut donner à chaque compte sa propre
clé.

1. Dans le navigateur, connectez-vous à Google avec **l'autre** compte (ou utilisez une fenêtre privée), et refaites
   avec lui les étapes 1 et 2 : vous obtenez une deuxième application, dans un deuxième projet, avec son propre
   identifiant client et son propre secret.
2. Dans Tendrive, **Ajouter un service → Google Drive**. Laissez la clé des Réglages telle quelle : elle appartient
   à votre premier compte.
3. Activez **Utiliser une autre clé pour ce compte**, remplissez **Identifiant client pour ce compte seulement** et
   **Secret client pour ce compte seulement** avec les valeurs de la deuxième application, puis touchez **Ajouter**.
4. Connectez-vous avec le deuxième compte.

Les **Détails** du compte indiquent alors **Clé propre à ce compte**. Pour revenir à la clé des Réglages, ouvrez le
compte, choisissez **Modifier**, videz l'identifiant client de ce compte, **Enregistrer**, puis **Se reconnecter**.

## Dépannage

| Vous voyez | Que faire |
| --- | --- |
| `client_user_mismatch` | Vous vous êtes connecté avec un autre compte Google que celui qui a créé l'application. Choisissez ce compte à la connexion, ou donnez à ce compte la clé de sa propre application (étape 4). |
| *Access blocked: … request is invalid*, `Error 400: redirect_uri_mismatch` | Le client est de type Web application, sans l'URL de redirection de Tendrive. Ajoutez `http://127.0.0.1:53682/` à ses Authorized redirect URIs (étape 1.4), ou créez un client Desktop app et collez ses clés dans Tendrive. |
| `invalid_client` | L'identifiant client ou le secret a été mal collé, ou le secret a été supprimé. Créez un nouveau secret (astuce plus haut). |
| `Google Drive API has not been used in project … or it is disabled` | L'API n'est pas activée dans le projet de l'application. Faites l'étape 2 en ayant ce projet sélectionné. |
| Le mode Personal n'est pas proposé, ou la page demande une organisation | Le compte appartient à une organisation Google Workspace dont l'administrateur restreint les applications. Demandez-lui, ou utilisez un compte Google personnel. |
