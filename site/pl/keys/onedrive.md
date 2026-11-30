# OneDrive

Aplikację rejestrujesz w Microsoft Azure (Microsoft Entra ID) na koncie Microsoft. Rejestracja aplikacji jest
darmowa, ale Microsoft najpierw wymaga konta Azure.

| | |
| --- | --- |
| **Gdzie** | [portal.azure.com](https://portal.azure.com/), **App registrations** |
| **Czas** | około 15 minut, dłużej za pierwszym razem, jeśli potrzebujesz konta Azure |
| **Adres przekierowania** | `http://localhost:53682/`, platforma **Web** |
| **Dostajesz** | Application (client) ID w rodzaju `1a2b3c4d-…` (36 znaków) i tajną wartość (Value) o długości około 40 znaków |

## 1. Konto Azure

Otwórz [portal.azure.com](https://portal.azure.com/) i zaloguj się kontem Microsoft (najprościej tym od Twojego
OneDrive). Jeśli portal się otworzy, przejdź do kroku 2.

Jeśli prosi o rejestrację, załóż [darmowe konto Azure](https://azure.microsoft.com/free/) na to samo konto
Microsoft. Microsoft weryfikuje Cię numerem telefonu, adresem i kartą kredytową; rejestracja aplikacji jest
darmowa i nic za nią nie jest pobierane.

## 2. Zarejestruj aplikację

1. W pasku wyszukiwania portalu wpisz `App registrations` i otwórz ją (albo otwórz od razu
   [App registrations](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade)).
2. Dotknij **New registration**.
3. **Name:** `Tendrive`.
4. **Supported account types:** *Accounts in any organizational directory (Any Microsoft Entra ID tenant -
   Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)*. To ta opcja pozwala zalogować się osobistemu
   OneDrive; sformułowanie może się trochę różnić, ale to wybór, w którym występują *personal Microsoft accounts*
   (osobiste konta Microsoft).
5. **Redirect URI:** w pierwszym polu wybierz **Web**; w drugim wpisz `http://localhost:53682/`. Wpisz go ręcznie
   zamiast wklejać, żeby razem z nim nie trafiła spacja.
6. Dotknij **Register**.

Otworzy się **Overview** aplikacji. Skopiuj **Application (client) ID**: to jest identyfikator klienta. (Nie
*Directory (tenant) ID* ani *Object ID* pod nim.)

## 3. Utwórz sekret klienta

1. W lewym menu aplikacji otwórz **Certificates & secrets** (certyfikaty i sekrety), kartę **Client secrets** i
   dotknij **New client secret**.
2. **Description:** `Tendrive`. **Expires:** najdłuższy oferowany (24 miesiące). Dotknij **Add**.
3. Nowy wiersz ma **Value** i **Secret ID**. Skopiuj od razu **Value**: to jest sekret klienta, a portal ukrywa go,
   gdy tylko opuścisz stronę.

::: warning Value, nie Secret ID
Oba wyglądają podobnie. Secret ID jest tym błędnym: logowanie kończy się wtedy błędem `AADSTS7000215`.
:::

## 4. Daj mu dostęp do swoich plików

1. W lewym menu otwórz **API permissions** i dotknij **Add a permission**.
2. Wybierz **Microsoft Graph**, potem **Delegated permissions**.
3. Za pomocą pola wyszukiwania znajdź i zaznacz każde z tych uprawnień:
   `Files.Read`, `Files.ReadWrite`, `Files.Read.All`, `Files.ReadWrite.All`, `Sites.Read.All`, `offline_access`,
   `User.Read` (w nowej aplikacji już jest).
4. Dotknij **Add permissions**. Lista pokazuje je wszystkie z typem *Delegated*.

## 5. W Tendrive

1. Przeciągnij w dół, **Ustawienia → Klucze OAuth → OneDrive**. Wklej identyfikator klienta i wartość (Value)
   sekretu, **Zapisz**.
2. **Dodaj usługę → OneDrive**. File Manager odrzuca źródło, którego nazwa zaczyna się od „OneDrive”, więc Tendrive
   podpowiada `MyOneDrive`. Dotknij **Dodaj**.
3. Zaloguj się kontem Microsoft. Microsoft wypisze, o co prosi *Tendrive*, a Twoja aplikacja będzie oznaczona jako
   *unverified* (niezweryfikowana): to Twoja własna aplikacja. Dotknij **Accept**.
4. Strona pokaże **Signed in**. Wróć do Tendrive.

## Jak to utrzymać

Sekret wygasa po wybranym okresie (najwyżej po 24 miesiącach). Gdy to nastąpi, logowanie kończy się błędem
`AADSTS7000222`. Utwórz nowy sekret (krok 3), zapisz go w Tendrive i wybierz **Zaloguj się ponownie** na każdym
koncie OneDrive.

## Rozwiązywanie problemów

| Co widzisz | Co zrobić |
| --- | --- |
| `AADSTS7000215` (invalid client secret) | Skopiowałeś Secret ID albo tylko część Value. Utwórz nowy sekret i skopiuj jego **Value**. |
| `AADSTS50011` (redirect URI mismatch) | W **Authentication** platforma **Web** musi mieć dokładnie `http://localhost:53682/`. |
| `AADSTS700025` (public client) | Adres przekierowania dodano w *Mobile and desktop applications*. Usuń go stamtąd i dodaj w **Web**, albo wyczyść sekret w Tendrive i zapisz tylko identyfikator klienta. |
| `userAudience` lub *not enabled for consumers*, albo `AADSTS50020` | Obsługiwane typy kont wykluczają konta osobiste. Zrób nową rejestrację z wyborem z kroku 2.4. |
| *Need admin approval* | Konto służbowe lub szkolne, którego organizacja blokuje niezweryfikowane aplikacje. Poproś jej administratora o zatwierdzenie aplikacji albo zarejestruj ją w katalogu tej organizacji. |
| `AADSTS7000222` (sekret wygasł) | Zobacz *Jak to utrzymać* powyżej. |
