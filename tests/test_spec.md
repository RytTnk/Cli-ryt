# 簡易テスト仕様

- 単体テスト: PKCE 計算、config default、send/recv クライアント
- 結合テスト(手動): docker compose 起動後に auth login -> send -> recv
- 受け入れ観点: CLI の auth/status/logout および recv --follow の JSONL 出力
