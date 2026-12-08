# Dropbox

Registri l'app nella Dropbox App Console con il tuo account Dropbox. È gratis e per uso personale non richiede
nessuna revisione.

| | |
| --- | --- |
| **Dove** | [dropbox.com/developers/apps](https://www.dropbox.com/developers/apps) |
| **Tempo** | circa 5 minuti |
| **URL di reindirizzamento** | `http://localhost:53682/` |
| **Allow public clients** | Allow |
| **Ottieni** | una App key, di 15 caratteri. (L'App secret accanto non serve.) |

## 1. Crea l'app

1. Apri [dropbox.com/developers/apps/create](https://www.dropbox.com/developers/apps/create) e accedi con il tuo
   account Dropbox.
2. **Choose an API:** **Scoped access** (su alcune versioni della pagina appare come *Dropbox API*).
3. **Choose the type of access you need:** **Full Dropbox**. (*App folder* mostrerebbe a Tendrive una sola cartella.)
4. **Name your app:** i nomi sono condivisi da tutto Dropbox, quindi rendilo tuo: `Tendrive-tuonome`. Se è già
   preso, aggiungi qualcosa.
5. Spunta l'accordo se richiesto e tocca **Create app**. Si apre la pagina dell'app, sulla scheda **Settings**.

## 2. Permessi

Apri la scheda **Permissions** e spunta:

- `account_info.read`
- `files.metadata.write`
- `files.content.write`
- `files.content.read`
- `sharing.write`

Dropbox spunta insieme a questi anche `files.metadata.read` e `sharing.read`. Tocca **Submit** in fondo.

::: warning Prima di accedere
Dropbox concede i permessi che erano spuntati nel momento in cui accedi. Se li cambi dopo, scegli
**Accedi di nuovo** sull'account in Tendrive.
:::

## 3. URL di reindirizzamento, client pubblici e chiavi

1. Torna alla scheda **Settings**, trova **OAuth 2 → Redirect URIs**. Scrivi `http://localhost:53682/` e tocca
   **Add**. Compare nell'elenco sopra il campo.
2. Nella stessa sezione **OAuth 2**, imposta **Allow public clients** su **Allow**. Tendrive accede con PKCE, che
   questo interruttore controlla: con **Disallow**, Dropbox rifiuta l'accesso.
3. Nella stessa scheda, **App key** è il Client ID: l'unico valore che serve a Tendrive. L'**App secret** sotto può
   restare dov'è: con PKCE l'accesso ne fa a meno.

## 4. In Tendrive

1. Scorri verso il basso, **Impostazioni → Chiavi OAuth → Dropbox**. Incolla l'App key in **Client ID**, lascia
   **Client secret** vuoto e tocca **Salva**.
2. **Aggiungi servizio → Dropbox**. File Manager rifiuta una sorgente il cui nome inizia con "Dropbox", quindi
   Tendrive propone `MyDropbox`. Tocca **Aggiungi**.
3. Accedi a Dropbox. Mostra il nome della tua app e cosa chiede: tocca **Allow**.
4. La pagina dice **Signed in**. Torna a Tendrive.

## Da sapere

Una nuova app ha lo stato *development*, che permette il proprietario e fino a 500 utenti: ci sei solo tu. Niente
scade; non devi chiedere il passaggio in produzione.

## Risoluzione dei problemi

| Cosa vedi | Cosa fare |
| --- | --- |
| `Invalid redirect_uri` | L'elenco Redirect URIs deve contenere esattamente `http://localhost:53682/`, con `http`, `localhost` e la barra finale. |
| Dropbox rifiuta l'accesso e l'elenco Redirect URIs è giusto | **OAuth 2 → Allow public clients** deve essere **Allow** (punto 3). Cambialo, poi **Accedi di nuovo**. |
| `invalid_client` o *Invalid client_id* | L'App key è stata incollata male. Copiala di nuovo da **Settings**. Se hai salvato anche l'App secret, può essere lui il problema: tocca **Cancella**, poi salva la sola App key. (Un campo secret vuoto conserva un secret già salvato.) |
| L'account funziona ma caricamenti o rinomine falliscono con `missing_scope` | Un permesso non è stato spuntato o non è stato inviato. Spunta l'elenco del punto 2, **Submit**, poi **Accedi di nuovo**. |
| L'account mostra una sola cartella | L'app è stata creata con l'accesso *App folder*. Crea una nuova app con **Full Dropbox**. |
