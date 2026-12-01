# Tendrive

Tendrive porta il tuo cloud nel **File Manager** di BlackBerry 10, accanto alla memoria del telefono: Google Drive,
OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP, SMB e S3. Ogni account è una cartella che apri come
qualsiasi altra. Una cartella viene letta quando la apri e un file viene scaricato quando lo tocchi; ciò che copi,
rinomini o elimini torna al servizio. Niente viene copiato sul telefono, e ogni app che apre file tramite il File
Manager può usare il tuo cloud.

::: warning Un telefono con root
Tendrive richiede un telefono BlackBerry 10.3.3 con **root**: aggiungere una sorgente al File Manager scrive
impostazioni di sistema che solo root può scrivere. È un progetto indipendente, non affiliato a Google, Microsoft,
Dropbox, Box, Yandex, MEGA o BlackBerry. Usalo a tuo rischio.
:::

## Cosa fa

**Account**
- Google Drive (My Drive e Shared with me), OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP
  (password o chiave privata), SMB (condivisioni Windows) e storage compatibile con S3.
- Accedi con il browser che scegli sul telefono; la pagina di Tendrive ti dice quando tornare indietro.
- Rinomina un account, cambia i suoi dati di accesso, riordina l'elenco, attivalo e disattivalo.
- Dettagli dell'account: la connessione, lo spazio usato e libero, la chiave del server SFTP, la cache di File
  Manager.

**In File Manager**
- Ogni account è una sorgente, su richiesta: niente sincronizzazione, nessuna copia sul telefono.
- Libera la cache di File Manager, per un account o per tutti.
- Condividi file in un account da qualsiasi app; il caricamento prosegue anche dopo la chiusura di Tendrive.
- Un limite ai trasferimenti in parallelo (2 di default) tiene sotto controllo la memoria.

**Sicurezza**
- Il file che contiene i tuoi account è sempre cifrato.
- Una passphrase facoltativa, mai salvata: con essa, dalla memoria del telefono non si può leggere nulla.
- Le tue chiavi di accesso per ogni servizio, conservate in quel file cifrato. Vedi
  [Configurazione dei servizi](./keys/).
- Le chiavi dei server SFTP vengono fissate alla prima connessione.

**Su BlackBerry 10**
- Il motore parte all'avvio e le tue sorgenti tornano da sole dopo un riavvio.
- Le impostazioni sono nel menu che si apre scorrendo verso il basso.
- Inglese, tedesco, francese, hindi, indonesiano, italiano, polacco, russo, ucraino e vietnamita.

## Come funziona

Tendrive è fatto di due programmi in un solo pacchetto:

- **Il motore** (`tendrived`) gira in background, anche quando l'app è chiusa. Parla con i tuoi servizi tramite
  [rclone](https://rclone.org) e serve da sé ogni account al telefono, a un indirizzo che solo il telefono può
  raggiungere.
- **L'app** è il posto dove aggiungi e gestisci gli account. Registra ogni account presso il servizio di File
  Manager per le cartelle di rete, ed è così che File Manager lo mostra.

### Basato su

- **[rclone](https://rclone.org)** ([codice sorgente](https://github.com/rclone/rclone), licenza MIT) è la base del
  motore: tutti i servizi supportati da Tendrive, gli accessi e le cartelle di rete che serve vengono da rclone, con
  qualche modifica per BlackBerry 10 e per File Manager.
- **[bb-fme](https://github.com/JBraddockm/bb-fme)** ha documentato per primo come si aggiunge una cartella come
  sorgente nel File Manager di BlackBerry 10. Tendrive registra i suoi account allo stesso modo.

## Cosa ti serve

- Un telefono BlackBerry 10.3.3 con root.
- La patch di memoria per i servizi in background (l'add-on *headless-mem*), che alza il loro limite da 30 MB a
  128 MB. Tendrive offre di installarla dalla pagina **Info**.
- Un browser moderno sul telefono per gli accessi: Google rifiuta quello integrato.
- Per Google Drive, OneDrive, Dropbox, Box e Yandex Disk, la tua chiave di accesso per ogni servizio:
  [Configurazione dei servizi](./keys/) mostra come ottenerla, passo per passo.

## Per iniziare

1. Installa Tendrive e aprilo. Se la pagina **Info** offre la patch di memoria, installala.
2. Per un servizio che usa OAuth per l'accesso (Google Drive, OneDrive, Dropbox, Box, Yandex Disk), crea prima la
   tua chiave: segui la sua pagina in [Configurazione dei servizi](./keys/).
3. Scegli **Aggiungi servizio**, scegli il servizio e accedi.
4. Apri File Manager: l'account è lì, accanto alla memoria del telefono.

File Manager ha regole sue che Tendrive gestisce per te. Il nome di una sorgente non deve iniziare con OneDrive,
Dropbox o Box, quindi Tendrive propone nomi come `MyOneDrive`. File Manager ordina le sorgenti da sé. E legge
l'elenco delle sorgenti solo quando si avvia il suo servizio di rete, quindi Tendrive offre di riavviare quel servizio
dopo che aggiungi o rinomini un account.
