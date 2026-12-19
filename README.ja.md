<p align="center">
  <img src="./assets/logo.png" alt="清羽评论 ロゴ" width="128" height="128">
</p>

<h1 align="center">清羽评论</h1>

<p align="center">
  ブログ・ウェブサイト・ウェブアプリケーションのための、セルフホスト型コメントシステム——<br>
  <a href="https://github.com/ArtalkJS/Artalk">Artalk</a> をベースに継続メンテナンスしている Fork です。
</p>

<p align="center">
  <a href="https://github.com/qingyu-org/Comments/releases"><img src="https://img.shields.io/github/v/release/qingyu-org/Comments?style=flat-square&label=latest%20release" alt="Latest release"></a>
  <a href="https://github.com/qingyu-org/Comments/pkgs/container/comments"><img src="https://img.shields.io/badge/GHCR-qingyu--org%2Fcomments-blue?style=flat-square" alt="GHCR image"></a>
  <a href="https://github.com/qingyu-org/Comments/blob/master/LICENSE"><img src="https://img.shields.io/github/license/qingyu-org/Comments?style=flat-square&label=license" alt="License"></a>
</p>

<p align="center">
  <a href="https://artalk.js.org">ドキュメント</a> ·
  <a href="https://github.com/qingyu-org/Comments/releases">リリース</a> ·
  <a href="https://github.com/qingyu-org/Comments/pkgs/container/comments">コンテナイメージ</a> ·
  <a href="./README.md">English</a> ·
  <a href="./README.zh.md">简体中文</a>
</p>

---

## ハイライト

- **軽量クライアント** — 約 40 KB のフレームワーク非依存の Vanilla JS。
- **高速サーバー** — Go で書かれた単一バイナリで、Docker によるデプロイにも対応。
- **セルフホストとプライバシー** — コメントデータは自分のデータベースに保存されます。
- **組み込みモデレーション** — キーワード遮断、CAPTCHA、Akismet、クラウドモデレーション、オプションの AI モデレーション。
- **マルチエージェント AI アシスタント** — サイトとパスで範囲を分けた独立したコメント用アイデンティティ。エージェントごとにプロンプト、セレクター、コンテキスト、上限を設定できます。
- **モダンな管理コンソール** — セキュリティセンター、監査ログ、移行ツール、セルフサービスアカウントを備えた React コンソール。
- **使い慣れたクライアント API** — ウィジェット API とコアのコメント動作は上流 Artalk と互換です。

## クイックスタート

Docker でサーバーを起動します：

```bash
docker run -d \
  --name artalk \
  -p 8080:23366 \
  -v "$(pwd)/data:/data" \
  -e "TZ=Asia/Shanghai" \
  -e "ATK_SERVER_LOCALE=en" \
  -e "ATK_SITE_NAME=Qingyu Comments" \
  -e "ATK_SITE_URL=https://example.com" \
  ghcr.io/qingyu-org/comments:latest
```

コンテナイメージは GitHub Container Registry で公開しています：

- `ghcr.io/qingyu-org/comments:latest`
- `ghcr.io/qingyu-org/comments:<version>`（例：`v2.12.3`）

中国本土で `ghcr.io` が遅い、または利用できない場合はミラーを試してください：

```bash
docker pull ghcr.jnu.edu.cn/qingyu-org/comments:latest
```

次に、ページにクライアントを組み込みます：

```ts
Artalk.init({
  el: '#Comments',
  site: 'Qingyu Comments',
  server: 'https://artalk.example.com',
  pageKey: '/2018/10/02/hello-world.html',
})
```

バイナリファイル、ソースからのビルド、その他のデプロイ方法については [ドキュメント](https://artalk.js.org/en/guide/deploy.html) を参照してください。

## Fork と上流リポジトリ

清羽评论（`qingyu-comments`）は [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk) のセルフメンテナンス Fork です。

- 上流リポジトリ: [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk)
- 現在のリポジトリ: [qingyu-org/Comments](https://github.com/qingyu-org/Comments)
- 上流ドキュメント: [artalk.js.org](https://artalk.js.org)
- `master` は `upstream/master` をベースとしており、Fork 固有のコミットはこのリポジトリに保持して手動で同期しています。上流への自動的な追随は保証しません。アップグレードやダウングレードの前に互換性の注意事項を確認してください。
- 独自の npm クライアントパッケージは公開していません。ウィジェットクライアントは上流パッケージをベースとし、サーバーと管理コンソールをこのリポジトリで保守しています。

### このリポジトリの現在の状態

- ベース: `upstream/master`（2026-11-22、`d284efa6`）。
- 履歴: Fork 独自の変更は、上流の上に積んだ複数のコミット（サーバー機能、管理画面フロントエンド、ドキュメントと CI）に機能単位で分けています。次回の rebase では少数のファイルだけを一度に解決すれば済みます。
- 管理コンソール: `ui/artalk-sidebar` は React 19 + HeroUI v3 + Tailwind CSS v4 + TanStack Router / Query で構築したコンソールです。API は同じ `/api/v2` を使い、ウィジェットの iframe 内で動作し、9 言語すべてを備え、デプロイ固有の値は含みません。
- 互換性: 公開 API とウィジェットのイベント・フロントエンド設定項目は上流と一致し、バックエンドの `artalk.yml` は本 Fork のグループ構成を使用します。旧来のフラット設定はバックアップ付きで自動移行され、追加機能はすべて任意設定で既定では無効です。

### アップグレード・ダウングレードとデータ互換性

- **上流の Artalk から本 Fork へのアップグレードは可能です。** 本リポジトリでビルドしたバイナリに置き換え、既存の `artalk.yml` のまま起動するだけで済みます。起動時に旧来のフラットな設定を `server` / `storage` / `site` / `content` / `security` / `notify` / `auth` のグループ構成へ移行し、元ファイルを `artalk.yml.bak-<タイムスタンプ>` としてバックアップします。旧環境変数名も引き続き使用できます。あわせて本 Fork が追加したテーブルとカラム（`moderation_logs`、`security_events`、`ip_bans`、`users.is_ai_assistant`）を作成し、アカウント連携テーブルは重複行を整理してから一意インデックスを付けます。データベースはテーブルとカラムを追加するだけで、既存データは削除しません。設定は構造とキー名を整理するだけで値は変更しませんが、一部の非推奨キーは新しい位置に折りたたまれます（例: `allow_origins` → `server.trusted_domains`）。元ファイルは事前にバックアップされます。新しい設定セクション（`security`、`site.console`、`server.http.trusted_proxies` など）は任意で、空のままなら従来の挙動を保ちます（`security.enabled: false` では上流のレート制限がそのまま動きます）。管理コンソールは丸ごと差し替わるだけで、データには触れません。
- **上流への追随は保証しません。** 上流の変更は必要に応じて手動でマージしますが、本 Fork のスキーマ・設定項目・管理コンソールは上流より先行し続けます。上流の新しい挙動が自動的にここへ現れるとは限りません。
- **上流へのダウングレードはできない可能性があります。** 本 Fork で書き込んだデータベースには、上流リリースが知らないテーブルやカラムが含まれることがあります。逆方向の互換性は、両者が共有する Artalk のテーブルに限られます。ダウングレードの前に「移行」ページからエクスポートし、データベースファイルと `artalk.yml` を別途バックアップしてください。
- **エクスポート形式が上流と同一であることは保証します。** 管理コンソールの「移行」ページが生成する `.artrans` は、改変していない上流のエクスポート処理によるもので、上流 Artalk の形式と完全に一致します。インポートは上流と本 Fork のバックアップの両方を受け付けるため、コメントデータはどちらの方向にも移せます。
- **コメントデータは問題ありませんが、サイトのアクセスデータは失われる可能性があります。** `.artrans` はコメントテーブルを走査し、各コメントに対応するユーザー・ページ・サイトの情報を付けます。ページの PV、デプロイ側で別途収集している UV・アクセスログ、本 Fork が追加したモデレーション記録・セキュリティイベント・BAN リストは含みません。移行やダウングレード後にエクスポートから復元されることはないため、必要ならデータベースファイル（SQLite なら `data/artalk.db`）を直接バックアップしてください。

## 上流との差分

### AI コメントモデレーション

オプションの非同期 AI モデレーションをモデレーション処理に統合しています。OpenAI Responses、OpenAI Chat Completions、DeepSeek JSON Output、Claude Messages に対応し、組み込みの JSON Schema 出力、編集可能なプロンプト、設定可能な思考モード、プロバイダーのリクエスト失敗時の挙動を設定できます。

### AI コメントアシスタント

管理コンソールの「エージェント」ページでは、任意の数のコメントアシスタントを作成できます。各アシスタントは独立したコメント用アイデンティティを持ち、サイトとパス（`/post/*`、`/docs/*` など。空欄はすべて）で範囲を分けられます。1 つのコメントに返信できるのは最大 1 つのアシスタントです。特定のアシスタントへの直接返信はそのアシスタントが担当し、そうでなければメンションされたアシスタントのうち現在のトリガーを許可したものが処理します。それもなければ、範囲内で自動返信を許可したアシスタントが優先度順に選ばれます。アシスタントは初期状態ではメンションまたは直接返信のみに反応し、自動返信は明示的に有効化する必要があります。範囲が空欄のまま自動返信を有効にすると、編集画面に警告が表示されます。

- アシスタントごとにプロンプト、本文セレクターと除外セレクター、コンテキストの種類（返信スレッド / ページ / 両方 / なし）と件数・ラウンド上限を設定でき、グローバルのモデル設定を上書きできます。空欄はグローバル既定値を使用します。
- 範囲外でのメンションや直接返信には、モデルを呼ばずに固定の説明を返せます。通常の範囲外コメントには返信しません。
- ページ本文の取得失敗やプロバイダーのリクエスト失敗時は固定メッセージを返し、詳細をエージェントのアクティビティログに記録します。管理画面の「テスト」はモデルを呼ばずに範囲判定と本文抽出を確認できます。
- 対応する API タイプは `responses`、`chat_completions`、`anthropic_messages`、`deepseek_json_output` です。
- `daily_limit`（既定 40）と `user_hourly_limit`（既定 5）でアシスタントごとの利用を制限し、上限超過時はモデルを呼ばず固定の返信を保存します。
- 旧 `content.assistant` 設定はアップグレード時に最初のアシスタントとして取り込まれます。その後はデータベースの設定が優先され、YAML の旧フィールドは移行とグローバル既定値にのみ使われます。

### コメント遮断

`content.moderation.intercept` で同期的なローカルキーワード遮断を利用できます。カンマ区切りのキーワードをニックネームとコメント本文の両方に対して照合します。一致した場合は HTTP `400` を返し、保存と通知を防ぎ、拒否された内容をモデレーションログに記録します。

### セキュリティ強化

既存の CAPTCHA 操作カウンターに加えて、任意設定の `security` ブロック（既定では無効）でレート制限・BAN・攻撃記録を提供します：

- リクエストは IP 単位と全体で、1 分・1 時間・1 日の窓でカウントします（`0` は無制限）。
- 超過時の動作は、CAPTCHA 要求（既存の `need_captcha` 応答を再利用）、`429` での拒否、`403` での IP BAN から選べます。
- 設定した窓の中で繰り返し超過した IP は自動で BAN され、手動・CIDR の BAN は `ip_bans` に保存されます（設定ファイル由来のエントリはコンソールでは読み取り専用）。
- 拒否されたリクエストは `security_events` に保存され（IP 地域、パス、UA、サイト、アカウント、回数）、保持期間後に削除され、種類・日付・上位 IP・上位パスで集計したレポートになります。
- 管理者とホワイトリストの IP はカウントされず、書き込みメソッドのみが対象です。有効化すると従来の `LimiterGuard` は動作を譲り、二重のカウントやチャレンジは発生しません。
- 管理コンソールの「セキュリティ保護」ページが `security` ブロック（レート制限と除外パス、ホワイトリスト・ブラックリスト、BAN 一覧、レポート、個別記録）を引き受け、その場で編集します（YAML パッチでコメントを保持し、再起動なしで反映）。CAPTCHA の有効化・種類・各プロバイダのキーはサイト設定として「サイト設定 → キャプチャ」で管理します。「システム設定」ではどちらのブロックも表示しません。

### 管理コンソール

`ui/artalk-sidebar` はウィジェットが iframe で開くページで、現在の技術スタックでゼロから作り直しました：

- React 19、HeroUI v3（`@heroui/react` + `@heroui/styles`）、Tailwind CSS v4（oklch のデザイントークン）、ルーティングは TanStack Router（hash 履歴なので iframe 内でもそのまま動作）、サーバー状態は TanStack Query。
- ページの動作は従来どおり（ダッシュボード、コメント、モデレーション、ページ、ユーザー、サイト、移行、設定、セキュリティ、エージェント、アカウント）で、共通のシェルを使います。デスクトップでは左サイドバー、中間の幅ではアイコンレール、スマートフォンでは下部タブバーになります。
- コンソールには「管理」と「ユーザー」の 2 つの視点があります。管理者はサイドバー上部で切り替えられ、それ以外のユーザーは自分のページ（自分のコメント、アカウント）だけを目にします。
- ログイン画面もコンソールに含まれます。パスワードログイン、メール認証コードでの登録、パスワード再設定、そしてバックエンドで有効になっていれば外部プロバイダログイン。
- コメント一覧は再実装していません。ウィジェット自身のリスト要素をそのままマウントするため、描画・返信・モデレーション・AI アシスタントの挙動は公開クライアントと同一です。
- コンソールは「コンソール」ページからブランドを変更できます（名前、アイコン、説明、カスタム CSS / JS）。設定は `site.console` に保存され、`GET/PUT /api/v2/sidebar/console` で読み書きします。
- コンソールの 9 言語は同期が必須で、デプロイ固有の内容は含みません。

### その他の Fork 固有の変更

- モデレーションと AI アシスタントのログ、レビュー操作、ダッシュボード、中国語を既定とし 9 言語を備えた管理コンソール。
- 汎用 OAuth 2.0 ログインと OIDC SSO トークン交換。
- セルフサービスアカウントページ：パスワード変更、外部アカウント連携、セキュリティ設定。
- Upgit を残したまま、Lsky Pro への直接画像アップロードに対応。
- IPv6 用 ip2region データベースを個別に設定可能。
- Fork 向けの CI/CD と Docker 公開ワークフロー。リリースは手動で実行し、コンテナイメージは GitHub Container Registry に公開します。

上流のコメント API と基本機能（Markdown、ネストされたコメント、マルチサイト管理、通知、CAPTCHA、キーワードモデレーション、各種データベース、Docker デプロイ、多言語、ダークモード、遅延読み込み、ライトボックス、IP 地域表示など）は引き続き利用できます。

## ローカル開発

必要な環境：

- [go.mod](./go.mod) に記載された Go のバージョン。
- ルートの [package.json](./package.json) に記載された Node.js と pnpm のバージョン。

バックエンドを起動します：

```powershell
go run . -c .\artalk.yml server --host 127.0.0.1 --port 23366
```

管理コンソールの開発サーバーを起動します：

```powershell
pnpm dev:sidebar
```

開発サーバーはホットリロードを提供します。フルビルドはリリースや成果物の検証時のみ必要です。

初回起動の前に管理者を作成します：

```powershell
go run . -c .\artalk.yml admin --name admin --email admin@example.com --password "a-strong-password"
```

ローカルデータは `data/`（`artalk.db`、`artalk.log`）に保存され、`artalk.yml` とともに Git の対象外です。

## 上流の同期

```bash
git remote add upstream https://github.com/ArtalkJS/Artalk.git
git fetch upstream
git rebase upstream/master
```

rebase 後は、モデレーション処理、設定メタデータ、管理コンソール、リリースワークフローの競合を確認してください。バックエンドのテストと管理コンソールのビルドを実行してから公開します。

## 謝辞

清羽评论は [ArtalkJS/Artalk](https://github.com/ArtalkJS/Artalk) の作者とコントリビューターの成果なしには成り立ちません。コメントウィジェット、コアのコメント機能、設定モデル、ドキュメントの基盤は上流の Artalk に由来しており、この Fork はその上に感謝をもって成り立っています。本リポジトリや依存するオープンソースプロジェクトに貢献してくださるすべての方々にも感謝します。

[![コントリビューター](https://contrib.rocks/image?repo=qingyu-org/Comments)](https://github.com/qingyu-org/Comments/graphs/contributors)

## ライセンス

[MIT](./LICENSE)
