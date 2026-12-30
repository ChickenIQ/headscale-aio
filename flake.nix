{
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      forAll =
        f:
        nixpkgs.lib.genAttrs [ "x86_64-linux" "aarch64-linux" "aarch64-darwin" ] (
          system: f system nixpkgs.legacyPackages.${system}
        );
    in
    {
      devShells = forAll (
        system: pkgs: {
          default = pkgs.mkShell {
            inputsFrom = [ self.packages.${system}.default ];
          };
        }
      );

      packages = forAll (
        system: pkgs:
        let
          build =
            pkg:
            pkgs.buildGoModule {
              vendorHash = "sha256-kg3OvWtdlpUTdMY61UMQbrBCZ5zt3P/lsSSbMTW9lbc=";
              nativeBuildInputs = [ pkgs.templ ];
              subPackages = [ "cmd/${pkg}" ];
              preBuild = "templ generate";
              name = "headscale-aio";
              env.CGO_ENABLED = 0;
              proxyVendor = true;
              src = ./.;
              ldflags = [
                "-s"
                "-w"
              ];
            };
        in
        {
          default = build "app";

          demo = pkgs.runCommand "headscale-aio-demo" { } ''
            ${build "demo"}/bin/demo -out $out
          '';

          images = pkgs.linkFarm "headscale-aio-images" (
            pkgs.lib.genAttrs [ "amd64" "arm64" ] (
              arch:
              pkgs.dockerTools.buildLayeredImage {
                includeStorePaths = false;
                name = "headscale-aio";
                architecture = arch;

                fakeRootCommands = ''
                  install -D ${pkgs.cacert}/etc/ssl/certs/ca-bundle.crt etc/ssl/certs/ca-certificates.crt
                  install ${self.packages.${system}.release}/headscale-aio_linux_${arch} headscale-aio
                  install -d -o 1000 -g 1000 var/lib/headscale-aio
                  install -d -m 1777 tmp
                '';

                config = {
                  Entrypoint = [ "/headscale-aio" ];
                  User = "1000:1000";
                  Env = [
                    "AIO_DATA=/var/lib/headscale-aio"
                    "AIO_ADDR=0.0.0.0:8080"
                  ];
                };
              }
            )
          );

          release = (build "app").overrideAttrs {
            installPhase = "cd $out && sha256sum * > checksums.txt";

            buildPhase = ''
              runHook preBuild
              for t in linux/amd64 linux/arm64; do
                os=$(dirname $t) arch=$(basename $t)
                GOOS=$os GOARCH=$arch go build -ldflags="-s -w" -o "$out/headscale-aio_''${os}_$arch" ./cmd/app
              done
            '';
          };

          ssh-wasm = (build "ssh-wasm").overrideAttrs {
            installPhase = ''cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" LICENSE $out/'';
            preBuild = "";

            buildPhase = ''
              tags=$(go run tailscale.com/cmd/featuretags --min --add=netstack,health,ipnbus,dns,c2n)
              GOOS=js GOARCH=wasm go build -tags "$tags" -ldflags="-s -w" -o $out/ssh.wasm ./cmd/ssh-wasm
            '';
          };
        }
      );
    };
}
