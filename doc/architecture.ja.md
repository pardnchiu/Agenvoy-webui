# agenvoy-webui - アーキテクチャ
最終更新：2026-12-31

> [README](./README.ja.md) に戻る

## 概要

本モジュールに含まれるのはファイルだけです。配信、API の実装、アクセス制御は Agenvoy が担当します。

```mermaid
graph TB
    Src["ソース：src/js、src/sass"] --> Build["ビルド：terser、sass"]
    Build --> Public["静的アセット：public/"]
    Public -->|go:embed| FS["webui.FS"]
    Pages["HTML ページ"] -->|go:embed| FS
    Locale["翻訳：locale/"] -->|go:embed| FS
    Vendor["アセット一覧：vendor.json"] -->|go:embed| FS
    FS --> Host["Agenvoy デーモン"]
    Host <-->|"ページと /v1 API"| Browser["ブラウザ"]
```

## モジュール: 埋め込みファイル

`webui.go` はホストが必要とするすべてのファイルを `webui.FS` にまとめます。

```mermaid
graph LR
    subgraph webui.FS
        Pages["index.html, monitor/, config/, features/"]
        Public["public/"]
        I18n["locale/i18n/"]
        Shared["locale/*.json"]
        Vendor["vendor.json"]
    end
    Pages --> Routes["ページルート"]
    Public --> Static["/public"]
    Pages --> SW["/sw.js: キャッシュ一覧とバージョン"]
    Public --> SW
    Vendor --> SW
    I18n --> Lang["/v1/i18n"]
    Shared --> Text["バックエンド、TUI、チャットボット"]
    Vendor --> Sync["ダウンロードと SHA-384 検証"]
    Sync --> VendorRoute["/vendor"]
```

## モジュール: ビルド

terser はソースフォルダーごとに 1 つのファイルへまとめ、Sass は 1 つのスタイルシートを生成します。

```mermaid
graph LR
    subgraph src/js
        Common["common/"]
        Page["page/"]
        Root["*.js"]
        Mon["monitor/*.js"]
        Tabs["monitor/, config/, features/: &lt;tab&gt;/"]
    end
    Common --> CommonJS["public/common.js"]
    Page --> PageJS["public/page.js"]
    Root --> IndexJS["public/index.js"]
    Mon --> MonJS["public/monitor.js"]
    Tabs --> TabJS["public/&lt;group&gt;/&lt;tab&gt;.js"]
    Sass["src/sass/index.scss"] --> CSS["public/index.css"]
```

## モジュール: チャットページ

`index.html` は `common.js` と `index.js` を読み込み、開いているすべてのチャットを 1 本のイベントストリームで扱います。

```mermaid
graph TB
    subgraph index.js
        Input["入力欄：モデル、推論、ロール、スキル、フォルダー、モード"] --> Send["_send.js"]
        Sub["_subscribe.js"] --> Event["_event.js: 回答"]
        Sub --> Confirm["_confirm.js: ツール承認"]
        Sub --> Pending["_pending.js: 質問"]
        Sub --> Hook["_hook.js: フックの状態"]
    end
    Send -->|"POST /v1/send"| API["Agenvoy API"]
    API -->|"GET /v1/log (SSE)"| Sub
    Confirm -->|"判断"| API
    Pending -->|"回答"| API
```

## モジュール: 独立ページ

監視、設定、機能の各ページは `bootPage` を共有し、タブごとのスクリプトがデータ、読み込み処理、イベントを渡します。

```mermaid
graph TB
    subgraph ページスクリプト
        Common["common.js"] --> Page["page.js: bootPage"]
        Page --> Tab["タブのスクリプト"]
    end
    Tab --> Monitor["monitor: usage, history, lessons, details, daemon"]
    Tab --> Config["config: model, connector, keychain, system"]
    Tab --> Features["features: roles, schedule, tools, skills, hooks"]
    QuickUI["QuickUI"] --> Page
    Tab <--> API["Agenvoy API"]
```

## データフロー

### ページの読み込み

```mermaid
sequenceDiagram
    participant B as ブラウザ
    participant H as Agenvoy
    B->>H: GET /
    H-->>B: index.html
    B->>H: GET /public/*, /vendor/*
    H-->>B: スクリプト、スタイル、フォント
    B->>H: GET /v1/i18n?lang=
    H-->>B: 言語と文言
    B->>H: GET /v1/models
    H-->>B: モデル一覧
    B->>H: GET /v1/log
    H-->>B: イベントストリーム
```

### チャットメッセージ

```mermaid
sequenceDiagram
    participant B as ブラウザ
    participant H as Agenvoy
    participant A as Agent
    B->>H: POST /v1/send
    H->>A: タスクを開始
    A-->>H: テキストとツールの動作
    H-->>B: EventTextDelta, EventReasoning
    opt ツールの承認が必要
        H-->>B: EventToolConfirm
        B->>H: POST /v1/session/:id/confirm/:request
    end
    A-->>H: 完了
    H-->>B: EventDone
    B->>H: POST /v1/session/:id/followup
    H-->>B: チャットのタイトルと返信候補
```

## 状態遷移

チャットページは、ストリームのイベントに応じてタスクを次のように表示します：

```mermaid
stateDiagram-v2
    state "実行中" as Running
    state "一時停止、回答待ち" as Paused
    state "完了" as Done
    state "キャンセル" as Canceled
    state "エラー" as Failed
    [*] --> Running: POST /v1/send
    Running --> Paused: EventPending
    Paused --> Running: タスクの次のイベント
    Running --> Done: EventDone
    Running --> Canceled: EventCanceled
    Paused --> Canceled: EventCanceled
    Running --> Failed: EventError
    Done --> [*]
    Canceled --> [*]
    Failed --> [*]
```

***

©️ 2026 [Pardn Chiu (邱敬幃)](https://www.linkedin.com/in/pardnchiu)
