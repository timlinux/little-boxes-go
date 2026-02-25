{
  description = "Little Boxes - A multiplayer star-collecting game";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
            gotools
            go-tools
            golangci-lint
            nodejs_20
            nodePackages.npm
            # Audio dependencies
            pkg-config
            alsa-lib
          ];

          shellHook = ''
            echo "Little Boxes development environment"
            echo "Go version: $(go version)"
            echo "Node version: $(node --version)"
          '';
        };

        packages.default = pkgs.buildGoModule {
          pname = "little-boxes";
          version = "1.0.0";
          src = ./.;
          vendorHash = null; # Will need to be set after first build

          meta = with pkgs.lib; {
            description = "A multiplayer star-collecting game";
            homepage = "https://github.com/timlinux/little-boxes";
            license = licenses.mit;
          };
        };
      });
}
