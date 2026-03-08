# agentctl アーキテクチャ図・API 通信関係図

## 1. 全体アーキテクチャ（コンポーネント構成）

```mermaid
graph TB
    subgraph Host["ホスト環境"]
        CLI["agentctl<br/>(Go CLI バイナリ)"]
        Browser["ブラウザ"]
        Callback["Callback Server<br/>127.0.0.1:54545"]
        CredFile["~/.agentctl/<br/>credentials.json"]

        CLI -->|"ブラウザ起動<br/>(xdg-open / open)"| Browser
        CLI -->|"一時起動"| Callback
        CLI -->|"Save / Load"| CredFile
    end

    subgraph Docker["Docker Compose"]
        MockAuth["mock-auth<br/>:9100<br/>(OAuth2 認可サーバ)"]
        MockAPI["mock-api<br/>:9200<br/>(メッセージ API + SSE)"]
    end

    Browser -->|"GET /authorize<br/>code_challenge, state"| MockAuth
    MockAuth -->|"302 Redirect<br/>code, state"| Callback
    CLI -->|"POST /token<br/>code, code_verifier"| MockAuth
    CLI -->|"POST /v1/messages<br/>Bearer token"| MockAPI
    CLI -->|"GET /v1/stream<br/>SSE (Bearer token)"| MockAPI
```

## 2. Go パッケージ依存関係

```mermaid
graph TD
    main["main.go"]
    root["cmd/agentctl<br/>root.go"]
    auth_cmd["cmd/agentctl<br/>auth.go"]
    send_cmd["cmd/agentctl<br/>send.go"]
    recv_cmd["cmd/agentctl<br/>recv.go"]
    config_cmd["cmd/agentctl<br/>config.go"]
    doctor_cmd["cmd/agentctl<br/>doctor.go"]
    version_cmd["cmd/agentctl<br/>version.go"]

    auth_pkg["internal/auth<br/>pkce.go / callback.go / token.go"]
    store_pkg["internal/store<br/>store.go"]
    client_pkg["internal/client<br/>client.go"]
    proto_pkg["internal/proto<br/>message.go"]
    config_pkg["internal/config<br/>config.go"]
    doctor_pkg["internal/doctor<br/>doctor.go"]

    main --> root
    root --> auth_cmd
    root --> send_cmd
    root --> recv_cmd
    root --> config_cmd
    root --> doctor_cmd
    root --> version_cmd

    auth_cmd --> auth_pkg
    auth_cmd --> store_pkg
    auth_cmd --> config_pkg

    send_cmd --> client_pkg
    send_cmd --> store_pkg

    recv_cmd --> client_pkg
    recv_cmd --> proto_pkg
    recv_cmd --> store_pkg

    config_cmd --> config_pkg
    doctor_cmd --> doctor_pkg
    doctor_cmd --> config_pkg

    client_pkg --> auth_pkg
    client_pkg --> proto_pkg
    client_pkg --> store_pkg

    style auth_pkg fill:#e8f4fd,stroke:#2196f3
    style store_pkg fill:#fff3e0,stroke:#ff9800
    style client_pkg fill:#e8f5e9,stroke:#4caf50
    style proto_pkg fill:#fce4ec,stroke:#e91e63
    style config_pkg fill:#f3e5f5,stroke:#9c27b0
    style doctor_pkg fill:#e0f2f1,stroke:#009688
```

## 3. OAuth2 + PKCE 認証フロー（シーケンス図）

```mermaid
sequenceDiagram
    actor User as ユーザー
    participant CLI as agentctl<br/>(CLI)
    participant CB as Callback Server<br/>127.0.0.1:54545
    participant Browser as ブラウザ
    participant Auth as mock-auth<br/>:9100
    participant Store as credentials.json

    User->>CLI: agentctl auth login
    CLI->>CLI: code_verifier = random(64B)<br/>code_challenge = B64URL(SHA256(verifier))<br/>state = random(32B)

    CLI->>CB: 起動 (127.0.0.1:54545/callback)
    CLI->>Browser: URL を開く<br/>/authorize?code_challenge=...&state=...

    Browser->>Auth: GET /authorize
    Auth->>Browser: 承認ページ HTML 表示

    User->>Browser: "Approve" クリック
    Browser->>Auth: POST /approve (session_id)
    Auth->>Auth: code = random(48) 生成

    Auth->>CB: 302 Redirect<br/>/callback?code=XXX&state=YYY
    CB->>CB: state 検証 (一致確認)
    CB->>Browser: "Authentication Successful" HTML

    CB->>CLI: CallbackResult{Code, State}

    CLI->>Auth: POST /token<br/>grant_type=authorization_code<br/>code=XXX, code_verifier=ZZZ
    Auth->>Auth: SHA256(code_verifier) == code_challenge ?
    Auth->>CLI: access_token (at_...), refresh_token (rt_...)

    CLI->>Store: Save(credentials)
    CLI->>User: "Login successful!"
```

## 4. メッセージ送受信フロー（シーケンス図）

```mermaid
sequenceDiagram
    actor Agent as AI エージェント
    participant CLI as agentctl<br/>(CLI)
    participant Store as credentials.json
    participant API as mock-api<br/>:9200
    participant Auth as mock-auth<br/>:9100

    Note over Agent,API: === 送信フロー ===

    Agent->>CLI: agentctl send --channel task --json '{...}'
    CLI->>Store: Load credentials
    Store->>CLI: Credentials (token, expires_at)

    alt トークンが期限切れ間近 (< 60秒)
        CLI->>Auth: POST /token (refresh_token)
        Auth->>CLI: new access_token
        CLI->>Store: Save(new credentials)
    end

    CLI->>API: POST /v1/messages<br/>Authorization: Bearer at_...<br/>Idempotency-Key: key
    API->>API: トークン検証 (at_ prefix)
    API->>API: メッセージ保存 (in-memory)
    API-->>API: SSE 購読者に broadcast
    API->>CLI: 201 {id: "msg_...", timestamp: "..."}
    CLI->>Agent: "Message sent: id=msg_..."

    Note over Agent,API: === 受信フロー（ポーリング）===

    Agent->>CLI: agentctl recv --channel task
    CLI->>Store: Load credentials
    CLI->>API: GET /v1/messages?channel=task&since=...
    API->>CLI: [Message, Message, ...]
    CLI->>Agent: jsonl 出力 (1行1JSON)

    Note over Agent,API: === 受信フロー（SSE ストリーム）===

    Agent->>CLI: agentctl recv --channel task --follow
    CLI->>Store: Load credentials
    CLI->>API: GET /v1/stream?channel=task<br/>Accept: text/event-stream

    loop SSE ストリーム
        API-->>CLI: event: ping\ndata: {"time":"..."}
        API-->>CLI: event: message\ndata: {Message JSON}
        CLI-->>Agent: jsonl / text 出力
    end
```

## 5. トークンライフサイクル（状態遷移図）

```mermaid
stateDiagram-v2
    [*] --> NotLoggedIn: 初期状態

    NotLoggedIn --> Authenticating: auth login 実行
    Authenticating --> TokenValid: トークン取得成功
    Authenticating --> NotLoggedIn: エラー / タイムアウト

    TokenValid --> TokenValid: API リクエスト成功
    TokenValid --> TokenExpiringSoon: expires_at - now < 60s

    TokenExpiringSoon --> Refreshing: Lazy Refresh 開始
    Refreshing --> TokenValid: refresh 成功 (新トークン保存)
    Refreshing --> TokenExpired: refresh 失敗

    TokenValid --> TokenExpired: 期限切れ
    TokenExpired --> Authenticating: auth login 再実行

    TokenValid --> NotLoggedIn: auth logout
    TokenExpiringSoon --> NotLoggedIn: auth logout
    TokenExpired --> NotLoggedIn: auth logout
```

## 6. mock-api 内部構造（メッセージング）

```mermaid
graph LR
    subgraph Endpoints
        POST_MSG["POST /v1/messages"]
        GET_MSG["GET /v1/messages"]
        GET_STREAM["GET /v1/stream<br/>(SSE)"]
    end

    subgraph InMemory["In-Memory Store"]
        MsgSlice["[]message<br/>(RWMutex)"]
        SubMap["map[chan]channel<br/>SSE Subscribers"]
    end

    POST_MSG -->|"append"| MsgSlice
    POST_MSG -->|"broadcast"| SubMap
    GET_MSG -->|"filter by<br/>channel & since"| MsgSlice
    GET_STREAM -->|"register"| SubMap
    SubMap -->|"event: message"| GET_STREAM

    subgraph Auth["認可チェック"]
        BearerCheck["Bearer at_*<br/>トークン検証"]
    end

    POST_MSG -.->|"checkAuth()"| BearerCheck
    GET_MSG -.->|"checkAuth()"| BearerCheck
    GET_STREAM -.->|"checkAuth()"| BearerCheck

    style Auth fill:#fff3e0,stroke:#ff9800
```

## 7. Doctor 診断チェックフロー

```mermaid
graph TD
    Start["agentctl doctor"]

    Start --> C1["Docker daemon<br/>docker info"]
    Start --> C2["mock-auth health<br/>GET :9100/health"]
    Start --> C3["mock-api health<br/>GET :9200/health"]
    Start --> C4["Callback port<br/>bind 127.0.0.1:54545"]
    Start --> C5["Browser open<br/>xdg-open / open / start"]

    C1 -->|成功| OK1["[OK]"]
    C1 -->|失敗| NG1["[NG]"]
    C2 -->|200 OK| OK2["[OK]"]
    C2 -->|接続失敗| NG2["[NG]"]
    C3 -->|200 OK| OK3["[OK]"]
    C3 -->|接続失敗| NG3["[NG]"]
    C4 -->|bind 可能| OK4["[OK]"]
    C4 -->|使用中| WARN4["[!!]"]
    C5 -->|コマンド存在| OK5["[OK]"]
    C5 -->|見つからない| WARN5["[!!]"]

    OK1 & OK2 & OK3 & OK4 & OK5 --> Result["All checks passed."]
    NG1 & NG2 & NG3 & WARN4 & WARN5 --> ResultNG["Some checks failed."]

    style OK1 fill:#e8f5e9,stroke:#4caf50
    style OK2 fill:#e8f5e9,stroke:#4caf50
    style OK3 fill:#e8f5e9,stroke:#4caf50
    style OK4 fill:#e8f5e9,stroke:#4caf50
    style OK5 fill:#e8f5e9,stroke:#4caf50
    style NG1 fill:#ffebee,stroke:#f44336
    style NG2 fill:#ffebee,stroke:#f44336
    style NG3 fill:#ffebee,stroke:#f44336
    style WARN4 fill:#fff3e0,stroke:#ff9800
    style WARN5 fill:#fff3e0,stroke:#ff9800
```

## 8. Docker Compose デプロイ構成

```mermaid
graph TB
    subgraph Host["ホスト OS"]
        CLI["agentctl バイナリ"]
        Browser["ブラウザ"]
        CB["127.0.0.1:54545<br/>Callback Server"]
    end

    subgraph DockerNetwork["Docker Compose Network"]
        subgraph AuthContainer["mock-auth コンテナ"]
            AuthApp["Go HTTP Server<br/>:9100"]
            AuthHealth["/health"]
            AuthEndpoints["/authorize<br/>/approve<br/>/token<br/>/.well-known/openid-configuration"]
        end

        subgraph APIContainer["mock-api コンテナ"]
            APIApp["Go HTTP Server<br/>:9200"]
            APIHealth["/health"]
            APIEndpoints["POST /v1/messages<br/>GET /v1/messages<br/>GET /v1/stream (SSE)"]
        end
    end

    CLI -->|":9100"| AuthApp
    CLI -->|":9200"| APIApp
    Browser -->|":9100"| AuthApp
    AuthApp -->|"302 Redirect"| CB

    AuthContainer -.->|"healthcheck<br/>5s interval"| AuthHealth
    APIContainer -.->|"healthcheck<br/>5s interval"| APIHealth

    style Host fill:#e3f2fd,stroke:#1565c0
    style DockerNetwork fill:#f1f8e9,stroke:#558b2f
```
