# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

@AGENTS.md

> 上記 `AGENTS.md`（英語、フレームワーク同梱）にディレクトリ構成・コマンド・コーディング規約・スキル一覧がまとまっている。本ファイルはそれを前提に、本プロジェクト固有の情報を日本語で補足する。

## プロジェクト概要

- 名称: scriptor-studiorum
- 目的: 自身の学習内容を記録・振り返り（確認）できる Web アプリケーション。
- 詳細な要件は別途作成予定。要件が未確定の機能は推測で実装せず、ユーザーに確認すること。
- 個人開発であり、Laravel for Go のキャッチアップも兼ねている。
- 設計方針: 画面とデータのやり取りは Inertia（ハンドラから props を渡す）だけで実装するのを基本とする。`routes/api.go` の JSON API や、React から `fetch` で API を呼ぶ構成は、ユーザーから明示的に要望があった場合のみ採用する。
- 技術スタック: Laravel for Go（`go.laravel.com` v0.3.0, Go 1.27）+ Inertia v3 + React 19 + TypeScript + Tailwind CSS v4（ビルドは Vite Plus `vp`）。

## 開発環境（Docker）

開発は Docker 上で行う。`AGENTS.md` や本ファイルの `go` / `npm` コマンドは、`docker compose exec app` を付けてコンテナ内で実行する。`laravel` CLI はコンテナに入っていないため `go run . <command>` を使う。

- 起動 / 停止: `docker compose up -d` / `docker compose down`（`docker/app/` を変更したら `up -d --build`）
- ログ: `docker compose logs -f app`
- マイグレーション: `docker compose exec app go run . migrate`
- テスト: `docker compose exec app go test ./...`

構成:

- `app`（Go 1.27.5 + Node.js 26）: `npm run dev` で Go サーバー・キューワーカー・Vite をまとめて起動する。
- `mysql`（9.7.4 LTS）: テストが `laravel_test_N` データベースを自動作成するため、アプリは root で接続する。
- `DATABASE_URL` は `compose.yaml` の値が `.env` より優先される。
- `node_modules` はコンテナ専用ボリュームで、ホスト側とは別物。`package-lock.json` を変更したら `docker compose restart app` で入れ直される。
- ホスト側ポートが衝突する場合は `FORWARD_APP_PORT` / `FORWARD_VITE_PORT` / `FORWARD_DB_PORT` で変更する。

## よく使うコマンド

`AGENTS.md` の Commands に加えて:

- 開発サーバー一式（Go サーバー + キューワーカー + Vite）: `npm run dev`（Docker では `app` コンテナの起動時に自動で実行される）
  - Go 側は `air` でホットリロード（設定: `.air.toml`）。キューワーカーは `queue:work` を air 経由で起動。
- 単一テストの実行: `go test ./tests/feature -run TestTheWelcomePageRenders`
- アプリの URL: `http://localhost:8000`（`APP_URL`）、ヘルスチェック: `/up`

## アーキテクチャの要点

- エントリポイントは `main.go` → `bootstrap.Options()`。ルート・ミドルウェア・DB ドライバ・マイグレーション・シーダー・コマンド・ジョブ・リスナー・サービスはすべて `bootstrap/app.go` で登録する。新しいマイグレーション／シーダー／ジョブ等を作ったら、各パッケージの集約変数（`migrations.All`, `seeders.All`, `jobs.All` など）への登録を忘れないこと。
- リクエストの流れ: `routes/web.go` → `handlers/<resource>` → `inertia` でレスポンス → `resources/js/pages/<Page>.tsx` が描画。
- Inertia の共有 props（全ページ共通）は `bootstrap/app.go` の `share` 関数で定義（現在は `name` と `status`）。
- Web ミドルウェアでセッション認証 `auth.Session[models.User]` を適用済み。
- テストは `tests.New(t)` で生成するクライアントを使用。キャッシュ・セッション・キュー等はメモリ／同期ドライバに差し替えられるが、`laraveltest.RefreshDatabase` を使うため **DB への接続が必要**（`DATABASE_URL`）。

## 注意点

- DB ドライバは MySQL（`bootstrap/app.go` で `mysql.Driver` を登録、`.env` の `DATABASE_URL` も `mysql://`）。一方 `.env.example` はテンプレートのまま `postgres://` になっているため、参照する際は混同しないこと。
- セッション・キャッシュ・キューはいずれも `database` ドライバ（`.env`）なので、ローカル実行時もマイグレーション済みの DB が必要。
- ルートディレクトリの `app` はビルド済みバイナリ（`.gitignore` 対象）。編集・参照対象ではない。

### コメント時の注意点

- コードコメントは基本的には記載しないこと
- コメントするかどうかの判断はそのコードからは実装背景が分からない場合のみ記載する
  - コメントする場合にも冗長なものではなく、端的に実装背景を説明すること
  - 実装背景についてもコードを読めば判断できるような単純なものはコメント記載しないこと
