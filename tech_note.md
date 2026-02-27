# 専門技術・アルゴリズム解説資料（v0.1）

## 1. OAuth 2.0 Authorization Code + PKCE
- `code_verifier`: 高エントロピー乱数
- `code_challenge = BASE64URL(SHA256(code_verifier))`
- `/authorize` で challenge を送り `/token` 交換時に verifier を送る

## 2. state（CSRF対策）
- callback で state 一致を検証
- state に有効期限（5分）を設定

## 3. Loopback Redirect
- `http://127.0.0.1:<port>/callback` を使用
- タイムアウト: 120秒

## 4. トークン保管
- keyring 優先
- フォールバック `~/.agentctl/credentials.json`（0600）

## 5. SSE vs WebSocket
- v0.1 は SSE 推奨（実装簡易）
- 双方向要求が増えたら WS 拡張

## 6. Idempotency
- `Idempotency-Key` ヘッダを `send` でサポート
- mock-api 側で同一キー重複を抑止
