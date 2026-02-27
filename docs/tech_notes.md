# 専門技術・アルゴリズム解説資料（v0.1）

## 1. OAuth 2.0 Authorization Code + PKCE（public client向け）

CLI のような "クライアントシークレットを安全に保持できない" アプリは **PKCE** を使うのが標準的です。

### 1.1 PKCE の要点

```
[CLI]                           [認可サーバ]
  |                                  |
  |-- code_verifier = random(64B) ---|
  |-- code_challenge = B64URL(      |
  |       SHA256(code_verifier))    |
  |                                  |
  |--- /authorize ------------------>|
  |    ?code_challenge=...           |
  |    &code_challenge_method=S256   |
  |                                  |
  |<-- code (via redirect) ---------|
  |                                  |
  |--- /token --------------------->|
  |    code=...                      |
  |    code_verifier=...             |
  |                                  |
  |    サーバ側で検証:               |
  |    SHA256(code_verifier)         |
  |    == code_challenge ?           |
  |                                  |
  |<-- access_token + refresh_token -|
```

- `code_verifier`：64 バイトのランダム値を Base64URL エンコード（86文字）
- `code_challenge = BASE64URL(SHA256(code_verifier))`
- `/authorize` に `code_challenge` を送り、`/token` 交換時に `code_verifier` を送る
- 認可サーバは `SHA256(code_verifier)` が最初の `code_challenge` と一致することを検証
- これにより、盗聴された `code` 単体では token に交換できない

### 1.2 state の要点（CSRF 対策）

- `/authorize` リクエストに `state`（32 バイトのランダム値）を含める
- callback で同じ値が返ることを確認
- state は保存し、**有効期限**を設ける（例 5 分）
- 不一致の場合は処理を中断（CSRF 攻撃の可能性）

### 1.3 Go 実装の要点

```go
// code_verifier 生成
buf := make([]byte, 64)
rand.Read(buf)
verifier := base64.RawURLEncoding.EncodeToString(buf)

// code_challenge 生成
h := sha256.Sum256([]byte(verifier))
challenge := base64.RawURLEncoding.EncodeToString(h[:])
```

## 2. Loopback Redirect（localhost callback）

CLI は一時的にローカル HTTP サーバを起動し、`http://127.0.0.1:<port>/callback` を redirect_uri にする方式。

### フロー

1. CLI がランダムポート（または指定ポート）で HTTP サーバを起動
2. ブラウザで認可 URL を開く
3. ユーザーが承認すると、IdP が `http://127.0.0.1:<port>/callback?code=...&state=...` にリダイレクト
4. CLI の HTTP サーバがリクエストを受け取り、code を取得
5. HTTP サーバをシャットダウン

### 利点
- device code 方式より UX が良い（ブラウザでの直接ログイン）
- ユーザーが手動でコードをコピーする必要がない

### 注意点
- ポート競合の可能性 → 設定で変更可能にする
- ファイアウォールが localhost をブロックするケース
- タイムアウト設定が必要（120 秒をデフォルト）

## 3. トークン保管（Keyring / ファイル）

### OS keyring（推奨）

| OS | バックエンド |
|----|------------|
| macOS | Keychain |
| Windows | Credential Manager |
| Linux | Secret Service (GNOME Keyring / KDE Wallet) |

Go では `zalando/go-keyring` で統一的に扱える。

### ファイル保存（フォールバック）

- パス: `~/.agentctl/credentials.json`
- パーミッション: `0600`（owner のみ読み書き）
- 内容:

```json
{
  "access_token": "at_...",
  "refresh_token": "rt_...",
  "expires_at": "2024-01-01T01:00:00Z",
  "scope": "messages:write messages:read stream:read",
  "token_url": "http://localhost:9100/token",
  "client_id": "agentctl",
  "api_base": "http://localhost:9200"
}
```

### セキュリティ注意事項
- トークンはログに出さない（マスク表示: `at_X...XXXX`）
- `.gitignore` に `~/.agentctl/` 相当を含める
- CI 環境では環境変数 `AGENTCTL_ACCESS_TOKEN` でも注入可能にする

## 4. メッセージングの配信（SSE vs WebSocket）

### SSE（Server-Sent Events）

| 項目 | 内容 |
|------|------|
| プロトコル | HTTP/1.1 テキストストリーム |
| 方向 | サーバ → クライアント（片方向）|
| フォーマット | `event: type\ndata: payload\n\n` |
| 再接続 | ブラウザは自動、CLI は実装が必要 |
| プロキシ相性 | 良好（通常の HTTP） |
| 実装コスト | 低い |

### WebSocket

| 項目 | 内容 |
|------|------|
| プロトコル | HTTP Upgrade → WS |
| 方向 | 双方向 |
| フォーマット | バイナリ or テキストフレーム |
| 再接続 | 手動実装が必要 |
| プロキシ相性 | 要注意（Upgrade が必要）|
| 実装コスト | 中程度 |

### 本設計の方針

v0.1 は **SSE** を採用：
- `recv --follow` は SSE クライアントとして実装
- サーバ側は `text/event-stream` で配信
- 15 秒ごとに `ping` イベントで接続維持

双方向が必要になった段階で WebSocket を追加拡張する。

## 5. Idempotency（重複投入対策）

エージェントがリトライする前提だと、`send` の重複を避けたい。

### 仕組み

1. クライアントが `Idempotency-Key` ヘッダ（またはメッセージの `idempotency_key`）を付与
2. サーバは一定期間（例: 24 時間）キーを保持
3. 同じキーのリクエストには、最初の処理結果を返す

```bash
agentctl send --channel task \
  --json '{"op":"deploy","target":"staging"}' \
  --idempotency-key "deploy-staging-20240101"
```

## 6. セキュリティ最小セット（v0.1）

| 対策 | 説明 |
|------|------|
| PKCE | authorization code 盗聴対策 |
| state | CSRF 防止 |
| loopback redirect | リダイレクト先を localhost に限定 |
| keyring 優先 | OS のセキュアストレージを優先使用 |
| ログマスク | トークンのログ出力を抑制 |
| タイムアウト | callback server に 120 秒制限 |
| ファイル権限 | credentials.json を 0600 で保存 |

## 7. Lazy Token Refresh

```
[agentctl send]
    │
    ├─ credentials をロード
    │
    ├─ expires_at - now < 60秒 ?
    │   ├─ YES → /token に refresh_token で更新
    │   │        → 新しい credentials を保存
    │   └─ NO  → そのまま使う
    │
    └─ API リクエスト (Bearer token)
```

これにより、ユーザーが明示的に `auth login` を再実行しなくても、トークンが自動的に更新される。
