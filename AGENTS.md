# AGENTS.md

## Команды

- `mise run setup` — установить зависимости, сгенерировать код из контракта, включить git-хуки.
- `mise run dev` — поднять бэкенд (`:8080`) и фронтенд (`:5173`) как daemons mise.
- `mise run check` — все проверки: генерация, линтеры, проверка типов, Go/Vitest-тесты, сборка, мутационная проверка и браузерный E2E. Эту же команду запускает CI.
- `mise run gen` — перегенерировать `openapi/openapi.yaml`, Go-сервер и клиентский SDK.
- `mise run mutation:booking` — временно сломать правило пересечения бронирований и убедиться, что тест конфликта падает.
- `mise run test:e2e` — браузерный сценарий Playwright на реальных backend и frontend с временной SQLite.
- `mise run stop` — остановить daemons.

## Устройство

- `contract/` — TypeSpec, источник истины для API.
- `openapi/openapi.yaml` — сгенерированный артефакт, коммитится: изменения контракта видно в диффе.
- `backend/` — Go на `net/http`. `internal/httpapi/api.gen.go` — сгенерированные типы, маршруты и strict-сервер; `internal/httpapi/server.go` — реализация обработчиков.
- `frontend/` — React + Vite + Mantine. `src/client/` — сгенерированный клиентский SDK.
- Сгенерированные файлы не редактировать: менять `contract/main.tsp` и запускать `mise run gen`.

## Правила

- Коммиты — Conventional Commits: `<type>(<scope>): <summary>`. Типы: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`. Формат проверяет commit-msg хук hk.
- Коммит реализации ссылается на тикет, который он закрывает: `<type>: <summary> (#<номер>)`, например `feat: запись на свободный слот (#12)`.
- Все версии инструментов и задачи — в `mise.toml`, не в README и не в CI.
- Перед коммитом должны проходить `mise run check` и git-хуки `hk` (включаются через `mise run setup`).

## Agent skills

Инженерные скиллы Мэтта Покока лежат в `.agents/skills/` (набор `mattpocock/skills`, версия зафиксирована в `skills-lock.json`). OpenCode подхватывает их автоматически, в других агентах на них ссылаются по пути `@.agents/skills/<name>/SKILL.md`. Обновление — `npx skills@latest update`, переустановка — `npx skills@latest install`.

### Issue tracker

Issues and specs live as GitHub issues in `Nastyaapv/ai-for-developers-project-386`, managed with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default canonical triage vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` at the repo root, ADRs in `docs/adr/`. See `docs/agents/domain.md`.
