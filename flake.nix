{
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      forAll =
        f:
        nixpkgs.lib.genAttrs [ "x86_64-linux" "aarch64-linux" ] (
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
              vendorHash = "sha256-b+/lCkI7n8C4WBblVz1IqB0gKGrJQPjPDfa2fI5sBlU=";
              subPackages = [ "cmd/${pkg}" ];
              name = "headscale-aio";
              env.CGO_ENABLED = 0;
              proxyVendor = true;
              src = ./.;

              nativeBuildInputs = with pkgs; [
                tailwindcss_4
                templ
              ];

              ldflags = [
                "-s"
                "-w"
              ];

              preBuild = ''
                templ generate
                tailwindcss --minify -i internal/page/tailwind.css -o internal/page/app.css
              '';
            };
        in
        {
          default = build "app";

          demo = pkgs.runCommand "headscale-aio-demo" { } ''
            ${build "demo"}/bin/demo -out $out
          '';

          rootfs = pkgs.runCommand "headscale-aio-rootfs" { } ''
            mkdir -p $out/etc/ssl/certs $out/var/lib/headscale $out/var/run/headscale
            cp ${pkgs.cacert}/etc/ssl/certs/ca-bundle.crt $out/etc/ssl/certs/ca-certificates.crt
          '';

          release = (build "app").overrideAttrs {
            installPhase = "cd $out && sha256sum * > checksums.txt";

            buildPhase = ''
              runHook preBuild
              for t in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 freebsd/amd64; do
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
