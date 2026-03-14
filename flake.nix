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

      in rec {
        packages = rec {
          keycloak-benchmark = pkgs.buildGoModule {
            pname = "keycloak-benchmark";
            inherit version;

            src = ./.;

            # We'll need to update this hash once we have a go.mod
            vendorHash = "sha256-k2w022yX885DLKAmNOPl86o9prwWCE4gWIqpCeEDzTU=";
            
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

          benchmark-with-keycloak = pkgs.writeShellApplication {
            name = "benchmark-with-keycloak";
            runtimeInputs = with pkgs; [
              coreutils
              curl
              docker
              gnugrep
              keycloak-benchmark
            ];
            text = ''
              set -euo pipefail

              image="''${KEYCLOAK_IMAGE:-quay.io/keycloak/keycloak:26.1.0}"
              container_name="''${KEYCLOAK_CONTAINER_NAME:-keycloak-benchmark}"
              host="''${KEYCLOAK_HOST:-127.0.0.1}"
              keycloak_port="''${KEYCLOAK_PORT:-8080}"
              metrics_port="''${KEYCLOAK_METRICS_PORT:-9000}"
              admin_username="''${KEYCLOAK_ADMIN_USERNAME:-admin}"
              admin_password="''${KEYCLOAK_ADMIN_PASSWORD:-admin}"
              output_file="''${BENCHMARK_OUTPUT:-benchmark-result.json}"
              keycloak_url="http://''${host}:''${keycloak_port}"
              metrics_url="http://''${host}:''${metrics_port}/metrics"

              cleanup() {
                docker rm -f "$container_name" >/dev/null 2>&1 || true
              }

              trap cleanup EXIT INT TERM

              cleanup

              docker run -d \
                --name "$container_name" \
                -p "''${keycloak_port}:8080" \
                -p "''${metrics_port}:9000" \
                -e KC_BOOTSTRAP_ADMIN_USERNAME="$admin_username" \
                -e KC_BOOTSTRAP_ADMIN_PASSWORD="$admin_password" \
                -e KEYCLOAK_ADMIN="$admin_username" \
                -e KEYCLOAK_ADMIN_PASSWORD="$admin_password" \
                "$image" \
                start-dev \
                --http-port=8080 \
                --http-management-port=9000 \
                --metrics-enabled=true \
                --hostname-strict=false >/dev/null

              for _ in $(seq 1 120); do
                if curl -fsS "$keycloak_url/realms/master/.well-known/openid-configuration" >/dev/null && \
                   curl -fsS "$metrics_url" >/dev/null; then
                  benchmark run \
                    --url "$keycloak_url" \
                    --username "$admin_username" \
                    --password "$admin_password" \
                    --output "$output_file" \
                    "$@"
                  exit 0
                fi
                sleep 2
              done

              echo "Timed out waiting for Keycloak to become ready" >&2
              docker logs "$container_name" >&2 || true
              exit 1
            '';
          };

          default = keycloak-benchmark;
        };

        apps = rec {
          default = flake-utils.lib.mkApp {
            drv = packages.keycloak-benchmark;
          };

          benchmark-with-keycloak = flake-utils.lib.mkApp {
            drv = packages.benchmark-with-keycloak;
          };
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
