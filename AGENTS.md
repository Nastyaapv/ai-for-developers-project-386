# AGENTS.md

## Команды

- `mise run setup` — установить зависимости, сгенерировать код из контракта, включить git-хуки.
- `mise run dev` — поднять бэкенд (`:8080`) и фронтенд (`:5173`) как daemons mise.
- `mise run check` — линтеры, проверка типов, тесты, сборка. Эту же команду запускает CI.
- `mise run gen` — перегенерировать `openapi/openapi.yaml`, Go-сервер и клиентский SDK.
- `mise run stop` — остановить daemons.

## Устройство

- `contract/` — TypeSpec, источник истины для API.
- `openapi/openapi.yaml` — сгенерированный артефакт, коммитится: изменения контракта видно в диффе.
- `backend/` — Go на `net/http`. `internal/httpapi/api.gen.go` — сгенерированные типы, маршруты и strict-сервер; `internal/httpapi/server.go` — реализация обработчиков.
- `frontend/` — React + Vite + Mantine. `src/client/` — сгенерированный клиентский SDK.
- Сгенерированные файлы не редактировать: менять `contract/main.tsp` и запускать `mise run gen`.

## Правила

- Коммиты — Conventional Commits: `<type>(<scope>): <summary>`. Типы: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`. Формат проверяет commit-msg хук hk.
- Все версии инструментов и задачи — в `mise.toml`, не в README и не в CI.
- Перед коммитом должны проходить `mise run check` и git-хуки `hk` (включаются через `mise run setup`).
