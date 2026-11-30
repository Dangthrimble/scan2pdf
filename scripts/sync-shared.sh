#!/usr/bin/env bash
# Compare or update shared files from a local go-cli-template checkout.
set -euo pipefail

TEMPLATE="${TEMPLATE:-../go-cli-template}"
MODE=check

usage() {
  cat <<'USAGE'
Usage: scripts/sync-shared.sh [--template PATH] [--check|--update]

  --template PATH  local go-cli-template checkout (default: ../go-cli-template)
  --check          report differences without changing files (default)
  --update         copy the template's shared files into this repository
USAGE
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --template) TEMPLATE="${2:-}"; shift 2 ;;
    --check) MODE=check; shift ;;
    --update) MODE=update; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
done

if [ ! -f scripts/shared-files.txt ]; then
  echo "run this script from the repository root" >&2
  exit 1
fi
if [ ! -d "$TEMPLATE" ]; then
  echo "template checkout not found: $TEMPLATE" >&2
  exit 1
fi

drift=0
while IFS= read -r file; do
  case "$file" in ""|\#*) continue ;; esac
  source="$TEMPLATE/$file"
  if [ ! -f "$source" ]; then
    echo "missing in template: $file" >&2
    drift=1
    continue
  fi
  if [ "$MODE" = update ]; then
    mkdir -p "$(dirname "$file")"
    cp "$source" "$file"
    case "$file" in *.sh) chmod +x "$file" ;; esac
    echo "updated $file"
  elif [ ! -f "$file" ] || ! cmp -s "$source" "$file"; then
    echo "DRIFT $file"
    drift=1
  fi
done < scripts/shared-files.txt

if [ "$MODE" = check ]; then
  if [ "$drift" -ne 0 ]; then
    echo "Shared files differ from $TEMPLATE." >&2
    exit 1
  fi
  echo "Shared files match $TEMPLATE."
fi
