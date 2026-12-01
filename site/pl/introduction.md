# Tendrive

Tendrive wstawia Twoją chmurę do **File Manager** na BlackBerry 10, obok pamięci telefonu: Google Drive, OneDrive,
Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP, SMB i S3. Każde konto jest folderem, który otwierasz jak każdy inny.
Folder jest wczytywany, gdy go otwierasz, a plik pobierany, gdy go dotkniesz; to, co skopiujesz, zmienisz lub
usuniesz, wraca do usługi. Nic nie jest kopiowane na telefon, a każda aplikacja, która otwiera pliki przez File
Manager, może korzystać z Twojej chmury.

::: warning Telefon z rootem
Tendrive wymaga telefonu BlackBerry 10.3.3 z **rootem**: dodanie źródła do File Manager zapisuje ustawienia
systemowe, które może zapisać tylko root. To niezależny projekt, niepowiązany z Google, Microsoft, Dropbox, Box,
Yandex, MEGA ani BlackBerry. Używasz go na własne ryzyko.
:::

## Co potrafi

**Konta**
- Google Drive (My Drive i Shared with me), OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP
  (hasło lub klucz prywatny), SMB (udziały Windows) i magazyny zgodne z S3.
- Logowanie przez wybraną na telefonie przeglądarkę; strona Tendrive mówi, kiedy wrócić.
- Zmiana nazwy konta, zmiana danych logowania, zmiana kolejności listy, włączanie i wyłączanie konta.
- Szczegóły konta: połączenie, zajęte i wolne miejsce, klucz serwera SFTP, pamięć podręczna File Managera.

**W File Manager**
- Każde konto jest źródłem na żądanie: bez synchronizacji, bez kopii na telefonie.
- Zwolnienie pamięci podręcznej File Managera, dla jednego konta lub wszystkich.
- Udostępnianie plików do konta z dowolnej aplikacji; wysyłanie trwa dalej po zamknięciu Tendrive.
- Limit równoległych transferów (domyślnie 2) pilnuje pamięci.

**Bezpieczeństwo**
- Plik z Twoimi kontami jest zawsze zaszyfrowany.
- Opcjonalna passphrase, nigdy nie zapisywana: z nią nic nie da się odczytać z pamięci telefonu.
- Twoje własne klucze logowania do każdej usługi, przechowywane w tym zaszyfrowanym pliku. Zobacz
  [Konfiguracja usług](./keys/).
- Klucze serwerów SFTP są przypinane przy pierwszym połączeniu.

**Na BlackBerry 10**
- Silnik startuje razem z telefonem, a Twoje źródła wracają same po restarcie.
- Ustawienia są w menu wysuwanym przeciągnięciem w dół.
- Angielski, niemiecki, francuski, hindi, indonezyjski, włoski, polski, rosyjski, ukraiński i wietnamski.

## Jak to działa

Tendrive to dwa programy w jednym pakiecie:

- **Silnik** (`tendrived`) działa w tle, także gdy aplikacja jest zamknięta. Łączy się z Twoimi usługami przez
  [rclone](https://rclone.org) i sam udostępnia każde konto telefonowi, pod adresem, do którego dostęp ma tylko
  telefon.
- **Aplikacja** to miejsce, w którym dodajesz konta i nimi zarządzasz. Rejestruje każde konto w usłudze File Managera
  dla folderów sieciowych, i tak File Manager je wyświetla.

### Zbudowany na

- **[rclone](https://rclone.org)** ([kod źródłowy](https://github.com/rclone/rclone), licencja MIT) jest podstawą
  silnika: wszystkie obsługiwane przez Tendrive usługi, logowania i udostępniane foldery sieciowe pochodzą z rclone,
  z kilkoma zmianami dla BlackBerry 10 i dla File Managera.
- **[bb-fme](https://github.com/JBraddockm/bb-fme)** jako pierwszy opisał, jak dodać folder jako źródło do File
  Managera na BlackBerry 10. Tendrive rejestruje swoje konta w ten sam sposób.

## Czego potrzebujesz

- Telefon BlackBerry 10.3.3 z rootem.
- Łatka pamięci dla usług w tle (dodatek *headless-mem*), która podnosi ich limit z 30 MB do 128 MB. Tendrive
  proponuje jej instalację na stronie **Informacje**.
- Nowoczesna przeglądarka na telefonie do logowania: Google odrzuca wbudowaną.
- Dla Google Drive, OneDrive, Dropbox, Box i Yandex Disk własny klucz logowania do każdej usługi:
  [Konfiguracja usług](./keys/) pokazuje, jak go zdobyć, krok po kroku.

## Pierwsze kroki

1. Zainstaluj Tendrive i otwórz go. Jeśli strona **Informacje** proponuje łatkę pamięci, zainstaluj ją.
2. Dla usługi logującej się przez OAuth (Google Drive, OneDrive, Dropbox, Box, Yandex Disk) najpierw utwórz swój
   klucz: skorzystaj z jej strony w [Konfiguracja usług](./keys/).
3. Wybierz **Dodaj usługę**, wskaż usługę i zaloguj się.
4. Otwórz File Manager: konto jest tam, obok pamięci telefonu.

File Manager ma własne reguły, którymi Tendrive zajmuje się za Ciebie. Nazwa źródła nie może zaczynać się od
OneDrive, Dropbox ani Box, więc Tendrive podpowiada nazwy w rodzaju `MyOneDrive`. File Manager sam sortuje źródła.
I czyta listę źródeł tylko wtedy, gdy startuje jego usługa sieciowa, więc po dodaniu lub zmianie nazwy konta
Tendrive proponuje ponowne uruchomienie tej usługi.
