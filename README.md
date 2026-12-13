# sbx-sample

Go の小さな Task API（**オニオンアーキテクチャ + Gin + Huma**）で、

- **人間用**: `devenv` / `direnv`
- **sbx（AI）用**: `mise` + `AGENTS.md`

を分けたサンプルです。

```text
ホスト (人間)                 隔離 sandbox (AI)
─────────────────────         ─────────────────────
devenv.nix / .envrc     vs    .mise.toml / AGENTS.md
devenv test-human             mise run test
```

## アーキテクチャ

```text
cmd/api                     composition root
internal/interfaces/http    Gin + Huma (外向き)
internal/application        use cases
internal/domain             entities / ports
internal/infrastructure     in-memory repository
```

依存の向きは常に外側 → 内側。domain はフレームワークを知りません。

## 人間がテストする場合

```bash
cd /path/to/sbx-sample
direnv allow          # 初回
devenv test-human     # go test ./...
devenv run-api        # http://127.0.0.1:8080/docs
```

## AI が sbx 上で動かす場合

```bash
# ホスト例
sbx run --name sbx-sample shell .

# sandbox 内 / エージェント
mise install
mise run tidy
mise run test
```

詳細手順は [`AGENTS.md`](AGENTS.md)。

## Docs

| ドキュメント | 内容 |
|--------------|------|
| [`docs/sbx-agents.md`](docs/sbx-agents.md) | Cursor / Claude Code / Codex を `sbx run` で動かす手順 |
| [`docs/sbx-benefits-and-comparison.md`](docs/sbx-benefits-and-comparison.md) | sbx のメリットと、いまの Cursor チャットとの違い |
| [`AGENTS.md`](AGENTS.md) | sandbox 内エージェント向けの実行指示（mise / テスト） |

## API（起動後）

| Method | Path | 説明 |
|--------|------|------|
| POST | `/tasks` | 作成 `{"title":"..."}` |
| GET | `/tasks` | 一覧 |
| GET | `/tasks/{id}` | 取得 |
| POST | `/tasks/{id}/complete` | 完了 |
| GET | `/docs` | OpenAPI UI（Huma） |

## レイヤ対応表

| 項目 | 人間 | sbx / AI |
|------|------|----------|
| ランタイム設定 | `devenv.nix` | `.mise.toml` |
| 指示 | README | `AGENTS.md` |
| テスト | `go test ./...` | 同じ |
