# 参考CLI 調査メモ（v0.1）

## Claude Code CLI
- `auth login/status/logout` の体系
- 設定階層や複数認証方式の入口

## Playwright CLI
- install/test/codegen 等の統合 UX
- 本実装では `doctor` を導入して導入障壁を低減

## Supabase CLI
- Docker ローカルスタックを前提とした運用
- 本実装では compose ベースの mock stack 検証を採用

## 本実装への反映
- サブコマンド体系: auth/send/recv/doctor/version
- 診断: 依存・health・callback bind チェック
- 将来拡張: config 層、stack up/down ラッパ
