# Box

Aplikację rejestrujesz w Box Developer Console na swoim koncie Box. To nic nie kosztuje.

| | |
| --- | --- |
| **Gdzie** | [app.box.com/developers/console](https://app.box.com/developers/console) |
| **Czas** | około 5 minut |
| **Adres przekierowania** | `http://127.0.0.1:53682/` |
| **Dostajesz** | Client ID i Client Secret, po 32 znaki każdy |

## 1. Utwórz aplikację

1. Otwórz [Developer Console](https://app.box.com/developers/console) i zaloguj się na swoje konto Box. Przy
   pierwszej wizycie może prosić o zaakceptowanie warunków dla programistów.
2. Dotknij **Create New App** (albo **New App**, albo **My Apps → Create New App**, zależnie od wersji konsoli).
3. Typ aplikacji: **Custom App** (w nowszych konsolach nazywa się **User**).
4. **App name:** `Tendrive`. Jeśli pyta o **Purpose**, wybierz **Automation**. **Next**.
5. **Authentication method:** **User Authentication (OAuth 2.0)**. Nie *Server Authentication* (JWT lub Client
   Credentials): nie dają trwałego logowania, a wyboru nie da się potem zmienić.
6. Dotknij **Create App**. Aplikacja otworzy się na karcie **Configuration**.

## 2. Skonfiguruj ją

Na karcie **Configuration**:

1. **OAuth 2.0 Credentials:** **Client ID** jest widoczny; żeby zobaczyć **Client Secret**, dotknij
   **Fetch Client Secret** (albo przycisku kopiowania obok). Zachowaj oba.
2. **OAuth 2.0 Redirect URI:** `http://127.0.0.1:53682/`. Dla tego adresu zwykłe `http` jest dozwolone; zostaw
   ukośnik na końcu i zostaw tylko ten jeden URI.
3. **Application Scopes:** zaznacz **Read all files and folders stored in Box** i
   **Write all files and folders stored in Box**.
4. Dotknij **Save Changes** w prawym górnym rogu.

## 3. W Tendrive

1. Przeciągnij w dół, **Ustawienia → Klucze OAuth → Box**. Wklej identyfikator klienta i Client Secret, **Zapisz**.
2. **Dodaj usługę → Box**. File Manager odrzuca źródło, którego nazwa zaczyna się od „Box”, więc Tendrive podpowiada
   `MyBox`. Dotknij **Dodaj**.
3. Zaloguj się do Box. Poprosi o **Grant access to Box**: dotknij tego.
4. Strona pokaże **Signed in**. Wróć do Tendrive.

## Rozwiązywanie problemów

| Co widzisz | Co zrobić |
| --- | --- |
| `redirect_uri_mismatch` lub `insecure_redirect_uri` | Redirect URI musi być dokładnie `http://127.0.0.1:53682/`: nie `https`, nie `localhost`. Popraw go i **Save Changes**. |
| `redirect_uri_missing` | Skonfigurowano więcej niż jeden redirect URI. Zostaw tylko `http://127.0.0.1:53682/`. |
| `invalid_client` | Client ID lub sekret źle wklejony. Skopiuj je jeszcze raz z **Configuration**. |
| *This app is not authorized by your enterprise* | Firmowe konto Box, którego administrator ogranicza aplikacje. Poproś go o włączenie jej w Admin Console. |
| Wysyłanie plików kończy się błędem uprawnień | **Write all files and folders** nie było zaznaczone lub zapisane. Zaznacz, **Save Changes**, potem **Zaloguj się ponownie**. |
