# Box

Застосунок реєструється в Box Developer Console з вашим обліковим записом Box. Це безкоштовно.

| | |
| --- | --- |
| **Де** | [app.box.com/developers/console](https://app.box.com/developers/console) |
| **Час** | близько 5 хвилин |
| **Адреса переспрямування** | `http://127.0.0.1:53682/` |
| **Ви отримаєте** | Client ID і Client Secret, по 32 символи кожен |

## 1. Створіть застосунок

1. Відкрийте [Developer Console](https://app.box.com/developers/console) і увійдіть у свій обліковий запис Box. Під час
   першого візиту можуть попросити прийняти умови для розробників.
2. Торкніться **Create New App** (або **New App**, або **My Apps → Create New App**, залежно від версії консолі).
3. Тип застосунку: **Custom App** (у нових консолях він називається **User**).
4. **App name:** `Tendrive`. Якщо запитають **Purpose**, виберіть **Automation**. **Next**.
5. **Authentication method:** **User Authentication (OAuth 2.0)**. Не *Server Authentication* (JWT або Client
   Credentials): вони не дають постійного входу, а цей вибір потім не можна змінити.
6. Торкніться **Create App**. Застосунок відкриється на вкладці **Configuration**.

## 2. Налаштуйте його

На вкладці **Configuration**:

1. **OAuth 2.0 Credentials:** **Client ID** уже показано; щоб побачити **Client Secret**, торкніться
   **Fetch Client Secret** (або кнопки копіювання поруч). Збережіть обидва значення.
2. **OAuth 2.0 Redirect URI:** `http://127.0.0.1:53682/`. Для цієї адреси дозволено простий `http`; залиште косу
   риску в кінці й залиште лише цей один URI.
3. **Application Scopes:** позначте **Read all files and folders stored in Box** і
   **Write all files and folders stored in Box**.
4. Торкніться **Save Changes** угорі праворуч.

## 3. У Tendrive

1. Проведіть пальцем донизу, **Налаштування → Ключі OAuth → Box**. Вставте Client ID і Client Secret, **Зберегти**.
2. **Додати сервіс → Box**. File Manager не приймає джерело, ім'я якого починається з «Box», тому Tendrive пропонує
   `MyBox`. Торкніться **Додати**.
3. Увійдіть у Box. Він попросить **Grant access to Box**: торкніться цього.
4. Сторінка покаже **Signed in**. Поверніться до Tendrive.

## Якщо щось не працює

| Що ви бачите | Що робити |
| --- | --- |
| `redirect_uri_mismatch` або `insecure_redirect_uri` | Redirect URI має бути рівно `http://127.0.0.1:53682/`: не `https`, не `localhost`. Виправте його й торкніться **Save Changes**. |
| `redirect_uri_missing` | Налаштовано більше ніж один redirect URI. Залиште лише `http://127.0.0.1:53682/`. |
| `invalid_client` | Client ID або секрет вставлено неправильно. Скопіюйте їх заново з **Configuration**. |
| *This app is not authorized by your enterprise* | Корпоративний обліковий запис Box, адміністратор якого обмежує застосунки. Попросіть його ввімкнути застосунок в Admin Console. |
| Завантаження файлів завершується помилкою дозволів | **Write all files and folders** не було позначено або збережено. Позначте, **Save Changes**, потім **Увійти знову**. |
