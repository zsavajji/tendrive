# Yandex Disk

Застосунок реєструється в Yandex OAuth з вашим обліковим записом Yandex. Це безкоштовно й не потребує перевірки.

| | |
| --- | --- |
| **Де** | [oauth.yandex.com](https://oauth.yandex.com/) |
| **Час** | близько 5 хвилин |
| **Адреса переспрямування** | `http://127.0.0.1:53682/` |
| **Ви отримаєте** | ClientID і Client secret, по 32 символи кожен |

Консоль Yandex російською, тому нижче спершу російські назви, а в дужках англійські.

## 1. Створіть застосунок

1. Відкрийте [oauth.yandex.com/client/new](https://oauth.yandex.com/client/new) і увійдіть в обліковий запис Yandex,
   на якому є ваш Диск.
2. **Название сервиса** (*Service name*): `Tendrive`. (Іконка необов'язкова.)
3. **Платформы** (*Platforms*): позначте **Веб-сервисы** (*Web services*). У **Redirect URI** уведіть
   `http://127.0.0.1:53682/`. (Запропонований варіант *URL for debugging* не використовуйте.)
4. **Доступ к данным** (*Data access*): знайдіть **Яндекс.Диск REST API** (*Yandex.Disk REST API*) і позначте:
   - **Чтение всего Диска** (*Read all of Yandex Disk*, `cloud_api:disk.read`)
   - **Запись в любом месте на Диске** (*Write anywhere on Yandex Disk*, `cloud_api:disk.write`)
   - **Доступ к информации о Диске** (*Access information about Yandex Disk*, `cloud_api:disk.info`)

   Не лише *Доступ к папке приложения на Диске* (*Access to app folder*): тоді Tendrive побачить тільки одну теку.
5. **Почта для связи** (*Email for communication*): ваша адреса.
6. Торкніться **Создать приложение** (*Create app*).

## 2. Ключі

На сторінці застосунку показано **ClientID** (це Client ID) і **Client secret**. Щоб побачити їх знову, зайдіть на
[oauth.yandex.com](https://oauth.yandex.com/).

## 3. У Tendrive

1. Проведіть пальцем донизу, **Налаштування → Ключі OAuth → Yandex Disk**. Вставте ClientID і Client secret,
   **Зберегти**.
2. **Додати сервіс → Yandex Disk → Додати**.
3. Увійдіть у Yandex. Він покаже назву вашого застосунку й запитуваний доступ: торкніться **Разрешить** (*Allow*).
4. Сторінка покаже **Signed in**. Поверніться до Tendrive.

## Якщо щось не працює

| Що ви бачите | Що робити |
| --- | --- |
| `redirect_uri does not match` або *invalid redirect_uri* | Змініть застосунок на [oauth.yandex.com](https://oauth.yandex.com/): **Redirect URI** має бути рівно `http://127.0.0.1:53682/`. |
| `invalid_client` | ClientID або секрет вставлено неправильно. Скопіюйте їх заново зі сторінки застосунку. |
| Кожна тека відповідає *403 Forbidden* | Було позначено лише *Доступ к папке приложения на Диске*. Змініть застосунок, позначте три дозволи з кроку 1.4, потім **Увійти знову**. |
