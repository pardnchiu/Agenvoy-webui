<p align="center">
  <picture style="margin-down: 1rem">
    <img src="./logo.svg" alt="Agenvoy WebUI" width="320">
  </picture>
</p>

<p align="center">
  <strong>Agenvoy WebUI｜ローカル AI エージェントをブラウザで操作</strong>
</p>

<p align="center">
  Agenvoy AI agent 向けの Go 製 Web UI モジュール。ライブチャット、タスク監視、16 言語の翻訳を搭載しています。<br>
  Agenvoy はこれを単一の Go バイナリに組み込み、API とあわせて配信します。
</p>

<p align="center">
  <a href="https://github.com/pardnchiu/agenvoy-webui/releases"><img src="https://img.shields.io/github/v/tag/pardnchiu/agenvoy-webui?include_prereleases&style=for-the-badge" alt="Version"></a>
  <a href="../LICENSE"><img src="https://img.shields.io/github/license/pardnchiu/agenvoy-webui?include_prereleases&style=for-the-badge" alt="License"></a>
</p>

<p align="center">
  <a href="../README.md">English</a> · <a href="./README.zh.md">繁體中文</a> · <strong>日本語</strong> · <a href="./README.ko.md">한국어</a> · <a href="https://agenvoy.com/">ドキュメント</a>
</p>

> [!NOTE]
> WebUI は Agenvoy v1.5.0 から AI と協働で開発し、Agenvoy v1.7.5 からはこのリポジトリで独立して保守しています。

## 目次

- [特徴](#特徴)
- [アーキテクチャ](#アーキテクチャ)
- [ライセンス](#ライセンス)
- [Author](#author)

## 特徴

> `go get github.com/pardnchiu/agenvoy-webui@latest` · [ドキュメント](./doc.ja.md)

- **import ひとつで組み込み** — ページ、スクリプト、スタイル、アイコン、翻訳がホストの Go バイナリに含まれ、フロントエンドを別途デプロイする必要がありません。
- **エージェントとのライブチャット** — 回答、ツールの承認、追加の質問がイベントストリームで届き、広い画面では現在のチャットの横に最大 3 件のピン留めチャットを並べられます。
- **ブラウザで監視と設定** — 使用量、タスク履歴、デーモンログ、モデル、コネクタ、キー、スケジュール、スキル、フックにそれぞれ専用ページがあります。
- **16 言語をひとつのソースで管理** — UI の文言と、バックエンド、TUI、チャットボットが共有するメッセージを同じモジュールに収めています。
- **外部アセットの内容を固定** — 外部のスクリプト、スタイル、フォントすべてに SHA-384 ハッシュがあり、ホストは変更された内容を拒否できます。

## アーキテクチャ

> [詳細なアーキテクチャ](./architecture.ja.md)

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

## ライセンス

本プロジェクトは [AGPL-3.0 LICENSE](../LICENSE) の下で公開され、第 7 条 (b) に基づく追加条項が付きます。

## Author

Just [open an issue](https://github.com/pardnchiu/agenvoy-webui/issues/new) to share an idea.

<a href="https://github.com/pardnchiu/agenvoy-webui/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/agenvoy-webui&cache_bust=2026-12-31" alt="agenvoy-webui contributors" />
</a>

***

©️ 2026 [Pardn Chiu (邱敬幃)](https://www.linkedin.com/in/pardnchiu)
