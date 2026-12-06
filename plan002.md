# План 002. Каркас приложения «Календарь звонков»

Продолжение [roadmap001.md](roadmap001.md). Результат этапа — Go-сервер с `GET /api/health`, стартовая страница React, сгенерированный TypeScript SDK и одна команда проверок для локальной работы и GitHub Actions. Типы встреч, слоты, бронирование, хранилище и release-please относятся к следующим этапам.

## 1. Проверить генерацию до фиксации стека

1. Создать пробный `contract/main.tsp` с одной операцией `GET /api/health`. Успешный ответ — `200`, `application/json`, `{"status":"ok"}`. Задать стабильный идентификатор операции `getHealth`.
2. Настроить в `contract/tspconfig.yaml` генерацию OpenAPI 3.0 через `@typespec/openapi3`. Из одной схемы сгенерировать TypeScript SDK через OpenAPI Generator `typescript-fetch` и Go-модели, маршруты и типизированный интерфейс обработчика через `oapi-codegen` с `models`, `std-http-server` и `strict-server`. Для SDK проверить npm-обёртку и Java, для `oapi-codegen` — установку через `go tool`. [TypeSpec OpenAPI](https://typespec.io/docs/emitters/openapi3/reference/emitter/), [typescript-fetch](https://openapi-generator.tech/docs/generators/typescript-fetch/), [установка OpenAPI Generator](https://openapi-generator.tech/docs/installation/), [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen#installation).
3. Скомпилировать обе стороны и выполнить реальный HTTP-запрос методом `getHealth` из SDK. После успешного прогона закрепить стек из дорожной карты: Go `net/http`, React + TypeScript + Vite и оба генератора. Если серверный генератор окажется несовместим с контрактом, реализовать маршрут на `net/http` и проверять в дымовом тесте ответ по OpenAPI. Клиентский SDK по-прежнему генерируется из той же схемы.
4. Добавить `mise run generate`. Хранить `contract/openapi.yaml`, Go-код в `backend/internal/api/` и SDK в `frontend/src/api/generated/` в Git. Проверять повторяемость генерации во временном каталоге с сопоставлением содержимого и состава файлов. TypeSpec остаётся источником контракта, а результаты обновляются общей командой.

## 2. Собрать бекенд и фронтенд

1. Создать Go-модуль в корне по официальному Getting Started. Разместить точку входа в `backend/cmd/server/`, сборку HTTP-обработчика в `backend/internal/server/`, а код `oapi-codegen` в `backend/internal/api/`. Подключить сгенерированный маршрут к `net/http` и реализовать ответ проверки состояния. Для проверки входящих запросов по OpenAPI использовать `nethttp-middleware` на API-маршрутах. [Getting Started with Go](https://go.dev/doc/tutorial/getting-started), [net/http](https://pkg.go.dev/net/http), [nethttp-middleware](https://github.com/oapi-codegen/nethttp-middleware).
2. Создать `frontend/` по Vite Getting Started с шаблоном `react-ts` и подключить его как npm workspace с одним корневым `package-lock.json`. Заменить демонстрационную страницу заголовком приложения и статусом API из SDK, включая сообщение при ошибке запроса. Для разработки настроить прокси `/api` с `127.0.0.1:5173` на Go-сервер `127.0.0.1:8080`. SDK использует относительный адрес, чтобы тот же запрос работал из собранного приложения. [Vite Getting Started](https://vite.dev/guide/), [Vite server.proxy](https://vite.dev/config/server-options#server-proxy).
3. Собрать первый Docker-образ по дорожной карте. Закрепить версии базовых образов. В многостадийной сборке получить бинарник Go и `frontend/dist`, а при запуске контейнера отдавать API и статику с одного порта. Проверить в браузере главную страницу и запрос SDK, отдельно подтвердить `200` от `/api/health`. [Многостадийные сборки Docker](https://docs.docker.com/build/building/multi-stage/).

## 3. Настроить окружение и проверки

- Зафиксировать точные версии после пробного прогона. В `mise.toml` записать версии Go, Node.js, npm, JDK, golangci-lint, jactionlint, hk и pitchfork. Версии пакетов закрепить в манифестах и lock-файлах, `oapi-codegen` — в `go.mod` и `go.sum`, версию JAR OpenAPI Generator — в `openapitools.json`. Версию самого mise зафиксировать в инструкции установки и в параметрах GitHub Actions. Выбрать совместимый релиз golangci-lint для выбранной версии Go. [Совместимость golangci-lint](https://golangci-lint.run/docs/welcome/faq/).
- Добавить `mise run deps` с `npm ci` и `go mod download`. Вызывать эту задачу из `[hooks].postinstall` в mise, чтобы `mise install` готовил зависимости. Проверить установку в чистом клоне без `node_modules`. [Хуки mise](https://mise.jdx.dev/hooks.html#install-hooks).
- Описать процессы `api` и `web` в `[daemons]`, включить `experimental = true` в `[settings]`, зафиксировать pitchfork и задать адреса и порты через `[env]`. Проверить запуск, статус, логи и остановку обоих процессов. [Daemons mise](https://mise.jdx.dev/daemons.html).
- Добавить один тест на `testing` и `httptest.NewServer`. Поднять тот же HTTP-обработчик, который запускает Go-приложение, отправить `GET /api/health`, проверить статус `200`, `Content-Type` и JSON `{"status":"ok"}`. Если маршрут реализован без генератора, проверить в том же тесте соответствие ответа схеме OpenAPI. [Go testing](https://go.dev/doc/tutorial/add-a-test), [net/http/httptest](https://pkg.go.dev/net/http/httptest).
- По dev-guardrails подключить golangci-lint для Go, Oxlint и Oxfmt для рукописного JS/TS, TypeScript в режиме `strict` для проверки типов и `jactionlint .github/workflows/check.yml` для нового workflow. Сгенерированный код проверяется повторной генерацией и компиляцией. [dev-guardrails](https://github.com/mokevnin/dev-guardrails).
- Настроить `hk.pkl`. Хук `pre-push` вызывает `mise run check`, а `commit-msg` передаёт сообщение в commitlint с конфигурацией Conventional Commits. Устанавливать хуки командой `mise exec -- hk install --mise`. Проверить, что корректное сообщение принимается, а сообщение без типа отклоняется. Правило применяется к новым коммитам. [hk](https://hk.jdx.dev/hooks.html), [commitlint](https://commitlint.js.org/guides/local-setup.html), [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

### Команды из корня репозитория

| Команда | Что делает |
| --- | --- |
| `mise install` | Устанавливает закреплённые инструменты и через хук запускает `mise run deps`. |
| `mise daemons start` / `mise daemons status` / `mise daemons stop` | Запускает локальные серверы, показывает состояние, останавливает серверы. |
| `mise run generate` | Обновляет OpenAPI, Go-код и TypeScript SDK. |
| `mise run lint` | Запускает линтеры и проверку форматирования. |
| `mise run typecheck` | Проверяет типы фронтенда через `tsc -b` с `noEmit` в конфигурациях Vite. |
| `mise run test` | Запускает дымовой тест через `go test ./...`. |
| `mise run build` | Собирает Go-бинарник и фронтенд через Vite. |
| `mise run check` | Проверяет воспроизводимость генерации, запускает линтеры, проверку типов, тест и сборку. |

## 4. Подключить GitHub Actions

Создать `.github/workflows/check.yml` с `on: push` без фильтров веток и тегов. Workflow получает исходники, устанавливает закреплённый mise и инструменты через `jdx/mise-action`, готовит зависимости через `mise run deps` и вызывает `mise run check`. В CI отключить хуки mise при установке, чтобы задача зависимостей выполнялась один раз. Для внешних действий закрепить SHA и дать workflow `contents: read`. Файл `hexlet-check.yml` обслуживает проверки Хекслета и исключён из правок и линтинга проекта. [mise в CI](https://mise.jdx.dev/continuous-integration.html#github-actions), [синтаксис GitHub Actions](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax).

## 5. Инициализировать правила для агента и принять каркас

1. Когда команды заработают, описать установку, запуск и проверки в README. Запустить `/init` в агенте с поддержкой этой команды, например в OpenCode, и сократить итоговый корневой `AGENTS.md` до ссылки на команды, краткого устройства проекта, правила обновления контракта и формата коммитов `type(scope): описание`, где `scope` необязателен. Пример для этого этапа — `chore: scaffold application`. [AGENTS.md](https://agents.md/), [инструкции OpenCode](https://opencode.ai/docs/instructions/).
2. В чистом клоне установить инструменты, запустить оба сервера и открыть страницу. Проверить, что запрос через SDK успешен, затем остановить серверы и выполнить `mise run check`. Проверить локальный запуск собранного образа.
3. После push открыть прогон workflow `check` для того же SHA и убедиться, что он завершился успешно. Приложить ссылку на прогон к результатам этапа.
