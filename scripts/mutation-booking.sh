#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RULE_FILE="$ROOT_DIR/backend/internal/httpapi/store.go"
BACKUP_FILE="$(mktemp)"

cp "$RULE_FILE" "$BACKUP_FILE"
restore() {
  cp "$BACKUP_FILE" "$RULE_FILE"
  rm -f "$BACKUP_FILE"
}
trap restore EXIT

python3 - "$RULE_FILE" <<'PY'
import sys
from pathlib import Path

path = Path(sys.argv[1])
source = path.read_text()
original_query = "WHERE start_at < ? AND end_at > ?"
mutated_query = "WHERE start_at = ? AND end_at = ?"
original_args = "`, endRaw, startRaw).Scan(&overlap)"
mutated_args = "`, startRaw, endRaw).Scan(&overlap)"
if source.count(original_query) != 1 or source.count(original_args) != 1:
    raise SystemExit("не удалось найти правило пересечения интервалов")
source = source.replace(original_query, mutated_query)
source = source.replace(original_args, mutated_args)
path.write_text(source)
PY

set +e
(
  cd "$ROOT_DIR/backend"
  go test ./internal/httpapi -run '^TestBookingConflictsAndOneFutureBookingPerEmail$' -count=1
)
status=$?
set -e

if [ "$status" -eq 0 ]; then
  echo "Мутационная проверка не пройдена: тест конфликта остался зелёным после поломки правила пересечения." >&2
  exit 1
fi

echo "Мутационная проверка пройдена: тест конфликта упал на сломанном правиле пересечения (код $status)."
