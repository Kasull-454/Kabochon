#!/usr/bin/env bash
# Installa Impostazioni di Kabochon per l'utente: il programma, il lanciatore del menu e l'icona.
#
#   settings/install.sh             # in ~/.local
#   PREFIX=/usr/local settings/install.sh
#   settings/install.sh --uninstall
#
# L'icona è quella di Kabochon (assets/icons/png), nel tema hicolor come PNG, una per misura:
# l'SVG usa il filtro dell'incisione, che Qt SVG (il menu di Plasma) non disegna.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
pngs="$root/assets/icons/png"
prefix="${PREFIX:-$HOME/.local}"
bin="$prefix/bin/kabochon-settings"
desktop="$prefix/share/applications/kabochon-settings.desktop"
icons="$prefix/share/icons/hicolor"
sizes=(16 22 24 32 48 64 128 256 512)

refresh() {
	command -v update-desktop-database >/dev/null && update-desktop-database -q "$prefix/share/applications" || true
	command -v gtk-update-icon-cache >/dev/null && [ -f "$icons/index.theme" ] && gtk-update-icon-cache -q -t "$icons" || true
	command -v kbuildsycoca6 >/dev/null && kbuildsycoca6 >/dev/null 2>&1 || true
}

if [ "${1:-}" = "--uninstall" ]; then
	rm -f "$bin" "$desktop"
	for n in "${sizes[@]}"; do rm -f "$icons/${n}x${n}/apps/kabochon-settings.png"; done
	refresh
	echo "Rimossa Impostazioni di Kabochon da $prefix"
	exit 0
fi

echo "Compilo in $bin"
mkdir -p "$(dirname "$bin")"
(cd "$here" && go build -trimpath -o "$bin" .)

echo "Lanciatore in $desktop"
mkdir -p "$(dirname "$desktop")"
# Exec con il percorso completo: il menu lo trova anche se $prefix/bin non è nel PATH della sessione.
sed "s|^Exec=.*|Exec=$bin|" "$here/kabochon-settings.desktop" >"$desktop"
if command -v desktop-file-validate >/dev/null; then desktop-file-validate "$desktop"; fi

echo "Icone in $icons"
for n in "${sizes[@]}"; do
	dir="$icons/${n}x${n}/apps"
	mkdir -p "$dir"
	if [ -f "$pngs/icon-$n.png" ]; then
		cp "$pngs/icon-$n.png" "$dir/kabochon-settings.png"
	elif command -v magick >/dev/null; then
		# una misura che assets/ non ha (22): dalla più grande
		magick "$pngs/icon-1024.png" -resize "${n}x${n}" "$dir/kabochon-settings.png"
	fi
done

refresh
echo "Fatto: Impostazioni di Kabochon è nel menu, tra le Impostazioni."
