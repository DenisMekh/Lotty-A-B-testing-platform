# Lotty: Точечное демо — Дополнительный функционал (C8, C9, C11)

## Предусловие

1. Система запущена, выполнен **полный демо** (`./demo/run_all.sh` или `.\demo\run_all.ps1`).
2. Загрузите переменные:

**Bash:**
```bash
source demo/demo_state.env
```

**PowerShell:**
```powershell
Get-Content demo/demo_state.env | ForEach-Object { if ($_ -match '^(\w+)=(.*)$') { Set-Variable -Name $Matches[1] -Value $Matches[2] } }
```

---

## C11 — Conflict Resolution

**Что проверяем:** два эксперимента в одном domain → decide возвращает `conflicts_resolved`, winner по priority.

### Decide с конфликтующими флагами

**Bash:**
```bash
curl -s -X POST http://localhost/api/v1/decide \
  -H "Content-Type: application/json" \
  -d "{\"subject_id\":\"sub_conflict_01\",\"flag_keys\":[\"$CONFLICT_FLAG_A\",\"$CONFLICT_FLAG_B\"]}"
```

**PowerShell:**
```powershell
$body = "{`"subject_id`":`"sub_conflict_01`",`"flag_keys`":[`"$CONFLICT_FLAG_A`",`"$CONFLICT_FLAG_B`"]}"
curl.exe -s -X POST http://localhost/api/v1/decide `
  -H "Content-Type: application/json" -d $body
```

**Ожидается:** в ответе массив `conflicts_resolved` с полями `domain`, `winner`, `losers`, `policy`.

---

## C9 — Learnings Library

### Создание learning

**Что проверяем:** создание записи learning по завершённому эксперименту.

**Предусловие:** `$EXP_ID_FINAL` — ID эксперимента в статусе `completed` или `archived`.

**Bash:**
```bash
curl -s -X POST http://localhost/api/v1/learnings \
  -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d "{\"experiment_id\":\"$EXP_ID_FINAL\",\"hypothesis\":\"Green button increases conversion\",\"primary_metric\":\"conversion_rate\",\"result\":\"no_effect\",\"result_comment\":\"No significant difference\",\"notes\":\"Short insights\",\"tags\":[\"button\",\"checkout\"]}"
```

**PowerShell:**
```powershell
$body = "{`"experiment_id`":`"$EXP_ID_FINAL`",`"hypothesis`":`"Green button`",`"primary_metric`":`"conversion_rate`",`"result`":`"no_effect`",`"result_comment`":`"No significant difference`",`"notes`":`"Short insights`",`"tags`":[`"button`",`"checkout`"]}"
curl.exe -s -X POST http://localhost/api/v1/learnings `
  -H "Content-Type: application/json" `
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" -d $body
```

**Ожидается:** JSON с полем `data.id` — это ID созданного learning.

### Удаление learning (сразу после создания)

**Важно:** `EXP_ID_FINAL` уже имеет learning (создан демо) → API вернёт «уже существует». Блок ниже создаёт отдельный эксперимент и learning для проверки delete. Копируйте по шагам.

**Bash — шаг 1 (флаг и эксперимент):**
```bash
curl -s -X POST http://localhost/api/v1/flags -H "Content-Type: application/json" \
  -d "{\"key\":\"del_learn_$RUN_ID\",\"value_type\":\"string\",\"default_value\":\"x\",\"description\":\"temp\"}" >/dev/null
E=$(curl -s -X POST http://localhost/api/v1/experiments -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d "{\"name\":\"DelLearn $RUN_ID\",\"flag_key\":\"del_learn_$RUN_ID\",\"owner_id\":\"$EXP_ID\",\"audience_percentage\":100,\"variants\":[{\"key\":\"c\",\"value\":\"c\",\"weight\":100,\"is_control\":true}]}")
DEL_EXP_ID="${E#*\"id\":\"}" && DEL_EXP_ID="${DEL_EXP_ID%%\",*}"
```

**Bash — шаг 2 (review, start, complete):**
```bash
curl -s -X POST "http://localhost/api/v1/experiments/$DEL_EXP_ID/submit-review" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" >/dev/null
curl -s -X POST "http://localhost/api/v1/experiments/$DEL_EXP_ID/review" -H "Content-Type: application/json" \
  -H "X-User-ID: $APPR_ID" -H "X-User-Role: approver" -d '{"decision":"approved","comment":"ok"}' >/dev/null
curl -s -X POST "http://localhost/api/v1/experiments/$DEL_EXP_ID/start" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" >/dev/null
curl -s -X POST "http://localhost/api/v1/experiments/$DEL_EXP_ID/complete" -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" -d '{"conclusion_type":"no_effect","comment":"ok"}' >/dev/null
```

**Bash — шаг 3 (create learning и delete):**
```bash
LR=$(curl -s -X POST http://localhost/api/v1/learnings -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d "{\"experiment_id\":\"$DEL_EXP_ID\",\"hypothesis\":\"Green button\",\"primary_metric\":\"conversion_rate\",\"result\":\"no_effect\",\"result_comment\":\"OK\",\"notes\":\"Demo\",\"tags\":[\"button\"]}")
tmp="${LR#*\"id\":\"}" && LEARNING_ID="${tmp%%\",*}"
[ -z "$LEARNING_ID" ] && LEARNING_ID=$(printf '%s' "$LR" | sed -n 's/.*"id":"\([0-9a-f-]\{36\}\)".*/\1/p')
[ -n "$LEARNING_ID" ] && curl -s -o /dev/null -w "%{http_code}" -X DELETE "http://localhost/api/v1/learnings/$LEARNING_ID" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter"
```

**PowerShell — шаг 1:**
```powershell
curl.exe -s -X POST http://localhost/api/v1/flags -H "Content-Type: application/json" -d "{`"key`":`"del_learn_$RUN_ID`",`"value_type`":`"string`",`"default_value`":`"x`",`"description`":`"temp`"}" | Out-Null
$e = curl.exe -s -X POST http://localhost/api/v1/experiments -H "Content-Type: application/json" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" -d "{`"name`":`"DelLearn $RUN_ID`",`"flag_key`":`"del_learn_$RUN_ID`",`"owner_id`":`"$EXP_ID`",`"audience_percentage`":100,`"variants`":[{`"key`":`"c`",`"value`":`"c`",`"weight`":100,`"is_control`":true}]}"
$DEL_EXP_ID = ($e | Select-String -Pattern '"id":"([0-9a-f-]{36})"' | ForEach-Object { $_.Matches.Groups[1].Value } | Select-Object -First 1)
```

**PowerShell — шаг 2:**
```powershell
curl.exe -s -X POST "http://localhost/api/v1/experiments/$DEL_EXP_ID/submit-review" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" | Out-Null
curl.exe -s -X POST "http://localhost/api/v1/experiments/$DEL_EXP_ID/review" -H "Content-Type: application/json" -H "X-User-ID: $APPR_ID" -H "X-User-Role: approver" -d '{\"decision\":\"approved\",\"comment\":\"ok\"}' | Out-Null
curl.exe -s -X POST "http://localhost/api/v1/experiments/$DEL_EXP_ID/start" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" | Out-Null
curl.exe -s -X POST "http://localhost/api/v1/experiments/$DEL_EXP_ID/complete" -H "Content-Type: application/json" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" -d '{\"conclusion_type\":\"no_effect\",\"comment\":\"ok\"}' | Out-Null
```

**PowerShell — шаг 3:**
```powershell
$lr = curl.exe -s -X POST http://localhost/api/v1/learnings -H "Content-Type: application/json" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" -d "{`"experiment_id`":`"$DEL_EXP_ID`",`"hypothesis`":`"Green button`",`"primary_metric`":`"conversion_rate`",`"result`":`"no_effect`",`"result_comment`":`"OK`",`"notes`":`"Demo`",`"tags`":[`"button`"]}"
$LEARNING_ID = ($lr | Select-String -Pattern '"id":"([0-9a-f-]{36})"' | ForEach-Object { $_.Matches.Groups[1].Value } | Select-Object -First 1)
if ($LEARNING_ID) { curl.exe -s -o NUL -w "%{http_code}" -X DELETE "http://localhost/api/v1/learnings/$LEARNING_ID" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" }
```

**Ожидается:** `204` от DELETE.

### Поиск learnings

**Что проверяем:** поиск без параметра возвращает список; с `q` — полнотекстовый поиск.

**Без параметра (все learnings):**
```bash
# Bash
curl -s "http://localhost/api/v1/learnings/search"
```
```powershell
# PowerShell
curl.exe -s "http://localhost/api/v1/learnings/search"
```

**С поисковым запросом (латиница надёжнее кириллицы):**
```bash
# Bash
curl -s "http://localhost/api/v1/learnings/search?q=button"
```
```powershell
# PowerShell
curl.exe -s "http://localhost/api/v1/learnings/search?q=button"
```

**Ожидается:** JSON с массивом `data`. При `q=кнопка` возможна ошибка FTS (зависит от локали PostgreSQL).

### Похожие эксперименты (similar)

**Что проверяем:** рекомендация похожих экспериментов по тегам и метрикам.

**Bash:** `curl -s "http://localhost/api/v1/learnings/similar/$EXP_ID_FINAL?limit=5"`

**PowerShell:** `curl.exe -s "http://localhost/api/v1/learnings/similar/$EXP_ID_FINAL?limit=5"`

**Ожидается:** JSON с массивом `data` (может быть пустым, если нет похожих).

---

## C8 — Grafana и Prometheus

**Что проверяем:** доступность Grafana и Prometheus, наличие метрик Lotty.

### URL-адреса

- **Grafana:** http://localhost:3000 (admin / admin)
- **Prometheus:** http://localhost:9090

### Метрики

**Bash:** `curl -s http://localhost/metrics | grep "^lotty_"`

**PowerShell:** `curl.exe -s http://localhost/metrics | Select-String "^lotty_"`

**Ожидается:** метрики `lotty_decide_requests_total`, `lotty_events_processed_total`, `lotty_guardrail_triggers_total` и др.
