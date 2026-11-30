# Box

Vous enregistrez l'application dans la Box Developer Console avec votre compte Box. C'est gratuit.

| | |
| --- | --- |
| **Où** | [app.box.com/developers/console](https://app.box.com/developers/console) |
| **Durée** | environ 5 minutes |
| **URL de redirection** | `http://127.0.0.1:53682/` |
| **Vous obtenez** | un Client ID et un Client Secret, de 32 caractères chacun |

## 1. Créer l'application

1. Ouvrez la [Developer Console](https://app.box.com/developers/console) et connectez-vous avec votre compte Box. À
   la première visite, on peut vous demander d'accepter les conditions pour développeurs.
2. Touchez **Create New App** (ou **New App**, ou **My Apps → Create New App**, selon la version de la console).
3. Le type d'application : **Custom App** (appelé **User** sur les consoles plus récentes).
4. **App name :** `Tendrive`. Si on vous demande un **Purpose**, choisissez **Automation**. **Next**.
5. **Authentication method :** **User Authentication (OAuth 2.0)**. Pas *Server Authentication* (JWT ou Client
   Credentials) : elles ne donnent pas de connexion durable, et le choix ne peut pas être changé ensuite.
6. Touchez **Create App**. L'application s'ouvre sur l'onglet **Configuration**.

## 2. La configurer

Sur l'onglet **Configuration** :

1. **OAuth 2.0 Credentials :** le **Client ID** est affiché ; pour le **Client Secret**, touchez
   **Fetch Client Secret** (ou le bouton de copie à côté). Gardez les deux.
2. **OAuth 2.0 Redirect URI :** `http://127.0.0.1:53682/`. Le simple `http` est autorisé pour cette adresse ; gardez
   la barre oblique finale, et gardez cette seule URI.
3. **Application Scopes :** cochez **Read all files and folders stored in Box** et
   **Write all files and folders stored in Box**.
4. Touchez **Save Changes** en haut à droite.

## 3. Dans Tendrive

1. Balayez vers le bas, **Réglages → Clés OAuth → Box**. Collez l'identifiant client et le secret client,
   **Enregistrer**.
2. **Ajouter un service → Box**. Le Gestionnaire de fichiers refuse une source dont le nom commence par « Box »,
   donc Tendrive propose `MyBox`. Touchez **Ajouter**.
3. Connectez-vous à Box. Il vous demande de **Grant access to Box** : touchez-le.
4. La page indique **Signed in**. Revenez dans Tendrive.

## Dépannage

| Vous voyez | Que faire |
| --- | --- |
| `redirect_uri_mismatch` ou `insecure_redirect_uri` | L'URI de redirection doit être exactement `http://127.0.0.1:53682/` : pas `https`, pas `localhost`. Corrigez-la et **Save Changes**. |
| `redirect_uri_missing` | Plus d'une URI de redirection est configurée. Gardez seulement `http://127.0.0.1:53682/`. |
| `invalid_client` | Client ID ou secret mal collé. Copiez-les de nouveau depuis **Configuration**. |
| *This app is not authorized by your enterprise* | Un compte Box d'entreprise dont l'administrateur restreint les applications. Demandez-lui de l'activer dans la Admin Console. |
| Les envois échouent avec une erreur d'autorisation | **Write all files and folders** n'était pas cochée ou pas enregistrée. Cochez-la, **Save Changes**, puis **Se reconnecter**. |
