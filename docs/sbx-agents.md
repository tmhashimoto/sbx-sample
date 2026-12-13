# sbx で Cursor / Claude Code / Codex を動かす

このリポジトリをワークスペースにして、Docker Sandboxes（`sbx`）上で各エージェントを起動する手順です。

ホストに [Docker Sandboxes CLI](https://docs.docker.com/ai/sandboxes/install/)（`sbx` / Windows なら `sbx.exe`）が必要です。NixOS-WSL 内の Docker Engine だけでは足りません。

## 共通の準備

```bash
cd /path/to/sbx-sample

sbx login
sbx policy init balanced   # 未設定なら初回のみ
```

認証はエージェントごとに異なります（下記）。GitHub 操作が必要なら:

```bash
sbx secret set github --command 'gh auth token'
```

起動後、エージェントにはこのリポジトリの [`AGENTS.md`](../AGENTS.md) が渡る想定です（mise で `go test` など）。

---

## Claude Code

```bash
cd /path/to/sbx-sample
sbx run --name sbx-sample-claude claude
```

別ディレクトリを明示する場合:

```bash
sbx run --name sbx-sample-claude claude /path/to/sbx-sample
```

プロンプト付き:

```bash
sbx run --name sbx-sample-claude claude -- "mise でテストを通して Task API の概要を説明して"
```

### 認証

- Claude サブスク: sandbox 内で `/login`（OAuth。トークンはホスト側管理）
- API キー: `sbx secret set anthropic`

公式: [Claude Code on Sandboxes](https://docs.docker.com/ai/sandboxes/agents/claude-code/)

---

## Cursor（agent CLI）

ここでの `sbx run cursor` は **Cursor エディタの Remote-WSL 接続とは別物**です。  
sandbox 内で `cursor-agent` を動かす経路です。

```bash
cd /path/to/sbx-sample
sbx run --name sbx-sample-cursor cursor
```

プロンプト例:

```bash
sbx run --name sbx-sample-cursor cursor -- -p "AGENTS.md に従ってテストを実行して"
```

### 認証

- API キー: `sbx secret set cursor`
- 未設定なら初回に OAuth プロンプト

ホストの `~/.cursor` は sandbox に入りません。プロジェクト直下の設定と `AGENTS.md` が効きます。

公式: [Cursor on Sandboxes](https://docs.docker.com/ai/sandboxes/agents/cursor/)

### エディタ UI で sandbox を開く場合（参考）

エージェント CLI ではなく、Cursor / VS Code の Remote-SSH で `.sbx` ホストに繋ぐ方法もあります。

```bash
sbx setup ssh
sbx create --name demo shell .
# Cursor: Remote-SSH → demo.sbx
```

詳細: [Connect Cursor to a sandbox](https://docs.docker.com/ai/sandboxes/integrations/cursor/)

---

## Codex

```bash
cd /path/to/sbx-sample
sbx run --name sbx-sample-codex codex
```

プロンプト例:

```bash
sbx run --name sbx-sample-codex codex -- "run mise test and summarize failures"
```

デフォルト起動フラグを活かしたまま引数を足すときは、`--` の直後をフラグから始める（[Usage](https://docs.docker.com/ai/sandboxes/usage/) 参照）。

### 認証

- 事前 OAuth: `sbx secret set openai --oauth`
- または `sbx run codex` 時にホスト側でプロンプト

公式: [Supported agents](https://docs.docker.com/ai/sandboxes/agents/)（Codex ページ）

---

## 運用チートシート

```bash
sbx ls
sbx stop sbx-sample-claude
sbx rm sbx-sample-claude

# 既存 sandbox に入る
sbx run --name sbx-sample-claude
```

エージェント共通の期待動作（この repo）:

1. `mise install`
2. `mise run tidy`
3. `mise run test`
