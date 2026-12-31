<p align="center">
  <picture style="margin-down: 1rem">
    <img src="./logo.svg" alt="Agenvoy WebUI" width="320">
  </picture>
</p>

<p align="center">
  <strong>Agenvoy WebUI｜在瀏覽器操作本機 AI 助理</strong>
</p>

<p align="center">
  Agenvoy AI agent 的 Go 網頁介面模組，具備即時對話、任務監控與 16 種語言翻譯。<br>
  Agenvoy 將它編譯進單一 Go 執行檔，與 API 一起提供。
</p>

<p align="center">
  <a href="https://github.com/pardnchiu/agenvoy-webui/releases"><img src="https://img.shields.io/github/v/tag/pardnchiu/agenvoy-webui?include_prereleases&style=for-the-badge" alt="Version"></a>
  <a href="../LICENSE"><img src="https://img.shields.io/github/license/pardnchiu/agenvoy-webui?include_prereleases&style=for-the-badge" alt="License"></a>
</p>

<p align="center">
  <a href="../README.md">English</a> · <strong>繁體中文</strong> · <a href="./README.ja.md">日本語</a> · <a href="./README.ko.md">한국어</a> · <a href="https://agenvoy.com/zh/">文件</a>
</p>

> [!NOTE]
> WebUI 自 Agenvoy v1.5.0 起以 AI 協作開發，並自 Agenvoy v1.7.5 起在此 repo 獨立維護。

## 目錄

- [功能特點](#功能特點)
- [架構](#架構)
- [授權](#授權)
- [Author](#author)

## 功能特點

> `go get github.com/pardnchiu/agenvoy-webui@latest` · [完整文件](./doc.zh.md)

- **一次 import 即可嵌入** — 頁面、腳本、樣式、圖示與翻譯都編譯進宿主 Go 執行檔，不需要另外部署前端。
- **即時 agent 對話** — 回答、工具確認與追問透過事件串流即時送達，寬螢幕可在目前對話旁並排最多三個釘選對話。
- **在瀏覽器監控與設定** — 用量、任務紀錄、daemon log、模型、連接器、金鑰、排程、技能與 hook 各有獨立頁面。
- **單一來源的 16 種語言** — 介面文字，以及與後端、TUI、聊天 bot 共用的訊息，都放在同一個模組。
- **鎖定第三方資源內容** — 每個外部腳本、樣式與字型都附 SHA-384 雜湊，宿主可據此拒絕被更換的內容。

## 架構

> [完整架構](./architecture.zh.md)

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

## 授權

本專案採用 [AGPL-3.0 LICENSE](../LICENSE)，並附第 7(b) 條附加條款。

## Author

Just [open an issue](https://github.com/pardnchiu/agenvoy-webui/issues/new) to share an idea.

<a href="https://github.com/pardnchiu/agenvoy-webui/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/agenvoy-webui&cache_bust=2026-12-31" alt="agenvoy-webui contributors" />
</a>

***

©️ 2026 [邱敬幃 (Pardn Chiu)](https://www.linkedin.com/in/pardnchiu)
