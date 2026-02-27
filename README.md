# Agent Transport CLI（agentctl）ローカル検証（v0.1）

## 1) 起動
```bash
docker compose up -d
```

## 2) ビルド
```bash
go mod tidy
go build -o bin/agentctl .
```

## 3) ログイン
```bash
./bin/agentctl auth login --callback-port 54545 \
  --auth-url http://localhost:9100/authorize \
  --token-url http://localhost:9100/token \
  --api-base http://localhost:9200 \
  --no-browser
```

## 4) 送信
```bash
./bin/agentctl send --channel task \
  --json '{"type":"request","payload":{"op":"ping"}}' \
  --idempotency-key req-1
```

## 5) 受信
```bash
./bin/agentctl recv --channel task --format jsonl
./bin/agentctl recv --channel task --follow --format jsonl
```

## 6) 診断
```bash
./bin/agentctl doctor
```

## 7) テスト
```bash
go test ./...
```
