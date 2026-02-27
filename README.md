# agentctl

Go 製の AI エージェント向け CLI サンプル実装です。OAuth ログイン (PKCE + localhost callback)、トークン保存、send/recv、Docker ローカル検証を含みます。

## セットアップ
```bash
go mod tidy
go build -o bin/agentctl .
```

## ローカルモック起動
```bash
docker compose up -d
```

## 動作確認
```bash
./bin/agentctl doctor
./bin/agentctl auth login --open-browser=false
./bin/agentctl auth status
./bin/agentctl send --channel demo --message "hello"
./bin/agentctl recv --channel demo
./bin/agentctl recv --channel demo --follow --format jsonl
```

## テスト
```bash
go test ./...
```
