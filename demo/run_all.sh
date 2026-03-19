#!/usr/bin/env bash
# LOTTY A/B Platform — полный демо-прогон (обязательный + дополнительный функционал)
# Запуск: ./demo/run_all.sh
# Для чистого прогона (без старых данных): CLEAN_DEMO=1 ./demo/run_all.sh
# Состояние сохраняется в demo/demo_state.env для индивидуальных демо
# Кроссплатформенно: macOS/Linux/Git Bash/WSL

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR/.."

# Опционально: очистить данные перед демо
if [ "${CLEAN_DEMO:-0}" = "1" ]; then
  docker compose down -v 2>/dev/null || true
  docker compose up -d
  echo "Ожидание готовности (до 60 сек)..."
  MAX_WAIT=60
  WAITED=0
  until curl -sf http://localhost/ready >/dev/null 2>&1; do
    sleep 2
    WAITED=$((WAITED + 2))
    if [ $WAITED -ge $MAX_WAIT ]; then
      echo "❌ Система не готова за ${MAX_WAIT}с"
      exit 1
    fi
  done
  echo ""
fi

# Ожидание готовности системы
echo "⏳ Ожидание готовности системы..."
MAX_WAIT=60
WAITED=0
until curl -sf http://localhost/ready >/dev/null 2>&1; do
  sleep 2
  WAITED=$((WAITED + 2))
  if [ $WAITED -ge $MAX_WAIT ]; then
    echo "❌ Система не готова за ${MAX_WAIT}с"
    exit 1
  fi
done
echo "✅ Система готова (${WAITED}с)"
echo ""

# Общий RUN_ID для обоих скриптов
export RUN_ID="${RUN_ID:-$$}"
export DEMO_STATE="$SCRIPT_DIR/demo_state.env"

echo "╔══════════════════════════════════════════════╗"
echo "║     LOTTY A/B PLATFORM — ПОЛНОЕ ДЕМО         ║"
echo "╚══════════════════════════════════════════════╝"
echo "RUN_ID=$RUN_ID (общий для обязательного и дополнительного демо)"
echo ""

"${SCRIPT_DIR}/demo_required.sh"
echo ""
echo "════════════════════════════════════════════════"
echo ""
"${SCRIPT_DIR}/demo_additional.sh"

echo ""
echo "╔══════════════════════════════════════════════╗"
echo "║           ДЕМО ЗАВЕРШЕНО УСПЕШНО             ║"
echo "╠══════════════════════════════════════════════╣"
echo "║  Grafana:    http://localhost:3000            ║"
echo "║  Swagger:    http://localhost/swagger/index.html ║"
echo "║  Prometheus: http://localhost:9090            ║"
echo "╚══════════════════════════════════════════════╝"
echo ""
echo "Для точечного запуска команд:"
echo "  source demo/demo_state.env"
echo "  demo/MANUAL_REQUIRED.md (B1–B10) | demo/MANUAL_ADDITIONAL.md (C8, C9, C11)"
echo ""
