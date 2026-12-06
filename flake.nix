{
  description = "Liquidator - arcade shooter game built with Go and raylib";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go

            # Wayland
            wayland
            wayland-protocols
            libxkbcommon

            # X11 (raylib-go also links against these)
            libx11
            libxrandr
            libxinerama
            libxcursor
            libxi
            libxext

            # OpenGL / GPU
            libGL
            mesa

            # Audio
            alsa-lib
          ];
        };
      });
    };
}
