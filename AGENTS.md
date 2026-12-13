# Agent instructions (Docker sbx / isolated sandbox)

You are in an isolated sandbox. Host Nix / devenv / Home Manager are **not** available.

This repo is a Go API using onion architecture + Gin + Huma.

## Runtime: mise

1. If `mise` is missing, install it:
   ```bash
   curl https://mise.run | sh
   export PATH="$HOME/.local/bin:$PATH"
   ```
2. From the project root:
   ```bash
   mise install
   mise run tidy
   mise run test
   ```

## Architecture map

- `internal/domain` — entities and ports
- `internal/application` — use cases
- `internal/infrastructure` — adapters (in-memory repo)
- `internal/interfaces/http` — Gin + Huma HTTP layer
- `cmd/api` — composition root

## Do / Don't

- Do keep domain free of Gin/Huma imports.
- Do run `mise run test` before claiming done.
- Don't rely on `devenv` or host Go toolchains.
- Prefer small, focused changes with tests.

## Human path (reference only)

Humans use `devenv` / `direnv` on the host — see `README.md`.
