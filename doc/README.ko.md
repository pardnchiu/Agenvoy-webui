<p align="center">
  <picture style="margin-down: 1rem">
    <img src="./logo.svg" alt="Agenvoy WebUI" width="320">
  </picture>
</p>

<p align="center">
  <strong>Agenvoy WebUI | 로컬 AI 에이전트를 위한 브라우저 인터페이스</strong>
</p>

<p align="center">
  Agenvoy AI agent를 위한 Go 웹 UI 모듈로, 실시간 채팅, 작업 모니터링, 16개 언어 번역을 제공합니다.<br>
  Agenvoy는 이를 단일 Go 실행 파일에 포함해 API와 함께 제공합니다.
</p>

<p align="center">
  <a href="https://github.com/pardnchiu/agenvoy-webui/releases"><img src="https://img.shields.io/github/v/tag/pardnchiu/agenvoy-webui?include_prereleases&style=for-the-badge" alt="Version"></a>
  <a href="../LICENSE"><img src="https://img.shields.io/github/license/pardnchiu/agenvoy-webui?include_prereleases&style=for-the-badge" alt="License"></a>
</p>

<p align="center">
  <a href="../README.md">English</a> · <a href="./README.zh.md">繁體中文</a> · <a href="./README.ja.md">日本語</a> · <strong>한국어</strong> · <a href="https://agenvoy.com/">문서</a>
</p>

> [!NOTE]
> WebUI는 Agenvoy v1.5.0부터 AI와 협업해 개발했으며, Agenvoy v1.7.5부터 이 저장소에서 독립적으로 유지 관리합니다.

## 목차

- [주요 기능](#주요-기능)
- [아키텍처](#아키텍처)
- [라이선스](#라이선스)
- [Author](#author)

## 주요 기능

> `go get github.com/pardnchiu/agenvoy-webui@latest` · [문서](./doc.ko.md)

- **import 한 번으로 내장** — 페이지, 스크립트, 스타일, 아이콘, 번역이 호스트 Go 바이너리에 함께 컴파일되어 프런트엔드를 따로 배포할 필요가 없습니다.
- **실시간 에이전트 채팅** — 답변, 도구 승인, 추가 질문이 이벤트 스트림으로 도착하며, 넓은 화면에서는 현재 채팅 옆에 고정 채팅을 최대 3개까지 나란히 둘 수 있습니다.
- **브라우저에서 모니터링과 설정** — 사용량, 작업 기록, 데몬 로그, 모델, 커넥터, 키, 스케줄, 스킬, 훅마다 전용 페이지가 있습니다.
- **16개 언어를 한곳에서 관리** — 인터페이스 문구와 백엔드, TUI, 채팅 봇이 공유하는 메시지가 같은 모듈에 있습니다.
- **외부 에셋 내용 고정** — 모든 외부 스크립트, 스타일, 글꼴에 SHA-384 해시가 있어 호스트가 변경된 내용을 거부할 수 있습니다.

## 아키텍처

> [전체 아키텍처](./architecture.ko.md)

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

## 라이선스

이 프로젝트는 [AGPL-3.0 LICENSE](../LICENSE)를 따르며, 제7조 (b)항에 따른 추가 조건이 적용됩니다.

## Author

Just [open an issue](https://github.com/pardnchiu/agenvoy-webui/issues/new) to share an idea.

<a href="https://github.com/pardnchiu/agenvoy-webui/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/agenvoy-webui&cache_bust=2026-12-31" alt="agenvoy-webui contributors" />
</a>

***

©️ 2026 [Pardn Chiu (邱敬幃)](https://www.linkedin.com/in/pardnchiu)
