# 仮想通信CLI（Agent Transport CLI）設計書（v0.1）

## 1. 目的 / 背景
Claude Code CLI の「ブラウザ OAuth ログイン → localhost コールバック → トークン保存 → 以降の API 呼び出しに Bearer を付与」という体験を参考に、**AI エージェントが CLI を介して安全にデータをやり取りできる**“仮想通信”CLIを実装する。

## 2. 非ゴール
- 実運用の外部 IdP / SSO 連携の完全互換。
- HSM/TPM などの高度鍵管理。

## 3. 想定ユースケース
1) `agentctl auth login` でログインしてトークン取得
2) `agentctl send --channel task --json '{...}'` でジョブ投入
3) `agentctl recv --follow --format jsonl` でストリーム受信
4) `agentctl auth status` で有効期限を確認

## 4. 技術選定
- 言語: Go
- OAuth: Authorization Code + PKCE
- トークン保管: keyring 優先 / `~/.agentctl/credentials.json` フォールバック
- ストリーム: SSE（将来 WS 拡張）

## 5. 実装モジュール
- `internal/auth`: PKCE/state/callback/token exchange
- `internal/store`: keyring + file fallback
- `internal/comm`: Bearer 付き send/recv/SSE
- `internal/proto`: Message モデル
- `internal/doctor`: 依存/health/callback bind 診断

## 6. 受け入れ基準
- `auth login` で localhost callback 経由で認証完了
- `send` が Bearer 付きで送信可能
- `recv --follow` が JSONL 出力
- `docker compose up` でローカル検証可能
