#!/usr/bin/env bash
# Genera gli abbozzi: per ogni variante il path del simbolo, l'SVG scuro e chiaro sui modelli
# della gemma Chiyuki, i PNG a 256 e 64 px e il foglio di confronto _provino.png.
set -euo pipefail
cd "$(dirname "$0")"
CH="$HOME/Progetti/Moissanite/Chiyuki Look & Feel"
PY="${PY:-$CH/tools/.venv/bin/python}"; T="$CH/icons/_template"
mkdir -p prove
for v in negativo foro sbirciata; do
  "$PY" kabochon.py "prove/$v.path" "$v" "$@"
  for tone in "" -light; do
    tpl="$T/template.svg"; [ "$tone" ] && tpl="$T/template-radiant.svg"
    "$PY" - "$tpl" "prove/$v.path" "prove/kabochon-$v$tone.svg" <<'PYEOF'
import re, sys
s = open(sys.argv[1]).read(); d = open(sys.argv[2]).read()
s = re.sub(r'<g id="glyph">.*?</g>', f'<g id="glyph">\n      <path fill-rule="evenodd" d="{d}"/>\n    </g>', s, flags=re.S)
s = s.replace('Moissanite icon template', 'Kabochon')
open(sys.argv[3], 'w').write(s)
PYEOF
    magick -background none "prove/kabochon-$v$tone.svg" -resize 256x256 "prove/kabochon-$v$tone-256.png"
    magick -background none "prove/kabochon-$v$tone.svg" -resize 64x64 "prove/kabochon-$v$tone-64.png"
  done
done
# foglio: una riga per variante, scura e chiara a 256, poi le due a 64
rows=()
for v in negativo foro sbirciata; do
  magick -size 700x300 xc:'#2e3440' \
    "prove/kabochon-$v-256.png" -geometry +20+22 -composite \
    "prove/kabochon-$v-light-256.png" -geometry +296+22 -composite \
    "prove/kabochon-$v-64.png" -geometry +580+60 -composite \
    "prove/kabochon-$v-light-64.png" -geometry +580+150 -composite \
    -fill '#d8dee9' -pointsize 22 -annotate +580+260 "$v" "prove/_riga-$v.png"
  rows+=("prove/_riga-$v.png")
done
magick "${rows[@]}" -append prove/_provino.png
rm -f prove/_riga-*.png
echo "OK: prove/_provino.png"
