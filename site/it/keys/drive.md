# Google Drive

Registri l'app nella console Google Cloud con il tuo account Google, nella modalità **Personal** di Google: un'app
solo per il tuo account. È gratis, Google non la controlla e l'accesso non scade.

| | |
| --- | --- |
| **Dove** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (console Google Cloud) |
| **Tempo** | circa 5 minuti |
| **URL di reindirizzamento** | nessuno per un client **Desktop app** (preferito); `http://127.0.0.1:53682/` per un client **Web application** |
| **Ottieni** | un Client ID che finisce con `.apps.googleusercontent.com` e un Client secret che inizia con `GOCSPX-` |

::: info Un'app per ogni account Google
Un'app Personal lascia entrare solo l'account Google che l'ha creata; qualunque altro viene rifiutato con
`client_user_mismatch`. Creala accedendo con l'account di cui vuoi il Drive in Tendrive.
Per altri account Google, vedi [Più account Google](#more-google-accounts).
:::

## 1. Crea l'app

1. Apri [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal),
   la pagina di configurazione guidata di Google per la modalità Personal, e accedi con l'account Google di cui vuoi
   il Drive in Tendrive. Accetta i termini se è la prima visita.
2. Compila quello che chiede (il nome dell'app `Tendrive`, la tua e-mail) e conferma. Crea il progetto, configura
   l'app e crea il client OAuth in un solo passaggio.
3. Copia subito il **Client ID** e il **Client secret** che mostra: Google mostra il secret **solo questa volta** e
   poi conserva soltanto le sue ultime quattro cifre.
4. Controlla il tipo del client: apri [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients)
   e leggi la colonna **Type**.
   - **Desktop app**: non c'è altro da fare. È il tipo da preferire: Google accetta il reindirizzamento di Tendrive
     senza che lo registri.
   - **Web application**: apri il client, sotto **Authorized redirect URIs** tocca **Add URI**, inserisci esattamente
     `http://127.0.0.1:53682/` (`http`, `127.0.0.1`, non `localhost`, con la barra finale) e **Save**. Senza, Google
     rifiuta l'accesso. La modifica può richiedere qualche minuto per essere applicata.

   Se crei tu un client con **Create client**: scegli **Desktop app** come Application type.

## 2. Attiva la Google Drive API

1. Apri la [pagina della Google Drive API](https://console.cloud.google.com/apis/library/drive.googleapis.com).
2. Controlla che il progetto indicato in alto sia quello appena creato dalla modalità Personal (apri il selettore di
   progetto per cambiarlo).
3. Tocca **Enable**. La pagina passa ai dettagli dell'API, con un pulsante **Disable API**: significa che è attiva.

## 3. In Tendrive

1. Scorri verso il basso, **Impostazioni → Chiavi OAuth → Google Drive**. Incolla il Client ID e il Client secret,
   **Salva**.
2. **Aggiungi servizio → Google Drive → Aggiungi**. Il browser apre l'accesso di Google.
3. Scegli l'account che ha creato l'app.
4. Google elenca cosa chiede Tendrive: consenti l'accesso ai tuoi file di Google Drive e tocca **Continue**.
5. La pagina dice **Signed in**. Torna a Tendrive: l'account mostra **My Drive** e **Shared with me**.

::: tip Hai perso il secret?
Apri [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients) nel progetto dell'app, apri il
client, tocca **Add secret**, copia quello nuovo e salvalo in Tendrive. Poi disattiva ed elimina il vecchio.
:::

## 4. Più account Google {#more-google-accounts}

Ogni account Google ha bisogno della propria app Personal, e Tendrive può dare a ogni account una chiave propria.

1. Nel browser, accedi a Google con **l'altro** account (oppure usa una finestra privata) e rifai con lui i passaggi
   1 e 2: ottieni una seconda app, in un secondo progetto, con il proprio Client ID e il proprio secret.
2. In Tendrive, **Aggiungi servizio → Google Drive**. Lascia com'è la chiave nelle Impostazioni: appartiene al tuo
   primo account.
3. Attiva **Usa una chiave diversa per questo account**, compila **Client ID solo per questo account** e
   **Client secret solo per questo account** con i valori della seconda app, poi tocca **Aggiungi**.
4. Accedi con il secondo account.

I **Dettagli** dell'account dicono allora **La chiave di questo account**. Per tornare alla chiave nelle
Impostazioni, apri l'account, scegli **Modifica**, svuota il Client ID di questo account, **Salva**, poi
**Accedi di nuovo**.

## Risoluzione dei problemi

| Cosa vedi | Cosa fare |
| --- | --- |
| `client_user_mismatch` | Hai acceduto con un account Google diverso da quello che ha creato l'app. Scegli quell'account all'accesso, oppure dai a questo account la chiave di un'app tutta sua (passaggio 4). |
| *Access blocked: … request is invalid*, `Error 400: redirect_uri_mismatch` | Il client è di tipo Web application e manca l'URL di reindirizzamento di Tendrive. Aggiungi `http://127.0.0.1:53682/` ai suoi Authorized redirect URIs (passaggio 1.4), oppure crea un client Desktop app e incolla le sue chiavi in Tendrive. |
| `invalid_client` | Il Client ID o il secret è stato incollato male, oppure il secret è stato eliminato. Crea un nuovo secret (suggerimento sopra). |
| `Google Drive API has not been used in project … or it is disabled` | L'API non è attiva nel progetto dell'app. Esegui il passaggio 2 con quel progetto selezionato. |
| La modalità Personal non viene proposta, oppure la pagina chiede un'organizzazione | L'account appartiene a un'organizzazione Google Workspace il cui amministratore limita le app. Chiedi a lui, oppure usa un account Google personale. |
