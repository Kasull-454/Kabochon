# programs.kabochon.enable = true; adds Kabochon to environment.systemPackages, built with this system's nixpkgs (its KWin)
{
  config,
  lib,
  pkgs,
  ...
}:

let
  cfg = config.programs.kabochon;
in
{
  options.programs.kabochon = {
    enable = lib.mkEnableOption "Kabochon, niri's scrolling tiling for KDE Plasma 6";
    package = lib.mkOption {
      type = lib.types.package;
      default = pkgs.callPackage ./package.nix { };
      defaultText = lib.literalExpression "pkgs.callPackage ./package.nix { }";
      description = "The Kabochon package; the default is built against this system's KWin.";
    };
  };

  config = lib.mkIf cfg.enable {
    environment.systemPackages = [ cfg.package ];

    environment.variables = {
      QT_PLUGIN_PATH = [ "${cfg.package}/${pkgs.qt6.qtbase.qtPluginPrefix}" ];
    };
  };
}
