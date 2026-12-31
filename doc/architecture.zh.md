# agenvoy-webui - 架構
最後更新：2026-12-31

> 返回 [README](./README.zh.md)

## 概覽

本模組只包含檔案；提供檔案、實作 API 與限制存取都由 Agenvoy 負責。

```mermaid
graph TB
    Src["原始碼：src/js、src/sass"] --> Build["建置：terser、sass"]
    Build --> Public["靜態資源：public/"]
    Public -->|go:embed| FS["webui.FS"]
    Pages["HTML 頁面"] -->|go:embed| FS
    Locale["翻譯：locale/"] -->|go:embed| FS
    Vendor["資源清單：vendor.json"] -->|go:embed| FS
    FS --> Host["Agenvoy daemon"]
    Host <-->|"頁面與 /v1 API"| Browser["瀏覽器"]
```

## 模組: 嵌入檔案

`webui.go` 將宿主需要的所有檔案打包進 `webui.FS`。

```mermaid
graph LR
    subgraph webui.FS
        Pages["index.html, monitor/, config/, features/"]
        Public["public/"]
        I18n["locale/i18n/"]
        Shared["locale/*.json"]
        Vendor["vendor.json"]
    end
    Pages --> Routes["頁面路由"]
    Public --> Static["/public"]
    Pages --> SW["/sw.js: 快取清單與版本"]
    Public --> SW
    Vendor --> SW
    I18n --> Lang["/v1/i18n"]
    Shared --> Text["後端、TUI、聊天 bot"]
    Vendor --> Sync["下載與 SHA-384 檢查"]
    Sync --> VendorRoute["/vendor"]
```

## 模組: 建置

terser 將每個原始碼資料夾合併成一個檔案；Sass 編譯出單一樣式表。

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

## 模組: 對話頁

`index.html` 載入 `common.js` 與 `index.js`，所有開啟的對話共用一條事件串流。

```mermaid
graph TB
    subgraph index.js
        Input["輸入區：模型、推理、角色、技能、資料夾、模式"] --> Send["_send.js"]
        Sub["_subscribe.js"] --> Event["_event.js: 回答"]
        Sub --> Confirm["_confirm.js: 工具確認"]
        Sub --> Pending["_pending.js: 提問"]
        Sub --> Hook["_hook.js: hook 狀態"]
    end
    Send -->|"POST /v1/send"| API["Agenvoy API"]
    API -->|"GET /v1/log (SSE)"| Sub
    Confirm -->|"決定"| API
    Pending -->|"回答"| API
```

## 模組: 獨立頁面

監控、設定與功能頁共用 `bootPage`；每個分頁腳本提供自己的資料、載入函式與事件。

```mermaid
graph TB
    subgraph 頁面腳本
        Common["common.js"] --> Page["page.js: bootPage"]
        Page --> Tab["分頁腳本"]
    end
    Tab --> Monitor["monitor: usage, history, lessons, details, daemon"]
    Tab --> Config["config: model, connector, keychain, system"]
    Tab --> Features["features: roles, schedule, tools, skills, hooks"]
    QuickUI["QuickUI"] --> Page
    Tab <--> API["Agenvoy API"]
```

## 資料流

### 頁面載入

```mermaid
sequenceDiagram
    participant B as 瀏覽器
    participant H as Agenvoy
    B->>H: GET /
    H-->>B: index.html
    B->>H: GET /public/*, /vendor/*
    H-->>B: 腳本、樣式、字型
    B->>H: GET /v1/i18n?lang=
    H-->>B: 語言與文字
    B->>H: GET /v1/models
    H-->>B: 模型清單
    B->>H: GET /v1/log
    H-->>B: 事件串流
```

### 對話訊息

```mermaid
sequenceDiagram
    participant B as 瀏覽器
    participant H as Agenvoy
    participant A as Agent
    B->>H: POST /v1/send
    H->>A: 啟動任務
    A-->>H: 文字與工具動態
    H-->>B: EventTextDelta, EventReasoning
    opt 工具需要確認
        H-->>B: EventToolConfirm
        B->>H: POST /v1/session/:id/confirm/:request
    end
    A-->>H: 完成
    H-->>B: EventDone
    B->>H: POST /v1/session/:id/followup
    H-->>B: 對話標題與建議回覆
```

## 狀態機

對話頁依串流事件呈現任務的狀態：

```mermaid
stateDiagram-v2
    state "執行中" as Running
    state "暫停，等待回答" as Paused
    state "完成" as Done
    state "已取消" as Canceled
    state "錯誤" as Failed
    [*] --> Running: POST /v1/send
    Running --> Paused: EventPending
    Paused --> Running: 任務的下一個事件
    Running --> Done: EventDone
    Running --> Canceled: EventCanceled
    Paused --> Canceled: EventCanceled
    Running --> Failed: EventError
    Done --> [*]
    Canceled --> [*]
    Failed --> [*]
```

***

©️ 2026 [邱敬幃 (Pardn Chiu)](https://www.linkedin.com/in/pardnchiu)
