VERSION = $(shell grep '"Version":' ./package/metadata.json | grep -o '[0-9\.]*')

.PHONY: *

build: lint test
	pnpm exec tsc -p ./src/main --outFile ./package/contents/code/main.js
	mkdir -p ./package/contents/config
	./run-ts.sh ./src/generators/config > ./package/contents/config/main.xml
	./tools/i18n-check.sh
	./tools/i18n-build.sh ./locale

npm-install:
	pnpm install --ignore-scripts

lint: npm-install
	pnpm exec eslint ./src

lint-fix: npm-install
	pnpm exec eslint ./src --fix

test:
	./run-ts.sh ./src/tests "${PATTERN}"
	sh ./tools/test-version.sh
	sh ./tools/test-store-ui.sh
	sh ./tools/test-color.sh
	sh ./tools/test-settings-schema.sh

# settings/schema.json, the settings window's list of settings (tools/gen_settings_schema.py)
settings-schema:
	mkdir -p ./package/contents/config
	./run-ts.sh ./src/generators/config > ./package/contents/config/main.xml
	python3 ./tools/gen_settings_schema.py ./package/contents/config/main.xml > ./settings/schema.json

# a long seeded stress run: make fuzz FUZZ_SEEDS=2000 (FUZZ_STEPS=300; FUZZ_ONLY=<seed> replays one seed)
fuzz:
	FUZZ_SEEDS=$${FUZZ_SEEDS:-2000} ./run-ts.sh ./src/tests "^Fuzz"

install: build
	kpackagetool6 --type=KWin/Script --install=./package || kpackagetool6 --type=KWin/Script --upgrade=./package
	kpackagetool6 --type=KWin/Effect --install=./effect || kpackagetool6 --type=KWin/Effect --upgrade=./effect

uninstall:
	kpackagetool6 --type=KWin/Script --remove=kabochon
	kpackagetool6 --type=KWin/Effect --remove=kabochon_animations

package: build
	rm -rf ./kabochon-pkg-tmp
	mkdir -p ./kabochon-pkg-tmp/kabochon_${subst .,_,${VERSION}}
	cp -r ./package ./effect ./effect-cpp ./locale ./po ./kabochon-pkg-tmp/kabochon_${subst .,_,${VERSION}}/
	cp ./tools/install.sh ./tools/uninstall.sh ./tools/kabochon-mode ./tools/kabochon-update ./tools/niri2kabochon.py ./LICENSE ./README.md ./kabochon-pkg-tmp/kabochon_${subst .,_,${VERSION}}/
	cp -r ./tools/systemd ./tools/man ./kabochon-pkg-tmp/kabochon_${subst .,_,${VERSION}}/
	rm -rf ./kabochon-pkg-tmp/kabochon_${subst .,_,${VERSION}}/effect-cpp/build
	tar -czf ./kabochon_${subst .,_,${VERSION}}.tar.gz -C ./kabochon-pkg-tmp kabochon_${subst .,_,${VERSION}}
	rm -rf ./kabochon-pkg-tmp
	rm -f ./kabochon_${subst .,_,${VERSION}}.kwinscript
	# the .kwinscript (KDE Store) has no compiled settings page, so it uses KWin's generic one, like install.sh does
	# when kcm_kabochon is missing; the Configure button is gone otherwise
	cp -r ./package ./kabochon-pkg-tmp
	sed -i 's#kwin/effects/configs/kcm_kabochon#kwin/effects/configs/kcm_kwin4_genericscripted#' ./kabochon-pkg-tmp/metadata.json
	# nothing installs the "kabochon" icon from the .kwinscript: it keeps a theme icon
	sed -i 's#"Icon": "kabochon"#"Icon": "preferences-system-windows"#' ./kabochon-pkg-tmp/metadata.json
	grep -q '"Icon": "preferences-system-windows"' ./kabochon-pkg-tmp/metadata.json
	# it has no effects either: the settings page shows only what works without them, and says where the rest is
	node ./tools/store-config-ui.mjs ./package/contents/ui/config.ui ./kabochon-pkg-tmp/contents/ui/config.ui
	# and it knows it is the light version: Edition.qml says so, and the popup that offers the full install comes with its launcher
	sed -i 's#readonly property bool light: false#readonly property bool light: true#' ./kabochon-pkg-tmp/contents/ui/Edition.qml
	grep -q 'bool light: true' ./kabochon-pkg-tmp/contents/ui/Edition.qml
	mkdir -p ./kabochon-pkg-tmp/contents/tools
	cp ./tools/light/install-full.sh ./kabochon-pkg-tmp/contents/tools/install-full.sh
	cd ./kabochon-pkg-tmp && zip -qr ../kabochon_${subst .,_,${VERSION}}.kwinscript .
	rm -rf ./kabochon-pkg-tmp

# builds and installs everything on this machine, including the compiled effects
install-all: build
	./tools/install.sh

# the texts of the translations: po/kabochon.pot and the merge into po/*.po (translate the new texts, then make build checks them)
i18n:
	./tools/i18n-extract.sh

docs-key-bindings-bbcode:
	@./run-ts.sh ./src/generators/docs/keyBindingsBbcode

docs-key-bindings-markdown:
	@./run-ts.sh ./src/generators/docs/keyBindingsMarkdown

docs-key-bindings-fmt:
	@./run-ts.sh ./src/generators/docs/keyBindingsFmt
