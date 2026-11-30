# Google Drive

Registri l'app nella console Google Cloud con il tuo account Google, nella modalità **Personal** di Google: un'app
solo per il tuo account. È gratis, Google non la controlla e l'accesso non scade.

| | |
| --- | --- |
| **Dove** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (console Google Cloud) |
| **Tempo** | circa 5 minuti |
| **URL di reindirizzamento** | niente da registrare |
| **Ottieni** | un Client ID che finisce con `.apps.googleusercontent.com` e un Client secret che inizia con `GOCSPX-` |

::: info Un solo account Google
Un'app Personal lascia entrare solo l'account Google che l'ha creata; qualunque altro viene rifiutato con
`client_user_mismatch`. Creala accedendo con l'account di cui vuoi il Drive in Tendrive.
:::

## 1. Crea l'app

1. Apri [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal),
   la pagina di configurazione guidata di Google per la modalità Personal, e accedi con l'account Google di cui vuoi
   il Drive in Tendrive. Accetta i termini se è la prima visita.
2. Compila quello che chiede (il nome dell'app `Tendrive`, la tua e-mail) e conferma. Crea il progetto, configura
   l'app e crea il client OAuth in un solo passaggio.
3. Copia subito il **Client ID** e il **Client secret** che mostra: Google mostra il secret **solo questa volta** e
   poi conserva soltanto le sue ultime quattro cifre.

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

## Risoluzione dei problemi

| Cosa vedi | Cosa fare |
| --- | --- |
| `client_user_mismatch` | Hai acceduto con un account Google diverso da quello che ha creato l'app. Scegli quell'account all'accesso. |
| `invalid_client` | Il Client ID o il secret è stato incollato male, oppure il secret è stato eliminato. Crea un nuovo secret (suggerimento sopra). |
| `Google Drive API has not been used in project … or it is disabled` | L'API non è attiva nel progetto dell'app. Esegui il passaggio 2 con quel progetto selezionato. |
| La modalità Personal non viene proposta, oppure la pagina chiede un'organizzazione | L'account appartiene a un'organizzazione Google Workspace il cui amministratore limita le app. Chiedi a lui, oppure usa un account Google personale. |
