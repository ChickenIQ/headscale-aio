{
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      pkgs = nixpkgs.legacyPackages.x86_64-linux;
      genTools = with pkgs; [ templ ];
      build =
        pkg:
        pkgs.buildGoModule {
          vendorHash = "sha256-EuE5leKPCZP/LSK+1TLWR9GrUGcPQU1lsXImBeydPso=";
          nativeBuildInputs = genTools;
          preBuild = "templ generate";
          subPackages = [ "cmd/${pkg}" ];
          name = "headscale-aio";
          proxyVendor = true;
          src = ./.;
        };
    in
    {
      devShells.x86_64-linux.default = pkgs.mkShell { packages = [ pkgs.go ] ++ genTools; };

      packages.x86_64-linux = {
        demo = pkgs.runCommand "headscale-aio-demo" { } "${build "demo"}/bin/demo -out $out";
        default = build "app";
      };
    };
}
