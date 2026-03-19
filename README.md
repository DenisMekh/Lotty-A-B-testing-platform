# Lotty — платформа A/B-тестирования

Серверная часть платформы для управления экспериментами, принятия решений о распределении трафика,
сбора событий и автоматического контроля безопасности (guardrails).

**Технологический стек:** Go 1.25, PostgreSQL 16, Gin, pgx/v5, Prometheus, Grafana.

## Артефакты сдачи (D.4)

| Артефакт | Что закрывает | Путь |
|----------|---------------|------|
| Runbook запуска и проверки | Без инструкции жюри не воспроизведёт | [docs/runbook.md](docs/runbook.md) — предусловия, env, команды старта/проверок, expected output |
| Пакет тестовых данных и сценариев демо | Нужны контролируемые данные для happy-path и edge-case | `demo/` — run_all.sh/ps1, demo_required.sh/ps1, demo_additional.sh/ps1, [demo/MANUAL_REQUIRED.md](demo/MANUAL_REQUIRED.md), [demo/MANUAL_ADDITIONAL.md](demo/MANUAL_ADDITIONAL.md) |
| Архитектурный пакет диаграмм | C4 Context, Container, Component | [docs/architecture/](docs/architecture/) |
| Отчёт по тестированию | Покрытие, команды запуска | [docs/testing-report.md](docs/testing-report.md) |
| Наблюдаемость (B9) | health/readiness, метрики, логи, lint/format | Runbook §§4,7; `make lint`, `make fmt-check` |
| Матрица соответствия | Трассируемость задание–критерий–реализация | [docs/compliance-matrix.md](docs/compliance-matrix.md) |

## Документация

| Документ | Описание |
|----------|----------|
| [docs/runbook.md](docs/runbook.md) | Runbook: запуск, проверки, ссылки на demo/MANUAL_*.md для команд демо |
| [docs/compliance-matrix.md](docs/compliance-matrix.md) | Матрица соответствия ТЗ и критериям B1–B10 |
| [docs/repo-map.md](docs/repo-map.md) | Карта репозитория и структура проекта |
| [docs/limitations.md](docs/limitations.md) | Ограничения и допущения |
| [docs/architecture/](docs/architecture/) | C4-диаграммы (Context, Container, Component) |
| [docs/adr/](docs/adr/) | Architecture Decision Records |

## Технические ограничения (по ТЗ)

| Параметр | Лимит | Проверка |
|----------|-------|----------|
| Время старта | < 180 с до `/ready` | `curl http://localhost/ready` → 200 |
| Память | < 8 GB | `docker stats --no-stream` |
| CPU | 4 ядра | — |
| Размер Docker-образа | < 4 GB | `make docker-build` → смотреть вывод Size |
| Сеть | Без интернета при запуске | Docker-сеть локально |

## Быстрый старт

Единственные зависимости — Docker и Docker Compose.

```bash
docker compose up --build -d
# Скрипт сам дождётся /ready (до 60 сек), затем:
./demo/run_all.sh    # Bash: macOS, Linux, Git Bash, WSL
```

**Windows (PowerShell):**
```powershell
docker compose up --build -d
.\demo\run_all.ps1
```

Или вручную по [docs/runbook.md](docs/runbook.md). Приложение доступно на порту `80`.
Swagger UI: [http://localhost/swagger/index.html](http://localhost/swagger/index.html)

### Мониторинг и визуализация

После запуска `docker compose up -d`:

- **Grafana**: [http://localhost:3000](http://localhost:3000) (admin/admin, анонимный доступ включён)
- **Prometheus**: [http://localhost:9090](http://localhost:9090)

Дашборды:

- **Lotty: Experiments Overview** — обзор платформы, статусы, Data Health, метрики эксперимента, traffic skew, guardrails, Prometheus
- **Lotty: Experiment Deep Dive** — карточка эксперимента, KPI, разбивка по вариантам, тренды, качество данных, выводы, ревью

### Проверка готовности

```bash
# Liveness
curl http://localhost/health
# {"status":"ok"}

# Readiness (проверка соединения с БД)
curl http://localhost/ready
# {"status":"ok"}
```

### Переменные окружения

| Переменная | Описание | По умолчанию |
|---|---|---|
| `DATABASE_URL` | DSN подключения к PostgreSQL | `postgres://postgres:postgres@localhost:5432/lotty?sslmode=disable` |
| `PORT` | Порт HTTP-сервера | `80` |
| `LOG_LEVEL` | Уровень логирования (`debug`, `info`, `warn`, `error`) | `info` |
| `MAX_EXPERIMENTS_PER_SUBJECT` | Лимит одновременных экспериментов для субъекта | `5` |
| `COOLDOWN_HOURS` | Минимальный перерыв между экспериментами (часы) | `0` |
| `CONFLICT_SECRET` | Секрет для детерминированного разрешения конфликтов (HMAC-SHA256) | `test-salt-for-conflict-tiebreaker` (fallback при отсутствии переменной) |

### Makefile

```bash
make build           # сборка бинарника
make test            # запуск тестов
make test-cov        # тесты с выводом покрытия по пакетам
make test-cover      # тесты с покрытием (coverage.out, go tool cover -func)
make test-cover-html # HTML-отчёт покрытия
make test-race       # тесты с race detector (fallback на обычные тесты на Windows без CGO)
make lint            # линтер (golangci-lint)
make fmt             # форматирование (gofumpt через go run)
make fmt-check       # проверка форматирования
make ci-lint         # lint + fmt-check
make ci-test         # test-cover
make clean           # остановка контейнеров и очистка данных
make run             # сборка и запуск сервера локально (из корня проекта)
make migrate-up      # применить миграции вручную (go run, без установки migrate)
make migrate-down    # откатить последнюю миграцию
```

### Локальная разработка (опционально)

Для запуска демо и проверки достаточно Docker. Для локальной разработки:

```bash
# Go 1.25+
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Проверка
make lint    # линтинг
make test    # тесты
make fmt     # форматирование
```

Команды кросс-платформенные (Windows, Linux, macOS). `make migrate-up` / `make migrate-down` требуют запущенный PostgreSQL и `DATABASE_URL` (по умолчанию `postgres://postgres:postgres@localhost:5432/lotty?sslmode=disable`). Миграции также применяются автоматически при старте приложения.

### Проверка по критериям

Полная инструкция воспроизведения — [docs/runbook.md](docs/runbook.md). Матрица соответствия ТЗ — [docs/compliance-matrix.md](docs/compliance-matrix.md).

## Архитектура

Проект следует принципам Clean Architecture:

```
cmd/server/          — точка входа, инициализация зависимостей, graceful shutdown
internal/
  config/            — загрузка конфигурации через Viper
  domain/            — доменные модели, не зависят ни от чего
  usecase/           — бизнес-логика, зависит только от domain и интерфейсов
  handler/           — HTTP-хэндлеры (Gin), роутинг, Swagger-аннотации
  repository/        — интерфейсы репозиториев
    postgres/        — реализации репозиториев для PostgreSQL (pgx/v5)
  middleware/        — авторизация, логирование, request ID
  migrate/           — golang-migrate с встроенными миграциями
pkg/hasher/          — FNV-32a хеширование для детерминированного бакетинга
docs/                — Swagger-спецификация (авто-генерация swag)
```

Поток данных: `Handler -> UseCase -> Repository (interface) -> Postgres`.
Usecase-слой не импортирует ничего из postgres — общение строго через интерфейсы.

## Основные сущности

| Сущность | Описание |
|---|---|
| **User** | Пользователь системы с ролью: `admin`, `experimenter`, `approver`, `viewer` |
| **FeatureFlag** | Фича-флаг с ключом и значением по умолчанию |
| **Experiment** | Эксперимент над флагом: варианты, аудитория, таргетинг, жизненный цикл |
| **Variant** | Вариант эксперимента: ключ (key), значение, вес, признак контрольного |
| **Decision** | Зафиксированное решение: какой вариант получил субъект |
| **Event** | Событие от клиента: exposure, conversion, error, latency |
| **GuardrailRule** | Правило безопасности: метрика, порог, окно, действие |
| **Report** | Агрегированный отчёт по эксперименту с разбивкой по вариантам |

## Жизненный цикл эксперимента

```
draft -> in_review -> approved -> running -> completed -> archived
              |                     |
              v                     v
          rejected              paused -> running
              |                            |
              v                            v
            draft                      completed
```

Переходы контролируются машиной состояний. Запуск требует прохождения review
(минимум N одобрений из группы аппруверов).

## API

Полная документация доступна в Swagger UI после запуска.

### Ключевые эндпоинты

| Метод | Путь | Описание |
|---|---|---|
| `POST` | `/api/v1/users` | Создание пользователя |
| `POST` | `/api/v1/flags` | Создание фича-флага |
| `POST` | `/api/v1/experiments` | Создание эксперимента с вариантами и metric_ids |
| `PUT`  | `/api/v1/experiments/:id` | Обновление draft: имя, описание, варианты, metric_ids |
| `POST` | `/api/v1/experiments/:id/submit-review` | Отправка на ревью |
| `POST` | `/api/v1/experiments/:id/review` | Одобрение / отклонение |
| `POST` | `/api/v1/experiments/:id/start` | Запуск эксперимента |
| `POST` | `/api/v1/experiments/:id/guardrails` | Добавление guardrail-правила |
| `POST` | `/api/v1/decide` | Получение решения для субъекта |
| `POST` | `/api/v1/events/batch` | Отправка пакета событий |
| `GET`  | `/api/v1/experiments/:id/report` | Отчёт с метриками по вариантам |
| `GET`  | `/api/v1/metrics/catalog` | Каталог метрик с формулами |

### Авторизация

Авторизация через заголовки:
- `X-User-ID` — идентификатор пользователя
- `X-User-Role` — роль (`admin`, `experimenter`, `approver`, `viewer`)

## Happy-path сценарий

Для корректного демо с актуальными командами используйте файлы в папке `demo/`:
- **[demo/MANUAL_REQUIRED.md](demo/MANUAL_REQUIRED.md)** — точечные проверки B1–B10 (Bash и PowerShell)
- **[demo/MANUAL_ADDITIONAL.md](demo/MANUAL_ADDITIONAL.md)** — C8, C9, C11 (метрики, learnings, конфликты)

После `./demo/run_all.sh` загрузите `source demo/demo_state.env` и выполняйте команды из MANUAL-файлов. Детали — в [docs/runbook.md](docs/runbook.md).

## Ожидаемый вывод при запуске

```
docker compose up -d
# [+] Running 4/4
#  ✓ Container student793-postgres-1     Healthy
#  ✓ Container student793-app-1           Started
#  ✓ Container student793-prometheus-1    Started
#  ✓ Container student793-grafana-1      Started

curl http://localhost/health
# {"status":"ok"}

curl http://localhost/ready
# {"status":"ok"}
```

Логи приложения (JSON, slog):
```json
{"time":"...","level":"INFO","msg":"connected to database"}
{"time":"...","level":"INFO","msg":"migrations applied successfully"}
{"time":"...","level":"INFO","msg":"server starting","port":"80"}
```
