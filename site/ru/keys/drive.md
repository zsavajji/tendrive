# Google Drive

Приложение регистрируется в консоли Google Cloud с вашим аккаунтом Google, в режиме **Personal** от Google:
приложение только для вашего аккаунта. Это бесплатно, Google его не проверяет, а вход не истекает.

| | |
| --- | --- |
| **Где** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (консоль Google Cloud) |
| **Время** | около 5 минут |
| **Адрес перенаправления** | регистрировать ничего не нужно |
| **Вы получите** | Client ID, который заканчивается на `.apps.googleusercontent.com`, и Client secret, который начинается с `GOCSPX-` |

::: info Один аккаунт Google
Приложение Personal пускает только тот аккаунт Google, который его создал; любой другой получает отказ с
`client_user_mismatch`. Создайте его, войдя в тот аккаунт, чей Drive вы хотите видеть в Tendrive.
:::

## 1. Создайте приложение

1. Откройте [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal),
   стартовую страницу Google для режима Personal, и войдите в тот аккаунт Google, чей Drive вы хотите видеть в
   Tendrive. Если вы тут впервые, примите условия.
2. Заполните то, что она просит (название приложения `Tendrive`, ваш e-mail) и подтвердите. За один шаг она
   создаёт проект, настраивает приложение и создаёт клиент OAuth.
3. Сразу скопируйте показанные **Client ID** и **Client secret**: Google показывает секрет **только один раз**, а
   потом хранит лишь его последние четыре символа.

## 2. Включите Google Drive API

1. Откройте [страницу Google Drive API](https://console.cloud.google.com/apis/library/drive.googleapis.com).
2. Проверьте, что проект, названный вверху, это тот, который только что создал режим Personal (чтобы сменить
   проект, откройте выбор проекта).
3. Нажмите **Enable**. Страница сменится на описание API с кнопкой **Disable API**: это значит, что API включён.

## 3. В Tendrive

1. Проведите пальцем вниз, **Настройки → Ключи OAuth → Google Drive**. Вставьте Client ID и Client secret,
   **Сохранить**.
2. **Добавить сервис → Google Drive → Добавить**. Браузер откроет страницу входа Google.
3. Выберите аккаунт, который создал приложение.
4. Google перечислит, что запрашивает Tendrive: разрешите доступ к файлам Google Drive и нажмите **Continue**.
5. Страница покажет **Signed in**. Вернитесь в Tendrive: у аккаунта появятся **My Drive** и **Shared with me**.

::: tip Потеряли секрет?
Откройте [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients) в проекте приложения,
откройте клиент, нажмите **Add secret**, скопируйте новый секрет и сохраните его в Tendrive. Затем отключите и
удалите старый.
:::

## Если что-то не работает

| Что вы видите | Что делать |
| --- | --- |
| `client_user_mismatch` | Вы вошли другим аккаунтом Google, не тем, который создал приложение. При входе выберите тот аккаунт. |
| `invalid_client` | Client ID или секрет вставлен неверно, либо секрет удалён. Создайте новый секрет (подсказка выше). |
| `Google Drive API has not been used in project … or it is disabled` | API не включён в проекте приложения. Выполните шаг 2, выбрав этот проект. |
| Режим Personal не предлагается, или страница просит организацию | Аккаунт принадлежит организации Google Workspace, администратор которой ограничивает приложения. Спросите его или используйте личный аккаунт Google. |
