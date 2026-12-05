# Запись на звонок


[![hexlet-check](https://github.com/BuzinD/ai-for-developers-project-386/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/BuzinD/ai-for-developers-project-386/actions)

Разработайте совместно с ИИ сервис для бронирования календаря

Учебный проект Хекслета: https://ru.hexlet.io/programs/ai-for-developers
Как это должно работать: https://files.hexlet.app/a/2ipc5m

## Сценарий записи на звонок

1. Владелец открывает раздел управления, создаёт тип встречи «Консультация», добавляет описание, указывает длительность 30 минут и сохраняет. Тип появляется в каталоге гостя.
2. Гость без регистрации выбирает «Консультацию», открывает календарь на ближайшие 14 дней, выбирает день и свободное время и подтверждает запись.
3. Гость видит подтверждение. Для всех типов встреч из календаря исчезают варианты времени, которые пересекаются с новой записью.
4. Владелец открывает список предстоящих встреч всех типов и видит новую запись с названием типа, датой и временем звонка.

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
make status
make logs
make stop
```

Главная страница знакомит гостя с сервисом. Ссылка «Записаться на звонок» открывает каталог `/booking`. При запуске в нём доступна «Консультация» длительностью 30 минут. Каталог загружается через `GET /api/event-types`.

Владелец создаёт тип встречи на странице `/admin/event-types/new`. Приложение хранит созданные типы в памяти. После перезапуска в каталоге остаётся исходная «Консультация».

Vite отправляет запросы `/api` на адрес из `API_URL`. Состояние API можно проверить через `GET /api/health`.

`make build` сохраняет Go-бинарник в `dist/server`, а сборку фронтенда в `frontend/dist/`. Предпросмотр фронтенда доступен по адресу `http://127.0.0.1:4173`.

```bash
make build
make preview
```

После изменения `contract/main.tsp` обновите OpenAPI, Go-код и TypeScript SDK командой `make generate`.

## Проверки

`make check` запускает `mise run check` из корня проекта. Ту же задачу mise выполняют хук `pre-push` и GitHub Actions при каждом push. Хук `commit-msg` проверяет формат Conventional Commits.

| Команда | Проверка |
| --- | --- |
| `make generate-check` | OpenAPI, Go-код и TypeScript SDK соответствуют TypeSpec. |
| `make lint` | golangci-lint с `gofmt`, Oxlint, Oxfmt, ShellCheck и jactionlint для `check.yml` и `release-please.yml`. |
| `make typecheck` | Типы фронтенда через `tsc -b`. |
| `make test` | HTTP-проверки состояния сервера, каталога, создания типов встреч и свободных слотов. |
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
