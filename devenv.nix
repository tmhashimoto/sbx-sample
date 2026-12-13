# Human path: Nix-based environment (not available inside Docker sbx)
{ pkgs, ... }: {
  languages.go.enable = true;

  packages = with pkgs; [
    go
    gotools
    golangci-lint
    git
  ];

  scripts.test-human.exec = ''
    set -euo pipefail
    echo "==> human path: devenv + go test"
    go test ./...
  '';

  scripts.run-api.exec = ''
    set -euo pipefail
    go run ./cmd/api
  '';

  enterShell = ''
    echo "sbx-sample human env ready (Go + Gin + Huma)."
    echo "  devenv test-human"
    echo "  devenv run-api     # http://127.0.0.1:8080/docs"
    echo "Agent/sbx path: see AGENTS.md (mise)."
  '';
}
