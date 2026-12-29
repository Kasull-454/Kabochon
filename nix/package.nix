# Kabochon: the KWin script, the compiled effects (kabochon_decorations, kabochon_desktop_switch, kabochon_motion, kabochon_swipe,
# kabochon_overview), the settings page kcm_kabochon, the shaders, kabochon-mode and niri2kabochon.
# Built like nixpkgs' kde-rounded-corners (effects) and karousel (script). Use it through the flake's overlay or
# module, so the effects are built against the KWin of your own nixpkgs: an effect built for another KWin can crash it.
{
  lib,
  stdenv,
  cmake,
  makeWrapper,
  gettext,
  nodejs,
  typescript,
  # the TypeScript the repo's pnpm-lock.yaml pins (5.9); nixpkgs' `typescript` is 7 now
  typescript_5 ? typescript,
  python3,
  kdePackages,
  libepoxy,
  libdrm,
  libxcb,
  vulkan-headers,
  wayland,
  dbus,
  gawk,
  gnused,
  gnugrep,
  coreutils,
  util-linux,
  libnotify,
  # the commit of a build from git (the flake passes self.shortRev or self.dirtyShortRev): the About page then says
  # 1.3+git.abc1234 instead of the last release; null keeps the plain version
  gitRev ? null,
}:

let
  metadata = builtins.fromJSON (builtins.readFile ../package/metadata.json);
  plugins = kdePackages.qtbase.qtPluginPrefix;
  version = if gitRev == null then metadata.KPlugin.Version else "${metadata.KPlugin.Version}+git.${gitRev}";
in
stdenv.mkDerivation {
  pname = "kabochon";
  inherit version;

  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.difference (lib.fileset.unions [
      ../effect-cpp
      ../package
      ../po
      ../src
      ../tools/kabochon-mode
      ../tools/kabochon-update
      ../tools/niri2kabochon.py
      ../LICENSE
    ]) (lib.fileset.unions [
      (lib.fileset.maybeMissing ../effect-cpp/build)
      (lib.fileset.maybeMissing ../package/contents/code)
      (lib.fileset.maybeMissing ../package/contents/config)
      ../src/tests
    ]);
  };

  # cmake builds effect-cpp; the script is compiled with tsc in postBuild
  cmakeDir = "../effect-cpp";

  nativeBuildInputs = [
    cmake
    gettext
    kdePackages.extra-cmake-modules
    makeWrapper
    nodejs
    typescript_5
  ];

  buildInputs = [
    kdePackages.kwin
    kdePackages.kdecoration
    kdePackages.kconfig
    kdePackages.kconfigwidgets
    kdePackages.kcmutils
    kdePackages.kglobalaccel
    kdePackages.ki18n
    kdePackages.kxmlgui
    kdePackages.kcoreaddons
    kdePackages.kglobalaccel
    kdePackages.kwindowsystem
    kdePackages.qtbase
    kdePackages.qtdeclarative
    kdePackages.qttools
    libepoxy
    libdrm
    libxcb
    vulkan-headers
    wayland
    python3
  ];

  # ECM's setup hook already points these at $out; set here too so effect-cpp never asks qmake (which names
  # qtbase's read-only store folder)
  cmakeFlags = [
    (lib.cmakeFeature "KDE_INSTALL_QTPLUGINDIR" "${placeholder "out"}/${plugins}")
    (lib.cmakeFeature "KDE_INSTALL_PLUGINDIR" "${placeholder "out"}/${plugins}")
  ];

  # only plugins and shell scripts: nothing to wrap for Qt
  dontWrapQtApps = true;

  postBuild = ''
    pushd ..
    tsc -p ./src/main --outFile ./package/contents/code/main.js
    mkdir -p ./package/contents/config
    tsc -p ./src/generators/config --outFile ./config-gen.js
    node ./config-gen.js > ./package/contents/config/main.xml
    popd
  '';

  postInstall = ''
    pushd ..

    # the script, where KWin looks for it in XDG_DATA_DIRS (/run/current-system/sw/share on NixOS)
    script=$out/share/kwin/scripts/kabochon
    mkdir -p "$script"
    cp -r package/. "$script/"
    # the settings page by its full path, as install.sh does, so System Settings finds it whatever QT_PLUGIN_PATH is
    substituteInPlace "$script/metadata.json" \
      --replace-fail '"kwin/effects/configs/kcm_kabochon"' "\"$out/${plugins}/kwin/effects/configs/kcm_kabochon\""
    ${lib.optionalString (gitRev != null) ''
      # the version of a git build, on the About page (the tracked metadata.json keeps the last release)
      substituteInPlace "$script/metadata.json" \
        --replace-fail '"Version": "${metadata.KPlugin.Version}"' '"Version": "${version}"'
    ''}

    # the translations: kabochon.mo of every language, found by ki18n through XDG_DATA_DIRS
    for po in po/*.po; do
        lang=$(basename "$po" .po)
        install -d "$out/share/locale/$lang/LC_MESSAGES"
        msgfmt -o "$out/share/locale/$lang/LC_MESSAGES/kabochon.mo" "$po"
    done

    # kabochon-mode loads the effects by name over D-Bus; the tools it runs come after the user's own PATH
    install -Dm755 tools/kabochon-mode $out/bin/kabochon-mode
    wrapProgram $out/bin/kabochon-mode --suffix PATH : ${
      lib.makeBinPath [
        dbus
        kdePackages.kconfig
        kdePackages.qttools
        gawk
        gnused
        gnugrep
        coreutils
        util-linux
        libnotify
        gettext
      ]
    }
    # kabochon-update only says to update through the flake here (it never builds into the store)
    install -Dm755 tools/kabochon-update $out/bin/kabochon-update
    wrapProgram $out/bin/kabochon-update --set KABOCHON_NIX 1
    install -Dm755 tools/niri2kabochon.py $out/bin/niri2kabochon
    patchShebangs $out/bin/niri2kabochon

    # the "Switch Kabochon / Plasma" shortcut (Meta+Ctrl+Shift+K), as install.sh writes it
    mkdir -p $out/share/applications
    cat > $out/share/applications/kabochon-mode.desktop <<EOF
    [Desktop Entry]
    Type=Application
    Name=Switch Kabochon / Plasma
    Comment=Switch between Kabochon mode and Plasma mode
    Icon=kabochon
    Exec=$out/bin/kabochon-mode toggle
    Terminal=false
    StartupNotify=false
    Categories=Utility;
    X-KDE-GlobalAccel-CommandShortcut=true
    X-KDE-Shortcuts=Meta+Ctrl+Shift+K
    EOF

    popd

    # the settings page is optional in effect-cpp: fail here rather than ship a package without it
    for f in plugins/kabochon_decorations plugins/kabochon_desktop_switch plugins/kabochon_motion plugins/kabochon_swipe plugins/kabochon_mirror \
        plugins/kabochon_overview configs/kcm_kabochon; do
      test -f "$out/${plugins}/kwin/effects/$f.so" || { echo "missing $f.so" >&2; exit 1; }
    done
  '';

  meta = {
    description = "niri's scrolling tiling for KDE Plasma 6 (KWin script and effects)";
    homepage = "https://github.com/Kasull-454/Kabochon";
    license = lib.licenses.gpl3Only;
    platforms = lib.platforms.linux;
    mainProgram = "kabochon-mode";
  };
}
