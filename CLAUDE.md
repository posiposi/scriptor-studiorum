# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

@AGENTS.md

> 上記 `AGENTS.md`（英語、フレームワーク同梱）にディレクトリ構成・コマンド・コーディング規約・スキル一覧がまとまっている。本ファイルはそれを前提に、本プロジェクト固有の情報を日本語で補足する。

## プロジェクト概要

- 名称: scriptor-studiorum
- 目的: 自身の学習内容を記録・振り返り（確認）できる Web アプリケーション。
- 要件は `docs/requirements.md` を参照する。「未決定」と記された項目は推測で実装せず、ユーザーに確認すること。
- 個人開発であり、Laravel for Go のキャッチアップも兼ねている。
- 設計方針: 画面とデータのやり取りは Inertia（ハンドラから props を渡す）だけで実装するのを基本とする。`routes/api.go` の JSON API や、React から `fetch` で API を呼ぶ構成は、ユーザーから明示的に要望があった場合のみ採用する。
- 技術スタック: Laravel for Go（`go.laravel.com` v0.3.0, Go 1.27）+ Inertia v3 + React 19 + TypeScript + Tailwind CSS v4（ビルドは Vite Plus `vp`）。

## 開発環境（Docker）

開発は Docker 上で行う。`AGENTS.md` や本ファイルの `go` / `npm` コマンドは、`docker compose exec app` を付けてコンテナ内で実行する。`laravel` CLI はコンテナに入っていないため `go run . <command>` を使う。

- 起動 / 停止: `docker compose up -d` / `docker compose down`（`docker/app/` を変更したら `up -d --build`）
- ログ: `docker compose logs -f app`
- マイグレーション: `docker compose exec app go run . migrate`
- 利用者の作成: `docker compose exec app go run . user:create`（対話形式）
- テスト: `docker compose exec app gotestsum`（成功と失敗を色分けして表示する）
  - 対象を絞る場合は `--` の後に `go test` の引数を渡す: `docker compose exec app gotestsum -- -run TestLogin ./tests/feature`
  - 表示形式は `.env` の `GOTESTSUM_FORMAT` で指定する（例: `testname`）。変更したら `docker compose up -d` で反映する。
  - `docker compose exec app go test ./...` でも実行できる。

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
- 単一テストの実行: `go test ./tests/feature -run TestLogin`
- アプリの URL: `http://localhost:8000`（`APP_URL`）、ヘルスチェック: `/up`

## アーキテクチャの要点

- エントリポイントは `main.go` → `bootstrap.Options()`。ルート・ミドルウェア・DB ドライバ・マイグレーション・シーダー・コマンド・ジョブ・リスナー・サービスはすべて `bootstrap/app.go` で登録する。新しいマイグレーション／シーダー／ジョブ等を作ったら、各パッケージの集約変数（`migrations.All`, `seeders.All`, `jobs.All` など）への登録を忘れないこと。
- リクエストの流れ: `routes/web.go` → `handlers/<resource>` → `inertia` でレスポンス → `resources/js/pages/<Page>.tsx` が描画。
- Inertia の共有 props（全ページ共通）は `bootstrap/app.go` の `share` 関数で定義（現在は `name` と `status`）。
- Web ミドルウェアでセッション認証 `auth.Session[models.User]` を適用済み。
- テストは `tests.New(t)` で生成するクライアントを使用。キャッシュ・セッション・キュー等はメモリ／同期ドライバに差し替えられるが、`laraveltest.RefreshDatabase` を使うため **DB への接続が必要**（`DATABASE_URL`）。

## 実装規約

以下は `AGENTS.md` やスキルの記述と食い違う場合に優先する。

- DDD で設計、実装する。層の分け方は `docs/requirements.md` を参照する。
- リポジトリ層は採用するが、メソッドと interface はユースケースで必要になったものだけを作る。全エンティティ共通の汎用リポジトリは作らない。
- ハンドラはリソースごとに1パッケージとし、パッケージ内は1アクション1ファイルに分ける。
  - ファイル名はアクション名に合わせる（`index.go`, `create.go`, `store.go`, `edit.go`, `update.go`, `destroy.go`）。
  - 1つのアクションでしか使わない型や関数はそのアクションのファイルに置く。複数のアクションで共有するもの（入力の struct など）はパッケージ名のファイル（例: `handlers/categories/categories.go`）に置く。
  - 1アクション1パッケージにはしない（パッケージ名が `index` や `store` で重複し、import の別名が必要になるため）。
- スキルが案内する `actions/` と `support/` は使わず、ユースケースは `usecase/` に置く。ハンドラからモデルを直接操作しない。
- エンティティと値オブジェクトは `domain/` 直下（`package domain`）に置く。
  - 複数の文脈の型が同じパッケージに同居するため、`Name` のような汎用的な名前は避けて `UserName` のように文脈を付ける。
- 特定のドメインモデルの集まりを表すときはファーストクラスコレクションとして定義する（例: `domain/categories.go` の `Categories`）。
  - 元になるドメインモデルと同じファイルには書かない。必ず新しいファイルを作り、その中に型と振る舞いを書く。
  - 集まりに対する振る舞いが必要になった時点で作る。ドメインモデルを実装した時点でその振る舞いが要らなければ定義しない。
- interface は実装側ではなく、利用する側のファイルで定義する。
- 1つの interface の責務は最低限にする。
  - 利用する側が実際に呼ぶメソッドだけを持たせ、使わないメソッドの実装やモックを強制しない。
  - 責務が複数になる場合は、責務ごとの小さな interface に分ける。

  ```go
  // 悪い例: 登録しかしないユースケースに、使わないメソッドまで要求する
  type CategoryRepository interface {
  	Save(ctx context.Context, category study.Category) error
  	Delete(ctx context.Context, id study.CategoryID) error
  	List(ctx context.Context, userID study.UserID) ([]study.Category, error)
  }

  type CreateCategory struct {
  	categories CategoryRepository
  }
  ```

  ```go
  // 良い例: usecase/create_category.go に、登録で呼ぶメソッドだけを定義する
  type categorySaver interface {
  	Save(ctx context.Context, category study.Category) error
  }

  type CreateCategory struct {
  	categories categorySaver
  }
  ```

- [Google Go Style Guide](https://google.github.io/styleguide/go/) に従う。ただし同ガイドが求める公開名への doc comment は、下記のコメント規約を優先して付けない。
- TDD で進める。失敗するテストを先に書き、テストコードはテーブル駆動にする。
- マイグレーションやテーブル定義（一意制約、照合順序、文字数の上限など）を検証するテストは書かない。DB の挙動を確かめるだけになるため、DB の制約で守るルールはその制約を使う機能のフィーチャーテストで振る舞いとして検証する。
- インフラは Terraform で管理し、AWS（CloudFront + ALB + ECS on Fargate + RDS for MySQL）で公開する。構成は `docs/requirements.md` の「5. インフラ」と `docs/infrastructure/infrastructure-architecture.md` を参照する。コストを優先し、リソースは最低限にする。

## ブランチの命名規則

開発ブランチ名は `issue-{GitHub の Issue 番号}` で始めて Issue の名称を簡潔に続ける。

- 形式: `issue-{番号}-{簡潔な名称}`（名称は英小文字のケバブケース）
- 例: Issue #2「プロジェクト用Readmeを記載する」は `issue-2-readme`

## 句読点の扱い

コードコメント、プルリクエスト、ドキュメントなどプロジェクト全体の文章に適用する。

- 不要な読点を打たない。列挙の区切りや読み違いを防ぐ箇所にだけ使う。
- 「〜では」「〜は」の直後に機械的に読点を付けない。
  - 悪い例: 初期リリースでは、次の機能を予定しています。
  - 良い例: 初期リリースでは次の機能を予定しています。

## 注意点

- DB ドライバは MySQL（`bootstrap/app.go` で `mysql.Driver` を登録、`.env` の `DATABASE_URL` も `mysql://`）。一方 `.env.example` はテンプレートのまま `postgres://` になっているため、参照する際は混同しないこと。
- セッション・キャッシュ・キューはいずれも `database` ドライバ（`.env`）なので、ローカル実行時もマイグレーション済みの DB が必要。
- 利用者の ID が UUID のため、`sessions` テーブルは `session.CreateTable` を使わず `database/migrations/0001_01_01_000000_create_users_table.go` で自前で作っている（`session.CreateTable` は `user_id` を整数で作る）。
  - `go.laravel.com` を更新するときは、同梱の `docs/upgrade.md` で sessions テーブルの列の変更がないかを確認し、あれば自前のマイグレーションにも反映する。
  - テーブル名は `sessions` に固定しているため、`SESSION_TABLE` は設定しない。
- ルートディレクトリの `app` はビルド済みバイナリ（`.gitignore` 対象）。編集・参照対象ではない。

### コメント時の注意点

- コードコメントは基本的には記載しないこと
- コメントするかどうかの判断はそのコードからは実装背景が分からない場合のみ記載する
  - コメントする場合にも冗長なものではなく、端的に実装背景を説明すること
  - 実装背景についてもコードを読めば判断できるような単純なものはコメント記載しないこと
