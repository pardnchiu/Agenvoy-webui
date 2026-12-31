<p align="center">
  <picture style="margin-down: 1rem">
    <img src="./doc/logo.svg" alt="Agenvoy WebUI" width="320">
  </picture>
</p>

<p align="center">
  <strong>Agenvoy WebUI — the browser interface for your local AI agent</strong>
</p>

<p align="center">
  A Go web UI module for the Agenvoy AI agent with live chat, task monitoring, and 16-language translations.<br>
  Agenvoy compiles it into its single Go binary and serves it together with the API.
</p>

<p align="center">
  <a href="https://github.com/pardnchiu/agenvoy-webui/releases"><img src="https://img.shields.io/github/v/tag/pardnchiu/agenvoy-webui?include_prereleases&style=for-the-badge" alt="Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/pardnchiu/agenvoy-webui?include_prereleases&style=for-the-badge" alt="License"></a>
</p>

<p align="center">
  <strong>English</strong> · <a href="./doc/README.zh.md">繁體中文</a> · <a href="./doc/README.ja.md">日本語</a> · <a href="./doc/README.ko.md">한국어</a> · <a href="https://agenvoy.com/">Docs</a>
</p>

> [!NOTE]
> The WebUI has been built with AI assistance since Agenvoy v1.5.0, and has been maintained in this repository since Agenvoy v1.7.5.

## Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [License](#license)
- [Author](#author)

## Features

> `go get github.com/pardnchiu/agenvoy-webui@latest` · [Documentation](./doc/doc.md)

- **Embeds with one import** — Pages, scripts, styles, icons, and translations compile into the host Go binary, so there is no separate frontend to deploy.
- **Live agent chat** — Answers, tool approvals, and follow-up questions arrive over a live event stream, with up to three pinned chats beside the current one on wide screens.
- **Monitoring and settings in the browser** — Usage, task history, daemon logs, models, connectors, keys, schedules, skills, and hooks each have their own page.
- **16 languages from one source** — Interface text and the messages shared with the backend, TUI, and chat bots live in the same module.
- **Pinned third-party assets** — Every external script, style, and font is listed with a SHA-384 hash, so the host can reject changed content.

## Architecture

> [Full Architecture](./doc/architecture.md)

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

## License

This project is licensed under the [AGPL-3.0 LICENSE](LICENSE), with additional terms under Section 7(b).

## Author

Just [open an issue](https://github.com/pardnchiu/agenvoy-webui/issues/new) to share an idea.

<a href="https://github.com/pardnchiu/agenvoy-webui/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/agenvoy-webui&cache_bust=2026-12-31" alt="agenvoy-webui contributors" />
</a>

***

©️ 2026 [Pardn Chiu (邱敬幃)](https://www.linkedin.com/in/pardnchiu)
