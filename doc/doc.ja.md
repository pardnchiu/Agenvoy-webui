# agenvoy-webui - ドキュメント
最終更新：2026-12-31

> [README](./README.ja.md) に戻る

## 前提条件

- Go 1.26 以上
- Agenvoy API を提供するホスト。本モジュールに含まれるのは UI のみです
- Node.js と npm（JavaScript と CSS を再ビルドする場合のみ）

## インストール

Agenvoy には本モジュールが含まれているため、利用者のインストールは不要です。別の Go プログラムに組み込む場合：

```bash
go get github.com/pardnchiu/agenvoy-webui@latest
```

ソースを編集する場合：

```bash
git clone https://github.com/pardnchiu/agenvoy-webui.git
cd agenvoy-webui
npm install
```

## 設定

本モジュールは環境変数を読み取りません。Agenvoy には開発用の変数が 1 つあります：

| 変数 | 必須 | 説明 |
|---|---|---|
| `AGENVOY_PAGE_DIR` | いいえ | 埋め込みファイルの代わりに、このフォルダーからページ、`public/`、`vendor.json` を配信 |

翻訳は常に埋め込みファイルから読み込むため、`locale/` を変更したら Agenvoy の再ビルドが必要です。

## 使い方

### UI を配信する

このプログラムはすべてのページと静的ファイルを配信します。`/v1` API がない場合、ページは読み込まれますがデータは表示されず、文言は翻訳キーのままになります。

`main.go`:

```go
package main

import (
	"log"
	"net/http"

	webui "github.com/pardnchiu/agenvoy-webui"
)

var pages = map[string][]string{
	"monitor":  {"usage", "history", "lessons", "details", "daemon"},
	"config":   {"model", "connector", "keychain", "system"},
	"features": {"roles", "schedule", "tools", "skills", "hooks"},
}

func page(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, err := webui.FS.ReadFile(name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write(raw); err != nil {
			log.Println(err)
		}
	}
}

func main() {
	if err := syncVendor("vendor"); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", page("index.html"))
	for group, tabs := range pages {
		for _, tab := range tabs {
			mux.HandleFunc("GET /"+group+"/"+tab, page(group+"/"+tab+".html"))
		}
	}
	mux.Handle("GET /public/", http.FileServerFS(webui.FS))
	mux.Handle("GET /vendor/", http.StripPrefix("/vendor/", http.FileServer(http.Dir("vendor"))))

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
```

### 外部アセットをダウンロードして検証する

ページはライブラリとフォントを `/vendor/` から読み込みます。このファイルを `main.go` と同じ場所に置いてください。ハッシュが一致しない場合は中止します。

`vendor.go`:

```go
package main

import (
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	webui "github.com/pardnchiu/agenvoy-webui"
)

type asset struct {
	Path   string `json:"path"`
	URL    string `json:"url"`
	SHA384 string `json:"sha384"`
}

func syncVendor(dir string) error {
	raw, err := webui.FS.ReadFile("vendor.json")
	if err != nil {
		return err
	}
	var list []asset
	if err := json.Unmarshal(raw, &list); err != nil {
		return err
	}
	for _, one := range list {
		if err := download(one, filepath.Join(dir, one.Path)); err != nil {
			return fmt.Errorf("%s: %w", one.Path, err)
		}
	}
	return nil
}

func download(one asset, target string) error {
	client := &http.Client{Timeout: 60 * time.Second}
	res, err := client.Get(one.URL)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %s", res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	sum := sha512.Sum384(body)
	if got := "sha384-" + base64.StdEncoding.EncodeToString(sum[:]); got != one.SHA384 {
		return fmt.Errorf("sha384 mismatch: want %s, got %s", one.SHA384, got)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, body, 0o644)
}
```

```bash
go run .
```

`http://127.0.0.1:8080/` を開きます。

### UI を変更する

`src/js` と `src/sass` を編集してください。`public/` の JavaScript と CSS は生成物で、上書きされます。

| コマンド | 説明 |
|---|---|
| `npm run build` | JavaScript を一度ビルドし、以後 `src/js` の変更ごとに再ビルド |
| `npm run build:js` | JavaScript を一度だけビルド |
| `npm run sass` | `src/sass` を `public/` にコンパイルし、変更を監視 |

`agenvoy` と `agenvoy-webui` を同じ親フォルダーに置き、Agenvoy リポジトリで変更を確認します：

```bash
make dev
```

変更をリリースするには、ここで新しいタグを付け、Agenvoy の `go.mod` のモジュールバージョンを更新します。

### 翻訳を編集する

- UI の文言：`locale/i18n/` のすべてのファイルにキーを追加します。キーがない場合、Agenvoy は英語を使います。
- HTML では `{{ i18n.key }}`、属性値では `i18n.key` を使います。JavaScript では `i18n("key", ...args)` を呼び出し、`%s` ごとに引数が 1 つ入ります。
- 共有メッセージ：`locale/*.json` のキーを変更したら、Agenvoy の `internal/locale` も更新します。

## API リファレンス

### FS

```go
var FS embed.FS
```

`webui` パッケージが公開する唯一のシンボルで、次の内容を持つ読み取り専用ファイルシステムです。

| パス | 内容 |
|---|---|
| `index.html` | チャットページ |
| `monitor/`, `config/`, `features/` | 独立ページ |
| `public/` | ビルド済みの JavaScript と CSS、アイコン、Web アプリマニフェスト |
| `locale/i18n/<lang>.json` | UI の文言。言語ごとに 1 階層のキーと値のファイル |
| `locale/*.json` | バックエンド、TUI、チャットボットと共有するメッセージ |
| `vendor.json` | ダウンロードする外部アセットとハッシュ |

### ホストのルート

| パス | 説明 |
|---|---|
| `/` | `index.html` を返す |
| `/monitor/<tab>`, `/config/<tab>`, `/features/<tab>` | 対応する HTML ファイルを返す |
| `/public/*` | モジュール内の `public/` を配信 |
| `/vendor/*` | `vendor.json` からダウンロードしたファイルを配信 |
| `/sw.js` | 任意の Service Worker。登録に失敗してもコンソールに記録するだけ |
| `/v1/*` | 同一オリジンの Agenvoy API |

### ページ

| パス | ファイル | 内容 |
|---|---|---|
| `/` | `index.html` | チャット |
| `/monitor/usage` | `monitor/usage.html` | 全体またはセッション別のトークン使用量 |
| `/monitor/history` | `monitor/history.html` | セッションのタスク履歴 |
| `/monitor/lessons` | `monitor/lessons.html` | 記録された教訓（編集可） |
| `/monitor/details` | `monitor/details.html` | 1 件のタスクの全記録 |
| `/monitor/daemon` | `monitor/daemon.html` | リアルタイム更新のデーモンログ |
| `/config/model` | `config/model.html` | プロバイダー、モデル、ルーティング、フォールバック順 |
| `/config/connector` | `config/connector.html` | MCP サーバーとコネクタ |
| `/config/keychain` | `config/keychain.html` | 保存済みのキー |
| `/config/system` | `config/system.html` | システム、セキュリティ、チャンネル、拡張機能 |
| `/features/roles` | `features/roles.html` | ロール（システムプロンプト） |
| `/features/schedule` | `features/schedule.html` | スケジュールされたタスク |
| `/features/tools` | `features/tools.html` | スクリプトツールと権限 |
| `/features/skills` | `features/skills.html` | スキル、ソース、権限 |
| `/features/hooks` | `features/hooks.html` | フックとそのファイル |

### ページが使用する API

これらのエンドポイントとアクセス制御は Agenvoy が実装しています。主なグループは次のとおりです：

| パス | 説明 |
|---|---|
| `GET /v1/i18n?lang=` | UI の言語と文言 |
| `GET /v1/log?sessions=&replay=0` | チャットとデーモンログのイベントストリーム |
| `POST /v1/send` | メッセージを送信 |
| `/v1/session/*`, `/v1/sessions` | セッション、承認、回答、キャンセル、履歴 |
| `/v1/usage`, `/v1/daemon`, `/v1/torii/error` | 監視ページのデータ |
| `/v1/models`, `/v1/model/*`, `/v1/provider/*` | モデルとプロバイダー |
| `/v1/mcp/*`, `/v1/keys`, `/v1/config/*`, `/v1/channel/*` | コネクタ、キー、システム、チャンネル |
| `/v1/roles`, `/v1/schedule`, `/v1/tools`, `/v1/skills`, `/v1/hooks` | 機能ページのデータ |

### vendor.json

| フィールド | 説明 |
|---|---|
| `path` | `/vendor/` 以下のファイルパス |
| `url` | ダウンロード元 |
| `sha384` | `sha384-` に続くファイルダイジェストの Base64 |

バージョンや URL を変更したら、必ず `sha384` を再計算してください。

### 共有ロケールファイル

| ファイル | 内容 |
|---|---|
| `ask_user.json` | 質問プロンプト |
| `tool_confirm.json` | ツール承認プロンプト |
| `fetch_challenge.json` | 人による確認のプロンプト |
| `chatbot_notice.json` | チャットボットの通知 |
| `refusal_messages.json` | 拒否メッセージ。理由、言語の順にグループ化 |
| `reply_lang.json` | 対応言語：code、name、任意の label と note |

***

©️ 2026 [Pardn Chiu (邱敬幃)](https://www.linkedin.com/in/pardnchiu)
