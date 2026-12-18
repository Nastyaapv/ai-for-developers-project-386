# Календарь звонков

[![hexlet-check](https://github.com/Nastyaapv/ai-for-developers-project-386/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/Nastyaapv/ai-for-developers-project-386/actions)

Сервис для бронирования календаря. Учебный проект Хекслета: https://ru.hexlet.io/programs/ai-for-developers

## Стек

- **Контракт:** TypeSpec → OpenAPI 3.0 (`contract/` → `openapi/openapi.yaml`)
- **Бэкенд:** Go 1.27, `net/http`, сервер сгенерирован oapi-codegen (strict server)
- **Фронтенд:** TypeScript, React, Vite, Mantine; клиентский SDK сгенерирован `@hey-api/openapi-ts`
- **Тесты:** `go test` и Vitest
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

Vite проксирует `/health` на бэкенд, поэтому фронтенд и API живут на одном origin.
Остановить фоновые процессы: `mise run stop`.

## Проверки

```bash
mise run check
```

Команда запускает линтеры, проверку типов, тесты и сборку. Ту же команду запускает GitHub Actions на каждый push (`.github/workflows/check.yml`).

Отдельные задачи: `mise run lint`, `mise run test`, `mise run typecheck`, `mise run build`.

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
