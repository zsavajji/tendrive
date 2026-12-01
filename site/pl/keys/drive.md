# Google Drive

Aplikację rejestrujesz w konsoli Google Cloud na swoim koncie Google, w trybie **Personal** Google: aplikacja tylko
dla Twojego konta. To nic nie kosztuje, Google jej nie sprawdza, a logowanie nie wygasa.

| | |
| --- | --- |
| **Gdzie** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (konsola Google Cloud) |
| **Czas** | około 5 minut |
| **Adres przekierowania** | brak dla klienta **Desktop app** (zalecany); `http://127.0.0.1:53682/` dla klienta **Web application** |
| **Dostajesz** | Client ID kończący się na `.apps.googleusercontent.com` i Client secret zaczynający się od `GOCSPX-` |

::: info Jedna aplikacja na konto Google
Aplikacja Personal wpuszcza tylko konto Google, które ją utworzyło; każde inne jest odrzucane z
`client_user_mismatch`. Utwórz ją, będąc zalogowanym na konto, którego Dysk chcesz mieć w Tendrive.
Dla kolejnych kont Google zobacz [Więcej kont Google](#more-google-accounts).
:::

## 1. Utwórz aplikację

1. Otwórz [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal),
   stronę startową Google dla trybu Personal, i zaloguj się na konto Google, którego Dysk chcesz mieć w Tendrive.
   Jeśli to pierwsza wizyta, zaakceptuj warunki.
2. Wypełnij to, o co prosi (nazwa aplikacji `Tendrive`, Twój e-mail) i potwierdź. Jednym ruchem tworzy projekt,
   konfiguruje aplikację i tworzy klienta OAuth.
3. Skopiuj od razu pokazane **Client ID** i **Client secret**: Google pokazuje sekret **tylko ten jeden raz**, a
   potem zachowuje tylko jego cztery ostatnie znaki.
4. Sprawdź typ klienta: otwórz [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients)
   i spójrz na kolumnę **Type**.
   - **Desktop app**: nic więcej nie trzeba robić. Ten typ jest zalecany: Google akceptuje przekierowanie Tendrive
     bez rejestrowania go.
   - **Web application**: otwórz klienta, w sekcji **Authorized redirect URIs** dotknij **Add URI**, wpisz dokładnie
     `http://127.0.0.1:53682/` (`http`, `127.0.0.1`, nie `localhost`, ukośnik na końcu) i **Save**. Bez tego Google
     odrzuci logowanie. Zmiana może zacząć działać dopiero po kilku minutach.

   Jeśli tworzysz klienta samodzielnie przyciskiem **Create client**: jako Application type wybierz **Desktop app**.

## 2. Włącz Google Drive API

1. Otwórz [stronę Google Drive API](https://console.cloud.google.com/apis/library/drive.googleapis.com).
2. Sprawdź, czy projekt widoczny u góry to ten, który właśnie utworzył tryb Personal (otwórz wybór projektu, żeby
   go zmienić).
3. Dotknij **Enable**. Strona zmieni się na szczegóły API z przyciskiem **Disable API**: to znaczy, że jest
   włączone.

## 3. W Tendrive

1. Przeciągnij w dół, **Ustawienia → Klucze OAuth → Google Drive**. Wklej identyfikator klienta i sekret klienta,
   **Zapisz**.
2. **Dodaj usługę → Google Drive → Dodaj**. Przeglądarka otworzy logowanie Google.
3. Wybierz konto, które utworzyło aplikację.
4. Google wypisze, o co prosi Tendrive: zezwól na dostęp do plików na Google Drive i dotknij **Continue**.
5. Strona pokaże **Signed in**. Wróć do Tendrive: konto pokazuje **My Drive** i **Shared with me**.

::: tip Zgubiłeś sekret?
Otwórz [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients) w projekcie aplikacji, otwórz
klienta, dotknij **Add secret**, skopiuj nowy i zapisz go w Tendrive. Potem wyłącz i usuń stary.
:::

## 4. Więcej kont Google {#more-google-accounts}

Każde konto Google potrzebuje własnej aplikacji Personal, a Tendrive może dać każdemu kontu własny klucz.

1. W przeglądarce zaloguj się do Google **drugim** kontem (albo użyj okna prywatnego) i wykonaj z nim jeszcze raz
   kroki 1 i 2: dostaniesz drugą aplikację, w drugim projekcie, z własnym identyfikatorem klienta i sekretem.
2. W Tendrive wybierz **Dodaj usługę → Google Drive**. Klucza w Ustawieniach nie zmieniaj: należy do Twojego
   pierwszego konta.
3. Włącz **Użyj innego klucza dla tego konta**, wypełnij **Identyfikator klienta tylko dla tego konta** i
   **Sekret klienta tylko dla tego konta** wartościami drugiej aplikacji, potem dotknij **Dodaj**.
4. Zaloguj się drugim kontem.

W **Szczegółach** konta zobaczysz wtedy napis **Własny klucz tego konta**. Aby wrócić do klucza z Ustawień, otwórz
konto, wybierz **Edytuj**, opróżnij identyfikator klienta tego konta, **Zapisz**, potem **Zaloguj się ponownie**.

## Rozwiązywanie problemów

| Co widzisz | Co zrobić |
| --- | --- |
| `client_user_mismatch` | Zalogowałeś się innym kontem Google niż to, które utworzyło aplikację. Wybierz to konto przy logowaniu albo daj temu kontu klucz jego własnej aplikacji (krok 4). |
| *Access blocked: … request is invalid*, `Error 400: redirect_uri_mismatch` | Klient jest typu Web application i nie ma adresu przekierowania Tendrive. Dodaj `http://127.0.0.1:53682/` do jego Authorized redirect URIs (krok 1.4) albo utwórz klienta Desktop app i wklej jego klucze w Tendrive. |
| `invalid_client` | Client ID lub sekret został źle wklejony albo sekret usunięto. Utwórz nowy sekret (wskazówka wyżej). |
| `Google Drive API has not been used in project … or it is disabled` | API nie jest włączone w projekcie aplikacji. Wykonaj krok 2, mając wybrany ten projekt. |
| Tryb Personal nie jest oferowany albo strona prosi o organizację | Konto należy do organizacji Google Workspace, której administrator ogranicza aplikacje. Zapytaj go albo użyj osobistego konta Google. |
