# Lotty: Точечное демо — Обязательный функционал (B1–B10)

## Предусловие

1. Система запущена: `docker compose up --build -d`
2. Загрузите переменные из последнего прогона:

**Bash / Git Bash:**
```bash
source demo/demo_state.env
```

**PowerShell:**
```powershell
Get-Content demo/demo_state.env | ForEach-Object { if ($_ -match '^(\w+)=(.*)$') { Set-Variable -Name $Matches[1] -Value $Matches[2] } }
```

> **Важно:** `demo_state.env` создаётся после `./demo/run_all.sh`. После полного демо эксперимент уже **completed** — команды B2-3/4/5 вернут `default`, B6 complete вернёт ошибку. Для проверки variant/complete запускайте команды **до** полного демо или используйте новый эксперимент (B3).

---

## B1 — Запуск и готовность

### B1: Health

**Что проверяем:** сервис отвечает без проверки БД.

| Shell | Команда |
|-------|---------|
| Bash | `curl -s http://localhost/health` |
| PowerShell | `curl.exe -s http://localhost/health` |

**Ожидается:** `{"status":"ok"}`

### B1: Ready

**Что проверяем:** сервис готов (БД доступна).

| Shell | Команда |
|-------|---------|
| Bash | `curl -s http://localhost/ready` |
| PowerShell | `curl.exe -s http://localhost/ready` |

**Ожидается:** `{"status":"ok"}`

---

## B2 — Feature Flags

### B2-1: Default без активного эксперимента

**Что проверяем:** флаг без running-эксперимента возвращает default.

**Bash:**
```bash
curl -s -X POST http://localhost/api/v1/decide \
  -H "Content-Type: application/json" \
  -d "{\"subject_id\":\"manual-user\",\"flag_keys\":[\"$DEMO_FLAG\"]}"
```

**PowerShell:**
```powershell
curl.exe -s -X POST http://localhost/api/v1/decide `
  -H "Content-Type: application/json" `
  -d "{`"subject_id`":`"manual-user`",`"flag_keys`":[`"$DEMO_FLAG`"]}"
```

**Ожидается:** `reason:"default"`, `value` — default_value флага.

### B2-2: Default при непрохождении таргетинга

**Что проверяем:** субъект не подходит под правила (country≠RU) → default.

**Bash:**
```bash
curl -s -X POST http://localhost/api/v1/decide \
  -H "Content-Type: application/json" \
  -d "{\"subject_id\":\"sub_no_country\",\"attributes\":{\"country\":\"DE\"},\"flag_keys\":[\"target_flag_$RUN_ID\"]}"
```

**PowerShell:**
```powershell
curl.exe -s -X POST http://localhost/api/v1/decide `
  -H "Content-Type: application/json" `
  -d "{`"subject_id`":`"sub_no_country`",`"attributes`":{`"country`":`"DE`"},`"flag_keys`":[`"target_flag_$RUN_ID`"]}"
```

**Ожидается:** `reason:"default"`.

### B2-3: Variant при эксперименте

**Что проверяем:** эксперимент в running → decide возвращает variant (control/test).

**Предусловие:** эксперимент в статусе `running` (до вызова complete).

**Bash:**
```bash
curl -s -X POST http://localhost/api/v1/decide \
  -H "Content-Type: application/json" \
  -d "{\"subject_id\":\"sub_det\",\"flag_keys\":[\"$DEMO_FLAG\"]}"
```

**PowerShell:**
```powershell
curl.exe -s -X POST http://localhost/api/v1/decide `
  -H "Content-Type: application/json" `
  -d "{`"subject_id`":`"sub_det`",`"flag_keys`":[`"$DEMO_FLAG`"]}"
```

**Ожидается:** `reason:"experiment"`, `value` — "control" или "test".

### B2-4: Детерминизм

**Что проверяем:** повторный decide с тем же subject_id → тот же decision_id.

**Bash:** повторите команду B2-3 дважды — `decision_id` должен совпадать.

### B2-5: Распределение по весам

**Что проверяем:** при 50/50 — примерно половина control, половина test.

**Bash:**
```bash
for i in $(seq 1 20); do
  curl -s -X POST http://localhost/api/v1/decide \
    -H "Content-Type: application/json" \
    -d "{\"subject_id\":\"sub_dist_$i\",\"flag_keys\":[\"$DEMO_FLAG\"]}"
  echo ""
done
```

**PowerShell:**
```powershell
1..20 | ForEach-Object {
  curl.exe -s -X POST http://localhost/api/v1/decide `
    -H "Content-Type: application/json" `
    -d "{`"subject_id`":`"sub_dist_$_`",`"flag_keys`":[`"$DEMO_FLAG`"]}"
  Write-Host ""
}
```

---

## B3 — Lifecycle эксперимента

### B3: Полный цикл draft → in_review → approved → running

**Что проверяем:** создание и проведение эксперимента через review.

**Шаг 1 — Создать флаг:**
```bash
# Bash
curl -s -X POST http://localhost/api/v1/flags -H "Content-Type: application/json" \
  -d "{\"key\":\"manual_flag_$RUN_ID\",\"value_type\":\"string\",\"default_value\":\"x\",\"description\":\"Ручное демо\"}"
```
```powershell
# PowerShell
curl.exe -s -X POST http://localhost/api/v1/flags -H "Content-Type: application/json" `
  -d "{`"key`":`"manual_flag_$RUN_ID`",`"value_type`":`"string`",`"default_value`":`"x`",`"description`":`"Ручное демо`"}"
```

**Шаг 2 — Создать эксперимент:**
```bash
# Bash
RESP=$(curl -s -X POST http://localhost/api/v1/experiments \
  -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d "{\"name\":\"Manual Demo\",\"flag_key\":\"manual_flag_$RUN_ID\",\"owner_id\":\"$EXP_ID\",\"audience_percentage\":100,\"variants\":[{\"key\":\"control\",\"value\":\"c\",\"weight\":50,\"is_control\":true},{\"key\":\"test\",\"value\":\"t\",\"weight\":50,\"is_control\":false}]}")
MANUAL_EXP_ID=$(echo "$RESP" | grep -oE '"id":"[0-9a-f-]{36}"' | head -1 | sed 's/"id":"//;s/"$//')
echo "Experiment ID: $MANUAL_EXP_ID"
```
```powershell
# PowerShell
$resp = curl.exe -s -X POST http://localhost/api/v1/experiments `
  -H "Content-Type: application/json" `
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" `
  -d "{`"name`":`"Manual Demo`",`"flag_key`":`"manual_flag_$RUN_ID`",`"owner_id`":`"$EXP_ID`",`"audience_percentage`":100,`"variants`":[{`"key`":`"control`",`"value`":`"c`",`"weight`":50,`"is_control`":true},{`"key`":`"test`",`"value`":`"t`",`"weight`":50,`"is_control`":false}]}"
$MANUAL_EXP_ID = ($resp | Select-String -Pattern '"id":"([0-9a-f-]{36})"' | ForEach-Object { $_.Matches.Groups[1].Value })
Write-Host "Experiment ID: $MANUAL_EXP_ID"
```

**Шаг 3 — Submit for review:**
```bash
# Bash (подставьте $MANUAL_EXP_ID)
curl -s -X POST "http://localhost/api/v1/experiments/$MANUAL_EXP_ID/submit-review" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter"
```
```powershell
# PowerShell
curl.exe -s -X POST "http://localhost/api/v1/experiments/$MANUAL_EXP_ID/submit-review" `
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter"
```

**Шаг 4 — Review (от APPR_ID, не от автора):**
```bash
# Bash
curl -s -X POST "http://localhost/api/v1/experiments/$MANUAL_EXP_ID/review" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: $APPR_ID" -H "X-User-Role: approver" \
  -d '{"decision":"approved","comment":"ok"}'
```
```powershell
# PowerShell
curl.exe -s -X POST "http://localhost/api/v1/experiments/$MANUAL_EXP_ID/review" `
  -H "Content-Type: application/json" `
  -H "X-User-ID: $APPR_ID" -H "X-User-Role: approver" `
  -d '{\"decision\":\"approved\",\"comment\":\"ok\"}'
```

**Шаг 5 — Start:**
```bash
# Bash
curl -s -X POST "http://localhost/api/v1/experiments/$MANUAL_EXP_ID/start" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter"
```
```powershell
# PowerShell
curl.exe -s -X POST "http://localhost/api/v1/experiments/$MANUAL_EXP_ID/start" `
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter"
```

### B3: Автор не может ревьюить

**Что проверяем:** владелец эксперимента не может сам одобрить его.

**Предусловие:** эксперимент в `in_review` (после submit-review, до review). Используйте `$MANUAL_EXP_ID` из шагов выше или `$EXP_ID_FINAL` если есть эксперимент в in_review.

**Bash:**
```bash
curl -s -o /dev/null -w "%{http_code}" -X POST "http://localhost/api/v1/experiments/$EXP_ID_FINAL/review" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d '{"decision":"approved","comment":"self"}'
```

**PowerShell:**
```powershell
curl.exe -s -o NUL -w "%{http_code}" -X POST "http://localhost/api/v1/experiments/$EXP_ID_FINAL/review" `
  -H "Content-Type: application/json" `
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" `
  -d '{\"decision\":\"approved\",\"comment\":\"self\"}'
```

**Ожидается:** HTTP 400 или 403.

### B3-3: Start без одобрения → 400

**Что проверяем:** start без предварительного approve возвращает 400.

**Важно:** нужен отдельный эксперимент — создайте флаг и эксперимент, сделайте submit-review, но **не вызывайте** review. Затем start. Используйте новый `MANUAL_EXP_ID` (не тот, что уже approved/started выше).

```bash
# Bash — флаг и эксперимент (другой ключ для B3-3)
curl -s -X POST http://localhost/api/v1/flags -H "Content-Type: application/json" \
  -d "{\"key\":\"b33_flag_$RUN_ID\",\"value_type\":\"string\",\"default_value\":\"x\",\"description\":\"B3-3 test\"}"
RESP2=$(curl -s -X POST http://localhost/api/v1/experiments \
  -H "Content-Type: application/json" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d "{\"name\":\"B3-3 Test\",\"flag_key\":\"b33_flag_$RUN_ID\",\"owner_id\":\"$EXP_ID\",\"audience_percentage\":100,\"variants\":[{\"key\":\"control\",\"value\":\"c\",\"weight\":100,\"is_control\":true}]}")
B33_EXP_ID=$(echo "$RESP2" | grep -oE '"id":"[0-9a-f-]{36}"' | head -1 | sed 's/"id":"//;s/"$//')
curl -s -X POST "http://localhost/api/v1/experiments/$B33_EXP_ID/submit-review" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter"
# Start без review — ожидается 400
curl -s -o /dev/null -w "%{http_code}" -X POST "http://localhost/api/v1/experiments/$B33_EXP_ID/start" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter"
```

**Ожидается:** HTTP 400.

---

## B4 — События

### B4-1: Валидное событие exposure

**Что проверяем:** событие с валидным decision_id принимается.

**Предусловие:** `$DECISION_ID` из state (от decide в рамках активного эксперимента).

**Bash:** (используйте уникальный `id`, напр. `evt-manual-$RUN_ID` чтобы избежать дубликатов)
```bash
curl -s -X POST http://localhost/api/v1/events/batch \
  -H "Content-Type: application/json" \
  -d "{\"events\":[{\"id\":\"evt-manual-$RUN_ID\",\"event_type\":\"exposure\",\"decision_id\":\"$DECISION_ID\",\"subject_id\":\"sub_det\",\"event_timestamp\":\"2026-02-21T12:00:00Z\",\"properties\":{}}]}"
```

**PowerShell:**
```powershell
$body = "{`"events`":[{`"id`":`"evt-manual-$RUN_ID`",`"event_type`":`"exposure`",`"decision_id`":`"$DECISION_ID`",`"subject_id`":`"sub_det`",`"event_timestamp`":`"2026-02-21T12:00:00Z`",`"properties`":{}}]}"
curl.exe -s -X POST http://localhost/api/v1/events/batch -H "Content-Type: application/json" -d $body
```

**Ожидается:** `processed:1`, `duplicates:0`.

### B4-3: Дедупликация

**Что проверяем:** повторная отправка того же event id → `duplicates:1`.

Повторите команду B4-1 (тот же `id`). Ожидается: `processed:0`, `duplicates:1`.

### B4-2: Невалидное событие (пустой decision_id)

**Bash:**
```bash
curl -s -X POST http://localhost/api/v1/events/batch \
  -H "Content-Type: application/json" \
  -d '{"events":[{"id":"x","event_type":"exposure","decision_id":"","subject_id":"s1","event_timestamp":"2026-02-21T12:00:00Z","properties":{}}]}'
```

**PowerShell:**
```powershell
curl.exe -s -X POST http://localhost/api/v1/events/batch `
  -H "Content-Type: application/json" `
  -d '{\"events\":[{\"id\":\"x\",\"event_type\":\"exposure\",\"decision_id\":\"\",\"subject_id\":\"s1\",\"event_timestamp\":\"2026-02-21T12:00:00Z\",\"properties\":{}}]}'
```

**Ожидается:** `rejected:1`, в `invalid` — сообщение об ошибке.

---

## B5 — Guardrail

**Что проверяем:** наличие guardrail у эксперимента.

**Bash:** `curl -s "http://localhost/api/v1/experiments/$EXP_ID_FINAL/guardrails"`

**PowerShell:** `curl.exe -s "http://localhost/api/v1/experiments/$EXP_ID_FINAL/guardrails"`

**Ожидается:** JSON с полями `metric_key`, `threshold`, `action`.

---

## B6 — Отчётность

### B6: Report

**Что проверяем:** отчёт по вариантам за период.

**Bash:** `curl -s "http://localhost/api/v1/experiments/$EXP_ID_FINAL/report?from=2025-01-01T00:00:00Z&to=2030-12-31T23:59:59Z"`

**PowerShell:** `curl.exe -s "http://localhost/api/v1/experiments/$EXP_ID_FINAL/report?from=2025-01-01T00:00:00Z&to=2030-12-31T23:59:59Z"`

**Ожидается:** JSON с `variants`, `period`, метриками.

### B6: Complete (завершение эксперимента)

**Что проверяем:** фиксация исхода с conclusion_type и comment.

**Предусловие:** эксперимент в статусе `running` или `paused`. После полного демо эксперимент уже completed — команда вернёт ошибку. Для проверки: запустите только `./demo/demo_required.sh` (без complete в скрипте) или используйте эксперимент из B3.

**Bash:**
```bash
curl -s -X POST "http://localhost/api/v1/experiments/$EXP_ID_FINAL/complete" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d '{"conclusion_type":"no_effect","comment":"Разницы не выявлено"}'
```

**PowerShell:**
```powershell
curl.exe -s -X POST "http://localhost/api/v1/experiments/$EXP_ID_FINAL/complete" `
  -H "Content-Type: application/json" `
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" `
  -d '{\"conclusion_type\":\"no_effect\",\"comment\":\"Разницы не выявлено\"}'
```

**Ожидается:** `{"status":"completed"}` или ошибка, если эксперимент уже завершён.

---

## B7 — Swagger и метрики

Откройте в браузере:
- http://localhost/swagger/index.html
- http://localhost/metrics

---

## B8 — Тестирование

**Bash:** `make test-cov`  
**PowerShell:** `make -s test-cov` (если make доступен)

---

## B9 — Метрики

**Bash:** `curl -s http://localhost/metrics | grep "^lotty_"`  
**PowerShell:** `curl.exe -s http://localhost/metrics | Select-String "^lotty_"`

---

## B10 — Lint и format

**Bash:** `make lint` и `make fmt-check`  
**PowerShell:** `make -s lint` и `make -s fmt-check`
