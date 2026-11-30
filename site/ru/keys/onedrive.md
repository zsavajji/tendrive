# OneDrive

Приложение регистрируется в Microsoft Azure (Microsoft Entra ID) с аккаунтом Microsoft. Регистрация приложения
бесплатна, но сначала Microsoft требует аккаунт Azure.

| | |
| --- | --- |
| **Где** | [portal.azure.com](https://portal.azure.com/), **App registrations** |
| **Время** | около 15 минут, в первый раз дольше, если нужен аккаунт Azure |
| **Адрес перенаправления** | `http://localhost:53682/`, платформа **Web** |
| **Вы получите** | Application (client) ID вида `1a2b3c4d-…` (36 символов) и секретное значение (Value) примерно из 40 символов |

## 1. Аккаунт Azure

Откройте [portal.azure.com](https://portal.azure.com/) и войдите с вашим аккаунтом Microsoft (проще всего тем, к
которому привязан ваш OneDrive). Если портал открылся, переходите к шагу 2.

Если он предлагает зарегистрироваться, создайте [бесплатный аккаунт Azure](https://azure.microsoft.com/free/) на
тот же аккаунт Microsoft. Microsoft проверяет вас по номеру телефона, адресу и банковской карте; регистрация
приложений бесплатна, и за неё ничего не списывается.

## 2. Зарегистрируйте приложение

1. В строке поиска портала введите `App registrations` и откройте этот раздел (или откройте сразу
   [App registrations](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade)).
2. Нажмите **New registration**.
3. **Name:** `Tendrive`.
4. **Supported account types:** *Accounts in any organizational directory (Any Microsoft Entra ID tenant -
   Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)*. Именно этот вариант позволяет войти с личным
   OneDrive; формулировка может немного отличаться, но нужен тот вариант, где упомянуты *personal Microsoft
   accounts* (личные аккаунты Microsoft).
5. **Redirect URI:** в первом поле выберите **Web**; во втором введите `http://localhost:53682/`. Введите его
   вручную, а не вставляйте, чтобы не попал лишний пробел.
6. Нажмите **Register**.

Откроется **Overview** приложения. Скопируйте **Application (client) ID**: это и есть Client ID. (Не *Directory
(tenant) ID* и не *Object ID* под ним.)

## 3. Создайте секрет клиента

1. В левом меню приложения откройте **Certificates & secrets** (сертификаты и секреты), вкладку **Client secrets**
   и нажмите **New client secret**.
2. **Description:** `Tendrive`. **Expires:** самый длинный из предложенных (24 месяца). Нажмите **Add**.
3. В новой строке есть **Value** и **Secret ID**. Сразу скопируйте **Value**: это и есть Client secret, а портал
   скроет его, как только вы покинете страницу.

::: warning Value, а не Secret ID
Они похожи. Secret ID — не тот: вход тогда завершится ошибкой `AADSTS7000215`.
:::

## 4. Дайте доступ к вашим файлам

1. В левом меню откройте **API permissions** и нажмите **Add a permission**.
2. Выберите **Microsoft Graph**, затем **Delegated permissions**.
3. С помощью поиска найдите и отметьте каждое из этих разрешений:
   `Files.Read`, `Files.ReadWrite`, `Files.Read.All`, `Files.ReadWrite.All`, `Sites.Read.All`, `offline_access`,
   `User.Read` (в новом приложении оно уже есть).
4. Нажмите **Add permissions**. В списке они все будут с типом *Delegated*.

## 5. В Tendrive

1. Проведите пальцем вниз, **Настройки → Ключи OAuth → OneDrive**. Вставьте Client ID и Value секрета,
   **Сохранить**.
2. **Добавить сервис → OneDrive**. File Manager не принимает источник, имя которого начинается с «OneDrive», поэтому
   Tendrive предлагает `MyOneDrive`. Нажмите **Добавить**.
3. Войдите с вашим аккаунтом Microsoft. Microsoft перечислит, что запрашивает *Tendrive*, а ваше приложение будет
   помечено как *unverified* (непроверенное): это ваше собственное приложение. Нажмите **Accept**.
4. Страница покажет **Signed in**. Вернитесь в Tendrive.

## Как поддерживать работу

Секрет перестаёт действовать по истечении выбранного срока (не больше 24 месяцев). Тогда вход завершается ошибкой
`AADSTS7000222`. Создайте новый секрет (шаг 3), сохраните его в Tendrive и выберите **Войти снова** на каждом
аккаунте OneDrive.

## Если что-то не работает

| Что вы видите | Что делать |
| --- | --- |
| `AADSTS7000215` (invalid client secret) | Вы скопировали Secret ID или лишь часть Value. Создайте новый секрет и скопируйте его **Value**. |
| `AADSTS50011` (redirect URI mismatch) | В разделе **Authentication** у платформы **Web** должен быть ровно `http://localhost:53682/`. |
| `AADSTS700025` (public client) | Адрес перенаправления добавлен в *Mobile and desktop applications*. Удалите его там и добавьте в **Web**, либо очистите секрет в Tendrive и сохраните только Client ID. |
| `userAudience` или *not enabled for consumers*, либо `AADSTS50020` | Выбранные типы аккаунтов исключают личные аккаунты. Сделайте новую регистрацию с вариантом из шага 2.4. |
| *Need admin approval* | Рабочий или учебный аккаунт, организация которого блокирует непроверенные приложения. Попросите администратора одобрить приложение или зарегистрируйте его в каталоге этой организации. |
| `AADSTS7000222` (секрет истёк) | См. выше *Как поддерживать работу*. |
