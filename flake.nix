{
  description = "Keycloak Benchmarking CLI Application";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        
        # Build metadata
        version = if self ? rev then self.shortRev else "dirty";
        commit = if self ? rev then self.rev else "unknown";
        date = if self ? lastModifiedDate then builtins.substring 0 8 self.lastModifiedDate else "unknown";

        # Shared Go configuration
        goPackagePath = "github.com/keycloak-benchmark/keycloak-benchmark";

        buildFlags = [
          "-s" "-w"
          "-X" "main.version=${version}"
          "-X" "main.commit=${commit}"
          "-X" "main.date=${date}"
        ] ++ pkgs.lib.optionals pkgs.stdenv.isLinux [ "-extldflags" "-static" ];

      in {
        packages = rec {
          keycloak-benchmark = pkgs.buildGoModule {
            pname = "keycloak-benchmark";
            inherit version;

            src = ./.;

            # We'll need to update this hash once we have a go.mod
            vendorHash = "sha256-7K17JaXFsjf163g5PXCb5ng2gYdotnZ2IDKk8KFjNj0=";

            subPackages = [ "cmd/benchmark" ];

            env.CGO_ENABLED = if pkgs.stdenv.isLinux then 0 else 1;

            ldflags = buildFlags;

            meta = with pkgs.lib; {
              description = "Keycloak Benchmarking CLI Application";
              homepage = "https://github.com/keycloak-benchmark/keycloak-benchmark";
              license = licenses.mit;
              mainProgram = "benchmark";
            };
          };

          default = keycloak-benchmark;
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
            golangci-lint
            gotools
            go-tools
          ];
        };

        formatter = pkgs.nixpkgs-fmt;

        checks = {
          # Format check
          formatting = pkgs.runCommand "check-formatting" {
            buildInputs = [ pkgs.nixpkgs-fmt ];
          } ''
            ${pkgs.nixpkgs-fmt}/bin/nixpkgs-fmt --check ${./.}
            touch $out
          '';

          # Unit tests
          unit-tests = pkgs.runCommand "check-unit-tests" {
            buildInputs = [ pkgs.go ];
          } ''
            export HOME=$(pwd)
            cd ${./.}
            go test -v -short ./...
            touch $out
          '';
        };
      }
    );
}
