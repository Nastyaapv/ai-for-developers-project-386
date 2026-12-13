# Контрактная цепочка: фактические команды

Исследование по тикету #4 (wayfinder). Ветка `research/contract-chain` от `main` (`3e144a9`).
Все утверждения ниже проверены запуском команд в этом репозитории 2026-12-13; версии
инструментов — из `mise.toml` и lock-файлов.

Место для отчёта выбрано `docs/research/` — такой папки в репозитории ещё не было; рядом
живут `docs/adr/` и `docs/agents/`, поэтому `docs/research/` продолжает ту же схему
«документация в `docs/`».

## Короткий ответ

Цепочка ровно такая, как описана в `README.md` и `AGENTS.md`, и она работает:

```
contract/main.tsp  --(mise run contract / npx tsp compile .)-->  openapi/openapi.yaml
                                  |
              +-------------------+--------------------+
              |                                        |
   (mise run gen:backend)                    (mise run gen:frontend)
   go tool oapi-codegen                     npm run gen (@hey-api/openapi-ts)
              |                                        |
 backend/internal/httpapi/api.gen.go        frontend/src/client/**
```

- Единственная команда, которая нужна тикету: **`mise run gen`** после правки
  `contract/main.tsp`, затем **`mise run check`** перед коммитом.
- `mise run check` сначала запускает `check:generated`, а тот внутри себя делает
  `mise run gen` и падает на `git diff --exit-code`, если закоммиченные артефакты
  не совпадают с контрактом (`mise.toml:80-85`).
- Оба прогона сейчас зелёные: `mise run gen` не оставляет диффа, `mise run check`
  проходит полностью (линтеры, типы, тесты, сборка).
- Новый эндпоинт добавляется **только** правкой `contract/main.tsp`; маршрут, строгий
  интерфейс сервера и клиентский SDK генерируются. Руками правится один файл —
  `backend/internal/httpapi/server.go` (реализация метода) и, при необходимости,
  React-страница.

## Команды и что они фактически делают

| Команда | Что запускает | Наблюдаемый результат |
| --- | --- | --- |
| `mise run setup` | `deps` → `gen` → `hk install --mise` (`mise.toml:17-22`) | ставит npm/go-зависимости, генерирует код, включает git-хуки |
| `mise run contract` | `npx tsp compile .` в `contract/` (`mise.toml:49-52`) | `TypeSpec compiler v1.18.1`, пишет `openapi/openapi.yaml` |
| `mise run gen` | `contract`, затем параллельно `gen:backend` и `gen:frontend` (`mise.toml:54-70`) | OpenAPI + Go + TS SDK; на чистом дереве диффа нет |
| `mise run gen:backend` | `go tool oapi-codegen -config oapi-codegen.yaml ../openapi/openapi.yaml` (`mise.toml:61-64`) | `backend/internal/httpapi/api.gen.go` |
| `mise run gen:frontend` | `npm run gen` → `openapi-ts` (`mise.toml:66-69`, `frontend/package.json:10`) | `frontend/src/client/**` (14 файлов) |
| `mise run check:generated` | `gen` + `git diff --exit-code -- openapi backend/internal/httpapi frontend/src/client` (`mise.toml:80-85`) | 0 при совпадении, 1 при расхождении |
| `mise run check` | `check:generated`, затем параллельно `lint`, `typecheck`, `test`, `build` (`mise.toml:73-78`) | полный зелёный прогон |
| `mise run dev` / `mise run stop` | daemons `backend` (`:8080`) и `frontend` (`:5173`) (`mise.toml:139-165`) | нужны для ручной проверки UI |

Фактический прогон (сокращённо):

```
$ mise run gen
[contract] $ npx tsp compile .
TypeSpec compiler v1.18.1
✔ Compiling
✔ @typespec/openapi3 10ms ../openapi/
[gen:backend] $ go tool oapi-codegen -config oapi-codegen.yaml ../openapi/openapi.yaml
[gen:frontend] $ npm run gen
✓ ./src/client · 4 files
$ git status --porcelain      # пусто
```

```
$ mise run check
[check:generated] $ git diff --exit-code -- openapi backend/internal/httpapi frontend/src/client
[typecheck] $ npm run typecheck      → tsc -b, без ошибок
[lint:backend] $ golangci-lint run ./...  → без замечаний
[test:backend] $ go test ./...       → ok internal/httpapi
[build:backend] $ go build ./...
[lint:frontend] $ npm run lint && npm run format:check → 0 issues, All matched files use Prettier
[test:frontend] $ npm test           → 3 passed
[build:frontend] $ npm run build     → vite build ok
```

Замечание по устройству `mise run check`: записи вида `{ tasks = [...] }` выполняются
**параллельно** — в выводе задачи перемешаны (`mise.toml:75-78`, `87-89`, `106-111`).
`check:generated` стоит отдельным первым элементом и потому идёт до остальных: он
перегенерирует файлы, и параллельный `typecheck`/`build` мог бы читать их в момент записи.

## Что именно генерируется

Конфигурация:

- `contract/tspconfig.yaml` — эмиттер `@typespec/openapi3`, `emitter-output-dir: "{project-root}/../openapi"`, `output-file: "openapi.yaml"`.
- `backend/oapi-codegen.yaml` — `package: httpapi`, `models: true`, `std-http-server: true`, `strict-server: true`, `output: internal/httpapi/api.gen.go`. Версия инструмента зафиксирована tool-директивой в `backend/go.mod` (`github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen`, v2.9.0).
- `frontend/openapi-ts.config.ts` — `input: '../openapi/openapi.yaml'`, `output: { path: 'src/client' }`, плагин `@hey-api/client-fetch`, `postProcess: ['prettier']`.

Артефакты (все коммитятся):

| Файл(ы) | Кто создаёт |
| --- | --- |
| `openapi/openapi.yaml` | TypeSpec |
| `backend/internal/httpapi/api.gen.go` | oapi-codegen (единственный файл; модели, `ServerInterface`, `StrictServerInterface`, роутер `Handler`, типы ответов) |
| `frontend/src/client/index.ts`, `sdk.gen.ts`, `types.gen.ts`, `client.gen.ts` | openapi-ts |
| `frontend/src/client/client/*.gen.ts` (4) и `frontend/src/client/core/*.gen.ts` (8) | openapi-ts (рантайм клиента, перегенерируется, но по сути стабилен) |

`openapi/openapi.yaml` не содержит блока `servers`, поэтому SDK вызывает относительные URL —
на клиенте базовый адрес не задан (`frontend/src/client/client.gen.ts`).

Правила именования, проверенные экспериментом (см. ниже): `operationId` в camelCase даёт
Go-метод в PascalCase, TS-функцию в camelCase и типы `<Op>Data` / `<Op>Responses`;
модель TypeSpec сохраняет имя в Go и TS.

## Как добавить новый эндпоинт

1. Описать модель и операцию в `contract/main.tsp` внутри `namespace CalendarApi`.
2. `mise run gen`.
3. Реализовать метод в `backend/internal/httpapi/server.go` — компилятор заставит:
   там стоит `var _ StrictServerInterface = (*Server)(nil)` (`server.go:12`).
4. При необходимости вызвать сгенерированную функцию SDK на React-странице.
5. `mise run check`.

Регистрировать маршрут руками не нужно: строка вида
`m.HandleFunc(http.MethodGet+" "+options.BaseURL+"/event-types", wrapper.ListEventTypes)`
появляется в `api.gen.go` автоматически (в текущем файле аналог — `/health`, `api.gen.go:190`).

### Проверочный эксперимент: срез «список типов встреч»

В `contract/main.tsp` временно добавлено:

```tsp
/** Тип встречи — шаблон звонка с названием, описанием и длительностью. */
model EventType {
  id: string;
  name: string;
  description: string;
  durationMinutes: int32;
}

/** Список доступных типов встреч. */
@route("/event-types")
@get
op listEventTypes(): EventType[];
```

После `mise run gen` (дифф затем откатан, в репозиторий не попал) получено:

- `openapi/openapi.yaml`: `paths./event-types.get.operationId: listEventTypes`, ответ 200 — `array of $ref EventType`, схема `EventType` с `required: [id, name, description, durationMinutes]`.
- `backend/internal/httpapi/api.gen.go`:
  - `type EventType struct { Id string; Name string; Description string; DurationMinutes int32 }`
  - `type ListEventTypesRequestObject struct{}`
  - `type ListEventTypes200JSONResponse []EventType`
  - метод в `StrictServerInterface`: `ListEventTypes(ctx context.Context, request ListEventTypesRequestObject) (ListEventTypesResponseObject, error)`
  - маршрут `GET /event-types` в сгенерированном `Handler`.
- `frontend/src/client/sdk.gen.ts`: `export const listEventTypes = <ThrowOnError ...>(options?: Options<ListEventTypesData, ThrowOnError>) => ...` c `url: '/event-types'`; в `types.gen.ts` — `EventType`, `ListEventTypesData`, `ListEventTypesResponses`, `ListEventTypesResponse`; всё реэкспортировано из `frontend/src/client/index.ts`.

Проверка жёсткости контракта: пока метод не реализован, `go -C backend build ./...` падает

```
internal/httpapi/server.go:12:31: cannot use (*Server)(nil) ... *Server does not implement StrictServerInterface (missing method ListEventTypes)
internal/httpapi/server.go:26:34: cannot use New() ... in argument to NewStrictHandler (missing method ListEventTypes)
```

Это и есть механизм, который не даёт забыть обработчик.

## Как `check:generated` ловит расхождение — и чего не ловит

Задача (`mise.toml:80-85`):

```toml
[tasks."check:generated"]
run = [
  { task = "gen" },
  "git diff --exit-code -- openapi backend/internal/httpapi frontend/src/client",
]
```

- **Ловит**: контракт изменён и закоммичен, а сгенерированные артефакты — нет. Проверено:
  добавление одной операции в `contract/main.tsp` без перегенерации → `git diff --stat`
  показывает 6 файлов, задача завершается с кодом 1 (`[check:generated] ERROR task failed`).
- **Не ловит**: ручную правку сгенерированных файлов. `gen` выполняется первым и просто
  перезаписывает файл; дифф после этого чистый. Проверено: строка-маркер, дописанная в
  `frontend/src/client/sdk.gen.ts`, исчезла после `mise run check:generated`, код выхода 0.
  То есть защита — от забытой перегенерации, а не от редактирования «руками».
- Диффятся только три пути: `openapi`, `backend/internal/httpapi`, `frontend/src/client`.
  Если генератор начнёт писать куда-то ещё, это не будет замечено.
- `git diff` не видит незакоммиченных новых файлов (`git diff` без `--cached`/`ls-files`),
  но `gen` пишет в уже отслеживаемые пути, так что на практике это не проявляется.

## Точный путь приёмки среза «список типов встреч»

Минимальный вертикальный срез, который проходит `mise run check`:

1. **Контракт** — `contract/main.tsp`: модель `EventType` и операция
   `@route("/event-types") @get op listEventTypes(): EventType[];`. Словарь — из
   `GLOSSARY.md` («Тип встречи», `booking`).
2. **Генерация** — `mise run gen`. В дифф должны попасть ровно:
   `openapi/openapi.yaml`, `backend/internal/httpapi/api.gen.go`,
   `frontend/src/client/{sdk.gen.ts,types.gen.ts,index.ts}` (остальные файлы клиента
   обычно не меняются). Коммитить их нужно вместе с контрактом.
3. **Бэкенд** — `backend/internal/httpapi/server.go`: метод
   `func (s *Server) ListEventTypes(_ context.Context, _ ListEventTypesRequestObject) (ListEventTypesResponseObject, error)`,
   возвращающий `ListEventTypes200JSONResponse` (это именованный тип среза
   `[]EventType`, поэтому литерал — `ListEventTypes200JSONResponse{...}` или приведение
   `ListEventTypes200JSONResponse(items)`). Хранилища в проекте нет — на этом срезе
   допустим захардкоженный список.
4. **Тест бэкенда** — `backend/internal/httpapi/server_test.go` по образцу
   `TestGetHealth`: `httptest.NewRequestWithContext`, `NewHandler()`, проверка кода,
   `Content-Type: application/json` и декодирование в `[]EventType`.
5. **Фронтенд** — вызвать `listEventTypes()` из `../client` на странице
   `frontend/src/pages/BookingPage.tsx` (маршрут `/booking`, `frontend/src/routes.ts`) и
   отрисовать список через Mantine. Заглушка «страница появится на следующем шаге»
   в `BookingPage.tsx` при этом заменяется.
6. **Тест фронтенда** — `frontend/src/App.test.tsx` (Vitest + Testing Library, jsdom).
   В `frontend/src/test/setup.ts` уже задан `client.setConfig({ baseUrl: 'http://localhost:8080' })`,
   моки `matchMedia`/`ResizeObserver` — значит запрос нужно замокать (`vi.mock('../client')`
   или MSW; MSW в зависимостях нет).
7. **Проверка** — `mise run check` (включая `check:generated`), затем коммит
   Conventional Commits, e.g. `feat(booking): list event types fetched from the API`.

### Ловушка, которая сломает шаг 5 в `mise run dev`

`frontend/vite.config.ts:10-13` проксирует на бэкенд **только** `/health`:

```ts
proxy: {
  // В разработке фронтенд и бэкенд живут на одном origin через прокси Vite.
  '/health': 'http://localhost:8080',
},
```

Запрос `listEventTypes()` на `/event-types` уйдёт на dev-сервер Vite и вернёт
`index.html` → ошибка парсинга JSON. Для среза нужно добавить в прокси `'/event-types'`
(файл не генерируется, правится руками) — либо сразу перейти на общий префикс `/api`.
В тестах jsdom это не проявляется: там `baseUrl` абсолютный.

## Пробелы (не исправлялись)

- **Браузерных E2E нет вообще**: ни Playwright, ни Cypress, ни Puppeteer — ни в
  `frontend/package.json`, ни в `mise.toml`, ни в CI. Верхняя граница проверки UI —
  Vitest + jsdom (`frontend/src/App.test.tsx`, 3 теста).
- **Нет тестов на уровне HTTP-контракта**: единственный бэкенд-тест гоняет запрос через
  сгенерированный `Handler`, но валидации OpenAPI-схемы (спекой) нет; `openapi/openapi.yaml`
  никак не линтится, кроме компиляции TypeSpec.
- **`check:generated` не входит в git-хуки**: `hk.pkl` содержит только
  trailing-whitespace, newlines, golangci-lint, oxlint, prettier, typecheck и тесты.
  Расхождение контракта и артефактов ловится лишь на `mise run check`/CI, то есть уже
  после коммита.
- **Расхождение в линтинге сгенерированного Go**: `hk.pkl` исключает
  `backend/internal/httpapi/api.gen.go` из golangci-lint, а `mise run lint:backend`
  (`golangci-lint run ./...`) его линтит; сейчас проходит, но поведение разное.
- **CI минимален**: `.github/workflows/check.yml` — один job на `push` (без `pull_request`),
  `mise-action@v5` → `mise run setup` → `mise run check`. Плюс `hexlet-check.yml`
  (автогенерированный, править нельзя). Нет матрицы версий, кэша, отчёта о покрытии,
  e2e-job, публикации артефактов. Вопросы CI/release — тикет #12, тестовые границы — #11.
- **Нет отдельных задач на подмножества тестов**: `mise run test` — это только
  `test:backend` + `test:frontend`; задачи `test:e2e`, `test:integration`,
  `test:contract` отсутствуют, как и мок-сервер.
- **Нет проверки форматирования TypeSpec** (`tsp format --check`) и вообще линта контракта.
- **Прокси Vite перечисляет маршруты поимённо** — каждый новый эндпоинт требует правки
  `frontend/vite.config.ts`; это единственная ручная связка «бэкенд ↔ фронтенд» в dev.
- **Нет `servers` в OpenAPI и нет конфигурации `baseUrl` в браузере** — при выносе
  фронтенда на отдельный origin/SDK понадобится явная настройка клиента.
- **Нет БД/слоя данных**: срез «список типов встреч» будет отдавать захардкоженные данные;
  хранилище и сид — тикеты #7 и #13.

## Блокеры

Блокеров для самого первого вертикального тикета нет: цепочка воспроизводится, `gen` и
`check` зелёные. Единственная обязательная ручная правка вне контракта — добавление
`'/event-types'` в `frontend/vite.config.ts`, иначе dev-страница не получит данные
(в CI и Vitest это не всплывёт, потому что там нет реального прокси и jsdom ходит на
абсолютный `baseUrl`).
