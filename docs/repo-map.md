# Карта репозитория

## Структура проекта

```
lotty/
|
|-- cmd/server/
|   |-- main.go                        Точка входа, инициализация конфигурации и логгера
|   |-- server.go                      Создание сервера, wiring зависимостей, graceful shutdown
|
|-- internal/
|   |-- config/
|   |   |-- config.go                  Загрузка конфигурации из ENV через Viper
|   |
|   |-- domain/                        Доменные модели (нулевые внешние зависимости)
|   |   |-- user.go                    User, Role, валидация ролей
|   |   |-- feature_flag.go            FeatureFlag с ключом, типом значения и default value
|   |   |-- experiment.go              Experiment, Variant (key/value/weight), ExperimentVersion, машина состояний
|   |   |-- targeting.go               TargetingRule, Condition, Evaluate()
|   |   |-- review.go                  Review (approved/rejected/changes_requested)
|   |   |-- approver_group.go          ApproverGroup, ApproverGroupMember
|   |   |-- audit.go                   AuditEntry для лога действий
|   |   |-- participation.go           ParticipationPolicy, DecisionRecord
|   |   |-- event.go                   EventType, Event, IncomingEvent, EventBatchResult
|   |   |-- guardrail.go               GuardrailRule, GuardrailTrigger, Metric
|   |   |-- report.go                  ExperimentReport, VariantReport, MetricResult, MetricDefinition
|   |   |-- learning.go                 Learning, LearningResult, LearningFilter, SimilarLearningMatch
|   |   |-- errors.go                  Общие ошибки: ErrNotFound, ErrDuplicateEvent и др.
|   |
|   |-- usecase/                       Бизнес-логика (зависит от domain + интерфейсов)
|   |   |-- user_uc.go                 CRUD пользователей
|   |   |-- flag_uc.go                 CRUD фича-флагов
|   |   |-- experiment_uc.go           Создание, обновление, версионирование экспериментов
|   |   |-- experiment_lifecycle_uc.go Машина состояний, review-процесс, аудит переходов
|   |   |-- approver_group_uc.go       Управление группами аппруверов
|   |   |-- decide_uc.go              Бакетинг, идемпотентность, лимиты, cooldown
|   |   |-- event_uc.go               Batch-обработка событий, валидация, атрибуция
|   |   |-- event_type_uc.go          CRUD типов событий
|   |   |-- guardrail_uc.go           Фоновая проверка метрик (metricRepo.GetByName), действия pause/rollback
|   |   |-- report_uc.go              Агрегация по вариантам, каталог метрик
|   |   |-- learning_uc.go           CRUD learnings, FTS-поиск, FindSimilar
|   |
|   |-- handler/                       HTTP-слой (Gin)
|   |   |-- router.go                  Маршрутизация, подключение middleware
|   |   |-- user_handler.go            Хэндлеры пользователей
|   |   |-- flag_handler.go            Хэндлеры фича-флагов
|   |   |-- experiment_handler.go      Хэндлеры экспериментов и жизненного цикла
|   |   |-- decide_handler.go          Хэндлер принятия решений
|   |   |-- event_handler.go           Хэндлер batch-приёма событий
|   |   |-- event_type_handler.go      Хэндлеры типов событий
|   |   |-- guardrail_handler.go       Хэндлеры guardrail-правил
|   |   |-- report_handler.go          Хэндлеры отчётов, каталог метрик (`GET /metrics/catalog`)
|   |   |-- metric_handler.go          Создание метрик в каталоге (`POST /metrics`)
|   |   |-- audit_handler.go           Журнал аудита и ревью (`GET /experiments/:id/audit`, `/:id/reviews`)
|   |   |-- learning_handler.go       Хэндлеры Learnings Library (Create, Search, FindSimilar)
|   |   |-- approver_group_handler.go  Хэндлеры групп аппруверов
|   |   |-- system.go                  Health / Ready проверки (`/health`, `/ready`)
|   |   |-- response.go               Утилиты для формирования ответов и ошибок
|   |
|   |-- repository/
|   |   |-- repository.go             Интерфейсы всех репозиториев (контракты)
|   |   |-- postgres/                  Реализации для PostgreSQL
|   |       |-- health.go             Ping для readiness-проверки
|   |       |-- user_repo.go          SQL-запросы для users
|   |       |-- flag_repo.go          SQL-запросы для feature_flags
|   |       |-- experiment_repo.go    SQL-запросы для experiments + variants (транзакции)
|   |       |-- review_repo.go        SQL-запросы для reviews
|   |       |-- approver_group_repo.go SQL-запросы для approver_groups
|   |       |-- audit_repo.go         SQL-запросы для audit_log
|   |       |-- decision_repo.go      SQL-запросы для decisions
|   |       |-- event_repo.go         SQL-запросы для events (дедупликация, атрибуция)
|   |       |-- event_type_repo.go    SQL-запросы для event_types
|   |       |-- guardrail_repo.go     SQL-запросы для guardrail_rules и triggers
|   |       |-- metric_repo.go       SQL-запросы для metrics (каталог, guardrail использует GetByName)
|   |       |-- report_repo.go       SQL-запросы для агрегации отчётов
|   |       |-- learning_repo.go      SQL-запросы для learnings (FTS, FindSimilar)
|   |       |-- conflict_audit_repo.go SQL-запросы для conflict_audit (аудит разрешения конфликтов)
|   |
|   |-- middleware/
|   |   |-- auth.go                    Извлечение X-User-ID/X-User-Role, RequireRole()
|   |   |-- logging.go                Структурированное логирование запросов (slog)
|   |   |-- request_id.go             Генерация X-Request-ID
|   |
|   |-- metrics/
|   |   |-- metrics.go                Prometheus-метрики: lotty_decide_requests_total, lotty_events_processed_total, lotty_guardrail_triggers_total, http_*
|   |
|   |-- migrate/
|       |-- migrate.go                 Запуск golang-migrate с embedded-миграциями
|       |-- migrations/
|           |-- 000001_init             Расширение uuid-ossp
|           |-- 000002_users_and_flags  Таблицы users, feature_flags
|           |-- 000003_seed             Начальные данные (admin)
|           |-- 000004_experiments      Таблицы experiments, experiment_variants, experiment_versions
|           |-- 000005_reviews_and_audit Таблицы reviews, audit_log
|           |-- 000006_decisions        Таблица decisions с индексами
|           |-- 000007_event_types_and_events  Таблицы event_types, events
|           |-- 000008_event_types_seed Начальные типы: exposure, conversion, error, latency
|           |-- 000009_guardrails         Таблицы metrics, guardrail_rules, guardrail_triggers
|           |-- 000010_paused_by_guardrail  Колонка paused_by_guardrail в experiments
|           |-- 000011_metrics_seed_full   Seed метрик (exposure_count, conversion_rate и др.)
|           |-- 000012_hot_path_indexes   Индексы для decide, report, events
|           |-- 000013_events_id_text     events.id как TEXT (event_id от клиента)
|           |-- 000014_learnings          Таблица learnings, FTS-индекс
|           |-- 000015_value_types_expand Расширение value_type (integer, float)
|           |-- 000016_variant_name_to_key Переименование experiment_variants.name → key
|           |-- 000017_add_conflicts       conflict_domains, conflict_policy, priority, bid на experiments; таблица conflict_audit
|
|-- pkg/hasher/
|   |-- hasher.go                      FNV-32a: AssignBucket(), SelectVariant()
|
|-- docs/
|   |-- docs.go                        Сгенерированный swag init
|   |-- swagger.json                   OpenAPI 3.0 спецификация
|   |-- swagger.yaml                   OpenAPI 3.0 спецификация (YAML)
|   |-- architecture/                  C4-диаграммы (PlantUML)
|   |-- compliance-matrix.md           Матрица соответствия ТЗ
|   |-- repo-map.md                    Этот файл
|   |-- adr/                           Architecture Decision Records
|   |-- limitations.md                 Ограничения и допущения
|
|-- monitoring/
|   |-- prometheus.yml                  Конфигурация Prometheus (скрейп приложения)
|   |-- grafana/
|   |   |-- provisioning/datasources/   Prometheus, PostgreSQL
|   |   |-- provisioning/dashboards/    Провайдер дашбордов
|   |   |-- dashboards/                 experiments-overview.json, experiment-deep-dive.json
|
|-- Dockerfile                         Multi-stage build: golang:1.25-alpine -> alpine:3.19
|-- docker-compose.yml                 Приложение + PostgreSQL 16 + Prometheus + Grafana
|-- Makefile                           Команды сборки, тестов, линтера
|-- .golangci.yml                      Конфигурация линтера
|-- go.mod / go.sum                    Go modules
```

## Зависимости между слоями

```
domain  <--  usecase  <--  handler
                |              |
                v              v
          repository      middleware
          (interface)
                |
                v
            postgres/
          (реализация)
```

Стрелки показывают направление зависимости.
Domain не зависит ни от чего. Usecase знает только интерфейсы репозиториев.
Handler знает usecase. Postgres-реализация знает domain и pgx.
