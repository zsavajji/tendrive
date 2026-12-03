# Dropbox

Застосунок реєструється в Dropbox App Console з вашим обліковим записом Dropbox. Це безкоштовно й для особистого
використання не потребує перевірки.

| | |
| --- | --- |
| **Де** | [dropbox.com/developers/apps](https://www.dropbox.com/developers/apps) |
| **Час** | близько 5 хвилин |
| **Адреса переспрямування** | `http://localhost:53682/` |
| **Allow public clients** | Allow |
| **Ви отримаєте** | App key і App secret, по 15 символів кожен |

## 1. Створіть застосунок

1. Відкрийте [dropbox.com/developers/apps/create](https://www.dropbox.com/developers/apps/create) і увійдіть у свій
   обліковий запис Dropbox.
2. **Choose an API:** **Scoped access** (в окремих версіях сторінки називається *Dropbox API*).
3. **Choose the type of access you need:** **Full Dropbox**. (*App folder* показав би Tendrive лише одну теку.)
4. **Name your app:** імена спільні для всього Dropbox, тож придумайте своє: `Tendrive-вашеім'я`. Якщо воно зайняте,
   додайте щось.
5. Позначте згоду, якщо її запросять, і торкніться **Create app**. Сторінка застосунку відкриється на вкладці
   **Settings**.

## 2. Дозволи

Відкрийте вкладку **Permissions** і позначте:

- `account_info.read`
- `files.metadata.write`
- `files.content.write`
- `files.content.read`
- `sharing.write`

Разом із ними Dropbox сам позначає `files.metadata.read` і `sharing.read`. Торкніться **Submit** унизу.

::: warning Перед входом
Dropbox надає ті дозволи, що були позначені на момент входу. Якщо ви зміните їх пізніше, виберіть
**Увійти знову** в обліковому записі в Tendrive.
:::

## 3. Адреса переспрямування, публічні клієнти та ключі

1. Поверніться на вкладку **Settings**, знайдіть **OAuth 2 → Redirect URIs**. Уведіть `http://localhost:53682/` і
   торкніться **Add**. Вона з'явиться у списку над полем.
2. У тому самому розділі **OAuth 2** установіть **Allow public clients** у значення **Allow**. Tendrive входить через
   PKCE, і цим керує цей перемикач: із **Disallow** Dropbox відмовляє у вході.
3. На тій самій вкладці **App key** — це Client ID. **App secret** — це Client secret: торкніться **Show**, щоб його
   побачити.

## 4. У Tendrive

1. Проведіть пальцем донизу, **Налаштування → Ключі OAuth → Dropbox**. Вставте App key і App secret, **Зберегти**.
2. **Додати сервіс → Dropbox**. File Manager не приймає джерело, ім'я якого починається з «Dropbox», тому Tendrive
   пропонує `MyDropbox`. Торкніться **Додати**.
3. Увійдіть у Dropbox. Він покаже назву вашого застосунку й те, що той запитує: торкніться **Allow**.
4. Сторінка покаже **Signed in**. Поверніться до Tendrive.

## Корисно знати

Новий застосунок має статус *development*: він допускає власника й до 500 користувачів, а ви тут один. Нічого не
закінчується; подавати заявку на production не потрібно.

## Якщо щось не працює

| Що ви бачите | Що робити |
| --- | --- |
| `Invalid redirect_uri` | У списку Redirect URIs має бути рівно `http://localhost:53682/`, з `http`, `localhost` і косою рискою в кінці. |
| Dropbox відмовляє у вході, а список Redirect URIs правильний | **OAuth 2 → Allow public clients** має бути **Allow** (крок 3). Змініть це, потім **Увійти знову**. |
| `invalid_client` або *Invalid client_id* | App key або секрет вставлено неправильно. Скопіюйте обидва заново з **Settings**. |
| Обліковий запис працює, але завантаження чи перейменування завершуються помилкою `missing_scope` | Якийсь дозвіл не було позначено або надіслано. Позначте список із кроку 2, **Submit**, потім **Увійти знову**. |
| Обліковий запис показує лише одну теку | Застосунок створено з доступом *App folder*. Створіть новий застосунок із **Full Dropbox**. |
