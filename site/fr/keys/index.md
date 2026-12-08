# Vos propres clés

Google Drive, OneDrive, Dropbox, Box et Yandex Disk utilisent OAuth pour la connexion : vous autorisez l'accès dans
un navigateur, et le service remet un jeton à l'application qui l'a demandé. Chaque service veut savoir quelle
application frappe à sa porte : l'application a donc besoin d'un enregistrement, composé d'un **Identifiant client**
(*Client ID*) et, pour la plupart des services, d'un **Secret client** (*Client secret*).

L'identifiant client est toujours nécessaire. Le secret ne l'est pas pour Dropbox et Yandex Disk : Tendrive s'y
connecte avec PKCE, un code à usage unique créé à chaque connexion, qui se passe du secret. Laissez **Secret client**
vide pour ces deux-là. Google Drive, OneDrive et Box le demandent toujours.

Tendrive n'embarque pas d'enregistrement partagé : une clé intégrée à l'application pourrait en être extraite et
utilisée à mauvais escient, et le service la bloquerait alors pour tout le monde. Vous créez donc la vôtre, une fois
par service. Elle est gratuite, elle est à vous seul, et l'usage des autres ne peut ni la ralentir ni la faire
bloquer.

MEGA, WebDAV, FTP, SFTP, SMB et S3 n'ont pas besoin de clé : ils se connectent avec leur propre nom d'utilisateur et mot
de passe, ou un fichier de clé.

## Avant de commencer

- **Durée :** de 5 à 15 minutes par service, une seule fois.
- **Le compte** que vous utiliserez avec Tendrive (votre compte Google, Microsoft, Dropbox, Box ou Yandex).
- **Un navigateur.** Un ordinateur est plus confortable, mais le navigateur du téléphone convient aussi.
- **Un endroit où garder les valeurs** jusqu'à ce qu'elles soient dans Tendrive : certaines consoles n'affichent
  le secret qu'une seule fois.

## Les étapes, pour chaque service

1. **Enregistrez l'application** auprès du service, en suivant sa page :
   [Google Drive](./drive) · [OneDrive](./onedrive) · [Dropbox](./dropbox) · [Box](./box) · [Yandex Disk](./yandex).
2. **Enregistrez l'URL de redirection** indiquée par la page. Tendrive affiche la même URL sur la page du service,
   sous **Réglages → Clés OAuth**. Elle doit correspondre exactement : `http`, pas `https` ; `localhost` ou
   `127.0.0.1` comme indiqué ; le port `53682` ; la barre oblique finale.
3. **Mettez les clés dans Tendrive.** Balayez vers le bas depuis le haut de l'écran, ouvrez
   **Réglages → Clés OAuth** et touchez le service. Collez l'identifiant client, et le secret client si le service en
   demande un, puis touchez **Enregistrer**. La ligne du haut indique maintenant **Votre clé**.
4. **Ajoutez le compte.** Sur l'écran principal, choisissez **Ajouter un service**, puis le service. Le formulaire
   indique **Utilise votre propre clé**. Touchez **Ajouter**. Un navigateur s'ouvre sur la page de connexion du
   service : connectez-vous et autorisez l'accès. Quand la page indique **Signed in**, revenez dans Tendrive. Le
   compte apparaît dans la liste et dans le Gestionnaire de fichiers.

Si vous ajoutez un service qui n'a pas encore de clé, le formulaire demande lui-même l'identifiant client et le secret
client : remplissez-les (le secret seulement si le service en demande un) et touchez **Ajouter**. Tendrive les garde
comme clé du service, comme si vous les aviez enregistrés dans **Réglages → Clés OAuth**.

## Mettre les clés sur le téléphone

Un identifiant client fait de 15 à 80 caractères : personne n'a envie de le taper. Choisissez :

- **Tout faire sur le téléphone.** Ouvrez la console dans le navigateur du téléphone, appuyez longuement sur la
  valeur, choisissez **Copier**, passez dans Tendrive, appuyez longuement dans le champ et choisissez **Coller**.
- **Depuis un ordinateur.** Envoyez-vous les valeurs (un e-mail, une note synchronisée, un message) et copiez-les
  depuis là sur le téléphone. Supprimez ensuite ce message : le secret est un mot de passe.

## Changer ou retirer une clé

La clé de **Réglages → Clés OAuth** est celle que chaque nouveau compte de ce service utilise. Enregistrez-y une
nouvelle clé, puis ouvrez chaque compte qui l'utilise et choisissez **Se reconnecter** : le compte passe à la
nouvelle clé. **Effacer** retire la clé ; les comptes continuent de fonctionner, mais le prochain
**Se reconnecter** demandera une clé.

## Une clé pour un seul compte

Un compte peut aussi avoir sa propre clé, par exemple un deuxième compte Google (chaque compte Google a besoin de
sa propre application). Quand vous ajoutez le compte, activez **Utiliser une autre clé pour ce compte** et remplissez
**Identifiant client pour ce compte seulement** et **Secret client pour ce compte seulement** ; sur un compte existant, utilisez **Modifier**, puis **Se reconnecter**.
Ses **Détails** indiquent **Clé propre à ce compte**. Videz cet identifiant client pour revenir à la clé des
Réglages.

## Quand la connexion échoue

Tendrive affiche **Échec de la connexion** avec une indication et le message du service. Chaque service a sa propre
liste sur sa page ; les causes les plus courantes sont :

| Le message mentionne | Ce que cela veut dire |
| --- | --- |
| `redirect_uri_mismatch`, `AADSTS50011`, `invalid redirect_uri` | L'URL de redirection enregistrée chez le service diffère de celle que Tendrive affiche. Vérifiez `http`, l'hôte, le port et la barre oblique finale. |
| `invalid_client`, `unauthorized_client` | L'identifiant client ou le secret est faux, ou appartient à un autre service. Collez-les de nouveau tous les deux. |
| `access_denied` | L'accès a été refusé dans le navigateur. Reconnectez-vous et autorisez-le. |
| `code has expired` | La connexion a pris trop de temps. Recommencez et terminez en quelques minutes. |
