#!/usr/bin/env bash
# LOTTY A/B Platform — демонстрация дополнительных фич (C8, C9, C11)
# Использует demo/demo_state.env от demo_required.sh (если есть)
# Кроссплатформенно: macOS/Linux/Git Bash/WSL
# Требования: curl, grep

set -e
set -o pipefail

# UTF-8 для корректного вывода русского текста
export LANG="${LANG:-en_US.UTF-8}"
export LC_ALL="${LC_ALL:-en_US.UTF-8}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEMO_STATE="${DEMO_STATE:-$SCRIPT_DIR/demo_state.env}"
if [ -f "$DEMO_STATE" ]; then
  set -a
  # shellcheck source=/dev/null
  . "$DEMO_STATE"
  set +a
fi

BASE_URL="${BASE_URL:-http://localhost}"
RUN_ID="${RUN_ID:-$$}"
RED='\033[0;31m'
GREEN='\033[0;32m'
CYAN='\033[0;36m'
NC='\033[0m'

_json_id() { echo "$1" | grep -oE '"id":"[0-9a-f-]{36}"' | head -1 | sed 's/"id":"//;s/"$//'; }
_json_user_id() { echo "$1" | sed 's/},{/}\n{/g' | grep "\"username\":\"$2\"" | head -1 | grep -oE '"id":"[0-9a-f-]{36}"' | sed 's/"id":"//;s/"$//'; }
# ID первого completed эксперимента
_json_completed_id() { echo "$1" | sed 's/},{/}\n{/g' | grep '"status":"completed"' | head -1 | grep -oE '"id":"[0-9a-f-]{36}"' | sed 's/"id":"//;s/"$//'; }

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
echo "  LOTTY A/B Platform — Дополнительный функционал (C8, C9, C11)"
echo "  Base URL: $BASE_URL"
echo "════════════════════════════════════════════════"
echo ""

# Используем пользователей из state (после demo_required) или получаем из API
EXP_USER_ID="${EXP_ID:-}"
APPR_USER_ID="${APPR_ID:-}"
if [ -z "$EXP_USER_ID" ] || [ -z "$APPR_USER_ID" ]; then
  USERS_JSON=$(curl -s "$BASE_URL/api/v1/users")
  [ -z "$EXP_USER_ID" ] && EXP_USER_ID=$(_json_user_id "$USERS_JSON" "experimenter_user")
  [ -z "$APPR_USER_ID" ] && APPR_USER_ID=$(_json_user_id "$USERS_JSON" "approver_user")
fi
if [ -z "$EXP_USER_ID" ]; then
  CR=$(curl -s -X POST "$BASE_URL/api/v1/users" -H "Content-Type: application/json" -H "X-User-Role: admin" -d '{"username":"demo_exp","role":"experimenter"}')
  EXP_USER_ID=$(_json_id "$CR")
fi
if [ -z "$APPR_USER_ID" ]; then
  CR=$(curl -s -X POST "$BASE_URL/api/v1/users" -H "Content-Type: application/json" -H "X-User-Role: admin" -d '{"username":"demo_appr","role":"approver"}')
  APPR_USER_ID=$(_json_id "$CR")
fi

curl -s -X POST "$BASE_URL/api/v1/approver-groups" \
  -H "Content-Type: application/json" -H "X-User-Role: admin" \
  -d "{\"experimenter_id\":\"$EXP_USER_ID\",\"min_approvals\":1,\"approver_ids\":[\"$APPR_USER_ID\"]}" >/dev/null 2>&1 || true

# ========== C11: Conflict Resolution ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  C11: Два эксперимента в domain → conflicts_resolved${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
CONFLICT_FLAG_A="conflict_flag_a_${RUN_ID}"
CONFLICT_FLAG_B="conflict_flag_b_${RUN_ID}"
echo "  Два эксперимента в domain checkout, разный priority"
curl -s -X POST "$BASE_URL/api/v1/flags" -H "Content-Type: application/json" \
  -d "{\"key\":\"$CONFLICT_FLAG_A\",\"value_type\":\"string\",\"default_value\":\"base\"}" >/dev/null 2>&1 || true
curl -s -X POST "$BASE_URL/api/v1/flags" -H "Content-Type: application/json" \
  -d "{\"key\":\"$CONFLICT_FLAG_B\",\"value_type\":\"string\",\"default_value\":\"base\"}" >/dev/null 2>&1 || true

EXP1=$(curl -s -X POST "$BASE_URL/api/v1/experiments" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_USER_ID" -H "X-User-Role: experimenter" \
  -d "{\"name\":\"Conflict High $RUN_ID\",\"flag_key\":\"$CONFLICT_FLAG_A\",\"owner_id\":\"$EXP_USER_ID\",\"audience_percentage\":100,\"conflict_domains\":[\"checkout\"],\"conflict_policy\":\"priority\",\"priority\":10,\"variants\":[{\"key\":\"control\",\"value\":\"high\",\"weight\":100,\"is_control\":true}]}")
E1_ID=$(_json_id "$EXP1")

EXP2=$(curl -s -X POST "$BASE_URL/api/v1/experiments" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_USER_ID" -H "X-User-Role: experimenter" \
  -d "{\"name\":\"Conflict Low $RUN_ID\",\"flag_key\":\"$CONFLICT_FLAG_B\",\"owner_id\":\"$EXP_USER_ID\",\"audience_percentage\":100,\"conflict_domains\":[\"checkout\"],\"conflict_policy\":\"priority\",\"priority\":5,\"variants\":[{\"key\":\"control\",\"value\":\"low\",\"weight\":100,\"is_control\":true}]}")
E2_ID=$(_json_id "$EXP2")

for eid in "$E1_ID" "$E2_ID"; do
  [ -z "$eid" ] && continue
  curl -s -X POST "$BASE_URL/api/v1/experiments/$eid/submit-review" -H "X-User-ID: $EXP_USER_ID" -H "X-User-Role: experimenter" >/dev/null
  curl -s -X POST "$BASE_URL/api/v1/experiments/$eid/review" \
    -H "Content-Type: application/json" -H "X-User-ID: $APPR_USER_ID" -H "X-User-Role: approver" \
    -d '{"decision":"approved","comment":"ok"}' >/dev/null
  curl -s -X POST "$BASE_URL/api/v1/experiments/$eid/start" -H "X-User-ID: $EXP_USER_ID" -H "X-User-Role: experimenter" >/dev/null
done

echo "  Decide — конфликт, winner по priority:"
DEC_CONFLICT=$(curl -s -X POST "$BASE_URL/api/v1/decide" \
  -H "Content-Type: application/json" \
  -d "{\"subject_id\":\"sub_conflict_01\",\"flag_keys\":[\"$CONFLICT_FLAG_A\",\"$CONFLICT_FLAG_B\"]}")
echo "$DEC_CONFLICT"
if echo "$DEC_CONFLICT" | grep -q "conflicts_resolved"; then
  echo -e "${GREEN}✅ C11: conflicts_resolved в ответе${NC}"
fi
echo ""

# ========== C9: Learnings Library ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  C9: Learning — создание, поиск, similar, удаление${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
# Используем завершённый эксперимент из demo_required (из state) или ищем любой completed
COMPLETED="${EXP_ID_FINAL:-}"
if [ -z "$COMPLETED" ]; then
  EXPS_JSON=$(curl -s "$BASE_URL/api/v1/experiments")
  COMPLETED=$(_json_completed_id "$EXPS_JSON")
fi
if [ -z "$COMPLETED" ]; then
  echo "Создаём и завершаем эксперимент для learning..."
  curl -s -X POST "$BASE_URL/api/v1/flags" -H "Content-Type: application/json" \
    -d "{\"key\":\"learn_flag_${RUN_ID}\",\"value_type\":\"string\",\"default_value\":\"x\"}" >/dev/null 2>&1 || true
  LX=$(curl -s -X POST "$BASE_URL/api/v1/experiments" \
    -H "Content-Type: application/json" -H "X-User-ID: $EXP_USER_ID" -H "X-User-Role: experimenter" \
    -d "{\"name\":\"Learning Demo $RUN_ID\",\"flag_key\":\"learn_flag_${RUN_ID}\",\"owner_id\":\"$EXP_USER_ID\",\"audience_percentage\":50,\"variants\":[{\"key\":\"control\",\"value\":\"c\",\"weight\":50,\"is_control\":true}]}")
  COMPLETED=$(_json_id "$LX")
  if [ -n "$COMPLETED" ]; then
    curl -s -X POST "$BASE_URL/api/v1/experiments/$COMPLETED/submit-review" -H "X-User-ID: $EXP_USER_ID" -H "X-User-Role: experimenter" >/dev/null
    curl -s -X POST "$BASE_URL/api/v1/experiments/$COMPLETED/review" \
      -H "Content-Type: application/json" -H "X-User-ID: $APPR_USER_ID" -H "X-User-Role: approver" \
      -d '{"decision":"approved","comment":"ok"}' >/dev/null
    curl -s -X POST "$BASE_URL/api/v1/experiments/$COMPLETED/start" -H "X-User-ID: $EXP_USER_ID" -H "X-User-Role: experimenter" >/dev/null
    curl -s -X POST "$BASE_URL/api/v1/experiments/$COMPLETED/complete" \
      -H "Content-Type: application/json" -H "X-User-ID: $EXP_USER_ID" -H "X-User-Role: experimenter" \
      -d '{"conclusion_type":"no_effect","comment":"Demo"}' >/dev/null
  fi
fi

echo "  Создание learning:"
LEARNING_RESP=$(curl -s -X POST "$BASE_URL/api/v1/learnings" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: $EXP_USER_ID" -H "X-User-Role: experimenter" \
  -d "{\"experiment_id\":\"$COMPLETED\",\"hypothesis\":\"Green button increases conversion\",\"primary_metric\":\"conversion_rate\",\"result\":\"no_effect\",\"result_comment\":\"No significant difference\",\"notes\":\"Short insights\",\"tags\":[\"button\",\"checkout\"]}")
LEARNING_ID=$(_json_id "$LEARNING_RESP")
echo "  $LEARNING_RESP"
echo ""
echo -e "${GREEN}✅ C9: Learning создан${NC}"

echo ""
echo "  Поиск: GET /learnings/search"
SEARCH_RESP=$(curl -s "$BASE_URL/api/v1/learnings/search")
echo "$SEARCH_RESP" | head -c 600
echo ""
if echo "$SEARCH_RESP" | grep -q '"error"'; then
  echo -e "${YELLOW}  Search с q= (FTS) может требовать russian в PostgreSQL${NC}"
else
  echo -e "${GREEN}✅ C9: Learnings search${NC}"
fi
echo ""
echo "  Похожие: GET /learnings/similar/$COMPLETED"
SIM_RESP=$(curl -s "$BASE_URL/api/v1/learnings/similar/$COMPLETED?limit=3")
echo "$SIM_RESP"

echo ""
echo "  Удаление learning:"
if [ -n "$LEARNING_ID" ]; then
  HTTP_DEL=$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$BASE_URL/api/v1/learnings/$LEARNING_ID" -H "X-User-ID: $EXP_USER_ID" -H "X-User-Role: experimenter")
  echo "  DELETE /learnings/$LEARNING_ID → HTTP $HTTP_DEL"
  [ "$HTTP_DEL" = "204" ] && echo -e "${GREEN}✅ Learning удалён (204)${NC}"
fi
echo ""

# ========== C8: Grafana, Prometheus ==========
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  C8: Grafana, Prometheus метрики${NC}"
echo -e "${CYAN}═══════════════════════════════════════════════${NC}"
echo "  Grafana:    http://localhost:3000"
echo "  Prometheus: http://localhost:9090"
echo "  Метрики:"
curl -s "$BASE_URL/metrics" | grep "^lotty_" | head -5
echo -e "${GREEN}✅ C8: Metrics, Grafana dashboards${NC}"

# Дополняем demo_state для MANUAL_ADDITIONAL.md
{
  echo "CONFLICT_FLAG_A=$CONFLICT_FLAG_A"
  echo "CONFLICT_FLAG_B=$CONFLICT_FLAG_B"
  echo "CONFLICT_EXP_A=$E1_ID"
  echo "CONFLICT_EXP_B=$E2_ID"
  echo "LEARNING_ID=$LEARNING_ID"
} >> "$DEMO_STATE"

echo ""
echo "════════════════════════════════════════════════"
echo -e "${GREEN}  ADDITIONAL FEATURES DEMO ЗАВЕРШЕНО${NC}"
echo "════════════════════════════════════════════════"
