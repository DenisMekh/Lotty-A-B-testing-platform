# Runbook: запуск и проверка Lotty A/B Platform

Соответствует D.4: предусловия, переменные окружения, точные команды старта, команды проверок, expected output.

## Демо-скрипт (D.4 — пакет тестовых данных и сценариев)

Автоматический прогон B1–B10 и допфич без ручной подстановки ID:

```bash
docker compose up -d
# Дождаться готовности: until curl -s http://localhost/ready | grep -q '"status":"ok"'; do sleep 2; done
./demo/run_all.sh
```

Чистый прогон (down -v + up + ожидание): `CLEAN_DEMO=1 ./demo/run_all.sh`

На Linux/macOS: `chmod +x demo/*.sh` при необходимости.

Пакет: `demo/demo_required.sh` (B1–B10), `demo/demo_additional.sh` (допфичи), `demo/MANUAL_REQUIRED.md`, `demo/MANUAL_ADDITIONAL.md` (точечные команды для ручного демо). Состояние — `demo/demo_state.env`.

Ожидаемый вывод: последовательность блоков `✔ B1`, `✔ B2-1`, `✔ B2-3`, `✔ B2-4` и т.д., в конце `=== DEMO COMPLETED SUCCESSFULLY ===`. При ошибке — красный `✗` и exit 1.

---

## 1. Предусловия

- Docker Engine 20.10+ и Docker Compose v2
- Свободный порт `80` (приложение), `3000` (Grafana), `9090` (Prometheus)
- Интернет не требуется при запуске (локальная сеть Docker)

### Технические ограничения окружения (по ТЗ)

| Параметр | Лимит | Как проверить |
|----------|-------|---------------|
| Время старта | < 180 секунд до готовности `/ready` | `curl http://localhost/ready` должен вернуть 200 в течение 180 с после `docker compose up -d` |
| Память | < 8 GB | `docker stats --no-stream` — суммарное потребление контейнеров |
| CPU | 4 ядра | Ограничение не задано в compose; при необходимости добавить `deploy.resources.limits.cpus` |
| Размер Docker-образа | < 4 GB | `docker images student793-app --format "{{.Size}}"` или `make docker-build` после сборки |

## 2. Переменные окружения

Заданы в `docker-compose.yml`, переопределение опционально:

| Переменная | Описание | По умолчанию |
|---|---|---|
| `DATABASE_URL` | DSN PostgreSQL | `postgres://postgres:postgres@postgres:5432/lotty?sslmode=disable` |
| `PORT` | Порт HTTP | `80` |
| `LOG_LEVEL` | `debug`, `info`, `warn`, `error` | `info` |
| `MAX_EXPERIMENTS_PER_SUBJECT` | Лимит экспериментов на субъекта | `5` |
| `COOLDOWN_HOURS` | Перерыв между экспериментами (ч) | `0` |
| `CONFLICT_SECRET` | Секрет для детерминированного разрешения конфликтов (HMAC-SHA256) | `test-salt-for-conflict-tiebreaker` (fallback при отсутствии) |

## 3. Запуск

```bash
docker compose up -d
```

Ожидаемый вывод:
```
[+] Running 4/4
 ✓ Container student793-postgres-1     Healthy
 ✓ Container student793-app-1           Started
 ✓ Container student793-prometheus-1   Started
 ✓ Container student793-grafana-1      Started
```

Время до готовности `/ready`: **обязательно < 180 секунд** (обычно 10–60 с). Если 180 с истекли, жюри вправе запускать проверки в текущем состоянии.

## 4. Проверка готовности

```bash
curl http://localhost/health
# {"status":"ok"} (HTTP 200)

curl http://localhost/ready
# {"status":"ok"} (HTTP 200)
```

При 503 на `/ready` — подождать до 60 с (инициализация PostgreSQL).

Swagger: [http://localhost/swagger/index.html](http://localhost/swagger/index.html)

Метрики:
```bash
curl http://localhost/metrics
```
Ожидание: Prometheus-формат, метрики `lotty_*`, `http_*`.

Мониторинг: Prometheus http://localhost:9090, Grafana http://localhost:3000 (admin/admin). Дашборды: Experiments Overview, Experiment Deep Dive.

## 5. Сквозной сценарий

**Для корректного точечного демо** используйте файлы в папке `demo/`:
- **[demo/MANUAL_REQUIRED.md](../demo/MANUAL_REQUIRED.md)** — команды B1–B10 (Bash и PowerShell)
- **[demo/MANUAL_ADDITIONAL.md](../demo/MANUAL_ADDITIONAL.md)** — C8, C9, C11 (конфликты, learnings, метрики)

Переменные (`$EXP_ID`, `$RUN_ID` и др.) берутся из `demo/demo_state.env` после `./demo/run_all.sh`.

Путь: выдача варианта → событие → отчёт → решение. Краткая схема:
- **5.1–5.2** Пользователи, группа аппруверов
- **5.3** Флаг, decide до эксперимента → `reason: "default"`
- **5.4–5.6** Эксперимент, guardrail, review, start
- **5.7** Decide → `reason: "experiment"`, детерминизм
- **5.8** События (exposure, conversion), дедупликация, валидация
- **5.9–5.10** Отчёт, complete
- **5.11** Learnings (C9)

## 6. Тесты и линтинг

```bash
make test
make test-cov    # тесты с покрытием по пакетам
make test-cover  # coverage.out
make lint
make fmt-check
```

## 7. Логи (B9 — наблюдаемость)

```bash
docker compose logs app --tail=5
```
Формат: JSON, поля `time`, `level`, `msg`, `request_id`, `method`, `path`, `status`. Пример:
```json
{"time":"2026-02-21T12:00:00Z","level":"INFO","msg":"request","request_id":"abc-123","method":"POST","path":"/api/v1/decide","status":200}
```

## 8. Соответствие D.5 (минимальные проверки по блокам)

| Блок | Что проверяется | Где |
|------|-----------------|-----|
| B1 | Запуск, ready, happy-path | Демо §B1; [demo/MANUAL_REQUIRED.md](../demo/MANUAL_REQUIRED.md) B1 |
| B2 | default, variant, таргетинг, детерминизм, веса | Демо B2-1..B2-5; MANUAL_REQUIRED §B2 |
| B3 | Переходы статусов, ревью, блокировка start | Демо B3-3; MANUAL_REQUIRED §B3 |
| B4 | Валидация, дедупликация, атрибуция | Демо B4; MANUAL_REQUIRED §B4 |
| B5 | Guardrail: metric_key, threshold | Демо B5; MANUAL_REQUIRED §B5 |
| B6 | Отчёт, фиксация исхода | Демо B6; MANUAL_REQUIRED §B6 |
| B7 | C4, карта, матрица | docs/architecture, docs/repo-map.md, docs/compliance-matrix.md |
| B8 | Тесты, покрытие | `make test`, `make test-cover`; docs/testing-report.md |
| B9 | health/ready, метрики, логи | Демо B7, B9; MANUAL_REQUIRED §B7, B9 |
| B10 | lint, fmt | Демо B10; MANUAL_REQUIRED §B10 |

## 9. Ожидаемый вывод

| Проверка | Ожидание |
|----------|----------|
| `curl /health` | `{"status":"ok"}`, 200 |
| `curl /ready` | `{"status":"ok"}`, 200 |
| `POST /decide` без running-эксперимента | `reason: "default"`, value = default флага |
| `POST /decide` с экспериментом | `reason: "experiment"`, value = вариант |
| Повтор decide | тот же `decision_id`, тот же `value` |
| `POST /events/batch` дубликат | `duplicates: 1` |
| `POST /events/batch` без decision_id | `rejected > 0` |
| `GET /experiments/:id/report` | JSON с variants, metrics |

## 10. Остановка

```bash
docker compose down
docker compose down -v   # с удалением данных
```

## 11. Проверка технических ограничений (ТЗ)

| Проверка | Команда | Ожидание |
|----------|---------|----------|
| Время до `/ready` | `docker compose up -d` → ждать до 180 с → `curl -s -o /dev/null -w "%{http_code}" http://localhost/ready` | `200` |
| Размер образа app | `make docker-build` или `docker images` — найти образ приложения (student793-app / *-app) | Размер < 4 GB |
| Потребление памяти | `docker stats --no-stream` | Суммарно < 8 GB |
