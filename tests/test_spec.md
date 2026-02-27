# 簡易テスト仕様

- 単体テスト
  - PKCE 生成
  - Config default
  - comm クライアントの Bearer 付与
- 手動結合テスト
  - `auth login --callback-port 54545`
  - `send --idempotency-key` と重複抑止
  - `recv --follow --format jsonl`
- 受け入れ観点
  - `doctor` の依存/health/callback bind 診断
