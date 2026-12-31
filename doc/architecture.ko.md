# agenvoy-webui - 아키텍처
최종 업데이트: 2026-12-31

> [README](./README.ko.md)로 돌아가기

## 개요

이 모듈에는 파일만 들어 있습니다. 파일 제공, API 구현, 접근 제어는 Agenvoy가 담당합니다.

```mermaid
graph TB
    Src["소스: src/js, src/sass"] --> Build["빌드: terser, sass"]
    Build --> Public["정적 에셋: public/"]
    Public -->|go:embed| FS["webui.FS"]
    Pages["HTML 페이지"] -->|go:embed| FS
    Locale["번역: locale/"] -->|go:embed| FS
    Vendor["에셋 목록: vendor.json"] -->|go:embed| FS
    FS --> Host["Agenvoy 데몬"]
    Host <-->|"페이지와 /v1 API"| Browser["브라우저"]
```

## 모듈: 내장 파일

`webui.go`는 호스트에 필요한 모든 파일을 `webui.FS`에 담습니다.

```mermaid
graph LR
    subgraph webui.FS
        Pages["index.html, monitor/, config/, features/"]
        Public["public/"]
        I18n["locale/i18n/"]
        Shared["locale/*.json"]
        Vendor["vendor.json"]
    end
    Pages --> Routes["페이지 라우트"]
    Public --> Static["/public"]
    Pages --> SW["/sw.js: 캐시 목록과 버전"]
    Public --> SW
    Vendor --> SW
    I18n --> Lang["/v1/i18n"]
    Shared --> Text["백엔드, TUI, 채팅 봇"]
    Vendor --> Sync["다운로드 및 SHA-384 검증"]
    Sync --> VendorRoute["/vendor"]
```

## 모듈: 빌드

terser는 소스 폴더마다 파일 하나로 합치고, Sass는 스타일시트 하나를 만듭니다.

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

## 모듈: 채팅 페이지

`index.html`은 `common.js`와 `index.js`를 불러오고, 열린 모든 채팅을 하나의 이벤트 스트림으로 처리합니다.

```mermaid
graph TB
    subgraph index.js
        Input["입력창: 모델, 추론, 역할, 스킬, 폴더, 모드"] --> Send["_send.js"]
        Sub["_subscribe.js"] --> Event["_event.js: 답변"]
        Sub --> Confirm["_confirm.js: 도구 승인"]
        Sub --> Pending["_pending.js: 질문"]
        Sub --> Hook["_hook.js: 훅 상태"]
    end
    Send -->|"POST /v1/send"| API["Agenvoy API"]
    API -->|"GET /v1/log (SSE)"| Sub
    Confirm -->|"결정"| API
    Pending -->|"답변"| API
```

## 모듈: 독립 페이지

모니터, 설정, 기능 페이지는 `bootPage`를 공유하며, 각 탭 스크립트가 데이터, 로더, 이벤트를 제공합니다.

```mermaid
graph TB
    subgraph 페이지 스크립트
        Common["common.js"] --> Page["page.js: bootPage"]
        Page --> Tab["탭 스크립트"]
    end
    Tab --> Monitor["monitor: usage, history, lessons, details, daemon"]
    Tab --> Config["config: model, connector, keychain, system"]
    Tab --> Features["features: roles, schedule, tools, skills, hooks"]
    QuickUI["QuickUI"] --> Page
    Tab <--> API["Agenvoy API"]
```

## 데이터 흐름

### 페이지 로드

```mermaid
sequenceDiagram
    participant B as 브라우저
    participant H as Agenvoy
    B->>H: GET /
    H-->>B: index.html
    B->>H: GET /public/*, /vendor/*
    H-->>B: 스크립트, 스타일, 글꼴
    B->>H: GET /v1/i18n?lang=
    H-->>B: 언어와 문구
    B->>H: GET /v1/models
    H-->>B: 모델 목록
    B->>H: GET /v1/log
    H-->>B: 이벤트 스트림
```

### 채팅 메시지

```mermaid
sequenceDiagram
    participant B as 브라우저
    participant H as Agenvoy
    participant A as Agent
    B->>H: POST /v1/send
    H->>A: 작업 시작
    A-->>H: 텍스트와 도구 활동
    H-->>B: EventTextDelta, EventReasoning
    opt 도구 승인이 필요할 때
        H-->>B: EventToolConfirm
        B->>H: POST /v1/session/:id/confirm/:request
    end
    A-->>H: 완료
    H-->>B: EventDone
    B->>H: POST /v1/session/:id/followup
    H-->>B: 채팅 제목과 추천 답장
```

## 상태 머신

채팅 페이지는 스트림 이벤트에 따라 작업을 다음과 같이 표시합니다:

```mermaid
stateDiagram-v2
    state "실행 중" as Running
    state "일시 중지, 답변 대기" as Paused
    state "완료" as Done
    state "취소됨" as Canceled
    state "오류" as Failed
    [*] --> Running: POST /v1/send
    Running --> Paused: EventPending
    Paused --> Running: 작업의 다음 이벤트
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
