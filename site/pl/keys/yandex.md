# Yandex Disk

Aplikację rejestrujesz w Yandex OAuth na swoim koncie Yandex. To nic nie kosztuje i nie wymaga weryfikacji.

| | |
| --- | --- |
| **Gdzie** | [oauth.yandex.com](https://oauth.yandex.com/) |
| **Czas** | około 5 minut |
| **Adres przekierowania** | `http://127.0.0.1:53682/` |
| **Dostajesz** | ClientID, 32 znaki. (Client secret obok niego nie jest potrzebny.) |

## 1. Utwórz aplikację

1. Otwórz [oauth.yandex.com/client/new](https://oauth.yandex.com/client/new) i zaloguj się na konto Yandex, na
   którym masz Dysk.
2. **Service name:** `Tendrive`. (Ikona jest opcjonalna.)
3. **Platforms:** zaznacz **Web services**. W **Redirect URI** wpisz `http://127.0.0.1:53682/`. (Pomiń sugerowany
   *URL for debugging*.)
4. **Data access:** znajdź **Yandex.Disk REST API** i zaznacz:
   - **Read all of Yandex Disk** (`cloud_api:disk.read`)
   - **Write anywhere on Yandex Disk** (`cloud_api:disk.write`)
   - **Access information about Yandex Disk** (`cloud_api:disk.info`)

   Nie samo *Access to app folder*: Tendrive widziałby wtedy tylko jeden folder.
5. **Email for communication:** Twój adres.
6. Dotknij **Create app**.

## 2. Klucze

Strona aplikacji pokazuje **ClientID** (identyfikator klienta) i **Client secret**. Tendrive potrzebuje tylko ClientID:
loguje się przez PKCE, które obywa się bez sekretu. Możesz wrócić na
[oauth.yandex.com](https://oauth.yandex.com/), żeby zobaczyć go ponownie.

## 3. W Tendrive

1. Przeciągnij w dół, **Ustawienia → Klucze OAuth → Yandex Disk**. Wklej ClientID w polu **Identyfikator klienta**,
   zostaw puste pole **Sekret klienta** i dotknij **Zapisz**.
2. **Dodaj usługę → Yandex Disk → Dodaj**.
3. Zaloguj się do Yandex. Pokaże nazwę Twojej aplikacji i dostęp, o który prosi: dotknij **Allow**.
4. Strona pokaże **Signed in**. Wróć do Tendrive.

## Rozwiązywanie problemów

| Co widzisz | Co zrobić |
| --- | --- |
| `redirect_uri does not match` lub *invalid redirect_uri* | Edytuj aplikację na [oauth.yandex.com](https://oauth.yandex.com/): **Redirect URI** musi być dokładnie `http://127.0.0.1:53682/`. |
| `invalid_client` | ClientID został źle wklejony albo zapisano sekret, który do niego nie pasuje. Dotknij **Wyczyść**, potem zapisz sam ClientID, skopiowany jeszcze raz ze strony aplikacji. (Puste pole sekretu zachowuje już zapisany sekret.) |
| Każdy folder odpowiada *403 Forbidden* | Zaznaczono tylko *Access to app folder*. Edytuj aplikację, zaznacz trzy uprawnienia z kroku 1.4, potem **Zaloguj się ponownie**. |
