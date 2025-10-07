{ pkgs, lib, config, ... }:
let
  # Add secrets here like so:
  # analytics = { envVar = "ANALYTICS_URL"; };
  secretsConfig = {};

  # Function to load a secret with custom config
  loadSecretWithConfig = name: cfg: ''
    if [[ -f ./secrets/${name}.age ]]; then
      ${cfg.envVar}=$(age -d -i ~/.config/age/keys.txt ./secrets/${name}.age 2>/dev/null)
      if [[ $? -eq 0 ]]; then
        export ${cfg.envVar}
        echo "✓ Loaded ${name} → ${cfg.envVar}"
      else
        echo "❌ Failed to decrypt ${name}"
      fi
    else
      echo "⚠️  Secret file ./secrets/${name}.age not found"
    fi
  '';

  # Generate all secret loading commands
  loadAllSecrets = lib.concatStringsSep "\n"
    (lib.mapAttrsToList loadSecretWithConfig secretsConfig);
in
{
  # Add packages here:
  languages.go.enable = true;
  packages = [
    pkgs.air
    pkgs.age
    pkgs.just
		pkgs.golangci-lint
  ];

  # Add runtime scripts here:
  scripts = {};

  # Additional processes can be added here:
  process.managers.process-compose.enable = true;
  processes = {
    go-dev.exec = "air";
  };

  # Show loaded development environment:
  enterShell = ''
    echo "🔐 Loading development secrets..."
    ${loadAllSecrets}
    echo "✅ Development environment ready"
    echo "📊 Available environment variables:"
    ${lib.concatStringsSep "\n" (lib.mapAttrsToList (name: cfg:
      ''echo "  ${cfg.envVar} (from ${name}.age)"''
    ) secretsConfig)}
  '';
}