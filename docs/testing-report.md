# Отчёт по тестированию — Lotty A/B Platform

## 1. Команды запуска

```bash
# Все тесты
go test ./...

# С покрытием
go test -cover ./...

# Покрытие с отчётом
go test -coverprofile=coverage.out ./internal/config ./internal/domain ./internal/handler ./internal/middleware ./internal/usecase ./pkg/hasher -coverpkg=./internal/config,./internal/domain,./internal/handler,./internal/middleware,./internal/usecase,./pkg/hasher
go tool cover -html=coverage.out -o coverage.html

# Makefile
make test
make test-cov
make test-cover
make test-cover-html

# Запуск всех тестов (детально)
make test
# или
go test ./... -v -cover

# Запуск тестов конкретного пакета
go test ./internal/handler/... -v -cover
go test ./internal/usecase/... -v -cover
go test ./internal/domain/... -v -cover
go test ./internal/middleware/... -v -cover
go test ./internal/config/... -v -cover
go test ./pkg/hasher/... -v -cover

# Линтер
make lint
# или
golangci-lint run ./...

# Форматирование
make fmt
# или
go run mvdan.cc/gofumpt@latest -w .

# Проверка форматирования (без изменений)
make fmt-check

# CI: lint + fmt-check, test-cover
make ci-lint
make ci-test
```

## 2. Покрытие тестами

| Пакет | Покрытие | Комментарий                                                                                                      |
|---|---|------------------------------------------------------------------------------------------------------------------|
| `internal/config` | **100.0%** | Load, parseLogLevel, переменные окружения                                                                        |
| `internal/domain` | **78.2%** | Доменная валидация, state machine, targeting, event validation, learning, review, user, типы значений            |
| `internal/usecase` | **78.9%** | Бизнес-логика: decide, lifecycle, events, guardrails, flag, user, event_type, approver_group, learnings, reports |
| `internal/handler` | **40.3%** | HTTP-хендлеры: decide, events batch, system, flag, user, experiment, guardrails, learnings, reports              |
| `internal/middleware` | **48.1%** | Auth, RequireRole, RequestID                                                                                     |
| `pkg/hasher` | **85.0%** | FNV-32a bucketing: детерминизм, распределение, выбор вариантов                                                   |

**Общее покрытие (config, domain, handler, middleware, usecase, hasher):** 50.0%

**Общее количество тестов:** 218 тестовых функций (`func Test*`), включающих множество подтестов (`t.Run`)

### 2.1 Тестовые файлы

**Handler (internal/handler):**
- `flag_handler_test.go` — 16 тестов (CRUD: create success/invalid/duplicate, get success/notfound, list, update success/notfound, update default success/invalid, delete success/notfound/active)
- `guardrail_handler_test.go` — 8 тестов (add success/invalid, list, update success/notfound, delete success/notfound, triggers)
- `learning_handler_test.go` — 10 тестов (create success/invalid, get success/notfound, update, delete success/notfound, search, similar, by-experiment)
- `experiment_handler_test.go` — 11 тестов (create, list, getbyid success/notfound, submit-review success/notowner, review approve/reject/self/invalid/nocomment)
- `user_handler_test.go` — 6 тестов (create, list, getbyid success/notfound, updaterole success/notfound)
- `decide_handler_test.go`, `event_handler_test.go`, `report_handler_test.go`, `system_handler_test.go`

**Usecase (internal/usecase):**
- `experiment_lifecycle_uc_test.go` — 23 теста (start, start-active-on-flag, pause, pause-not-running, resume, complete, complete-no-comment, complete-conclusion-type, archive, reopen, submit-weights-sum/no-control/multiple-controls, submit-forbidden, review approved/rejected/invalid/owner-cannot)
- `guardrail_uc_test.go` — 13 тестов (+ check-no-breach, check-breach-rollback)
- `flag_uc_test.go`, `learning_uc_test.go`, `decide_uc_test.go`, `decide_conflict_integration_test.go`, `conflict_test.go`, `metric_uc_test.go`, `experiment_uc_test.go`, `event_type_uc_test.go`, `report_uc_test.go`, `user_uc_test.go`, `approver_group_uc_test.go`, `event_uc_test.go`

**Domain (internal/domain):**
- `experiment_test.go` — 5 тестов (+ all-valid-transitions, all-invalid-transitions)
- `feature_flag_test.go` — 5 тестов (+ all-5-types, integer-float-reject, unknown-type)
- `event_test.go` — 6 тестов (+ all-fields-missing, zero-timestamp, valid-event)
- `targeting_test.go`, `learning_test.go`, `user_test.go`, `review_test.go`

**Прочее:** `internal/config/config_test.go`, `internal/middleware/auth_test.go`, `internal/middleware/request_id_test.go`, `pkg/hasher/hasher_test.go`

## 3. Тестовые наборы

### 3.1 Domain-слой (`internal/domain`)

| Тест | Тип | Что проверяет |
|---|---|---|
| `TestExperiment_Validate` | Negative | Валидация: пустое имя, флаг, статус, owner, audience |
| `TestExperimentStatus_ValidTransition` | Positive/Negative | Все допустимые и запрещённые переходы state machine |
| `TestValidTransition_AllValid`, `TestValidTransition_AllInvalid` | Positive/Negative | ВСЕ допустимые и запрещённые переходы (all-valid, all-invalid) |
| `TestValidExperimentStatus` | Positive/Negative | Проверка допустимых и недопустимых статусов |
| `TestFeatureFlag_Validate` | Positive/Negative | Валидация флагов: string/number/boolean, type mismatch |
| `TestValidateValueType` | Positive/Negative | Проверка типов значений: string, number, boolean |
| `TestValidateValueType_AllTypes`, `TestValidateValueType_Integer_FloatValue`, `TestValidateValueType_Unknown` | Positive/Negative | Все 5 типов (string, number, integer, float, boolean), integer+float→ошибка, unknown→ошибка |
| `TestIncomingEvent_Validate` | Negative | Отсутствие обязательных полей: id, event_type, decision_id, subject_id |
| `TestValidate_AllFieldsMissing`, `TestValidate_ZeroTimestamp`, `TestValidate_ValidEvent` | Negative/Positive | Пустой event→ошибка, zero timestamp→ошибка, валидный event→nil |
| `TestEventType_ValidateEventProperties` | Positive/Negative | Required fields, field type validation (string, number, boolean, object, array) |
| `TestTargetingRule_Evaluate` | Positive/Negative | Targeting: eq, AND, OR, NOT, IN, gt, пустое правило |

### 3.2 UseCase-слой (`internal/usecase`)

| Тест | Тип | Что проверяет |
|---|---|---|
| `TestDecide_ReturnsDefault_WhenNoExperiment` | Positive | Возврат default при отсутствии эксперимента (B2-1) |
| `TestDecide_ReturnsExisting_WhenIdempotent` | Positive | Идемпотентность decide (B2-4) |
| `TestDecide_ReturnsDefault_WhenMaxActiveExceeded` | Negative | Participation policy: лимит активных экспериментов (B5-6) |
| `TestDecide_ReturnsDefault_WhenCooldownActive` | Negative | Participation policy: cooldown (B5-6) |
| `TestDecide_ReturnsControl_WhenGuardrailRollback` | Positive | Guardrail rollback: возврат контрольного варианта (B5-4) |
| `TestDecide_ReturnsDefault_WhenTargetingFilterFails` | Negative | Targeting filter: непрошедший таргетинг (B2-2) |
| `TestExperimentCreate_*` | Positive/Negative | Создание эксперимента: валидация, роли, варианты, type mismatch |
| `TestExperimentUpdate_*` | Negative | Обновление: только draft, проверка ролей, config version |
| `Test_Update_Variants` | Positive | Обновление вариантов в draft: новые варианты сохраняются, config_version инкрементируется |
| `TestStart_ReturnsError_*` | Negative | Запуск без approval, невалидный переход (B3-3, B3-4) |
| `TestStart_ActiveExperimentOnFlag` | Negative | Блокировка запуска при активном эксперименте на флаге |
| `TestPause_NotRunning` | Negative | Pause при не-running статусе |
| `TestComplete_NoComment`, `TestComplete_WithConclusionType` | Negative/Positive | Завершение без комментария→ошибка, с conclusion_type (rollout_winner) |
| `TestSubmitForReview_VariantWeights_*` | Positive/Negative | Сумма весов, no control, multiple controls |
| `TestReopen_*` | Positive/Negative | Reopen: только rejected, проверка owner/admin/forbidden |
| `TestSubmitForReview_*` | Negative | Submit: проверка ролей (B3-5) |
| `TestProcessEventBatch_*` | Positive/Negative | Дедупликация (B4-3), невалидный тип, отсутствие required fields (B4-1, B4-2), атрибуция |
| `TestAddRule_*` | Positive/Negative | Guardrail: только draft, невалидная метрика, успешное добавление |
| `TestCheck_CreatesTrigger_*` | Positive | Guardrail check: превышение порога → trigger (B5-3) |
| `TestCheckGuardrails_NoBreach`, `TestCheckGuardrails_Breach_Rollback` | Positive | Метрика ниже порога→ничего; rollback действие при breach |
| `TestMetricCreate_*` | Positive/Negative | Метрики: валидация name, aggregation_type, дубликаты |
| `TestGetReport_*` | Positive | Отчёт: разбивка по вариантам, фильтр по периоду, zero exposures (B6-1, B6-2) |
| `TestLearning*` | Positive/Negative | Learnings: создание, обновление, поиск, FindSimilar; проверка ролей |

### 3.3 Handler-слой (`internal/handler`)

| Тест | Тип | Что проверяет |
|---|---|---|
| `TestDecideHandler_FullFlow` | Integration | Полный HTTP-цикл decide: запрос → ответ → сохранение decision |
| `TestDecideHandler_MissingSubjectID`, `TestDecideHandler_MissingFlagKeys`, `TestDecideHandler_InvalidJSON` | Negative | Валидация входных данных: 400 при отсутствии обязательных полей, невалидный JSON |
| `TestEventHandler_ProcessBatch_*` | Integration/Negative | Batch events: успех, невалидный тип, дедупликация, bad JSON |
| `TestReportHandler_GetMetricCatalog`, `TestReportHandler_GetReport_Success`, `TestReportHandler_GetReport_NotFound` | Integration/Negative | Каталог метрик (200), отчёт по эксперименту (200), несуществующий эксперимент (404) |
| `TestFlagHandler_*`, `TestCreateFlag_*`, `TestGetFlag_*`, `TestListFlags_*`, `TestUpdateFlag_*`, `TestUpdateDefault_*`, `TestDeleteFlag_*` | Integration/Negative | CRUD flags: create success/invalid/duplicate, get success/notfound, list, update success/notfound, update default success/invalid, delete success/notfound/active (14 тестов) |
| `TestAddGuardrail_*`, `TestListGuardrails_*`, `TestUpdateGuardrail_*`, `TestDeleteGuardrail_*`, `TestListTriggers_*` | Integration/Negative | Guardrails: add success/invalid, list, update success/notfound, delete success/notfound, triggers (8 тестов) |
| `TestCreateLearning_*`, `TestGetLearning_*`, `TestUpdateLearning_*`, `TestDeleteLearning_*`, `TestSearchLearnings_*`, `TestFindSimilar_*`, `TestGetByExperimentID_*` | Integration/Negative | Learnings: create, get, update, delete, search, similar, by-experiment (10 тестов) |
| `TestExperimentHandler_GetByID_*`, `TestSubmitForReview_*`, `TestReview_*` | Integration/Negative | Experiment: get success/notfound, submit-review success/notowner, review approve/reject/self/invalid/nocomment |
| `TestUserHandler_GetByID_*`, `TestUserHandler_UpdateRole_*` | Integration/Negative | User: get success/notfound, update role success/notfound |

### 3.4 Middleware (`internal/middleware`)

| Тест | Тип | Что проверяет |
|---|---|---|
| `TestAuth_*` | Positive | Установка user_id/user_role из заголовков |
| `TestRequireRole_*` | Positive/Negative | Проверка ролей: совпадение, несовпадение, пустая роль |

### 3.5 Hasher (`pkg/hasher`)

| Тест | Тип | Что проверяет |
|---|---|---|
| `TestAssignBucket_Deterministic` | Positive | FNV-32a детерминизм: одинаковый вход → одинаковый bucket (B2-4) |
| `TestAssignBucket_SpreadAcrossRange` | Positive | Равномерность распределения: >10 уникальных бакетов на 1000 субъектов (B2-5) |
| `TestSelectVariant_*` | Positive/Negative | Выбор варианта: внутри/вне audience |

## 4. Типы тестов

- **Unit-тесты domain:** валидация моделей (experiment, feature_flag, event, learning), переходы статусов (all-valid, all-invalid), таргетинг (12 операторов), типы значений (string, number, integer, float, boolean)
- **Unit-тесты usecase:** бизнес-логика decide, lifecycle, events, guardrails, conflicts, learnings, reports, flag, user, event_type, approver_group, metric
- **Unit-тесты handler:** HTTP-слой через httptest — flags, experiments, decide, events, reports, guardrails, learnings, users
- **Интеграционные тесты:** decide + conflict resolution (`decide_conflict_integration_test.go`)
- **Негативные тесты:** невалидные данные, отсутствующие сущности (404), нарушения бизнес-правил (403, 400), дубликаты (409)

## 5. Ограничения

- Тесты repository-слоя (PostgreSQL) не запускаются без БД → не включены в CI-покрытие
- Handler-покрытие 40%: часть endpoint-ов покрыта через httptest; основная логика тестируется в usecase
- Нагрузочные/стресс-тесты не входят в текущий набор

## 6. Воспроизведение

```bash
# Клонировать репозиторий
# Запустить тесты (Docker и БД не нужны)
go test ./... -v -cover
```

Все тесты выполняются без внешних зависимостей (PostgreSQL, Docker) — используются in-memory моки.
