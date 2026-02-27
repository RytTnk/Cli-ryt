# 仮想通信CLI（Agent Transport CLI）設計書（v0.1）

## 1. 目的 / 背景

Claude Code CLI の「ブラウザ OAuth ログイン → localhost コールバック → トークン保存 → 以降の API 呼び出しに Bearer を付与」という体験を参考に、**AI エージェントが CLI を介して安全にデータをやり取りできる**"仮想通信"CLIを実装する。

本CLIは以下を主目的とする：
- エージェントが **標準入力/標準出力** または **HTTP** 経由でメッセージを送受信（ツール実行・ジョブ投入・結果取得）。
- ローカル環境での認証・権限付与（OAuth2 + PKCE を想定）とトークン管理（保存・更新・失効）。
- Docker/Compose 上で **モック IdP（認可サーバ）** と **モック API サーバ** を立ち上げ、ローカルで一通り検証可能。

## 2. 非ゴール

- 実運用の外部 IdP / SSO 連携の完全互換（本設計は"仮想通信"が中心）。
- 高度な鍵管理（HSM/TPMなど）や大規模マルチテナント運用のフル実装。

## 3. 想定ユースケース

1. エージェントが `agentctl auth login` でログインしトークン取得
2. エージェントが `agentctl send --channel task --json '{...}'` でジョブ投入
3. `agentctl recv --follow` で結果/イベントをストリーム受信
4. `agentctl auth status` で有効期限・スコープを確認、必要なら refresh

## 4. 技術選定（言語/スタック）

### 4.1 言語：Go（推奨）

理由：
- 単一バイナリ化しやすく、CLI 配布が容易（Playwright/Supabase などの"手軽に入る CLI"体験に寄せやすい）。
- HTTP・JSON・WebSocket・OAuth2・ローカルサーバを標準/周辺ライブラリで堅牢に組める。
- Docker/Compose と相性が良い（クロスビルドも容易）。

### 4.2 コアライブラリ

| 目的 | ライブラリ |
|------|-----------|
| CLI フレームワーク | `spf13/cobra` |
| 設定管理 | `spf13/viper`（優先順位: env > project config > user config）|
| OAuth2 | `golang.org/x/oauth2`（PKCE は補助コード）|
| ローカル callback server | `go-chi/chi` または標準 `net/http` |
| トークン保管（OS keyring） | `zalando/go-keyring` |
| トークン保管（ファイル） | `~/.agentctl/credentials.json`（0600）|
| HTTP クライアント | 標準 `net/http` + `hashicorp/go-retryablehttp`（必要時）|
| WebSocket | `nhooyr.io/websocket` または `gorilla/websocket` |

## 5. 全体アーキテクチャ

### 5.1 コンポーネント

```
┌─────────────────────────────────────────────────┐
│                 Host (Developer)                 │
│                                                  │
│  ┌──────────────┐     ┌──────────────────────┐   │
│  │  agentctl    │────▶│  Browser             │   │
│  │  (CLI)       │     │  (OAuth2 login)      │   │
│  │              │◀────│                      │   │
│  │  - auth      │     └──────────────────────┘   │
│  │  - send/recv │                                │
│  │  - doctor    │     ┌──────────────────────┐   │
│  │  - config    │────▶│  127.0.0.1:54545     │   │
│  └──────┬───────┘     │  (callback server)   │   │
│         │             └──────────────────────┘   │
│         │ HTTP                                   │
│   ┌─────▼──────────────────────────────────┐     │
│   │           Docker Compose               │     │
│   │                                        │     │
│   │  ┌────────────┐   ┌────────────────┐   │     │
│   │  │ mock-auth  │   │  mock-api      │   │     │
│   │  │ :9100      │   │  :9200         │   │     │
│   │  │            │   │                │   │     │
│   │  │ /authorize │   │ POST /v1/msg   │   │     │
│   │  │ /token     │   │ GET  /v1/msg   │   │     │
│   │  │ /approve   │   │ GET  /v1/stream│   │     │
│   │  └────────────┘   └────────────────┘   │     │
│   └────────────────────────────────────────┘     │
└─────────────────────────────────────────────────┘
```

### 5.2 データフロー（OAuth2 / localhost callback）

1. `agentctl auth login` 実行
2. CLI がローカルで callback サーバ（例 `http://127.0.0.1:54545/callback`）を起動
3. CLI がブラウザを開く（`/authorize?...code_challenge=...&state=...`）
4. ユーザーがログイン/承認（モックでは"承認ボタン"）
5. 認可サーバがローカル callback に `code` と `state` をリダイレクト
6. CLI は `state` を検証し、`/token` に `code_verifier` を付けて交換
7. `access_token`（+ `refresh_token`）を安全に保存
8. 以降の API 呼び出しで `Authorization: Bearer <token>` を付与

## 6. コマンド設計（CLI UX）

### 6.1 コマンド一覧

| コマンド | 説明 |
|---------|------|
| `agentctl version` | バージョン表示 |
| `agentctl auth login [--browser\|--no-browser] [--callback-port PORT]` | ブラウザ OAuth2+PKCE ログイン |
| `agentctl auth logout` | 保存済みクレデンシャルを削除 |
| `agentctl auth status [--json]` | 認証状態を表示 |
| `agentctl send --channel NAME [--json PAYLOAD\|--file PATH] [--idempotency-key KEY]` | メッセージ送信 |
| `agentctl recv --channel NAME [--follow] [--since TS] [--format jsonl\|text]` | メッセージ受信 |
| `agentctl config set KEY VALUE` | 設定値の変更 |
| `agentctl config get KEY` | 設定値の取得 |
| `agentctl config list` | 全設定値の一覧 |
| `agentctl doctor` | 環境診断（Docker, サービス疎通, ポート, ブラウザ）|

### 6.2 I/O モード（エージェント向け）

- **jsonl（推奨）**：`agentctl recv --follow --format jsonl`
  - 1 行 1 JSON でエージェントが機械処理しやすい
- **stdin pipe**：`echo '{"..."}' | agentctl send --channel task --json -`

## 7. API 設計（仮想通信）

### 7.1 Message モデル

```json
{
  "id": "msg_...",
  "channel": "task",
  "type": "request|response|event",
  "trace_id": "trc_...",
  "timestamp": "2024-01-01T00:00:00Z",
  "from": {"agent": "planner"},
  "to": {"agent": "executor"},
  "payload": { "any": "json" }
}
```

### 7.2 エンドポイント（mock-api）

| Method | Path | 説明 |
|--------|------|------|
| `POST` | `/v1/messages` | メッセージ投入 |
| `GET` | `/v1/messages?channel=...&since=...` | メッセージ取得 |
| `GET` | `/v1/stream?channel=...` | SSE ストリーム |
| `GET` | `/health` | ヘルスチェック |

### 7.3 認可

- Bearer の存在と有効期限をチェック（モックは `at_` プレフィックスで簡易検証）
- Scope 例：`messages:write`, `messages:read`, `stream:read`

## 8. セキュリティ設計

- **PKCE**：code interception 対策（public client を想定）
- **state**：CSRF/リプレイ防止（ランダム値 + 有効期限）
- **loopback redirect**：`127.0.0.1` のみ許可
- **トークン保存**：
  - 可能なら OS keyring（`zalando/go-keyring`）
  - できない場合はファイル保存（0600）
- **refresh**：失効前に自動更新（`agentctl` 側で lazy refresh）
- **監査ログ（ローカル）**：`~/.agentctl/logs/`（PII/トークンはマスク）

## 9. Docker/Compose 検証要件

- `docker compose up` で `mock-auth` と `mock-api` が起動
- CLI はホスト OS 上で動作し、ブラウザで `mock-auth` に到達できる
- callback はホスト側（CLI）に返るため、`redirect_uri` は `http://127.0.0.1:<port>/callback`
- `agentctl doctor` で以下を検証：
  - `mock-auth` の `/health`
  - `mock-api` の `/health`
  - `redirect_uri` での callback server bind 可否

## 10. 実装方針（モジュール分割）

```
.
├── main.go                    # エントリポイント
├── cmd/agentctl/              # Cobra コマンド定義
│   ├── root.go                # ルートコマンド + viper 初期化
│   ├── version.go             # version サブコマンド
│   ├── auth.go                # auth login/logout/status
│   ├── send.go                # send コマンド
│   ├── recv.go                # recv コマンド
│   ├── config.go              # config set/get/list
│   └── doctor.go              # doctor コマンド
├── internal/
│   ├── auth/                  # PKCE, state, callback server, token exchange
│   │   ├── pkce.go
│   │   ├── callback.go
│   │   └── token.go
│   ├── store/                 # keyring / file store
│   │   └── store.go
│   ├── client/                # API client (retry, timeout)
│   │   └── client.go
│   ├── proto/                 # Message 型, jsonl encode/decode
│   │   └── message.go
│   ├── doctor/                # 診断チェック
│   │   └── doctor.go
│   └── config/                # 設定管理
│       └── config.go
├── mock-auth/                 # モック認可サーバ (Docker)
│   ├── main.go
│   └── Dockerfile
├── mock-api/                  # モック API サーバ (Docker)
│   ├── main.go
│   └── Dockerfile
├── docker-compose.yml
└── docs/
    ├── design_spec.md
    ├── tech_notes.md
    └── cli_research.md
```

## 11. テスト計画

### 単体テスト
- PKCE 生成/検証（`code_verifier` → `code_challenge` の一致）
- state 管理（期限/一致）
- token store（keyring が無い時の fallback）

### 結合テスト（docker-compose）
- `login → token → send → recv` の一連フロー

### 互換/回帰テスト
- Windows/macOS/Linux の keyring 動作差分（CI で最小確認）

## 12. 受け入れ基準（Definition of Done）

- [x] `agentctl auth login` でブラウザログイン→トークン保存まで成功
- [x] `agentctl send` が Bearer を付けて `mock-api` に POST できる
- [x] `agentctl recv --follow` がストリームでイベントを受け取れる
- [x] `docker compose up` だけでローカル検証が完結
