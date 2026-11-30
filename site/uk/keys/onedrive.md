# OneDrive

Застосунок реєструється в Microsoft Azure (Microsoft Entra ID) з обліковим записом Microsoft. Реєстрація застосунку
безкоштовна, але спочатку Microsoft вимагає обліковий запис Azure.

| | |
| --- | --- |
| **Де** | [portal.azure.com](https://portal.azure.com/), **App registrations** |
| **Час** | близько 15 хвилин, уперше довше, якщо потрібен обліковий запис Azure |
| **Адреса переспрямування** | `http://localhost:53682/`, платформа **Web** |
| **Ви отримаєте** | Application (client) ID на кшталт `1a2b3c4d-…` (36 символів) і секретне значення (Value) приблизно з 40 символів |

## 1. Обліковий запис Azure

Відкрийте [portal.azure.com](https://portal.azure.com/) і увійдіть із вашим обліковим записом Microsoft (найпростіше
тим, до якого прив'язано ваш OneDrive). Якщо портал відкрився, переходьте до кроку 2.

Якщо він пропонує зареєструватися, створіть [безкоштовний обліковий запис Azure](https://azure.microsoft.com/free/)
на той самий обліковий запис Microsoft. Microsoft перевіряє вас за номером телефону, адресою та банківською карткою;
реєстрація застосунків безкоштовна, і за неї нічого не знімається.

## 2. Зареєструйте застосунок

1. У рядку пошуку порталу введіть `App registrations` і відкрийте цей розділ (або відкрийте одразу
   [App registrations](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade)).
2. Торкніться **New registration**.
3. **Name:** `Tendrive`.
4. **Supported account types:** *Accounts in any organizational directory (Any Microsoft Entra ID tenant -
   Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)*. Саме цей варіант дає змогу ввійти з особистим
   OneDrive; формулювання може трохи відрізнятися, але потрібен той варіант, де згадано *personal Microsoft
   accounts* (особисті облікові записи Microsoft).
5. **Redirect URI:** у першому полі виберіть **Web**; у другому введіть `http://localhost:53682/`. Введіть його
   вручну, а не вставляйте, щоб не потрапив зайвий пробіл.
6. Торкніться **Register**.

Відкриється **Overview** застосунку. Скопіюйте **Application (client) ID**: це і є Client ID. (Не *Directory
(tenant) ID* і не *Object ID* під ним.)

## 3. Створіть секрет клієнта

1. У лівому меню застосунку відкрийте **Certificates & secrets** (сертифікати та секрети), вкладку
   **Client secrets** і торкніться **New client secret**.
2. **Description:** `Tendrive`. **Expires:** найдовший із запропонованих (24 місяці). Торкніться **Add**.
3. У новому рядку є **Value** і **Secret ID**. Одразу скопіюйте **Value**: це і є Client secret, а портал приховає
   його, щойно ви залишите сторінку.

::: warning Value, а не Secret ID
Вони схожі. Secret ID — не той: вхід тоді завершиться помилкою `AADSTS7000215`.
:::

## 4. Дайте доступ до ваших файлів

1. У лівому меню відкрийте **API permissions** і торкніться **Add a permission**.
2. Виберіть **Microsoft Graph**, потім **Delegated permissions**.
3. За допомогою пошуку знайдіть і позначте кожен із цих дозволів:
   `Files.Read`, `Files.ReadWrite`, `Files.Read.All`, `Files.ReadWrite.All`, `Sites.Read.All`, `offline_access`,
   `User.Read` (у новому застосунку він уже є).
4. Торкніться **Add permissions**. У списку вони всі будуть із типом *Delegated*.

## 5. У Tendrive

1. Проведіть пальцем донизу, **Налаштування → Ключі OAuth → OneDrive**. Вставте Client ID і Value секрету,
   **Зберегти**.
2. **Додати сервіс → OneDrive**. File Manager не приймає джерело, ім'я якого починається з «OneDrive», тому Tendrive
   пропонує `MyOneDrive`. Торкніться **Додати**.
3. Увійдіть зі своїм обліковим записом Microsoft. Microsoft перелічить, що запитує *Tendrive*, а ваш застосунок буде
   позначено як *unverified* (неперевірений): це ваш власний застосунок. Торкніться **Accept**.
4. Сторінка покаже **Signed in**. Поверніться до Tendrive.

## Як підтримувати роботу

Секрет перестає діяти після обраного терміну (не більше 24 місяців). Тоді вхід завершується помилкою
`AADSTS7000222`. Створіть новий секрет (крок 3), збережіть його в Tendrive і виберіть **Увійти знову** на кожному
обліковому записі OneDrive.

## Якщо щось не працює

| Що ви бачите | Що робити |
| --- | --- |
| `AADSTS7000215` (invalid client secret) | Ви скопіювали Secret ID або лише частину Value. Створіть новий секрет і скопіюйте його **Value**. |
| `AADSTS50011` (redirect URI mismatch) | У розділі **Authentication** у платформи **Web** має бути рівно `http://localhost:53682/`. |
| `AADSTS700025` (public client) | Адресу переспрямування додано в *Mobile and desktop applications*. Приберіть її звідти й додайте у **Web**, або очистьте секрет у Tendrive й збережіть лише Client ID. |
| `userAudience` або *not enabled for consumers*, або `AADSTS50020` | Обрані типи облікових записів виключають особисті. Зробіть нову реєстрацію з варіантом із кроку 2.4. |
| *Need admin approval* | Робочий або навчальний обліковий запис, організація якого блокує неперевірені застосунки. Попросіть адміністратора схвалити застосунок або зареєструйте його в каталозі цієї організації. |
| `AADSTS7000222` (секрет закінчився) | Див. вище *Як підтримувати роботу*. |
