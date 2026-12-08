# Dropbox

Vous enregistrez l'application dans la Dropbox App Console avec votre compte Dropbox. C'est gratuit et, pour un usage
personnel, sans aucune validation.

| | |
| --- | --- |
| **Où** | [dropbox.com/developers/apps](https://www.dropbox.com/developers/apps) |
| **Durée** | environ 5 minutes |
| **URL de redirection** | `http://localhost:53682/` |
| **Allow public clients** | Allow |
| **Vous obtenez** | une App key, de 15 caractères. (L'App secret à côté n'est pas nécessaire.) |

## 1. Créer l'application

1. Ouvrez [dropbox.com/developers/apps/create](https://www.dropbox.com/developers/apps/create) et connectez-vous
   avec votre compte Dropbox.
2. **Choose an API :** **Scoped access** (affiché *Dropbox API* sur certaines versions de la page).
3. **Choose the type of access you need :** **Full Dropbox**. (*App folder* ne montrerait à Tendrive qu'un seul
   dossier.)
4. **Name your app :** les noms sont partagés par tout Dropbox, alors faites-le vôtre : `Tendrive-votrenom`. S'il est
   pris, ajoutez quelque chose.
5. Cochez l'accord si on vous le demande et touchez **Create app**. La page de l'application s'ouvre sur l'onglet
   **Settings**.

## 2. Autorisations

Ouvrez l'onglet **Permissions** et cochez :

- `account_info.read`
- `files.metadata.write`
- `files.content.write`
- `files.content.read`
- `sharing.write`

Dropbox coche aussi `files.metadata.read` et `sharing.read` avec elles. Touchez **Submit** en bas.

::: warning Avant de vous connecter
Dropbox accorde les autorisations qui étaient cochées au moment où vous vous connectez. Si vous les changez plus
tard, choisissez **Se reconnecter** sur le compte dans Tendrive.
:::

## 3. URL de redirection, clients publics et clés

1. De retour sur l'onglet **Settings**, trouvez **OAuth 2 → Redirect URIs**. Tapez `http://localhost:53682/` et
   touchez **Add**. Elle apparaît dans la liste au-dessus du champ.
2. Dans la même section **OAuth 2**, réglez **Allow public clients** sur **Allow**. Tendrive se connecte avec PKCE,
   que ce commutateur contrôle : avec **Disallow**, Dropbox refuse la connexion.
3. Sur le même onglet, **App key** est l'identifiant client : la seule valeur dont Tendrive a besoin. L'**App secret**
   en dessous peut rester où il est : avec PKCE, la connexion s'en passe.

## 4. Dans Tendrive

1. Balayez vers le bas, **Réglages → Clés OAuth → Dropbox**. Collez l'App key dans **Identifiant client**,
   laissez **Secret client** vide et touchez **Enregistrer**.
2. **Ajouter un service → Dropbox**. Le Gestionnaire de fichiers refuse une source dont le nom commence par
   « Dropbox », donc Tendrive propose `MyDropbox`. Touchez **Ajouter**.
3. Connectez-vous à Dropbox. Il affiche le nom de votre application et ce qu'elle demande : touchez **Allow**.
4. La page indique **Signed in**. Revenez dans Tendrive.

## Bon à savoir

Une nouvelle application a le statut *development*, qui autorise le propriétaire et jusqu'à 500 utilisateurs : vous
êtes le seul. Rien n'expire ; vous n'avez pas besoin de demander le passage en production.

## Dépannage

| Vous voyez | Que faire |
| --- | --- |
| `Invalid redirect_uri` | La liste Redirect URIs doit contenir exactement `http://localhost:53682/`, avec `http`, `localhost` et la barre oblique finale. |
| Dropbox refuse la connexion alors que la liste Redirect URIs est correcte | **OAuth 2 → Allow public clients** doit être sur **Allow** (étape 3). Changez-le, puis **Se reconnecter**. |
| `invalid_client` ou *Invalid client_id* | L'App key a été mal collée. Copiez-la de nouveau depuis **Settings**. Si vous avez aussi enregistré l'App secret, il peut être en cause : touchez **Effacer**, puis enregistrez l'App key seule. (Un champ de secret vide conserve un secret déjà enregistré.) |
| Le compte fonctionne mais les envois ou renommages échouent avec `missing_scope` | Une autorisation n'a pas été cochée ou envoyée. Cochez la liste de l'étape 2, **Submit**, puis **Se reconnecter**. |
| Le compte n'affiche qu'un seul dossier | L'application a été créée avec l'accès *App folder*. Créez une nouvelle application avec **Full Dropbox**. |
