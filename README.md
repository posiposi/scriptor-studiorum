# scriptor-studiorum

自身の学習を記録して振り返るための Web アプリケーションです。

[Laravel for Go](https://laravel.com/go) のキャッチアップを兼ねた個人開発のプロジェクトです。

## アプリの内容

初期リリースでは次の機能を予定しています。

- 学習記録（学習名、学習日、学習時間、分野、メモ）の登録、一覧表示、編集、削除
- 分野を分類するカテゴリの作成と管理
- 週単位、月単位の学習時間の集計
- ログイン

現在はログインまで実装しています。詳しくは[要件定義](docs/requirements.md)を参照してください。

## 使用技術

- バックエンド: Go、Laravel for Go
- フロントエンド: Inertia、React、TypeScript、Tailwind CSS
- データベース: MySQL
- 開発環境: Docker
