# Календарь звонков

[![hexlet-check](https://github.com/Nastyaapv/ai-for-developers-project-386/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/Nastyaapv/ai-for-developers-project-386/actions)

Сервис для бронирования календаря. Учебный проект Хекслета: https://ru.hexlet.io/programs/ai-for-developers

## Стек

- **Контракт:** TypeSpec → OpenAPI 3.0 (`contract/` → `openapi/openapi.yaml`)
- **Бэкенд:** Go 1.27, `net/http`, сервер сгенерирован oapi-codegen (strict server)
- **Фронтенд:** TypeScript, React, Vite, Mantine; клиентский SDK сгенерирован `@hey-api/openapi-ts`
- **Тесты:** `go test`, Vitest и Playwright (браузерный E2E)
- **Линтеры:** golangci-lint, oxlint, Prettier
- **Окружение и задачи:** mise (версии, задачи, daemons, хуки), git-хуки — hk

## Установка

Нужен только [mise](https://mise.jdx.dev/). Он поставит Go, Node.js, линтеры и остальные инструменты нужных версий.

```bash
git clone https://github.com/Nastyaapv/ai-for-developers-project-386.git
cd ai-for-developers-project-386
mise run setup
```

`mise run setup` ставит зависимости, генерирует код из контракта и включает git-хуки.

## Использование

```bash
mise run dev
```

- Фронтенд: http://localhost:5173
- Бэкенд: http://localhost:8080/health

Vite проксирует `/api` и `/health` на бэкенд, поэтому фронтенд и API живут на одном origin.
Остановить фоновые процессы: `mise run stop`.

## Деплой

Публичная версия: **https://calendar-bookings-386.onrender.com**

Сервис развёрнут в Render как Web Service на бесплатном плане (Docker, сборка из `Dockerfile`, ветка `feat-docker-deploy`). Первый запрос после простоя может занять до ~50 секунд: бесплатный инстанс засыпает без трафика.

Один контейнер отдаёт и фронтенд, и API:

- образ собирается в несколько стадий: Node собирает `frontend/dist`, Go — бинарник сервера, в рантайме остаются только бинарник, статика и `ca-certificates`;
- сервер слушает порт из переменной `PORT` (по умолчанию `8080`);
- `STATIC_DIR=/app/web` включает раздачу SPA с фолбэком на `index.html` для `/`, `/booking`, `/admin`;
- `/health` и `/api/*` уходят в Go-обработчик, SQLite лежит в `DATABASE_PATH=/app/data/calendar.db`;
- процесс запускается от непривилегированного пользователя `app`.

Локальная проверка образа:

```bash
docker build -t calendar-bookings .
docker run --rm -p 8080:8080 -e PORT=8080 calendar-bookings
# http://localhost:8080/health
```

### Сохраняются ли данные

**Нет, на бесплатном плане Render данные сбрасываются.** Файловая система контейнера эфемерна: SQLite-файл `/app/data/calendar.db` теряется при каждом рестарте, редеплое и засыпании сервиса (бесплатный инстанс засыпает после 15 минут без трафика). После пробуждения база снова содержит только начальные типы встреч. Для постоянного хранения нужно подключить persistent disk (доступен на платных планах) или внешнюю БД.

### MCP Render

В корне репозитория лежит `opencode.json` с remote MCP-сервером Render:

```json
{
  "mcp": {
    "servers": {
      "render": {
        "type": "remote",
        "url": "https://mcp.render.com/mcp"
      }
    }
  }
}
```

Авторизация проходит по OAuth и хранится вне репозитория:

```bash
opencode mcp auth render
opencode mcp list
```

Учётные данные и токены не коммитятся. `.env` игнорируется Git, в `.env.example` лежит только пустой плейсхолдер `RENDER_API_KEY=` для локального использования вне OAuth. Не добавляйте реальные ключи в `.env.example`, `opencode.json`, `render.yaml` и историю Git.

## Проверки

```bash
mise run check
```

Команда запускает проверку расхождения с контрактом, линтеры, проверку типов, `go test`, Vitest, сборку, мутационную проверку правила пересечения и браузерный E2E на реальных backend и frontend с временной SQLite. Ту же команду запускает GitHub Actions на push и pull request (`.github/workflows/check.yml`).

Отдельные задачи:

- `mise run test:e2e` — браузерный сценарий Playwright: владелец создаёт тип встречи, гость выбирает день и слот, подтверждает бронь, владелец видит встречу в списке. Поднимает backend и frontend на отдельных портах с временной базой.
- `mise run mutation:booking` — временно ломает правило пересечения интервалов, запускает тест конфликта и требует его падения, затем восстанавливает код.
- `mise run lint`, `mise run test`, `mise run typecheck`, `mise run build`.

`mise run setup` также устанавливает Chromium для Playwright.

## Устройство проекта

```
contract/     TypeSpec-контракт (источник истины)
openapi/      сгенерированный OpenAPI, коммитится
backend/      Go-сервер: cmd/server + internal/httpapi
frontend/     React + Vite + Mantine, src/client — сгенерированный SDK
```

Поток изменений: правим `contract/main.tsp` → `mise run gen` → OpenAPI, Go-сервер и клиентский SDK обновляются. Сгенерированные файлы (`openapi/`, `backend/internal/httpapi/api.gen.go`, `frontend/src/client/`) руками не редактируются; `mise run check` падает, если они разошлись с контрактом.

## Коммиты

[Conventional Commits](https://www.conventionalcommits.org/): `<type>(<scope>): <summary>`, например `feat(booking): add slot selection`. Формат проверяется commit-msg хуком hk. Коммит реализации ссылается на тикет: `feat: запись на свободный слот (#12)`.

## Релизы

Релизы готовит [release-please](https://github.com/googleapis/release-please) по Conventional Commits. Workflow `.github/workflows/release-please.yml` запускается на push в `main`, обновляет `CHANGELOG.md`, поднимает версию и открывает release-PR. После merge release-PR создаётся тег `vX.Y.Z` и GitHub Release. Начальная версия — `1.0.0` (`release-please-config.json`, `.release-please-manifest.json`).

---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.io/) — школа программирования: авторские программы с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.
