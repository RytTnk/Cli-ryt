# 技術解説ノート

## OAuth2 + PKCE
- `code_verifier` は CLI 側でランダム生成
- `code_challenge = BASE64URL(SHA256(verifier))`
- 認可後の redirect を localhost callback で受け、state 検証後 token exchange

## localhost callback 設計
- バインド先は `127.0.0.1` 固定
- タイムアウトは 120 秒
- callback 処理成功時に「タブを閉じてよい」文言を返却

## トークン保存
- 第一優先: OS キーチェーン (`go-keyring`)
- フォールバック: `~/.agentctl/token.json` with `0600`

## 仮想通信
- `send`: REST POST `/v1/messages`
- `recv`: REST GET `/v1/messages`
- `recv --follow`: SSE `/v1/stream` を購読し JSONL 出力

## SSE と WebSocket
- 初期段階ではサーバ/クライアント実装コストが低い SSE を採用
- 将来双方向低遅延が必要になった場合 WebSocket に段階拡張
