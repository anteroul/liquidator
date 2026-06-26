{ pkgs ? import <nixpkgs> {} }:

pkgs.mkShell {
  buildInputs = with pkgs; [
    go

    # Wayland
    wayland
    wayland-protocols
    libxkbcommon

    # X11 (raylib-go also links against these)
    xorg.libX11
    xorg.libXrandr
    xorg.libXinerama
    xorg.libXcursor
    xorg.libXi
    xorg.libXext

    # OpenGL / GPU
    libGL
    mesa

    # Audio
    alsa-lib
  ];
}
