# SmartChef — фронтенд

Фронтенд SmartChef по дизайн-макету (шрифты Onest/Unbounded,
кремовый фон, зелёные pill-кнопки). Единственный фронтенд проекта —
прежняя копия `frontend-v2` переименована в `frontend`, старый вариант
удалён (доступен в истории git).

## Запуск

```bash
npm install
npm run dev      # http://localhost:5174, /api -> localhost:8080 (прокси Vite)
npm run build    # tsc + vite build
npm run lint     # oxlint
```

## Клиентская архитектура

```
src/
├── api/            HTTP-слой: client.ts (fetch + авто-refresh токена),
│                   auth.ts, users.ts — по модулю на группу эндпоинтов
├── store/          глобальное состояние: auth.ts (zustand) — статус
│                   сессии и текущий пользователь
├── types/          типы под контракт Go API (api.ts)
├── mocks/          mock-данные разделов без бэкенда + флаг USE_MOCKS
├── components/
│   ├── layout/         AppLayout (хедер + контент), Header (навигация)
│   ├── auth/           LoginForm, RegisterForm, VerifyCodeCard, ...
│   ├── profile/        FamilySizeField
│   ├── preferences/    RestrictionCard
│   ├── ProtectedRoute  guard: анонима -> /login
│   ├── AnonymousRoute  guard: вошедшего с /login -> /profile
│   └── MockNotice      плашка «Демо-данные» на страницах-заглушках
├── pages/          один файл на страницу (см. таблицу роутов ниже)
├── App.tsx         вся маршрутная таблица
├── main.tsx        входная точка
└── index.css       дизайн-токены + базовые классы (pg, hd, cd, bt, ch...)
```

### Скелет страниц и роут-компоненты

Две зоны роутинга (`App.tsx`):

1. **Публичная** — только авторизация. `/login` рендерится
   вне `AppLayout`, **без хедера**: это отдельная страница-лендинг с
   герой-секцией, табами Вход/Регистрация и вводом кода из письма.
   `AnonymousRoute` возвращает вошедшего пользователя обратно в приложение.
2. **Защищённая** — всё под `ProtectedRoute` + `AppLayout` (хедер с
   навигацией): профиль, предпочтения, кухня, рецепты, холодильник,
   каталог, корзина.

| Путь           | Компонент       | Зона     | Данные            |
| -------------- | --------------- | -------- | ----------------- |
| `/login`       | LoginPage       | public   | API `/auth/*`     |
| `/profile`     | ProfilePage     | private  | API `/users/:id`  |
| `/preferences` | PreferencesPage | private  | API restrictions  |
| `/kitchen`     | KitchenPage     | private  | mock              |
| `/recipes`     | RecipesPage     | private  | mock              |
| `/fridge`      | FridgePage      | private  | mock              |
| `/catalog`     | CatalogPage     | private  | mock              |
| `/cart`        | CartPage        | private  | mock              |
| `*`            | NotFoundPage    | public   | —                 |

404 — отдельная страница без хедера: код, пояснение, ссылка «На главную».

### Заглушки с mock-данными

Разделы, у которых ещё нет эндпоинтов, рендерят полный UI из
`src/mocks` и помечены жёлтой плашкой «Демо-данные». Условие
переключения — константа `USE_MOCKS` и асинхронные загрузчики:

```ts
// src/mocks/index.ts
export const USE_MOCKS = true

export function loadRecipes(): Promise<Recipe[]> {
  if (USE_MOCKS) return delay(recipes)
  // здесь появится GET /api/v1/recipes
  return Promise.resolve([])
}
```

Страницы написаны под реальный UX (загрузка → данные), поэтому замена
мока на API — это правка одного загрузчика, страница не меняется.

## Авторизация

Вход/регистрация/код подтверждения — на `/login` (табы внутри карточки).
access-токен — только в памяти (XSS), сессия после F5 восстанавливается
refresh-cookie (`POST /api/v1/auth/refresh`). Подробности: `src/api/client.ts`.

## Что ждёт бэкенд

- `name` у User и `PATCH /users/:id` — сохранение профиля
- DELETE ограничений — удаление чипов в «Предпочтениях»
- тип `favorite` — группа «Любимые» вместо «Диеты»
- эндпоинты recipes / inventory / catalog / cart — снятие `USE_MOCKS`
