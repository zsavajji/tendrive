# Własne klucze

Google Drive, OneDrive, Dropbox, Box i Yandex Disk logują się przez OAuth: zgadzasz się na dostęp w przeglądarce,
a usługa przekazuje token aplikacji, która o niego poprosiła. Każda usługa chce wiedzieć, która aplikacja pyta,
dlatego aplikacja potrzebuje rejestracji, na którą składają się **Identyfikator klienta** (*Client ID*) oraz, w
większości usług, **Sekret klienta** (*Client secret*).

Identyfikator klienta jest potrzebny zawsze. Sekret nie jest potrzebny w przypadku Dropbox i Yandex Disk: Tendrive
loguje się do nich przez PKCE, jednorazowy kod tworzony przy każdym logowaniu, który obywa się bez sekretu. Dla tych
dwóch zostaw pole **Sekret klienta** puste. Google Drive, OneDrive i Box nadal go wymagają.

Tendrive nie zawiera wspólnej rejestracji: klucz wbudowany w aplikację dałoby się z niej wyciągnąć i nadużyć, a
wtedy usługa zablokowałaby go wszystkim. Dlatego tworzysz własny, raz dla każdej usługi. Jest darmowy, należy
tylko do Ciebie i nikt inny nie może go spowolnić ani doprowadzić do jego zablokowania.

MEGA, WebDAV, FTP, SFTP, SMB i S3 nie potrzebują klucza: logują się własną nazwą użytkownika i hasłem albo plikiem klucza.

## Zanim zaczniesz

- **Czas:** od 5 do 15 minut na usługę, jednorazowo.
- **Konto**, którego użyjesz w Tendrive (Twoje konto Google, Microsoft, Dropbox, Box lub Yandex).
- **Przeglądarka.** Najwygodniej na komputerze, ale przeglądarka w telefonie też się nadaje.
- **Miejsce na wartości**, dopóki nie trafią do Tendrive: niektóre konsole pokazują sekret tylko raz.

## Kroki dla każdej usługi

1. **Zarejestruj aplikację** w usłudze, według jej strony:
   [Google Drive](./drive) · [OneDrive](./onedrive) · [Dropbox](./dropbox) · [Box](./box) · [Yandex Disk](./yandex).
2. **Zarejestruj adres przekierowania** podany na stronie. Tendrive pokazuje ten sam adres na stronie usługi, w
   **Ustawienia → Klucze OAuth**. Musi być dokładnie taki sam: `http`, nie `https`; `localhost` lub `127.0.0.1`,
   tak jak podano; port `53682`; ukośnik na końcu.
3. **Wpisz klucze w Tendrive.** Przeciągnij palcem w dół od góry ekranu, otwórz **Ustawienia → Klucze OAuth** i
   dotknij usługi. Wklej identyfikator klienta oraz sekret klienta, jeśli usługa go wymaga, i dotknij **Zapisz**. Linia
   na górze pokazuje teraz **Twój klucz**.
4. **Dodaj konto.** Na ekranie głównym wybierz **Dodaj usługę**, potem usługę. Formularz pokazuje
   **Używa Twojego własnego klucza**. Dotknij **Dodaj**. Otworzy się przeglądarka na stronie logowania usługi:
   zaloguj się i zezwól na dostęp. Gdy strona pokaże **Signed in**, wróć do Tendrive. Konto pojawi się na liście i
   w File Manager.

Jeśli dodajesz usługę, która nie ma jeszcze klucza, formularz sam poprosi o identyfikator klienta i sekret klienta:
wypełnij je (sekret tylko wtedy, gdy usługa go wymaga) i dotknij **Dodaj**. Tendrive zachowa je jako klucz usługi, tak
jakbyś zapisał je w **Ustawienia → Klucze OAuth**.

## Jak przenieść klucze na telefon

Identyfikator klienta ma od 15 do 80 znaków i nikt nie chce go przepisywać. Wybierz jedno:

- **Zrób wszystko na telefonie.** Otwórz konsolę w przeglądarce telefonu, przytrzymaj palec na wartości, wybierz
  **Kopiuj**, przełącz się na Tendrive, przytrzymaj palec w polu i wybierz **Wklej**.
- **Z komputera.** Wyślij sobie wartości (e-mailem, notatką, która się synchronizuje, wiadomością) i skopiuj je
  stamtąd w telefonie. Potem usuń tę wiadomość: sekret jest hasłem.

## Zmiana lub usunięcie klucza

Klucz z **Ustawienia → Klucze OAuth** jest tym, którego używa każde nowe konto tej usługi. Zapisz tam nowy klucz,
potem otwórz każde konto, które go używa, i wybierz **Zaloguj się ponownie**: konto przejdzie na nowy klucz.
**Wyczyść** usuwa klucz; konta nadal działają, ale następne **Zaloguj się ponownie** będzie wymagać klucza.

## Klucz tylko dla jednego konta

Konto może też mieć własny klucz, na przykład drugie konto Google (każde konto Google potrzebuje własnej
aplikacji). Gdy dodajesz konto, włącz **Użyj innego klucza dla tego konta** i wypełnij
**Identyfikator klienta tylko dla tego konta** i **Sekret klienta tylko dla tego konta**; przy istniejącym koncie użyj **Edytuj**, potem **Zaloguj się ponownie**.
Jego **Szczegóły** mówią **Własny klucz tego konta**. Opróżnij ten identyfikator klienta, aby wrócić do klucza
z Ustawień.

## Gdy logowanie się nie udaje

Tendrive pokazuje **Logowanie nie powiodło się** ze wskazówką i komunikatem samej usługi. Każda usługa ma na swojej
stronie własną listę; najczęstsze przyczyny to:

| Komunikat zawiera | Co to znaczy |
| --- | --- |
| `redirect_uri_mismatch`, `AADSTS50011`, `invalid redirect_uri` | Adres przekierowania zarejestrowany w usłudze różni się od tego, który pokazuje Tendrive. Sprawdź `http`, host, port i ukośnik na końcu. |
| `invalid_client`, `unauthorized_client` | Identyfikator klienta lub sekret jest błędny albo należy do innej usługi. Wklej oba jeszcze raz. |
| `access_denied` | Dostęp odrzucono w przeglądarce. Zaloguj się ponownie i zezwól. |
| `code has expired` | Logowanie trwało za długo. Zacznij od nowa i skończ w ciągu kilku minut. |
