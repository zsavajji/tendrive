# OneDrive

Registri l'app in Microsoft Azure (Microsoft Entra ID) con un account Microsoft. Registrare un'app è gratis, ma
Microsoft chiede prima un account Azure.

| | |
| --- | --- |
| **Dove** | [portal.azure.com](https://portal.azure.com/), **App registrations** |
| **Tempo** | circa 15 minuti, di più la prima volta se ti serve un account Azure |
| **URL di reindirizzamento** | `http://localhost:53682/`, piattaforma **Web** |
| **Ottieni** | un Application (client) ID come `1a2b3c4d-…` (36 caratteri) e un Value segreto di circa 40 caratteri |

## 1. Un account Azure

Apri [portal.azure.com](https://portal.azure.com/) e accedi con il tuo account Microsoft (la cosa più semplice è
quello del tuo OneDrive). Se il portale si apre, passa al punto 2.

Se ti chiede di iscriverti, crea un [account Azure gratuito](https://azure.microsoft.com/free/) con lo stesso
account Microsoft. Microsoft verifica chi sei con un numero di telefono, un indirizzo e una carta di credito; le
registrazioni di app sono gratuite e per quelle non viene addebitato nulla.

## 2. Registra l'app

1. Nella barra di ricerca del portale scrivi `App registrations` e aprila (oppure apri direttamente
   [App registrations](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade)).
2. Tocca **New registration**.
3. **Name:** `Tendrive`.
4. **Supported account types:** *Accounts in any organizational directory (Any Microsoft Entra ID tenant -
   Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)*. È la scelta che permette l'accesso a un
   OneDrive personale; le parole possono differire un poco, ma è la scelta che nomina i *personal Microsoft
   accounts* (account Microsoft personali).
5. **Redirect URI:** nella prima casella scegli **Web**; nella seconda scrivi `http://localhost:53682/`. Scrivilo
   a mano invece di incollarlo, così non arriva con uno spazio.
6. Tocca **Register**.

Si apre la **Overview** dell'app. Copia l'**Application (client) ID**: è il Client ID. (Non il *Directory
(tenant) ID* né l'*Object ID* sotto di esso.)

## 3. Crea un client secret

1. Nel menu a sinistra dell'app apri **Certificates & secrets** (certificati e segreti), la scheda
   **Client secrets**, e tocca **New client secret**.
2. **Description:** `Tendrive`. **Expires:** la più lunga offerta (24 mesi). Tocca **Add**.
3. La nuova riga ha un **Value** e un **Secret ID**. Copia subito il **Value**: è il Client secret, e il portale lo
   nasconde appena lasci la pagina.

::: warning Il Value, non il Secret ID
Si assomigliano. Il Secret ID è quello sbagliato: l'accesso poi fallisce con `AADSTS7000215`.
:::

## 4. Dagli accesso ai tuoi file

1. Nel menu a sinistra apri **API permissions** e tocca **Add a permission**.
2. Scegli **Microsoft Graph**, poi **Delegated permissions**.
3. Usa la casella di ricerca per trovare e spuntare ognuno di questi:
   `Files.Read`, `Files.ReadWrite`, `Files.Read.All`, `Files.ReadWrite.All`, `Sites.Read.All`, `offline_access`,
   `User.Read` (già presente in una nuova app).
4. Tocca **Add permissions**. L'elenco li mostra tutti con il tipo *Delegated*.

## 5. In Tendrive

1. Scorri verso il basso, **Impostazioni → Chiavi OAuth → OneDrive**. Incolla il Client ID e il Value del secret,
   **Salva**.
2. **Aggiungi servizio → OneDrive**. File Manager rifiuta una sorgente il cui nome inizia con "OneDrive", quindi
   Tendrive propone `MyOneDrive`. Tocca **Aggiungi**.
3. Accedi con il tuo account Microsoft. Microsoft elenca cosa chiede *Tendrive*, con la tua app segnata come
   *unverified* (non verificata): è la tua app. Tocca **Accept**.
4. La pagina dice **Signed in**. Torna a Tendrive.

## Come farlo durare

Il secret scade dopo il periodo che hai scelto (al massimo 24 mesi). Quando scade, gli accessi falliscono con
`AADSTS7000222`. Crea un nuovo secret (passaggio 3), salvalo in Tendrive e scegli **Accedi di nuovo** su ogni
account OneDrive.

## Risoluzione dei problemi

| Cosa vedi | Cosa fare |
| --- | --- |
| `AADSTS7000215` (invalid client secret) | Hai copiato il Secret ID, o solo una parte del Value. Crea un nuovo secret e copia il suo **Value**. |
| `AADSTS50011` (redirect URI mismatch) | In **Authentication**, la piattaforma **Web** deve avere esattamente `http://localhost:53682/`. |
| `AADSTS700025` (public client) | L'URL di reindirizzamento è stato aggiunto in *Mobile and desktop applications*. Toglilo da lì e aggiungilo in **Web**, oppure cancella il secret in Tendrive e salva solo il Client ID. |
| `userAudience` o *not enabled for consumers*, oppure `AADSTS50020` | I tipi di account supportati escludono gli account personali. Crea una nuova registrazione con la scelta del punto 2.4. |
| *Need admin approval* | Un account di lavoro o scuola la cui organizzazione blocca le app non verificate. Chiedi all'amministratore di approvare l'app, oppure registrala nella directory di quell'organizzazione. |
| `AADSTS7000222` (secret scaduto) | Vedi *Come farlo durare* qui sopra. |
