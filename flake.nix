{
  description = "Calendar proxy: fetches ICS calendars and applies transformation rules";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (pkgs: rec {
        calendar-proxy = pkgs.buildGoModule {
          pname = "calendar-proxy";
          version = "0.1.0";
          src = self;
          vendorHash = "sha256-gZE71emQyyVA/jK8pHZqXBty7PeF8VWeQYVmtf8wKxM=";
          subPackages = [ "." ];
          meta.mainProgram = "calendar_proxy";
        };
        default = calendar-proxy;
      });

      nixosModules.default =
        {
          config,
          lib,
          pkgs,
          ...
        }:
        let
          cfg = config.services.calendar-proxy;
        in
        {
          options.services.calendar-proxy = {
            enable = lib.mkEnableOption "the calendar proxy service";

            package = lib.mkOption {
              type = lib.types.package;
              default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
              defaultText = lib.literalExpression "calendar-proxy.packages.\${system}.default";
              description = "The calendar-proxy package to run.";
            };

            listenAddress = lib.mkOption {
              type = lib.types.str;
              default = "127.0.0.1";
              description = "Address to listen on.";
            };

            port = lib.mkOption {
              type = lib.types.port;
              default = 8080;
              description = "Port to listen on.";
            };

            cacheTTL = lib.mkOption {
              type = lib.types.str;
              default = "5m";
              description = "How long to cache fetched source calendars (Go duration, e.g. `5m`).";
            };

            openFirewall = lib.mkOption {
              type = lib.types.bool;
              default = false;
              description = "Open the listen port in the firewall.";
            };
          };

          config = lib.mkIf cfg.enable {
            systemd.services.calendar-proxy = {
              description = "Calendar proxy";
              wantedBy = [ "multi-user.target" ];
              after = [ "network-online.target" ];
              wants = [ "network-online.target" ];
              serviceConfig = {
                ExecStart = lib.escapeShellArgs [
                  (lib.getExe cfg.package)
                  "-listen"
                  "${cfg.listenAddress}:${toString cfg.port}"
                  "-cache-ttl"
                  cfg.cacheTTL
                ];
                DynamicUser = true;
                Restart = "on-failure";
                # Hardening
                CapabilityBoundingSet = "";
                LockPersonality = true;
                NoNewPrivileges = true;
                PrivateDevices = true;
                PrivateTmp = true;
                ProtectClock = true;
                ProtectControlGroups = true;
                ProtectHome = true;
                ProtectHostname = true;
                ProtectKernelLogs = true;
                ProtectKernelModules = true;
                ProtectKernelTunables = true;
                ProtectSystem = "strict";
                RestrictAddressFamilies = [
                  "AF_INET"
                  "AF_INET6"
                ];
                RestrictNamespaces = true;
                RestrictRealtime = true;
                RestrictSUIDSGID = true;
                SystemCallArchitectures = "native";
                SystemCallFilter = [ "@system-service" ];
                UMask = "0077";
              };
            };

            networking.firewall.allowedTCPPorts = lib.mkIf cfg.openFirewall [ cfg.port ];
          };
        };

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell { packages = [ pkgs.go ]; };
      });

      formatter = forAllSystems (pkgs: pkgs.nixfmt);
    };
}
