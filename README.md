# scriptor-studiorum

自身の学習を記録して振り返るための Web アプリケーションです。

[Laravel for Go](https://laravel.com/go) のキャッチアップを兼ねた個人開発のプロジェクトです。

## アプリの内容

初期リリースでは次の機能を予定しています。

- 学習記録（学習名、学習日、学習時間、分野、メモ）の登録、一覧表示、編集、削除
- 分野を分類するカテゴリの作成と管理
- 週単位、月単位の学習時間の集計
- ログイン

現在はログイン、カテゴリの管理、学習記録の登録・一覧表示・編集・削除まで実装しています。詳しくは[要件定義](docs/requirements.md)を参照してください。

## 使用技術

- バックエンド: Go、Laravel for Go
- フロントエンド: Inertia、React、TypeScript、Tailwind CSS
- データベース: MySQL
- 開発環境: Docker
- インフラ: AWS（CloudFront、ALB、ECS on Fargate、RDS for MySQL）、Terraform

## インフラ構成

AWS の東京リージョンで公開する想定の構成です（構築前）。

![インフラ構成図](docs/infrastructure/infrastructure-architecture.png)

- 入口は CloudFront だけにし、WAF でレート制限と一般的な攻撃の遮断を行います。
- データを持つ RDS はプライベートサブネットに置きます。
- コストを抑えるため NAT Gateway は使わず、月額は約 $60 を見込んでいます。

設計の判断、費用の内訳、検討した他の構成は[インフラ構成のドキュメント](docs/infrastructure/infrastructure-architecture.md)を参照してください。
