#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

FILE="${1:?Specify script filename}"
DB="${2:-testdb}"

if [[ ! -f "$FILE" ]]; then
    echo "Script not found: $FILE"
    exit 1
fi

FILE="$(cd "$(dirname "$FILE")" && pwd)/$(basename "$FILE")"

cd "$ROOT/cmd"

BIN="$(mktemp)"
trap 'rm -f "$BIN"' EXIT

go build -o "$BIN" main.go

while IFS= read -r line || [[ -n "$line" ]]; do
    [[ -z "$line" || "$line" == --* ]] && continue

    echo
    echo ">>> $line"

    case "$line" in
        "CREATE DATABASE "*)
            name="${line#CREATE DATABASE }"
            name="${name%;}"

            "$BIN" create-database "$name"
            DB="$name"
            ;;
        "dt "*)
            relation="${line#dt }"
            "$BIN" "$DB.db" dt "$relation"
            ;;
        *)
            "$BIN" "$DB.db" "$line"
            ;;
    esac
done < "$FILE"