#!/usr/bin/env bash
# LOTTY A/B Platform — демонстрация обязательного функционала (B1–B10)
# Кроссплатформенно: macOS/Linux/Git Bash/WSL (без GNU-специфичных команд)
# Требования: curl, grep; jq опционально
# Сохраняет demo/demo_state.env для demo_additional.sh и MANUAL_*.md

set -e
set -o pipefail

# UTF-8 для корректного вывода русского текста (Git Bash / Windows)
export LANG="${LANG:-en_US.UTF-8}"
export LC_ALL="${LC_ALL:-en_US.UTF-8}"

BASE_URL="${BASE_URL:-http://localhost}"
RUN_ID="${RUN_ID:-$$}"
DEMO_FLAG="demo_flag_${RUN_ID}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEMO_STATE="${DEMO_STATE:-$SCRIPT_DIR/demo_state.env}"
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

_json_id() { echo "$1" | grep -oE '"id":"[0-9a-f-]{36}"' | head -1 | sed 's/"id":"//;s/"$//'; }
_json_val() { echo "$1" | grep -oE "\"$2\":\"[^\"]*\"" | head -1 | cut -d'"' -f4; }
_json_num() { echo "$1" | grep -oE "\"$2\":[0-9]+" | head -1 | cut -d':' -f2; }
_json_user_id() { echo "$1" | sed 's/},{/}\n{/g' | grep "\"username\":\"$2\"" | head -1 | grep -oE '"id":"[0-9a-f-]{36}"' | sed 's/"id":"//;s/"$//'; }

# Ожидание готовности (при отдельном запуске)
echo "⏳ Ожидание готовности системы..."
MAX_WAIT=60
WAITED=0
until curl -sf "$BASE_URL/ready" >/dev/null 2>&1; do
  sleep 2
  WAITED=$((WAITED + 2))
  if [ $WAITED -ge $MAX_WAIT ]; then
    echo -e "${RED}❌ Система не готова за ${MAX_WAIT}с${NC}"
    exit 1
  fi
done
echo "✅ Система готова (${WAITED}с)"
echo ""

echo ""
echo "════════════════════════════════════════════════"
echo "  LOTTY A/B Platform — Обязательный функционал (B1–B10)"
echo "  Base URL: $BASE_URL | RUN_ID: $RUN_ID"
echo "════════════════════════════════════════════════"
echo ""

# ========== B1 ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  B1-4: Health и Ready check${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo "→ GET /health"
http_health=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/health" 2>/dev/null || echo "000")
echo "← HTTP $http_health"
echo "→ GET /ready"
http_ready=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/ready" 2>/dev/null || echo "000")
echo "← HTTP $http_ready"
if [ "$http_health" != "200" ]; then
  echo -e "${RED}❌ /health = $http_health${NC}"
  exit 1
fi
if [ "$http_ready" != "200" ]; then
  echo -e "${RED}❌ /ready = $http_ready${NC}"
  exit 1
fi
echo -e "${GREEN}✅ B1: Система готова${NC}"
echo ""

# ========== Подготовка ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  Подготовка: пользователи, флаги${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
USERS_JSON=$(curl -s "$BASE_URL/api/v1/users")
EXP_ID=$(_json_user_id "$USERS_JSON" "experimenter_user")
APPR_ID=$(_json_user_id "$USERS_JSON" "approver_user")
if [ -z "$EXP_ID" ]; then
  CR=$(curl -s -X POST "$BASE_URL/api/v1/users" -H "Content-Type: application/json" -H "X-User-Role: admin" -d '{"username":"demo_exp","role":"experimenter"}')
  EXP_ID=$(_json_id "$CR")
fi
if [ -z "$APPR_ID" ]; then
  CR=$(curl -s -X POST "$BASE_URL/api/v1/users" -H "Content-Type: application/json" -H "X-User-Role: admin" -d '{"username":"demo_appr","role":"approver"}')
  APPR_ID=$(_json_id "$CR")
fi
echo "  Experimenter: $EXP_ID | Approver: $APPR_ID"
curl -s -X POST "$BASE_URL/api/v1/approver-groups" -H "Content-Type: application/json" -H "X-User-Role: admin" \
  -d "{\"experimenter_id\":\"$EXP_ID\",\"min_approvals\":1,\"approver_ids\":[\"$APPR_ID\"]}" >/dev/null 2>&1 || true

curl -s -X POST "$BASE_URL/api/v1/flags" -H "Content-Type: application/json" \
  -d "{\"key\":\"$DEMO_FLAG\",\"value_type\":\"string\",\"default_value\":\"default\",\"description\":\"Demo flag\"}" | grep -q '"key"' && echo "  Флаг $DEMO_FLAG создан" || true

echo ""
echo -e "${CYAN}--- B1-6: Удаление фича-флага ---${NC}"
TEMP_FLAG="temp_delete_flag_${RUN_ID}"
curl -s -X POST "$BASE_URL/api/v1/flags" -H "Content-Type: application/json" \
  -d "{\"key\":\"${TEMP_FLAG}\",\"value_type\":\"boolean\",\"default_value\":true,\"description\":\"Флаг для демо удаления\"}" | grep -q '"key"' && echo -e "${GREEN}✔ Флаг создан${NC}"
HTTP_DEL=$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$BASE_URL/api/v1/flags/${TEMP_FLAG}")
echo "  DELETE /flags/${TEMP_FLAG} → HTTP $HTTP_DEL"
if [ "$HTTP_DEL" = "204" ]; then
  echo -e "${GREEN}✅ Флаг удалён (204 No Content)${NC}"
elif [ "$HTTP_DEL" = "500" ] || [ "$HTTP_DEL" = "400" ]; then
  echo -e "${YELLOW}  (500/400 — возможна ссылка на флаг в БД от предыдущего прогона; CLEAN_DEMO=1 для чистой проверки)${NC}"
fi
echo ""

# ========== B2-1 ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  B2-1: Default при отсутствии эксперимента${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo "→ POST /decide (флаг без running эксперимента)"
DECIDE_DEFAULT=$(curl -s -X POST "$BASE_URL/api/v1/decide" -H "Content-Type: application/json" \
  -d "{\"subject_id\":\"sub_001\",\"flag_keys\":[\"$DEMO_FLAG\"]}")
reason=$(_json_val "$DECIDE_DEFAULT" "reason")
value=$(_json_val "$DECIDE_DEFAULT" "value")
echo "← Ответ: reason=$reason, value=$value"
if [ "$reason" = "default" ] && [ "$value" = "default" ]; then
  echo -e "${GREEN}✅ Получено reason=\"default\" — корректно${NC}"
else
  echo -e "${YELLOW}  Ожидались reason=default, value=default${NC}"
fi
echo ""

# ========== B2-3, B2-4, B2-5: Создание эксперимента ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  B2-3/B2-4: Эксперимент, вариант, детерминизм${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo "  1. Создание эксперимента (draft)..."
EXP_CREATE=$(curl -s -X POST "$BASE_URL/api/v1/experiments" -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d "{\"name\":\"Demo $RUN_ID\",\"flag_key\":\"$DEMO_FLAG\",\"owner_id\":\"$EXP_ID\",\"audience_percentage\":100,\"variants\":[{\"key\":\"control\",\"value\":\"control\",\"weight\":50,\"is_control\":true},{\"key\":\"test\",\"value\":\"test\",\"weight\":50,\"is_control\":false}]}")
EXP_ID_FINAL=$(_json_id "$EXP_CREATE")
[ -z "$EXP_ID_FINAL" ] && echo "  Ошибка создания" && exit 1
echo "  Experiment ID: $EXP_ID_FINAL"

echo "  2. Guardrail (draft)..."
curl -s -X POST "$BASE_URL/api/v1/experiments/$EXP_ID_FINAL/guardrails" \
  -H "Content-Type: application/json" -H "X-User-Role: experimenter" \
  -d '{"metric_key":"error_rate","threshold":0.05,"window_minutes":10,"action":"pause"}' >/dev/null 2>&1 || true

echo "  3. draft → in_review → approved → running"
curl -s -X POST "$BASE_URL/api/v1/experiments/$EXP_ID_FINAL/submit-review" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" >/dev/null
curl -s -X POST "$BASE_URL/api/v1/experiments/$EXP_ID_FINAL/review" \
  -H "Content-Type: application/json" -H "X-User-ID: $APPR_ID" -H "X-User-Role: approver" \
  -d '{"decision":"approved","comment":"ok"}' >/dev/null
START_RESP=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/api/v1/experiments/$EXP_ID_FINAL/start" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter")
echo "  Start HTTP: $START_RESP"
[ "$START_RESP" != "200" ] && echo -e "${YELLOW}  Start вернул $START_RESP (флаг мог быть занят)${NC}"

echo "  4. Decide с активным экспериментом (subject=sub_det)..."
DECIDE1=$(curl -s -X POST "$BASE_URL/api/v1/decide" -H "Content-Type: application/json" \
  -d "{\"subject_id\":\"sub_det\",\"flag_keys\":[\"$DEMO_FLAG\"]}")
reason1=$(_json_val "$DECIDE1" "reason")
val1=$(_json_val "$DECIDE1" "value")
dec_id1=$(_json_val "$DECIDE1" "decision_id")
echo "  reason=$reason1, value=$val1, decision_id=$dec_id1"
[ "$reason1" = "experiment" ] && echo -e "${GREEN}✅ B2-3: variant (подходящий субъект)${NC}" || echo -e "${YELLOW}  reason=$reason1${NC}"

echo "  5. Повторный decide — детерминизм..."
DECIDE2=$(curl -s -X POST "$BASE_URL/api/v1/decide" -H "Content-Type: application/json" \
  -d "{\"subject_id\":\"sub_det\",\"flag_keys\":[\"$DEMO_FLAG\"]}")
dec_id2=$(_json_val "$DECIDE2" "decision_id")
val2=$(_json_val "$DECIDE2" "value")
if [ "$dec_id1" = "$dec_id2" ] && [ "$val1" = "$val2" ]; then
  echo -e "${GREEN}✅ B2-4: детерминизм (тот же subject → тот же результат)${NC}"
else
  echo "  dec_id1=$dec_id1, dec_id2=$dec_id2"
fi
echo ""

# ========== B2-5 ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  B2-5: Распределение по весам (20+ decide)${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
control_cnt=0
test_cnt=0
i=1
while [ $i -le 20 ]; do
  D=$(curl -s -X POST "$BASE_URL/api/v1/decide" -H "Content-Type: application/json" \
    -d "{\"subject_id\":\"sub_dist_$i\",\"flag_keys\":[\"$DEMO_FLAG\"]}")
  v=$(_json_val "$D" "value")
  case "$v" in
    control) control_cnt=$((control_cnt + 1));;
    test)    test_cnt=$((test_cnt + 1));;
  esac
  i=$((i + 1))
done
echo "  control=$control_cnt, test=$test_cnt (ожидается ~10/10 при 50/50)"
if [ $control_cnt -gt 0 ] && [ $test_cnt -gt 0 ]; then
  echo -e "${GREEN}✅ B2-5: распределение по весам продемонстрировано${NC}"
else
  echo -e "${YELLOW}  Один вариант = 0 (малая выборка)${NC}"
fi
echo ""

# ========== B2-2 ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  B2-2: Default при непрохождении таргетинга${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
TARGET_FLAG="target_flag_${RUN_ID}"
curl -s -X POST "$BASE_URL/api/v1/flags" -H "Content-Type: application/json" \
  -d "{\"key\":\"$TARGET_FLAG\",\"value_type\":\"string\",\"default_value\":\"def\"}" >/dev/null 2>&1 || true
TARGET_EXP=$(curl -s -X POST "$BASE_URL/api/v1/experiments" -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d "{\"name\":\"Target $RUN_ID\",\"flag_key\":\"$TARGET_FLAG\",\"owner_id\":\"$EXP_ID\",\"audience_percentage\":100,\"targeting_rules\":{\"operator\":\"AND\",\"conditions\":[{\"attribute\":\"country\",\"op\":\"==\",\"value\":\"RU\"}]},\"variants\":[{\"key\":\"control\",\"value\":\"x\",\"weight\":100,\"is_control\":true}]}")
TARGET_ID=$(_json_id "$TARGET_EXP")
if [ -n "$TARGET_ID" ]; then
  curl -s -X POST "$BASE_URL/api/v1/experiments/$TARGET_ID/submit-review" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" >/dev/null
  curl -s -X POST "$BASE_URL/api/v1/experiments/$TARGET_ID/review" \
    -H "Content-Type: application/json" -H "X-User-ID: $APPR_ID" -H "X-User-Role: approver" -d '{"decision":"approved","comment":"ok"}' >/dev/null
  curl -s -X POST "$BASE_URL/api/v1/experiments/$TARGET_ID/start" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" >/dev/null
  DEC_TARGET=$(curl -s -X POST "$BASE_URL/api/v1/decide" -H "Content-Type: application/json" \
    -d "{\"subject_id\":\"sub_no_country\",\"attributes\":{\"country\":\"DE\"},\"flag_keys\":[\"$TARGET_FLAG\"]}")
  r=$(_json_val "$DEC_TARGET" "reason")
  echo "  Субъект country=DE (не RU) → reason=$r"
  [ "$r" = "default" ] && echo -e "${GREEN}✅ B2-2: default (таргетинг не пройден)${NC}"
fi
echo ""

# ========== B3 ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  B3: Lifecycle, блокировки${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo "  B3-3: Start без одобрения блокируется"
B3_FLAG="b3test_flag_${RUN_ID}"
curl -s -X POST "$BASE_URL/api/v1/flags" -H "Content-Type: application/json" \
  -d "{\"key\":\"$B3_FLAG\",\"value_type\":\"string\",\"default_value\":\"x\"}" >/dev/null 2>&1 || true
DRAFT_EXP=$(curl -s -X POST "$BASE_URL/api/v1/experiments" -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d "{\"name\":\"B3 Test $RUN_ID\",\"flag_key\":\"$B3_FLAG\",\"owner_id\":\"$EXP_ID\",\"audience_percentage\":50,\"variants\":[{\"key\":\"control\",\"value\":\"c\",\"weight\":50,\"is_control\":true}]}")
DRAFT_ID=$(_json_id "$DRAFT_EXP")
if [ -n "$DRAFT_ID" ]; then
  curl -s -X POST "$BASE_URL/api/v1/experiments/$DRAFT_ID/submit-review" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" >/dev/null
  echo "  Автор пытается ревьюить свой эксперимент..."
  AUTH_REVIEW_HTTP=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/api/v1/experiments/$DRAFT_ID/review" \
    -H "Content-Type: application/json" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
    -d '{"decision":"approved","comment":"self"}')
  echo "  Review от автора → HTTP $AUTH_REVIEW_HTTP"
  if [ "$AUTH_REVIEW_HTTP" = "400" ] || [ "$AUTH_REVIEW_HTTP" = "403" ]; then
    echo -e "${GREEN}✅ Автор не может ревьюить — ошибка${NC}"
  fi
  echo "  Start без approve..."
  START_ERR=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/api/v1/experiments/$DRAFT_ID/start" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter")
  echo "  Start без approve → HTTP $START_ERR"
  [ "$START_ERR" = "400" ] && echo -e "${GREEN}✅ B3-3: блокировка start без одобрения${NC}"
fi
echo ""

# ========== B4 ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  B4: События, атрибуция, дедупликация${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
DECISION_ID=$(_json_val "$DECIDE1" "decision_id")
EVT_ID="evt-exposure-${RUN_ID}-1"
echo "  B4-1: Валидное событие exposure"
EV_BATCH=$(curl -s -X POST "$BASE_URL/api/v1/events/batch" -H "Content-Type: application/json" \
  -d "{\"events\":[{\"id\":\"$EVT_ID\",\"event_type\":\"exposure\",\"decision_id\":\"$DECISION_ID\",\"subject_id\":\"sub_det\",\"event_timestamp\":\"2026-02-21T12:00:00Z\",\"properties\":{}}]}")
proc=$(_json_num "$EV_BATCH" "processed")
dup=$(_json_num "$EV_BATCH" "duplicates")
echo "  processed=$proc, duplicates=$dup"
[ "$proc" = "1" ] && echo -e "${GREEN}✅ B4: событие принято${NC}"

echo "  B4-3: Дедупликация (тот же event id)..."
EV_DUP=$(curl -s -X POST "$BASE_URL/api/v1/events/batch" -H "Content-Type: application/json" \
  -d "{\"events\":[{\"id\":\"$EVT_ID\",\"event_type\":\"exposure\",\"decision_id\":\"$DECISION_ID\",\"subject_id\":\"sub_det\",\"event_timestamp\":\"2026-02-21T12:00:00Z\",\"properties\":{}}]}")
dup=$(_json_num "$EV_DUP" "duplicates")
echo "  duplicates=$dup"
[ "$dup" = "1" ] && echo -e "${GREEN}✅ B4-3: дедупликация${NC}"

echo "  B4-2: Невалидное событие (пустой decision_id)..."
EV_INV=$(curl -s -X POST "$BASE_URL/api/v1/events/batch" -H "Content-Type: application/json" \
  -d '{"events":[{"id":"evt-inv-1","event_type":"exposure","decision_id":"","subject_id":"s1","event_timestamp":"2026-02-21T12:00:00Z","properties":{}}]}')
rej=$(_json_num "$EV_INV" "rejected")
echo "  rejected=$rej"
[ "$rej" != "0" ] && echo -e "${GREEN}✅ B4-2: отклонено${NC}"
echo ""

# ========== B5 ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  B5: Guardrail CRUD, participation policy${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
curl -s "$BASE_URL/api/v1/experiments/$EXP_ID_FINAL/guardrails" | grep -q "metric_key" && echo -e "${GREEN}✅ B5: metric_key, threshold${NC}" || true
echo ""

# ========== B6 ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  B6: Report, complete с conclusion_type и comment${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
REPORT=$(curl -s "$BASE_URL/api/v1/experiments/$EXP_ID_FINAL/report?from=2025-01-01T00:00:00Z&to=2030-12-31T23:59:59Z")
echo "$REPORT" | grep -q "variants" && echo -e "${GREEN}✅ B6: отчёт по вариантам и периоду${NC}"

echo "  B6-4/B6-5: complete (no_effect + comment)..."
COMPLETE_RESP=$(curl -s -X POST "$BASE_URL/api/v1/experiments/$EXP_ID_FINAL/complete" \
  -H "Content-Type: application/json" -H "X-User-ID: $EXP_ID" -H "X-User-Role: experimenter" \
  -d '{"conclusion_type":"no_effect","comment":"Demo: no significant difference"}')
if echo "$COMPLETE_RESP" | grep -q '"status":"completed"'; then
  echo -e "${GREEN}✅ B6: исход зафиксирован (rollout/rollback/no_effect + comment)${NC}"
else
  echo "  Ответ: $COMPLETE_RESP"
  echo -e "${YELLOW}  Complete: эксперимент должен быть running/paused${NC}"
fi
echo ""

# ========== B7-B10 ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  B7: Swagger, метрики${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo "  $BASE_URL/swagger/index.html"
curl -s "$BASE_URL/metrics" | grep "lotty_decide" | head -1 || true
echo ""
echo -e "${CYAN}  B8: make test-cov${NC}"
make -s test-cov 2>/dev/null || make -s test 2>/dev/null | tail -2 || true
echo ""
echo -e "${CYAN}  B9: Метрики${NC}"
curl -s "$BASE_URL/metrics" | grep "^lotty_" | head -3
echo ""
echo -e "${CYAN}  B10: lint, fmt${NC}"
make -s lint 2>/dev/null && echo "  lint OK" || true
make -s fmt-check 2>/dev/null && echo "  fmt OK" || true

# Сохраняем состояние для demo_additional.sh и MANUAL_*.md
{
  echo "RUN_ID=$RUN_ID"
  echo "BASE_URL=$BASE_URL"
  echo "DEMO_FLAG=$DEMO_FLAG"
  echo "EXP_ID=$EXP_ID"
  echo "APPR_ID=$APPR_ID"
  echo "EXP_ID_FINAL=$EXP_ID_FINAL"
  echo "DECISION_ID=$DECISION_ID"
} > "$DEMO_STATE"
echo ""
echo "  Состояние сохранено: $DEMO_STATE"

echo ""
echo "════════════════════════════════════════════════"
echo -e "${GREEN}  DEMO REQUIRED (B1–B10) ЗАВЕРШЕНО${NC}"
echo "════════════════════════════════════════════════"
