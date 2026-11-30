# OneDrive

Vous enregistrez l'application dans Microsoft Azure (Microsoft Entra ID) avec un compte Microsoft. L'enregistrement
d'une application est gratuit, mais Microsoft demande d'abord un compte Azure.

| | |
| --- | --- |
| **Où** | [portal.azure.com](https://portal.azure.com/), **App registrations** |
| **Durée** | environ 15 minutes, davantage la première fois si vous avez besoin d'un compte Azure |
| **URL de redirection** | `http://localhost:53682/`, plateforme **Web** |
| **Vous obtenez** | un Application (client) ID du genre `1a2b3c4d-…` (36 caractères), et une Value secrète d'environ 40 caractères |

## 1. Un compte Azure

Ouvrez [portal.azure.com](https://portal.azure.com/) et connectez-vous avec votre compte Microsoft (le plus simple
est celui de votre OneDrive). Si le portail s'ouvre, passez à l'étape 2.

S'il vous propose de vous inscrire, créez un [compte Azure gratuit](https://azure.microsoft.com/free/) avec le même
compte Microsoft. Microsoft vérifie votre identité avec un numéro de téléphone, une adresse et une carte bancaire ;
l'enregistrement d'applications est gratuit et rien n'est facturé pour cela.

## 2. Enregistrer l'application

1. Dans la barre de recherche du portail, tapez `App registrations` et ouvrez-la (ou ouvrez directement
   [App registrations](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade)).
2. Touchez **New registration**.
3. **Name :** `Tendrive`.
4. **Supported account types :** *Accounts in any organizational directory (Any Microsoft Entra ID tenant -
   Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)*. C'est celui qui permet à un OneDrive personnel
   de se connecter ; le libellé peut un peu varier, mais c'est le choix qui mentionne les *personal Microsoft
   accounts* (comptes Microsoft personnels).
5. **Redirect URI :** dans la première case choisissez **Web** ; dans la seconde tapez `http://localhost:53682/`.
   Tapez-le plutôt que de le coller, pour qu'aucun espace ne s'y glisse.
6. Touchez **Register**.

L'**Overview** de l'application s'ouvre. Copiez l'**Application (client) ID** : c'est l'identifiant client. (Pas le
*Directory (tenant) ID* ni l'*Object ID* en dessous.)

## 3. Créer un secret client

1. Dans le menu de gauche de l'application, ouvrez **Certificates & secrets** (certificats et secrets), l'onglet
   **Client secrets**, et touchez **New client secret**.
2. **Description :** `Tendrive`. **Expires :** la plus longue proposée (24 mois). Touchez **Add**.
3. La nouvelle ligne a une **Value** et un **Secret ID**. Copiez tout de suite la **Value** : c'est le secret client,
   et le portail la masque dès que vous quittez la page.

::: warning La Value, pas le Secret ID
Les deux se ressemblent. Le Secret ID est le mauvais : la connexion échoue alors avec `AADSTS7000215`.
:::

## 4. Lui donner accès à vos fichiers

1. Dans le menu de gauche, ouvrez **API permissions** et touchez **Add a permission**.
2. Choisissez **Microsoft Graph**, puis **Delegated permissions**.
3. Avec la zone de recherche, trouvez et cochez chacune de celles-ci :
   `Files.Read`, `Files.ReadWrite`, `Files.Read.All`, `Files.ReadWrite.All`, `Sites.Read.All`, `offline_access`,
   `User.Read` (déjà là dans une nouvelle application).
4. Touchez **Add permissions**. La liste les montre toutes avec le type *Delegated*.

## 5. Dans Tendrive

1. Balayez vers le bas, **Réglages → Clés OAuth → OneDrive**. Collez l'identifiant client et la Value du secret,
   **Enregistrer**.
2. **Ajouter un service → OneDrive**. Le Gestionnaire de fichiers refuse une source dont le nom commence par
   « OneDrive », donc Tendrive propose `MyOneDrive`. Touchez **Ajouter**.
3. Connectez-vous avec votre compte Microsoft. Microsoft liste ce que *Tendrive* demande, avec votre application
   marquée *unverified* (non vérifiée) : c'est votre propre application. Touchez **Accept**.
4. La page indique **Signed in**. Revenez dans Tendrive.

## Le garder en état de marche

Le secret expire au bout de la durée choisie (24 mois au plus). Quand il expire, les connexions échouent avec
`AADSTS7000222`. Créez un nouveau secret (étape 3), enregistrez-le dans Tendrive, et choisissez
**Se reconnecter** sur chaque compte OneDrive.

## Dépannage

| Vous voyez | Que faire |
| --- | --- |
| `AADSTS7000215` (invalid client secret) | Vous avez copié le Secret ID, ou une partie de la Value. Créez un nouveau secret et copiez sa **Value**. |
| `AADSTS50011` (redirect URI mismatch) | Sous **Authentication**, la plateforme **Web** doit avoir exactement `http://localhost:53682/`. |
| `AADSTS700025` (public client) | L'URL de redirection a été ajoutée sous *Mobile and desktop applications*. Retirez-la de là et ajoutez-la sous **Web**, ou effacez le secret dans Tendrive et n'enregistrez que l'identifiant client. |
| `userAudience` ou *not enabled for consumers*, ou `AADSTS50020` | Les types de comptes pris en charge excluent les comptes personnels. Faites un nouvel enregistrement avec le choix de l'étape 2.4. |
| *Need admin approval* | Un compte professionnel ou scolaire dont l'organisation bloque les applications non vérifiées. Demandez à son administrateur d'approuver l'application, ou enregistrez-la dans l'annuaire de cette organisation. |
| `AADSTS7000222` (secret expiré) | Voir *Le garder en état de marche* ci-dessus. |
