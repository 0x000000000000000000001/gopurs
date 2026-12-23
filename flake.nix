{
  description = "gopurs, a PureScript to Go compiler backend";
  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";
    flake-compat = { url = "github:edolstra/flake-compat"; flake = false; };
    purescript-overlay = {
      url = "github:thomashoneyman/purescript-overlay";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    mkSpagoDerivation = {
      url = "github:jeslie0/mkSpagoDerivation";
      inputs.nixpkgs.follows = "nixpkgs";
      inputs.ps-overlay.follows = "purescript-overlay";
    };
  };
  outputs = { self, nixpkgs, ... }@inputs:
    let
      systems = [ "x86_64-linux" "aarch64-linux" "aarch64-darwin" ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
      pkgsFor = system: import nixpkgs { inherit system; overlays = builtins.attrValues self.overlays; };
      toolsFor = system: import ./nix/toolchains.nix { pkgs = pkgsFor system; };
    in
    {
      overlays = {
        purescript = inputs.purescript-overlay.overlays.default;
        spago = inputs.mkSpagoDerivation.overlays.default;
      };
      packages = forAllSystems (system:
        let
          pkgs = pkgsFor system;
          toolchains = toolsFor system;
          gopurs = import ./nix/gopurs.nix { inherit pkgs toolchains; };
        in
        {
          inherit gopurs;
          purs-official = pkgs.purs-bin.purs-0_15_16;
          inherit (toolchains) nodejs go;
          default = gopurs;
        });
      apps = forAllSystems (system:
        let
          app = {
            type = "app";
            program = "${self.packages.${system}.gopurs}/bin/gopurs";
            meta.description = "Compile PureScript to Go using the embedded mu frontend";
          };
        in
        {
          gopurs = app;
          default = app;
        });
      checks = forAllSystems (system: import ./nix/checks.nix {
        pkgs = pkgsFor system;
        packages = self.packages.${system};
      });
      devShells = forAllSystems (system:
        let pkgs = pkgsFor system; toolchains = toolsFor system;
        in {
          application = pkgs.mkShell {
            name = "gopurs-application";
            packages = [
              self.packages.${system}.gopurs
              self.packages.${system}.purs-official
              pkgs.spago-bin.spago-1_0_3
              toolchains.nodejs
              toolchains.go
              pkgs.git
            ];
            GOTOOLCHAIN = "local";
            shellHook = ''
              echo "gopurs application: autonomous gopurs (embedded mu), Go 1.27.5, Node 24.8.0, Spago 1.0.3, stock purs 0.15.16"
            '';
          };
          default = pkgs.mkShell {
            name = "gopurs";
            packages = [
              self.packages.${system}.purs-official
              pkgs.spago-bin.spago-1_0_3
              pkgs.purs-tidy
              pkgs.purescript-language-server
              toolchains.nodejs
              toolchains.go
              pkgs.esbuild
              pkgs.gopls
              pkgs.git
              pkgs.python3
              pkgs.nixpkgs-fmt
            ];
            GOPURS_OFFICIAL_PURS = "${self.packages.${system}.purs-official}/bin/purs";
            GOTOOLCHAIN = "local";
            shellHook = ''
              echo "gopurs: Go 1.27.5, Node 24.8.0, Spago 1.0.3, stock purs 0.15.16 (GOPURS_OFFICIAL_PURS)"
              echo "npm ci builds the JS host; gopurs compiles PureScript autonomously via embedded mu."
            '';
          };
        });
      formatter = forAllSystems (system: (pkgsFor system).nixpkgs-fmt);
    };
}
