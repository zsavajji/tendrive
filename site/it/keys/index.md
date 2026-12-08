# Le tue chiavi

Google Drive, OneDrive, Dropbox, Box e Yandex Disk usano OAuth per l'accesso: approvi l'accesso in un browser e il
servizio consegna un token all'app che lo ha chiesto. Ogni servizio vuole sapere quale app sta bussando, quindi
l'app ha bisogno di una registrazione, fatta di un **Client ID** e, per la maggior parte dei servizi, di un
**Client secret**.

Il Client ID serve sempre. Il secret non serve per Dropbox e Yandex Disk: Tendrive accede a questi con PKCE, un codice
monouso generato a ogni accesso che fa a meno del secret. Lascia vuoto **Client secret** per quei due. Google Drive,
OneDrive e Box lo richiedono ancora.

Tendrive non include una registrazione condivisa: una chiave incorporata nell'app potrebbe essere estratta e usata
in modo scorretto, e il servizio la bloccherebbe per tutti. Ne crei una tu, una volta per ogni servizio. È
gratuita, è solo tua, e l'uso di altre persone non può rallentarla né farla bloccare.

MEGA, WebDAV, FTP, SFTP, SMB e S3 non hanno bisogno di chiavi: accedi con il loro nome utente e password, o con un file
di chiave.

## Prima di iniziare

- **Tempo:** da 5 a 15 minuti per servizio, una volta sola.
- **L'account** che userai con Tendrive (il tuo account Google, Microsoft, Dropbox, Box o Yandex).
- **Un browser.** Un computer è più comodo, ma va bene anche il browser del telefono.
- **Un posto dove conservare i valori** finché non sono in Tendrive: alcune console mostrano il secret una sola
  volta.

## I passaggi, per ogni servizio

1. **Registra l'app** presso il servizio, seguendo la sua pagina:
   [Google Drive](./drive) · [OneDrive](./onedrive) · [Dropbox](./dropbox) · [Box](./box) · [Yandex Disk](./yandex).
2. **Registra l'URL di reindirizzamento** indicato dalla pagina. Tendrive mostra lo stesso URL nella pagina del
   servizio, in **Impostazioni → Chiavi OAuth**. Deve coincidere esattamente: `http`, non `https`; `localhost` o
   `127.0.0.1` come indicato; la porta `53682`; la barra finale.
3. **Metti le chiavi in Tendrive.** Scorri verso il basso dal bordo superiore dello schermo, apri
   **Impostazioni → Chiavi OAuth** e tocca il servizio. Incolla il Client ID, e il Client secret se il servizio ne ha
   bisogno, e tocca **Salva**. La riga in alto ora dice **La tua chiave**.
4. **Aggiungi l'account.** Nella schermata principale scegli **Aggiungi servizio**, poi il servizio. Il modulo dice
   **Usa la tua chiave**. Tocca **Aggiungi**. Si apre un browser sulla pagina di accesso del servizio: accedi e
   consenti l'accesso. Quando la pagina dice **Signed in**, torna a Tendrive. L'account compare nell'elenco e in
   File Manager.

Se aggiungi un servizio che non ha ancora una chiave, il modulo chiede da sé il Client ID e il Client secret:
compilali (il secret solo se il servizio ne ha bisogno) e tocca **Aggiungi**. Tendrive li tiene come chiave del
servizio, come se li avessi salvati in **Impostazioni → Chiavi OAuth**.

## Portare le chiavi sul telefono

Un Client ID è lungo da 15 a 80 caratteri: nessuno vuole digitarlo. Scegli una strada:

- **Fai tutto dal telefono.** Apri la console nel browser del telefono, tieni premuto sul valore, scegli
  **Copia**, passa a Tendrive, tieni premuto nel campo e scegli **Incolla**.
- **Da un computer.** Invia a te stesso i valori (un'e-mail, una nota che si sincronizza, un messaggio) e
  copiali da lì sul telefono. Poi cancella quel messaggio: il secret è una password.

## Cambiare o togliere una chiave

La chiave in **Impostazioni → Chiavi OAuth** è quella che usa ogni nuovo account di quel servizio. Salva lì una
nuova chiave, poi apri ogni account che la usa e scegli **Accedi di nuovo**: l'account passa alla nuova chiave.
**Cancella** toglie la chiave; gli account continuano a funzionare, ma al prossimo **Accedi di nuovo** serve una
chiave.

## Una chiave per un solo account

Un account può avere anche una chiave sua, per esempio un secondo account Google (ogni account Google ha bisogno
di una propria app). Quando aggiungi l'account, attiva **Usa una chiave diversa per questo account** e compila
**Client ID solo per questo account** e **Client secret solo per questo account**; su un account esistente usa **Modifica**, poi **Accedi di nuovo**. I suoi
**Dettagli** dicono **La chiave di questo account**. Svuota quel Client ID per tornare alla chiave nelle Impostazioni.

## Quando l'accesso non riesce

Tendrive mostra **Accesso non riuscito** con un suggerimento e il messaggio del servizio. Ogni servizio ha la sua
pagina con un elenco; le cause più comuni sono:

| Il messaggio contiene | Cosa significa |
| --- | --- |
| `redirect_uri_mismatch`, `AADSTS50011`, `invalid redirect_uri` | L'URL di reindirizzamento registrato presso il servizio è diverso da quello mostrato da Tendrive. Controlla `http`, l'host, la porta e la barra finale. |
| `invalid_client`, `unauthorized_client` | Il Client ID o il secret è sbagliato, oppure appartiene a un altro servizio. Incolla di nuovo entrambi. |
| `access_denied` | L'accesso è stato rifiutato nel browser. Accedi di nuovo e consentilo. |
| `code has expired` | L'accesso ha richiesto troppo tempo. Ricomincia e finisci entro pochi minuti. |
