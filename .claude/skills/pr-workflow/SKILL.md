---
name: pr-workflow
description: 実装内容をこまめに commit し、ユーザーの push 後に GitHub MCP サーバーで PR を作成し、/code-review（medium）の指摘を指摘ごとの commit で修正して再レビューを繰り返す。実装から PR のレビュー対応までを一続きで進めるときに使う。
argument-hint: "[実装内容や Issue 番号]"
disable-model-invocation: true
---

# commit から PR 作成、レビュー修正までの手順

対象の作業: $ARGUMENTS

push はユーザーが行う。Claude は `git push` を実行せず、push が必要な場面では依頼して報告を待つ。PR の作成や参照は GitHub MCP サーバー（`mcp__github__*`）で行い、Claude が自分で `gh` コマンドを実行しない。ただし `/code-review` が PR の差分の取得などで内部的に `gh` を使うのは妨げない。

## 1. 実装と commit

1. `git branch --show-current` で現在のブランチを確認する。`main` なら CLAUDE.md の命名規則（`issue-{番号}-{簡潔な名称}`）でブランチを作ってから作業する。Issue 番号が分からなければユーザーに確認する。
2. CLAUDE.md の規約（TDD、テーブル駆動テスト、コメント規約など）に従って実装する。
3. 意味のあるまとまりが動く状態になるたびに commit する。
   - 粒度は「commit の一覧を読めばユーザーが実装の流れを追える単位」にする。例: ドメインの値オブジェクトとそのテスト、ユースケース、ハンドラとルート、画面。
   - 機能全体を 1 つの commit にまとめない。レビューと差し戻しがしにくくなるため。
   - 逆に、テストだけ・失敗したままのコードだけの commit は作らない。各 commit の時点でテストが通る状態にする。
   - commit 前にテスト（`gotestsum`）と、変更した範囲に応じて `go vet ./...`・`npm run types:check`・`npm run check` を実行する。いずれも `docker compose exec app` を付けてコンテナ内で実行する。
   - `git add` はファイルを指定して行い、無関係な変更を混ぜない。
4. commit メッセージは既存の履歴に合わせる。
   - 1 行目: 何ができるようになったかを日本語で簡潔に書く（例: 「学習記録を登録する」）。
   - 本文: 理由や仕様の要点を 1〜2 文で書く。句読点は CLAUDE.md の規則に従う。
   - 末尾にシステムが指示する `Co-Authored-By` 行を付ける。

## 2. push の依頼

実装が完了したら `git fetch origin main` の後に作成した commit の一覧（`git log --oneline origin/main..HEAD`）を示し、push を依頼する。

> 実装が完了しました。`git push -u origin <ブランチ名>` で push してください。完了したら教えてください。

ユーザーから完了の報告があるまで次へ進まない。

## 3. PR の作成

1. `git fetch origin <ブランチ名>` の後に `git rev-parse HEAD origin/<ブランチ名>` で両者が一致することを確認する。一致しなければ push が済んでいない旨を伝えて再度依頼する。
2. owner と repo は `git remote get-url origin` から取得する。
3. `mcp__github__list_pull_requests`（`head: <owner>:<ブランチ名>`）で同じブランチの PR が既にないか確認する。あればそれを使う。
4. `.github/pull_request_template.md` や `.github/PULL_REQUEST_TEMPLATE/` があればその構成に従う。
5. `mcp__github__create_pull_request` で作成する（base は `main`）。
   - タイトル: Issue の名称に沿った日本語。
   - 本文: 概要、主な変更点、確認方法（実行したテスト）を書き、ブランチ名から分かる Issue を `Closes #番号` で紐付ける。末尾にシステムが指示する PR 用の署名行を付ける。
6. 作成した PR の番号と URL をユーザーに伝える。

## 4. レビューと修正のループ

1. `mcp__github__pull_request_read` で PR 本文を読み、「修正しない指摘」節があれば把握する。その後に Skill ツールで `code-review` を引数 `medium <PR番号>` で実行する。effort は `medium` に固定する。
2. 指摘がなければ「指摘なし」と PR の URL を報告して終了する。以前のレビューでユーザーが修正しないと判断した指摘と同じものしか出なかった場合も、その旨を添えて終了する。
3. 指摘があれば一覧にしてユーザーに示し、すべて修正する。
   - 1 つの指摘につき 1 つの commit にする。どの commit がどの指摘への対応かを追えるようにするため。
   - commit メッセージの 1 行目には何を直したか（例: 「範囲外のページで学習記録がないと誤って表示しない」）を書き、本文に指摘の内容と直した理由を書く。
   - 修正にも TDD を適用し、可能なら指摘の不具合を再現するテストを先に書く。
   - 指摘が誤りだと判断した場合も黙って飛ばさない。修正せずに根拠を添えてユーザーに伝え、判断を仰ぐ。回答を受けるまで手順 4-4 以降に進まず、修正するよう指示されたら他の指摘と同じく commit する。ユーザーが修正しないと判断した指摘は `mcp__github__update_pull_request` で PR 本文の「修正しない指摘」節に理由とともに追記し、以降のレビューで再び出ても修正対象にしない。記録を PR 本文に置くのは、会話の圧縮やセッションの再開で記憶が失われても参照できるようにするため。レビューは同じ誤検知を繰り返し出しうるため、これがないとループが終わらない。
4. 全指摘の修正が終わったら、指摘と対応する commit の対応表を示して push を依頼する（手順 2 と同じ形）。
5. push 完了の報告を受けたら手順 3-1 と同じ方法で push を確認し、手順 4-1 に戻って再度レビューする。修正対象の指摘が出なくなるまで繰り返す。すべての指摘についてユーザーの判断を得たうえで修正した commit がない場合は push するものがないので、push を依頼せず手順 4-2 に従って終了する。
