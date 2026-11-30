# Yandex Disk

Приложение регистрируется в Yandex OAuth с вашим аккаунтом Яндекса. Это бесплатно и не требует проверки.

| | |
| --- | --- |
| **Где** | [oauth.yandex.com](https://oauth.yandex.com/) |
| **Время** | около 5 минут |
| **Адрес перенаправления** | `http://127.0.0.1:53682/` |
| **Вы получите** | ClientID и Client secret, по 32 символа каждый |

## 1. Создайте приложение

1. Откройте [oauth.yandex.com/client/new](https://oauth.yandex.com/client/new) и войдите в аккаунт Яндекса, на
   котором находится ваш Диск.
2. **Название сервиса** (*Service name*): `Tendrive`. (Иконка необязательна.)
3. **Платформы** (*Platforms*): отметьте **Веб-сервисы** (*Web services*). В **Redirect URI** введите
   `http://127.0.0.1:53682/`. (Предложенный вариант *URL for debugging* не используйте.)
4. **Доступ к данным** (*Data access*): найдите **Яндекс.Диск REST API** (*Yandex.Disk REST API*) и отметьте:
   - **Чтение всего Диска** (*Read all of Yandex Disk*, `cloud_api:disk.read`)
   - **Запись в любом месте на Диске** (*Write anywhere on Yandex Disk*, `cloud_api:disk.write`)
   - **Доступ к информации о Диске** (*Access information about Yandex Disk*, `cloud_api:disk.info`)

   Не только *Доступ к папке приложения на Диске* (*Access to app folder*): тогда Tendrive увидит лишь одну папку.
5. **Почта для связи** (*Email for communication*): ваш адрес.
6. Нажмите **Создать приложение** (*Create app*).

## 2. Ключи

На странице приложения показаны **ClientID** (это Client ID) и **Client secret**. Чтобы увидеть их снова, зайдите на
[oauth.yandex.com](https://oauth.yandex.com/).

## 3. В Tendrive

1. Проведите пальцем вниз, **Настройки → Ключи OAuth → Yandex Disk**. Вставьте ClientID и Client secret,
   **Сохранить**.
2. **Добавить сервис → Yandex Disk → Добавить**.
3. Войдите в Яндекс. Он покажет название вашего приложения и запрашиваемый доступ: нажмите **Разрешить** (*Allow*).
4. Страница покажет **Signed in**. Вернитесь в Tendrive.

## Если что-то не работает

| Что вы видите | Что делать |
| --- | --- |
| `redirect_uri does not match` или *invalid redirect_uri* | Измените приложение на [oauth.yandex.com](https://oauth.yandex.com/): **Redirect URI** должен быть ровно `http://127.0.0.1:53682/`. |
| `invalid_client` | ClientID или секрет вставлен неверно. Скопируйте их заново со страницы приложения. |
| Каждая папка отвечает *403 Forbidden* | Было отмечено только *Доступ к папке приложения на Диске*. Измените приложение, отметьте три разрешения из шага 1.4, затем **Войти снова**. |
