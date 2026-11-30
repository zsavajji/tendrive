# Box

Приложение регистрируется в Box Developer Console с вашим аккаунтом Box. Это бесплатно.

| | |
| --- | --- |
| **Где** | [app.box.com/developers/console](https://app.box.com/developers/console) |
| **Время** | около 5 минут |
| **Адрес перенаправления** | `http://127.0.0.1:53682/` |
| **Вы получите** | Client ID и Client Secret, по 32 символа каждый |

## 1. Создайте приложение

1. Откройте [Developer Console](https://app.box.com/developers/console) и войдите в свой аккаунт Box. При первом
   визите могут попросить принять условия для разработчиков.
2. Нажмите **Create New App** (или **New App**, или **My Apps → Create New App**, в зависимости от версии
   консоли).
3. Тип приложения: **Custom App** (в новых консолях он называется **User**).
4. **App name:** `Tendrive`. Если спросят **Purpose**, выберите **Automation**. **Next**.
5. **Authentication method:** **User Authentication (OAuth 2.0)**. Не *Server Authentication* (JWT или Client
   Credentials): они не дают постоянного входа, а этот выбор потом нельзя изменить.
6. Нажмите **Create App**. Приложение откроется на вкладке **Configuration**.

## 2. Настройте его

На вкладке **Configuration**:

1. **OAuth 2.0 Credentials:** **Client ID** уже показан; чтобы увидеть **Client Secret**, нажмите
   **Fetch Client Secret** (или кнопку копирования рядом). Сохраните оба значения.
2. **OAuth 2.0 Redirect URI:** `http://127.0.0.1:53682/`. Для этого адреса допускается простой `http`; оставьте
   косую черту в конце и оставьте только этот один URI.
3. **Application Scopes:** отметьте **Read all files and folders stored in Box** и
   **Write all files and folders stored in Box**.
4. Нажмите **Save Changes** в правом верхнем углу.

## 3. В Tendrive

1. Проведите пальцем вниз, **Настройки → Ключи OAuth → Box**. Вставьте Client ID и Client Secret, **Сохранить**.
2. **Добавить сервис → Box**. File Manager не принимает источник, имя которого начинается с «Box», поэтому Tendrive
   предлагает `MyBox`. Нажмите **Добавить**.
3. Войдите в Box. Он попросит **Grant access to Box**: нажмите на это.
4. Страница покажет **Signed in**. Вернитесь в Tendrive.

## Если что-то не работает

| Что вы видите | Что делать |
| --- | --- |
| `redirect_uri_mismatch` или `insecure_redirect_uri` | Redirect URI должен быть ровно `http://127.0.0.1:53682/`: не `https`, не `localhost`. Исправьте его и нажмите **Save Changes**. |
| `redirect_uri_missing` | Настроено больше одного redirect URI. Оставьте только `http://127.0.0.1:53682/`. |
| `invalid_client` | Client ID или секрет вставлен неверно. Скопируйте их заново из **Configuration**. |
| *This app is not authorized by your enterprise* | Корпоративный аккаунт Box, администратор которого ограничивает приложения. Попросите его включить приложение в Admin Console. |
| Загрузка файлов завершается ошибкой разрешений | **Write all files and folders** не было отмечено или сохранено. Отметьте, **Save Changes**, затем **Войти снова**. |
