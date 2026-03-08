# agentctl — Agent Transport CLI

AI エージェントが CLI を介して安全にデータをやり取りできる "仮想通信" CLI ツール。
OAuth2 + PKCE によるブラウザ認証、localhost callback、トークン保存、SSE ストリーミングをサポート。

## アーキテクチャ

```
agentctl (CLI)  ──HTTP──▶  mock-auth (:9100)   OAuth2 認可サーバ
       │                   mock-api  (:9200)   メッセージ API + SSE
       │
       └── 127.0.0.1:54545  callback server (一時起動)
```

## クイックスタート

### 前提条件

- Go 1.22+
- Docker / Docker Compose

### 1. ビルド

```bash
go build -o agentctl .
```

### 2. モックサーバ起動

```bash
docker compose up -d
```

ヘルスチェックで起動を確認:
```bash
curl http://localhost:9100/health
curl http://localhost:9200/health
```

### 3. 環境診断

```bash
./agentctl doctor
```

### 4. ログイン（ブラウザが開く）

```bash
./agentctl auth login \
  --callback-port 54545 \
  --auth-url http://localhost:9100/authorize \
  --token-url http://localhost:9100/token \
  --api-base http://localhost:9200
```

ブラウザで "Approve" をクリックすると、トークンが `~/.agentctl/credentials.json` に保存されます。

### 5. 認証状態の確認

```bash
./agentctl auth status
./agentctl auth status --json
```

### 6. メッセージ送信

```bash
./agentctl send --channel task \
  --json '{"type":"request","payload":{"op":"ping"}}'
```

stdin からの送信:
```bash
echo '{"type":"request","payload":{"op":"ping"}}' | ./agentctl send --channel task --json -
```

### 7. メッセージ受信

ポーリング:
```bash
./agentctl recv --channel task
```

SSE ストリーム（リアルタイム）:
```bash
./agentctl recv --channel task --follow --format jsonl
```

テキスト表示:
```bash
./agentctl recv --channel task --follow --format text
```

### 8. ログアウト

```bash
./agentctl auth logout
```

## コマンド一覧

| コマンド | 説明 |
|---------|------|
| `agentctl version` | バージョン表示 |
| `agentctl auth login` | OAuth2 + PKCE でブラウザ認証 |
| `agentctl auth logout` | クレデンシャル削除 |
| `agentctl auth status [--json]` | 認証状態を表示 |
| `agentctl send --channel NAME --json PAYLOAD` | メッセージ送信 |
| `agentctl recv --channel NAME [--follow] [--format jsonl\|text]` | メッセージ受信 |
| `agentctl config set KEY VALUE` | 設定変更 |
| `agentctl config get KEY` | 設定取得 |
| `agentctl config list` | 全設定表示 |
| `agentctl doctor` | 環境診断 |

## 設定

設定は以下の優先順位で解決されます:

1. 環境変数（`AGENTCTL_` プレフィックス）
2. コマンドラインフラグ
3. プロジェクト設定（`./.agentctl.yaml`）
4. ユーザー設定（`~/.agentctl/config.yaml`）

### 設定キー

| キー | デフォルト | 説明 |
|-----|----------|------|
| `auth_url` | `http://localhost:9100/authorize` | 認可エンドポイント |
| `token_url` | `http://localhost:9100/token` | トークンエンドポイント |
| `api_base` | `http://localhost:9200` | API ベース URL |
| `callback_port` | `54545` | callback サーバのポート |
| `client_id` | `agentctl` | OAuth クライアント ID |

## プロジェクト構成

```
├── main.go                     # エントリポイント
├── cmd/agentctl/               # Cobra コマンド定義
├── internal/
│   ├── auth/                   # PKCE, callback server, token exchange
│   ├── store/                  # クレデンシャル保存
│   ├── client/                 # API クライアント (SSE 対応)
│   ├── proto/                  # メッセージ型定義
│   ├── doctor/                 # 環境診断
│   └── config/                 # 設定管理
├── mock-auth/                  # モック OAuth2 認可サーバ
├── mock-api/                   # モック メッセージ API サーバ
├── docker-compose.yml          # ローカル検証環境
└── docs/                       # 設計書・解説資料
    ├── design_spec.md          # 設計書
    ├── tech_notes.md           # 技術解説
    └── cli_research.md         # CLI 調査メモ
```

## セキュリティ

- **PKCE**: authorization code 盗聴対策
- **state**: CSRF 防止
- **loopback redirect**: `127.0.0.1` のみ許可
- **トークン保存**: ファイル保存時は `0600` パーミッション
- **ログマスク**: トークンはログに出力しない
- **タイムアウト**: callback server に 120 秒制限

## ドキュメント

- [設計書](docs/design_spec.md)
- [技術解説](docs/tech_notes.md)
- [CLI 調査メモ](docs/cli_research.md)
