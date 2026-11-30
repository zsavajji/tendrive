# Box

Registri l'app nella Box Developer Console con il tuo account Box. È gratis.

| | |
| --- | --- |
| **Dove** | [app.box.com/developers/console](https://app.box.com/developers/console) |
| **Tempo** | circa 5 minuti |
| **URL di reindirizzamento** | `http://127.0.0.1:53682/` |
| **Ottieni** | un Client ID e un Client Secret, di 32 caratteri ciascuno |

## 1. Crea l'app

1. Apri la [Developer Console](https://app.box.com/developers/console) e accedi con il tuo account Box. Alla prima
   visita potrebbe chiederti di accettare i termini per sviluppatori.
2. Tocca **Create New App** (oppure **New App**, oppure **My Apps → Create New App**, secondo la versione della
   console).
3. Il tipo di app: **Custom App** (nelle console più recenti si chiama **User**).
4. **App name:** `Tendrive`. Se chiede un **Purpose**, scegli **Automation**. **Next**.
5. **Authentication method:** **User Authentication (OAuth 2.0)**. Non *Server Authentication* (JWT o Client
   Credentials): non danno un accesso duraturo, e la scelta non si può cambiare dopo.
6. Tocca **Create App**. L'app si apre sulla scheda **Configuration**.

## 2. Configurala

Nella scheda **Configuration**:

1. **OAuth 2.0 Credentials:** il **Client ID** è già mostrato; per il **Client Secret** tocca **Fetch Client Secret**
   (oppure il pulsante di copia accanto). Conservali entrambi.
2. **OAuth 2.0 Redirect URI:** `http://127.0.0.1:53682/`. Per questo indirizzo è permesso `http` semplice; tieni la
   barra finale e tieni solo questo URI.
3. **Application Scopes:** spunta **Read all files and folders stored in Box** e
   **Write all files and folders stored in Box**.
4. Tocca **Save Changes** in alto a destra.

## 3. In Tendrive

1. Scorri verso il basso, **Impostazioni → Chiavi OAuth → Box**. Incolla il Client ID e il Client Secret,
   **Salva**.
2. **Aggiungi servizio → Box**. File Manager rifiuta una sorgente il cui nome inizia con "Box", quindi Tendrive
   propone `MyBox`. Tocca **Aggiungi**.
3. Accedi a Box. Ti chiede di **Grant access to Box**: toccalo.
4. La pagina dice **Signed in**. Torna a Tendrive.

## Risoluzione dei problemi

| Cosa vedi | Cosa fare |
| --- | --- |
| `redirect_uri_mismatch` o `insecure_redirect_uri` | Il redirect URI deve essere esattamente `http://127.0.0.1:53682/`: non `https`, non `localhost`. Correggilo e **Save Changes**. |
| `redirect_uri_missing` | È configurato più di un redirect URI. Tieni solo `http://127.0.0.1:53682/`. |
| `invalid_client` | Client ID o secret incollato male. Copiali di nuovo da **Configuration**. |
| *This app is not authorized by your enterprise* | Un account Box aziendale il cui amministratore limita le app. Chiedigli di abilitarla nella Admin Console. |
| I caricamenti falliscono con un errore di permesso | **Write all files and folders** non era spuntato o non è stato salvato. Spuntalo, **Save Changes**, poi **Accedi di nuovo**. |
