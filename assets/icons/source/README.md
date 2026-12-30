# Icona Kabochon

Gemma Moissanite (modelli di Chiyuki Look & Feel) con dentro le finestre squadrate di niri: la
colonna a fuoco al centro, le vicine che sbirciano dai bordi, e un cabochon ovale inclinato come
un'unica immagine spezzata dalle fessure.

- `kabochon.py` disegna il simbolo (variante finale: `sbirciata`); `kabochon-glyph.path` è il path.
- `build.sh` rigenera gli abbozzi in `prove/` (serve un Python con shapely: `PY=... ./build.sh`).
- L'icona finale è `../icon.svg` (scura) e `../icon-light.svg` (chiara), esportata con
  `tools/render_icon.sh` di Chiyuki in `../icon*.png` e `../png/`.
