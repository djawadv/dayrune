{
  description = "Day Rune — Pomodoro timer and task list desktop app";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachSystem [ "x86_64-linux" "aarch64-linux" ] (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};

        frontend = pkgs.buildNpmPackage {
          pname = "dayrune-frontend";
          version = "1.0.0";
          src = ./frontend;
          npmDepsHash = pkgs.lib.fakeHash;
          installPhase = ''
            runHook preInstall
            mkdir -p $out
            cp -r dist/* $out/
            runHook postInstall
          '';
        };

        dayrune = pkgs.buildGoModule {
          pname = "dayrune";
          version = "1.0.0";
          src = ./.;
          vendorHash = pkgs.lib.fakeHash;

          tags = [ "webkit2_41" "production" ];

          nativeBuildInputs = with pkgs; [
            pkg-config
            wrapGAppsHook3
            makeWrapper
          ];

          buildInputs = with pkgs; [
            gtk3
            webkitgtk_4_1
            libnotify
          ];

          preBuild = ''
            mkdir -p frontend/dist
            cp -r ${frontend}/* frontend/dist/
          '';

          postInstall = ''
            install -Dm644 packaging/linux/dayrune.desktop $out/share/applications/dayrune.desktop
            install -Dm644 build/appicon.png $out/share/icons/hicolor/512x512/apps/dayrune.png
            wrapProgram $out/bin/dayrune \
              --prefix PATH : ${pkgs.lib.makeBinPath [ pkgs.libnotify pkgs.pipewire pkgs.pulseaudio ]}
          '';

          meta = with pkgs.lib; {
            description = "Pomodoro timer and task list desktop app";
            homepage = "https://github.com/djawadv/dayrune";
            license = licenses.mit;
            mainProgram = "dayrune";
            platforms = platforms.linux;
          };
        };
      in
      {
        packages = {
          default = dayrune;
          dayrune = dayrune;
        };

        apps.default = flake-utils.lib.mkApp {
          drv = dayrune;
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            nodejs_22
            wails
            pkg-config
            gtk3
            webkitgtk_4_1
            libnotify
          ];
        };
      });
}
