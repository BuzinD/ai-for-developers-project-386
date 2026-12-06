# Запись на звонок


[![hexlet-check](https://github.com/BuzinD/ai-for-developers-project-386/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/BuzinD/ai-for-developers-project-386/actions)

Разработайте совместно с ИИ сервис для бронирования календаря

Учебный проект Хекслета: https://ru.hexlet.io/programs/ai-for-developers
Как это должно работать: https://files.hexlet.app/a/2ipc5m

## Сценарий записи на звонок

1. Владелец открывает `/admin/event-types/new` и создаёт тип встречи «Разбор задачи» с идентификатором `task-review`, описанием «Обсудим вашу задачу и следующие шаги» и длительностью 45 минут.
2. Гость открывает `/booking`, выбирает «Разбор задачи», находит свободное время в календаре на ближайшие 14 дней и подтверждает запись. Для проверки используйте вымышленные контакты, например Анна Тестова и `anna@example.com`.
3. Гость видит подтверждение. Для всех типов встреч из календаря исчезают варианты времени, которые пересекаются с новой записью.
4. Владелец открывает `/admin/bookings` и видит новую запись с названием типа, датой, началом и концом по Москве, именем и email гостя.

Референс сценария — [Cal.com, от настройки типа встречи до бронирования](https://site.cal.com/scheduling).

## Стек

- Бекенд — Go и `net/http`.
- Фронтенд — React, TypeScript и Vite.
- Контракт API — TypeSpec и OpenAPI 3.0. Клиентский SDK генерируется через OpenAPI Generator `typescript-fetch`.

## Установка

Установите GNU Make и mise `2026.11.16`. Версии Go, Node.js, npm, Java и инструментов проверок указаны в `mise.toml`. `make install` устанавливает инструменты и через хук mise `postinstall` готовит зависимости. [Релиз mise](https://github.com/jdx/mise/releases/tag/v2026.11.16)

```bash
git clone https://github.com/BuzinD/ai-for-developers-project-386.git
cd ai-for-developers-project-386
make install
make hooks
```

## Использование

Список команд доступен через `make help`. Фронтенд работает на `http://127.0.0.1:5173`, API слушает `127.0.0.1:8080`.

```bash
make start
```

Откройте `http://127.0.0.1:5173`. Ссылка «Записаться на звонок» ведёт в гостевой каталог, а «Управление встречами» — к списку владельца. Состояние серверов можно посмотреть через `make status`, логи — через `make logs`, остановить серверы — через `make stop`.

Vite отправляет запросы `/api` на адрес из `API_URL`. Состояние API можно проверить через `GET /api/health`.

`make build` сохраняет Go-бинарник в `dist/server`, а сборку фронтенда в `frontend/dist/`. Предпросмотр фронтенда доступен по адресу `http://127.0.0.1:4173`.

```bash
make build
make preview
```

После изменения TypeSpec в `contract/` обновите OpenAPI, Go-код и TypeScript SDK командой `make generate`.

## Docker и деплой

Публичная демонстрация на Render. [Открыть календарь записи](https://hexlet-386-call-calendar-mmlv.onrender.com)

Образ запускает Go-сервер с веб-интерфейсом и API на одном порту. База данных и другие внешние сервисы для запуска не нужны.

```bash
docker build -t call-calendar .
docker run --rm -e PORT=10000 -p 127.0.0.1:10000:10000 call-calendar
```

Откройте `http://127.0.0.1:10000`. Путь `/api/health` возвращает `{"status":"ok"}`.

### Render MCP в Codex

1. Добавьте секцию из [`docs/deployment/codex.config.toml.example`](docs/deployment/codex.config.toml.example) в `.codex/config.toml` проекта. Для подключения на уровне пользователя можно выполнить `codex mcp add render --url https://mcp.render.com/mcp --oauth-client-id codex`.
2. При настройке через файл выполните `codex mcp login render`. Завершите OAuth в браузере и откройте сессию Codex с подключённым MCP. Данные OAuth-сессии хранятся вне репозитория.
3. Предоставьте Render доступ к репозиторию GitHub. Опубликуйте ветку с `Dockerfile` и `render.yaml` и попросите Codex через Render MCP создать Blueprint из этой ветки, проверить тариф Free, дождаться успешного деплоя и вернуть публичный URL. Render соберёт образ из корневого `Dockerfile`, передаст `PORT` и проверит `/api/health`.

Для подключения по API-ключу передайте `RENDER_API_KEY` через окружение Codex и укажите `bearer_token_env_var = "RENDER_API_KEY"` в секции `[mcp_servers.render]` вместо `oauth_client_id`. Ключи и файлы сессий храните вне Git. [Документация Render MCP](https://render.com/docs/mcp-server)

Приложение хранит типы встреч и записи в памяти одного процесса. При каждом перезапуске, в том числе после простоя или нового деплоя, пользовательские данные сбрасываются. Список предстоящих встреч становится пустым, а в каталоге снова доступна исходная «Консультация» длительностью 30 минут. Страницы владельца и `GET /api/admin/bookings` доступны без входа, поэтому для публичной демонстрации используйте вымышленные контакты.

После 15 минут простоя бесплатный сервис Render останавливается. Первый запрос запускает его снова, поэтому ответ может занять около минуты. [Ограничения Render Free](https://render.com/docs/free)

## Проверки

`make check` запускает `mise run check` из корня проекта. Ту же задачу mise выполняют хук `pre-push` и GitHub Actions при каждом push. Хук `commit-msg` проверяет формат Conventional Commits.

Чтобы прогнать сценарий записи и проверку конфликта в браузере, установите Chromium для Playwright и запустите тесты. Playwright сам запускает тестовые экземпляры API и фронтенда.

```bash
mise exec -- npm exec --workspace frontend -- playwright install chromium
make test-e2e
```

| Команда | Проверка |
| --- | --- |
| `make generate-check` | OpenAPI, Go-код и TypeScript SDK соответствуют TypeSpec. |
| `make lint` | golangci-lint с `gofmt`, Oxlint, Oxfmt, ShellCheck и jactionlint для `check.yml` и `release-please.yml`. |
| `make typecheck` | Типы фронтенда через `tsc -b`. |
| `make test` | HTTP-проверки каталога, календаря, создания типов, записи и списка предстоящих встреч. |
| `make test-e2e` | Сценарий записи с проверкой списка владельца и обработка конфликта слотов в Chromium. |
| `make build` | Go-сервер и фронтенд собираются. Сборка фронтенда включает проверку типов. |

Чтобы применить форматирование фронтенда, выполните `make format`.

## Релизы

После push в `master` Release Please собирает изменения из Conventional Commits в release PR с новой версией и changelog. После слияния этого PR workflow публикует тег и GitHub Release. [Документация Release Please Action](https://github.com/googleapis/release-please-action)

Workflow использует встроенный `GITHUB_TOKEN`. Для создания release PR в настройках GitHub Actions репозитория разрешите Actions создавать pull requests. Push-проверка запускается после слияния release PR в `master`. [Поведение `GITHUB_TOKEN`](https://docs.github.com/en/actions/concepts/security/github_token)

---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.io/) — школа программирования: авторские программы обучения с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.
