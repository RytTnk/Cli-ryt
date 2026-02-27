# 参考 CLI 調査メモ

## Playwright CLI
- install/test/codegen など導線が統合され導入障壁が低い
- 本実装では `doctor` コマンドを導入し類似 UX を反映

## Supabase CLI
- Docker スタックを前提にローカル開発を標準化
- 本実装では compose で mock-auth / mock-api を提供

## Claude Code CLI
- `auth login/status/logout` の直感的コマンド体系
- ローカル設定/認証情報管理を分離
- 本実装でも同等のサブコマンド骨格を採用
