# AWS 構成案 A（CloudFront + ALB + ECS on Fargate + RDS）

- 作成日: 2026-12-22
- 状態: 暫定決定（2026-12-22）
- 構成図: [infrastructure-architecture.png](infrastructure-architecture.png)（編集用は [infrastructure-architecture.drawio](infrastructure-architecture.drawio)）

## 結論

入口は CloudFront だけにし、データを持つ RDS だけをプライベートサブネットに置く。月額を約 $60 に抑え、攻撃を受けても費用が増えない構造にする。

| 指標 | 値 |
|---|---|
| 月額（東京リージョン） | 約 $60 |
| NAT Gateway | 使わない |

## 構成図

```mermaid
flowchart TB
    user[利用者] -->|HTTPS| cf["CloudFront（定額 Free プラン）<br/>WAF・IP ごとのレート制限・DDoS 防御"]
    gha[GitHub Actions] -->|OIDC で認証して push| ecr

    subgraph region["AWS 東京リージョン（ap-northeast-1）"]
        subgraph vpc[VPC]
            igw[インターネットゲートウェイ]
            subgraph public["パブリックサブネット（AZ a / AZ c）"]
                alb["ALB（インターネット向け・2 AZ 必須）<br/>ACM の証明書で HTTPS を終端"]
                ecs["ECS on Fargate（タスク1つ）<br/>ARM・0.25 vCPU・0.5 GB"]
            end
            subgraph private["プライベートサブネット（AZ a / AZ c）"]
                rds["RDS for MySQL 9.7<br/>db.t4g.micro・Single-AZ"]
            end
        end
        ecr[ECR]
        logs[CloudWatch Logs]
        ssm[SSM Parameter Store]
    end

    cf -->|HTTPS ＋ 秘密ヘッダー| igw --> alb
    alb -->|HTTP :8000| ecs
    ecs -->|MySQL :3306| rds
    ecs -.->|インターネットゲートウェイ経由| ecr & logs & ssm
```

アカウント全体で AWS Budgets と Cost Anomaly Detection を設定し、費用の急増を通知する（無料）。

## リクエストの流れ

1. 利用者のリクエストは最寄りの CloudFront のエッジに届き、WAF とレート制限で判定される。`public/build` の JS と CSS はエッジのキャッシュから返す。
2. 通過したリクエストだけが、秘密ヘッダーを付けて ALB に送られる。
3. ALB はヘッダーを確かめてから、ECS のタスクの 8000 番ポートに転送する。
4. Go のアプリが RDS に問い合わせ、Inertia のレスポンスを返す。

## デプロイの流れ

1. GitHub Actions でテストを実行する。
2. OIDC で IAM ロールを引き受け、ARM のイメージをビルドして ECR に push する。
3. マイグレーションを単発の ECS タスクとして実行する（`./app migrate`）。
4. ECS サービスを新しいタスク定義で更新する。

## セキュリティグループ

| 対象 | 受信を許可するもの | ポート |
|---|---|---|
| ALB | CloudFront のプレフィックスリスト `com.amazonaws.global.cloudfront.origin-facing` | 443 |
| ECS のタスク | ALB のセキュリティグループ | 8000 |
| RDS | ECS のセキュリティグループ | 3306 |

ALB のリスナールールでは、秘密ヘッダーが一致したリクエストだけをターゲットに転送し、既定のルールは 403 の固定レスポンスを返す。

### 層ごとに保証できること

ALB はパブリックサブネットにあるため、誰でも ALB にパケットを送れる。「ALB に CloudFront 以外から届かない」はネットワークだけでは保証できず、保証できるのは「ALB がアプリに転送するのは自分の CloudFront を通ったリクエストだけ」になる。

| 送信元 | セキュリティグループ（L3/L4） | 秘密ヘッダーのリスナールール（L7） | アプリに届くか |
|---|---|---|---|
| 攻撃者の PC やサーバーから ALB へ直接 | 遮断（プレフィックスリストにない） | - | 届かない |
| 攻撃者が作った CloudFront を経由 | 通過（送信元は CloudFront の IP） | 403 を返す | 届かない |
| 自分の CloudFront を経由 | 通過 | 転送する | 届く |

Free プランでは秘密ヘッダーが最後の防衛線になる。ネットワークの層で自分の CloudFront だけに絞る VPC origins とオリジンとの mTLS は、定額プランでは Business 以上の機能。

### 秘密ヘッダーの扱い

| リスク | 対策 |
|---|---|
| 値が漏れると、攻撃者が自分の CloudFront にそのヘッダーを設定して通過できる | 値を Git に置かず、Terraform には変数で渡す。state に平文で残るため、state の保存先を暗号化してアクセスを絞る |
| 一度漏れると気づくまで通され続ける | 定期的に入れ替える（新しいヘッダーを追加 → ALB で新旧両方を許可 → 古いヘッダーを外す） |
| CloudFront → ALB の通信が盗聴されると漏れる | CloudFront → ALB も HTTPS にする |

## WAF の構成（CloudFront）

CloudFront の定額 Free プランには WAF の Web ACL、ルール、AWS Managed Rules、リクエストの料金が含まれるため、WAF の追加費用は $0 になる。WAF のログの CloudWatch Logs への取り込みもプランに含まれる。

| 優先度 | ルール | 目的 | 補足 |
|---|---|---|---|
| 1 | IP ごとのレート制限（例: 5分あたり 500 件） | HTTP flood を止める | WAF はキャッシュより前に判定するため JS や CSS へのリクエストも数に入る。1ページの表示で数件になることを見込んでしきい値に余裕を持たせる |
| 2 | Amazon IP reputation list | 悪性として知られている IP を止める | |
| 3 | Core rule set（CRS） | XSS やパストラバーサルなど一般的な攻撃を止める | ボディが 8KB を超えると拒否するルールがある。メモの上限は 2000 文字で日本語でも約 6KB なので収まる |
| 4 | Known bad inputs | Log4j のような既知の悪性の入力を止める | |
| 5 | 予備 | 運用しながら決める | |

- Free プランのルールは自作と AWS Managed Rules の合計で5個まで。リクエストボディは 16KB まで検査する。
- 最初は Count モードで始め、WAF のログで誤検知がないことを確かめてから Block に切り替える。
- 国や地域でのブロックは使わない。採用担当者が海外や VPN から見る可能性があり、見られないリスクの方が大きい。
- PHP や SQL データベース向けの保護ルール、ヘッダーでの絞り込み、CAPTCHA は Pro プラン以上の機能。必要になったら Pro プランへの変更を検討する。
- ALB には WAF を付けない。従量課金の WAF は平常時でも約 $10 / 月かかり、1,000 リクエスト/秒の攻撃が1か月続くとリクエストの料金だけで約 $1,500 以上になる。

## CloudFront の利用枠（Free プラン）

| 項目 | 月の利用枠 |
|---|---|
| リクエスト | 100万件 |
| データ転送 | 100GB |

- 利用枠は上限ではなく（not hard limits）、50%、80%、100% に達するとメールで通知が来る。
- WAF でブロックしたリクエストと、遮断した DDoS 攻撃は利用枠に数えない。
- 1日あたり約 3 万リクエストまで収まるため、個人で使う規模なら十分。

## 月額の内訳（東京リージョンの概算）

| リソース | 内容 | 月額 |
|---|---|---|
| RDS | db.t4g.micro + gp3 20GB | 約 $21 |
| ALB | 時間料金 + LCU（ごく少量） | 約 $19 |
| Fargate | ARM・0.25 vCPU / 0.5 GB × 1タスク | 約 $9 |
| ALB のパブリック IPv4 | 2 AZ 分（ALB は 2 AZ が必須） | 約 $7.3 |
| タスクのパブリック IPv4 | NAT Gateway を使わずに ECR から取得するため | 約 $3.6 |
| ECR・CloudWatch Logs | 保存期間とライフサイクルを短く設定 | 約 $1 |
| CloudFront（定額 Free プラン）・ACM・SSM Parameter Store（標準） | | $0 |
| **合計** | | **約 $60** |

Route 53 の DNS は CloudFront の定額プランに含まれる。単価は検討時点の概算のため、構築前に [AWS Pricing Calculator](https://calculator.aws/) で確認する。

## 設計の判断

| 判断 | 理由 |
|---|---|
| ECS はパブリックサブネットに置く | プライベートに置くと NAT Gateway（約 $45）か VPC エンドポイント（約 $40〜80）が要る。受信はセキュリティグループで ALB からだけに絞る |
| ALB はインターネット向けのまま | 内部向けにする VPC origins は、定額プランでは Business 以上の機能。Free プランのまま、経路はセキュリティグループと秘密ヘッダーで制限する |
| RDS は Single-AZ | Multi-AZ にすると費用がほぼ倍になる。個人で使う間は自動バックアップで復旧できれば十分 |
| RDS は MySQL 9.7 | 開発環境（9.7.4）と一致し、標準サポートが 2031年7月まである。8.0 以前は Extended Support の料金がかかる |
| Fargate のタスク数は固定 | 攻撃を受けても費用が増えないよう、自動スケーリングは使わない |
| CloudFront の定額 Free プランを前段に置く | 超過料金がなく、WAF でブロックしたリクエストは利用枠に数えない。ALB から CloudFront への転送も無料なので、データ転送の費用が増えない |

## 防御の考え方

エッジ（CloudFront + WAF）で大量のリクエストを分散して吸収・遮断し、オリジンは CloudFront からの経路以外を塞ぐ。エッジで防げないアプリ層の攻撃（しきい値以下のログイン試行など）はアプリ側のレート制限で防ぐ。そのため `bootstrap/app.go` で信頼するプロキシを設定し、`r.IP()` が利用者の IP アドレスを返すようにする。

### 利用者の IP アドレスの取り方

ALB の初期設定（`append`）では、アプリに届く `X-Forwarded-For` は次のようになる。

```
X-Forwarded-For: <利用者が付けた値（偽装できる）>, <利用者の本当の IP>, <CloudFront のエッジサーバーの IP>
                                                     ↑ CloudFront が追加      ↑ ALB が追加
```

Laravel for Go は信頼するプロキシを除いた一番右の IP を利用者の IP とみなす（同梱の `docs/middleware.md` の「Trusting proxies」）。ALB だけを信頼すると CloudFront のエッジサーバーの IP が利用者の IP になり、同じエッジを通る利用者がまとめてログイン制限を受ける。

| 方法 | 評価 |
|---|---|
| **ALB を `preserve` にし、信頼するプロキシは ALB（VPC の CIDR）だけにする** | 採用。一番右が CloudFront の追加した利用者の IP になる。Terraform では ALB の属性 `routing.http.xff_header_processing.mode` を変えるだけ |
| ALB と CloudFront の IP 範囲の両方を信頼する | CloudFront の IP 範囲は数が多く変わることもあり、追従し続ける必要がある |
| `CloudFront-Viewer-Address` ヘッダーを使う | Laravel for Go は `X-Forwarded-*` しか読まないため、自作のミドルウェアが必要 |

この方法は、ALB がアプリに転送するのは自分の CloudFront を通ったリクエストだけ、という前提で成り立つ（「層ごとに保証できること」を参照）。

### 攻撃者の CloudFront を経由した攻撃の費用

秘密ヘッダーのないリクエストに 403 を返す処理も ALB の LCU に数えられる。増えるのは LCU だけで、データ転送（ALB → CloudFront は無料）、ECS、RDS、WAF の費用は増えない。

LCU の指標のうち一番効くのは処理したバイト数（1 LCU = 1GB / 時間）。CloudFront はオリジンとの接続を使い回すため新しい接続は少なく、ルールの評価は2つで無料枠（10 ルール）に収まる。リクエストを約 1.5KB、1 LCU 時間を約 $0.008 として試算すると次のとおり。

| 攻撃の規模 | 処理したバイト数 | LCU | 1日 | 30日続いた場合 |
|---|---|---|---|---|
| 100 リクエスト/秒 | 約 0.5 GB/時間 | 約 1 | 約 $0.2 | 約 $6 |
| 1,000 リクエスト/秒 | 約 5.4 GB/時間 | 約 5.4 | 約 $1 | 約 $30 |
| 10,000 リクエスト/秒 | 約 54 GB/時間 | 約 54 | 約 $10 | 約 $310 |

攻撃者は自分の CloudFront のリクエスト料金を払うため、1,000 リクエスト/秒なら 1日あたり約 $100 前後かかり、こちらの増加のおよそ 100 倍になる。経済的に割に合わない攻撃なので、AWS Budgets と Cost Anomaly Detection で長く続く攻撃に気づける状態にしておけば十分と判断した。

| 対策 | 判断 |
|---|---|
| AWS Budgets と Cost Anomaly Detection | 入れる |
| ALB に AWS WAF を付ける | 入れない。WAF のリクエスト料金（100万件あたり約 $0.6）が LCU より高く、かえって費用が増える |
| 403 のレスポンスを小さくする | 固定の短いレスポンスにする |
| 攻撃が続いたら秘密ヘッダーを入れ替える | 効果がない。攻撃者は値を知らないので 403 の数は変わらない |

CloudFront を前段に置く前は、ALB を直接攻撃されるとデータ転送だけで 1日 約 $100（1,000 リクエスト/秒、レスポンス 10KB）かかる試算だった。

## 検討して採用しなかった構成

| 構成 | 月額の目安 | 採用しない理由 |
|---|---|---|
| Lightsail 1台に同居 | 約 $7 | 実務で使われることが少ない |
| EC2 + Caddy + RDS | 約 $34 | AWS のマネージドサービスをあまり使わず、アピールできる点が限られる |
| EC2 + ALB + RDS | 約 $60 | 案 A と費用がほぼ同じで、サーバーの手作業での管理が残る |
| Cloudflare Containers + 外部の MySQL | 約 $5〜30 | RDS を使うと安くならず、無料枠の外部 DB は条件の確認が要る |
| Cloudflare Containers + D1 | 約 $5〜6 | D1 用の DB ドライバと中継用の Worker を自作する必要があり、トランザクション文も使えない |
| 全部をプライベートに置く（VPC origins + 定額 Business プラン） | 約 $250 以上 | 教科書的な理想だが、案 A との差額が大きい |

## 構築の前に確認すること

- CloudFront の Free プランの利用枠を超え続けたときの扱い（アップグレードを求められるのか、性能に影響があるのか）
- Free プランの WAF で選べる AWS Managed Rules のルールグループ
- 東京リージョンで MySQL 9.7.4 の db.t4g.micro を作れるか（`aws rds describe-orderable-db-instance-options`）
- 未ログインの訪問者ごとに `sessions` テーブルへ行が作られるか
- 各料金の現在の単価

## 参考資料

- [Supported MySQL major versions on Amazon RDS](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/MySQL.Concepts.VersionMgmt.html)
- [CreateLoadBalancer API（ALB のサブネットの要件）](https://docs.aws.amazon.com/elasticloadbalancing/latest/APIReference/API_CreateLoadBalancer.html)
- [CloudFront flat-rate pricing plans](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/flat-rate-pricing-plan.html)
- [Restrict access with VPC origins](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/private-content-vpc-origins.html)
- [Restrict access to Application Load Balancers](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/restrict-access-to-load-balancer.html)
- [HTTP headers and Application Load Balancers（X-Forwarded-For の処理モード）](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/x-forwarded-headers.html)
- [CloudFront のオリジンへのリクエストと X-Forwarded-For](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/RequestAndResponseBehaviorCustomOrigin.html)
