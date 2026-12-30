{
  description = "cel - command execution loop";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { nixpkgs, ... }: {
    packages = nixpkgs.lib.genAttrs [
      "aarch64-darwin"
      "x86_64-darwin"
      "aarch64-linux"
      "x86_64-linux"
    ] (system: let
      pkgs = nixpkgs.legacyPackages.${system};
    in {
      default = pkgs.buildGoModule {
        pname = "cel";
        version = "0.1.0";
        src = ./.;
        vendorHash = "sha256-xnRByzFgqxK0E1wbX5pcNlTSfCf2sjD2mPOaWjsXY5A=";

        nativeBuildInputs = [ pkgs.go-md2man ];
        postInstall = ''
          {
            printf '# CEL 1\n'
            tail -n +2 README.md
          } | go-md2man -out cel.1

          install -Dm644 cel.1 $out/share/man/man1/cel.1
        '';

        doInstallCheck = true;
        nativeInstallCheckInputs = [ pkgs.expect ];
        installCheckPhase = ''
          expect tests/integration.exp "$out/bin/cel"
        '';
      };
    });
  };
}
