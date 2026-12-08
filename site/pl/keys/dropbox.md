# Dropbox

Aplikację rejestrujesz w Dropbox App Console na swoim koncie Dropbox. To nic nie kosztuje, a do własnego użytku nie
wymaga żadnej weryfikacji.

| | |
| --- | --- |
| **Gdzie** | [dropbox.com/developers/apps](https://www.dropbox.com/developers/apps) |
| **Czas** | około 5 minut |
| **Adres przekierowania** | `http://localhost:53682/` |
| **Allow public clients** | Allow |
| **Dostajesz** | App key, 15 znaków. (App secret obok niego nie jest potrzebny.) |

## 1. Utwórz aplikację

1. Otwórz [dropbox.com/developers/apps/create](https://www.dropbox.com/developers/apps/create) i zaloguj się na
   swoje konto Dropbox.
2. **Choose an API:** **Scoped access** (w niektórych wersjach strony pokazany jako *Dropbox API*).
3. **Choose the type of access you need:** **Full Dropbox**. (*App folder* pokazałby Tendrive tylko jeden folder.)
4. **Name your app:** nazwy są wspólne dla całego Dropbox, więc zrób swoją: `Tendrive-twojeimie`. Jeśli jest zajęta,
   dodaj coś.
5. Zaznacz zgodę, jeśli o nią poproszą, i dotknij **Create app**. Strona aplikacji otworzy się na karcie
   **Settings**.

## 2. Uprawnienia

Otwórz kartę **Permissions** i zaznacz:

- `account_info.read`
- `files.metadata.write`
- `files.content.write`
- `files.content.read`
- `sharing.write`

Dropbox zaznacza razem z nimi `files.metadata.read` i `sharing.read`. Dotknij **Submit** na dole.

::: warning Zanim się zalogujesz
Dropbox przyznaje uprawnienia zaznaczone w chwili logowania. Jeśli zmienisz je później, wybierz
**Zaloguj się ponownie** na koncie w Tendrive.
:::

## 3. Adres przekierowania, klienci publiczni i klucze

1. Wróć na kartę **Settings**, znajdź **OAuth 2 → Redirect URIs**. Wpisz `http://localhost:53682/` i dotknij
   **Add**. Pojawi się na liście nad polem.
2. W tej samej sekcji **OAuth 2** ustaw **Allow public clients** na **Allow**. Tendrive loguje się przez PKCE, które
   kontroluje ten przełącznik: przy **Disallow** Dropbox odrzuca logowanie.
3. Na tej samej karcie **App key** to identyfikator klienta: jedyna wartość, której potrzebuje Tendrive. **App secret**
   pod nim może zostać, gdzie jest: przy PKCE logowanie obywa się bez niego.

## 4. W Tendrive

1. Przeciągnij w dół, **Ustawienia → Klucze OAuth → Dropbox**. Wklej App key w polu **Identyfikator klienta**,
   zostaw puste pole **Sekret klienta** i dotknij **Zapisz**.
2. **Dodaj usługę → Dropbox**. File Manager odrzuca źródło, którego nazwa zaczyna się od „Dropbox”, więc Tendrive
   podpowiada `MyDropbox`. Dotknij **Dodaj**.
3. Zaloguj się do Dropbox. Pokaże nazwę Twojej aplikacji i to, o co prosi: dotknij **Allow**.
4. Strona pokaże **Signed in**. Wróć do Tendrive.

## Warto wiedzieć

Nowa aplikacja ma status *development*, który dopuszcza właściciela i do 500 użytkowników: jesteś jedynym. Nic nie
wygasa; nie musisz występować o przejście na produkcję.

## Rozwiązywanie problemów

| Co widzisz | Co zrobić |
| --- | --- |
| `Invalid redirect_uri` | Lista Redirect URIs musi zawierać dokładnie `http://localhost:53682/`, z `http`, `localhost` i ukośnikiem na końcu. |
| Dropbox odrzuca logowanie, a lista Redirect URIs jest poprawna | **OAuth 2 → Allow public clients** musi mieć wartość **Allow** (krok 3). Zmień to, potem **Zaloguj się ponownie**. |
| `invalid_client` lub *Invalid client_id* | App key został źle wklejony. Skopiuj go jeszcze raz z **Settings**. Jeśli zapisano też App secret, to on może być przyczyną: dotknij **Wyczyść**, potem zapisz sam App key. (Puste pole sekretu zachowuje już zapisany sekret.) |
| Konto działa, ale wysyłanie lub zmiana nazw kończy się błędem `missing_scope` | Jakieś uprawnienie nie zostało zaznaczone albo zatwierdzone. Zaznacz listę z kroku 2, **Submit**, potem **Zaloguj się ponownie**. |
| Konto pokazuje tylko jeden folder | Aplikację utworzono z dostępem *App folder*. Utwórz nową aplikację z **Full Dropbox**. |
