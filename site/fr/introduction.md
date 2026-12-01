# Tendrive

Tendrive place votre stockage cloud dans le **Gestionnaire de fichiers** de BlackBerry 10, à côté du stockage du
téléphone : Google Drive, OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP, SMB et S3. Chaque compte est un
dossier que vous ouvrez comme les autres. Un dossier est listé quand vous l'ouvrez et un fichier est récupéré quand
vous le touchez ; ce que vous copiez, renommez ou supprimez repart vers le service. Rien n'est répliqué sur le
téléphone, et toute application qui ouvre des fichiers par le Gestionnaire de fichiers peut utiliser votre cloud.

::: warning Un téléphone rooté
Tendrive a besoin d'un téléphone BlackBerry 10.3.3 **rooté** : ajouter une source au Gestionnaire de fichiers écrit
des réglages système que seul root peut écrire. C'est un projet indépendant, sans lien avec Google, Microsoft,
Dropbox, Box, Yandex, MEGA ou BlackBerry. Utilisez-le à vos risques.
:::

## Ce qu'il fait

**Comptes**
- Google Drive (My Drive et Shared with me), OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP
  (mot de passe ou clé privée), SMB (partages Windows) et stockage compatible S3.
- Connexion par le navigateur que vous choisissez sur le téléphone ; la page de Tendrive vous dit quand revenir.
- Renommer un compte, changer ses identifiants, réordonner la liste, l'activer et le désactiver.
- Détails du compte : la connexion, l'espace utilisé et libre, la clé du serveur SFTP, le cache du Gestionnaire de
  fichiers.

**Dans le Gestionnaire de fichiers**
- Chaque compte est une source, à la demande : pas de synchronisation, pas de copie sur le téléphone.
- Libérer le cache du Gestionnaire de fichiers, pour un compte ou pour tous.
- Partager des fichiers vers un compte depuis n'importe quelle application ; l'envoi continue après la fermeture de
  Tendrive.
- Une limite de transferts parallèles (2 par défaut) garde la mémoire sous contrôle.

**Sécurité**
- Le fichier qui contient vos comptes est toujours chiffré.
- Une phrase secrète facultative, jamais enregistrée : avec elle, rien ne peut être lu depuis le stockage du
  téléphone.
- Vos propres clés de connexion pour chaque service, conservées dans ce fichier chiffré. Voir
  [Configuration des services](./keys/).
- Les clés des serveurs SFTP sont épinglées à la première connexion.

**Sur BlackBerry 10**
- Le moteur démarre au lancement du téléphone, et vos sources reviennent d'elles-mêmes après un redémarrage.
- Les réglages sont dans le menu qui s'ouvre en balayant vers le bas.
- Anglais, allemand, français, hindi, indonésien, italien, polonais, russe, ukrainien et vietnamien.

## Comment ça marche

Tendrive est fait de deux programmes dans un seul paquet :

- **Le moteur** (`tendrived`) tourne en arrière-plan, y compris quand l'application est fermée. Il parle à vos
  services avec [rclone](https://rclone.org) et sert lui-même chaque compte au téléphone, à une adresse que seul le
  téléphone peut atteindre.
- **L'application** sert à ajouter et gérer les comptes. Elle enregistre chaque compte auprès du service propre au
  Gestionnaire de fichiers pour les dossiers réseau, ce qui permet au Gestionnaire de fichiers de l'afficher.

### Construit sur

- **[rclone](https://rclone.org)** ([code source](https://github.com/rclone/rclone), licence MIT) est la base du
  moteur : tous les services que Tendrive prend en charge, les connexions et les dossiers réseau qu'il sert
  viennent de rclone, avec quelques changements pour BlackBerry 10 et pour le Gestionnaire de fichiers.
- **[bb-fme](https://github.com/JBraddockm/bb-fme)** a documenté le premier comment ajouter un dossier comme source
  au Gestionnaire de fichiers de BlackBerry 10. Tendrive enregistre ses comptes de la même façon.

## Ce qu'il vous faut

- Un téléphone BlackBerry 10.3.3, rooté.
- Le correctif mémoire pour les services en arrière-plan (l'add-on *headless-mem*), qui fait passer leur limite de
  30 Mo à 128 Mo. Tendrive propose de l'installer depuis sa page **À propos**.
- Un navigateur moderne sur le téléphone pour les connexions : Google refuse celui qui est intégré.
- Pour Google Drive, OneDrive, Dropbox, Box et Yandex Disk, votre propre clé de connexion pour chaque service :
  [Configuration des services](./keys/) explique comment l'obtenir, pas à pas.

## Pour commencer

1. Installez Tendrive et ouvrez-le. Si la page **À propos** propose le correctif mémoire, installez-le.
2. Pour un service qui se connecte avec OAuth (Google Drive, OneDrive, Dropbox, Box, Yandex Disk), créez d'abord
   votre clé : suivez sa page dans [Configuration des services](./keys/).
3. Choisissez **Ajouter un service**, choisissez le service et connectez-vous.
4. Ouvrez le Gestionnaire de fichiers : le compte y est, à côté du stockage du téléphone.

Le Gestionnaire de fichiers a ses propres règles, que Tendrive gère pour vous. Le nom d'une source ne doit pas
commencer par OneDrive, Dropbox ou Box, c'est pourquoi Tendrive propose des noms comme `MyOneDrive`. Le Gestionnaire
de fichiers trie lui-même les sources. Et il ne lit la liste des sources qu'au démarrage de son service réseau :
Tendrive propose donc de redémarrer ce service après l'ajout ou le renommage d'un compte.
