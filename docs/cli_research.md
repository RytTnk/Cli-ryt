# 参考CLI 調査メモ（v0.1）

## 1. Claude Code CLI（認証/設定の要素）

### 認証モデル
- CLI から `auth login/status/logout` を提供し、ブラウザログインを含む複数方式をサポート
- ローカル/プロジェクト階層の設定を持つ（user → project → managed の優先度）
- OAuth2 ベースのブラウザ認証フロー + localhost callback パターンを採用

### 設定階層
- User level: `~/.claude.json` または OS keychain
- Project level: プロジェクトディレクトリ内の設定
- 環境変数によるオーバーライドをサポート

### Agent CLI への取り込み
- `auth login/logout/status` のサブコマンド構造を採用
- 設定の優先順位: env > project config > user config（viper で実現）
- トークン保存に OS keyring 優先 + ファイルフォールバックの二段構え

## 2. Playwright CLI（テスト実行・ツール統合の要素）

### 特徴
- `npx playwright ...` 形式で、テスト実行・デバッグ・コード生成等を CLI から統合
- `install` のように "依存物の取得" を CLI で完結させる（UX を強化）
- `npx playwright install chromium` のようにブラウザ依存も CLI 管理

### CLI UX パターン
- **ワンコマンド実行**: `npx playwright test` で即座にテスト開始
- **自己診断**: `npx playwright doctor` 相当の機能で環境問題を検出
- **プログレス表示**: リッチな端末出力でステータスを可視化

### Agent CLI への取り込み
- `doctor` コマンド: Docker, ネットワーク, ポート, ブラウザ起動可否を一括診断
- "1 コマンドで環境準備と確認を終える" 設計思想
- `agentctl doctor` で全依存のヘルスチェックを実現

## 3. Supabase CLI（Docker ローカル環境の要素）

### 特徴
- ローカル開発を Docker に寄せ、CLI が start/stop/status を一括管理する思想
- `supabase start` で PostgreSQL, Auth, Storage 等のローカルスタックを起動
- "ローカルに mini-stack を立てる" を標準化

### Docker 管理パターン
- Docker Compose をラップして CLI から操作
- ヘルスチェックで依存サービスの起動完了を待機
- ポートマッピングを CLI が管理

### Agent CLI への取り込み
- `docker compose up` で mock-auth + mock-api を起動する構成
- ヘルスチェック付きで起動完了を保証
- 将来的に `agentctl stack up/down` で Compose を薄くラップしてもよい
- CI にも載せやすい "ローカルで完結する検証" の実現

## 4. 本設計に取り込むパターンまとめ

### サブコマンド体系
Claude Code の `auth`, Playwright の `install/test`, Supabase の `start/stop` を参考に:
- `auth`: login, logout, status
- `send/recv`: メッセージ通信
- `config`: set, get, list
- `doctor`: 環境診断

### 自己診断（doctor）
Playwright の "依存チェック" パターンを拡張:
- Docker デーモンの起動確認
- mock-auth / mock-api の `/health` 疎通
- callback ポートの bind 可否
- ブラウザ起動コマンドの存在確認

### 設定階層
Claude Code の設定モデルを踏襲:
- User level: `~/.agentctl/config.yaml`
- Project level: `./.agentctl.yaml`
- 環境変数: `AGENTCTL_` プレフィックス
- viper による優先度管理

### Docker ローカル開発
Supabase CLI のパターン:
- `docker-compose.yml` で mock サーバ群を定義
- ヘルスチェックで起動完了を検証
- ホスト上の CLI からコンテナへ HTTP 通信

## 5. 近年の CLI 設計トレンド

| トレンド | 例 | 本設計での対応 |
|---------|---|--------------|
| サブコマンド階層 | `gh pr create`, `supabase db push` | `agentctl auth login`, `agentctl config set` |
| 自己診断 | `npx playwright doctor` | `agentctl doctor` |
| JSON 出力 | `gh issue list --json` | `agentctl auth status --json`, `--format jsonl` |
| Docker ローカル開発 | `supabase start` | `docker compose up` |
| OS keyring 利用 | `aws-vault`, `1password-cli` | `go-keyring` フォールバック付き |
| stdin/stdout パイプ | `jq`, `gh api` | `agentctl send --json -`, `agentctl recv --format jsonl` |
