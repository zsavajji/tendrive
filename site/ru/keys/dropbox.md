# Dropbox

Приложение регистрируется в Dropbox App Console с вашим аккаунтом Dropbox. Это бесплатно и для личного
использования не требует проверки.

| | |
| --- | --- |
| **Где** | [dropbox.com/developers/apps](https://www.dropbox.com/developers/apps) |
| **Время** | около 5 минут |
| **Адрес перенаправления** | `http://localhost:53682/` |
| **Allow public clients** | Allow |
| **Вы получите** | App key и App secret, по 15 символов каждый |

## 1. Создайте приложение

1. Откройте [dropbox.com/developers/apps/create](https://www.dropbox.com/developers/apps/create) и войдите в свой
   аккаунт Dropbox.
2. **Choose an API:** **Scoped access** (в некоторых версиях страницы называется *Dropbox API*).
3. **Choose the type of access you need:** **Full Dropbox**. (*App folder* показал бы Tendrive только одну папку.)
4. **Name your app:** имена общие для всего Dropbox, поэтому придумайте своё: `Tendrive-вашеимя`. Если оно занято,
   добавьте что-нибудь.
5. Отметьте согласие, если его запросят, и нажмите **Create app**. Страница приложения откроется на вкладке
   **Settings**.

## 2. Разрешения

Откройте вкладку **Permissions** и отметьте:

- `account_info.read`
- `files.metadata.write`
- `files.content.write`
- `files.content.read`
- `sharing.write`

Вместе с ними Dropbox сам отмечает `files.metadata.read` и `sharing.read`. Нажмите **Submit** внизу.

::: warning Перед входом
Dropbox выдаёт те разрешения, которые были отмечены в момент входа. Если вы измените их позже, выберите
**Войти снова** на аккаунте в Tendrive.
:::

## 3. Адрес перенаправления, публичные клиенты и ключи

1. Вернитесь на вкладку **Settings**, найдите **OAuth 2 → Redirect URIs**. Введите `http://localhost:53682/` и
   нажмите **Add**. Он появится в списке над полем.
2. В том же разделе **OAuth 2** установите **Allow public clients** в значение **Allow**. Tendrive входит через PKCE,
   и этим управляет данный переключатель: при **Disallow** Dropbox отказывает во входе.
3. На той же вкладке **App key** — это Client ID. **App secret** — это Client secret: нажмите **Show**, чтобы
   увидеть его.

## 4. В Tendrive

1. Проведите пальцем вниз, **Настройки → Ключи OAuth → Dropbox**. Вставьте App key и App secret, **Сохранить**.
2. **Добавить сервис → Dropbox**. File Manager не принимает источник, имя которого начинается с «Dropbox», поэтому
   Tendrive предлагает `MyDropbox`. Нажмите **Добавить**.
3. Войдите в Dropbox. Он покажет название вашего приложения и то, что оно запрашивает: нажмите **Allow**.
4. Страница покажет **Signed in**. Вернитесь в Tendrive.

## Полезно знать

Новое приложение имеет статус *development*: он допускает владельца и до 500 пользователей, а вы здесь один.
Ничего не истекает; подавать заявку на production не нужно.

## Если что-то не работает

| Что вы видите | Что делать |
| --- | --- |
| `Invalid redirect_uri` | В списке Redirect URIs должен быть ровно `http://localhost:53682/`, с `http`, `localhost` и косой чертой в конце. |
| Dropbox отказывает во входе, а список Redirect URIs верный | **OAuth 2 → Allow public clients** должно быть **Allow** (шаг 3). Измените это, затем **Войти снова**. |
| `invalid_client` или *Invalid client_id* | App key или секрет вставлен неверно. Скопируйте оба заново из **Settings**. |
| Аккаунт работает, но загрузка или переименование завершаются ошибкой `missing_scope` | Какое-то разрешение не было отмечено или отправлено. Отметьте список из шага 2, **Submit**, затем **Войти снова**. |
| Аккаунт показывает только одну папку | Приложение создано с доступом *App folder*. Создайте новое приложение с **Full Dropbox**. |
