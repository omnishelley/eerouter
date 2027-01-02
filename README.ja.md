<h1 align="center">eeRouter</h1>

<p align="center">
  <strong>かんたんエンタープライズ AI ルーター</strong><br />
  OpenAI 互換 API と Anthropic API に対応した、セルフホスト型のオープンソース AI ゲートウェイ兼管理コンソールです。
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="MIT License" /></a>
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white" alt="Go 1.22+" />
  <img src="https://img.shields.io/badge/Vue-3-42b883?logo=vue.js&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/MySQL-8-4479A1?logo=mysql&logoColor=white" alt="MySQL 8" />
  <img src="https://img.shields.io/badge/Redis-4+-DC382D?logo=redis&logoColor=white" alt="Redis 4+" />
</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="README.zh-CN.md">简体中文</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.ru.md">Русский</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.ar.md">العربية</a> ·
  <strong>日本語</strong> ·
  <a href="README.ko.md">한국어</a>
</p>

<p align="center">
  <a href="#eerouter-とは">eeRouter とは</a> ·
  <a href="#主な機能">機能</a> ·
  <a href="#ユースケース">ユースケース</a> ·
  <a href="#クイックスタート">クイックスタート</a> ·
  <a href="#設定">設定</a> ·
  <a href="#api-リファレンス">API リファレンス</a> ·
  <a href="#コントリビュート">コントリビュート</a>
</p>

---

## eeRouter とは

**eeRouter** は、OpenRouter と LiteLLM に着想を得つつ、**Go 1.22 バックエンド**と **Vue 3（TypeScript）フロントエンド**でゼロから構築された、セルフホスト型の AI ルーティングゲートウェイ兼管理コンソールです。

「**仮想アカウント + 仮想モデル**」と「**実アカウント + 実モデル**」を分離します：

- クライアントが持つのは、eeRouter が発行する**仮想 API キー**（`ee-...`）、単一の **BaseURL**、および**仮想モデル ID** のみです。
- eeRouter は、ルーティング戦略またはカスタムルールに従って各リクエストを実モデルへルーティングし、アップストリームで障害が発生した場合は自動的にフェイルオーバーし、利用状況、リクエスト内容、レスポンスを記録します。
- 上流の実 API キーがサーバー外に出ることはなく、管理 API から返されることもありません。

```
Client  →  {BaseURL}/v1/chat/completions  |  {BaseURL}/v1/messages
              │
              ▼
        eeRouter Gateway
        ├── virtual account / virtual model lookup
        ├── rule engine + routing strategy (priority / weighted / round robin / least latency)
        ├── failover + cooldown
        ├── protocol translation headers, usage extraction, SSE passthrough
        └── usage records + request/response capture (standard: Redis → MySQL; lite: local SQLite, no cache records)
              │
              ▼
        Real accounts (OpenAI BaseURL / Anthropic BaseURL)
```

**技術スタック**

| レイヤー | 技術 |
| --- | --- |
| バックエンド | Go 1.22、標準ライブラリ `net/http`（Web フレームワーク不使用）。標準モード（MySQL + Redis）とライトモード（SQLite、Redis なし）をサポート |
| フロントエンド | Vue 3、TypeScript、Vite（カスタムデザインシステム、重量級 UI ライブラリ不使用） |
| ストレージ | 標準: ビジネスデータ、利用状況、永続化キャッシュに MySQL 8、セッション、ルーティング実行時状態、保留中のキャッシュキューに Redis 4+。ライト: ビジネスデータと利用状況にローカル SQLite ファイル（セッションとルーティング実行時状態はプロセスメモリ内）。キャッシュ記録なし |
| デプロイ | API と SPA を単一バイナリで提供、または Docker Compose |

---

## eeRouter を選ぶ理由

LLM 呼び出しを複数プロバイダーやチームにまたがって管理するのは、すぐに複雑になります。API 形式の違い、サービスごとに散らばるキー、フェイルオーバーの欠如、そして何が送られ何が消費されたのかが見えないこと、これらが問題です。

eeRouter はこれを軽量なセルフホスト型サービス 1 つで解決します：

- **1 つのゲートウェイで 2 つのプロトコル** — クライアントから OpenAI Chat Completions と Anthropic Messages の両方を受け付け、各リクエストを元の形式のまま適切なアップストリームへ転送します。
- **アクセスの仮想化** — 実アップストリームキーを共有することなく、チームやアプリケーションごとに独立した仮想アカウントとキーを発行できます。
- **スマートルーティング** — 優先度、重み、ラウンドロビン、レイテンシ、または安全なカスタムルール式でルーティングできます。
- **自動フェイルオーバー** — アップストリームがエラーを返したりレート制限されたりした場合、次の候補へ切り替え、失敗したマッピングをクールダウンします。
- **完全な観測性** — リクエストごとの利用記録、ダッシュボード、4 次元の利用統計。標準モードでは、監査とデバッグ用のリクエスト / レスポンスキャプチャもオプションで利用できます。
- **多言語のコンソールと API** — 英語（デフォルト）、中文、Français、Русский、Español、العربية、日本語、한국어。UI 言語はサインインページとコンソール内で切り替え可能で、バックエンド API のメッセージも同じ `Accept-Language` の設定に従い、デフォルトは英語で英語にフォールバックします。
- **軽量なフットプリント** — Go 標準ライブラリのバックエンド、単一の静的バイナリ、そしておそらく既に運用している MySQL + Redis。あるいはローカルの SQLite ファイル 1 つだけで外部サービス不要のライトモードを選べます。

---

## 主な機能

### エンティティ

| エンティティ | 説明 | 主なフィールド |
| --- | --- | --- |
| 仮想アカウント | チームまたはアプリケーションが所有する、クライアント向けのエントリーポイント | 名前、API キー（`ee-` + 32 文字の英数字）、説明、有効/無効 |
| 仮想モデル | 仮想アカウントに属し、クライアントが送信する `model` 値となるもの | モデル ID、コンテキストウィンドウ（デフォルト 1,000,000）、最大出力トークン（デフォルト 128,000）、ルーティングモード / 戦略 / ルール |
| 実アカウント | アップストリームプロバイダーの認証情報 | 名前、API キー、OpenAI BaseURL + 形式トグル、Anthropic BaseURL + 形式トグル |
| 実モデル | 実アカウント配下の呼び出し可能なアップストリームモデル | アップストリームモデル ID、コンテキストウィンドウ、最大出力トークン |
| マッピング | 仮想モデル ↔ 実モデル（多対多） | 優先度（小さいほど先に試行）、重み、有効/無効 |

**インターフェース形式と BaseURL**

| クライアントプロトコル | 仮想統合 BaseURL | 付加されるパス | アップストリームで使用される実アカウントのフィールド |
| --- | --- | --- | --- |
| OpenAI Chat Completions | `{public_base_url}/v1` | `/chat/completions` | `openai_base_url` + `/chat/completions` |
| Anthropic Messages | `{public_base_url}` | `/v1/messages` | `anthropic_base_url` + `/v1/messages`（BaseURL が既に `/v1` で終わる場合は `/messages`） |

### ゲートウェイとルーティング

- **プロトコル互換性**
  - `POST /v1/chat/completions` → 実アカウントの OpenAI BaseURL + `/chat/completions` へ転送
  - `POST /v1/messages` → 実アカウントの Anthropic BaseURL + `/v1/messages`（BaseURL が既に `/v1` で終わる場合は `/messages`）へ転送
  - `GET /v1/models` → 呼び出し元の仮想アカウントで有効な仮想モデルを一覧表示
  - ブラウザベースのクライアント向けに CORS を有効化
- **認証**: `Authorization: Bearer ee-xxx` または `x-api-key: ee-xxx`。仮想キーはアップストリームへ渡されません。
- **リクエスト書き換え**: `model` を実モデル ID に置き換え、認証ヘッダーを実アカウントのキーに差し替え、その他のヘッダー（例: `anthropic-beta`）とパラメーターを保持します。
- **ストリーミング**: SSE はチャンクごとにパススルーされ、即座にフラッシュされます。OpenAI のストリーミングでは、実際のトークン使用量を取得するために `stream_options.include_usage=true` が自動的に追加されます。

### ルーティング戦略とカスタムルール

各仮想モデルには `routing_mode` があります：

- `preset` — 要求されたプロトコルをサポートするすべての有効なマッピングに、1 つの戦略を適用します。
- `rules` — ルールを上から順に評価し、**最初に一致したルール**が採用されます。ルール内のターゲットは選択順に試行されます。`rule_fallback=true` の場合、残りの利用可能なマッピングがデフォルト戦略で追加されます。`false` の場合、ルールのターゲットのみが試行されます。どのルールにも一致しない場合は、すべての利用可能なマッピングがデフォルト戦略で使用されます。

組み込み戦略:

| 戦略 | 動作 |
| --- | --- |
| `priority` | 優先度の昇順でマッピングを試行（同値の場合はマッピング ID で決定）。予測可能で、最も一般的に使用されます。 |
| `weighted` | 重みに基づく非復元ランダム順序。重みが大きいほど、最初に試行される確率が高くなります。 |
| `round_robin` | Redis に保存されたカーソルを使用して、仮想モデルごとに最初の選択をローテーションします。 |
| `least_latency` | 直近の平均レイテンシが最も低いマッピングを優先し、未計測のマッピングは先にプローブされます。レイテンシは Redis の EWMA（`gateway.latency_ewma_alpha`）で追跡され、TTL は 1 時間です。 |

カスタムルール式（安全に解析され、`eval` は不使用）:

- 変数: `tokens`（推定入力トークン数）、`max_output_tokens`、`stream`、`has_tools`、`has_images`、`message_count`、`protocol`（`openai` / `anthropic`）、`user`、`model`
- 関数: `header("x-name")`、`contains(a, b)`、`startsWith(a, b)`、`lower(a)`、`len(a)`
- 演算子: `and` / `or` / `not`（`&&` / `||` / `!` も可）、`==` `!=` `>` `>=` `<` `<=`、中置の `contains` / `startsWith`
- 例: `tokens > 128000`、`tokens > 100000 and has_tools`、`protocol == "anthropic"`、`header("x-route") == "fast"`、`user contains "vip"`

ルールは保存時にバックエンドで検証されます（構文、変数 / 関数、ターゲットの所有権）。仮想モデルページには、実際の呼び出しを行わず、ラウンドロビンカーソルも進めずに、リクエストコンテキスト（プロトコル、トークン、ストリーム、ツール、画像、ヘッダーなど）をシミュレートし、一致したルールと候補順序を表示する**ルートプレビュー**があります。

### フェイルオーバーとクールダウン

- 候補は順に試行されます。ネットワーク / 接続エラー、レスポンス読み取りエラー、またはアップストリームの `401` `403` `404` `408` `409` `425` `429` および `5xx` の場合、eeRouter は次の候補を試行し、失敗したマッピングをクールダウンします（`gateway.cooldown_seconds`、デフォルト 30 秒、Redis にキープレフィックス付きで保存）。
- クールダウン中のマッピングは最初にスキップされます。すべての候補がクールダウン中の場合でも、すべてが順に試行されます。
- `400` `413` `415` `422` などのリクエストエラーは、アップストリームからそのまま返され、フェイルオーバーをトリガーしません。
- 非ストリーミングリクエストは、レスポンスが書き込まれる前に完全にフェイルオーバーできます。ストリーミングリクエストは、アップストリームが 2xx を返してレスポンスヘッダーが書き込まれた時点で切り替えを停止します。
- すべての候補が失敗した場合、最後のアップストリームのエラーレスポンスが返されます。すべてがネットワークエラーで失敗した場合は、プロトコルに適した 502 が返されます。

### リクエスト / レスポンスのキャプチャ（監査キャッシュ — 標準モードのみ）

この「キャッシュ」は、監査、リプレイ確認、トラブルシューティングのための**リクエストボディとレスポンスボディのアーカイブ**であり、モデルの呼び出しに応答するためには使用されません。

> ライトモードではキャッシュ記録は提供されません。コンソールはキャッシュ記録の項目を非表示にし、`/api/cache/*` は 404 を返します。

```
match filters → write to Redis queue (SET EX + ZSET index) → periodic/manual batch flush to MySQL → auto-clean past retention
```

- Redis キー（`redis.key_prefix` が接頭辞）: `cache:item:{id}`、`cache:index`。
- バックグラウンドタスクが `flush_interval_seconds`（デフォルト 30 秒）ごとに `batch_size` 単位でキューを MySQL にフラッシュします。書き込みには `INSERT IGNORE` を使用し、成功後にのみ確認応答するため、クラッシュしても記録が失われたり重複したりしません。正常終了時にもフラッシュが試行されます。
- **キャッシュ記録**ページは、保留中の Redis 記録と永続化された MySQL 記録を統合して（保留中のものを先頭に）表示し、手動の「今すぐフラッシュ」をサポートします。
- キャプチャ設定（コンソールで編集可能、MySQL の `settings` に保存）:
  - マスタースイッチ、リクエストボディのキャプチャ、レスポンスボディのキャプチャ、成功したリクエストのみ
  - フィルター: 仮想アカウント、仮想モデル、コンテンツキーワード（リクエスト / レスポンスに対する大文字小文字を区別しない部分文字列一致）、合計トークンの最小 / 最大
  - `ttl_seconds`（60 秒〜30 日、デフォルト 86400）、`retention_days`（0 = 無期限、デフォルト 30）
  - `flush_interval_seconds`、`batch_size`、`max_body_bytes`（デフォルト 256 KB。より大きいボディは切り詰められ、マークが付されます）、`queue_max_items`
- キャプチャの失敗は警告として記録され、プロキシや使用量の計上には一切影響しません。

### 利用統計

- 仮想モデルに到達したすべての有効な呼び出し（成功または最終的な失敗）について、`usage_records` の行が書き込まれます。リクエスト ID、仮想アカウント / モデル、実アカウント / モデル、プロトコル、成否、ステータスコード、入力 / 出力 / 合計トークン、レイテンシ、初回トークンまでの時間、試行回数、エラーメッセージを記録します。
- トークンの計上:
  - OpenAI 非ストリーミング: `usage.prompt_tokens / completion_tokens`。ストリーミング: `usage` を含む最後のチャンク（`include_usage` は自動的に有効）。
  - Anthropic 非ストリーミング: `usage.input_tokens / output_tokens`（入力トークンに `cache_creation_input_tokens` と `cache_read_input_tokens` を含む）。ストリーミング: `message_start` と `message_delta` から集計。
  - アップストリームが usage を省略した場合、ゲートウェイが推定します（ASCII ≈ 4 文字 / トークン、非 ASCII ≈ 1.33 文字 / トークン、画像 ≈ 1000 入力トークン）。
- **概要**ページ: 前期間比較付きの KPI、日次トークン推移（キーボードナビゲーションとツールチップ付きのチャート / テーブル）、プロトコル分布、仮想モデル / 実モデル / 実アカウントの Top 5、最近のリクエスト、およびトラフィックがまだない場合の 3 ステップのオンボーディングガイド。
- **利用統計**ページ: 4 次元（仮想アカウント、仮想モデル、実アカウント、実モデル）、任意の日付範囲とキーワード検索、合計行とトークンシェアバー。選択した日付より古い利用記録を、すべての記録または 1 次元内の 1 エンティティについてクリーンアップすることもできます。まず一致する行数をプレビューし、その後確認して完全に削除します。アカウントとモデル設定には影響しません。
- 日次集計には `server.stats_utc_offset_hours`（デフォルト +8）を使用します。

### 管理コンソール

| ページ | 機能 |
| --- | --- |
| サインイン | HttpOnly セッション Cookie による管理者ログイン（標準モードでは Redis に、ライトモードではプロセスメモリに保存）。多言語 UI スイッチャー |
| 概要 | KPI、トークン推移、プロトコル分布、Top 5、最近のリクエスト、オンボーディング手順 |
| 仮想アカウント | 共有 BaseURL の表示 / コピー、検索、作成 / 編集、API キーの生成 / ローテーション、表示 / コピー、有効化 / 無効化、削除 |
| 仮想モデル | アカウントによる検索 / フィルター、作成 / 編集 / 有効化 / 無効化 / 削除、ルーティング設定を開く |
| 仮想モデル詳細 | ルーティングモード（固定戦略 / カスタムルール）、4 つの戦略、プリセット付きルールエディター、順序付きターゲットピッカー、フォールバックスイッチ、マッピングの優先度 / 重み / 有効状態のインライン編集、スキップ理由付きルートプレビュー、未保存変更ガード |
| 実アカウント | 作成 / 編集 / 有効化 / 無効化 / 削除。OpenAI と Anthropic の形式、BaseURL、最終 URL プレビューを設定 |
| 実モデル | アカウントによる検索 / フィルター、作成 / 編集 / 有効化 / 無効化 / 削除。コンテキストと最大出力のプリセット |
| キャッシュ記録 | キャプチャ状態とキュー要約、フィルター（検索、プロトコル、結果、ソース、日付）、ページ分割リスト、整形済み JSON / 生 SSE を表示する詳細ドロワー、手動フラッシュ、キャプチャ設定ドロワー（標準モードのみ） |
| 利用統計 | 4 次元、クイック / カスタム日付範囲、キーワード検索、サマリー行とトークンシェア |
| システム情報 | 統合 BaseURL、ランタイム状態（標準モードでは MySQL / Redis、ライトモードでは SQLite）、設定の場所、転送ルール、OpenAI / Anthropic の curl 例 |

UI はレスポンシブで（狭い画面ではサイドバーがドロワーに折りたたまれ、テーブルは横スクロール）、キーボードフォーカススタイルと `prefers-reduced-motion` に対応しています。また、アラビア語のテキストを正しい右から左の bidi 順序でレンダリングしつつ、すべての言語で左から右のコンソールレイアウトを維持します。

**対応 UI 言語**: 英語（デフォルト）、简体中文、Français、Русский、Español、العربية、日本語、한국어。言語はサインインページのセレクター、またはコンソールのサイドバー / モバイルヘッダーから切り替えます。選択内容はブラウザに保存されます。コンソールは選択した言語を `Accept-Language` としても送信するため、バックエンドの検証メッセージと API エラーメッセージもローカライズされます（翻訳のないメッセージは英語にフォールバックします）。

### セキュリティ姿勢

- 実アカウントの API キーはサーバー側に保存され、管理 API から返されることも、コンソールにレンダリングされることもありません。
- 管理者セッション Cookie は `HttpOnly`、`SameSite=Lax` で、HTTPS / 信頼されたプロキシヘッダー経由で提供される場合は `Secure` です。
- カスタムルール式は専用のパーサーで解析され、動的コード評価は行いません。
- 仮想 API キーは暗号学的乱数で生成され（`ee-` + 32 文字の英数字）、いつでもローテーションできます（古いキーは即座に無効になります）。

---

## ユースケース

- **マルチプロバイダールーティング** — アプリケーションに 1 つの OpenAI 互換および / または Anthropic 互換エンドポイントを公開しつつ、モデルごとまたはリクエストルールごとに異なるアップストリームへルーティングします。
- **チーム / テナント分離** — チームやアプリケーションごとに独自の仮想アカウントと API キーを付与し、実プロバイダーの認証情報に触れることなくキーを失効またはローテーションします。
- **コストと信頼性の制御** — デフォルトでより安価または高速なモデルを優先し、障害時にはプレミアムモデルへフォールバックし、長コンテキストやツール呼び出しのリクエストを専門モデルへルーティングします。
- **フェイルオーバーによる高可用性** — 優先度または重み付き戦略で複数の実アカウント / マッピングを設定し、アップストリームのレート制限や障害を乗り切ります。
- **監査とデバッグ** — リクエスト / レスポンスボディを選択的にキャプチャ（例: 失敗したリクエストのみ、特定のアカウント、キーワード一致）し、コンソールで確認します。
- **利用状況の可視化** — 独自の課金 / ログパイプラインを構築せずに、チーム、モデル、アップストリーム別にリクエスト、トークン、成功率、レイテンシを追跡します。
- **段階的な移行** — クライアントコードを変更せずに、ルールや優先度に応じてあるプロバイダーやモデルから別のものへ移行します。

---

## クイックスタート

### オプション 0 — ダウンロードしてすぐ実行（お試しに推奨）

Go・Node.js・MySQL・Redis は不要です。お使いのプラットフォーム向けパッケージをダウンロードして解凍し、起動スクリプトを実行するだけです。初回起動時は設定ウィザードが開き（既定はローカル SQLite を使う lite モード）、完了するとブラウザが自動で開きます。

**ワンラインインストール（Linux / macOS）:**

```bash
curl -fsSL https://raw.githubusercontent.com/omnishelley/eerouter/main/scripts/install.sh | sh
cd ~/.local/share/eerouter && ./start.sh
```

**手動ダウンロード**: [GitHub Releases](https://github.com/omnishelley/eerouter/releases/latest) から `eerouter-<バージョン>-<OS>-<アーキテクチャ>.tar.gz`（Linux/macOS）または `.zip`（Windows）を取得します:

- **Linux / macOS**: 解凍して `./start.sh` を実行します（実行権限がない場合は先に `chmod +x start.sh eerouter` を実行）。
- **Windows**: 解凍して `start.bat` をダブルクリックします。
- **macOS で「開発元を検証できません」と表示された場合**: `xattr -d com.apple.quarantine ./eerouter` を実行してから再試行してください（上記のインストールスクリプト経由では発生しません）。

> lite モードではリクエスト/レスポンスのキャッシュ記録は提供されず、単一インスタンスのみ対応します。本番環境では下記の Docker Compose（standard モード）またはビルド済みイメージ `ghcr.io/omnishelley/eerouter:latest` を使用してください。チェックサムは各 Release の `checksums.txt` に掲載されています。

### オプション A — Docker Compose（推奨）

要件: Docker と Docker Compose v2。

```bash
git clone https://github.com/omnishelley/eerouter.git
cd eerouter
docker compose up -d --build
```

これにより MySQL 8、Redis 7、eeRouter が <http://localhost:8011> で起動します。

デフォルトの管理者認証情報: `admin` / `eerouter123`（ローカル以外にデプロイする場合は `docker-compose.yml` の `EEROUTER_ADMIN_PASSWORD` を変更してください）。

### オプション B — ソースから実行

要件:

- Go 1.22+
- Node.js 20+（npm 付き）
- MySQL 8 と Redis 4+（標準モードのみ。ライトモードはローカルの SQLite ファイルのみで外部サービス不要）

1. 設定ファイルを準備します。直接サーバーを起動することもできます。`config.yaml` が存在しない場合、ターミナルで対話式の**コマンドラインセットアップウィザード**が実行され、実行モード（standard / lite、デフォルトは standard）、リッスンアドレス、管理者認証情報、および対応するストレージ設定（接続確認付きの MySQL + Redis、または SQLite ファイルパス）を尋ね、`config.yaml` を書き込んでから起動を続行します。あるいは `config.example.yaml` を `config.yaml` にコピーして編集するか、`EEROUTER_*` 環境変数で上書きします（`config.yaml` は認証情報を含み、git で無視されます）。手動の例:

```yaml
server:
  listen: ":8011"
  public_base_url: "auto"     # set a fixed URL in production, e.g. https://router.example.com
  dist_dir: "./web/dist"
admin:
  username: "admin"
  password: "eerouter123"     # change this
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "123456"
  database: "eerouter"
redis:
  host: "127.0.0.1"
  port: 6379
  password: ""
  key_prefix: "eerouter:"
```

`eerouter` データベースとすべてのテーブルは初回起動時に自動作成されます。

2. 依存関係をインストールし、ビルドして実行します:

```bash
make deps      # go mod download + npm install
make build     # build web/dist and backend/bin/eerouter
make run       # start the server on :8011
```

またはステップごとに:

```bash
cd web && npm install && npm run build && cd ..
cd backend && go build -o bin/eerouter ./cmd/eerouter && cd ..
./backend/bin/eerouter -config config.yaml
# または nohup でバックグラウンド実行: nohup ./backend/bin/eerouter -config config.yaml > eerouter.log 2>&1 & echo $! > eerouter.pid
```

<http://localhost:8011> を開き、`config.yaml` の管理者アカウントでサインインします。

フロントエンドのホットリロードを使った開発モード:

```bash
# Terminal 1 — backend on :8011
make dev-backend
# Terminal 2 — Vite on :5173 (proxies /api and /v1 to 127.0.0.1:8011)
make dev-web
```

---

### オプション C — 簡易ライトモード（SQLite、Redis なし）

MySQL も Redis も使わない軽量なシングルインスタンスデプロイ向け:

- 初回起動時に自動作成されるローカルの SQLite ファイル（WAL モード）を使用します。
- リクエスト / レスポンスのキャッシュキャプチャは利用できません（コンソールで非表示になり、`/api/cache/*` は 404 を返します）。
- 管理者セッションとルーティング実行時状態（ラウンドロビンカーソル、レイテンシ EWMA、クールダウン）はプロセスメモリ内に存在し、再起動時にリセットされます。インスタンス間で共有されません。
- それ以外のルーティング、フェイルオーバー、利用統計、管理機能は標準モードと同じです。

`config.yaml` に設定します（または `EEROUTER_MODE=lite`、`EEROUTER_SQLITE_PATH=./eerouter.db`）:

```yaml
mode: "lite"
sqlite:
  path: "./eerouter.db"
admin:
  username: "admin"
  password: "eerouter123"     # change this
```

対話式セットアップウィザードもモードを尋ね、`lite` を選択した場合は MySQL / Redis の入力をスキップします。

## 3 分で最初のルートを作成

サインイン後:

1. **実アカウント → 新規** — アップストリームの API キー、OpenAI BaseURL（通常は `/v1` で終わる）、および / または Anthropic BaseURL（サービスのルート URL）を入力し、対応するプロトコル形式を有効にします。
2. **実モデル → 新規** — 実アカウントを選択し、アップストリームのモデル ID（例: `gpt-4.1`、`claude-sonnet-4-5`）、コンテキストウィンドウ、最大出力トークン（デフォルト 1,000,000 / 128,000）を入力します。
3. **仮想アカウント → 新規** — eeRouter が `ee-` API キーを自動的に生成します。
4. **仮想モデル → 新規** — 仮想アカウントを選択し、クライアントが使用するモデル ID（例: `smart-chat`）を入力します。自動的にルーティング設定ページへ移動します。
5. ルーティングページで、**マッピングを追加**（1 つ以上の実モデルを選択）、優先度 / 重みを調整し、戦略を選択するかカスタムルールを記述して、**ルートプレビュー**で候補順序を検証します。
6. クライアントから呼び出します:

```bash
# OpenAI format — BaseURL = http://localhost:8011/v1
curl http://localhost:8011/v1/chat/completions \
  -H "Authorization: Bearer ee-your-virtual-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","messages":[{"role":"user","content":"Hello!"}]}'

# Anthropic format — BaseURL = http://localhost:8011
curl http://localhost:8011/v1/messages \
  -H "x-api-key: ee-your-virtual-key" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","max_tokens":1024,"messages":[{"role":"user","content":"Hello!"}]}'
```

SDK を使う場合:

```python
# OpenAI SDK
from openai import OpenAI

client = OpenAI(base_url="http://localhost:8011/v1", api_key="ee-your-virtual-key")
resp = client.chat.completions.create(
    model="smart-chat",
    messages=[{"role": "user", "content": "Hello!"}],
)
print(resp.choices[0].message.content)
```

```python
# Anthropic SDK
import anthropic

client = anthropic.Anthropic(base_url="http://localhost:8011", api_key="ee-your-virtual-key")
msg = client.messages.create(
    model="smart-chat",
    max_tokens=1024,
    messages=[{"role": "user", "content": "Hello!"}],
)
print(msg.content[0].text)
```

---

## 設定

すべての設定は `config.yaml` にあります。環境変数（`EEROUTER_*`）がファイルの設定を上書きします。設定を変更した後はバックエンドを再起動してください。

| キー | デフォルト | 説明 |
| --- | --- | --- |
| `mode` | `standard` | 実行モード: `standard` は MySQL + Redis を使用しキャッシュ記録に対応、`lite` はローカルの SQLite ファイルを使用し Redis なし、キャッシュ記録なし |
| `sqlite.path` | `./eerouter.db` | ライトモードの SQLite ファイルパス（親ディレクトリは自動作成） |
| `server.listen` | `:8011` | 管理コンソールとゲートウェイのリッスンアドレス |
| `server.public_base_url` | `auto` | 仮想アカウント向けに表示 / 使用される公開 BaseURL。`auto` はリクエストのホストから導出。本番環境では固定 URL を設定 |
| `server.dist_dir` | `./web/dist` | フロントエンドのビルド出力ディレクトリ（作業ディレクトリからの相対パス） |
| `server.stats_utc_offset_hours` | `8` | 日次統計集計に使用するタイムゾーンオフセット |
| `server.trust_proxy_headers` | `false` | リバースプロキシからの `X-Forwarded-Proto` / `X-Forwarded-Host` を信頼 |
| `admin.username` / `admin.password` | `admin`（パスワードは設定から。Docker Compose は `eerouter123` を設定） | 単一の管理者ログイン（本番環境では変更） |
| `admin.session_ttl_hours` | `24` | 管理者セッションの有効期間 |
| `mysql.host/port/user/password/database` | ポート `3306`、データベース `eerouter`（ホスト / ユーザー / パスワードは設定から） | MySQL 接続。データベースは自動作成（標準モードのみ） |
| `mysql.max_open_conns/max_idle_conns/conn_max_lifetime_minutes` | `50` / `10` / `30` | 接続プール設定（標準モードのみ） |
| `redis.host/port/password/db` | ポート `6379`、DB `0`（ホスト / パスワードは設定から） | Redis 接続（標準モードのみ） |
| `redis.key_prefix` | `eerouter:` | すべての Redis キーの接頭辞（標準モードのみ） |
| `gateway.response_header_timeout_seconds` | `120` | アップストリームのレスポンスヘッダー（ストリーミングの最初のバイトを含む）を待つタイムアウト |
| `gateway.upstream_timeout_seconds` | `600` | 非ストリーミングリクエストの合計タイムアウト |
| `gateway.cooldown_seconds` | `30` | フェイルオーバー対象エラー後のマッピングのクールダウン |
| `gateway.max_request_body_bytes` | `20971520` | クライアントリクエストボディの最大サイズ（20 MB） |
| `gateway.max_upstream_error_bytes` | `1048576` | アップストリームのエラーボディから読み取る最大バイト数 |
| `gateway.latency_ewma_alpha` | `0.3` | `least_latency` の EWMA 平滑化係数 |
| `gateway.default_anthropic_version` | `2023-06-01` | クライアントが省略した場合にアップストリームへ送るデフォルトの `anthropic-version` |

環境変数による上書き: `EEROUTER_MODE`、`EEROUTER_SQLITE_PATH`、`EEROUTER_LISTEN`、`EEROUTER_PUBLIC_BASE_URL`、`EEROUTER_ADMIN_USERNAME`、`EEROUTER_ADMIN_PASSWORD`、`EEROUTER_MYSQL_HOST/PORT/USER/PASSWORD/DATABASE`、`EEROUTER_REDIS_HOST/PORT/PASSWORD/DB/KEY_PREFIX`。設定ファイルのパス自体は `EEROUTER_CONFIG`（または `-config`）で指定できます。

**MySQL テーブル（標準モード）**: `virtual_accounts`、`virtual_models`、`virtual_model_targets`、`real_accounts`、`real_models`、`usage_records`、`cache_records`、`settings`。

**SQLite テーブル（ライトモード）**: `cache_records` を除いた同じセット。初回起動時に自動作成されます。

**Redis キー（標準モード、すべてプレフィックス付き）**: `session:{token}`、`rr:{virtual_model_id}`、`latency:{target_id}`、`cooldown:{target_id}`、`cache:item:{record_id}`、`cache:index`。ライトモードでは、セッションとルーティング実行時状態（ラウンドロビンカーソル、レイテンシ EWMA、クールダウン）はプロセスメモリ内に存在します。

**本番環境の注意事項**: デフォルトの管理者パスワードを変更し、HTTPS（リバースプロキシ）の背後で実行し、固定の `server.public_base_url` を設定（または `trust_proxy_headers` を有効化）し、標準モードでは専用の MySQL ユーザーとパスワード保護された Redis インスタンスを使用してください。ライトモードでは、SQLite ファイルを永続ストレージに置き、バックアップを取り、単一インスタンスで実行してください。

---

## API リファレンス

### ゲートウェイエンドポイント

| メソッド | パス | 備考 |
| --- | --- | --- |
| `POST` | `/v1/chat/completions` | OpenAI Chat Completions。認証は `Authorization: Bearer ee-...`（`x-api-key` も可） |
| `POST` | `/v1/messages` | Anthropic Messages。認証は `x-api-key: ee-...`（`Authorization: Bearer` も可） |
| `GET` | `/v1/models` | 呼び出し元の仮想アカウントで有効な仮想モデルを一覧表示 |

クライアントに表示される BaseURL: OpenAI は `{public_base_url}/v1`、Anthropic は `{public_base_url}`。

### 管理 API

`/api/auth/login` と `/api/health` を除くすべてのエンドポイントは、管理者セッション Cookie を必要とします。エラーは `{"error":{"code":"...","message":"..."}}` 形式で返されます。

| メソッドとパス | 説明 |
| --- | --- |
| `POST /api/auth/login` / `POST /api/auth/logout` / `GET /api/auth/me` | サインイン、サインアウト、現在のユーザー |
| `GET /api/health` / `GET /api/system/info` | 公開ヘルスチェック / システムとエンドポイントの情報。`mode`（`standard` / `lite`）と対応する依存関係の状態を含む |
| `GET /api/virtual-accounts/generate-key` | 一意な `ee-` キーを生成 |
| `GET/POST /api/virtual-accounts`, `GET/PUT/DELETE /api/virtual-accounts/{id}`, `POST .../rotate-key` | 仮想アカウント |
| `GET/POST /api/real-accounts`, `GET/PUT/DELETE /api/real-accounts/{id}` | 実アカウント |
| `GET/POST /api/real-models`, `GET/PUT/DELETE /api/real-models/{id}` | 実モデル |
| `GET/POST /api/virtual-models`, `GET/PUT/DELETE /api/virtual-models/{id}` | 仮想モデルとルーティング設定（`GET` の詳細は `{model, targets}` を返す） |
| `POST /api/virtual-models/{id}/targets` | マッピングを一括追加 |
| `PUT/DELETE /api/targets/{id}` | マッピングの優先度 / 重み / 有効状態の更新、または削除 |
| `POST /api/virtual-models/{id}/route-preview` | 候補順序、一致したルール、スキップされたマッピングをプレビュー |
| `GET/PUT /api/cache/settings` | キャプチャ設定の読み取り / 保存（標準モードのみ。ライトモードでは 404） |
| `GET /api/cache/records`, `GET /api/cache/records/{id}`, `POST /api/cache/flush` | 一覧（Redis + MySQL の統合）、詳細、手動フラッシュ（標準モードのみ。ライトモードでは 404） |
| `GET /api/stats/overview?days=7` | 概要メトリクス、推移、プロトコル分布、Top 5、最近のリクエスト |
| `GET /api/stats/usage?dimension=...&from=YYYY-MM-DD&to=YYYY-MM-DD&q=` | 4 次元の利用統計と合計 |
| `GET /api/stats/usage/entities?dimension=...` | この次元で利用記録を持つエンティティの一覧（クリーンアップ対象ピッカー） |
| `POST /api/stats/cleanup` | 指定した日付より前の利用記録を削除: `{before, dimension?, entity_id?, dry_run?}`。`dry_run=true` は一致件数のみカウント、空の `dimension` はすべての記録を意味する |

---

## プロジェクト構成

```
.
├── config.yaml                  # Runtime configuration
├── Dockerfile / docker-compose.yml
├── Makefile
├── backend/
│   ├── cmd/eerouter/main.go     # Entry: dependency init, routes, graceful shutdown, SPA hosting
│   ├── internal/
│   │   ├── config/              # YAML config + env overrides + validation
│   │   ├── database/            # MySQL / SQLite connections, auto-create database, embedded schemas
│   │   ├── domain/              # Entities and shared validation
│   │   ├── store/               # All data access (MySQL / SQLite dialect differences isolated)
│   │   ├── routing/             # Expression parser, routing engine and strategies
│   │   ├── gateway/             # /v1 proxy: context extraction, failover, SSE passthrough, usage parsing, Redis/memory routing runtime
│   │   ├── capture/             # Capture settings, filters, Redis queue, periodic flush (standard mode only)
│   │   ├── api/                 # Admin REST API and session auth (Redis/memory session stores)
│   │   ├── i18n/                # Localized API messages (en/zh/fr/ru/es/ar/ja/ko)
│   │   ├── idgen/               # API key / request ID / UUID generation
│   │   └── integration/         # End-to-end tests with real MySQL/Redis and mock upstreams
│   └── go.mod
└── web/
    └── src/
        ├── api/                 # Type definitions and request helpers
        ├── components/          # Modal, toggle, copy, pagination, trend chart, route preview, language switcher
        ├── composables/         # Auth state, toast, confirm dialog
        ├── data/                # Provider API presets
        ├── i18n/                # Locale core and en/zh/fr/ru/es/ar/ja/ko dictionaries
        ├── layouts/             # App shell with responsive sidebar
        ├── pages/               # Login, overview, accounts/models, routing, cache, usage, system info
        ├── router/  styles/  utils/
        └── vite.config.ts
```

---

## 国際化（i18n）

Web コンソールとバックエンド API は 8 言語を備えています:

| 言語 | ロケールコード |
| --- | --- |
| 英語（デフォルト） | `en` |
| 简体中文 | `zh` |
| Français | `fr` |
| Русский | `ru` |
| Español | `es` |
| العربية | `ar` |
| 日本語 | `ja` |
| 한국어 | `ko` |

- 言語は**サインインページ**の地球儀セレクター、またはコンソールの**サイドバー / モバイルヘッダー**から切り替えます。
- 選択した言語は `localStorage`（`eerouter.locale`）に保存されます。保存された設定がない場合、UI はデフォルトで英語になります。
- アラビア語は英語と同じ左から右のレイアウトを維持します（サイドバーは左、コンテンツは左揃え、ラベルの前にアイコン）。アラビア語のテキスト自体は正しい右から左の bidi 順序でレンダリングされます。
- **バックエンドのメッセージ**: API レスポンスは `Accept-Language` ヘッダー（または `?lang=` クエリパラメーター）に基づいてローカライズされます。対応値は `en`、`zh`、`fr`、`ru`、`es`、`ar`、`ja`、`ko` です。英語がデフォルトで、非対応言語のフォールバックでもあります。
- UI 言語を追加するには: `en.ts` と同じキーを持つ `web/src/i18n/locales/<code>.ts` を作成し、`web/src/i18n/index.ts` に登録して、`localeOptions` に追加します。バックエンドのメッセージについては、`internal/i18n/messages_<code>.go` を追加し、`internal/i18n/i18n.go` に登録します。

---

## テスト

```bash
# Backend tests (end-to-end integration tests need MySQL/Redis from config.yaml; lite mode needs no external services)
cd backend && go test ./...

# Tests without external services (includes SQLite lite store tests)
cd backend && go test ./internal/config/ ./internal/routing/ ./internal/gateway/ ./internal/store/

# Frontend type check and production build
cd web && npm run typecheck && npm run build
```

`internal/integration` の統合テストは、別のデータベース（`eerouter_it`）と一時的な Redis キープレフィックスを使用するため、`eerouter` のデータに触れることはありません。ログイン / 認証、CRUD と検証、マッピング / キー漏洩チェック、ルートプレビューとカスタムルール、OpenAI のフェイルオーバーとクールダウンスキップ、SSE パススルーと usage 解析、Anthropic の非ストリーミング / ストリーミング、400 のパススルーと失敗統計、キャッシュフィルター設定 / 統合一覧 / 詳細 / フラッシュ、4 次元の利用統計、キーローテーション、カスケード削除とルールクリーンアップ、ログアウトをカバーします。

---

## 既知の制限と注意事項

- **OpenAI Chat Completions** と **Anthropic Messages** のみを実装しています。Embeddings、Responses、Images、Files などのエンドポイントはまだ含まれていません。
- ルーティングルールの `tokens` は文字数ベースの**推定**入力トークン数であり、正確なトークン化ではありません。課金 / 統計のトークンはアップストリームの `usage` を優先します。
- 「キャッシュ」はリクエスト / レスポンスのアーカイブであり、セマンティック / プロンプトのレスポンスキャッシュではありません。
- 設定からの単一管理者アカウント。マルチユーザー RBAC はまだありません。本番環境では HTTPS を使用してください。
- 標準モードでは、ルーティングカーソル、レイテンシ EWMA、クールダウン状態は Redis 内に存在し、単一の Redis インスタンスを前提とします。`least_latency` は未計測のマッピングを先にプローブします。ライトモードではこれらはプロセスメモリ内に存在し、再起動時にリセットされ、インスタンス間で共有されません。
- キャッシュ記録のキャプチャは標準モードでのみ利用可能で、ライトモードでは利用できません。キャッシュのキーワードフィルターはキャプチャされたコンテンツに適用され、`max_body_bytes` を超えるコンテンツは保存とマッチングの前に切り詰められます。
- バックグラウンドのキャッシュフラッシュはインスタンスごとのシリアルタスクで、Redis キューを介して調整されます。正常終了時は現在のインスタンスの保留項目のみをフラッシュします。
- ライトモードは SQLite（WAL、単一ライター）を使用し、軽量なシングルインスタンスデプロイに適しています。管理者セッションはメモリ内に保持され、再起動後は再度サインインが必要です。
- フロントエンドは Go サーバーが `server.dist_dir` から提供します。リバースプロキシの背後にある場合は、表示される BaseURL がクライアントから到達可能になるよう、`server.public_base_url`（または `trust_proxy_headers`）を設定してください。
- バックエンド API のメッセージは 8 つの対応言語をカバーしています。翻訳がないメッセージは英語にフォールバックします。

---

## コントリビュート

eeRouter プログラムへのコントリビュートをご検討いただきありがとうございます！

以下をご確認ください：

1. リポジトリをフォークし、フィーチャーブランチを作成します。
2. 変更は焦点を絞り、既存の Go / Vue スタイルに従ってください（新しいフロントエンドフレームワークの導入は不可、バックエンドは標準ライブラリ `net/http`）。
3. 本システムは 8 言語（`en`、`zh`、`fr`、`ru`、`es`、`ar`、`ja`、`ko`）をサポートしています。UI テキストについては、**すべての**ロケールファイルにキーを追加してください。英語が信頼できる唯一の情報源（source of truth）です。
4. PR を開く前に `go test ./...`、`npm run typecheck`、`npm run build` を実行してください。
5. 大規模な機能については、設計をすり合わせられるよう、まず issue を開いてください。

---

## ライセンス

eeRouter プログラムは、[MIT ライセンス](LICENSE)の下で公開されているオープンソースソフトウェアです。
