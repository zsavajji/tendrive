# Yandex Disk

Registri l'app su Yandex OAuth con il tuo account Yandex. È gratis e non richiede nessuna revisione.

| | |
| --- | --- |
| **Dove** | [oauth.yandex.com](https://oauth.yandex.com/) |
| **Tempo** | circa 5 minuti |
| **URL di reindirizzamento** | `http://127.0.0.1:53682/` |
| **Ottieni** | un ClientID, di 32 caratteri. (Il Client secret accanto non serve.) |

## 1. Crea l'app

1. Apri [oauth.yandex.com/client/new](https://oauth.yandex.com/client/new) e accedi con l'account Yandex del tuo
   Disk.
2. **Service name:** `Tendrive`. (L'icona è facoltativa.)
3. **Platforms:** spunta **Web services**. In **Redirect URI** scrivi `http://127.0.0.1:53682/`. (Lascia fuori il
   *URL for debugging* suggerito.)
4. **Data access:** trova **Yandex.Disk REST API** e spunta:
   - **Read all of Yandex Disk** (`cloud_api:disk.read`)
   - **Write anywhere on Yandex Disk** (`cloud_api:disk.write`)
   - **Access information about Yandex Disk** (`cloud_api:disk.info`)

   Non solo *Access to app folder*: Tendrive vedrebbe una sola cartella.
5. **Email for communication:** il tuo indirizzo.
6. Tocca **Create app**.

## 2. Le chiavi

La pagina dell'app mostra **ClientID** (il Client ID) e **Client secret**. A Tendrive serve solo il
ClientID: accede con PKCE, che fa a meno del secret. Puoi tornare su
[oauth.yandex.com](https://oauth.yandex.com/) per rivederlo.

## 3. In Tendrive

1. Scorri verso il basso, **Impostazioni → Chiavi OAuth → Yandex Disk**. Incolla il ClientID in **Client ID**, lascia
   **Client secret** vuoto e tocca **Salva**.
2. **Aggiungi servizio → Yandex Disk → Aggiungi**.
3. Accedi a Yandex. Mostra il nome della tua app e l'accesso che chiede: tocca **Allow**.
4. La pagina dice **Signed in**. Torna a Tendrive.

## Risoluzione dei problemi

| Cosa vedi | Cosa fare |
| --- | --- |
| `redirect_uri does not match` o *invalid redirect_uri* | Modifica l'app su [oauth.yandex.com](https://oauth.yandex.com/): il **Redirect URI** deve essere esattamente `http://127.0.0.1:53682/`. |
| `invalid_client` | Il ClientID è stato incollato male, oppure è stato salvato un secret che non gli corrisponde. Tocca **Cancella**, poi salva il solo ClientID, copiato di nuovo dalla pagina dell'app. (Un campo secret vuoto conserva un secret già salvato.) |
| Ogni cartella risponde *403 Forbidden* | Era spuntato solo *Access to app folder*. Modifica l'app, spunta i tre permessi del punto 1.4, poi **Accedi di nuovo**. |
