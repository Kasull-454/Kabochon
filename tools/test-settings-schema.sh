#!/bin/sh
# settings/schema.json (the settings window's list of settings) must match what tools/gen_settings_schema.py makes from
# definition.ts and gen_config_ui.py now: a key added there without `make settings-schema` fails here.
# Run: sh tools/test-settings-schema.sh
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(dirname "$here")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(cd "$root" && ./run-ts.sh ./src/generators/config) >"$tmp/main.xml"
(cd "$root" && python3 -I ./tools/gen_settings_schema.py "$tmp/main.xml") >"$tmp/schema.json"
if cmp -s "$tmp/schema.json" "$root/settings/schema.json"; then
    echo "ok   settings/schema.json is up to date"
else
    echo "FAIL settings/schema.json is out of date: run make settings-schema"
    diff -u "$root/settings/schema.json" "$tmp/schema.json" | head -40
    exit 1
fi
