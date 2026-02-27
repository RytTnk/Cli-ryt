# agentctl 設計書

## 目的
Claude Code 風の CLI 認証 UX を持つ AI エージェント制御 CLI を Go で実装する。

## 要件対応
- OAuth2 Authorization Code + PKCE + localhost callback (`127.0.0.1:38080/callback`)
- トークン保存は OS Keyring 優先、失敗時は `~/.agentctl/token.json`
- 仮想通信は `send` / `recv` を中心に構成し、`recv --follow --format jsonl` を標準導線とする
- Docker Compose で mock-auth / mock-api を立ち上げローカル検証を完結

## CLI 仕様
- `agentctl auth login [--open-browser]`
- `agentctl auth status`
- `agentctl auth logout`
- `agentctl send --channel <id> --message <text>`
- `agentctl recv --channel <id> [--follow] [--format jsonl]`
- `agentctl doctor`

## アーキテクチャ
- `internal/auth`: PKCE 生成、localhost callback、token exchange
- `internal/store`: keyring + file fallback
- `internal/comm`: mock API への send/recv(SSE)
- `internal/doctor`: 実行環境チェック
- `mocks/*`: ローカル検証向けモックサービス
