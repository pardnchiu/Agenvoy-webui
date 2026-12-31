# agenvoy-webui - Architecture
Last updated: 2026-12-31

> Back to [README](../README.md)

## Overview

The module holds only files. Agenvoy serves them, implements the API, and controls access.

```mermaid
graph TB
    Src["Source: src/js, src/sass"] --> Build["Build: terser, sass"]
    Build --> Public["Static assets: public/"]
    Public -->|go:embed| FS["webui.FS"]
    Pages["HTML pages"] -->|go:embed| FS
    Locale["Translations: locale/"] -->|go:embed| FS
    Vendor["Asset list: vendor.json"] -->|go:embed| FS
    FS --> Host["Agenvoy daemon"]
    Host <-->|"Pages and /v1 API"| Browser["Browser"]
```

## Module: Embedded files

`webui.go` packs everything the host needs into `webui.FS`.

```mermaid
graph LR
    subgraph webui.FS
        Pages["index.html, monitor/, config/, features/"]
        Public["public/"]
        I18n["locale/i18n/"]
        Shared["locale/*.json"]
        Vendor["vendor.json"]
    end
    Pages --> Routes["Page routes"]
    Public --> Static["/public"]
    Pages --> SW["/sw.js: cache list and version"]
    Public --> SW
    Vendor --> SW
    I18n --> Lang["/v1/i18n"]
    Shared --> Text["Backend, TUI, chat bots"]
    Vendor --> Sync["Download and SHA-384 check"]
    Sync --> VendorRoute["/vendor"]
```

## Module: Build

terser joins each source folder into one file; Sass compiles a single stylesheet.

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

## Module: Chat page

`index.html` loads `common.js` and `index.js`, and keeps every open chat on one event stream.

```mermaid
graph TB
    subgraph index.js
        Input["Input: model, reasoning, role, skill, folder, mode"] --> Send["_send.js"]
        Sub["_subscribe.js"] --> Event["_event.js: answers"]
        Sub --> Confirm["_confirm.js: tool approval"]
        Sub --> Pending["_pending.js: questions"]
        Sub --> Hook["_hook.js: hook status"]
    end
    Send -->|"POST /v1/send"| API["Agenvoy API"]
    API -->|"GET /v1/log (SSE)"| Sub
    Confirm -->|"Decision"| API
    Pending -->|"Answers"| API
```

## Module: Standalone pages

Monitor, config, and feature pages share `bootPage`; each tab script supplies its data, loader, and events.

```mermaid
graph TB
    subgraph Page scripts
        Common["common.js"] --> Page["page.js: bootPage"]
        Page --> Tab["Tab script"]
    end
    Tab --> Monitor["monitor: usage, history, lessons, details, daemon"]
    Tab --> Config["config: model, connector, keychain, system"]
    Tab --> Features["features: roles, schedule, tools, skills, hooks"]
    QuickUI["QuickUI"] --> Page
    Tab <--> API["Agenvoy API"]
```

## Data Flow

### Page load

```mermaid
sequenceDiagram
    participant B as Browser
    participant H as Agenvoy
    B->>H: GET /
    H-->>B: index.html
    B->>H: GET /public/*, /vendor/*
    H-->>B: Scripts, styles, fonts
    B->>H: GET /v1/i18n?lang=
    H-->>B: Language and text
    B->>H: GET /v1/models
    H-->>B: Model list
    B->>H: GET /v1/log
    H-->>B: Event stream
```

### Chat message

```mermaid
sequenceDiagram
    participant B as Browser
    participant H as Agenvoy
    participant A as Agent
    B->>H: POST /v1/send
    H->>A: Start task
    A-->>H: Text and tool activity
    H-->>B: EventTextDelta, EventReasoning
    opt Tool needs approval
        H-->>B: EventToolConfirm
        B->>H: POST /v1/session/:id/confirm/:request
    end
    A-->>H: Finished
    H-->>B: EventDone
    B->>H: POST /v1/session/:id/followup
    H-->>B: Chat title and suggested replies
```

## State Machine

How the chat page shows a task, driven by stream events:

```mermaid
stateDiagram-v2
    state "Running" as Running
    state "Paused, waiting for answers" as Paused
    state "Done" as Done
    state "Canceled" as Canceled
    state "Error" as Failed
    [*] --> Running: POST /v1/send
    Running --> Paused: EventPending
    Paused --> Running: Next task event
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
